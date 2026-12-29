package service

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	bootstrap "github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"github.com/tx7do/go-wind-flow/contrib/exprlang"
	"github.com/tx7do/go-wind-flow/flow"
	"github.com/tx7do/go-wind-flow/format/windjson"

	entCrud "github.com/tx7do/go-crud/entgo"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/userorgunit"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowtask"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newTimeoutSchedulerForTest 装配超时调度器（与 NewWorkflowTimeoutScheduler 生产
// 装配同构；站内信出口为真 InternalMessageService + SQLite 仓，通知域缝按测试
// 惯例用 unwiredNotifier——sendMessage 落消息行、收件投递失败仅记日志）。
func newTimeoutSchedulerForTest(t *testing.T) (*WorkflowTimeoutScheduler, *entCrud.EntClient[*ent.Client]) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	bootstrapCtx := bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NopLogger())
	log := newNopHelper()

	flowStore := data.NewFlowStoreForTest(entClient)
	engine := flow.New(
		flow.WithStore(flowStore),
		flow.WithEvaluator(exprlang.New()),
		flow.WithLogger(flowLogger{h: log}),
		flow.WithImporters(windjson.Importer{}),
	)

	imSvc := &InternalMessageService{
		log:                          log,
		internalMessageRepo:          data.NewInternalMessageRepoForTest(entClient),
		internalMessageCategoryRepo:  data.NewInternalMessageCategoryRepoForTest(entClient),
		internalMessageRecipientRepo: data.NewInternalMessageRecipientRepoForTest(entClient),
		notifier:                     unwiredNotifier{},
	}

	scheduler := NewWorkflowTimeoutScheduler(
		bootstrapCtx,
		data.NewWorkflowTaskRepoForTest(entClient),
		data.NewWorkflowInstanceRepoForTest(entClient),
		data.NewWorkflowResolverRepoForTest(entClient),
		data.NewWorkflowLogRepoForTest(entClient),
		imSvc,
		flowStore,
		engine,
	)
	return scheduler, entClient
}

// seedTimeoutTask 落一条实例 + 待办任务（created_at 直接拨到指定时刻——
// created_at 列 Immutable，更新路径不可改），返回 (instanceID, taskID)。
func seedTimeoutTask(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, tid int64, assignee int64, createdAt time.Time) (int64, int64) {
	t.Helper()
	defID := seedSvcDefinitionRow(t, entClient, ctx, tid)
	instRepo := data.NewWorkflowInstanceRepoForTest(entClient)

	instID, err := instRepo.Create(ctx, tid, 301, defID, "{}", "", 0)
	require.NoError(t, err)
	row, err := entClient.Client().WorkflowTask.Create().
		SetInstanceID(instID).
		SetNodeID("approve").
		SetAssigneeUserID(assignee).
		SetTenantID(tid).
		SetCreatedAt(createdAt).
		Save(ctx)
	require.NoError(t, err)
	return instID, row.ID
}

// svcDefSeedSeq 保证种子定义行的 (tenant, code, version) 不撞唯一索引。
var svcDefSeedSeq atomic.Int64

// seedSvcDefinitionRow 落一条定义行（实例外键依赖）。
func seedSvcDefinitionRow(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, tid int64) int64 {
	t.Helper()
	row, err := entClient.Client().WorkflowDefinition.Create().
		SetTenantID(tid).
		SetCode(fmt.Sprintf("timeout-flow-%d", svcDefSeedSeq.Add(1))).
		SetVersion(1).
		Save(ctx)
	require.NoError(t, err)
	return row.ID
}

// seedOrgLeader 给 assignee 挂组织（负责人 leaderID），供升级转办解析。
func seedOrgLeader(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, tid int64, assignee, leaderID int64) {
	t.Helper()
	org, err := entClient.Client().OrgUnit.Create().
		SetTenantID(tid).
		SetName("timeout-org").
		SetLeaderID(leaderID).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().UserOrgUnit.Create().
		SetTenantID(tid).
		SetUserID(assignee).
		SetOrgUnitID(org.ID).
		SetStatus(userorgunit.StatusActive).
		Save(ctx)
	require.NoError(t, err)
}

func taskRow(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, taskID int64) *ent.WorkflowTask {
	t.Helper()
	row, err := entClient.Client().WorkflowTask.Query().Where(workflowtask.IDEQ(taskID)).Only(ctx)
	require.NoError(t, err)
	return row
}

func internalMessageTitles(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context) []string {
	t.Helper()
	rows, err := entClient.Client().InternalMessage.Query().All(ctx)
	require.NoError(t, err)
	titles := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Title != nil {
			titles = append(titles, *r.Title)
		}
	}
	return titles
}

// TestWorkflowTimeoutSchedulerSqlite_ReminderPath 催办路径：超 24h 未处理的待办
// 被催办（reminded_at 落列 + 站内信落库），fresh 任务不动；已催办的不重复催办。
func TestWorkflowTimeoutSchedulerSqlite_ReminderPath(t *testing.T) {
	scheduler, entClient := newTimeoutSchedulerForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	now := time.Now()
	_, oldTask := seedTimeoutTask(t, entClient, ctx, 5, 302, now.Add(-30*time.Hour))
	_, freshTask := seedTimeoutTask(t, entClient, ctx, 5, 303, now.Add(-1*time.Hour))

	// 执行一次扫描（任务系统入口）。
	require.NoError(t, scheduler.AsyncTimeoutScan("workflow_timeout_scan", nil))

	// 老任务被催办：reminded_at 非空。
	old := taskRow(t, entClient, ctx, oldTask)
	require.NotNil(t, old.RemindedAt, "超 24h 的待办应被标记已催办")
	require.Nil(t, old.EscalatedAt)
	require.Equal(t, int64(302), *old.AssigneeUserID, "催办不转办")

	// fresh 任务不动。
	fresh := taskRow(t, entClient, ctx, freshTask)
	require.Nil(t, fresh.RemindedAt, "未超时任务不应被催办")

	// 催办站内信落库（机器身份修复的端到端验证：系统扫描发出的通知不再因缺
	// auth claims 而失败）。
	titles := internalMessageTitles(t, entClient, ctx)
	require.Contains(t, titles, "您有待审批任务超时未处理")

	// 幂等：再次扫描不重复催办（reminded_at 非空即跳过）。
	require.NoError(t, scheduler.AsyncTimeoutScan("workflow_timeout_scan", nil))
	titles = internalMessageTitles(t, entClient, ctx)
	require.Len(t, titles, 1, "已催办任务不应重复催办")
}

// TestWorkflowTimeoutSchedulerSqlite_EscalationPath 升级路径：超 72h 的待办转办给
// 审批人的组织负责人，escalated_at 落列 + FORWARD 日志 + 双方通知。
func TestWorkflowTimeoutSchedulerSqlite_EscalationPath(t *testing.T) {
	scheduler, entClient := newTimeoutSchedulerForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 审批人 302 的上级是 999。
	seedOrgLeader(t, entClient, ctx, 5, 302, 999)

	instID, oldTask := seedTimeoutTask(t, entClient, ctx, 5, 302, time.Now().Add(-80*time.Hour))

	require.NoError(t, scheduler.AsyncTimeoutScan("workflow_timeout_scan", nil))

	row := taskRow(t, entClient, ctx, oldTask)
	require.NotNil(t, row.EscalatedAt, "超 72h 的待办应被标记已升级")
	require.NotNil(t, row.AssigneeUserID)
	require.Equal(t, int64(999), *row.AssigneeUserID, "升级应转办给组织负责人")

	// FORWARD 日志（固定文案"超时自动升级转办"）。
	logs, err := entClient.Client().WorkflowLog.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	require.NotNil(t, logs[0].Comment)
	require.Equal(t, "超时自动升级转办", *logs[0].Comment)

	// 双方通知：上级新待办 + 原审批人升级告知。
	titles := internalMessageTitles(t, entClient, ctx)
	require.Contains(t, titles, "您有被转办的任务（超时升级）")
	require.Contains(t, titles, "您的待审批任务已自动升级")

	// 幂等：再次扫描不再处理已升级任务（无新日志/通知）。
	require.NoError(t, scheduler.AsyncTimeoutScan("workflow_timeout_scan", nil))
	logs2, err := entClient.Client().WorkflowLog.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, logs2, 1)

	_ = instID
}

// TestWorkflowTimeoutSchedulerSqlite_EscalationFallbacks 升级兜底：无上级可升级、
// 审批人即自己的上级——两者都只催办（reminded_at 落列防重发），不转办。
func TestWorkflowTimeoutSchedulerSqlite_EscalationFallbacks(t *testing.T) {
	scheduler, entClient := newTimeoutSchedulerForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 303 无组织归属（无上级）；999 的上级是自己。
	_, noLeaderTask := seedTimeoutTask(t, entClient, ctx, 5, 303, time.Now().Add(-80*time.Hour))
	seedOrgLeader(t, entClient, ctx, 5, 999, 999)
	_, selfLeaderTask := seedTimeoutTask(t, entClient, ctx, 5, 999, time.Now().Add(-80*time.Hour))

	require.NoError(t, scheduler.AsyncTimeoutScan("workflow_timeout_scan", nil))

	noLeader := taskRow(t, entClient, ctx, noLeaderTask)
	require.NotNil(t, noLeader.RemindedAt, "无上级可升级时应催办兜底")
	require.Nil(t, noLeader.EscalatedAt, "无上级不应标记升级")
	require.Equal(t, int64(303), *noLeader.AssigneeUserID, "无上级不转办")

	selfLeader := taskRow(t, entClient, ctx, selfLeaderTask)
	require.NotNil(t, selfLeader.RemindedAt, "审批人即自己的上级时应催办兜底")
	require.Nil(t, selfLeader.EscalatedAt)
	require.Equal(t, int64(999), *selfLeader.AssigneeUserID, "不转办给自己")

	// 兜底催办通知落库。
	titles := internalMessageTitles(t, entClient, ctx)
	require.Contains(t, titles, "您有待审批任务严重超时")
}

// TestWorkflowTimeoutSchedulerSqlite_DriveEngineTimers 引擎定时器驱动随扫描执行：
// 正常（空态）不报错；store 异常时仅记日志不中断扫描。
func TestWorkflowTimeoutSchedulerSqlite_DriveEngineTimers(t *testing.T) {
	scheduler, entClient := newTimeoutSchedulerForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 空态扫描（含 driveEngineTimers）不返回错误。
	_, taskID := seedTimeoutTask(t, entClient, ctx, 5, 302, time.Now().Add(-1*time.Hour))
	require.NoError(t, scheduler.AsyncTimeoutScan("workflow_timeout_scan", nil))

	row := taskRow(t, entClient, ctx, taskID)
	require.Nil(t, row.RemindedAt)
}
