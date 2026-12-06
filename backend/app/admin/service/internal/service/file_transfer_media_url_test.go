package service

import (
	"net/url"
	"strings"
	"testing"
)

// TestResolveMediaStoragePath 钉住缩略图字段历史形态的路径提取：
// 稳定路径原样、旧签名 URL 抽 path、外部形态放行、坏形态给空。
func TestResolveMediaStoragePath(t *testing.T) {
	const stable = "/bi-thumbnails/ab12cd34.png"
	signed := "/admin/v1/file/image?path=" + url.QueryEscape(stable) +
		"&expires=1796430000&sig=deadbeef"

	cases := []struct {
		name string
		in   string
		want string
	}{
		{"空", "", ""},
		{"稳定路径原样", stable, stable},
		{"旧签名URL抽出path", signed, stable},
		{"签名URL缺path给空", "/admin/v1/file/image?expires=1&sig=x", ""},
		{"外部http放行", "https://example.com/a.png", "https://example.com/a.png"},
		{"dataURL放行", "data:image/png;base64,AAAA", "data:image/png;base64,AAAA"},
		{"未知相对路径原样", "/misc/x.png", "/misc/x.png"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveMediaStoragePath(tc.in); got != tc.want {
				t.Errorf("resolveMediaStoragePath(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TestBuildSignedMediaURLRoundTrip 往返断言：签出的 URL 能被
// resolveMediaStoragePath 还原出同一稳定路径。密钥未配置时返回空、
// 还原也须为空——两种环境都自洽。
func TestBuildSignedMediaURLRoundTrip(t *testing.T) {
	const stable = "/bi-thumbnails/roundtrip.png"
	signed := buildSignedMediaURL(stable)
	if signed == "" {
		// GOWIND_CRYPTO_KEY 未配置：空是约定行为，此时还原空路径也应为空
		if got := resolveMediaStoragePath(""); got != "" {
			t.Errorf("resolve of empty = %q, want empty", got)
		}
		return
	}
	if !strings.HasPrefix(signed, "/admin/v1/file/image?path=") {
		t.Fatalf("signed url has unexpected shape: %q", signed)
	}
	if got := resolveMediaStoragePath(signed); got != stable {
		t.Errorf("round trip lost the path: got %q, want %q", got, stable)
	}
}
