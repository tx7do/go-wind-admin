package service

// AdminPortalService 的 SQLite 端到端测试。
//
// GetNavigation / GetMyPermissionCode 是"角色→权限→菜单"授权链的门户出口：
//   - 权限码链路：user.roleIds → role_permission → permission.code；
//   - 导航链路：user.roleIds → role_permission → permission_menu.full_path
//     （授权存全路径快照，免疫菜单重建换 id）→ 反解菜单 id → 菜单树；
//   - 套餐白名单：租户 plan_id → plan_module 白名单 → 递归过滤菜单树。
// 全部经真实 repo + SQLite，种子按上述链路直插 ent。

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	entMenu "go-wind-admin/app/admin/service/internal/data/ent/menu"
	entPlanModule "go-wind-admin/app/admin/service/internal/data/ent/planmodule"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

// portalEnv 门户测试环境：svc 全量真 repo 装配，userRepo 用既有桩。
type portalEnv struct {
	svc       *AdminPortalService
	stub      *userProfileUserRepoStub
	entClient *ent.Client
	ctx       context.Context
	sysCtx    context.Context
}

func newPortalEnvForTest(t *testing.T) *portalEnv {
	t.Helper()
	entCrudClient := enttest.NewEntClientForTest(t)
	client := entCrudClient.Client()
	stub := &userProfileUserRepoStub{}
	svc := &AdminPortalService{
		log:            bLogger.NewHelper(bLogger.NopLogger()),
		menuRepo:       data.NewMenuRepoForTest(entCrudClient),
		roleRepo:       data.NewRoleRepoForTest(entCrudClient),
		userRepo:       stub,
		permissionRepo: data.NewPermissionRepoForTest(entCrudClient),
		planModuleRepo: data.NewPlanModuleRepoForTest(entCrudClient),
		tenantRepo:     data.NewTenantRepoForTest(entCrudClient),
	}
	return &portalEnv{
		svc:       svc,
		stub:      stub,
		entClient: client,
		ctx:       auth.NewContext(enttest.NewSystemContext(context.Background()), &authenticationV1.UserTokenPayload{UserId: 9, TenantId: trans.Ptr(int64(7))}),
		sysCtx:    enttest.NewSystemContext(context.Background()),
	}
}

// seedPortalNavData 种子完整导航链路数据，返回（角色ID, 权限ID）。
func (e *portalEnv) seedPortalNavData(t *testing.T) (int64, int64) {
	t.Helper()

	// 菜单：根目录 + 子菜单（full path 由 parent 链推导）
	root, err := e.entClient.Menu.Create().
		SetName("仪表盘").
		SetPath("/dashboard").
		SetType(entMenu.TypeCatalog).
		SetStatus(entMenu.StatusOn).
		Save(e.sysCtx)
	require.NoError(t, err)

	child, err := e.entClient.Menu.Create().
		SetName("分析页").
		SetPath("/analytics").
		SetParentID(root.ID).
		SetType(entMenu.TypeMenu).
		SetStatus(entMenu.StatusOn).
		Save(e.sysCtx)
	require.NoError(t, err)

	// 按钮子节点（导航装配应剔除）
	_, err = e.entClient.Menu.Create().
		SetName("按钮").
		SetPath("/dashboard/create").
		SetParentID(root.ID).
		SetType(entMenu.TypeButton).
		SetStatus(entMenu.StatusOn).
		Save(e.sysCtx)
	require.NoError(t, err)

	// 角色 + 权限 + 绑定链
	role, err := e.entClient.Role.Create().
		SetName("测试角色").
		SetCode("test-role").
		Save(e.sysCtx)
	require.NoError(t, err)

	perm, err := e.entClient.Permission.Create().
		SetName("分析页权限").
		SetCode("sys:analytics:view").
		Save(e.sysCtx)
	require.NoError(t, err)

	_, err = e.entClient.RolePermission.Create().
		SetRoleID(role.ID).
		SetPermissionID(perm.ID).
		Save(e.sysCtx)
	require.NoError(t, err)

	// 权限-菜单绑定存全路径快照（授权身份键）。只绑叶子一行：导航装配应
	// 自动补全祖先目录（issue #30，expandMenuAncestorIDs）——此前须连带父
	// 目录一起绑，否则 id__in 平铺过滤下 BuildTree 把子页当孤儿丢弃。
	for _, fp := range []string{"/analytics"} {
		_, err = e.entClient.PermissionMenu.Create().
			SetPermissionID(perm.ID).
			SetFullPath(fp).
			Save(e.sysCtx)
		require.NoError(t, err)
	}

	_ = child
	return role.ID, perm.ID
}

// TestAdminPortal_GetMyPermissionCode 权限码链路：角色绑定 → 权限码回读 +
// 操作人 hidden_fields 透传。
func TestAdminPortal_GetMyPermissionCode(t *testing.T) {
	env := newPortalEnvForTest(t)
	roleID, _ := env.seedPortalNavData(t)
	env.stub.getUserResult = &identityV1.User{Id: trans.Ptr(int64(9)), RoleIds: []int64{roleID}}

	resp, err := env.svc.GetMyPermissionCode(env.ctx, &emptypb.Empty{})
	require.NoError(t, err, "权限码查询应成功")
	require.Contains(t, resp.GetCodes(), "sys:analytics:view", "绑定链路上的权限码应回读")
}

// TestAdminPortal_GetMyPermissionCode_UserMissing 查无此人的错误包装。
func TestAdminPortal_GetMyPermissionCode_UserMissing(t *testing.T) {
	env := newPortalEnvForTest(t)
	env.stub.getUserErr = context.DeadlineExceeded

	_, err := env.svc.GetMyPermissionCode(env.ctx, &emptypb.Empty{})
	require.Error(t, err, "查用户失败应上抛包装错误")
}

// TestAdminPortal_GetNavigation 导航装配全链路：只装授权过的菜单、剔除按钮、
// 只装 ON 状态，层级保持（根目录 → 子菜单）。
func TestAdminPortal_GetNavigation(t *testing.T) {
	env := newPortalEnvForTest(t)
	roleID, _ := env.seedPortalNavData(t)
	env.stub.getUserResult = &identityV1.User{Id: trans.Ptr(int64(9)), RoleIds: []int64{roleID}}

	// 平台管理员（tenant=0）不做套餐过滤——导航装配链路本身用这个口径测。
	adminCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 9, IsPlatformAdmin: trans.Ptr(true)})
	resp, err := env.svc.GetNavigation(adminCtx, &emptypb.Empty{})
	require.NoError(t, err, "导航装配应成功")

	items := resp.GetItems()
	require.Len(t, items, 1, "应只装配授权链路上的根菜单")
	root := items[0]
	require.Equal(t, "/dashboard", root.GetPath())
	require.Len(t, root.GetChildren(), 1, "按钮应被剔除、子菜单保留")
	require.Equal(t, "/analytics", root.GetChildren()[0].GetPath())
}

// TestAdminPortal_GetNavigation_PlatformAdminNoFilter 平台管理员（tenant=0）
// 不做套餐过滤，看到全部授权菜单。
func TestAdminPortal_GetNavigation_PlatformAdminNoFilter(t *testing.T) {
	env := newPortalEnvForTest(t)
	roleID, _ := env.seedPortalNavData(t)
	env.stub.getUserResult = &identityV1.User{Id: trans.Ptr(int64(9)), RoleIds: []int64{roleID}}

	adminCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 9, IsPlatformAdmin: trans.Ptr(true)})
	resp, err := env.svc.GetNavigation(adminCtx, &emptypb.Empty{})
	require.NoError(t, err)
	require.Len(t, resp.GetItems(), 1)
}

// TestAdminPortal_GetNavigation_TenantWithoutPlan 租户无套餐（plan_id 空/0）
// → 导航清空（无任何模块权限语义）。
func TestAdminPortal_GetNavigation_TenantWithoutPlan(t *testing.T) {
	env := newPortalEnvForTest(t)
	roleID, _ := env.seedPortalNavData(t)
	env.stub.getUserResult = &identityV1.User{Id: trans.Ptr(int64(9)), RoleIds: []int64{roleID}}

	// 租户 7 未种子套餐 → filterMenusByPlanWhitelist 应清空
	resp, err := env.svc.GetNavigation(env.ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.Empty(t, resp.GetItems(), "无套餐租户的导航应为空")
}

// TestAdminPortal_GetNavigation_TenantWithPlanWhitelist 有套餐的租户：白名单内
// module 的菜单保留、白名单外整枝剔除、未归类 module 放行。
func TestAdminPortal_GetNavigation_TenantWithPlanWhitelist(t *testing.T) {
	env := newPortalEnvForTest(t)

	// 种子：租户 7 + 套餐 + 白名单 [DASHBOARD, SYSTEM]
	plan, err := env.entClient.Plan.Create().
		SetName("基础套餐").
		Save(env.sysCtx)
	require.NoError(t, err)
	tenantRow, err := env.entClient.Tenant.Create().
		SetName("租户七").
		SetPlanID(plan.ID).
		Save(env.sysCtx)
	require.NoError(t, err)
	for _, m := range []entPlanModule.Module{entPlanModule.ModuleDashboard, entPlanModule.ModuleSystem} {
		_, err = env.entClient.PlanModule.Create().
			SetPlanID(plan.ID).
			SetModule(m).
			Save(env.sysCtx)
		require.NoError(t, err)
	}

	// 菜单：白名单内（DASHBOARD）、白名单外（AI 整枝）、未归类（nil 放行）
	for _, m := range []struct {
		path   string
		module *entMenu.Module
	}{
		{path: "/dashboard", module: trans.Ptr(entMenu.ModuleDashboard)},
		{path: "/ai", module: trans.Ptr(entMenu.ModuleAi)},
		{path: "/notice", module: nil},
	} {
		b := env.entClient.Menu.Create().
			SetName(m.path).
			SetPath(m.path).
			SetType(entMenu.TypeMenu).
			SetStatus(entMenu.StatusOn)
		if m.module != nil {
			b.SetModule(*m.module)
		}
		_, err = b.Save(env.sysCtx)
		require.NoError(t, err, "种子菜单 %s 应写入成功", m.path)
	}

	// 授权：把三个菜单全绑给角色（角色绑定经 permission_menu 快照）
	perm, err := env.entClient.Permission.Create().
		SetName("全部菜单").
		SetCode("sys:all").
		Save(env.sysCtx)
	require.NoError(t, err)
	role, err := env.entClient.Role.Create().
		SetName("全菜单角色").
		SetCode("all-role").
		Save(env.sysCtx)
	require.NoError(t, err)
	_, err = env.entClient.RolePermission.Create().
		SetRoleID(role.ID).
		SetPermissionID(perm.ID).
		Save(env.sysCtx)
	require.NoError(t, err)
	for _, p := range []string{"/dashboard", "/ai", "/notice"} {
		_, err = env.entClient.PermissionMenu.Create().
			SetPermissionID(perm.ID).
			SetFullPath(p).
			Save(env.sysCtx)
		require.NoError(t, err)
	}
	// 操作人租户必须与种子租户一致（自增 id，不一定是 7）
	tenantCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 9, TenantId: trans.Ptr(tenantRow.ID)})
	env.stub.getUserResult = &identityV1.User{Id: trans.Ptr(int64(9)), RoleIds: []int64{role.ID}}

	resp, err := env.svc.GetNavigation(tenantCtx, &emptypb.Empty{})
	require.NoError(t, err)

	var paths []string
	for _, item := range resp.GetItems() {
		paths = append(paths, item.GetPath())
	}
	require.Contains(t, paths, "/dashboard", "白名单内模块应保留")
	require.Contains(t, paths, "/notice", "未归类 module 应放行")
	require.NotContains(t, paths, "/ai", "白名单外模块应整枝剔除")
}

// TestAdminPortal_FillRouteItem fillRouteItem 纯函数面：OFF 菜单与按钮剔除、
// 子级递归。
func TestAdminPortal_FillRouteItem(t *testing.T) {
	env := newPortalEnvForTest(t)

	items := []*permissionV1.Menu{
		{Path: trans.Ptr("/on"), Status: permissionV1.Menu_ON.Enum(), Type: permissionV1.Menu_MENU.Enum()},
		{Path: trans.Ptr("/off"), Status: permissionV1.Menu_OFF.Enum(), Type: permissionV1.Menu_MENU.Enum()},
		{Path: trans.Ptr("/btn"), Status: permissionV1.Menu_ON.Enum(), Type: permissionV1.Menu_BUTTON.Enum()},
		{Path: trans.Ptr("/parent"), Status: permissionV1.Menu_ON.Enum(), Type: permissionV1.Menu_CATALOG.Enum(),
			Children: []*permissionV1.Menu{
				{Path: trans.Ptr("/parent/child"), Status: permissionV1.Menu_ON.Enum(), Type: permissionV1.Menu_MENU.Enum()},
			}},
	}

	routes := env.svc.fillRouteItem(items)
	require.Len(t, routes, 2, "OFF 与按钮应剔除")
	require.Equal(t, "/on", routes[0].GetPath())
	require.Equal(t, "/parent", routes[1].GetPath())
	require.Len(t, routes[1].GetChildren(), 1, "子级应递归装配")

	require.Nil(t, env.svc.fillRouteItem(nil), "空输入返回 nil")
}

// TestAdminPortal_MenuListToQueryString 查询串构造：id__in JSON 数组 +
// type 过滤（按钮含/不含）+ ON 状态。
func TestAdminPortal_MenuListToQueryString(t *testing.T) {
	env := newPortalEnvForTest(t)

	q := env.svc.menuListToQueryString([]int64{3, 5}, true)
	require.Contains(t, q, `"id__in"`)
	require.Contains(t, q, `[\"3\", \"5\"]`)
	require.Contains(t, q, "BUTTON")

	q = env.svc.menuListToQueryString([]int64{3}, false)
	require.Contains(t, q, `"type__not"`, "非按钮模式应排除按钮")
	require.Contains(t, q, "BUTTON")
}

// TestAdminPortal_GetNavigation_LeafWithoutAncestorAutoIncluded 钉住 issue #30
// 语义：角色只授权叶子（未连带父目录）时，导航自动补全祖先目录并正确挂载叶子
// （expandMenuAncestorIDs 在 ON 菜单全集的 parent 链上展开）。旧语义是孤儿被
// BuildTree 丢弃、导航为空，靠"叶子授权须连带父目录"的约定绕过。
func TestAdminPortal_GetNavigation_LeafWithoutAncestorAutoIncluded(t *testing.T) {
	env := newPortalEnvForTest(t)

	// 只种一个带父的子菜单 + 只授权叶子
	root, err := env.entClient.Menu.Create().
		SetName("目录").
		SetPath("/parent-dir").
		SetType(entMenu.TypeCatalog).
		SetStatus(entMenu.StatusOn).
		Save(env.sysCtx)
	require.NoError(t, err)
	_, err = env.entClient.Menu.Create().
		SetName("叶子").
		SetPath("/leaf").
		SetParentID(root.ID).
		SetType(entMenu.TypeMenu).
		SetStatus(entMenu.StatusOn).
		Save(env.sysCtx)
	require.NoError(t, err)

	perm, err := env.entClient.Permission.Create().
		SetName("叶子权限").
		SetCode("sys:leaf").
		Save(env.sysCtx)
	require.NoError(t, err)
	role, err := env.entClient.Role.Create().
		SetName("只授权叶子").
		SetCode("leaf-role").
		Save(env.sysCtx)
	require.NoError(t, err)
	_, err = env.entClient.RolePermission.Create().
		SetRoleID(role.ID).
		SetPermissionID(perm.ID).
		Save(env.sysCtx)
	require.NoError(t, err)
	_, err = env.entClient.PermissionMenu.Create().
		SetPermissionID(perm.ID).
		SetFullPath("/leaf"). // 绝对路径子菜单的身份键=自身 path（不做父链拼接）
		Save(env.sysCtx)
	require.NoError(t, err)

	env.stub.getUserResult = &identityV1.User{Id: trans.Ptr(int64(9)), RoleIds: []int64{role.ID}}
	adminCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 9, IsPlatformAdmin: trans.Ptr(true)})

	resp, err := env.svc.GetNavigation(adminCtx, &emptypb.Empty{})
	require.NoError(t, err)
	items := resp.GetItems()
	require.Len(t, items, 1, "祖先目录自动补全后，目录是唯一根")
	require.Equal(t, "/parent-dir", items[0].GetPath())
	require.Len(t, items[0].GetChildren(), 1, "叶子挂载在自动补全的目录下")
	require.Equal(t, "/leaf", items[0].GetChildren()[0].GetPath())
}
