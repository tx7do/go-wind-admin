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
	"go-wind-admin/app/admin/service/internal/data/ent/tenant"
	"go-wind-admin/app/admin/service/internal/data/ent/schema"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newTenantRepoSqlite 用 enttest helper 构造一个可直接做 CRUD 的 TenantRepo。
// 白盒构造逐字段复刻 NewTenantRepo 的 mapper/converter 初始化，
// 仅将 log 换为 NopLogger、entClient 换为 SQLite 内存库测试 client。
func newTenantRepoSqlite(t *testing.T) *TenantRepo {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	repo := &TenantRepo{
		entClient: entClient,
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		mapper:    mapper.NewCopierMapper[identityV1.Tenant, ent.Tenant](),
		statusConverter: mapper.NewEnumTypeConverter[identityV1.Tenant_Status, tenant.Status](
			identityV1.Tenant_Status_name,
			identityV1.Tenant_Status_value,
		),
		typeConverter: mapper.NewEnumTypeConverter[identityV1.Tenant_Type, tenant.Type](
			identityV1.Tenant_Type_name,
			identityV1.Tenant_Type_value,
		),
		auditStatusConverter: mapper.NewEnumTypeConverter[identityV1.Tenant_AuditStatus, tenant.AuditStatus](
			identityV1.Tenant_AuditStatus_name,
			identityV1.Tenant_AuditStatus_value,
		),
	}

	repo.init()

	return repo
}

// TestTenantRepoSqlite_Create 端到端验证 TenantRepo.Create：
// 经 mapper/converter → ent builder → SQLite 完整链路写入一条租户记录，
// 再用 ent client 直查（System viewer）确认记录与各字段确实落库。
func TestTenantRepoSqlite_Create(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// TenantRepo.Create 的真实签名直接接收 Tenant DTO（无 Request 包装）
	_, err := repo.Create(ctx, &identityV1.Tenant{
		Name:        trans.Ptr("sqlite测试租户A"),
		Code:        trans.Ptr(fmt.Sprintf("TENANT_SQLITE_%d", 1001)),
		Domain:      trans.Ptr("tenant-a.example.com"),
		Industry:    trans.Ptr("software"),
		Remark:      trans.Ptr("集成测试写入"),
		Status:      identityV1.Tenant_ON.Enum(),
		Type:        identityV1.Tenant_TRIAL.Enum(),
		AuditStatus: identityV1.Tenant_PENDING.Enum(),
	})
	require.NoError(t, err, "通过 repo.Create 写入 SQLite 应成功")

	rows, err := repo.entClient.Client().Tenant.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1, "SQLite 中应有 1 条 tenant 记录")
	require.Equal(t, "sqlite测试租户A", *rows[0].Name, "name 应按 Create 载荷落库")
	require.Equal(t, fmt.Sprintf("TENANT_SQLITE_%d", 1001), *rows[0].Code, "code 应按 Create 载荷落库")
	require.NotNil(t, rows[0].Status, "status 枚举应经转换器落库")
	require.Equal(t, tenant.StatusOn, *rows[0].Status, "proto Tenant_ON 应映射为 ent StatusOn")
	require.NotNil(t, rows[0].Type, "type 枚举应经转换器落库")
	require.Equal(t, tenant.TypeTrial, *rows[0].Type, "proto Tenant_TRIAL 应映射为 ent TypeTrial")
	require.NotNil(t, rows[0].AuditStatus, "audit_status 枚举应经转换器落库")
	require.Equal(t, tenant.AuditStatusPending, *rows[0].AuditStatus, "proto Tenant_PENDING 应映射为 ent AuditStatusPending")
}

// TestTenantRepoSqlite_List 验证 TenantRepo.List 的分页列表与
// contains 模糊搜索过滤语义（仓规：搜索条件一律 contains，不做 EQ）。
func TestTenantRepoSqlite_List(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 两条带可区分标记的记录
	_, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("MARKERALPHA 租户"),
		Code: trans.Ptr(fmt.Sprintf("TENANT_SQLITE_%d", 2001)),
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("MARKERBETA 租户"),
		Code: trans.Ptr(fmt.Sprintf("TENANT_SQLITE_%d", 2002)),
	})
	require.NoError(t, err)

	// 无过滤：应返回全部 2 条
	all, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), all.Total, "无过滤时应统计全部 2 条")
	require.Len(t, all.Items, 2, "无过滤时应返回 2 条")
	for _, item := range all.Items {
		// 列表读视图：status/type 未显式指定、按列默认（ON/PAID）落库并经回填如实呈现；
		// audit_status 无列默认、保持 NULL → DTO 恒 nil、getter 呈 UNSPECIFIED（如实体况）。
		require.Equal(t, identityV1.Tenant_ON, item.GetStatus(), "列表读视图应回填列默认 status")
		require.Equal(t, identityV1.Tenant_PAID, item.GetType(), "列表读视图应回填列默认 type")
		require.Equal(t, identityV1.Tenant_TENANT_AUDIT_STATUS_UNSPECIFIED, item.GetAuditStatus(), "未写入且无默认的 audit_status 保持 NULL，读视图呈 UNSPECIFIED")
	}

	// contains 过滤：仅命中名称含 MARKERALPHA 的那条（LIKE %MARKERALPHA%）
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

// TestTenantRepoSqlite_Get 验证 TenantRepo.Get 按主键/编码查询的命中与未命中。
func TestTenantRepoSqlite_Get(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &identityV1.Tenant{
		Name:        trans.Ptr("sqlite查询租户"),
		Code:        trans.Ptr(fmt.Sprintf("TENANT_SQLITE_%d", 3001)),
		Status:      identityV1.Tenant_FREEZE.Enum(),
		Type:        identityV1.Tenant_INTERNAL.Enum(),
		AuditStatus: identityV1.Tenant_REJECTED.Enum(),
	})
	require.NoError(t, err)

	rows, err := repo.entClient.Client().Tenant.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := int64(rows[0].ID)

	// 命中：按主键
	gotByID, err := repo.Get(ctx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: createdID},
	})
	require.NoError(t, err, "按主键查询已存在记录应命中")
	require.Equal(t, "sqlite查询租户", gotByID.GetName(), "命中记录的 name 应与写入一致")
	require.Equal(t, fmt.Sprintf("TENANT_SQLITE_%d", 3001), gotByID.GetCode(), "命中记录的 code 应与写入一致")
	// 读视图：三个枚举字段（含无列默认的 audit_status）均应经回填如实呈现写入值。
	require.Equal(t, identityV1.Tenant_FREEZE, gotByID.GetStatus(), "读视图应回填 status")
	require.Equal(t, identityV1.Tenant_INTERNAL, gotByID.GetType(), "读视图应回填 type")
	require.Equal(t, identityV1.Tenant_REJECTED, gotByID.GetAuditStatus(), "读视图应回填 audit_status")

	// 命中：按编码
	gotByCode, err := repo.Get(ctx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Code{Code: fmt.Sprintf("TENANT_SQLITE_%d", 3001)},
	})
	require.NoError(t, err, "按编码查询已存在记录应命中")
	require.Equal(t, createdID, gotByCode.GetId(), "按编码查到的记录主键应与写入时一致")

	// 未命中：不存在的编码
	_, err = repo.Get(ctx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Code{Code: "TENANT_SQLITE_NOT_EXIST"},
	})
	require.Error(t, err, "查询不存在的编码应返回错误")

	// 未命中：不存在的主键
	_, err = repo.Get(ctx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: 99999},
	})
	require.Error(t, err, "查询不存在的主键应返回错误")
}

// TestTenantRepoSqlite_Update 验证 TenantRepo.Update 在单字段 updateMask 下
// 只更新掩码内字段，掩码外字段保持原值。
func TestTenantRepoSqlite_Update(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("更新前名称"),
		Code: trans.Ptr(fmt.Sprintf("TENANT_SQLITE_%d", 4001)),
	})
	require.NoError(t, err)

	rows, err := repo.entClient.Client().Tenant.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := int64(rows[0].ID)

	err = repo.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:         createdID,
		Data:       &identityV1.Tenant{Name: trans.Ptr("更新后名称")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err, "单字段掩码更新应成功")

	after, err := repo.entClient.Client().Tenant.Query().Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "更新后名称", *after.Name, "掩码内字段 name 应被更新")
	require.Equal(t, fmt.Sprintf("TENANT_SQLITE_%d", 4001), *after.Code, "掩码外字段 code 应保持原值")
}

// TestTenantRepoSqlite_Delete 验证 TenantRepo.Delete 删除记录后表内计数归零，
// 且删除不存在的记录返回错误。
func TestTenantRepoSqlite_Delete(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("待删除租户"),
		Code: trans.Ptr(fmt.Sprintf("TENANT_SQLITE_%d", 5001)),
	})
	require.NoError(t, err)

	rows, err := repo.entClient.Client().Tenant.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := int64(rows[0].ID)

	require.NoError(t, repo.Delete(ctx, &identityV1.DeleteTenantRequest{
		QueryBy: &identityV1.DeleteTenantRequest_Id{Id: createdID},
	}), "删除已存在记录应成功")

	count, err := repo.entClient.Client().Tenant.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count, "删除后 tenant 表计数应归零")

	err = repo.Delete(ctx, &identityV1.DeleteTenantRequest{
		QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 99999},
	})
	require.Error(t, err, "删除不存在的记录应返回错误")
}

// TestTenantRepoSqlite_PlanIdEdgeBackfill 回归欠账 2：plan_id 在 ent 里是边外键
// （实体上是非导出字段），CopierMapper 拷不进 DTO；Get/List 须 WithPlan 预载后
// 从 Edges 回填 PlanId，否则套餐白名单读不到 plan_id，把租户侧边栏整箱清空，
// 三端租户编辑抽屉的「订阅套餐」下拉也随之恒空。
func TestTenantRepoSqlite_PlanIdEdgeBackfill(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	plan, err := repo.entClient.Client().Plan.Create().
		SetNillableName(trans.Ptr("sqlite_tenant_plan")).
		Save(ctx)
	require.NoError(t, err, "直建 plan 应成功")

	withPlan := repo.entClient.Client().Tenant.Create().
		SetName("t-with-plan").
		SetCode("t-with-plan").
		SetPlanID(plan.ID).
		SaveX(ctx)
	noPlan := repo.entClient.Client().Tenant.Create().
		SetName("t-no-plan").
		SetCode("t-no-plan").
		SaveX(ctx)

	got, err := repo.Get(ctx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: int64(withPlan.ID)},
	})
	require.NoError(t, err, "Get 带套餐租户应成功")
	require.NotNil(t, got.PlanId, "Get 应从 plan 边回填 PlanId")
	require.Equal(t, int64(plan.ID), *got.PlanId, "回填的 PlanId 应等于所绑套餐")

	got, err = repo.Get(ctx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: int64(noPlan.ID)},
	})
	require.NoError(t, err, "Get 无套餐租户应成功")
	require.Nil(t, got.PlanId, "无套餐租户的 PlanId 应保持 nil")

	// 按 code 查询的分支同样要回填
	got, err = repo.Get(ctx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Code{Code: *withPlan.Code},
	})
	require.NoError(t, err, "Get 按 code 查询应成功")
	require.NotNil(t, got.PlanId, "按 code 查询同样应回填 PlanId")
	require.Equal(t, int64(plan.ID), *got.PlanId)

	list, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err, "List 应成功")
	require.Len(t, list.Items, 2)
	byId := make(map[int64]*identityV1.Tenant, len(list.Items))
	for _, item := range list.Items {
		byId[item.GetId()] = item
	}
	require.NotNil(t, byId[int64(withPlan.ID)].PlanId, "List 应为带套餐租户回填 PlanId")
	require.Equal(t, int64(plan.ID), *byId[int64(withPlan.ID)].PlanId)
	require.Nil(t, byId[int64(noPlan.ID)].PlanId, "无套餐租户的 PlanId 应保持 nil")
}

// ---------------------------------------------------------------------------
// 以下为补测：Count / IsExist / BeginTx / 唯一约束映射 / 回收站全链路 /
// AssignTenantAdmin / TenantExists / ListTenantsByIds / AllowMissing。
// ---------------------------------------------------------------------------

// TestTenantRepoSqlite_CountAndIsExist 验证 Count 的全表与过滤计数、IsExist 命中/未命中。
func TestTenantRepoSqlite_CountAndIsExist(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("计数租户ALPHA"),
		Code: trans.Ptr("TENANT_CNT_A"),
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("计数租户BETA"),
		Code: trans.Ptr("TENANT_CNT_B"),
	})
	require.NoError(t, err)

	total, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 2, total, "无过滤应统计全部 2 条")

	filtered, err := repo.Count(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: `{"name__contains":"ALPHA"}`,
		},
	})
	require.NoError(t, err)
	require.Equal(t, 1, filtered, "contains 过滤应只统计命中行")

	created, err := repo.entClient.Client().Tenant.Query().All(ctx)
	require.NoError(t, err)
	exist, err := repo.IsExist(ctx, int64(created[0].ID))
	require.NoError(t, err)
	require.True(t, exist, "已存在租户 IsExist 应为 true")

	exist, err = repo.IsExist(ctx, 99999)
	require.NoError(t, err)
	require.False(t, exist, "不存在租户 IsExist 应为 false")
}

// TestTenantRepoSqlite_CreateDuplicateCode 验证重名/重码撞唯一约束时映射为
// 明确的 BadRequest 提示（可从回收站恢复或彻底删除后重试）。
func TestTenantRepoSqlite_CreateDuplicateCode(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("唯一性租户"),
		Code: trans.Ptr("TENANT_UNIQ_DUP"),
	})
	require.NoError(t, err)

	// 重 code
	_, err = repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("另一个名字"),
		Code: trans.Ptr("TENANT_UNIQ_DUP"),
	})
	require.Error(t, err, "重复 code 应撞唯一约束")

	// 重 name
	_, err = repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("唯一性租户"),
		Code: trans.Ptr("TENANT_UNIQ_OTHER"),
	})
	require.Error(t, err, "重复 name 应撞唯一约束")

	// nil 守卫
	_, err = repo.Create(ctx, nil)
	require.Error(t, err, "nil 数据应返回 BadRequest")
}

// TestTenantRepoSqlite_UpdateAllowMissing 验证 AllowMissing=true 时对不存在 id
// 走创建路径。
func TestTenantRepoSqlite_UpdateAllowMissing(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	err := repo.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:           8888,
		AllowMissing: trans.Ptr(true),
		Data:         &identityV1.Tenant{Name: trans.Ptr("允许缺失租户"), Code: trans.Ptr("TENANT_ALLOW_MISSING")},
	})
	require.NoError(t, err, "AllowMissing 对不存在 id 应走创建路径")

	// 创建路径落库：CreateWithTx 仅在 Data.Id 显式携带时才写指定主键，
	// AllowMissing 分支不回填 req.Id，新行取自增 id（与 user/permission 仓同形态）。
	row, err := repo.entClient.Client().Tenant.Query().Where(tenant.CodeEQ("TENANT_ALLOW_MISSING")).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "允许缺失租户", *row.Name, "创建路径应按载荷落库")

	// 守卫：nil / 缺 Data / 缺 id
	require.Error(t, repo.Update(ctx, nil), "nil 请求应返回 BadRequest")
	require.Error(t, repo.Update(ctx, &identityV1.UpdateTenantRequest{}), "缺 Data 应返回 BadRequest")
	require.Error(t, repo.Update(ctx, &identityV1.UpdateTenantRequest{Data: &identityV1.Tenant{}}),
		"缺 id 应返回 BadRequest")
}

// TestTenantRepoSqlite_BeginTx 验证 BeginTx 的 commit/rollback 双路径：
// finish(true) 提交后行持久；finish(false) 回滚后行消失。
func TestTenantRepoSqlite_BeginTx(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// commit 路径
	tx, finish, err := repo.BeginTx(ctx)
	require.NoError(t, err)
	require.NotNil(t, tx)
	require.NoError(t, tx.Tenant.Create().
		SetName("事务提交租户").
		SetCode("TENANT_TX_COMMIT").
		Exec(ctx))
	require.NoError(t, finish(true), "finish(true) 应提交成功")

	cnt, err := repo.entClient.Client().Tenant.Query().Where(tenant.CodeEQ("TENANT_TX_COMMIT")).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, cnt, "提交后租户应持久")

	// rollback 路径
	tx, finish, err = repo.BeginTx(ctx)
	require.NoError(t, err)
	require.NoError(t, tx.Tenant.Create().
		SetName("事务回滚租户").
		SetCode("TENANT_TX_ROLLBACK").
		Exec(ctx))
	require.NoError(t, finish(false), "finish(false) 应回滚成功")

	cnt, err = repo.entClient.Client().Tenant.Query().Where(tenant.CodeEQ("TENANT_TX_ROLLBACK")).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "回滚后租户应消失")
}

// TestTenantRepoSqlite_RecycleBin 验证回收站全链路：Delete=停车（软删+状态 OFF），
// ListDeleted 列出停车行、Restore 拨回 ON、Purge 硬删；Purge 在营租户被拒。
func TestTenantRepoSqlite_RecycleBin(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	parked, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("回收站租户"),
		Code: trans.Ptr("TENANT_TRASH_A"),
	})
	require.NoError(t, err)
	alive, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("在营租户"),
		Code: trans.Ptr("TENANT_TRASH_B"),
	})
	require.NoError(t, err)

	// 停车
	require.NoError(t, repo.Delete(ctx, &identityV1.DeleteTenantRequest{
		QueryBy: &identityV1.DeleteTenantRequest_Id{Id: parked.GetId()},
	}), "删除（停车）应成功")

	// 停车行从在营查询中消失（软删拦截器过滤）
	exist, err := repo.IsExist(ctx, parked.GetId())
	require.NoError(t, err)
	require.False(t, exist, "停车租户应从在营查询中消失")

	// 回收站列表可见
	deleted, err := repo.ListDeleted(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), deleted.GetTotal(), "回收站应只含 1 条停车租户")
	require.Equal(t, parked.GetId(), deleted.GetItems()[0].GetId())

	// 停车行状态应为 OFF
	parkedRow, err := repo.entClient.Client().Tenant.Query().
		Where(tenant.IDEQ(parked.GetId())).
		Only(schema.SkipSoftDelete(ctx))
	require.NoError(t, err)
	require.Equal(t, tenant.StatusOff, *parkedRow.Status, "停车租户状态应拨 OFF")

	// Restore：拨回 ON、清 deleted_at
	require.NoError(t, repo.Restore(ctx, parked.GetId()), "恢复停车租户应成功")
	exist, err = repo.IsExist(ctx, parked.GetId())
	require.NoError(t, err)
	require.True(t, exist, "恢复后租户应回到在营查询")
	restored, err := repo.entClient.Client().Tenant.Query().Where(tenant.IDEQ(parked.GetId())).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, tenant.StatusOn, *restored.Status, "恢复后状态应拨回 ON")
	require.Nil(t, restored.DeletedAt, "恢复后 deleted_at 应被清空")

	// Purge：只允许停车行；在营租户走 Purge 应报 NotFound
	err = repo.Purge(ctx, alive.GetId())
	require.Error(t, err, "在营租户不允许 Purge")
	require.NoError(t, repo.Delete(ctx, &identityV1.DeleteTenantRequest{
		QueryBy: &identityV1.DeleteTenantRequest_Id{Id: alive.GetId()},
	}), "停车在营租户应成功")
	require.NoError(t, repo.Purge(ctx, alive.GetId()), "Purge 停车租户应硬删")
	cnt, err := repo.entClient.Client().Tenant.Query().Count(schema.SkipSoftDelete(ctx))
	require.NoError(t, err)
	require.Equal(t, 1, cnt, "Purge 后应只剩恢复的那条")

	// Purge 不存在的停车行 → NotFound
	err = repo.Purge(ctx, 99999)
	require.Error(t, err, "Purge 不存在的停车行应报 NotFound")

	// Restore 不存在的行 → NotFound
	err = repo.Restore(ctx, 99999)
	require.Error(t, err, "Restore 不存在的行应报 NotFound")

	// Delete nil 守卫
	require.Error(t, repo.Delete(ctx, nil), "nil 请求应返回 BadRequest")

	// ListDeleted nil 守卫
	_, err = repo.ListDeleted(ctx, nil)
	require.Error(t, err, "nil 请求应返回 BadRequest")
}

// TestTenantRepoSqlite_AssignTenantAdmin 验证事务内给租户指定管理员。
func TestTenantRepoSqlite_AssignTenantAdmin(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("管理员指定租户"),
		Code: trans.Ptr("TENANT_ADMIN_SET"),
	})
	require.NoError(t, err)

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, repo.AssignTenantAdmin(ctx, tx, created.GetId(), int64(9527)), "AssignTenantAdmin 应成功")
	require.NoError(t, tx.Commit())

	row, err := repo.entClient.Client().Tenant.Query().Where(tenant.IDEQ(created.GetId())).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, row.AdminUserID, "admin_user_id 应已被写入")
	require.Equal(t, int64(9527), *row.AdminUserID)
}

// TestTenantRepoSqlite_TenantExists 验证 code / name 单字段冲突检测取 OR 语义
// （此前 AND 漏判单字段冲突）。
func TestTenantRepoSqlite_TenantExists(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &identityV1.Tenant{
		Name: trans.Ptr("存在性租户甲"),
		Code: trans.Ptr("TENANT_EXIST_A"),
	})
	require.NoError(t, err)

	// 按 code 命中
	resp, err := repo.TenantExists(ctx, &identityV1.TenantExistsRequest{
		Code: "TENANT_EXIST_A",
	})
	require.NoError(t, err)
	require.True(t, resp.GetExist(), "code 命中应返回存在")

	// 按 name 命中（与 code 命中的是同一行，OR 语义下仍为存在）
	resp, err = repo.TenantExists(ctx, &identityV1.TenantExistsRequest{
		Name: "存在性租户甲",
	})
	require.NoError(t, err)
	require.True(t, resp.GetExist(), "name 命中应返回存在（OR 语义）")

	// 都不命中
	resp, err = repo.TenantExists(ctx, &identityV1.TenantExistsRequest{
		Code: "TENANT_EXIST_NONE",
		Name: "不存在的名字",
	})
	require.NoError(t, err)
	require.False(t, resp.GetExist(), "code/name 均未命中应返回不存在")
}

// TestTenantRepoSqlite_ListTenantsByIds 验证按 id 列表批量取租户与空列表短路。
func TestTenantRepoSqlite_ListTenantsByIds(t *testing.T) {
	repo := newTenantRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	a, err := repo.Create(ctx, &identityV1.Tenant{Name: trans.Ptr("批量租户甲"), Code: trans.Ptr("TENANT_BYIDS_A")})
	require.NoError(t, err)
	b, err := repo.Create(ctx, &identityV1.Tenant{Name: trans.Ptr("批量租户乙"), Code: trans.Ptr("TENANT_BYIDS_B")})
	require.NoError(t, err)

	byIds, err := repo.ListTenantsByIds(ctx, []int64{a.GetId(), b.GetId()})
	require.NoError(t, err)
	require.Len(t, byIds, 2, "按两个 id 应取回 2 条")

	empty, err := repo.ListTenantsByIds(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, empty, "空 id 列表应返回空结果")
}
