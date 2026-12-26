package constants

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
)

// TestComponentToModule 组件路径前缀 → 业务模块的归类必须与登记的前缀表
// 完全一致。该函数用于默认菜单与存量菜单的 module 字段回填，模块白名单
// 依赖该字段过滤租户可见菜单；前缀匹配错位会导致菜单在租户侧整页消失。
func TestComponentToModule(t *testing.T) {
	cases := []struct {
		name      string
		component string
		want      identityV1.Module
	}{
		// catalog 容器节点：不参与白名单过滤
		{"layout container", "BasicLayout", identityV1.Module_MODULE_UNSPECIFIED},
		{"empty component", "", identityV1.Module_MODULE_UNSPECIFIED},

		// 登记过的前缀，路径带具体页面
		{"dashboard page", "dashboard/analytics/index.vue", identityV1.Module_DASHBOARD},
		{"dashboard bare prefix", "dashboard/", identityV1.Module_DASHBOARD},
		{"opm page", "app/opm/user/list/index.vue", identityV1.Module_OPM},
		{"system page", "app/system/config/index.vue", identityV1.Module_SYSTEM},
		{"dict page", "app/dict/entry/index.vue", identityV1.Module_DICT},
		{"tenant page", "app/tenant/tenant/index.vue", identityV1.Module_TENANT},
		{"permission page", "app/permission/menu/index.vue", identityV1.Module_PERMISSION},
		{"log page", "app/log/api_audit_log/index.vue", identityV1.Module_LOG},
		{"log bare prefix", "app/log/", identityV1.Module_LOG},
		{"internal message page", "app/internal_message/inbox/index.vue", identityV1.Module_INTERNAL_MESSAGE},
		{"internal message bare prefix", "app/internal_message/", identityV1.Module_INTERNAL_MESSAGE},
		// react 端页面目录用连字符（app/internal-message/），菜单同步按前端路由
		// 写出的组件路径曾因前缀表只有下划线而让 module 漂成 NULL——
		// 前缀匹配前先归一化连字符→下划线，两侧同归类（决策点 10 方案 A 变体）。
		{"react hyphen dir page", "app/internal-message/inbox/index.vue", identityV1.Module_INTERNAL_MESSAGE},
		{"react hyphen dir bare prefix", "app/internal-message/", identityV1.Module_INTERNAL_MESSAGE},
		{"file page", "app/file/list/index.vue", identityV1.Module_FILE},
		{"task page", "app/task/list/index.vue", identityV1.Module_TASK},

		// 复合前缀：switch 顺序决定归入 system 而非 dict/file/task
		{"system dict page hits system first", "app/system/dict/index.vue", identityV1.Module_SYSTEM},
		{"system file page hits system first", "app/system/file/index.vue", identityV1.Module_SYSTEM},
		{"system task page hits system first", "app/system/task/index.vue", identityV1.Module_SYSTEM},

		// print_template 在 app/system/ 下但有独立归类（PRINT 模块，2026-11-09）
		{"print template page", "app/system/print_template/index.vue", identityV1.Module_PRINT},

		// 工作流（审批中心/请假演示）：页面 2026-12-26 进种子时一并登记，否则 module 落 NULL
		{"workflow page", "app/workflow/approval-center.vue", identityV1.Module_WORKFLOW},
		{"workflow bare prefix", "app/workflow/", identityV1.Module_WORKFLOW},

		// 未登记的前缀 / 前缀变体一律 UNSPECIFIED
		{"unknown top dir", "app/unknown/thing/index.vue", identityV1.Module_MODULE_UNSPECIFIED},
		{"prefix without slash", "app/opm", identityV1.Module_MODULE_UNSPECIFIED},
		{"prefix with extra letter", "app/opmx/user/index.vue", identityV1.Module_MODULE_UNSPECIFIED},
		{"dashboard with suffix letter", "dashboardx/index.vue", identityV1.Module_MODULE_UNSPECIFIED},
		{"case sensitive", "App/OPM/user/index.vue", identityV1.Module_MODULE_UNSPECIFIED},
		{"leading space not trimmed", " app/opm/user/index.vue", identityV1.Module_MODULE_UNSPECIFIED},
		{"plain text", "just-a-name", identityV1.Module_MODULE_UNSPECIFIED},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ComponentToModule(tc.component))
		})
	}
}

// planWhitelistExemptMenuComponents 刻意不归类的菜单组件前缀。
//
// 归不进模块的菜单，module 列落库为 NULL，而 admin_portal_service
// .filterMenusByPlanWhitelist 的 m.Module == nil 分支对 NULL **一律放行**——
// 所以这类页面不是"对租户消失"，而是"绕过套餐，只由权限码把关"。
// 通知域三页管的是平台全局配置与台账，套餐里没有对应模块（也没有 NOTIFICATION
// 枚举值），故走这条路：菜单挂在 sys:platform_admin 下，RPC 侧另有
// service/notification_platform_guard.go 显式拒绝租户。
var planWhitelistExemptMenuComponents = []string{
	"app/notification/",
}

func isPlanWhitelistExemptComponent(component string) bool {
	for _, prefix := range planWhitelistExemptMenuComponents {
		if strings.HasPrefix(component, prefix) {
			return true
		}
	}
	return false
}

// TestDefaultMenusModuleBackfillInvariant 默认菜单种子数据与归类函数的
// 一致性：容器节点必须归为 UNSPECIFIED；非容器菜单要么归入已定义模块（受套餐
// 白名单管控），要么落在豁免清单内且带平台超管权限码（绕过套餐，由授权把关）。
// 清单外出现 UNSPECIFIED 即失败：那等于凭空给所有租户开一个不受套餐管控的页面。
func TestDefaultMenusModuleBackfillInvariant(t *testing.T) {
	for _, menu := range DefaultMenus {
		component := menu.GetComponent()
		module := ComponentToModule(component)
		if component == "" || component == "BasicLayout" {
			assert.Equal(t, identityV1.Module_MODULE_UNSPECIFIED, module,
				"容器菜单 %q 的组件应归为 UNSPECIFIED", component)
			continue
		}
		if module == identityV1.Module_MODULE_UNSPECIFIED {
			assert.True(t, isPlanWhitelistExemptComponent(component),
				"非容器菜单组件 %q 未被 ComponentToModule 登记：module 落库为 NULL，套餐白名单对 NULL 放行（不会过滤掉），"+
					"等于给所有租户开了一个不受套餐管控的页面。请登记前缀，或确认它只由权限码把关后加进 planWhitelistExemptMenuComponents",
				component)
			assert.Contains(t, menu.GetMeta().GetAuthority(), SystemPlatformAdminPermissionCode,
				"豁免套餐白名单的菜单 %q 必须由 %s 权限码兜底授权，否则等于对所有租户开放",
				component, SystemPlatformAdminPermissionCode)
			continue
		}
		_, defined := identityV1.Module_name[int32(module)]
		assert.True(t, defined,
			"菜单组件 %q 归类到未定义模块值 %d", component, module)
	}
}
