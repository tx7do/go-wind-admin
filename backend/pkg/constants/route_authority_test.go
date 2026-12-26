package constants

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"

	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
	"go-wind-admin/pkg/utils/converter"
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
	// 个人收件箱 / 个人资料：登录即可访问，且三端都是顶级路由（/inbox、/profile）——
	// 曾嵌在 /internal-message、/opm 这类受限父级下，路由过滤按整棵子树生效，普通用户
	// 进不了自己的收件箱；别名为空即三端 URL 已统一，不得再引入嵌套写法
	assert.NotContains(t, RoutePathAliases, "/internal-message/inbox")
	assert.NotContains(t, RoutePathAliases, "/opm/profile")
	// 个人页面：登录即可访问
	for _, path := range []string{"/inbox", "/profile", "/ai/chat"} {
		assert.Empty(t, RouteAuthority[path], "路由 %s 应为开放", path)
	}
}

type fakeMenu struct {
	id   int64
	path string
}

func (m fakeMenu) GetId() int64    { return m.id }
func (m fakeMenu) GetPath() string { return m.path }

// TestTenantManagerMenuIDs 租户管理员模板权限的菜单集按契约推导：登记为开放或含
// sys:tenant_manager 的进，仅平台管理员的与未登记的（二开自建页）不进；别名写法归一；
// 结果按 id 升序。
func TestTenantManagerMenuIDs(t *testing.T) {
	got := TenantManagerMenuIDs([]fakeMenu{
		{id: 9, path: "/permission/menus"},      // 仅平台管理员
		{id: 12, path: "/dashboard/analytics"},  // react 写法，经别名归一到 /analytics
		{id: 7, path: "/notification/channels"}, // 双角色
		{id: 5, path: "/custom/page"},           // 未登记
		{id: 3, path: "/ai/chat"},               // 开放
		{id: 1, path: "/log"},                   // 仅平台管理员
	})
	assert.Equal(t, []int64{3, 7, 12}, got)
	assert.False(t, MenuOpenToTenantManager("/tenant"))
	assert.True(t, MenuOpenToTenantManager("/profile"))
}

// TestSeedTenantManagerMenuSet 种子菜单喂给 TenantManagerMenuIDs 的结果：钉死手抄清单
// 曾经搞反的两类行，并保证集合对父子链封闭（backend 菜单模式下子菜单的父目录必须同在）。
func TestSeedTenantManagerMenuSet(t *testing.T) {
	// ComposeMenuPaths 就地改写 Path——必须喂副本，别污染包级 DefaultMenus
	menus := make([]*permissionV1.Menu, 0, len(DefaultMenus))
	for _, m := range DefaultMenus {
		menus = append(menus, proto.Clone(m).(*permissionV1.Menu))
	}
	converter.NewMenuPermissionConverter().ComposeMenuPaths(menus)

	byID := make(map[int64]*permissionV1.Menu, len(menus))
	for _, m := range menus {
		byID[m.GetId()] = m
	}
	in := make(map[int64]bool)
	for _, id := range TenantManagerMenuIDs(menus) {
		in[id] = true
	}

	// 仅平台管理员可见的一律不进——其中菜单管理 33、接口管理 34、审计日志 50/51、字典 61
	// 正是手抄清单曾经错误绑定的几行
	for _, id := range []int64{31, 33, 34, 50, 51, 61, 72, 73, 101} {
		assert.Falsef(t, in[id], "菜单 %d（%s）仅平台管理员可见，不应绑给租户管理员", id, byID[id].GetPath())
	}
	// 手抄清单曾漏掉双角色可见的：通知渠道 68（及目录 74）、打印模板 87、工作流、
	// 站内信新建/编辑。（BI 同为双角色但不在种子里——Module 枚举没有 BI 档，见
	// TestDefaultMenusModuleBackfillInvariant；种子里没有的菜单自然不进集合）
	for _, id := range []int64{68, 74, 87, 43, 44, 120, 121, 122} {
		assert.Truef(t, in[id], "菜单 %d（%s）租户管理员可见，应绑给租户管理员", id, byID[id].GetPath())
	}
	for id := range in {
		for parent := byID[id].GetParentId(); parent != 0; parent = byID[parent].GetParentId() {
			assert.Truef(t, in[parent], "菜单 %d 进了租户管理员集合，父目录 %d 却没进", id, parent)
		}
	}
}
