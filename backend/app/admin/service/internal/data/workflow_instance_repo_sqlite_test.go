package data

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowinstance"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// workflowDefSeedSeq 保证种子定义行的 (tenant, code, version) 不撞唯一索引。
var workflowDefSeedSeq atomic.Int64

// seedWorkflowDefinitionRow 落一条定义行（实例外键 definition_id 指向它）。
func seedWorkflowDefinitionRow(t *testing.T, entClient *ent.Client, ctx context.Context, tid int64, code string) int64 {
	t.Helper()
	row, err := entClient.WorkflowDefinition.Create().
		SetTenantID(tid).
		SetCode(fmt.Sprintf("%s-seed-%d", code, workflowDefSeedSeq.Add(1))).
		SetVersion(1).
		SetCreatedAt(time.Now()).
		Save(ctx)
	require.NoError(t, err)
	return row.ID
}

// TestWorkflowInstanceRepoSqlite_CreateGetUpdateStatusChain Create → GetStatus →
// UpdateStatus → GetState 全链路 + 不存在 id 的行为。
func TestWorkflowInstanceRepoSqlite_CreateGetUpdateStatusChain(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")

	instID, err := repo.Create(ctx, 5, 301, defID, `{"days":3}`, "LEAVE_DEMO", 9001)
	require.NoError(t, err, "创建实例应成功")
	require.NotZero(t, instID)

	// 初始状态 PENDING；GetState 对 PENDING 返回 true。
	status, err := repo.GetStatus(ctx, instID, 5)
	require.NoError(t, err)
	require.Equal(t, workflowV1.WorkflowInstance_PENDING, status)

	pending, err := repo.GetState(ctx, instID, 5)
	require.NoError(t, err)
	require.True(t, pending, "初始状态应为活跃（PENDING）")

	// 不存在 id → NotFound。
	_, err = repo.GetStatus(ctx, 9999999, 5)
	require.Error(t, err, "查询不存在的实例应返回错误")
	_, err = repo.GetState(ctx, 9999999, 5)
	require.Error(t, err, "查询不存在的实例应返回错误")
	_, _, _, err = repo.GetMeta(ctx, 9999999, 5)
	require.Error(t, err)
	_, err = repo.GetFormData(ctx, 9999999, 5)
	require.Error(t, err)

	// 跨租户不可读。
	_, err = repo.GetStatus(ctx, instID, 6)
	require.Error(t, err, "跨租户查询实例应失败")

	// 终结：切换为 APPROVED → GetState 变 false，GetStatus 读回 APPROVED（枚举往返）。
	require.NoError(t, repo.UpdateStatus(ctx, instID, 5, workflowV1.WorkflowInstance_APPROVED.Enum()), "切换状态应成功")

	pending, err = repo.GetState(ctx, instID, 5)
	require.NoError(t, err)
	require.False(t, pending, "终结态应返回 false")

	status, err = repo.GetStatus(ctx, instID, 5)
	require.NoError(t, err)
	require.Equal(t, workflowV1.WorkflowInstance_APPROVED, status)
}

// TestWorkflowInstanceRepoSqlite_TxnAndWithTxVariants Txn 提交/回滚语义与
// CreateWithTx / UpdateStatusWithTx 的事务内变体。
func TestWorkflowInstanceRepoSqlite_TxnAndWithTxVariants(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")

	// 提交路径：事务内 CreateWithTx + UpdateStatusWithTx 一起落库。
	var instID int64
	require.NoError(t, repo.Txn(ctx, func(tx *ent.Tx) error {
		id, cerr := repo.CreateWithTx(ctx, tx, 5, 301, defID, "{}", "", 0)
		if cerr != nil {
			return cerr
		}
		instID = id
		return repo.UpdateStatusWithTx(ctx, tx, id, 5, workflowV1.WorkflowInstance_APPROVED.Enum())
	}), "事务提交应成功")

	status, err := repo.GetStatus(ctx, instID, 5)
	require.NoError(t, err)
	require.Equal(t, workflowV1.WorkflowInstance_APPROVED, status, "事务内建行 + 改状态应一起落库")

	// 回滚路径：fn 返回错误后整批回滚，不留半截行。
	require.Error(t, repo.Txn(ctx, func(tx *ent.Tx) error {
		if _, cerr := repo.CreateWithTx(ctx, tx, 5, 301, defID, "{}", "", 0); cerr != nil {
			return cerr
		}
		return context.Canceled
	}), "fn 报错时 Txn 应把错误透出")

	cnt, err := entClient.Client().WorkflowInstance.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, cnt, "回滚后应只保留提交路径的那一行")
}

// TestWorkflowInstanceRepoSqlite_GetMetaFormData GetMeta 三元组与 creator 缺失的
// Conflict；GetFormData 的 flow:* 保留键剔除。
func TestWorkflowInstanceRepoSqlite_GetMetaFormData(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")

	instID, err := repo.Create(ctx, 5, 301, defID, `{"days":3,"flow:counter":2}`, "LEAVE_DEMO", 9001)
	require.NoError(t, err)

	creator, businessType, businessID, err := repo.GetMeta(ctx, instID, 5)
	require.NoError(t, err)
	require.Equal(t, int64(301), creator)
	require.Equal(t, "LEAVE_DEMO", businessType)
	require.Equal(t, int64(9001), businessID)

	// business 缺省 → 零值。
	instID2, err := repo.Create(ctx, 5, 302, defID, "{}", "", 0)
	require.NoError(t, err)
	creator2, businessType2, businessID2, err := repo.GetMeta(ctx, instID2, 5)
	require.NoError(t, err)
	require.Equal(t, int64(302), creator2)
	require.Empty(t, businessType2, "未设置 business_type 应回空串")
	require.Zero(t, businessID2, "未设置 business_id 应回 0")

	// GetFormData：引擎保留键（flow:*）被剔除，业务键保留。
	formData, err := repo.GetFormData(ctx, instID, 5)
	require.NoError(t, err)
	require.Contains(t, formData, `"days"`, "业务键应保留")
	require.NotContains(t, formData, "flow:", "引擎保留键应被剔除")

	// creator=0 的行 → Conflict（creator missing）。
	badID, err := repo.Create(ctx, 5, 0, defID, "{}", "", 0)
	require.NoError(t, err)
	_, _, _, err = repo.GetMeta(ctx, badID, 5)
	require.Error(t, err, "creator 缺失应返回 Conflict")

	// stripFlowReservedKeys：非对象 JSON 原样返回。
	require.Equal(t, `[{"flow:x":1}]`, stripFlowReservedKeys(`[{"flow:x":1}]`), "非对象 JSON 应原样返回")
	require.Equal(t, `{"a":1}`, stripFlowReservedKeys(`{"a":1}`), "不含保留键的 JSON 应原样返回")
}

// TestWorkflowInstanceRepoSqlite_ListByCreator “我的申请”列表：分页 + 真实总数 +
// 挂起推断（挂有子流程令牌的在途实例展示为 SUSPENDED）。
func TestWorkflowInstanceRepoSqlite_ListByCreator(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")

	// 301 名下三个实例（其一挂子流程令牌），302 一个实例。
	inst1, err := repo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)
	inst2, err := repo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)
	child, err := repo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)
	_, err = repo.Create(ctx, 5, 302, defID, "{}", "", 0)
	require.NoError(t, err)

	// inst1 挂子流程：令牌属于 inst1、child_instance_id 指向 child。
	_, err = entClient.Client().WorkflowToken.Create().
		SetInstanceID(inst1).
		SetNodeID("callActivity").
		SetChildInstanceID(child).
		SetCreatedAt(time.Now()).
		Save(ctx)
	require.NoError(t, err)

	// 全量：301 应有 3 条（inst1 SUSPENDED）。
	items, total, err := repo.ListByCreator(ctx, 5, 301, 0, 0)
	require.NoError(t, err)
	require.Equal(t, 3, total)
	require.Len(t, items, 3)

	// 分页：pageSize=2 → 第一页 2 条、总数 3。
	paged, total, err := repo.ListByCreator(ctx, 5, 301, 1, 2)
	require.NoError(t, err)
	require.Equal(t, 3, total, "分页时总数应返回真实总数")
	require.Len(t, paged, 2)

	var suspendedSeen, normalSeen bool
	for _, item := range items {
		if item.GetInstanceId() == inst1 {
			suspendedSeen = true
			require.Equal(t, workflowV1.WorkflowInstance_SUSPENDED, item.GetInstanceStatus(), "挂有子流程的在途实例应展示为 SUSPENDED")
		} else if item.GetInstanceId() == inst2 {
			normalSeen = true
			require.Equal(t, workflowV1.WorkflowInstance_PENDING, item.GetInstanceStatus())
			require.Equal(t, "进行中", item.GetStatusLabel(), "PENDING 应带中文状态标签")
		}
	}
	require.True(t, suspendedSeen, "应看到挂起实例")
	require.True(t, normalSeen, "应看到普通在途实例")

	// 终结实例不再参与挂起推断：把 child 终结后 inst1 仍 PENDING，但 inst1
	// 的判定只看自身状态（PENDING）与令牌存在性，仍为 SUSPENDED —— 与生产语义一致。
	// 这里改为验证：inst1 走完审批（APPROVED）后不再标 SUSPENDED。
	require.NoError(t, repo.UpdateStatus(ctx, inst1, 5, workflowV1.WorkflowInstance_APPROVED.Enum()))
	items2, _, err := repo.ListByCreator(ctx, 5, 301, 0, 0)
	require.NoError(t, err)
	for _, item := range items2 {
		if item.GetInstanceId() == inst1 {
			require.NotEqual(t, workflowV1.WorkflowInstance_SUSPENDED, item.GetInstanceStatus(), "终结实例不应再标 SUSPENDED")
			require.Equal(t, "已通过", item.GetStatusLabel())
		}
	}

	// 其他租户/创建者不可见。
	_, total6, err := repo.ListByCreator(ctx, 6, 301, 0, 0)
	require.NoError(t, err)
	require.Zero(t, total6, "他租户行不应计入")
}

// TestWorkflowInstanceRepoSqlite_CountByTenantSince 配额计量口径：按租户统计
// since 起的实例数（提交即计，含已终结）。
func TestWorkflowInstanceRepoSqlite_CountByTenantSince(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")

	_, err := repo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)
	inst2, err := repo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)
	require.NoError(t, repo.UpdateStatus(ctx, inst2, 5, workflowV1.WorkflowInstance_REJECTED.Enum()), "终结实例也应计入")

	count, err := repo.CountByTenantSince(ctx, 5, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	require.Equal(t, 2, count, "含已终结实例应计 2")

	count, err = repo.CountByTenantSince(ctx, 5, time.Now().Add(time.Hour))
	require.NoError(t, err)
	require.Zero(t, count, "未来时点起算应为 0")

	count, err = repo.CountByTenantSince(ctx, 6, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	require.Zero(t, count, "他租户应为 0")
}

// TestWorkflowInstanceRepoSqlite_StatusCorruptGuard 状态列被置 NULL 的行按
// "instance state corrupt" Conflict 拒读（GetState / GetStatus 双路径）。
func TestWorkflowInstanceRepoSqlite_StatusCorruptGuard(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")

	instID, err := repo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)

	// 直接把 instance_status 清空（绕过 repo，模拟历史脏数据）。
	_, err = entClient.Client().WorkflowInstance.UpdateOneID(instID).
		ClearInstanceStatus().
		Save(ctx)
	require.NoError(t, err)

	_, err = repo.GetState(ctx, instID, 5)
	require.Error(t, err, "状态列 NULL 应拒读")
	_, err = repo.GetStatus(ctx, instID, 5)
	require.Error(t, err, "状态列 NULL 应拒读")

	// 行仍在（未误删）。
	cnt, err := entClient.Client().WorkflowInstance.Query().Where(workflowinstance.IDEQ(instID)).Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, cnt)
}
