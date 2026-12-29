package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	entCrud "github.com/tx7do/go-crud/entgo"

	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowlog"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// seedWorkflowInstanceRow 落一条实例行（日志外键 instance_id 指向它），返回实例 ID。
func seedWorkflowInstanceRow(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context) int64 {
	t.Helper()
	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")
	row, err := entClient.Client().WorkflowInstance.Create().
		SetDefinitionID(defID).
		SetTenantID(5).
		SetCreatedBy(301).
		SetCreatedAt(time.Now()).
		Save(ctx)
	require.NoError(t, err)
	return row.ID
}

// TestWorkflowLogRepoSqlite_CreateAndListByInstance Create → ListByInstance 读回：
// 动作枚举经 converter 往返、comment/操作人/节点透传。
func TestWorkflowLogRepoSqlite_CreateAndListByInstance(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowLogRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	instID := seedWorkflowInstanceRow(t, entClient, ctx)

	logID, err := repo.Create(ctx, 5, 302, instID, "approve", workflowV1.WorkflowLog_APPROVE.Enum(), "同意出差")
	require.NoError(t, err, "写审批日志应成功")
	require.NotZero(t, logID)

	// 空评论照常落库（SetNillableComment(&comment) 语义：空串也写）。
	_, err = repo.Create(ctx, 5, 301, instID, "", workflowV1.WorkflowLog_SUBMIT.Enum(), "")
	require.NoError(t, err)

	logs, err := repo.ListByInstance(ctx, 5, instID)
	require.NoError(t, err, "审批历史应可读回")
	require.Len(t, logs, 2)

	// 找 APPROVE 行断言枚举往返与字段透传。
	var approveLog *workflowV1.WorkflowLog
	for _, lg := range logs {
		if lg.GetLogAction() == workflowV1.WorkflowLog_APPROVE {
			approveLog = lg
		}
	}
	require.NotNil(t, approveLog, "应读到 APPROVE 日志行")
	require.Equal(t, "approve", approveLog.GetNodeId())
	require.Equal(t, "同意出差", approveLog.GetComment())
	require.Equal(t, int64(302), approveLog.GetCreatedBy(), "操作人应透传")

	// 不存在的实例 → NotFound。
	_, err = repo.ListByInstance(ctx, 5, 9999999)
	require.Error(t, err)

	// 跨租户不可读。
	_, err = repo.ListByInstance(ctx, 6, instID)
	require.Error(t, err)
}

// TestWorkflowLogRepoSqlite_ListByActor “已办”列表：按操作者统计 + 分页 + 动作标签。
func TestWorkflowLogRepoSqlite_ListByActor(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowLogRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	instID := seedWorkflowInstanceRow(t, entClient, ctx)

	_, err := repo.Create(ctx, 5, 302, instID, "approve", workflowV1.WorkflowLog_APPROVE.Enum(), "")
	require.NoError(t, err)
	_, err = repo.Create(ctx, 5, 302, instID, "forward", workflowV1.WorkflowLog_FORWARD.Enum(), "")
	require.NoError(t, err)
	_, err = repo.Create(ctx, 5, 303, instID, "reject", workflowV1.WorkflowLog_REJECT.Enum(), "")
	require.NoError(t, err)

	items, total, err := repo.ListByActor(ctx, 5, 302, 0, 0)
	require.NoError(t, err)
	require.Equal(t, 2, total, "302 的已办应为 2")
	require.Len(t, items, 2)

	labels := map[string]bool{}
	for _, item := range items {
		require.Equal(t, instID, item.GetInstanceId(), "行应带实例 ID")
		labels[item.GetStatusLabel()] = true
	}
	require.True(t, labels["已审批通过"], "APPROVE 应带中文标签")
	require.True(t, labels["已转办"], "FORWARD 应带中文标签")

	// 分页。
	paged, total, err := repo.ListByActor(ctx, 5, 302, 1, 1)
	require.NoError(t, err)
	require.Equal(t, 2, total)
	require.Len(t, paged, 1)

	// REJECT 标签。
	rejectItems, _, err := repo.ListByActor(ctx, 5, 303, 0, 0)
	require.NoError(t, err)
	require.Len(t, rejectItems, 1)
	require.Equal(t, "已审批驳回", rejectItems[0].GetStatusLabel())
}

// TestWorkflowLogRepoSqlite_CreateWithTx 事务内写日志：提交落库、回滚无痕。
func TestWorkflowLogRepoSqlite_CreateWithTx(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowLogRepoForTest(entClient)
	instRepo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	instID := seedWorkflowInstanceRow(t, entClient, ctx)

	require.NoError(t, instRepo.Txn(ctx, func(tx *ent.Tx) error {
		_, err := repo.CreateWithTx(ctx, tx, 5, 302, instID, "approve", workflowV1.WorkflowLog_APPROVE.Enum(), "tx 提交")
		return err
	}), "事务内写日志应成功")

	require.Error(t, instRepo.Txn(ctx, func(tx *ent.Tx) error {
		_, err := repo.CreateWithTx(ctx, tx, 5, 302, instID, "approve", workflowV1.WorkflowLog_APPROVE.Enum(), "tx 回滚")
		if err != nil {
			return err
		}
		return context.Canceled
	}), "fn 报错应透出并回滚")

	logs, err := repo.ListByInstance(ctx, 5, instID)
	require.NoError(t, err)
	require.Len(t, logs, 1, "回滚的那条不应落库")
	require.Equal(t, "tx 提交", logs[0].GetComment())
}

// TestWorkflowLogRepoSqlite_ActionLabelMap logActionLabel 的全枚举映射与 nil 兜底。
func TestWorkflowLogRepoSqlite_ActionLabelMap(t *testing.T) {
	require.Empty(t, logActionLabel(nil), "nil 动作应返回空标签")

	submit := workflowlog.LogActionSubmit
	require.Equal(t, "已提交", logActionLabel(&submit))
	approve := workflowlog.LogActionApprove
	require.Equal(t, "已审批通过", logActionLabel(&approve))
	reject := workflowlog.LogActionReject
	require.Equal(t, "已审批驳回", logActionLabel(&reject))
	forward := workflowlog.LogActionForward
	require.Equal(t, "已转办", logActionLabel(&forward))
	withdraw := workflowlog.LogActionWithdraw
	require.Equal(t, "已撤回", logActionLabel(&withdraw))
}
