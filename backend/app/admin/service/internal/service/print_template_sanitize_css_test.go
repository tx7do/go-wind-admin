package service

import "testing"

// TestSanitizePrintHTML_CSSAndSVG 资源 URL 的校验必须覆盖样式与 SVG：
// Chromium 对它们同样发起请求。全部用 IP 字面量，不触发 DNS。
func TestSanitizePrintHTML_CSSAndSVG(t *testing.T) {
	refused := map[string]string{
		"control, img src":     `<img src="http://169.254.169.254/x">`,
		"style attribute":      `<div style="background-image:url(http://169.254.169.254/x)">a</div>`,
		"style element":        `<style>body{background:url("http://127.0.0.1:8080/x")}</style>`,
		"import":               `<style>@import "http://10.0.0.1/x.css";</style>`,
		"escaped url":          `<style>body{background:\75 rl(http://127.0.0.1/x)}</style>`,
		"comment before url":   `<style>body{background:/**/url(/**/http://127.0.0.1/x)}</style>`,
		"image-set":            `<style>body{background:image-set("http://127.0.0.1/x" 1x)}</style>`,
		"protocol relative":    `<div style="background:url(//127.0.0.1/x)">a</div>`,
		"svg image":            `<svg><image href="http://127.0.0.1/x"/></svg>`,
		"svg image, xlink":     `<svg><image xlink:href="http://127.0.0.1/x"/></svg>`,
		"svg paint server":     `<svg><rect fill="url(http://127.0.0.1/x#a)"/></svg>`,
		"css in an svg style":  `<svg><style>rect{fill:url(http://127.0.0.1/x)}</style></svg>`,
		"background attribute": `<table><tr background="http://127.0.0.1/x"><td>a</td></tr></table>`,
	}
	for name, input := range refused {
		t.Run(name, func(t *testing.T) {
			if out, err := sanitizePrintHTML(input); err == nil {
				t.Errorf("accepted: %s", out)
			}
		})
	}

	accepted := map[string]string{
		"plain styles":  `<style>@page{size:A4} td{border:1px solid #000;font-family:"Noto Sans"} .a::before{content:"\201C"}</style><td style="color:red">a</td>`,
		"embedded data": `<div style="background:url(data:image/png;base64,iVBORw0KGgo=)">a</div>`,
		"public host":   `<div style="background:url('http://93.184.215.14/logo.png')">a</div>`,
		"svg reference": `<svg><rect fill="url(#grad)"/><use href="#shape"/></svg>`,
	}
	for name, input := range accepted {
		t.Run(name, func(t *testing.T) {
			if _, err := sanitizePrintHTML(input); err != nil {
				t.Errorf("refused: %v", err)
			}
		})
	}
}
