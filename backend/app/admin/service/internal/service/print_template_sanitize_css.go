package service

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	cssCommentPattern = regexp.MustCompile(`(?s)/\*.*?(?:\*/|$)`)
	cssEscapePattern  = regexp.MustCompile(`\\([0-9a-fA-F]{1,6})[ \t\r\n\f]?|\\([^0-9a-fA-F])`)

	// cssURLPattern 会触发加载的写法：url(...)、src(...)、@import "..."。
	cssURLPattern = regexp.MustCompile(`(?i)(?:\b(?:url|src)\s*\(\s*|@import\s*)(?:"([^"]*)"|'([^']*)'|([^"'()\s;]+))`)

	// cssImageSetPattern image-set() 里可以直接写带引号的 URL。
	cssImageSetPattern = regexp.MustCompile(`(?i)image-set\s*\(([^;}]*)`)
	cssStringPattern   = regexp.MustCompile(`"([^"]*)"|'([^']*)'`)
)

// checkPrintCSS 对样式文本（style 元素、style 属性、SVG 绘制属性）里的资源 URL
// 执行与元素属性相同的校验。先去注释、还原转义，避免 \75rl( 之类的写法漏检。
func checkPrintCSS(css string) error {
	for _, text := range []string{unescapeCSS(css), unescapeCSS(cssCommentPattern.ReplaceAllString(css, ""))} {
		var targets []string
		for _, m := range cssURLPattern.FindAllStringSubmatch(text, -1) {
			targets = append(targets, m[1]+m[2]+m[3])
		}
		for _, set := range cssImageSetPattern.FindAllStringSubmatch(text, -1) {
			for _, m := range cssStringPattern.FindAllStringSubmatch(set[1], -1) {
				targets = append(targets, m[1]+m[2])
			}
		}
		for _, target := range targets {
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(target)), "data:") {
				continue // 内嵌数据不产生请求
			}
			if err := checkPrintResourceURL(target); err != nil {
				return err
			}
		}
	}
	return nil
}

func unescapeCSS(css string) string {
	return cssEscapePattern.ReplaceAllStringFunc(css, func(escape string) string {
		digits := strings.TrimRight(escape[1:], " \t\r\n\f")
		if code, err := strconv.ParseUint(digits, 16, 32); err == nil {
			return string(rune(code))
		}
		return escape[1:]
	})
}
