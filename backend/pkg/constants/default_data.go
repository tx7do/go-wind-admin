package constants

import (
	"strconv"
	"strings"
	"time"

	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	biV1 "go-wind-admin/api/gen/go/bi/service/v1"
	configV1 "go-wind-admin/api/gen/go/config/service/v1"
	dictV1 "go-wind-admin/api/gen/go/dict/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
	printV1 "go-wind-admin/api/gen/go/print/service/v1"
)

const (
	// DefaultAdminUserName 系统初始化默认管理员用户名
	DefaultAdminUserName = "admin"

	// DefaultUserPassword 系统初始化默认密码（管理员与普通用户统一，须满足
	// 口令复杂度策略（go-utils/password）：≥8位且至少3类字符——种子凭证经 prepareCredential
	// 入库时会做复杂度校验，不达标会被拒、初始化半途而废，admin 从此无法登录）
	DefaultUserPassword = "Abcd@1234"

	// PlatformTenantID 平台管理员租户ID
	PlatformTenantID = int64(0)
)

// DefaultPermissionGroups 系统初始化默认权限组数据
var DefaultPermissionGroups = []*permissionV1.PermissionGroup{
	{
		//Id:        trans.Ptr(uint32(1)),
		Name:      trans.Ptr("系统管理"),
		Path:      trans.Ptr("/"),
		Module:    trans.Ptr(SystemPermissionModule),
		SortOrder: trans.Ptr(uint32(1)),
		Status:    trans.Ptr(permissionV1.PermissionGroup_ON),
	},
	{
		//Id:        trans.Ptr(uint32(2)),
		ParentId:  trans.Ptr(int64(1)),
		Name:      trans.Ptr("系统权限"),
		Path:      trans.Ptr("/1/2/"),
		Module:    trans.Ptr(SystemPermissionModule),
		SortOrder: trans.Ptr(uint32(1)),
		Status:    trans.Ptr(permissionV1.PermissionGroup_ON),
	},
	{
		//Id:        trans.Ptr(uint32(3)),
		ParentId:  trans.Ptr(int64(1)),
		Name:      trans.Ptr("租户管理"),
		Path:      trans.Ptr("/1/3/"),
		Module:    trans.Ptr(SystemPermissionModule),
		SortOrder: trans.Ptr(uint32(2)),
		Status:    trans.Ptr(permissionV1.PermissionGroup_ON),
	},
	{
		//Id:        trans.Ptr(uint32(4)),
		ParentId:  trans.Ptr(int64(1)),
		Name:      trans.Ptr("审计管理"),
		Path:      trans.Ptr("/1/4/"),
		Module:    trans.Ptr(SystemPermissionModule),
		SortOrder: trans.Ptr(uint32(3)),
		Status:    trans.Ptr(permissionV1.PermissionGroup_ON),
	},
	{
		//Id:        trans.Ptr(uint32(5)),
		ParentId:  trans.Ptr(int64(1)),
		Name:      trans.Ptr("安全策略"),
		Path:      trans.Ptr("/1/5/"),
		Module:    trans.Ptr(SystemPermissionModule),
		SortOrder: trans.Ptr(uint32(4)),
		Status:    trans.Ptr(permissionV1.PermissionGroup_ON),
	},
}

// TenantManagerDeniedApiPrefixes 租户管理员模板权限的端点黑名单（path 前缀匹配）。
//
// 语义：租户管理员（sys:tenant_manager 模板权限）= 全部端点 − 平台专属端点。
// 旧种子曾按硬编码 id 段（1..128）表达同一意图，但接口 id 自旧实现起就按 map
// 随机序发放、接口表也从 136 条长到 280+ 条，id 段早已退化为"随机子集抽签"；
// 改为按 path 前缀（身份键的一部分，免疫 id 与顺序）显式声明。
//
// 黑名单口径 = 菜单种子（DefaultMenus）里 Authority 仅 sys:platform_admin 的域：
// 租户管理/套餐计费、权限管理（角色管理除外，/roles 不在列）、审计日志族、
// 通知域管理页、系统管理域的平台专属页（字典/登录策略/参数/脚本/在线会话/
// AK/SK/服务器监控/监控告警/Redis 监控/系统任务巡检）、AI 平台页
// （模型提供商/智能问数）。
//
// 注意：新增端点默认对租户管理员模板可见（fail-open，与旧种子"全集减黑名单"
// 的意图一致）；平台专属新端点务必把前缀加进这里。
var TenantManagerDeniedApiPrefixes = []string{
	"/admin/v1/tenants",                     // 租户管理（含 :exists/:with-admin）
	"/admin/v1/plans",                       // 套餐
	"/admin/v1/plan-modules",                // 套餐模块白名单
	"/admin/v1/plan-quotas",                 // 套餐配额
	"/admin/v1/permissions",                 // 权限点管理
	"/admin/v1/perm-codes",                  // 权限码
	"/admin/v1/permission-groups",           // 权限分组
	"/admin/v1/menus",                       // 菜单管理
	"/admin/v1/apis",                        // 接口管理
	"/admin/v1/login-audit-logs",            // 登录审计
	"/admin/v1/api-audit-logs",              // 接口审计
	"/admin/v1/operation-audit-logs",        // 操作审计
	"/admin/v1/permission-audit-logs",       // 权限审计
	"/admin/v1/data-access-audit-logs",      // 数据访问审计
	"/admin/v1/policy-evaluation-logs",      // 策略评估日志
	"/admin/v1/notification-rules",          // 通知路由规则
	"/admin/v1/notification-templates",      // 通知模板
	"/admin/v1/notification-deliveries",     // 投递台账
	"/admin/v1/dict",                        // 字典管理
	"/admin/v1/login-policies",              // 登录策略
	"/admin/v1/configs",                     // 系统参数
	"/admin/v1/access-keys",                 // AK/SK
	"/admin/v1/scripts",                     // 脚本管理
	"/admin/v1/script",                      // 脚本运行时（exec 等）
	"/admin/v1/online-session",              // 在线会话
	"/admin/v1/server-monitor",              // 服务器监控
	"/admin/v1/monitor-alert-rules",         // 监控告警规则（含 :evaluate）
	"/admin/v1/redis-cache-monitor",         // Redis 缓存监控
	"/admin/v1/system-tasks",                // 系统级常驻任务巡检
	"/admin/v1/backup-archives",             // 平台逻辑备份档案（防租户枚举/下载全平台灾备包）
	"/admin/v1/ai/providers",                // AI 模型提供商
	"/admin/v1/ai/query",                    // 智能问数（SQL 直触全平台原生表）
}

// IsTenantManagerDeniedApiPath 判定端点是否在租户管理员模板黑名单内（path 前缀匹配）。
func IsTenantManagerDeniedApiPath(path string) bool {
	for _, p := range TenantManagerDeniedApiPrefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// DefaultPermissions 系统初始化默认权限数据。
//
// 模板权限（平台管理员/租户管理员）的 MenuIds/ApiIds 不再硬编码 id——id 是
// 顺序产物不是身份：超管的菜单/端点集在播种期动态取"当前全量"；租户管理员的
// 菜单集按路由权限契约 RouteAuthority 推导（constants.TenantManagerMenuIDs：登记为
// 开放或含 sys:tenant_manager 的菜单），端点集按 TenantManagerDeniedApiPrefixes 黑名单
// 过滤。解析逻辑见 permission_service.createDefaultPermissions。
// 新增左侧菜单因此只需：DefaultMenus 加一行 + RouteAuthority 登记（校验器会比对两者）。
var DefaultPermissions = []*permissionV1.Permission{
	{
		Name:        trans.Ptr("访问后台"),
		Description: trans.Ptr("允许用户访问系统后台管理界面"),
		GroupName:   trans.Ptr("系统权限"),
		Code:        trans.Ptr(SystemAccessBackendPermissionCode),
		Status:      trans.Ptr(permissionV1.Permission_ON),
	},
	{
		Name:        trans.Ptr("平台管理员权限"),
		Description: trans.Ptr("拥有系统所有功能的操作权限，可管理租户、用户、角色及所有资源"),
		GroupName:   trans.Ptr("系统权限"),
		Code:        trans.Ptr(SystemPlatformAdminPermissionCode),
		Status:      trans.Ptr(permissionV1.Permission_ON),
		// MenuIds/ApiIds 播种期动态填充：全部当前菜单 + 全部当前端点。
		// 后台左侧菜单读的是「角色 → 权限 → sys_permission_menus」这条链
		//（GetNavigation 无超管绕过），DefaultMenus 新增行即自动跟上，
		// 不再需要同步维护这份清单；已部署实例的权限行早已存在、这段不会再跑，
		// 新菜单须在「权限管理」里勾上。
	},
	{
		Name:        trans.Ptr("租户管理员权限"),
		Description: trans.Ptr("拥有租户内所有功能的操作权限，可管理用户、角色及租户内所有资源"),
		GroupName:   trans.Ptr("租户管理"),
		Code:        trans.Ptr(SystemTenantManagerPermissionCode),
		Status:      trans.Ptr(permissionV1.Permission_ON),
		// 菜单集播种期按 RouteAuthority 推导（constants.TenantManagerMenuIDs），不在这里
		// 手抄 id；端点集 = 全部端点 − TenantManagerDeniedApiPrefixes。
	},

	{
		Name:        trans.Ptr("管理租户"),
		Description: trans.Ptr("允许创建/修改/删除租户"),
		GroupName:   trans.Ptr("租户管理"),
		Code:        trans.Ptr(SystemManageTenantsPermissionCode),
		Status:      trans.Ptr(permissionV1.Permission_ON),
	},
	{
		Name:        trans.Ptr("查看审计日志"),
		Description: trans.Ptr("允许查看系统操作日志"),
		GroupName:   trans.Ptr("审计管理"),
		Code:        trans.Ptr(SystemAuditLogsPermissionCode),
		Status:      trans.Ptr(permissionV1.Permission_ON),
	},
}

// DefaultRoles 系统初始化默认角色数据。
// 权限引用按 code（稳定键）而非 id——id 是播种顺序产物；角色播种前权限必已
// 播种（wiring 时序保证），解析逻辑见 role_service.createDefaultRoles。
var DefaultRoles = []*permissionV1.Role{
	{
		//Id:          trans.Ptr(uint32(1)),
		Name:        trans.Ptr(DefaultPlatformAdminRoleName),
		Code:        trans.Ptr(PlatformAdminRoleCode),
		Status:      trans.Ptr(permissionV1.Role_ON),
		Description: trans.Ptr("拥有系统所有功能的操作权限，可管理租户、用户、角色及所有资源"),
		IsProtected: trans.Ptr(true),
		Type:        trans.Ptr(permissionV1.Role_SYSTEM),
		SortOrder:   trans.Ptr(uint32(1)),
	},
	{
		//Id:          trans.Ptr(uint32(2)),
		Name:        trans.Ptr(DefaultTenantManagerRoleName + "模板"),
		Code:        trans.Ptr(TenantAdminTemplateRoleCode),
		Status:      trans.Ptr(permissionV1.Role_ON),
		Description: trans.Ptr("租户管理员角色，拥有租户内所有功能的操作权限，可管理用户、角色及租户内所有资源"),
		IsProtected: trans.Ptr(true),
		Type:        trans.Ptr(permissionV1.Role_TEMPLATE),
		SortOrder:   trans.Ptr(uint32(2)),
	},
}

// DefaultRolePermissionCodes 默认角色关联的权限 code 集合（与 DefaultRoles 按
// Role.Code 对应）。旧版按权限 id（1,2,4 / 1,3）引用——那只在"权限恰好按切片序
// 落 1..5"时碰巧成立；code 是权限的稳定键。
var DefaultRolePermissionCodes = map[string][]string{
	PlatformAdminRoleCode: {
		SystemAccessBackendPermissionCode,
		SystemPlatformAdminPermissionCode,
		SystemManageTenantsPermissionCode,
	},
	TenantAdminTemplateRoleCode: {
		SystemAccessBackendPermissionCode,
		SystemTenantManagerPermissionCode,
	},
}

// DefaultRoleMetadata 系统初始化默认角色元数据
var DefaultRoleMetadata = []*permissionV1.RoleMetadata{
	{
		//Id:              trans.Ptr(uint32(1)),
		RoleId:          trans.Ptr(int64(1)),
		IsTemplate:      trans.Ptr(false),
		TemplateVersion: trans.Ptr(int32(1)),
		Scope:           permissionV1.RoleMetadata_PLATFORM.Enum(),
		SyncPolicy:      permissionV1.RoleMetadata_AUTO.Enum(),
	},
	{
		//Id:              trans.Ptr(uint32(2)),
		RoleId:          trans.Ptr(int64(2)),
		IsTemplate:      trans.Ptr(true),
		TemplateFor:     trans.Ptr(TenantAdminRoleCode),
		TemplateVersion: trans.Ptr(int32(1)),
		Scope:           permissionV1.RoleMetadata_TENANT.Enum(),
		SyncPolicy:      permissionV1.RoleMetadata_AUTO.Enum(),
	},
}

// DefaultUsers 系统初始化默认用户数据
var DefaultUsers = []*identityV1.User{
	{
		//Id:       trans.Ptr(uint32(1)),
		TenantId: trans.Ptr(int64(0)),
		Username: trans.Ptr(DefaultAdminUserName),
		Realname: trans.Ptr("喵个咪"),
		Nickname: trans.Ptr("鹳狸猿"),
		Region:   trans.Ptr("中国"),
		Email:    trans.Ptr("admin@gmail.com"),
	},
}

// DefaultUserCredentials 系统初始化默认用户凭证数据
var DefaultUserCredentials = []*authenticationV1.UserCredential{
	{
		UserId:         trans.Ptr(int64(1)),
		TenantId:       trans.Ptr(int64(0)),
		IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
		Identifier:     trans.Ptr(DefaultAdminUserName),
		CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
		Credential:     trans.Ptr(DefaultUserPassword),
		IsPrimary:      trans.Ptr(true),
		Status:         authenticationV1.UserCredential_ENABLED.Enum(),
	},
}

// DefaultUserRoles 系统初始化默认用户角色关系数据
var DefaultUserRoles = []*permissionV1.UserRole{
	{
		UserId:    trans.Ptr(int64(1)),
		TenantId:  trans.Ptr(int64(0)),
		RoleId:    trans.Ptr(int64(1)),
		IsPrimary: trans.Ptr(true),
		Status:    permissionV1.UserRole_ACTIVE.Enum(),
	},
}

// DefaultMemberships 系统初始化默认用户成员关系数据
var DefaultMemberships = []*identityV1.Membership{
	{
		UserId:    trans.Ptr(int64(1)),
		TenantId:  trans.Ptr(int64(0)),
		Status:    identityV1.Membership_ACTIVE.Enum(),
		IsPrimary: trans.Ptr(true),
		RoleIds:   []int64{1},
	},
}

// DefaultLanguages 系统初始化默认语言数据
var DefaultLanguages = []*dictV1.Language{
	{LanguageCode: trans.Ptr("zh-CN"), LanguageName: trans.Ptr("中文（简体）"), NativeName: trans.Ptr("简体中文"), IsDefault: trans.Ptr(true), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(0)},
	{LanguageCode: trans.Ptr("zh-TW"), LanguageName: trans.Ptr("中文（繁体）"), NativeName: trans.Ptr("繁體中文"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("en-US"), LanguageName: trans.Ptr("英语"), NativeName: trans.Ptr("English"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(1)},
	{LanguageCode: trans.Ptr("ja-JP"), LanguageName: trans.Ptr("日语"), NativeName: trans.Ptr("日本語"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("ko-KR"), LanguageName: trans.Ptr("韩语"), NativeName: trans.Ptr("한국어"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("es-ES"), LanguageName: trans.Ptr("西班牙语"), NativeName: trans.Ptr("Español"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("fr-FR"), LanguageName: trans.Ptr("法语"), NativeName: trans.Ptr("Français"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("ar-SA"), LanguageName: trans.Ptr("阿拉伯语"), NativeName: trans.Ptr("العربية"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("de-DE"), LanguageName: trans.Ptr("德语"), NativeName: trans.Ptr("Deutsch"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("pt-BR"), LanguageName: trans.Ptr("葡萄牙语"), NativeName: trans.Ptr("Português"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("ru-RU"), LanguageName: trans.Ptr("俄语"), NativeName: trans.Ptr("Русский"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("vi-VN"), LanguageName: trans.Ptr("越南语"), NativeName: trans.Ptr("Tiếng Việt"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("th-TH"), LanguageName: trans.Ptr("泰语"), NativeName: trans.Ptr("ไทย"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
	{LanguageCode: trans.Ptr("id-ID"), LanguageName: trans.Ptr("印尼语"), NativeName: trans.Ptr("Bahasa Indonesia"), IsDefault: trans.Ptr(false), IsEnabled: trans.Ptr(true), SortOrder: trans.Uint32(100)},
}

// ComponentToModule 根据前端组件路径前缀推断所属业务功能模块。
// 用于默认菜单和存量菜单的 module 字段回填（套餐白名单依赖此字段过滤）。
// catalog 容器节点（component 为 "BasicLayout" 或空）返回 UNSPECIFIED，不参与白名单过滤。
func ComponentToModule(component string) identityV1.Module {
	// react 端页面目录用连字符（app/internal-message/），种子与另两端用下划线
	// （app/internal_message/）——同一页面按"哪端最后跑菜单同步"落不同拼写，
	// module 因此漂成 NULL（notification_domain_design.md §6 决策点 10 的 A 方案
	// 归一化变体：不登记第二套前缀，前缀匹配前先统一连字符→下划线）。
	component = strings.ReplaceAll(component, "-", "_")
	switch {
	case component == "BasicLayout" || component == "":
		return identityV1.Module_MODULE_UNSPECIFIED
	case len(component) >= 10 && component[:10] == "dashboard/":
		return identityV1.Module_DASHBOARD
	case len(component) >= 8 && component[:8] == "app/opm/":
		return identityV1.Module_OPM
	case len(component) >= 26 && component[:26] == "app/system/print_template/":
		return identityV1.Module_PRINT
	case len(component) >= 11 && component[:11] == "app/system/":
		return identityV1.Module_SYSTEM
	case len(component) >= 9 && component[:9] == "app/dict/":
		return identityV1.Module_DICT
	case len(component) >= 11 && component[:11] == "app/tenant/":
		return identityV1.Module_TENANT
	case len(component) >= 15 && component[:15] == "app/permission/":
		return identityV1.Module_PERMISSION
	case len(component) >= 8 && component[:8] == "app/log/":
		return identityV1.Module_LOG
	case len(component) >= 21 && component[:21] == "app/internal_message/":
		return identityV1.Module_INTERNAL_MESSAGE
	case len(component) >= 9 && component[:9] == "app/file/":
		return identityV1.Module_FILE
	case len(component) >= 9 && component[:9] == "app/task/":
		return identityV1.Module_TASK
	case len(component) >= 7 && component[:7] == "app/ai/":
		return identityV1.Module_AI
	case len(component) >= 13 && component[:13] == "app/workflow/":
		return identityV1.Module_WORKFLOW
	default:
		return identityV1.Module_MODULE_UNSPECIFIED
	}
}

// DefaultMenus 系统初始化默认菜单数据
var DefaultMenus = []*permissionV1.Menu{
	{
		Id:        trans.Ptr(int64(1)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("Dashboard"),
		Path:      trans.Ptr("/dashboard"),
		Component: trans.Ptr("BasicLayout"),
		Status:    permissionV1.Menu_ON.Enum(),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(4)),
			Title:     trans.Ptr("page.dashboard.title"),
			Icon:      trans.Ptr("lucide:database"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(2)),
		ParentId:  trans.Ptr(int64(1)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("Analytics"),
		Path:      trans.Ptr("/analytics"),
		Component: trans.Ptr("dashboard/analytics/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(1)),
			Title:     trans.Ptr("page.dashboard.analytics"),
			Icon:      trans.Ptr("lucide:area-chart"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
			AffixTab:  trans.Ptr(true),
		},
	},
	{
		Id:        trans.Ptr(int64(103)),
		ParentId:  trans.Ptr(int64(1)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("Workspace"),
		Path:      trans.Ptr("/workspace"),
		Component: trans.Ptr("dashboard/workspace/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(2)),
			Title:     trans.Ptr("page.dashboard.workspace"),
			Icon:      trans.Ptr("lucide:armchair"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},

	{
		Id:        trans.Ptr(int64(3)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("Profile"),
		Path:      trans.Ptr("/profile"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:      trans.Ptr("menu.profile.settings"),
			HideInMenu: trans.Ptr(true),
		},
	},
	{
		Id:        trans.Ptr(int64(4)),
		ParentId:  trans.Ptr(int64(3)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("ProfilePage"),
		Path:      trans.Ptr("/profile"),
		Component: trans.Ptr("app/opm/user/profile/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:      trans.Ptr("menu.profile.settings"),
			Icon:       trans.Ptr("lucide:user-pen"),
			HideInMenu: trans.Ptr(true),
		},
	},

	{
		Id:        trans.Ptr(int64(5)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("Inbox"),
		Path:      trans.Ptr("/inbox"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:      trans.Ptr("menu.profile.internalMessage"),
			HideInMenu: trans.Ptr(true),
		},
	},
	{
		Id:        trans.Ptr(int64(6)),
		ParentId:  trans.Ptr(int64(5)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("InboxPage"),
		Path:      trans.Ptr("/inbox"),
		Component: trans.Ptr("app/internal_message/inbox/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:      trans.Ptr("menu.profile.internalMessage"),
			Icon:       trans.Ptr("lucide:message-circle-more"),
			HideInMenu: trans.Ptr(true),
		},
	},

	{
		Id:        trans.Ptr(int64(10)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("TenantManagement"),
		Path:      trans.Ptr("/tenant"),
		Redirect:  trans.Ptr("/tenant/members"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(50)),
			Title:     trans.Ptr("menu.tenant.moduleName"),
			Icon:      trans.Ptr("lucide:building-2"),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(11)),
		ParentId:  trans.Ptr(int64(10)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("TenantMemberManagement"),
		Path:      trans.Ptr("members"),
		Component: trans.Ptr("app/tenant/tenant/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(1)),
			Title:     trans.Ptr("menu.tenant.member"),
			Icon:      trans.Ptr("lucide:store"),
			Authority: []string{"sys:platform_admin"},
			AffixTab:  trans.Ptr(true),
		},
	},
	{
		Id:        trans.Ptr(int64(12)),
		ParentId:  trans.Ptr(int64(10)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("PlanManagement"),
		Path:      trans.Ptr("plans"),
		Component: trans.Ptr("app/tenant/plan/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(2)),
			Title:     trans.Ptr("menu.tenant.plan"),
			Icon:      trans.Ptr("lucide:package"),
			Authority: []string{"sys:platform_admin"},
		},
	},

	{
		Id:        trans.Ptr(int64(20)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("OrganizationalPersonnelManagement"),
		Path:      trans.Ptr("/opm"),
		Redirect:  trans.Ptr("/opm/users"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(60)),
			Title:     trans.Ptr("menu.opm.moduleName"),
			Icon:      trans.Ptr("lucide:users"),
			KeepAlive: trans.Ptr(true),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(21)),
		ParentId:  trans.Ptr(int64(20)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("OrgUnitManagement"),
		Path:      trans.Ptr("org-units"),
		Component: trans.Ptr("app/opm/org_unit/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(1)),
			Title:     trans.Ptr("menu.opm.orgUnit"),
			Icon:      trans.Ptr("lucide:network"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(22)),
		ParentId:  trans.Ptr(int64(20)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("PositionManagement"),
		Path:      trans.Ptr("positions"),
		Component: trans.Ptr("app/opm/position/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(2)),
			Title:     trans.Ptr("menu.opm.position"),
			Icon:      trans.Ptr("lucide:briefcase"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(23)),
		ParentId:  trans.Ptr(int64(20)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("UserManagement"),
		Path:      trans.Ptr("users"),
		Component: trans.Ptr("app/opm/user/list/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(3)),
			Title:     trans.Ptr("menu.opm.user"),
			Icon:      trans.Ptr("lucide:user"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(24)),
		ParentId:  trans.Ptr(int64(20)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("UserDetail"),
		Path:      trans.Ptr("users/detail/:id"),
		Component: trans.Ptr("app/opm/user/detail/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:      trans.Ptr("menu.opm.userDetail"),
			Authority:  []string{"sys:platform_admin", "sys:tenant_manager"},
			HideInMenu: trans.Ptr(true),
		},
	},

	{
		Id:        trans.Ptr(int64(30)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("PermissionManagement"),
		Path:      trans.Ptr("/permission"),
		Redirect:  trans.Ptr("/permission/codes"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(70)),
			Title:     trans.Ptr("menu.permission.moduleName"),
			Icon:      trans.Ptr("lucide:shield-check"),
			KeepAlive: trans.Ptr(true),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(31)),
		ParentId:  trans.Ptr(int64(30)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("PermissionPointManagement"),
		Path:      trans.Ptr("codes"),
		Component: trans.Ptr("app/permission/permission/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.permission.permission"),
			Icon:      trans.Ptr("lucide:key"),
			Order:     trans.Ptr(int32(4)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(32)),
		ParentId:  trans.Ptr(int64(30)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("RoleManagement"),
		Path:      trans.Ptr("roles"),
		Component: trans.Ptr("app/permission/role/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.permission.role"),
			Icon:      trans.Ptr("lucide:shield-user"),
			Order:     trans.Ptr(int32(1)),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(33)),
		ParentId:  trans.Ptr(int64(30)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("MenuManagement"),
		Path:      trans.Ptr("menus"),
		Component: trans.Ptr("app/permission/menu/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.permission.menu"),
			Icon:      trans.Ptr("lucide:square-menu"),
			Order:     trans.Ptr(int32(2)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(34)),
		ParentId:  trans.Ptr(int64(30)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("APIManagement"),
		Path:      trans.Ptr("apis"),
		Component: trans.Ptr("app/permission/api/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.permission.api"),
			Icon:      trans.Ptr("lucide:route"),
			Order:     trans.Ptr(int32(3)),
			Authority: []string{"sys:platform_admin"},
		},
	},

	{
		Id:        trans.Ptr(int64(40)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("InternalMessageManagement"),
		Path:      trans.Ptr("/internal-message"),
		Redirect:  trans.Ptr("/internal-message/messages"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(80)),
			Title:     trans.Ptr("menu.internalMessage.moduleName"),
			Icon:      trans.Ptr("lucide:mails"),
			KeepAlive: trans.Ptr(true),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(41)),
		ParentId:  trans.Ptr(int64(40)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("InternalMessageList"),
		Path:      trans.Ptr("messages"),
		Component: trans.Ptr("app/internal_message/message/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.internalMessage.internalMessage"),
			Icon:      trans.Ptr("lucide:message-circle-more"),
			Order:     trans.Ptr(int32(1)),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(42)),
		ParentId:  trans.Ptr(int64(40)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("InternalMessageCategoryManagement"),
		Path:      trans.Ptr("categories"),
		Component: trans.Ptr("app/internal_message/category/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.internalMessage.internalMessageCategory"),
			Icon:      trans.Ptr("lucide:tags"),
			Order:     trans.Ptr(int32(2)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		// 新建消息：隐藏菜单，入口在消息列表的操作列（三端路由同款 hideInMenu）
		Id:        trans.Ptr(int64(43)),
		ParentId:  trans.Ptr(int64(40)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("InternalMessageCreate"),
		Path:      trans.Ptr("messages/create"),
		Component: trans.Ptr("app/internal_message/message/editor.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:      trans.Ptr("menu.internalMessage.internalMessageCreate"),
			Icon:       trans.Ptr("lucide:pen-line"),
			Order:      trans.Ptr(int32(3)),
			ActivePath: trans.Ptr("/internal-message/messages"),
			HideInMenu: trans.Ptr(true),
			Authority:  []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		// 编辑消息：隐藏菜单，带 :id 参数
		Id:        trans.Ptr(int64(44)),
		ParentId:  trans.Ptr(int64(40)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("InternalMessageEdit"),
		Path:      trans.Ptr("messages/edit/:id"),
		Component: trans.Ptr("app/internal_message/message/editor.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:      trans.Ptr("menu.internalMessage.internalMessageEdit"),
			Icon:       trans.Ptr("lucide:pen-line"),
			Order:      trans.Ptr(int32(4)),
			ActivePath: trans.Ptr("/internal-message/messages"),
			HideInMenu: trans.Ptr(true),
			Authority:  []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},

	{
		Id:        trans.Ptr(int64(50)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("LogAuditManagement"),
		Path:      trans.Ptr("/log"),
		Redirect:  trans.Ptr("/log/login-audit-logs"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(120)),
			Title:     trans.Ptr("menu.log.moduleName"),
			Icon:      trans.Ptr("lucide:scroll-text"),
			KeepAlive: trans.Ptr(true),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(51)),
		ParentId:  trans.Ptr(int64(50)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("LoginAuditLog"),
		Path:      trans.Ptr("login-audit-logs"),
		Component: trans.Ptr("app/log/login_audit_log/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.log.loginAuditLog"),
			Icon:      trans.Ptr("lucide:user-lock"),
			Order:     trans.Ptr(int32(1)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(52)),
		ParentId:  trans.Ptr(int64(50)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("ApiAuditLog"),
		Path:      trans.Ptr("api-audit-logs"),
		Component: trans.Ptr("app/log/api_audit_log/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.log.apiAuditLog"),
			Icon:      trans.Ptr("lucide:file-clock"),
			Order:     trans.Ptr(int32(3)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(53)),
		ParentId:  trans.Ptr(int64(50)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("OperationAuditLog"),
		Path:      trans.Ptr("operation-audit-logs"),
		Component: trans.Ptr("app/log/operation_audit_log/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.log.operationAuditLog"),
			Icon:      trans.Ptr("lucide:file-pen-line"),
			Order:     trans.Ptr(int32(2)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(54)),
		ParentId:  trans.Ptr(int64(50)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("DataAccessAuditLog"),
		Path:      trans.Ptr("data-access-audit-logs"),
		Component: trans.Ptr("app/log/data_access_audit_log/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.log.dataAccessAuditLog"),
			Icon:      trans.Ptr("lucide:database-zap"),
			Order:     trans.Ptr(int32(4)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(55)),
		ParentId:  trans.Ptr(int64(50)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("PermissionAuditLog"),
		Path:      trans.Ptr("permission-audit-logs"),
		Component: trans.Ptr("app/log/permission_audit_log/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.log.permissionAuditLog"),
			Icon:      trans.Ptr("lucide:shield-alert"),
			Order:     trans.Ptr(int32(5)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(56)),
		ParentId:  trans.Ptr(int64(50)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("PolicyEvaluationLog"),
		Path:      trans.Ptr("policy-evaluation-logs"),
		Component: trans.Ptr("app/log/policy_evaluation_log/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.log.policyEvaluationLog"),
			Icon:      trans.Ptr("lucide:gavel"),
			Order:     trans.Ptr(int32(6)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(57)),
		ParentId:  trans.Ptr(int64(130)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("RedisCacheMonitor"),
		Path:      trans.Ptr("redis-cache-monitor"),
		Component: trans.Ptr("app/log/redis_cache_monitor/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.log.redisCacheMonitor"),
			Icon:      trans.Ptr("lucide:database"),
			Order:     trans.Ptr(int32(4)),
			Authority: []string{"sys:platform_admin"},
		},
	},

	{
		Id:        trans.Ptr(int64(60)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("System"),
		Path:      trans.Ptr("/system"),
		Redirect:  trans.Ptr("/system/dict"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(100)),
			Title:     trans.Ptr("menu.system.moduleName"),
			Icon:      trans.Ptr("lucide:settings"),
			KeepAlive: trans.Ptr(true),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(61)),
		ParentId:  trans.Ptr(int64(60)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("DictManagement"),
		Path:      trans.Ptr("dict"),
		Component: trans.Ptr("app/system/dict/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.dict"),
			Icon:      trans.Ptr("lucide:library-big"),
			Order:     trans.Ptr(int32(2)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(62)),
		ParentId:  trans.Ptr(int64(60)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("FileManagement"),
		Path:      trans.Ptr("files"),
		Component: trans.Ptr("app/system/file/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.file"),
			Icon:      trans.Ptr("lucide:folder-open"),
			Order:     trans.Ptr(int32(4)),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(63)),
		ParentId:  trans.Ptr(int64(60)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("TaskManagement"),
		Path:      trans.Ptr("tasks"),
		Component: trans.Ptr("app/system/task/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.task"),
			Icon:      trans.Ptr("lucide:list-todo"),
			Order:     trans.Ptr(int32(6)),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(64)),
		ParentId:  trans.Ptr(int64(60)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("LoginPolicyManagement"),
		Path:      trans.Ptr("login-policies"),
		Component: trans.Ptr("app/system/login_policy/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.loginPolicy"),
			Icon:      trans.Ptr("lucide:shield-x"),
			Order:     trans.Ptr(int32(9)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(65)),
		ParentId:  trans.Ptr(int64(60)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("LanguageManagement"),
		Path:      trans.Ptr("languages"),
		Component: trans.Ptr("app/system/language/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.language"),
			Icon:      trans.Ptr("lucide:globe"),
			Order:     trans.Ptr(int32(3)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(70)),
		ParentId:  trans.Ptr(int64(60)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("AccessKeyManagement"),
		Path:      trans.Ptr("access-keys"),
		Component: trans.Ptr("app/system/access_key/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.accessKeys"),
			Icon:      trans.Ptr("lucide:key-round"),
			Order:     trans.Ptr(int32(8)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(66)),
		ParentId:  trans.Ptr(int64(60)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("ConfigManagement"),
		Path:      trans.Ptr("configs"),
		Component: trans.Ptr("app/system/config/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.config"),
			Icon:      trans.Ptr("lucide:sliders-horizontal"),
			Order:     trans.Ptr(int32(1)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(67)),
		ParentId:  trans.Ptr(int64(60)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("ScriptManagement"),
		Path:      trans.Ptr("scripts"),
		Component: trans.Ptr("app/system/script/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.scripts"),
			Icon:      trans.Ptr("lucide:file-code-2"),
			Order:     trans.Ptr(int32(7)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(69)),
		ParentId:  trans.Ptr(int64(130)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("OnlineSessionManagement"),
		Path:      trans.Ptr("online-sessions"),
		Component: trans.Ptr("app/system/online_session/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.onlineSessions"),
			Icon:      trans.Ptr("lucide:monitor"),
			Order:     trans.Ptr(int32(1)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(71)),
		ParentId:  trans.Ptr(int64(130)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("ServerMonitor"),
		Path:      trans.Ptr("server-monitor"),
		Component: trans.Ptr("app/system/server_monitor/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.serverMonitor"),
			Icon:      trans.Ptr("lucide:server"),
			Order:     trans.Ptr(int32(2)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	// 通知域自成一级菜单。站内信只是本域的一个 INTERNAL 渠道，把渠道/规则/台账挂到
	// /internal-message 下面等于让域挂在它自己的一个叶子渠道下，故与它平级。
	// 组件前缀 app/notification/ 落不进 ComponentToModule 的任何 case ⇒ module 为 NULL，
	// 这是刻意的：套餐白名单对未归类菜单直接放行（filterMenusByPlanWhitelist 的 m.Module == nil
	// 分支），这些页只由 sys:platform_admin 权限码与「角色→权限→菜单」授权把关
	// （订阅页例外：租户级自服数据，Authority 含 sys:tenant_manager，租户闸门走接口模块映射）。
	{
		Id:        trans.Ptr(int64(74)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("NotificationManagement"),
		Path:      trans.Ptr("/notification"),
		Redirect:  trans.Ptr("/notification/channels"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(90)),
			Title:     trans.Ptr("menu.notification.moduleName"),
			Icon:      trans.Ptr("lucide:bell-ring"),
			KeepAlive: trans.Ptr(true),
			// 目录双角色（渠道租户化后租户管理员也要进通知域）；目录内各子页的
			// 实际把关靠各自 Authority + 角色绑定（backend 菜单模式按角色→菜单
			// 绑定过滤，Authority 是声明性元数据）。
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(68)),
		ParentId:  trans.Ptr(int64(74)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("NotificationChannelManagement"),
		Path:      trans.Ptr("channels"),
		Component: trans.Ptr("app/notification/channel/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.notification.channels"),
			Icon:      trans.Ptr("lucide:radio"),
			Order:     trans.Ptr(int32(1)),
			// 渠道租户化：租户管理员自配 WEBHOOK/EXT 渠道，双角色可见（各自只见
			// 自己的行：平台全量、租户 own——隔离在 service 层手动谓词）。
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		// 路由规则（事件 → 渠道 + 同步/异步）：投递时的唯一真相，删一行即停一条路由
		Id:        trans.Ptr(int64(73)),
		ParentId:  trans.Ptr(int64(74)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("NotificationRuleManagement"),
		Path:      trans.Ptr("rules"),
		Component: trans.Ptr("app/notification/rule/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.notification.rules"),
			Icon:      trans.Ptr("lucide:git-branch"),
			Order:     trans.Ptr(int32(3)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		// 投递台账：每次投递一行，是规则 + 渠道配置跑出来的结果，故排在两者之后
		Id:        trans.Ptr(int64(72)),
		ParentId:  trans.Ptr(int64(74)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("NotificationDeliveryManagement"),
		Path:      trans.Ptr("deliveries"),
		Component: trans.Ptr("app/notification/delivery/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.notification.deliveries"),
			Icon:      trans.Ptr("lucide:send"),
			Order:     trans.Ptr(int32(4)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		// 通知模板：可复用的标题/正文占位模板，发送方以 template_code 引用（P3 第二片）
		Id:        trans.Ptr(int64(101)),
		ParentId:  trans.Ptr(int64(74)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("NotificationTemplateManagement"),
		Path:      trans.Ptr("templates"),
		Component: trans.Ptr("app/notification/template/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.notification.templates"),
			Icon:      trans.Ptr("lucide:layout-template"),
			Order:     trans.Ptr(int32(2)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		// 监控告警规则：指标阈值 → 触发通知（联动通知域，平台管理员）
		Id:        trans.Ptr(int64(102)),
		ParentId:  trans.Ptr(int64(130)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("MonitorAlertRule"),
		Path:      trans.Ptr("monitor-alerts"),
		Component: trans.Ptr("app/system/monitor_alert/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.monitorAlerts"),
			Icon:      trans.Ptr("lucide:bell-plus"),
			Order:     trans.Ptr(int32(3)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		// AI 域：对话助手（普通用户）+ 模型提供商管理（平台管理员）。
		// 对话页不加 Authority（登录即可用）；提供商管理只留给平台管理员。
		Id:        trans.Ptr(int64(80)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("AiAssistant"),
		Path:      trans.Ptr("/ai"),
		Redirect:  trans.Ptr("/ai/chat"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(40)),
			Title:     trans.Ptr("menu.ai.moduleName"),
			Icon:      trans.Ptr("lucide:sparkles"),
			KeepAlive: trans.Ptr(true),
		},
	},
	{
		Id:        trans.Ptr(int64(81)),
		ParentId:  trans.Ptr(int64(80)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("AiChat"),
		Path:      trans.Ptr("chat"),
		Component: trans.Ptr("app/ai/chat/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.ai.chat"),
			Icon:      trans.Ptr("lucide:message-circle"),
			Order:     trans.Ptr(int32(1)),
			KeepAlive: trans.Ptr(true),
		},
	},
	{
		// 智能问数：NL→只读 SQL，平台管理员专属（SQL 直触全平台原生表）
		Id:        trans.Ptr(int64(83)),
		ParentId:  trans.Ptr(int64(80)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("AiQuery"),
		Path:      trans.Ptr("query"),
		Component: trans.Ptr("app/ai/query/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.ai.query"),
			Icon:      trans.Ptr("lucide:search-code"),
			Order:     trans.Ptr(int32(2)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(82)),
		ParentId:  trans.Ptr(int64(80)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("AiProviderManagement"),
		Path:      trans.Ptr("providers"),
		Component: trans.Ptr("app/ai/provider/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.ai.providers"),
			Icon:      trans.Ptr("lucide:cpu"),
			Order:     trans.Ptr(int32(6)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		// 知识库（RAG）：与 chat 同级，登录即可用
		Id:        trans.Ptr(int64(84)),
		ParentId:  trans.Ptr(int64(80)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("AiKnowledge"),
		Path:      trans.Ptr("knowledge"),
		Component: trans.Ptr("app/ai/knowledge/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.ai.knowledge"),
			Icon:      trans.Ptr("lucide:book-open"),
			Order:     trans.Ptr(int32(4)),
			KeepAlive: trans.Ptr(true),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		// AI Agent 编排（可视化画布）：登录即可用
		Id:        trans.Ptr(int64(86)),
		ParentId:  trans.Ptr(int64(80)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("AiAgentApps"),
		Path:      trans.Ptr("agents"),
		Component: trans.Ptr("app/ai/agent/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.ai.agents"),
			Icon:      trans.Ptr("lucide:bot"),
			Order:     trans.Ptr(int32(3)),
			KeepAlive: trans.Ptr(true),
		},
	},
	{
		// AI 用量：当前用户 tokens 汇总与流水，登录即可用
		Id:        trans.Ptr(int64(85)),
		ParentId:  trans.Ptr(int64(80)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("AiUsage"),
		Path:      trans.Ptr("usage"),
		Component: trans.Ptr("app/ai/usage/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title: trans.Ptr("menu.ai.usage"),
			Icon:  trans.Ptr("lucide:bar-chart-3"),
			Order: trans.Ptr(int32(5)),
		},
	},
	{
		// 工作流：审批中心（go-wind-flow 引擎集成）+ 请假演示。order=3 紧跟 BI 之后
		Id:        trans.Ptr(int64(120)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("Workflow"),
		Path:      trans.Ptr("/workflow"),
		Redirect:  trans.Ptr("/workflow/approval-center"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(30)),
			Title:     trans.Ptr("page.workflow.title"),
			Icon:      trans.Ptr("lucide:workflow"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(121)),
		ParentId:  trans.Ptr(int64(120)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("WorkflowApprovalCenter"),
		Path:      trans.Ptr("approval-center"),
		Component: trans.Ptr("app/workflow/approval-center.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(1)),
			Title:     trans.Ptr("page.workflow.approvalCenter"),
			Icon:      trans.Ptr("lucide:check-check"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:        trans.Ptr(int64(122)),
		ParentId:  trans.Ptr(int64(120)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("WorkflowLeaveDemo"),
		Path:      trans.Ptr("leave-demo"),
		Component: trans.Ptr("app/workflow/leave-demo.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(2)),
			Title:     trans.Ptr("page.workflow.leaveDemo"),
			Icon:      trans.Ptr("lucide:plane"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		// 打印模板：单据打印设计器的模板管理页（内置模板禁删，可复制派生）
		Id:        trans.Ptr(int64(87)),
		ParentId:  trans.Ptr(int64(60)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("PrintTemplateManagement"),
		Path:      trans.Ptr("print-templates"),
		Component: trans.Ptr("app/system/print_template/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.system.printTemplates"),
			Icon:      trans.Ptr("lucide:printer"),
			Order:     trans.Ptr(int32(5)),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		// 备份档案：平台核心表逻辑备份列表/校验/手动触发/下载/安全删除（仅平台超管）
		Id:        trans.Ptr(int64(88)),
		ParentId:  trans.Ptr(int64(130)),
		Type:      permissionV1.Menu_MENU.Enum(),
		Name:      trans.Ptr("BackupArchiveManagement"),
		Path:      trans.Ptr("backup-archives"),
		Component: trans.Ptr("app/system/backup_archive/index.vue"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.monitor.backupArchives"),
			Icon:      trans.Ptr("lucide:database-backup"),
			Order:     trans.Ptr(int32(5)),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		// 运维监控：在线用户、服务监控、监控告警、Redis 缓存监控
		Id:        trans.Ptr(int64(130)),
		ParentId:  nil,
		Type:      permissionV1.Menu_CATALOG.Enum(),
		Name:      trans.Ptr("MonitorManagement"),
		Path:      trans.Ptr("/monitor"),
		Redirect:  trans.Ptr("/monitor/online-sessions"),
		Component: trans.Ptr("BasicLayout"),
		CreatedAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
		Meta: &permissionV1.MenuMeta{
			Order:     trans.Ptr(int32(110)),
			Title:     trans.Ptr("menu.monitor.moduleName"),
			Icon:      trans.Ptr("lucide:activity"),
			Authority: []string{"sys:platform_admin"},
		},
	},
}

// DefaultConfigs 系统初始化内置平台参数（等保口令策略阈值）。
// 键与默认值单�源定义于本包，保证种子行与 accessor 缺省回退一致；
// 服务启动时按键缺一补一（键已存在、值已被管理员改过的行不覆盖），is_built_in 可改不可删。
var DefaultConfigs = []*configV1.Config{
	{
		Key:       trans.Ptr(ConfigKeyPasswordMinLen),
		Name:      trans.Ptr("Password minimum length"),
		Value:     trans.Ptr(strconv.Itoa(DefaultPasswordMinLen)),
		ValueType: configV1.Config_INT.Enum(),
		IsBuiltIn: trans.Ptr(true),
	},
	{
		Key:       trans.Ptr(ConfigKeyPasswordMaxAgeDays),
		Name:      trans.Ptr("Password maximum age in days (0 disables expiry)"),
		Value:     trans.Ptr(strconv.Itoa(DefaultPasswordMaxAgeDays)),
		ValueType: configV1.Config_INT.Enum(),
		IsBuiltIn: trans.Ptr(true),
	},
	{
		Key:       trans.Ptr(ConfigKeyPasswordHistoryCount),
		Name:      trans.Ptr("Password history retention count (0 disables history check)"),
		Value:     trans.Ptr(strconv.Itoa(DefaultPasswordHistoryCount)),
		ValueType: configV1.Config_INT.Enum(),
		IsBuiltIn: trans.Ptr(true),
	},
}

// DefaultPrintTemplates 内置打印模板种子（基线版式，M1 起用；M2 管理页提供
// "复制内置模板派生本租户行"）。payload 为 go-wind-print 设计器 TemplateData JSON
// （毫米布局），elements 留空——内置行只保证编码/纸张元数据与链路可用，真实版式随 M2 沉淀。
// 启动期按 code 缺一补一（PrintTemplateService.init → SeedDefaults），已存在不覆盖。
var DefaultPrintTemplates = []*printV1.PrintTemplate{
	{
		Code:        trans.Ptr("builtin.generic.a4"),
		Name:        trans.Ptr("通用单据模板（A4）"),
		ResourceKey: trans.Ptr(""),
		Payload: trans.Ptr(`{"unit":"mm","paperSize":"A4","orientation":"portrait","schemaVersion":1,` +
			`"margins":{"top":10,"right":10,"bottom":10,"left":10},` +
			`"header":{"height":10,"elements":[]},"footer":{"height":10,"elements":[]},` +
			`"elements":[],"watermark":{},"guides":[],"name":"页面 1"}`),
		IsBuiltIn:   trans.Ptr(true),
		PaperSize:   trans.Ptr("A4"),
		Orientation: trans.Ptr("portrait"),
		IsEnabled:   trans.Ptr(true),
		SortOrder:   trans.Ptr(uint32(1)),
	},
	{
		Code:        trans.Ptr("builtin.generic.a5"),
		Name:        trans.Ptr("通用单据模板（A5）"),
		ResourceKey: trans.Ptr(""),
		Payload: trans.Ptr(`{"unit":"mm","paperSize":"A5","orientation":"portrait","schemaVersion":1,` +
			`"margins":{"top":8,"right":8,"bottom":8,"left":8},` +
			`"header":{"height":8,"elements":[]},"footer":{"height":8,"elements":[]},` +
			`"elements":[],"watermark":{},"guides":[],"name":"页面 1"}`),
		IsBuiltIn:   trans.Ptr(true),
		PaperSize:   trans.Ptr("A5"),
		Orientation: trans.Ptr("portrait"),
		IsEnabled:   trans.Ptr(true),
		SortOrder:   trans.Ptr(uint32(2)),
	},
	{
		// 用户工牌演示：绑定 system/user 资源（行打印定式的参考样例，
		// 元素 options.formatter 内 {field} 绑定用户行字段）。
		Code:        trans.Ptr("demo.user.badge"),
		Name:        trans.Ptr("用户工牌（A4）"),
		ResourceKey: trans.Ptr("system/user"),
		Payload: trans.Ptr(`{"unit":"mm","paperSize":"A4","orientation":"portrait","schemaVersion":1,` +
			`"margins":{"top":10,"right":10,"bottom":10,"left":10},` +
			`"header":{"height":10,"elements":[]},"footer":{"height":10,"elements":[]},` +
			`"watermark":{},"guides":[],"name":"页面 1","elements":[` +
			`{"id":"el-badge-card","type":"rect","options":{"left":27,"top":30,"width":156,"height":96,"backgroundColor":"#ffffff","borderWidth":0.75,"borderStyle":"solid","borderColor":"#cbd5e1","zIndex":1},"printElementType":{"type":"rect","title":"矩形"}},` +
			`{"id":"el-badge-header","type":"rect","options":{"left":27,"top":30,"width":156,"height":22,"backgroundColor":"#1e3a8a","borderStyle":"none","zIndex":2},"printElementType":{"type":"rect","title":"矩形"}},` +
			`{"id":"el-badge-accent","type":"rect","options":{"left":27,"top":51.5,"width":156,"height":1.5,"backgroundColor":"#3b82f6","borderStyle":"none","zIndex":3},"printElementType":{"type":"rect","title":"矩形"}},` +
			`{"id":"el-badge-footer-bg","type":"rect","options":{"left":27.3,"top":117.5,"width":155.4,"height":8.2,"backgroundColor":"#f8fafc","borderStyle":"none","zIndex":2},"printElementType":{"type":"rect","title":"矩形"}},` +
			`{"id":"el-badge-footer-line","type":"hline","options":{"left":27.3,"top":117.5,"width":155.4,"height":0.5,"borderWidth":0.5,"borderStyle":"solid","borderColor":"#e2e8f0","zIndex":3},"printElementType":{"type":"hline","title":"横线"}},` +
			`{"id":"el-badge-brand","type":"text","options":{"left":36,"top":34,"width":96,"height":8,"formatter":"GoWind Admin","fontSize":16,"fontWeight":"bold","color":"#ffffff","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-subtitle","type":"text","options":{"left":36,"top":42.5,"width":96,"height":6,"formatter":"员工工牌 · STAFF BADGE","fontSize":8.5,"color":"#bfdbfe","textAlign":"left","verticalAlign":"middle","letterSpacing":1,"zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-tag","type":"text","options":{"left":142,"top":37,"width":32,"height":8,"formatter":"正式成员","fontSize":9,"fontWeight":"bold","color":"#dbeafe","textAlign":"center","verticalAlign":"middle","borderWidth":0.5,"borderStyle":"solid","borderColor":"#60a5fa","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-name","type":"text","options":{"left":36,"top":59,"width":96,"height":9,"formatter":"{nickname}","fontSize":18,"fontWeight":"bold","color":"#0f172a","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-handle","type":"text","options":{"left":36,"top":68.5,"width":96,"height":6,"formatter":"@{username}","fontSize":10,"color":"#64748b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-divider","type":"hline","options":{"left":36,"top":76.5,"width":96,"height":0.5,"borderWidth":0.5,"borderStyle":"solid","borderColor":"#e2e8f0","zIndex":3},"printElementType":{"type":"hline","title":"横线"}},` +
			`{"id":"el-badge-l-realname","type":"text","options":{"left":36,"top":80.5,"width":13,"height":6.5,"formatter":"姓名","fontSize":9,"color":"#64748b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-v-realname","type":"text","options":{"left":49,"top":80.5,"width":35,"height":6.5,"formatter":"{realname}","fontSize":9.5,"color":"#1e293b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-l-org","type":"text","options":{"left":86,"top":80.5,"width":13,"height":6.5,"formatter":"组织","fontSize":9,"color":"#64748b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-v-org","type":"text","options":{"left":99,"top":80.5,"width":35,"height":6.5,"formatter":"{orgUnitNames}","fontSize":9.5,"color":"#1e293b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-l-mobile","type":"text","options":{"left":36,"top":89,"width":13,"height":6.5,"formatter":"手机","fontSize":9,"color":"#64748b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-v-mobile","type":"text","options":{"left":49,"top":89,"width":83,"height":6.5,"formatter":"{mobile}","fontSize":9.5,"color":"#1e293b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-l-email","type":"text","options":{"left":36,"top":97.5,"width":13,"height":6.5,"formatter":"邮箱","fontSize":9,"color":"#64748b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-v-email","type":"text","options":{"left":49,"top":97.5,"width":83,"height":6.5,"formatter":"{email}","fontSize":9.5,"color":"#1e293b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-l-created","type":"text","options":{"left":36,"top":106,"width":13,"height":6.5,"formatter":"创建","fontSize":9,"color":"#64748b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-v-created","type":"text","options":{"left":49,"top":106,"width":83,"height":6.5,"formatter":"{createdAt}","fontSize":8.5,"color":"#475569","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-qr-bg","type":"rect","options":{"left":142,"top":61,"width":32,"height":32,"backgroundColor":"#f8fafc","borderWidth":0.5,"borderStyle":"solid","borderColor":"#e2e8f0","zIndex":2},"printElementType":{"type":"rect","title":"矩形"}},` +
			`{"id":"el-badge-qr","type":"qrcode","options":{"left":145,"top":64,"width":26,"height":26,"formatter":"{username}","qrCodeLevel":"M","qrQuietZone":1,"zIndex":4},"printElementType":{"type":"qrcode","title":"二维码"}},` +
			`{"id":"el-badge-qr-tip","type":"text","options":{"left":138,"top":96,"width":40,"height":5.5,"formatter":"扫码核验身份","fontSize":8,"color":"#64748b","textAlign":"center","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-qr-id","type":"text","options":{"left":138,"top":102,"width":40,"height":5.5,"formatter":"ID: {username}","fontSize":7.5,"color":"#94a3b8","textAlign":"center","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-footer-l","type":"text","options":{"left":36,"top":118.5,"width":96,"height":6,"formatter":"请随身佩戴此工牌 · 遗失请及时联系管理员","fontSize":7.5,"color":"#64748b","textAlign":"left","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}},` +
			`{"id":"el-badge-footer-r","type":"text","options":{"left":134,"top":118.5,"width":40,"height":6,"formatter":"GOWIND ADMIN","fontSize":7.5,"fontWeight":"bold","color":"#94a3b8","textAlign":"right","verticalAlign":"middle","zIndex":4},"printElementType":{"type":"text","title":"文本"}}]}`),
		IsBuiltIn:   trans.Ptr(true),
		PaperSize:   trans.Ptr("A4"),
		Orientation: trans.Ptr("portrait"),
		IsEnabled:   trans.Ptr(true),
		SortOrder:   trans.Ptr(uint32(3)),
	},
}

// DefaultNotificationRules 通知路由规则的初始四行。
//
// 它们是 docs/notification_domain_design.md §3.5 那张 Go 静态表（eventChannels +
// asyncDispatchEvents）的平移结果：前两个验证码事件异步（SMTP 往返不该占住 HTTP），
// 渠道测试邮件与站内信同步（前者的产物就是报错原文，后者要在同一趟里回收件行主键）。
//
// INTERNAL_MESSAGE 一行看起来多余（站内信本来就走 INTERNAL 渠道），但它是这条路由的
// 唯一声明处：删掉它，站内信的生产点就会退回"自己 new 收件行、自己推 SSE、不留台账"。
//
// 播种只在 sys_notification_rules 为空表时执行一次（同 DefaultMenus 的 count==0 守卫）：
// 管理员删掉一行是"这个事件不再通知"的决定，重启不该把它复活。代价写在
// service/notification_rule_service.go 的 init 注释里。
var DefaultNotificationRules = []*notificationV1.NotificationRule{
	{
		EventType: notificationV1.EventType_PASSWORD_RESET_CODE.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		IsAsync:   trans.Ptr(true),
		IsEnabled: trans.Ptr(true),
		Remark:    trans.Ptr("找回密码验证码邮件：入队即回“已发送”，不等 SMTP 往返"),
	},
	{
		EventType: notificationV1.EventType_CONTACT_BIND_CODE.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		IsAsync:   trans.Ptr(true),
		IsEnabled: trans.Ptr(true),
		Remark:    trans.Ptr("换绑邮箱验证码邮件：同上"),
	},
	{
		EventType: notificationV1.EventType_CHANNEL_TEST_EMAIL.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		IsAsync:   trans.Ptr(false),
		IsEnabled: trans.Ptr(true),
		Remark:    trans.Ptr("渠道配置测试邮件：这个接口的产物就是投递结论，必须同步"),
	},
	{
		EventType: notificationV1.EventType_INTERNAL_MESSAGE.Enum(),
		Channel:   notificationV1.Channel_INTERNAL.Enum(),
		IsAsync:   trans.Ptr(false),
		IsEnabled: trans.Ptr(true),
		Remark:    trans.Ptr("站内信：收件行主键要在同一趟里回给调用方（SSE 载荷依赖它）"),
	},
}

// DefaultBiDashboards 内置 BI 模板种子（启动期按 code 缺一补一，已存在不覆盖）。
// payload 是设计器（@go-wind/bi-core）schema 的 JSON 原文，服务端不解析。
// 内置行 is_built_in=true：禁删、可复制派生到本租户。
var DefaultBiDashboards = []*biV1.BiDashboard{
	{
		Code:       trans.Ptr("builtin.bi.basic"),
		Name:       trans.Ptr("基础仪表盘模板"),
		Kind:       biV1.BiDashboardKind_TEMPLATE.Enum(),
		Remark:     trans.Ptr("内置基线：一张柱状图，复制后换成自己的数据集即可"),
		ChartCount: trans.Ptr(uint32(1)),
		Payload: trans.Ptr(`{"schemaVersion":2,"name":"builtin.bi.basic",` +
			`"grid":{"columns":12,"rowHeight":80,"gap":8},` +
			`"datasets":[{"id":"ds_sales","name":"月度销售额","type":"static","rows":[` +
			`{"month":"1月","sales":120},{"month":"2月","sales":180},{"month":"3月","sales":150}]}],` +
			`"charts":[{"id":"c_bar","title":"月度销售额","datasetId":"ds_sales","type":"bar",` +
			`"x":0,"y":0,"w":6,"h":4,"encoding":{"dimension":"month","measure":"sales"},` +
			`"aggregation":"sum"}]}`),
		IsBuiltIn: trans.Ptr(true),
		IsEnabled: trans.Ptr(true),
		SortOrder: trans.Ptr(uint32(1)),
	},
}

// DefaultBusinessModules 内置业务模块注册表种子（与 identity.service.v1.Module
// 枚举一一对应）。业务模块 seed 可在 sys_business_modules 同表追加登记自定义
// code 的行（code/name/sort），套餐白名单下拉由注册表读取驱动。
var DefaultBusinessModules = []*identityV1.BusinessModule{
	{Code: trans.Ptr("DASHBOARD"), Name: trans.Ptr("仪表盘"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(1))},
	{Code: trans.Ptr("OPM"), Name: trans.Ptr("组织人员"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(2))},
	{Code: trans.Ptr("SYSTEM"), Name: trans.Ptr("系统管理"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(3))},
	{Code: trans.Ptr("DICT"), Name: trans.Ptr("数据字典"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(4))},
	{Code: trans.Ptr("TENANT"), Name: trans.Ptr("租户管理"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(5))},
	{Code: trans.Ptr("PERMISSION"), Name: trans.Ptr("权限管理"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(6))},
	{Code: trans.Ptr("LOG"), Name: trans.Ptr("日志审计"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(7))},
	{Code: trans.Ptr("INTERNAL_MESSAGE"), Name: trans.Ptr("站内消息"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(8))},
	{Code: trans.Ptr("FILE"), Name: trans.Ptr("文件管理"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(9))},
	{Code: trans.Ptr("TASK"), Name: trans.Ptr("任务管理"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(10))},
	{Code: trans.Ptr("AI"), Name: trans.Ptr("AI 助手"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(11))},
	{Code: trans.Ptr("PRINT"), Name: trans.Ptr("打印模板"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(12))},
	{Code: trans.Ptr("WORKFLOW"), Name: trans.Ptr("工作流"), Status: trans.Ptr("ON"), Sort: trans.Ptr(int32(13))},
}
