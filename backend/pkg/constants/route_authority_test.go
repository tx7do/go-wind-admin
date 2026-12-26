package constants

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestRouteAuthorityContract 钉死路由权限契约的自洽性：权限码必须是 permission.go 里
// 已声明的系统权限码，别名必须指向已登记的规范路径且自身不是规范路径。契约的三份镜像
// （三端静态路由、DefaultMenus）由 scripts/check-route-authority.mjs 对照本契约校验。
func TestRouteAuthorityContract(t *testing.T) {
	known := map[string]bool{
		SystemAccessBackendPermissionCode: true,
		SystemManageTenantsPermissionCode: true,
		SystemAuditLogsPermissionCode:     true,
		SystemPlatformAdminPermissionCode: true,
		SystemTenantManagerPermissionCode: true,
	}
	assert.Greater(t, len(RouteAuthority), 50, "契约条目被意外清空")
	for path, codes := range RouteAuthority {
		for _, code := range codes {
			assert.Truef(t, known[code], "路由 %s 用了未声明的权限码 %q", path, code)
		}
	}
	for alias, target := range RoutePathAliases {
		_, ok := RouteAuthority[target]
		assert.Truef(t, ok, "别名 %s 指向未登记的路径 %s", alias, target)
		_, isPath := RouteAuthority[alias]
		assert.Falsef(t, isPath, "别名 %s 自身也是规范路径", alias)
	}
}

// TestRouteAuthorityRulings 钉死三端曾经分歧、2026-12-26 裁决落定的条目。改动这些值
// 等于改动产品口径，应当是一次有意识的提交。
func TestRouteAuthorityRulings(t *testing.T) {
	// AI 知识库 / 智能问数：仅平台管理员（vben 与种子曾开放）
	assert.Equal(t, []string{SystemPlatformAdminPermissionCode}, RouteAuthority["/ai/knowledge"])
	assert.Equal(t, []string{SystemPlatformAdminPermissionCode}, RouteAuthority["/ai/query"])
	// 通知渠道已租户化：平台与租户管理员双角色可见（vben 曾仅平台管理员）
	assert.Equal(t, []string{SystemPlatformAdminPermissionCode, SystemTenantManagerPermissionCode}, RouteAuthority["/notification/channels"])
	// 个人收件箱开放（vben 的 /internal-message/inbox 曾限管理员）；各端 URL 写法经别名归一
	assert.Equal(t, "/inbox", RoutePathAliases["/internal-message/inbox"])
	// 个人页面：登录即可访问
	for _, path := range []string{"/inbox", "/profile", "/ai/chat"} {
		assert.Empty(t, RouteAuthority[path], "路由 %s 应为开放", path)
	}
}
