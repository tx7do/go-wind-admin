package server

import (
	nethttp "net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestEnsureRequestID_GeneratesWhenMissing 缺头（或仅有空白头）时应生成新 GUIDv4
// 并写回请求头，使同一请求后续 auditutil.RequestID 的每次调用都命中同一值。
func TestEnsureRequestID_GeneratesWhenMissing(t *testing.T) {
	req, _ := nethttp.NewRequest(nethttp.MethodGet, "/admin/v1/users", nil)

	rid := ensureRequestID(req)
	require.NotEmpty(t, rid, "缺头时应生成非空 request id")
	require.Equal(t, rid, req.Header.Get("X-Request-ID"), "生成的 id 应回写请求头")

	// 幂等：再次调用同一请求应命中已回写的头，不换值
	again := ensureRequestID(req)
	require.Equal(t, rid, again, "二次调用应命中已回写的头，保持同一请求同一 id")
}

// TestEnsureRequestID_PreservesIncomingHeader 已带头（前端/网关生成）时应原样
// 保留、不覆盖——"同一请求全链路共享同一 request_id"依赖此语义。
func TestEnsureRequestID_PreservesIncomingHeader(t *testing.T) {
	req, _ := nethttp.NewRequest(nethttp.MethodGet, "/admin/v1/users", nil)
	const incoming = "01987c5a-7e2b-7c3d-9f1e-2a4b6c8d0e1f"
	req.Header.Set("X-Request-ID", incoming)

	rid := ensureRequestID(req)
	require.Equal(t, incoming, rid, "已带头应原样保留")
	require.Equal(t, incoming, req.Header.Get("X-Request-ID"), "不应覆盖请求头")
}

// TestEnsureRequestID_WhitespaceHeaderTreatedAsMissing 纯空白头应视同缺头，
// 生成新 id 覆盖之——防止空白串进审计行破坏关联语义。
func TestEnsureRequestID_WhitespaceHeaderTreatedAsMissing(t *testing.T) {
	req, _ := nethttp.NewRequest(nethttp.MethodGet, "/admin/v1/users", nil)
	req.Header.Set("X-Request-ID", "   ")

	rid := ensureRequestID(req)
	require.NotEmpty(t, rid, "空白头应视同缺头生成新 id")
	require.False(t, strings.TrimSpace(rid) == "", "新 id 不应为空白")
	require.Equal(t, rid, req.Header.Get("X-Request-ID"), "新 id 应回写请求头")
}
