package constants

// RouteAuthority 路由（URL 路径）→ 进入该页面所需的权限码（角色码与权限码的混合数组，
// 与三端路由 meta.authority 同构；空列表 = 登录即可访问）。
//
// 这是「谁能看到/进入哪个页面」的唯一事实源：三端静态路由（react 的
// src/router/modules、vue-element 与 vue-vben 的 router/routes/modules）和
// DefaultMenus 的 Authority 都是它的镜像，由 scripts/check-route-authority.mjs
// 对照校验、--write 回写。新增页面先在这里登记再跑校验器——不要在四份副本里各写一遍。
//
// 约束（校验器与 route_authority_test.go 强制）：
//   - 权限码必须是 permission.go 里已声明的系统权限码（System*PermissionCode）；
//   - 三端路由模块里的每个路由都必须在这里登记，未登记即校验失败；
//   - 各端 URL 写法不同的路由经 RoutePathAliases 归一，这里登记的是规范路径。
//
// 注意语义：
//   - 路由过滤按整棵子树生效——父路由受限时，子路由即使登记为开放也不可达（校验器对这类路由给出提示）；
//   - 「开放」在镜像里是省略 authority，不是写空数组——空数组在 vue 两端的语义是谁都看不见。
//
// 排版约定：每个路径一行、按路径排序、值按 gofmt 对齐——scripts/check-route-authority.mjs
// 按行解析并逐字节比对这份排版；新增条目后跑 `gofmt -w` 本文件，再跑
// `node scripts/check-route-authority.mjs` 确认仍是规范排版。
var RouteAuthority = map[string][]string{
	"/ai":                                 {},
	"/ai/agents":                          {},
	"/ai/chat":                            {},
	"/ai/knowledge":                       {"sys:platform_admin"},
	"/ai/providers":                       {"sys:platform_admin"},
	"/ai/query":                           {"sys:platform_admin"},
	"/ai/usage":                           {},
	"/analytics":                          {"sys:platform_admin", "sys:tenant_manager"},
	"/bi":                                 {"sys:platform_admin", "sys:tenant_manager"},
	"/bi/dashboard":                       {"sys:platform_admin", "sys:tenant_manager"},
	"/bi/designer":                        {"sys:platform_admin", "sys:tenant_manager"},
	"/bi/manage":                          {"sys:platform_admin", "sys:tenant_manager"},
	"/dashboard":                          {"sys:platform_admin", "sys:tenant_manager"},
	"/inbox":                              {},
	"/internal-message":                   {"sys:platform_admin", "sys:tenant_manager"},
	"/internal-message/categories":        {"sys:platform_admin"},
	"/internal-message/messages":          {"sys:platform_admin", "sys:tenant_manager"},
	"/internal-message/messages/create":   {"sys:platform_admin", "sys:tenant_manager"},
	"/internal-message/messages/edit/:id": {"sys:platform_admin", "sys:tenant_manager"},
	"/log":                                {"sys:platform_admin"},
	"/log/api-audit-logs":                 {"sys:platform_admin"},
	"/log/data-access-audit-logs":         {"sys:platform_admin"},
	"/log/login-audit-logs":               {"sys:platform_admin"},
	"/log/operation-audit-logs":           {"sys:platform_admin"},
	"/log/permission-audit-logs":          {"sys:platform_admin"},
	"/log/policy-evaluation-logs":         {"sys:platform_admin"},
	"/log/redis-cache-monitor":            {"sys:platform_admin"},
	"/notification":                       {"sys:platform_admin", "sys:tenant_manager"},
	"/notification/channels":              {"sys:platform_admin", "sys:tenant_manager"},
	"/notification/deliveries":            {"sys:platform_admin"},
	"/notification/rules":                 {"sys:platform_admin"},
	"/notification/templates":             {"sys:platform_admin"},
	"/opm":                                {"sys:platform_admin", "sys:tenant_manager"},
	"/opm/org-units":                      {"sys:platform_admin", "sys:tenant_manager"},
	"/opm/positions":                      {"sys:platform_admin", "sys:tenant_manager"},
	"/opm/users":                          {"sys:platform_admin", "sys:tenant_manager"},
	"/opm/users/detail/:id":               {"sys:platform_admin", "sys:tenant_manager"},
	"/permission":                         {"sys:platform_admin", "sys:tenant_manager"},
	"/permission/apis":                    {"sys:platform_admin"},
	"/permission/codes":                   {"sys:platform_admin"},
	"/permission/menus":                   {"sys:platform_admin"},
	"/permission/roles":                   {"sys:platform_admin", "sys:tenant_manager"},
	"/profile":                            {},
	"/system":                             {"sys:platform_admin", "sys:tenant_manager"},
	"/system/access-keys":                 {"sys:platform_admin"},
	"/system/configs":                     {"sys:platform_admin"},
	"/system/dict":                        {"sys:platform_admin"},
	"/system/files":                       {"sys:platform_admin", "sys:tenant_manager"},
	"/system/languages":                   {"sys:platform_admin"},
	"/system/login-policies":              {"sys:platform_admin"},
	"/system/monitor-alerts":              {"sys:platform_admin"},
	"/system/online-sessions":             {"sys:platform_admin"},
	"/system/print-templates":             {"sys:platform_admin", "sys:tenant_manager"},
	"/system/scripts":                     {"sys:platform_admin"},
	"/system/server-monitor":              {"sys:platform_admin"},
	"/system/tasks":                       {"sys:platform_admin", "sys:tenant_manager"},
	"/tenant":                             {"sys:platform_admin"},
	"/tenant/members":                     {"sys:platform_admin"},
	"/tenant/plans":                       {"sys:platform_admin"},
	"/workflow":                           {"sys:platform_admin", "sys:tenant_manager"},
	"/workflow/approval-center":           {"sys:platform_admin", "sys:tenant_manager"},
	"/workflow/leave-demo":                {"sys:platform_admin", "sys:tenant_manager"},
	"/workspace":                          {"sys:platform_admin", "sys:tenant_manager"},
}

// RoutePathAliases 各端 URL 写法与规范路径不同的同一页面：别名 → RouteAuthority 的规范路径。
// 例：react 把分析页/工作台嵌在 /dashboard 下，vue 两端与菜单种子是 /analytics、/workspace。
var RoutePathAliases = map[string]string{
	"/dashboard/analytics":    "/analytics",
	"/dashboard/workspace":    "/workspace",
	"/internal-message/inbox": "/inbox",
	"/opm/profile":            "/profile",
}
