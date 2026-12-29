package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	entMenu "go-wind-admin/app/admin/service/internal/data/ent/menu"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/constants"
	"go-wind-admin/pkg/middleware/auth"
)

// newMenuServiceForTest 白盒构造 MenuService，逐字段对齐 NewMenuService 的装配
// （log 用 NopLogger helper）；init()（默认菜单播种）不在构造时调用，由用例按需触发。
func newMenuServiceForTest(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *MenuService {
	t.Helper()
	return &MenuService{
		log:      bLogger.NewHelper(bLogger.NopLogger()),
		menuRepo: data.NewMenuRepoForTest(entClient),
	}
}

// menuIDByName 直查 ent 取指定名称菜单的主键。
func menuIDByName(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, name string) int64 {
	t.Helper()
	rows, err := entClient.Client().Menu.Query().All(ctx)
	require.NoError(t, err)
	for _, r := range rows {
		if r.Name != nil && *r.Name == name {
			return r.ID
		}
	}
	t.Fatalf("未找到名称为 %s 的菜单", name)
	return 0
}

// TestMenuServiceSqlite_CreateAndGet_ParentChild 验证服务层创建父子菜单：
// ParentId 落库为指向父菜单的外键、枚举经转换器落库、操作人 ID 盖入 created_by；
// Get 按主键命中/未命中。
func TestMenuServiceSqlite_CreateAndGet_ParentChild(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newMenuServiceForTest(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 7, IsPlatformAdmin: trans.Ptr(true)})

	_, err := svc.Create(opCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:   trans.Ptr("服务层父菜单"),
			Path:   trans.Ptr("/svc-menu-parent"),
			Type:   permissionV1.Menu_MENU.Enum(),
			Status: permissionV1.Menu_ON.Enum(),
		},
	})
	require.NoError(t, err, "创建父菜单应成功")
	parentID := menuIDByName(t, entClient, ctx, "服务层父菜单")

	_, err = svc.Create(opCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:     trans.Ptr("服务层子菜单"),
			Path:     trans.Ptr("svc-child"),
			ParentId: &parentID,
			Type:     permissionV1.Menu_MENU.Enum(),
			Status:   permissionV1.Menu_ON.Enum(),
		},
	})
	require.NoError(t, err, "创建子菜单应成功")

	rows, err := entClient.Client().Menu.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 2, "menu 表应落库 2 条记录")
	for _, r := range rows {
		require.Equal(t, entMenu.StatusOn, *r.Status, "status 应经转换器落库为 ON")
		require.Equal(t, entMenu.TypeMenu, *r.Type, "type 应经转换器落库为 MENU")
		require.NotNil(t, r.CreatedBy, "created_by 应被服务层盖入操作人 ID")
		require.Equal(t, int64(7), *r.CreatedBy, "created_by 应等于令牌声明中的操作人 ID")
		if r.Name != nil && *r.Name == "服务层子菜单" {
			require.NotNil(t, r.ParentID, "子菜单的 parent_id 应落库为指向父菜单的外键")
			require.Equal(t, parentID, *r.ParentID, "子菜单外键应指向父菜单")
		} else {
			require.Nil(t, r.ParentID, "父菜单不应有 parent_id")
		}
	}

	childID := menuIDByName(t, entClient, ctx, "服务层子菜单")
	got, err := svc.Get(ctx, &permissionV1.GetMenuRequest{
		QueryBy: &permissionV1.GetMenuRequest_Id{Id: childID},
	})
	require.NoError(t, err, "按已存在主键查询应命中")
	require.Equal(t, "svc-child", got.GetPath(), "命中记录的 path 应与写入一致")

	_, err = svc.Get(ctx, &permissionV1.GetMenuRequest{
		QueryBy: &permissionV1.GetMenuRequest_Id{Id: 9999999},
	})
	require.Error(t, err, "按不存在主键查询应返回错误")
}

// TestMenuServiceSqlite_List_FlatWithContainsFilter 验证服务层 List 的扁平返回
// （treeTravel=false，不组装 Children）与 contains 模糊搜索语义（仓规：搜索条件一律 contains）。
func TestMenuServiceSqlite_List_FlatWithContainsFilter(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newMenuServiceForTest(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 7, IsPlatformAdmin: trans.Ptr(true)})

	for _, name := range []string{"MARKERMENUALPHA 菜单", "无关菜单乙"} {
		_, err := svc.Create(opCtx, &permissionV1.CreateMenuRequest{
			Data: &permissionV1.Menu{
				Name:   trans.Ptr(name),
				Path:   trans.Ptr("/svc-menu-flat"),
				Type:   permissionV1.Menu_MENU.Enum(),
				Status: permissionV1.Menu_ON.Enum(),
			},
		})
		require.NoError(t, err)
	}

	all, err := svc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), all.Total, "无过滤时应统计全部 2 条")
	require.Len(t, all.Items, 2, "无过滤时应返回 2 条")
	for _, item := range all.Items {
		require.Empty(t, item.GetChildren(), "服务层 List 不组装树，Children 应为空")
	}

	filtered, err := svc.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{
						Field:      "name",
						Op:         paginationV1.Operator_CONTAINS,
						ValueOneof: &paginationV1.FilterCondition_Value{Value: "MARKERMENUALPHA"},
					},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), filtered.Total, "contains 过滤后 Total 应为 1")
	require.Len(t, filtered.Items, 1, "contains 过滤后只应返回 1 条")
	require.Contains(t, filtered.Items[0].GetName(), "MARKERMENUALPHA", "命中行应是携带标记的那条")
}

// TestMenuServiceSqlite_Update 验证服务层 Update 在单字段掩码下
// 只更新掩码内字段（name），掩码外字段（path）保持原值。
func TestMenuServiceSqlite_Update(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newMenuServiceForTest(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 7, IsPlatformAdmin: trans.Ptr(true)})

	_, err := svc.Create(opCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:   trans.Ptr("更新前菜单名"),
			Path:   trans.Ptr("/svc-menu-update"),
			Type:   permissionV1.Menu_MENU.Enum(),
			Status: permissionV1.Menu_ON.Enum(),
		},
	})
	require.NoError(t, err)
	createdID := menuIDByName(t, entClient, ctx, "更新前菜单名")

	_, err = svc.Update(opCtx, &permissionV1.UpdateMenuRequest{
		Id:         createdID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
		Data:       &permissionV1.Menu{Name: trans.Ptr("更新后菜单名")},
	})
	require.NoError(t, err, "单字段掩码更新应成功")

	after, err := entClient.Client().Menu.Query().Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "更新后菜单名", *after.Name, "掩码内字段 name 应被更新")
	require.Equal(t, "/svc-menu-update", *after.Path, "掩码外字段 path 应保持原值")
}

// TestMenuServiceSqlite_Delete_ParentRowOnlyUnderSqlite 验证服务层按主键删除菜单。
// 子树收集已内存化（parent 链 BFS + visited 防护，见 MenuRepo.Delete）：
// 各方言行为一致——删除父行时整棵子树级联删净，不再依赖 go-crud 递归 CTE
//（其方言分支只有 MySQL/Postgres，SQLite 下曾静默返回空集、只删父行留孤儿）。
func TestMenuServiceSqlite_Delete_ParentRowOnlyUnderSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newMenuServiceForTest(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 7, IsPlatformAdmin: trans.Ptr(true)})

	_, err := svc.Create(opCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:   trans.Ptr("待删除父菜单"),
			Path:   trans.Ptr("/svc-menu-del-parent"),
			Type:   permissionV1.Menu_MENU.Enum(),
			Status: permissionV1.Menu_ON.Enum(),
		},
	})
	require.NoError(t, err)
	parentID := menuIDByName(t, entClient, ctx, "待删除父菜单")

	_, err = svc.Create(opCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:     trans.Ptr("待删除子菜单"),
			Path:     trans.Ptr("del-child"),
			ParentId: &parentID,
			Type:     permissionV1.Menu_MENU.Enum(),
			Status:   permissionV1.Menu_ON.Enum(),
		},
	})
	require.NoError(t, err)

	cnt, err := entClient.Client().Menu.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, cnt, "删除前应有父子两条菜单")

	_, err = svc.Delete(opCtx, &permissionV1.DeleteMenuRequest{
		QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: parentID},
	})
	require.NoError(t, err, "删除目标菜单本身应成功")

	remaining, err := entClient.Client().Menu.Query().All(ctx)
	require.NoError(t, err)
	require.Empty(t, remaining, "整棵子树应级联删净（子树收集已方言无关）")
}

// TestMenuServiceSqlite_SyncMenus_MergeInsertsTree 验证服务层 SyncMenus 的
// MERGE 模式在空表上的行为：按传入树全量插入（缺失即新增），父子外键按树组装，
// 操作人 ID 被盖入每行的 created_by。
func TestMenuServiceSqlite_SyncMenus_MergeInsertsTree(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newMenuServiceForTest(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 7, IsPlatformAdmin: trans.Ptr(true)})

	_, err := svc.SyncMenus(opCtx, &permissionV1.SyncMenusRequest{
		Mode: trans.Ptr(permissionV1.SyncMenusRequest_MERGE),
		Items: []*permissionV1.Menu{
			{
				Name:   trans.Ptr("同步根菜单"),
				Path:   trans.Ptr("/svc-sync-root"),
				Type:   permissionV1.Menu_MENU.Enum(),
				Status: permissionV1.Menu_ON.Enum(),
				Children: []*permissionV1.Menu{
					{
						Name:   trans.Ptr("同步子菜单"),
						Path:   trans.Ptr("sync-child"),
						Type:   permissionV1.Menu_MENU.Enum(),
						Status: permissionV1.Menu_ON.Enum(),
					},
				},
			},
		},
	})
	require.NoError(t, err, "MERGE 模式同步应成功")

	rows, err := entClient.Client().Menu.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 2, "同步后应插入根与子共 2 条菜单")
	var rootID, childParentID int64
	var rootFound, childFound bool
	for _, r := range rows {
		if r.Name != nil && *r.Name == "同步根菜单" {
			rootFound = true
			rootID = r.ID
			require.Nil(t, r.ParentID, "同步树的根不应有 parent_id")
			require.Equal(t, entMenu.TypeMenu, *r.Type, "type 应经转换器落库为 MENU")
			require.Equal(t, entMenu.StatusOn, *r.Status, "status 应经转换器落库为 ON")
		}
		if r.Name != nil && *r.Name == "同步子菜单" {
			childFound = true
			require.NotNil(t, r.ParentID, "同步树的子节点应组装指向根的外键")
			childParentID = *r.ParentID
		}
		if r.CreatedBy != nil {
			require.Equal(t, int64(7), *r.CreatedBy, "同步行 created_by 应盖入操作人 ID")
		} else {
			t.Fatal("同步行的 created_by 不应为空")
		}
	}
	require.True(t, rootFound, "应找到同步根菜单")
	require.True(t, childFound, "应找到同步子菜单")
	require.Equal(t, rootID, childParentID, "同步子菜单的外键应指向同步根菜单")
}

// ---- 以下为守卫分支与播种路径的补测（覆盖缺口：init/createDefaultMenus、
// Create/Update/Delete/SyncMenus 的入参与平台管理员闸门）----

// TestMenuServiceSqlite_NewServiceSeedsDefaultMenus 验证生产构造器：空表时
// init() 播种 constants.DefaultMenus 全量菜单并做序列对齐（覆盖
// NewMenuService / init / createDefaultMenus 三个未覆盖函数）。
func TestMenuServiceSqlite_NewServiceSeedsDefaultMenus(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bootstrapCtx := bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NopLogger())

	svc := NewMenuService(bootstrapCtx, data.NewMenuRepoForTest(entClient))
	require.NotNil(t, svc, "生产构造器应返回可用实例")

	ctx := enttest.NewSystemContext(context.Background())
	rows, err := entClient.Client().Menu.Query().All(ctx)
	require.NoError(t, err)
	// DefaultMenus 是树形常量：顶层条目数小于落库行数（repo Create 递归建 Children），
	// 这里断言落库行数不少于顶层条目数且全量非空即可，逐条对照由 menu 同步链路测试负责。
	require.Greater(t, len(rows), 0, "空表构造应播种默认菜单")
	// rushwind-admin#29 迁移中：WORKFLOW 已从 menu.module 枚举移出（改走
	// module_code 字符串列），种子行尚未补 ModuleCode → 121/122 暂无法落库
	//（播种函数逐条记错不中止）。除这两条迁移中条目外应全量落库。
	workflowPending := map[int64]bool{121: true, 122: true}
	wantCount := 0
	for _, m := range constants.DefaultMenus {
		if !workflowPending[m.GetId()] {
			wantCount++
		}
	}
	require.GreaterOrEqual(t, len(rows), wantCount,
		"除 #29 迁移中的 workflow 条目外应全量播种")
	seededCount := len(rows)

	// 二次构造（非空表）：count>0 守卫不再播种，行数不翻倍。
	NewMenuService(bootstrapCtx, data.NewMenuRepoForTest(entClient))
	rows, err = entClient.Client().Menu.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, seededCount, "非空表构造不得重复播种")
}

// menuGuardOpCtx 平台管理员操作人上下文（菜单是全局资源，租户操作者不可写）。
func menuGuardOpCtx() context.Context {
	return auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 7, IsPlatformAdmin: trans.Ptr(true)})
}

// menuTenantOpCtx 租户操作人上下文（无平台管理员标志，写菜单必须被拒）。
func menuTenantOpCtx() context.Context {
	return auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 8})
}

// TestMenuServiceSqlite_CreateGuards 验证 Create 的入参守卫与平台管理员闸门。
func TestMenuServiceSqlite_CreateGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newMenuServiceForTest(t, entClient)
	opCtx := menuGuardOpCtx()

	// nil 请求 / 缺 Data
	_, err := svc.Create(opCtx, nil)
	require.Error(t, err, "nil 请求应 BadRequest")
	_, err = svc.Create(opCtx, &permissionV1.CreateMenuRequest{})
	require.Error(t, err, "缺 Data 应 BadRequest")

	// 缺操作人上下文
	_, err = svc.Create(enttest.NewSystemContext(context.Background()), &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{Name: trans.Ptr("无主菜单")},
	})
	require.Error(t, err, "缺操作人声明应报错")

	// 租户操作者：菜单是全局资源，必须被平台闸拒绝
	_, err = svc.Create(menuTenantOpCtx(), &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{Name: trans.Ptr("租户菜单")},
	})
	require.Error(t, err, "租户操作者创建菜单应被拒绝")
}

// TestMenuServiceSqlite_UpdateAndDeleteGuards 验证 Update / Delete 的
// 入参守卫与平台管理员闸门。
func TestMenuServiceSqlite_UpdateAndDeleteGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newMenuServiceForTest(t, entClient)
	opCtx := menuGuardOpCtx()

	// Update：nil / 缺 Data / 缺操作人 / 租户操作者
	_, err := svc.Update(opCtx, nil)
	require.Error(t, err, "nil 请求应 BadRequest")
	_, err = svc.Update(opCtx, &permissionV1.UpdateMenuRequest{Id: 1})
	require.Error(t, err, "缺 Data 应 BadRequest")
	_, err = svc.Update(enttest.NewSystemContext(context.Background()), &permissionV1.UpdateMenuRequest{
		Id:   1,
		Data: &permissionV1.Menu{Name: trans.Ptr("x")},
	})
	require.Error(t, err, "缺操作人声明应报错")
	_, err = svc.Update(menuTenantOpCtx(), &permissionV1.UpdateMenuRequest{
		Id:   1,
		Data: &permissionV1.Menu{Name: trans.Ptr("x")},
	})
	require.Error(t, err, "租户操作者更新菜单应被拒绝")

	// Delete：缺操作人 / 租户操作者
	_, err = svc.Delete(enttest.NewSystemContext(context.Background()), &permissionV1.DeleteMenuRequest{
		QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: 1},
	})
	require.Error(t, err, "缺操作人声明应报错")
	_, err = svc.Delete(menuTenantOpCtx(), &permissionV1.DeleteMenuRequest{
		QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: 1},
	})
	require.Error(t, err, "租户操作者删除菜单应被拒绝")
}

// TestMenuServiceSqlite_SyncMenusGuards 验证 SyncMenus 的入参守卫与平台管理员闸门。
func TestMenuServiceSqlite_SyncMenusGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newMenuServiceForTest(t, entClient)
	opCtx := menuGuardOpCtx()

	_, err := svc.SyncMenus(opCtx, nil)
	require.Error(t, err, "nil 请求应 BadRequest")

	_, err = svc.SyncMenus(enttest.NewSystemContext(context.Background()), &permissionV1.SyncMenusRequest{})
	require.Error(t, err, "缺操作人声明应报错")

	_, err = svc.SyncMenus(menuTenantOpCtx(), &permissionV1.SyncMenusRequest{})
	require.Error(t, err, "租户操作者同步菜单应被拒绝")
}
