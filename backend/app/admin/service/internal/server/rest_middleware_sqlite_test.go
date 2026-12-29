package server

import (
	"context"
	nethttp "net/http"
	nethttptest "net/http/httptest"
	"strings"
	"testing"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	auditconf "go-wind-admin/api/gen/go/conf/v1"
	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	serverMonitorV1 "go-wind-admin/api/gen/go/server_monitor/service/v1"
)

// requestID / securityHeaders 两个 kratos 中间件的传输层测试。
//
// 它们读取 transport.FromServerContext(ctx) 里的 *http.Transport（未导出字段，
// 无法在测试里直接构造），因此走真实 kratos http.Server：注册一条真实生成
// handler 的路由（ServerMonitorService.Get 是纯透传极简服务，用 ForTest 仓库
// 构造最便宜），httptest 发请求，断言响应头。这同时覆盖了
// NewRestMiddleware 链条上这两个环节的真实执行路径（生成 handler 的
// ctx.Middleware 调用点）。

// fakeMonitorService ServerMonitorServiceHTTPServer 的最小假实现：中间件测试
// 只需要链上有任意真实生成 handler，服务本体不参与断言。
type fakeMonitorService struct {
	adminV1.ServerMonitorServiceHTTPServer
}

func (f *fakeMonitorService) Get(_ context.Context, _ *serverMonitorV1.GetServerMonitorRequest) (*serverMonitorV1.ServerMonitorInfo, error) {
	return &serverMonitorV1.ServerMonitorInfo{}, nil
}

// 编译期断言：假实现满足生成接口（HTTPServer 接口形状漂移即编译失败）。
var _ adminV1.ServerMonitorServiceHTTPServer = (*fakeMonitorService)(nil)

// newMonitorHTTPServerForTest 起一个挂了 requestID+securityHeaders 中间件、
// 路由为 GET /admin/v1/server-monitor 的 kratos http server。
func newMonitorHTTPServerForTest(t *testing.T) *kratoshttp.Server {
	t.Helper()
	srv := kratoshttp.NewServer(kratoshttp.Middleware(requestID(), securityHeaders()))
	adminV1.RegisterServerMonitorServiceHTTPServer(srv, &fakeMonitorService{})
	return srv
}

func TestRequestIDMiddleware_GeneratesAndEchoes(t *testing.T) {
	srv := newMonitorHTTPServerForTest(t)

	req := httptestGet(t, "/admin/v1/server-monitor")
	rec := nethttptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	// 缺头：响应回写生成的 X-Request-ID，请求头也被就地补齐
	// （后续同请求的审计行共享同一 ID 的不变量）。
	rid := rec.Header().Get("X-Request-ID")
	require.NotEmpty(t, rid, "缺头请求应由中间件生成并回写 X-Request-ID")
	require.Equal(t, rid, req.Header.Get("X-Request-ID"),
		"请求头应被就地补齐为同一值（五类审计行跨表关联的依据）")
}

func TestRequestIDMiddleware_PreservesIncomingHeader(t *testing.T) {
	srv := newMonitorHTTPServerForTest(t)

	req := httptestGet(t, "/admin/v1/server-monitor")
	req.Header.Set("X-Request-ID", "frontend-generated-id")
	rec := nethttptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	require.Equal(t, "frontend-generated-id", rec.Header().Get("X-Request-ID"),
		"已带头请求应原样保留（网关/前端生成的 ID 不被覆盖）")
}

func TestRequestIDMiddleware_BlankHeaderRegenerated(t *testing.T) {
	srv := newMonitorHTTPServerForTest(t)

	req := httptestGet(t, "/admin/v1/server-monitor")
	req.Header.Set("X-Request-ID", "   ") // 空白头视同缺头
	rec := nethttptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	rid := rec.Header().Get("X-Request-ID")
	require.NotEmpty(t, strings.TrimSpace(rid), "空白头应触发重新生成")
	require.NotEqual(t, "   ", rid)
}

func TestSecurityHeadersMiddleware_SetsAllHeaders(t *testing.T) {
	srv := newMonitorHTTPServerForTest(t)

	req := httptestGet(t, "/admin/v1/server-monitor")
	rec := nethttptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	h := rec.Header()
	require.Equal(t, "nosniff", h.Get("X-Content-Type-Options"), "防 MIME 嗅探")
	require.Equal(t, "DENY", h.Get("X-Frame-Options"), "防点击劫持")
	require.Equal(t, "strict-origin-when-cross-origin", h.Get("Referrer-Policy"), "防 Referer 外泄")
	require.Equal(t, "max-age=31536000; includeSubDomains", h.Get("Strict-Transport-Security"), "TLS 部署下强制 HTTPS")
}

// auditAsyncEnabledFrom 的开关映射：nil 配置与零值配置均为同步直写（默认）。
func TestAuditAsyncEnabledFromDefaults(t *testing.T) {
	require.False(t, auditAsyncEnabledFrom(nil), "nil 配置应回落同步直写")
	require.False(t, auditAsyncEnabledFrom(&auditconf.AuditConfig{}), "零值配置应回落同步直写")
}

func httptestGet(t *testing.T, target string) *nethttp.Request {
	t.Helper()
	req, err := nethttp.NewRequest(nethttp.MethodGet, target, nil)
	require.NoError(t, err)
	return req
}

// auditAsyncWriteEnabled 读全局 AuditConfigProto：显式 true → 异步；零值 → 同步默认。
// 全局变量用替换-恢复法测试，避免污染其它用例。
func TestAuditAsyncWriteEnabledToggle(t *testing.T) {
	saved := AuditConfigProto
	t.Cleanup(func() { AuditConfigProto = saved })

	AuditConfigProto = &auditconf.AuditConfig{Audit: &auditconf.AuditConfig_Audit{AsyncWrite: trans.Ptr(true)}}
	require.True(t, auditAsyncWriteEnabled(), "async_write=true 应切到异步模式")

	AuditConfigProto = &auditconf.AuditConfig{}
	require.False(t, auditAsyncWriteEnabled(), "零值配置应回落同步默认")
}

// hasValidAccessToken：nil checker / 缺 Bearer / 校验失败 → false；合法 → true。
func TestHasValidAccessToken(t *testing.T) {
	okChecker := &validatingChecker{ok: true}
	badChecker := &validatingChecker{ok: false}

	req := httptestGet(t, "/admin/v1/server-monitor")

	require.False(t, hasValidAccessToken(req, nil), "nil checker 应拒绝")
	require.False(t, hasValidAccessToken(req, okChecker), "缺 Authorization 头应拒绝")

	req.Header.Set("Authorization", "Bearer token-1")
	require.True(t, hasValidAccessToken(req, okChecker))
	require.False(t, hasValidAccessToken(req, badChecker), "校验失败应拒绝")

	req.Header.Set("Authorization", "token-no-prefix")
	require.False(t, hasValidAccessToken(req, okChecker), "非 Bearer 前缀应拒绝")
}

// validatingChecker 记录调用参数的最小 AccessTokenChecker。
type validatingChecker struct{ ok bool }

func (v *validatingChecker) IsValidAccessToken(_ context.Context, _ string, _ bool) (bool, *authenticationV1.UserTokenPayload) {
	if v.ok {
		return true, &authenticationV1.UserTokenPayload{UserId: 7}
	}
	return false, nil
}

func (v *validatingChecker) IsBlockedAccessToken(_ context.Context, _ string) bool { return false }
