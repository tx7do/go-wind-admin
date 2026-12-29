package data

import (
	"context"
	"strconv"
	"testing"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/permissiongroup"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/constants"
	"go-wind-admin/pkg/middleware/auth"
)

// newPermissionGroupRepoSqlite 在给定 enttest client 上白盒构造 PermissionGroupRepo，
// 逐字段复刻 NewPermissionGroupRepo 的 mapper/converter 初始化，再调用 init()。
func newPermissionGroupRepoSqlite(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *PermissionGroupRepo {
	t.Helper()
	repo := &PermissionGroupRepo{
		entClient: entClient,
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		mapper:    mapper.NewCopierMapper[permissionV1.PermissionGroup, ent.PermissionGroup](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.PermissionGroup_Status, permissiongroup.Status](
			permissionV1.PermissionGroup_Status_name, permissionV1.PermissionGroup_Status_value,
		),
	}
	repo.init()
	return repo
}

// TestPermissionGroupRepoSqlite_Create 验证根分组的创建与落库，
// 以及根节点物化路径 "/<id>/" 的计算落库。
func TestPermissionGroupRepoSqlite_Create(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	dto, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:        trans.Ptr("sqlite分组-根"),
			Module:      trans.Ptr("sqlite-module"),
			Status:      permissionV1.PermissionGroup_ON.Enum(),
			Description: trans.Ptr("根分组描述"),
			SortOrder:   trans.Ptr(uint32(3)),
		},
	})
	require.NoError(t, err, "repo.Create 应写入 SQLite 成功")
	require.NotNil(t, dto, "Create 应返回创建的 DTO")
	require.NotZero(t, dto.GetId(), "创建的分组应有非零 ID")

	rows, err := entClient.Client().PermissionGroup.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1, "SQLite 中应有 1 条 permission_group 记录")
	require.Equal(t, "sqlite分组-根", *rows[0].Name, "name 应按请求落库")
	require.Equal(t, "sqlite-module", *rows[0].Module, "module 应按请求落库")
	require.Equal(t, permissiongroup.StatusOn, *rows[0].Status, "status 枚举应经 converter 落为 ON")
	require.Equal(t, "根分组描述", *rows[0].Description, "description 应按请求落库")
	require.NotNil(t, rows[0].Path, "根节点应有物化路径")
	require.Equal(t, "/"+strconv.FormatInt(rows[0].ID, 10)+"/", *rows[0].Path, "根节点物化路径应为 /<自身ID>/ 格式")

	// 创建产物读视图：status 为写入值（ON），经 backfillEnumsFrom 如实回显
	//（mapper 的枚举转换对无法赋入指针字段，见仓内 queryEnumsAndBackfill 处注释）。
	require.Equal(t, permissionV1.PermissionGroup_ON, dto.GetStatus(), "创建产物读视图应回填 status")
}

// TestPermissionGroupRepoSqlite_CreateTreePath 验证父子分组的物化路径：
// 子节点路径为父路径 + 自身 ID。
func TestPermissionGroupRepoSqlite_CreateTreePath(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	parent, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("sqlite分组-父")},
	})
	require.NoError(t, err)
	require.NotZero(t, parent.GetId())

	child, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:     trans.Ptr("sqlite分组-子"),
			ParentId: trans.Ptr(parent.GetId()),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, child.GetId())

	rows, err := entClient.Client().PermissionGroup.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	byID := map[int64]*ent.PermissionGroup{}
	for _, row := range rows {
		byID[row.ID] = row
	}
	parentRow := byID[parent.GetId()]
	childRow := byID[child.GetId()]
	require.Equal(t, "/"+strconv.FormatInt(parent.GetId(), 10)+"/", *parentRow.Path, "父节点应为根路径格式")
	require.Equal(t, *parentRow.Path+strconv.FormatInt(child.GetId(), 10)+"/", *childRow.Path, "子节点路径应为父路径拼接自身 ID")
	require.Equal(t, parent.GetId(), *childRow.ParentID, "子节点 parent_id 应指向父分组")
}

// TestPermissionGroupRepoSqlite_ListContainsFilter 验证 List 的 contains 模糊搜索语义。
func TestPermissionGroupRepoSqlite_ListContainsFilter(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, func() error {
		_, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
			Data: &permissionV1.PermissionGroup{Name: trans.Ptr("分组-markermnb-甲")},
		})
		return err
	}())
	require.NoError(t, func() error {
		_, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
			Data: &permissionV1.PermissionGroup{Name: trans.Ptr("分组-无关行-乙")},
		})
		return err
	}())

	filtered, err := repo.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{
						Field:      "name",
						Op:         paginationV1.Operator_CONTAINS,
						ValueOneof: &paginationV1.FilterCondition_Value{Value: "markermnb"},
					},
				},
			},
		},
	}, false)
	require.NoError(t, err)
	require.Equal(t, int64(1), filtered.Total, "contains 过滤后 Total 应为 1")
	require.Len(t, filtered.Items, 1, "contains 过滤后只应返回 1 行")
	require.Contains(t, *filtered.Items[0].Name, "markermnb", "命中行应是携带标记的行")

	all, err := repo.List(ctx, &paginationV1.PagingRequest{}, false)
	require.NoError(t, err)
	require.Equal(t, int64(2), all.Total, "无过滤时应返回全部 2 行")
	require.Len(t, all.Items, 2)
	// 列表读视图：status 未显式指定、按列默认（ON）落库，经 backfillEnumsFrom
	// 如实回显（树化前完成，全量节点覆盖）。
	for _, item := range all.Items {
		require.Equal(t, permissionV1.PermissionGroup_ON, item.GetStatus(), "列表读视图应回填列默认 status")
	}
}

// TestPermissionGroupRepoSqlite_Get 验证 Get 命中/未命中。
func TestPermissionGroupRepoSqlite_Get(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("sqlite分组-Get")},
	})
	require.NoError(t, err)
	rows, err := entClient.Client().PermissionGroup.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := rows[0].ID

	hit, err := repo.Get(ctx, &permissionV1.GetPermissionGroupRequest{
		QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: createdID},
	})
	require.NoError(t, err, "按存在的 ID 查询应命中")
	require.Equal(t, createdID, hit.GetId())
	// 读视图（Get 按主键）：status 未显式指定、按列默认（ON）落库，经
	// queryEnumsAndBackfill 如实回显。
	require.Equal(t, permissionV1.PermissionGroup_ON, hit.GetStatus(), "读视图应回填列默认 status")

	_, err = repo.Get(ctx, &permissionV1.GetPermissionGroupRequest{
		QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: 9999999},
	})
	require.Error(t, err, "不存在的 ID 查询应返回错误")
}

// TestPermissionGroupRepoSqlite_Update 验证 Update 只更新掩码内字段（description），
// 物化路径与 name 不受影响。
func TestPermissionGroupRepoSqlite_Update(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:        trans.Ptr("sqlite分组-更新"),
			Description: trans.Ptr("更新前描述"),
		},
	})
	require.NoError(t, err)
	rows, err := entClient.Client().PermissionGroup.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := rows[0].ID
	pathBefore := *rows[0].Path

	err = repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id:         createdID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"description"}},
		Data: &permissionV1.PermissionGroup{
			Description: trans.Ptr("更新后描述-sqlite"),
		},
	})
	require.NoError(t, err, "更新 description 应成功")

	after, err := entClient.Client().PermissionGroup.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, after, 1)
	require.Equal(t, "更新后描述-sqlite", *after[0].Description, "掩码内字段应被更新")
	require.Equal(t, "sqlite分组-更新", *after[0].Name, "掩码外字段 name 应保持原值")
	require.Equal(t, pathBefore, *after[0].Path, "物化路径不应随非结构更新变化")
}

// TestPermissionGroupRepoSqlite_Delete 验证叶子分组可删、
// 有子分组/有权限点的分组删除被拒绝。
func TestPermissionGroupRepoSqlite_Delete(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	permRepo := newPermissionRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 叶子分组：可删
	leaf, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("sqlite分组-叶子")},
	})
	require.NoError(t, err)
	require.NoError(t, repo.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{
		QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: leaf.GetId()},
	}), "叶子分组删除应成功")
	cnt, err := entClient.Client().PermissionGroup.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "叶子分组删除后表内行数应为 0")

	// 有子分组：拒绝删除
	parent, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("sqlite分组-父-删除守卫")},
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:     trans.Ptr("sqlite分组-子-删除守卫"),
			ParentId: trans.Ptr(parent.GetId()),
		},
	})
	require.NoError(t, err)
	err = repo.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{
		QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: parent.GetId()},
	})
	require.Error(t, err, "有子分组的删除应被拒绝")

	// 分组下有权限点：拒绝删除
	require.NoError(t, permRepo.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:    trans.Ptr("挂靠分组的权限点"),
			Code:    trans.Ptr("sqlite_perm_group_guard"),
			GroupId: trans.Ptr(parent.GetId()),
		},
	}))
	err = repo.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{
		QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: parent.GetId()},
	})
	require.Error(t, err, "分组下存在权限点时删除应被拒绝")

	stillThere, err := entClient.Client().PermissionGroup.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, stillThere, "被拒绝的删除不应移除任何分组")
}

// TestPermissionGroupRepoSqlite_ListByIDs 验证按 ID 集合查询：
// 命中返回对应行，空集合返回空。
func TestPermissionGroupRepoSqlite_ListByIDs(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	groupA, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("按ID查-甲")},
	})
	require.NoError(t, err)
	groupB, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("按ID查-乙")},
	})
	require.NoError(t, err)

	// 命中：只返回集合内的行
	items, err := repo.ListByIDs(ctx, []int64{groupA.GetId()})
	require.NoError(t, err)
	require.Len(t, items, 1, "按 ID 集合应只返回集合内的行")
	require.Equal(t, groupA.GetId(), items[0].GetId())
	require.Equal(t, "按ID查-甲", items[0].GetName())
	// 读视图（ListByIDs 路径）：status 为列默认（ON），经 backfillEnumsFrom
	// 如实回显。
	require.Equal(t, permissionV1.PermissionGroup_ON, items[0].GetStatus(), "读视图应回填列默认 status")

	// 空集合：返回空
	empty, err := repo.ListByIDs(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, empty, "空 ID 集合应返回空")

	// 含不存在的 ID：只返回存在的行
	partial, err := repo.ListByIDs(ctx, []int64{groupB.GetId(), 987654})
	require.NoError(t, err)
	require.Len(t, partial, 1, "含不存在 ID 的集合应只返回存在的行")
	require.Equal(t, groupB.GetId(), partial[0].GetId())
	// 读视图（ListByIDs 路径）：同上，列默认 status 如实回显。
	require.Equal(t, permissionV1.PermissionGroup_ON, partial[0].GetStatus(), "读视图应回填列默认 status")
}

// TestPermissionGroupRepoSqlite_ExplicitZeroParentAsRoot parent_id 显式 0 与
// 未设置同义（挂根，落 NULL）：此前 0 直接写库触发自引用 FK 违约。
func TestPermissionGroupRepoSqlite_ExplicitZeroParentAsRoot(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	dto, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:     trans.Ptr("零父根分组"),
			ParentId: trans.Ptr(int64(0)),
		},
	})
	require.NoError(t, err, "显式 parent_id=0 的创建应按挂根处理而非 FK 违约")

	row, err := entClient.Client().PermissionGroup.Get(ctx, dto.GetId())
	require.NoError(t, err)
	require.Nil(t, row.ParentID, "parent_id=0 应落 NULL（根）")
	require.NotNil(t, row.Path)
	require.Equal(t, "/"+strconv.FormatInt(row.ID, 10)+"/", *row.Path, "根节点物化路径应为 /<自身ID>/")
}

// TestPermissionGroupRepoSqlite_UpdateExplicitZeroParentMovesToRoot 显式 0 更新
// = 移到根级，物化路径从父链前缀重算为根路径（此前被静默忽略或 FK 500）。
func TestPermissionGroupRepoSqlite_UpdateExplicitZeroParentMovesToRoot(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	parent, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("移根父分组")},
	})
	require.NoError(t, err)
	child, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{
			Name:     trans.Ptr("移根子分组"),
			ParentId: trans.Ptr(parent.GetId()),
		},
	})
	require.NoError(t, err)

	// 前置确认子节点带父前缀路径
	childRow, err := entClient.Client().PermissionGroup.Get(ctx, child.GetId())
	require.NoError(t, err)
	require.NotNil(t, childRow.Path)
	require.Contains(t, *childRow.Path, "/"+strconv.FormatInt(parent.GetId(), 10)+"/")

	require.NoError(t, repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id:   child.GetId(),
		Data: &permissionV1.PermissionGroup{ParentId: trans.Ptr(int64(0))},
	}), "显式 parent_id=0 的更新应把分组移到根级")

	childRow, err = entClient.Client().PermissionGroup.Get(ctx, child.GetId())
	require.NoError(t, err)
	require.Nil(t, childRow.ParentID, "移根后 parent_id 应落 NULL")
	require.NotNil(t, childRow.Path)
	require.Equal(t, "/"+strconv.FormatInt(child.GetId(), 10)+"/", *childRow.Path,
		"移根后物化路径应重算为根路径 /<自身ID>/")
}

// TestPermissionGroupRepoSqlite_NilGuards 验证各入口对 nil / 空缺参数的 BadRequest 守卫。
func TestPermissionGroupRepoSqlite_NilGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.List(ctx, nil, false)
	require.Error(t, err, "List(nil) 应返回 BadRequest")

	_, err = repo.Get(ctx, nil)
	require.Error(t, err, "Get(nil) 应返回 BadRequest")

	_, err = repo.Create(ctx, nil)
	require.Error(t, err, "Create(nil) 应返回 BadRequest")
	_, err = repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{})
	require.Error(t, err, "Create(无 Data) 应返回 BadRequest")

	require.Error(t, repo.Update(ctx, nil), "Update(nil) 应返回 BadRequest")
	require.Error(t, repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{}), "Update(无 Data) 应返回 BadRequest")
	require.Error(t, repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("缺ID")},
	}), "Update(id=0) 应返回 BadRequest")

	require.Error(t, repo.Delete(ctx, nil), "Delete(nil) 应返回 BadRequest")

	// Truncate 对空表是合法零操作
	require.NoError(t, repo.Truncate(ctx), "空表 Truncate 应成功")
}

// TestPermissionGroupRepoSqlite_IsExist 验证 IsExist 的命中与未命中。
func TestPermissionGroupRepoSqlite_IsExist(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	exist, err := repo.IsExist(ctx, 9999999)
	require.NoError(t, err)
	require.False(t, exist, "不存在的 ID 应返回 false")

	dto, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("存在性分组")},
	})
	require.NoError(t, err)

	exist, err = repo.IsExist(ctx, dto.GetId())
	require.NoError(t, err)
	require.True(t, exist, "已创建的 ID 应返回 true")
}

// TestPermissionGroupRepoSqlite_BatchCreate 验证批量创建：批内父子链的物化路径
// 在批量插入后按 parent 链 BFS 重算（批内子节点由其批内父的 relocate 覆盖）。
func TestPermissionGroupRepoSqlite_BatchCreate(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.BatchCreate(ctx, nil)
	require.Error(t, err, "BatchCreate(空列表) 应返回 BadRequest")

	const (
		batchRootID  = int64(910001)
		batchChildID = int64(910002)
		batchGrandID = int64(910003)
	)
	dtos, err := repo.BatchCreate(ctx, []*permissionV1.PermissionGroup{
		{Id: trans.Ptr(batchRootID), Name: trans.Ptr("批量根分组"), Module: trans.Ptr("batch-module")},
		{Id: trans.Ptr(batchChildID), Name: trans.Ptr("批量子分组"), ParentId: trans.Ptr(batchRootID)},
		{Id: trans.Ptr(batchGrandID), Name: trans.Ptr("批量孙分组"), ParentId: trans.Ptr(batchChildID)},
	})
	require.NoError(t, err, "批量创建批内父子链应成功")
	require.Len(t, dtos, 3, "批量创建应返回全部 DTO")

	rootRow, err := entClient.Client().PermissionGroup.Get(ctx, batchRootID)
	require.NoError(t, err)
	require.NotNil(t, rootRow.Path)
	require.Equal(t, "/910001/", *rootRow.Path, "批内根节点路径应为 /<自身ID>/")
	childRow, err := entClient.Client().PermissionGroup.Get(ctx, batchChildID)
	require.NoError(t, err)
	require.NotNil(t, childRow.Path)
	require.Equal(t, "/910001/910002/", *childRow.Path, "批内子节点路径应为父路径拼接自身 ID")
	grandRow, err := entClient.Client().PermissionGroup.Get(ctx, batchGrandID)
	require.NoError(t, err)
	require.NotNil(t, grandRow.Path)
	require.Equal(t, "/910001/910002/910003/", *grandRow.Path, "批内孙节点路径应沿批内链重算")

	// 顺带覆盖 Count 无过滤路径
	cnt, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 3, cnt, "批量创建后 Count 应为 3")
}

// TestPermissionGroupRepoSqlite_UpdateParentIDs 验证批量改父：重算受影响节点及
// 子树的物化路径；空 map 直接返回；把父挂到自己子节点下触发环检测并整体回滚。
func TestPermissionGroupRepoSqlite_UpdateParentIDs(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 空 map：零操作
	require.NoError(t, repo.UpdateParentIDs(ctx, nil), "空 map 应直接返回 nil")
	require.NoError(t, repo.UpdateParentIDs(ctx, map[int64]int64{}), "空 map 应直接返回 nil")

	parent1, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("改父-原父")},
	})
	require.NoError(t, err)
	parent2, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("改父-新父")},
	})
	require.NoError(t, err)
	child, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("改父-子"), ParentId: trans.Ptr(parent1.GetId())},
	})
	require.NoError(t, err)

	// 子节点挪到 parent2 下
	require.NoError(t, repo.UpdateParentIDs(ctx, map[int64]int64{
		child.GetId(): parent2.GetId(),
	}), "改父应成功")

	childRow, err := entClient.Client().PermissionGroup.Get(ctx, child.GetId())
	require.NoError(t, err)
	require.NotNil(t, childRow.ParentID)
	require.Equal(t, parent2.GetId(), *childRow.ParentID, "子节点 parent_id 应指向新父")
	require.NotNil(t, childRow.Path)
	require.Equal(t, "/"+strconv.FormatInt(parent2.GetId(), 10)+"/"+strconv.FormatInt(child.GetId(), 10)+"/",
		*childRow.Path, "改父后物化路径应按新父链重算")

	// 环守卫：另起一对父子，把父挂到它自己的子节点下 → relocate 检测到环报错并整体回滚。
	cycParent, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("改父-环父")},
	})
	require.NoError(t, err)
	cycChild, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("改父-环子"), ParentId: trans.Ptr(cycParent.GetId())},
	})
	require.NoError(t, err)
	err = repo.UpdateParentIDs(ctx, map[int64]int64{
		cycParent.GetId(): cycChild.GetId(),
	})
	require.Error(t, err, "把父挂到自己子节点下应被环检测拒绝")

	// 回滚后数据原样
	p1Row, err := entClient.Client().PermissionGroup.Get(ctx, parent1.GetId())
	require.NoError(t, err)
	require.Nil(t, p1Row.ParentID, "被拒绝的改父应整体回滚，parent1 仍是根")
	cRow, err := entClient.Client().PermissionGroup.Get(ctx, child.GetId())
	require.NoError(t, err)
	require.NotNil(t, cRow.ParentID)
	require.Equal(t, parent2.GetId(), *cRow.ParentID, "回滚后子节点挂载关系不变")
	cpRow, err := entClient.Client().PermissionGroup.Get(ctx, cycParent.GetId())
	require.NoError(t, err)
	require.Nil(t, cpRow.ParentID, "环检测拒绝的改父应回滚，环父仍是根")
	ccRow, err := entClient.Client().PermissionGroup.Get(ctx, cycChild.GetId())
	require.NoError(t, err)
	require.NotNil(t, ccRow.ParentID)
	require.Equal(t, cycParent.GetId(), *ccRow.ParentID, "环子仍挂在环父下")
}

// TestPermissionGroupRepoSqlite_TruncateBizGroup 验证清空业务数据时保留系统内置
// 分组（module=sys），以及全表 Truncate。
func TestPermissionGroupRepoSqlite_TruncateBizGroup(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("系统分组"), Module: trans.Ptr(constants.SystemPermissionModule)},
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("业务分组"), Module: trans.Ptr("biz-module")},
	})
	require.NoError(t, err)

	require.NoError(t, repo.TruncateBizGroup(ctx), "清空业务分组应成功")

	rows, err := entClient.Client().PermissionGroup.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1, "清空业务分组后应只剩系统内置分组")
	require.Equal(t, constants.SystemPermissionModule, *rows[0].Module, "保留的应是 module=sys 的系统分组")

	// 全表清空
	require.NoError(t, repo.Truncate(ctx), "Truncate 应成功")
	cnt, err := entClient.Client().PermissionGroup.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "Truncate 后表应为空")
}

// TestPermissionGroupRepoSqlite_UpdateAcyclicGuard 验证换父的环检测前置校验：
// 挂到自身、挂到自身后代都被拒绝且不落库。
func TestPermissionGroupRepoSqlite_UpdateAcyclicGuard(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	parent, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("环守卫-父")},
	})
	require.NoError(t, err)
	child, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("环守卫-子"), ParentId: trans.Ptr(parent.GetId())},
	})
	require.NoError(t, err)

	// 挂到自身
	err = repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id:   parent.GetId(),
		Data: &permissionV1.PermissionGroup{ParentId: trans.Ptr(parent.GetId())},
	})
	require.Error(t, err, "把分组挂到自身应被拒绝")

	// 把父挂到自己的子节点（自身后代）下
	err = repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id:   parent.GetId(),
		Data: &permissionV1.PermissionGroup{ParentId: trans.Ptr(child.GetId())},
	})
	require.Error(t, err, "把分组挂到自身后代应被拒绝")

	// 两次被拒的更新都不落库
	pRow, err := entClient.Client().PermissionGroup.Get(ctx, parent.GetId())
	require.NoError(t, err)
	require.Nil(t, pRow.ParentID, "被拒更新不应改动 parent_id")

	// 健康路径：把 child 挂到一个无关新父下 → 环检测放行
	other, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("环守卫-无关父")},
	})
	require.NoError(t, err)
	require.NoError(t, repo.ensureGroupAcyclicParent(ctx, child.GetId(), other.GetId()),
		"挂到无关父级不应触发环检测")
}

// TestPermissionGroupRepoSqlite_UpdateAllowMissingCreates 验证 allowMissing 语义：
// 目标 ID 不存在时按 upsert 落一条新行（UpdatedBy 转记 CreatedBy）。
func TestPermissionGroupRepoSqlite_UpdateAllowMissingCreates(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	// 操作人上下文：平台管理员（UserId=7）——repo 层经请求体快照记录操作人。
	ctx := auth.NewContext(enttest.NewSystemContext(context.Background()), &authenticationV1.UserTokenPayload{
		UserId:          7,
		IsPlatformAdmin: trans.Ptr(true),
	})

	const missingID = int64(910777)
	// 与服务层契约一致：svc.Update 会先 req.Data.Id = req.GetId() 再调 repo，
	// upsert 的创建路径依赖 Data.Id 携带目标 ID。
	require.NoError(t, repo.Update(ctx, &permissionV1.UpdatePermissionGroupRequest{
		Id:           missingID,
		AllowMissing: trans.Ptr(true),
		Data: &permissionV1.PermissionGroup{
			Id:        trans.Ptr(missingID),
			Name:      trans.Ptr("upsert出来的分组"),
			UpdatedBy: trans.Ptr(int64(7)),
		},
	}), "allowMissing 且目标不存在时应转为创建")

	row, err := entClient.Client().PermissionGroup.Query().
		Where(permissiongroup.IDEQ(missingID)).
		Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "upsert出来的分组", *row.Name, "upsert 行应按请求数据落库")
	require.NotNil(t, row.CreatedBy)
	require.Equal(t, int64(7), *row.CreatedBy, "upsert 时 UpdatedBy 应转记为 CreatedBy")
	require.Nil(t, row.UpdatedBy, "upsert 时不记 UpdatedBy")
}

// TestPermissionGroupRepoSqlite_ListTreeTravel 验证 List 的树化开关：
// treeTravel=true 时子节点收进父节点的 Children，顶层只剩根。
func TestPermissionGroupRepoSqlite_ListTreeTravel(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	parent, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("树化-父")},
	})
	require.NoError(t, err)
	child, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("树化-子"), ParentId: trans.Ptr(parent.GetId())},
	})
	require.NoError(t, err)

	flat, err := repo.List(ctx, &paginationV1.PagingRequest{}, false)
	require.NoError(t, err)
	require.Len(t, flat.Items, 2, "不树化时应返回全部 2 行")

	tree, err := repo.List(ctx, &paginationV1.PagingRequest{}, true)
	require.NoError(t, err)
	require.Equal(t, int64(2), tree.Total, "树化不影响 Total")
	require.Len(t, tree.Items, 1, "树化后顶层只剩根节点")
	require.Len(t, tree.Items[0].GetChildren(), 1, "根节点的 Children 应收进子节点")
	require.Equal(t, child.GetId(), tree.Items[0].GetChildren()[0].GetId(), "Children 应为刚创建的子节点")
}

// TestPermissionGroupRepoSqlite_CreateDuplicateIDError 验证创建携带已存在 ID 时
// 走插入失败分支（约束冲突 → 500 语义），事务回滚不落任何行。
func TestPermissionGroupRepoSqlite_CreateDuplicateIDError(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPermissionGroupRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	first, err := repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("重ID-先到"), Id: trans.Ptr(int64(910888))},
	})
	require.NoError(t, err)
	require.Equal(t, int64(910888), first.GetId())

	_, err = repo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
		Data: &permissionV1.PermissionGroup{Name: trans.Ptr("重ID-后到"), Id: trans.Ptr(int64(910888))},
	})
	require.Error(t, err, "重复 ID 的创建应失败")

	cnt, err := entClient.Client().PermissionGroup.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, cnt, "失败的创建不应落行")
}

// TestNewPermissionGroupRepo 覆盖生产构造器：经 bootstrap 测试上下文真实装配，
// 并以一次零依赖读操作验证装配可用。
func TestNewPermissionGroupRepo(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, bLogger.NopLogger())
	repo := NewPermissionGroupRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	cnt, err := repo.Count(ctx, nil)
	require.NoError(t, err, "生产构造器装配的 repo 应可读库")
	require.Zero(t, cnt, "空库 Count 应为 0")
}
