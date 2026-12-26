package service

import (
	"fmt"
	"strings"
)

// 智能问数的表级隔离：按词法核对 SQL 里的每个表位置，而不是只认"FROM/JOIN 后的裸表名"。
//
// 正则校验看不到的写法有：双引号标识符、逗号连接的后续表、括号包裹的表、TABLE 命令、
// 以及把 SQL 文本或表名当参数的函数（query_to_xml 等）。这里 fail-closed：
//   - 表位置只允许白名单表名或子查询；
//   - 函数只允许 aiQueryFunctions 里的分析类函数；
//   - 租户路径把每个表替换成 (SELECT * FROM 表 WHERE tenant_id = N)，
//     于是谓词写在 CASE、外连接条件或 UNION 的另一半里都不再影响隔离。

type sqlTokenKind int

const (
	sqlWord   sqlTokenKind = iota // 未加引号的标识符或关键字
	sqlQuoted                     // "双引号标识符"
	sqlString                     // '字符串'
	sqlSymbol                     // 其他单个字符
)

type sqlToken struct {
	kind       sqlTokenKind
	text       string // sqlWord 已转小写；sqlQuoted 为去引号后的原文
	start, end int    // 在原文中的字节区间
}

func (t sqlToken) isWord(words ...string) bool {
	if t.kind != sqlWord {
		return false
	}
	for _, w := range words {
		if t.text == w {
			return true
		}
	}
	return false
}

func (t sqlToken) isSymbol(symbol string) bool { return t.kind == sqlSymbol && t.text == symbol }

func isSQLWordByte(c byte) bool {
	return c == '_' || c >= 0x80 || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// tokenizeSQL 按 Postgres 词法切分。前缀字符串（E'..'、U&'..' 等，转义规则不同）与
// 美元引用一律拒绝；注释在此之前已被拒绝。
func tokenizeSQL(sqlText string) ([]sqlToken, error) {
	var tokens []sqlToken
	for i := 0; i < len(sqlText); {
		start := i
		switch c := sqlText[i]; {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v':
			i++
		case c == '$' || c == 0:
			return nil, fmt.Errorf("character %q is not allowed", c)
		case c == '\'' || c == '"':
			for i++; ; i++ {
				if i >= len(sqlText) {
					return nil, fmt.Errorf("unterminated quote")
				}
				if sqlText[i] != c {
					continue
				}
				if i+1 < len(sqlText) && sqlText[i+1] == c {
					i++ // 成对引号是转义
					continue
				}
				break
			}
			i++
			token := sqlToken{kind: sqlString, start: start, end: i}
			if c == '"' {
				token.kind = sqlQuoted
				token.text = strings.ReplaceAll(sqlText[start+1:i-1], `""`, `"`)
			}
			tokens = append(tokens, token)
		case isSQLWordByte(c):
			for i < len(sqlText) && isSQLWordByte(sqlText[i]) {
				i++
			}
			if i < len(sqlText) && sqlText[i] == '\'' {
				return nil, fmt.Errorf("prefixed string literals are not allowed")
			}
			if i+1 < len(sqlText) && sqlText[i] == '&' && (sqlText[i+1] == '\'' || sqlText[i+1] == '"') {
				return nil, fmt.Errorf("unicode escapes are not allowed")
			}
			tokens = append(tokens, sqlToken{sqlWord, strings.ToLower(sqlText[start:i]), start, i})
		default:
			i++
			tokens = append(tokens, sqlToken{sqlSymbol, string(c), start, i})
		}
	}
	return tokens, nil
}

func wordSet(words string) map[string]bool {
	set := make(map[string]bool)
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}

var (
	// aiQueryFunctions 允许调用的函数：聚合、窗口、日期、数值与文本处理。
	aiQueryFunctions = wordSet(`
		count sum avg min max stddev variance bool_and bool_or every
		string_agg array_agg json_agg jsonb_agg json_build_object jsonb_build_object
		percentile_cont percentile_disc mode
		row_number rank dense_rank percent_rank cume_dist ntile lag lead first_value last_value
		coalesce nullif greatest least cast
		abs ceil ceiling floor round trunc mod power sqrt
		lower upper initcap length char_length substr substring replace left right
		trim btrim ltrim rtrim lpad rpad concat concat_ws split_part position strpos
		now age date date_trunc date_part extract to_char to_date to_timestamp to_number
		make_date make_interval`)

	// sqlWordsBeforeParen 后面可以直接跟括号、但不是函数调用的关键字与类型名。
	sqlWordsBeforeParen = wordSet(`
		select distinct on as from join where and or not in exists any all some between like ilike
		case when then else by having filter over within group union intersect except with
		materialized limit offset interval using rollup cube sets
		numeric decimal varchar char timestamp timestamptz time`)

	// sqlFromListEnd 结束一个 FROM 列表的关键字。
	sqlFromListEnd = wordSet(`where group having window order limit offset fetch for union intersect except`)

	// sqlWordsAfterTable 表名之后出现时不是别名的关键字。
	sqlWordsAfterTable = wordSet(`
		where group having window order limit offset fetch for union intersect except
		on using join inner left right full cross natural tablesample`)
)

// restrictTables 核对全部表位置与函数调用。tenantID 非 0 时返回把每个表换成
// 本租户子查询之后的 SQL；平台路径原样返回。
func restrictTables(sqlText string, whitelist map[string]string, tenantID int64) (string, error) {
	tokens, err := tokenizeSQL(sqlText)
	if err != nil {
		return "", err
	}
	at := func(i int) sqlToken {
		if i < len(tokens) {
			return tokens[i]
		}
		return sqlToken{kind: sqlSymbol}
	}

	var out strings.Builder
	copied := 0
	inFrom := []bool{false} // 每层括号：是否位于 FROM 列表内（此时逗号后面是下一个表）

	for i, token := range tokens {
		top := len(inFrom) - 1
		tablePosition := false

		switch {
		case token.isSymbol("("):
			inFrom = append(inFrom, false)
			if i == 0 {
				break
			}
			if previous := tokens[i-1]; previous.kind == sqlQuoted ||
				previous.kind == sqlWord && !aiQueryFunctions[previous.text] && !sqlWordsBeforeParen[previous.text] {
				return "", fmt.Errorf("function %q is not allowed", previous.text)
			}
		case token.isSymbol(")"):
			if top == 0 {
				return "", fmt.Errorf("unbalanced parentheses")
			}
			inFrom = inFrom[:top]
		case token.isSymbol(","):
			tablePosition = inFrom[top]
		case token.isWord("table", "into", "lateral", "only"):
			return "", fmt.Errorf("keyword %q is not allowed", token.text)
		case token.isWord("from"):
			inFrom[top] = true
			tablePosition = true
		case token.isWord("join"):
			tablePosition = true
		case token.kind == sqlWord && sqlFromListEnd[token.text]:
			inFrom[top] = false
		}
		if !tablePosition {
			continue
		}

		table := at(i + 1)
		if table.isSymbol("(") {
			if !at(i + 2).isWord("select") {
				return "", fmt.Errorf("only a subquery may follow %q in parentheses", sqlText[token.start:token.end])
			}
			continue
		}
		if table.kind != sqlWord && table.kind != sqlQuoted {
			return "", fmt.Errorf("table name expected after %q", sqlText[token.start:token.end])
		}
		if _, ok := whitelist[table.text]; !ok {
			return "", fmt.Errorf("table %q is not in the whitelist", table.text)
		}
		next := at(i + 2)
		if next.isSymbol(".") || next.isSymbol("(") {
			return "", fmt.Errorf("table %q must be used without a schema or arguments", table.text)
		}
		if tenantID == 0 {
			continue
		}

		out.WriteString(sqlText[copied:table.start])
		fmt.Fprintf(&out, "(SELECT * FROM %s WHERE tenant_id = %d)", table.text, tenantID)
		hasAlias := next.kind == sqlQuoted || next.kind == sqlWord && !sqlWordsAfterTable[next.text]
		if !hasAlias {
			out.WriteString(" AS " + table.text)
		}
		copied = table.end
	}
	if len(inFrom) != 1 {
		return "", fmt.Errorf("unbalanced parentheses")
	}
	out.WriteString(sqlText[copied:])
	return out.String(), nil
}
