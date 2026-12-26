package service

import (
	"strings"
	"testing"
)

// TestSanitizeSQL_TablePositions 平台路径：白名单必须覆盖每个表位置，
// 不只是 FROM/JOIN 后的裸表名。
func TestSanitizeSQL_TablePositions(t *testing.T) {
	refused := map[string]string{
		"quoted table":           `SELECT * FROM "sys_user_credentials" LIMIT 5`,
		"quoted join":            `SELECT c.* FROM sys_users u JOIN "sys_user_credentials" c ON c.user_id = u.id LIMIT 5`,
		"second table of a list": `SELECT c.* FROM sys_users u, sys_user_credentials c LIMIT 5`,
		"list after a join":      `SELECT c.* FROM sys_users u JOIN sys_roles r ON r.id = u.id, sys_user_credentials c LIMIT 5`,
		"table in parentheses":   `SELECT * FROM (sys_user_credentials) LIMIT 5`,
		"table command":          `SELECT id::text FROM sys_users UNION TABLE sys_user_credentials LIMIT 5`,
		"sql in a string":        `SELECT query_to_xml('select * from sys_user_credentials', true, false, '') LIMIT 5`,
		"server setting":         `SELECT current_setting('data_directory') LIMIT 5`,
		"quoted function":        `SELECT "query_to_xml"('select 1', true, false, '') LIMIT 5`,
		"prefixed string":        `SELECT E'\'', query_to_xml('select 1', true, false, '') LIMIT 5`,
	}
	for name, sql := range refused {
		t.Run(name, func(t *testing.T) {
			if got, err := sanitizeSQL(sql); err == nil {
				t.Errorf("accepted: %s", got)
			}
		})
	}

	accepted := map[string]string{
		"plain":        `SELECT id, username FROM sys_users WHERE status = 'ON' ORDER BY created_at DESC LIMIT 100`,
		"join":         `SELECT r.name, COUNT(ur.user_id) AS user_count FROM sys_roles r LEFT JOIN sys_user_roles ur ON ur.role_id = r.id GROUP BY r.id, r.name ORDER BY user_count DESC LIMIT 100`,
		"subquery":     `SELECT * FROM (SELECT id, status FROM sys_users) t WHERE t.id IN (SELECT user_id FROM sys_user_roles) LIMIT 10`,
		"interval":     `SELECT date_trunc('day', created_at) AS d, count(*) FROM sys_users WHERE created_at >= NOW() - INTERVAL '7 days' GROUP BY d, status ORDER BY d LIMIT 10`,
		"window":       `SELECT id, row_number() OVER (PARTITION BY status ORDER BY id) FROM sys_users LIMIT 10`,
		"text literal": `SELECT id FROM sys_users WHERE username = 'a, sys_user_credentials (x)' LIMIT 10`,
	}
	for name, sql := range accepted {
		t.Run(name, func(t *testing.T) {
			got, err := sanitizeSQL(sql)
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if got != sql {
				t.Errorf("platform query was changed: %s", got)
			}
		})
	}
}

// TestSanitizeSQLForTenant_EveryTableIsFiltered 租户路径：无论谓词写成什么样，
// 执行的 SQL 里每个表都只剩本租户的行。
func TestSanitizeSQLForTenant_EveryTableIsFiltered(t *testing.T) {
	const table = "internal_message_recipients"
	const filtered = "(SELECT * FROM internal_message_recipients WHERE tenant_id = 5)"
	check := func(sql string) (string, error) {
		return sanitizeSQLForTenant(sql, aiQueryTenantTableWhitelist, tenantIDPatternFor(5), 5)
	}

	refused := map[string]string{
		"quoted table":      `SELECT * FROM "sys_user_credentials" WHERE tenant_id = 5 LIMIT 5`,
		"list after a join": `SELECT u.* FROM internal_message_recipients a JOIN internal_message_recipients b ON a.id = b.id, sys_user_credentials u WHERE a.tenant_id = 5 AND b.tenant_id = 5 LIMIT 5`,
		"table command":     `SELECT id FROM internal_message_recipients WHERE tenant_id = 5 UNION TABLE sys_user_credentials LIMIT 5`,
		"sql in a string":   `SELECT query_to_xml('select * from sys_user_credentials', true, false, '') FROM internal_message_recipients WHERE tenant_id = 5 LIMIT 5`,
	}
	for name, sql := range refused {
		t.Run(name, func(t *testing.T) {
			if got, err := check(sql); err == nil {
				t.Errorf("accepted: %s", got)
			}
		})
	}

	rewritten := map[string]string{
		"plain":               `SELECT * FROM internal_message_recipients WHERE tenant_id = 5 LIMIT 5`,
		"alias":               `SELECT r.id FROM internal_message_recipients r WHERE r.tenant_id = 5 LIMIT 5`,
		"alias with as":       `SELECT r.id FROM internal_message_recipients AS r WHERE r.tenant_id = 5 LIMIT 5`,
		"other half of union": `SELECT id FROM internal_message_recipients a WHERE a.tenant_id = 5 AND tenant_id = 5 UNION SELECT id FROM internal_message_recipients LIMIT 5`,
		"condition in a case": `SELECT id FROM internal_message_recipients WHERE CASE WHEN tenant_id = 5 THEN true ELSE true END LIMIT 5`,
		"outer join":          `SELECT a.id FROM internal_message_recipients a LEFT JOIN internal_message_recipients b ON a.tenant_id = 5 AND b.tenant_id = 5 LIMIT 5`,
	}
	for name, sql := range rewritten {
		t.Run(name, func(t *testing.T) {
			got, err := check(sql)
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			rest := strings.ReplaceAll(got, filtered, "")
			rest = strings.ReplaceAll(rest, "AS "+table, "")
			if strings.Contains(rest, table) {
				t.Errorf("a table is read without the tenant filter: %s", got)
			}
		})
	}
}
