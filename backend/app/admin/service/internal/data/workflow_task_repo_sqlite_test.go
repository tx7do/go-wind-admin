package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	entCrud "github.com/tx7do/go-crud/entgo"

	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowinstance"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowtask"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// seedWorkflowTaskWithRepos 经被测 repo 落一条实例 + 任务，返回 (instanceID, taskID)。
func seedWorkflowTaskWithRepos(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, tenantID, creatorID, assigneeID int64, nodeID string) (int64, int64) {
	t.Helper()
	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, tenantID, "leave-demo")
	taskRepo := NewWorkflowTaskRepoForTest(entClient)
	instRepo := NewWorkflowInstanceRepoForTest(entClient)
	instID, err := instRepo.Create(ctx, tenantID, creatorID, defID, "{}", "", 0)
	require.NoError(t, err)
	taskID, err := taskRepo.Create(ctx, tenantID, creatorID, instID, nodeID, assigneeID)
	require.NoError(t, err)
	return instID, taskID
}

// TestWorkflowTaskRepoSqlite_CreateGetStateUpdateChain Create → GetState →
// UpdateStatus / UpdateAssignee / MarkReminded / MarkEscalated 全链路。
func TestWorkflowTaskRepoSqlite_CreateGetStateUpdateChain(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowTaskRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	instID, taskID := seedWorkflowTaskWithRepos(t, entClient, ctx, 5, 301, 302, "approve")

	// GetState：assignee / pending / 父实例 ID / 节点 ID。
	assignee, pending, gotInstID, nodeID, err := repo.GetState(ctx, taskID, 5)
	require.NoError(t, err, "查询任务状态应成功")
	require.Equal(t, int64(302), assignee)
	require.True(t, pending, "新建任务应为 PENDING")
	require.Equal(t, instID, gotInstID, "父实例 ID 应经 WithInstance 边读取")
	require.Equal(t, "approve", nodeID)

	// 不存在 id / 跨租户 → NotFound。
	_, _, _, _, err = repo.GetState(ctx, 9999999, 5)
	require.Error(t, err)
	_, _, _, _, err = repo.GetState(ctx, taskID, 6)
	require.Error(t, err, "跨租户查询任务应失败")

	// UpdateStatus：PENDING → APPROVED（枚举经 converter 往返）。
	require.NoError(t, repo.UpdateStatus(ctx, taskID, 5, workflowV1.WorkflowTask_APPROVED.Enum()), "切换任务状态应成功")
	_, pending, _, _, err = repo.GetState(ctx, taskID, 5)
	require.NoError(t, err)
	require.False(t, pending, "APPROVED 后不再是 PENDING")

	row, err := entClient.Client().WorkflowTask.Query().Where(workflowtask.IDEQ(taskID)).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, row.TaskStatus)
	require.Equal(t, workflowtask.TaskStatusApproved, *row.TaskStatus)

	// UpdateAssignee 转办。
	require.NoError(t, repo.UpdateAssignee(ctx, taskID, 5, 303), "转办应成功")
	assignee, _, _, _, err = repo.GetState(ctx, taskID, 5)
	require.NoError(t, err)
	require.Equal(t, int64(303), assignee, "转办后指派人应更新")

	// MarkReminded / MarkEscalated：时间戳落列。
	require.NoError(t, repo.MarkReminded(ctx, taskID, 5), "催办标记应成功")
	row, err = entClient.Client().WorkflowTask.Query().Where(workflowtask.IDEQ(taskID)).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, row.RemindedAt, "MarkReminded 后 reminded_at 应非空")
	require.Nil(t, row.EscalatedAt)

	require.NoError(t, repo.MarkEscalated(ctx, taskID, 5), "升级标记应成功")
	row, err = entClient.Client().WorkflowTask.Query().Where(workflowtask.IDEQ(taskID)).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, row.EscalatedAt, "MarkEscalated 后 escalated_at 应非空")
}

// TestWorkflowTaskRepoSqlite_ListPendingByAssignee 待办列表：三重谓词 + 分页。
func TestWorkflowTaskRepoSqlite_ListPendingByAssignee(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowTaskRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 302 两单待办；303 一单待办；302 另有一单已办（APPROVED）。
	_, t1 := seedWorkflowTaskWithRepos(t, entClient, ctx, 5, 301, 302, "approve")
	_, t2 := seedWorkflowTaskWithRepos(t, entClient, ctx, 5, 301, 302, "approve2")
	_, _ = seedWorkflowTaskWithRepos(t, entClient, ctx, 5, 301, 303, "approve")
	_, t4 := seedWorkflowTaskWithRepos(t, entClient, ctx, 5, 301, 302, "approve3")
	require.NoError(t, repo.UpdateStatus(ctx, t4, 5, workflowV1.WorkflowTask_APPROVED.Enum()))

	items, total, err := repo.ListPendingByAssignee(ctx, 5, 302, 0, 0)
	require.NoError(t, err)
	require.Equal(t, 2, total, "302 的待办应为 2（已办不计）")
	require.Len(t, items, 2)
	for _, item := range items {
		require.Equal(t, "待办", item.GetStatusLabel())
		require.NotZero(t, item.GetInstanceId(), "行应带父实例 ID")
		require.NotNil(t, item.TaskId, "行应带任务 ID")
	}

	// 分页：pageSize=1。
	paged, total, err := repo.ListPendingByAssignee(ctx, 5, 302, 1, 1)
	require.NoError(t, err)
	require.Equal(t, 2, total)
	require.Len(t, paged, 1)

	// 他租户 / 无待办用户为空。
	_, total6, err := repo.ListPendingByAssignee(ctx, 6, 302, 0, 0)
	require.NoError(t, err)
	require.Zero(t, total6)
	_, totalNone, err := repo.ListPendingByAssignee(ctx, 5, 999, 0, 0)
	require.NoError(t, err)
	require.Zero(t, totalNone)

	require.NotZero(t, t1)
	require.NotZero(t, t2)
}

// TestWorkflowTaskRepoSqlite_GetDetailByAssignee 任务详情：仅 assignee 本人且
// PENDING 可读；DTO 经 mapper 返回。
func TestWorkflowTaskRepoSqlite_GetDetailByAssignee(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowTaskRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, taskID := seedWorkflowTaskWithRepos(t, entClient, ctx, 5, 301, 302, "approve")

	// 本人可读。
	task, instID, err := repo.GetDetailByAssignee(ctx, taskID, 5, 302)
	require.NoError(t, err, "assignee 本人应可读任务详情")
	require.Equal(t, taskID, task.GetId())
	require.Equal(t, int64(302), task.GetAssigneeUserId())
	require.NotZero(t, instID, "详情应带父实例 ID")

	// 非本人 → NotFound。
	_, _, err = repo.GetDetailByAssignee(ctx, taskID, 5, 303)
	require.Error(t, err)

	// 已办结 → NotFound（谓词含 TaskStatusEQ(PENDING)）。
	require.NoError(t, repo.UpdateStatus(ctx, taskID, 5, workflowV1.WorkflowTask_APPROVED.Enum()))
	_, _, err = repo.GetDetailByAssignee(ctx, taskID, 5, 302)
	require.Error(t, err)
}

// TestWorkflowTaskRepoSqlite_NodeTaskStatusesAndCancels 同节点任务状态读取与
// 各类取消路径（含事务变体）。
func TestWorkflowTaskRepoSqlite_NodeTaskStatusesAndCancels(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowTaskRepoForTest(entClient)
	instRepo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")
	instID, err := instRepo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)

	// 同节点三任务：302/303/304。
	t1, err := repo.Create(ctx, 5, 301, instID, "countersign", 302)
	require.NoError(t, err)
	t2, err := repo.Create(ctx, 5, 301, instID, "countersign", 303)
	require.NoError(t, err)
	_, err = repo.Create(ctx, 5, 301, instID, "countersign", 304)
	require.NoError(t, err)
	// 异节点一任务。
	_, err = repo.Create(ctx, 5, 301, instID, "other-node", 305)
	require.NoError(t, err)

	// ListNodeTaskStatuses：同实例同节点全部状态（含终结）。
	statuses, err := repo.ListNodeTaskStatuses(ctx, 5, instID, "countersign")
	require.NoError(t, err)
	require.Len(t, statuses, 3, "同节点应读到 3 条任务")
	require.NoError(t, repo.UpdateStatus(ctx, t1, 5, workflowV1.WorkflowTask_APPROVED.Enum()))
	statuses, err = repo.ListNodeTaskStatuses(ctx, 5, instID, "countersign")
	require.NoError(t, err)
	require.Contains(t, statuses, workflowtask.TaskStatusApproved, "终结状态应如实读出")

	// CancelPendingByInstanceNode 排除语义：t1 已 APPROVED 不动，t2/t3 取消，
	// exclude=t2 → 只有 t3 被取消。
	require.NoError(t, repo.CancelPendingByInstanceNode(ctx, 5, instID, "countersign", t2))
	row2, err := entClient.Client().WorkflowTask.Query().Where(workflowtask.IDEQ(t2)).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, workflowtask.TaskStatusPending, *row2.TaskStatus, "被排除的任务不应被取消")
	row3, err := entClient.Client().WorkflowTask.Query().
		Where(workflowtask.HasInstanceWith(workflowinstance.IDEQ(instID)), workflowtask.NodeIDEQ("countersign")).
		All(ctx)
	require.NoError(t, err)
	cancelledCnt := 0
	for _, r := range row3 {
		if r.ID != t1 && r.ID != t2 && r.TaskStatus != nil && *r.TaskStatus == workflowtask.TaskStatusCancelled {
			cancelledCnt++
		}
	}
	require.Equal(t, 1, cancelledCnt, "排除 t2 后应只有 t3 被取消")

	// ListPendingAssigneesByInstance / HasPendingByInstance。
	// t2 被排除仍 PENDING（303），t1 已 APPROVED，t3 已取消 → 待办 303 + 305。
	assignees, err := repo.ListPendingAssigneesByInstance(ctx, 5, instID)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{303, 305}, assignees)
	has, err := repo.HasPendingByInstance(ctx, 5, instID)
	require.NoError(t, err)
	require.True(t, has)

	// CancelAllByInstanceNode：不限状态全清（回退边场景）。
	require.NoError(t, repo.CancelAllByInstanceNode(ctx, 5, instID, "countersign"))
	allCancelled, err := entClient.Client().WorkflowTask.Query().
		Where(workflowtask.HasInstanceWith(workflowinstance.IDEQ(instID)), workflowtask.NodeIDEQ("countersign")).
		All(ctx)
	require.NoError(t, err)
	for _, r := range allCancelled {
		require.Equal(t, workflowtask.TaskStatusCancelled, *r.TaskStatus, "不限状态全清后同节点应全为 CANCELLED")
	}

	// HasPendingByInstance：other-node 仍有待办。
	has, err = repo.HasPendingByInstance(ctx, 5, instID)
	require.NoError(t, err)
	require.True(t, has)
	require.NoError(t, repo.CancelAllPendingByInstance(ctx, 5, instID))
	has, err = repo.HasPendingByInstance(ctx, 5, instID)
	require.NoError(t, err)
	require.False(t, has, "全部取消后应无待办")
}

// TestWorkflowTaskRepoSqlite_WithTxVariants 事务内变体：CreateWithTx /
// UpdateStatusWithTx / UpdateAssigneeWithTx / CancelPendingByInstanceNodeWithTx /
// CancelAllPendingByInstanceWithTx / CancelAllByInstanceNodeWithTx。
func TestWorkflowTaskRepoSqlite_WithTxVariants(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowTaskRepoForTest(entClient)
	instRepo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")
	instID, err := instRepo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)

	var t1, t2 int64
	require.NoError(t, instRepo.Txn(ctx, func(tx *ent.Tx) error {
		if t1, err = repo.CreateWithTx(ctx, tx, 5, 301, instID, "node-a", 302); err != nil {
			return err
		}
		if t2, err = repo.CreateWithTx(ctx, tx, 5, 301, instID, "node-a", 303); err != nil {
			return err
		}
		if err := repo.UpdateStatusWithTx(ctx, tx, t1, 5, workflowV1.WorkflowTask_APPROVED.Enum()); err != nil {
			return err
		}
		if err := repo.UpdateAssigneeWithTx(ctx, tx, t2, 5, 306); err != nil {
			return err
		}
		if err := repo.CancelAllPendingByInstanceWithTx(ctx, tx, 5, instID); err != nil {
			return err
		}
		return repo.CancelAllByInstanceNodeWithTx(ctx, tx, 5, instID, "node-a")
	}), "事务内批量任务操作应成功")

	rows, err := entClient.Client().WorkflowTask.Query().
		Where(workflowtask.HasInstanceWith(workflowinstance.IDEQ(instID))).
		All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	for _, r := range rows {
		require.Equal(t, workflowtask.TaskStatusCancelled, *r.TaskStatus, "CancelAllByInstanceNodeWithTx 应全清该节点")
	}
	row2, err := entClient.Client().WorkflowTask.Query().Where(workflowtask.IDEQ(t2)).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(306), *row2.AssigneeUserID, "事务内转办应生效")

	// 事务回滚：CreateWithTx 建的行不落库。
	require.Error(t, instRepo.Txn(ctx, func(tx *ent.Tx) error {
		if _, cerr := repo.CreateWithTx(ctx, tx, 5, 301, instID, "node-b", 307); cerr != nil {
			return cerr
		}
		return context.Canceled
	}))
	cnt, err := entClient.Client().WorkflowTask.Query().
		Where(workflowtask.HasInstanceWith(workflowinstance.IDEQ(instID)), workflowtask.NodeIDEQ("node-b")).
		Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "回滚后 node-b 不应留行")

	// CancelPendingByInstanceNodeWithTx 提交路径。
	require.NoError(t, instRepo.Txn(ctx, func(tx *ent.Tx) error {
		if _, cerr := repo.CreateWithTx(ctx, tx, 5, 301, instID, "node-c", 308); cerr != nil {
			return cerr
		}
		return repo.CancelPendingByInstanceNodeWithTx(ctx, tx, 5, instID, "node-c", 0)
	}))
	cnt, err = entClient.Client().WorkflowTask.Query().
		Where(workflowtask.HasInstanceWith(workflowinstance.IDEQ(instID)), workflowtask.NodeIDEQ("node-c"), workflowtask.TaskStatusEQ(workflowtask.TaskStatusPending)).
		Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "node-c 的待办应被事务内取消")
}

// TestWorkflowTaskRepoSqlite_ListAllPendingWithAge 超时调度扫描口径：
// 全租户 PENDING + assignee/node/instance 齐全才入列，RemindedAt/EscalatedAt 透出。
func TestWorkflowTaskRepoSqlite_ListAllPendingWithAge(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowTaskRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 租户 5 一单合格待办。
	_, goodID := seedWorkflowTaskWithRepos(t, entClient, ctx, 5, 301, 302, "approve")
	require.NoError(t, repo.MarkReminded(ctx, goodID, 5))

	// 跨租户（6）一单合格待办。
	_, otherTenantID := seedWorkflowTaskWithRepos(t, entClient, ctx, 6, 401, 402, "approve")
	require.NoError(t, repo.MarkEscalated(ctx, otherTenantID, 6))

	// assignee=0 → 剔除。
	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")
	instRepo := NewWorkflowInstanceRepoForTest(entClient)
	instID, err := instRepo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)
	_, err = repo.Create(ctx, 5, 301, instID, "no-assignee", 0)
	require.NoError(t, err)
	// nodeID="" → 剔除。
	_, err = repo.Create(ctx, 5, 301, instID, "", 303)
	require.NoError(t, err)

	tasks, err := repo.ListAllPendingWithAge(ctx)
	require.NoError(t, err)
	require.Len(t, tasks, 2, "仅 assignee/node 齐全的两单应入列")

	byID := map[int64]PendingTaskInfo{}
	for _, tk := range tasks {
		byID[tk.TaskID] = tk
	}
	good, ok := byID[goodID]
	require.True(t, ok, "租户 5 的合格待办应入列")
	require.Equal(t, int64(302), good.Assignee)
	require.Equal(t, int64(5), good.TenantID)
	require.Equal(t, "approve", good.NodeID)
	require.NotNil(t, good.RemindedAt, "已催办时间应透出")
	require.Nil(t, good.EscalatedAt)

	other, ok := byID[otherTenantID]
	require.True(t, ok, "租户 6 的合格待办应入列（跨租户全量扫描）")
	require.Equal(t, int64(6), other.TenantID)
	require.NotNil(t, other.EscalatedAt, "已升级时间应透出")
	require.False(t, other.CreatedAt.IsZero(), "创建时间应透出")
}

// TestWorkflowTaskRepoSqlite_DeleteCascadeViaInstance 删除实例级联清任务
// （schema OnDelete: Cascade）——repo 未暴露 Delete，级联行为属表契约。
func TestWorkflowTaskRepoSqlite_DeleteCascadeViaInstance(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowTaskRepoForTest(entClient)
	instRepo := NewWorkflowInstanceRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	defID := seedWorkflowDefinitionRow(t, entClient.Client(), ctx, 5, "leave-demo")
	instID, err := instRepo.Create(ctx, 5, 301, defID, "{}", "", 0)
	require.NoError(t, err)
	_, err = repo.Create(ctx, 5, 301, instID, "approve", 302)
	require.NoError(t, err)

	_, err = entClient.Client().WorkflowInstance.Delete().Where(workflowinstance.IDEQ(instID)).Exec(ctx)
	require.NoError(t, err)
	cnt, err := entClient.Client().WorkflowTask.Query().
		Where(workflowtask.HasInstanceWith(workflowinstance.IDEQ(instID))).
		Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "删除实例应级联清任务")

	require.NoError(t, repo.UpdateStatus(ctx, 9999999, 5, workflowV1.WorkflowTask_APPROVED.Enum()), "批量更新不存在 id 按 0 行命中处理（不报错）")
}
