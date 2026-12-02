// 本文件锁定平台管理员代租户操作（X-Tenant-Id）的边界语义：
//
//	生效：平台管理员（tid==0 + platform:admin）携带合法租户头 → 后续上下文/数据面/
//	  租户闸门全部按目标租户行事，且令牌检查器持有的共享 payload 不被污染；
//	忽略：租户用户、非平台角色、0/负数/非数字/空白头 → 一律回到平台全域视图；
//	门控：代租户后的生效 tid>0，因此会进入租户访问检查（与普通租户用户同一条闸门）。
package auth

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/transport"
	"github.com/stretchr/testify/require"

	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
)

// newImpersonationCtx 构造携带 Bearer token 与可选 X-Tenant-Id 的假 transport 上下文。
func newImpersonationCtx(tenantHeader string) context.Context {
	ft := &fakeTransporter{
		hdr: fakeHeader{"Authorization": "Bearer good-token"},
		op:  "/fake.Test/Op",
	}
	if tenantHeader != "" {
		ft.hdr.Set("X-Tenant-Id", tenantHeader)
	}
	return transport.NewServerContext(context.Background(), ft)
}

// TestServer_PlatformAdminImpersonatesTenant 平台管理员选择目标租户后，
// 上下文、viewer 与租户闸门都必须看到生效租户；原始 payload 保持 tid==0。
func TestServer_PlatformAdminImpersonatesTenant(t *testing.T) {
	original := &authenticationV1.UserTokenPayload{
		UserId: 7,
		Roles:  []string{"platform:admin"},
	}
	gate := &tenantCheckerStub{}

	reached, handlerCtx, err := runAuthMiddleware(
		t, newImpersonationCtx("42"), nil,
		validChecker(original),
		WithTenantAccessChecker(gate),
	)
	require.NoError(t, err)
	require.True(t, reached)

	claims, err := FromContext(handlerCtx)
	require.NoError(t, err)
	require.Equal(t, int64(42), claims.GetTenantId(), "生效租户应被覆写为目标租户")
	require.Equal(t, int64(7), claims.GetUserId(), "操作者仍是真实平台用户")

	// checker 返回的是缓存共享体：克隆后覆写，原 payload 不得被污染。
	require.Equal(t, int64(0), original.GetTenantId(), "共享 payload 不得被代租户覆写")

	vc, ok := viewer.FromContext(handlerCtx)
	require.True(t, ok)
	require.Equal(t, int64(42), vc.TenantID(), "数据面按目标租户隔离")

	require.Equal(t, 1, gate.callCount(), "生效 tid>0 必须进入租户闸门")
	gate.mu.Lock()
	got := gate.calls[0]
	gate.mu.Unlock()
	require.Equal(t, int64(42), got.tenantId)
	require.Equal(t, "/fake.Test/Op", got.path)
}

// TestServer_PlatformAdmin_InvalidTenantHeaderIgnored 缺省/0/负数/非数字/空白头
// 都不得构成代租户，全部回落平台全域视图且不触发租户闸门。
func TestServer_PlatformAdmin_InvalidTenantHeaderIgnored(t *testing.T) {
	for _, header := range []string{"0", "-1", "abc", "   ", ""} {
		t.Run("header="+header, func(t *testing.T) {
			original := &authenticationV1.UserTokenPayload{
				UserId: 7,
				Roles:  []string{"platform:admin"},
			}
			gate := &tenantCheckerStub{}

			reached, handlerCtx, err := runAuthMiddleware(
				t, newImpersonationCtx(header), nil,
				validChecker(original),
				WithTenantAccessChecker(gate),
			)
			require.NoError(t, err)
			require.True(t, reached)

			claims, err := FromContext(handlerCtx)
			require.NoError(t, err)
			require.Equal(t, int64(0), claims.GetTenantId())

			vc, ok := viewer.FromContext(handlerCtx)
			require.True(t, ok)
			require.Equal(t, int64(0), vc.TenantID())
			require.Zero(t, gate.callCount(), "平台全域视图不得触发租户闸门")
		})
	}
}

// TestServer_TenantUser_TenantHeaderIgnored 租户用户的该头必须被忽略：
// 其租户由 token 决定，不能被请求头改到别的租户。
func TestServer_TenantUser_TenantHeaderIgnored(t *testing.T) {
	original := &authenticationV1.UserTokenPayload{
		UserId:   8,
		TenantId: trans.Ptr(int64(9)),
		Roles:    []string{"tenant:admin"},
	}
	gate := &tenantCheckerStub{}

	reached, handlerCtx, err := runAuthMiddleware(
		t, newImpersonationCtx("42"), nil,
		validChecker(original),
		WithTenantAccessChecker(gate),
	)
	require.NoError(t, err)
	require.True(t, reached)

	claims, err := FromContext(handlerCtx)
	require.NoError(t, err)
	require.Equal(t, int64(9), claims.GetTenantId(), "租户用户的请求头不得改变其租户")

	vc, ok := viewer.FromContext(handlerCtx)
	require.True(t, ok)
	require.Equal(t, int64(9), vc.TenantID())

	require.Equal(t, 1, gate.callCount())
	gate.mu.Lock()
	got := gate.calls[0]
	gate.mu.Unlock()
	require.Equal(t, int64(9), got.tenantId)
}

// TestServer_NonPlatformTenantZero_TenantHeaderIgnored tid==0 但不是平台管理员的
// 载荷同样不得借该头获得代租户能力（fail-closed：头不是身份来源）。
func TestServer_NonPlatformTenantZero_TenantHeaderIgnored(t *testing.T) {
	original := &authenticationV1.UserTokenPayload{
		UserId: 8,
		Roles:  []string{"tenant:admin"},
	}
	gate := &tenantCheckerStub{}

	reached, handlerCtx, err := runAuthMiddleware(
		t, newImpersonationCtx("42"), nil,
		validChecker(original),
		WithTenantAccessChecker(gate),
	)
	require.NoError(t, err)
	require.True(t, reached)

	claims, err := FromContext(handlerCtx)
	require.NoError(t, err)
	require.Equal(t, int64(0), claims.GetTenantId())
	require.Zero(t, gate.callCount(), "非平台管理员不得进入代租户分支")
}

// TestImpersonatedTenantID 头解析：正整数（含前后空白/前导零）有效，
// 0/负数/非数字/空白一律无效——垃圾值不得变成另一个身份。
func TestImpersonatedTenantID(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want int64
		ok   bool
	}{
		{"正整数", "42", 42, true},
		{"前导零", "007", 7, true},
		{"前后空白", " 42 ", 42, true},
		{"零", "0", 0, false},
		{"负数", "-1", 0, false},
		{"非数字", "abc", 0, false},
		{"空白", "   ", 0, false},
		{"缺失", "", 0, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ft := &fakeTransporter{hdr: fakeHeader{}, op: "/fake.Test/Op"}
			if c.raw != "" {
				ft.hdr.Set("X-Tenant-Id", c.raw)
			}
			got, ok := impersonatedTenantID(context.Background(), ft)
			require.Equal(t, c.ok, ok)
			require.Equal(t, c.want, got)
		})
	}
}

// TestIsPlatformAdmin 平台管理员判定按角色码，与登录链路同口径。
func TestIsPlatformAdmin(t *testing.T) {
	require.True(t, isPlatformAdmin(&authenticationV1.UserTokenPayload{
		Roles: []string{"tenant:admin", "platform:admin"},
	}))
	require.False(t, isPlatformAdmin(&authenticationV1.UserTokenPayload{
		Roles: []string{"tenant:admin"},
	}))
	require.False(t, isPlatformAdmin(&authenticationV1.UserTokenPayload{}))
}

// TestCloneTokenPayload 克隆必须与共享体隔离（覆写生效租户/角色不回流）。
func TestCloneTokenPayload(t *testing.T) {
	original := &authenticationV1.UserTokenPayload{
		UserId:   1,
		TenantId: trans.Ptr(int64(3)),
		Roles:    []string{"platform:admin"},
	}

	clone := cloneTokenPayload(original)
	clone.TenantId = trans.Ptr(int64(42))
	clone.Roles[0] = "tampered"

	require.Equal(t, int64(3), original.GetTenantId())
	require.Equal(t, "platform:admin", original.GetRoles()[0])
}
