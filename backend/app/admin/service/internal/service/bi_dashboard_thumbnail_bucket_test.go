package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSignableThumbnail 签名 URL 是免鉴权凭证：缩略图字段由客户端填写，
// 只能为图片桶签发，否则填 /backups/... 就能取走任意对象。
func TestSignableThumbnail(t *testing.T) {
	for _, tc := range []struct {
		raw, mediaPath string
		signable       bool
	}{
		{"/images/2026/a.png", "/images/2026/a.png", true},
		{"images/2026/a.png", "images/2026/a.png", true},
		{"/admin/v1/file/image?path=%2Fimages%2Fa.png&expires=1&sig=x", "/images/a.png", true},
		{"/backups/nightly/a.sql", "", false},
		{"/images-backup/a.sql", "", false},
		{"/admin/v1/file/image?path=%2Fbackups%2Fa.sql&expires=1&sig=x", "", false},
		{"https://example.org/a.png", "https://example.org/a.png", false},
		{"data:image/png;base64,AAAA", "data:image/png;base64,AAAA", false},
	} {
		mediaPath, signable := signableThumbnail(tc.raw)
		require.Equal(t, tc.mediaPath, mediaPath, tc.raw)
		require.Equal(t, tc.signable, signable, tc.raw)
	}
}
