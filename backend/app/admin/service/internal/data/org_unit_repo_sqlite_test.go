package data

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/orgunit"
	"go-wind-admin/app/admin/service/internal/data/ent/userorgunit"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newOrgUnitRepoSqlite 用 enttest helper 构造一个可直接做 CRUD 的 OrgUnitRepo。
// 白盒构造逐字段复刻 NewOrgUnitRepo 的初始化；其依赖的 UserOrgUnitRepo
// 在生产构造器中由 DI 注入，这里在同一 entclient 上内联构造（逐字段复刻
// NewUserOrgUnitRepo），保证两者共享同一个 SQLite 内存库。
func newOrgUnitRepoSqlite(t *testing.T) *OrgUnitRepo {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	userOrgUnitRepo := &UserOrgUnitRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.UserOrgUnit_Status, userorgunit.Status](
			identityV1.UserOrgUnit_Status_name,
			identityV1.UserOrgUnit_Status_value,
		),
	}
	repo := &OrgUnitRepo{
		entClient:       entClient,
		log:             bLogger.NewHelper(bLogger.NopLogger()),
		userOrgUnitRepo: userOrgUnitRepo,
		mapper:          mapper.NewCopierMapper[identityV1.OrgUnit, ent.OrgUnit](),
		typeConverter: mapper.NewEnumTypeConverter[identityV1.OrgUnit_Type, orgunit.Type](
			identityV1.OrgUnit_Type_name,
			identityV1.OrgUnit_Type_value,
		),
		statusConverter: mapper.NewEnumTypeConverter[identityV1.OrgUnit_Status, orgunit.Status](
			identityV1.OrgUnit_Status_name,
			identityV1.OrgUnit_Status_value,
		),
	}

	repo.init()

	return repo
}

// TestOrgUnitRepoSqlite_Create 端到端验证 OrgUnitRepo.Create 落库，
// 并确认 Create 后置的物化路径（path）计算也随事务写入。
func TestOrgUnitRepoSqlite_Create(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	err := repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:   trans.Ptr("sqlite测试单元A"),
			Code:   trans.Ptr(fmt.Sprintf("ORG_SQLITE_%d", 1001)),
			Status: identityV1.OrgUnit_ON.Enum(),
			Type:   identityV1.OrgUnit_COMPANY.Enum(),
		},
	})
	require.NoError(t, err, "通过 repo.Create 写入 SQLite 应成功")

	rows, err := repo.entClient.Client().OrgUnit.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1, "SQLite 中应有 1 条 org_unit 记录")
	require.Equal(t, "sqlite测试单元A", *rows[0].Name, "name 应按 Create 载荷落库")
	require.Equal(t, fmt.Sprintf("ORG_SQLITE_%d", 1001), *rows[0].Code, "code 应按 Create 载荷落库")
	require.NotNil(t, rows[0].Status, "status 枚举应经转换器落库")
	require.Equal(t, orgunit.StatusOn, *rows[0].Status, "proto OrgUnit_ON 应映射为 ent StatusOn")
	require.NotNil(t, rows[0].Type, "type 枚举应经转换器落库")
	require.Equal(t, orgunit.TypeCompany, *rows[0].Type, "proto OrgUnit_COMPANY 应映射为 ent TypeCompany")
	// 根节点物化路径应为 "/<ID>/" 形式（各根前缀互不相同）
	require.NotNil(t, rows[0].Path, "Create 后置的树路径计算应写入 path")
	require.Equal(t, fmt.Sprintf("/%d/", rows[0].ID), *rows[0].Path, "根节点物化路径应为 /<ID>/")
}

// TestOrgUnitRepoSqlite_List 验证 OrgUnitRepo.List 的分页列表与
// contains 模糊搜索过滤语义（仓规：搜索条件一律 contains）。
func TestOrgUnitRepoSqlite_List(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("MARKERALPHA 单元"),
			Code: trans.Ptr(fmt.Sprintf("ORG_SQLITE_%d", 2001)),
		},
	}))
	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("MARKERBETA 单元"),
			Code: trans.Ptr(fmt.Sprintf("ORG_SQLITE_%d", 2002)),
		},
	}))

	// 无过滤：两个根节点都应返回
	all, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), all.Total, "无过滤时应统计全部 2 条")
	require.Len(t, all.Items, 2, "无过滤时应返回 2 条根节点")
	for _, item := range all.Items {
		// 列表读视图：status/type 未显式指定、按列默认（ON/DEPARTMENT）落库并经回填如实呈现。
		require.Equal(t, identityV1.OrgUnit_ON, item.GetStatus(), "列表读视图应回填列默认 status")
		require.Equal(t, identityV1.OrgUnit_DEPARTMENT, item.GetType(), "列表读视图应回填列默认 type")
	}

	// contains 过滤：仅命中名称含 MARKERALPHA 的那条
	filtered, err := repo.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: `{"name__contains":"MARKERALPHA"}`,
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), filtered.Total, "contains 过滤应只统计命中行")
	require.Len(t, filtered.Items, 1, "contains 过滤应只返回命中行")
	require.Contains(t, filtered.Items[0].GetName(), "MARKERALPHA", "命中行应为含标记的那条")
}

// TestOrgUnitRepoSqlite_Get 验证 OrgUnitRepo.Get 按主键查询的命中与未命中。
func TestOrgUnitRepoSqlite_Get(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:   trans.Ptr("sqlite查询单元"),
			Code:   trans.Ptr(fmt.Sprintf("ORG_SQLITE_%d", 3001)),
			Status: identityV1.OrgUnit_ON.Enum(),
			Type:   identityV1.OrgUnit_TEAM.Enum(),
		},
	}))

	rows, err := repo.entClient.Client().OrgUnit.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := int64(rows[0].ID)

	// 命中：按主键
	gotByID, err := repo.Get(ctx, &identityV1.GetOrgUnitRequest{
		QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: createdID},
	})
	require.NoError(t, err, "按主键查询已存在记录应命中")
	require.Equal(t, "sqlite查询单元", gotByID.GetName(), "命中记录的 name 应与写入一致")
	// 读视图：status/type 均应经回填如实呈现写入值（type 为非默认值，证明真实往返）。
	require.Equal(t, identityV1.OrgUnit_ON, gotByID.GetStatus(), "读视图应回填 status")
	require.Equal(t, identityV1.OrgUnit_TEAM, gotByID.GetType(), "读视图应回填 type")

	// 未命中：不存在的主键
	_, err = repo.Get(ctx, &identityV1.GetOrgUnitRequest{
		QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: 99999},
	})
	require.Error(t, err, "查询不存在的主键应返回错误")
}

// TestOrgUnitRepoSqlite_Update 验证 OrgUnitRepo.Update 在单字段 updateMask 下
// 只更新掩码内字段，掩码外字段保持原值。
func TestOrgUnitRepoSqlite_Update(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("更新前单元名"),
			Code: trans.Ptr(fmt.Sprintf("ORG_SQLITE_%d", 4001)),
		},
	}))

	rows, err := repo.entClient.Client().OrgUnit.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := int64(rows[0].ID)

	err = repo.Update(ctx, &identityV1.UpdateOrgUnitRequest{
		Id:         createdID,
		Data:       &identityV1.OrgUnit{Name: trans.Ptr("更新后单元名")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err, "单字段掩码更新应成功")

	after, err := repo.entClient.Client().OrgUnit.Query().Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "更新后单元名", *after.Name, "掩码内字段 name 应被更新")
	require.Equal(t, fmt.Sprintf("ORG_SQLITE_%d", 4001), *after.Code, "掩码外字段 code 应保持原值")
}

// TestOrgUnitRepoSqlite_Delete 验证 OrgUnitRepo.Delete 删除记录后表内计数归零。
// Delete 的子树收集依赖按方言生成的递归 CTE（仅 MySQL/PG 有分支），SQLite 下查询串为空、
// 返回 0 行，随后按 [自身ID] 执行删除——即 SQLite 集成测试实际走的是"无子节点单删"路径。
func TestOrgUnitRepoSqlite_Delete(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("sqlite待删单元"),
			Code: trans.Ptr(fmt.Sprintf("ORG_SQLITE_%d", 5001)),
		},
	}))

	rows, err := repo.entClient.Client().OrgUnit.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := int64(rows[0].ID)

	require.NoError(t, repo.Delete(ctx, &identityV1.DeleteOrgUnitRequest{
		QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: createdID},
	}), "删除已存在的无子节点单元应成功")

	count, err := repo.entClient.Client().OrgUnit.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count, "删除后 org_unit 表计数应归零")
}

// ---------------------------------------------------------------------------
// 以下为补测：Count / IsExist / ListOrgUnitsByIds / 父子建树与物化路径 /
// 换父重算子树路径 / 成环拒绝 / 子树删除与岗位守卫 / 租户内过滤与后代展开。
// ---------------------------------------------------------------------------

// TestOrgUnitRepoSqlite_CountIsExistAndListByIds 验证 Count、IsExist 与
// ListOrgUnitsByIds 的命中/空集语义。
func TestOrgUnitRepoSqlite_CountIsExistAndListByIds(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("计数单元"), Code: trans.Ptr("ORG_CNT_1")},
	}))

	total, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, total, "无过滤应统计 1 条")

	rows, err := repo.entClient.Client().OrgUnit.Query().All(ctx)
	require.NoError(t, err)
	createdID := int64(rows[0].ID)

	exist, err := repo.IsExist(ctx, createdID)
	require.NoError(t, err)
	require.True(t, exist, "已存在单元 IsExist 应为 true")
	exist, err = repo.IsExist(ctx, 99999)
	require.NoError(t, err)
	require.False(t, exist, "不存在单元 IsExist 应为 false")

	byIds, err := repo.ListOrgUnitsByIds(ctx, []int64{createdID, 99999})
	require.NoError(t, err)
	require.Len(t, byIds, 1, "缺失的 id 不应出现在结果中")

	empty, err := repo.ListOrgUnitsByIds(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, empty, "空 id 列表应返回空结果")
}

// TestOrgUnitRepoSqlite_CreateWithParent 验证挂父建树：子节点物化路径沿用父路径拼接。
func TestOrgUnitRepoSqlite_CreateWithParent(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("父单元"), Code: trans.Ptr("ORG_TREE_P")},
	}))
	parent, err := repo.entClient.Client().OrgUnit.Query().All(ctx)
	require.NoError(t, err)

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:     trans.Ptr("子单元"),
			Code:     trans.Ptr("ORG_TREE_C"),
			ParentId: trans.Ptr(int64(parent[0].ID)),
		},
	}), "挂父建子应成功")

	children, err := repo.entClient.Client().OrgUnit.Query().Where(orgunit.ParentIDEQ(parent[0].ID)).All(ctx)
	require.NoError(t, err)
	require.Len(t, children, 1, "子节点应挂在父下")
	require.NotNil(t, children[0].Path)
	require.Equal(t, fmt.Sprintf("/%d/%d/", parent[0].ID, children[0].ID), *children[0].Path,
		"子节点物化路径应为 /父路径/ID/ 拼接")
}

// TestOrgUnitRepoSqlite_UpdateParentRelocate 验证换父后的子树物化路径重算
// （relocateSubtree）与成环拒绝（ensureUnitAcyclicParent）。
func TestOrgUnitRepoSqlite_UpdateParentRelocate(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 建树：A -> B -> C
	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("树A"), Code: trans.Ptr("ORG_MV_A")},
	}))
	rowsA, _ := repo.entClient.Client().OrgUnit.Query().All(ctx)
	idA := int64(rowsA[0].ID)

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("树B"), Code: trans.Ptr("ORG_MV_B"), ParentId: trans.Ptr(idA)},
	}))
	rowB, _ := repo.entClient.Client().OrgUnit.Query().Where(orgunit.CodeEQ("ORG_MV_B")).Only(ctx)
	idB := int64(rowB.ID)

	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("树C"), Code: trans.Ptr("ORG_MV_C"), ParentId: trans.Ptr(idB)},
	}))
	rowC, _ := repo.entClient.Client().OrgUnit.Query().Where(orgunit.CodeEQ("ORG_MV_C")).Only(ctx)
	idC := int64(rowC.ID)

	// 成环拒绝：把 A 挂到自己后代 C 下
	err := repo.Update(ctx, &identityV1.UpdateOrgUnitRequest{
		Id:         idA,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
		Data:       &identityV1.OrgUnit{ParentId: trans.Ptr(idC)},
	})
	require.Error(t, err, "把单元挂到自己后代下应被拒绝（成环）")

	// 挂到自身下
	err = repo.Update(ctx, &identityV1.UpdateOrgUnitRequest{
		Id:         idA,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
		Data:       &identityV1.OrgUnit{ParentId: trans.Ptr(idA)},
	})
	require.Error(t, err, "把单元挂到自身下应被拒绝")

	// 换父：把 B 移回根级（ParentId=0 → ClearParentID），B 与 C 的路径重算
	require.NoError(t, repo.Update(ctx, &identityV1.UpdateOrgUnitRequest{
		Id:         idB,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
		Data:       &identityV1.OrgUnit{ParentId: trans.Ptr(int64(0))},
	}), "移回根级应成功")

	afterB, err := repo.entClient.Client().OrgUnit.Query().Where(orgunit.IDEQ(idB)).Only(ctx)
	require.NoError(t, err)
	require.Nil(t, afterB.ParentID, "ParentId=0 应落 NULL（自引用 FK 不接受 0）")
	require.Equal(t, fmt.Sprintf("/%d/", idB), *afterB.Path, "根级 B 的路径应重算为 /B/")

	afterC, err := repo.entClient.Client().OrgUnit.Query().Where(orgunit.IDEQ(idC)).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, fmt.Sprintf("/%d/%d/", idB, idC), *afterC.Path, "后代 C 的路径应沿新父链重算")
}

// TestOrgUnitRepoSqlite_DeleteSubtreeWithPositionGuard 验证子树删除（按 parent 链
// 内存收集，SQLite 下整树同删）与岗位挂载守卫（子树内有岗位时拒绝删除）。
func TestOrgUnitRepoSqlite_DeleteSubtreeWithPositionGuard(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 建树 A -> B -> C
	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("删树A"), Code: trans.Ptr("ORG_DEL_A")},
	}))
	rowsA, _ := repo.entClient.Client().OrgUnit.Query().All(ctx)
	idA := int64(rowsA[0].ID)
	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("删树B"), Code: trans.Ptr("ORG_DEL_B"), ParentId: trans.Ptr(idA)},
	}))
	rowB, _ := repo.entClient.Client().OrgUnit.Query().Where(orgunit.CodeEQ("ORG_DEL_B")).Only(ctx)
	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("删树C"), Code: trans.Ptr("ORG_DEL_C"), ParentId: trans.Ptr(int64(rowB.ID))},
	}))

	// 子树内有岗位：拒绝删除
	require.NoError(t, repo.entClient.Client().Position.Create().
		SetName("挂树岗位").SetCode("POS_ON_TREE").SetOrgUnitID(rowB.ID).Exec(ctx), "直建岗位应成功")
	err := repo.Delete(ctx, &identityV1.DeleteOrgUnitRequest{
		QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: idA},
	})
	require.Error(t, err, "子树内有岗位时删除应被拒绝")

	// 删岗位后整树删除
	_, errDel := repo.entClient.Client().Position.Delete().Exec(ctx)
	require.NoError(t, errDel, "清岗位应成功")
	require.NoError(t, repo.Delete(ctx, &identityV1.DeleteOrgUnitRequest{
		QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: idA},
	}), "整树删除应成功")

	cnt, err := repo.entClient.Client().OrgUnit.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "子树 A/B/C 应全部删除")
}

// TestOrgUnitRepoSqlite_TenantFilterAndDescendantExpand 验证租户内过滤剔除跨租户
// 单元、按 path 前缀展开种子单元及其全部后代。
func TestOrgUnitRepoSqlite_TenantFilterAndDescendantExpand(t *testing.T) {
	repo := newOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const tenantA = int64(1)
	const tenantB = int64(2)

	// 租户 A：根 R -> 子 S；租户 B：独立根 O
	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("租户A根"), Code: trans.Ptr("ORG_TN_R"), TenantId: trans.Ptr(tenantA)},
	}))
	rowR, _ := repo.entClient.Client().OrgUnit.Query().Where(orgunit.CodeEQ("ORG_TN_R")).Only(ctx)
	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("租户A子"), Code: trans.Ptr("ORG_TN_S"),
			TenantId: trans.Ptr(tenantA), ParentId: trans.Ptr(int64(rowR.ID)),
		},
	}))
	require.NoError(t, repo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("租户B根"), Code: trans.Ptr("ORG_TN_O"), TenantId: trans.Ptr(tenantB)},
	}))
	rowO, _ := repo.entClient.Client().OrgUnit.Query().Where(orgunit.CodeEQ("ORG_TN_O")).Only(ctx)

	// ListOrgUnitIDsInTenant：跨租户剔除
	inTenant, err := repo.ListOrgUnitIDsInTenant(ctx, tenantA, []int64{int64(rowR.ID), int64(rowO.ID)})
	require.NoError(t, err)
	require.Equal(t, []int64{int64(rowR.ID)}, inTenant, "租户 A 过滤应剔除租户 B 的单元")

	empty, err := repo.ListOrgUnitIDsInTenant(ctx, tenantA, nil)
	require.NoError(t, err)
	require.Empty(t, empty, "空入参应返回空集")

	// ListSelfAndDescendantOrgUnitIds：种子 R 展开出 R + S，不含租户 B 的 O
	descendants, err := repo.ListSelfAndDescendantOrgUnitIds(ctx, tenantA, []int64{int64(rowR.ID)})
	require.NoError(t, err)
	require.Contains(t, descendants, int64(rowR.ID), "展开结果应含种子自身")
	sRow, _ := repo.entClient.Client().OrgUnit.Query().Where(orgunit.CodeEQ("ORG_TN_S")).Only(ctx)
	require.Contains(t, descendants, int64(sRow.ID), "展开结果应含全部后代")
	require.NotContains(t, descendants, int64(rowO.ID), "展开结果不应含其他租户单元")

	none, err := repo.ListSelfAndDescendantOrgUnitIds(ctx, tenantA, nil)
	require.NoError(t, err)
	require.Empty(t, none, "空种子应返回空集")
}
