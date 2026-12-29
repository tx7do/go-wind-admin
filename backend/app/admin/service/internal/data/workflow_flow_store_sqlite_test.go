package data

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-wind-flow/contrib/exprlang"
	"github.com/tx7do/go-wind-flow/flow"
	"github.com/tx7do/go-wind-flow/format/windjson"

	"go-wind-admin/app/admin/service/internal/data/ent/workflowlog"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowtask"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowtoken"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newFlowStoreSqlite 用 enttest helper 构造 sqlite 版 FlowStore（绕开
// bootstrap.Context，直接字面构造；NewFlowStore 生产构造仅多日志来源）。
func newFlowStoreSqlite(t *testing.T) *FlowStore {
	t.Helper()
	return &FlowStore{
		entClient: enttest.NewEntClientForTest(t),
		log:       bLogger.NewHelper(bLogger.NopLogger()),
	}
}

// newWorkflowTestEngine 最小引擎装配（与生产 workflow_engine.go 同构但不挂
// Listener——冒烟测试直接断言存储终态，避免自动通过副作用干扰）。
func newWorkflowTestEngine(t *testing.T, store *FlowStore) *flow.Engine {
	t.Helper()
	return flow.New(
		flow.WithStore(store),
		flow.WithEvaluator(exprlang.New()),
		flow.WithLogger(testFlowLogger{h: store.log}),
		flow.WithImporters(windjson.Importer{}),
	)
}

// testFlowLogger flow.Logger 适配（生产版在 service 包，data 侧测试自持一份）。
type testFlowLogger struct{ h *bLogger.Helper }

func (l testFlowLogger) Printf(format string, args ...any) {
	l.h.Infof(context.Background(), format, args...)
}

// simpleDefJSON 最小两节点定义：start → task(审批人 302) → end。
const simpleDefJSON = `{
	"version": 2,
	"nodes": [
		{"id": "start", "type": "START"},
		{"id": "approve", "type": "TASK", "approvers": [{"type": "USER", "id": 302}]},
		{"id": "end", "type": "END"}
	],
	"edges": [
		{"from": "start", "to": "approve"},
		{"from": "approve", "to": "end"}
	]
}`

// TestWorkflowEngineSqliteSmoke 全链路冒烟：Deploy（经 FlowStore 落
// workflow_definitions）→ Start（实例+令牌+待办三表同事务落库）→ 待办断言 →
// CompleteTask → 实例 APPROVED + 审批日志两行。验证六表映射与 ID 桥接的端到端正确性。
func TestWorkflowEngineSqliteSmoke(t *testing.T) {
	store := newFlowStoreSqlite(t)
	eng := newWorkflowTestEngine(t, store)
	// 六表挂 TenantID mixin（TenantPrivacy 强制 viewer）——系统级链路用
	// SystemContext，与生产调度器同口径。
	ctx := viewer.WithSystemContext(context.Background())

	const tenantID = int64(5)
	const starterID = int64(301)
	const approverID = int64(302)

	// Deploy：定义经 DefinitionStore.Save 落 workflow_definitions。
	_, err := eng.Deploy(ctx, flow.DeployRequest{
		TenantID: FlowIDOf(tenantID),
		Key:      "leave-demo",
		Data:     []byte(simpleDefJSON),
	})
	require.NoError(t, err)

	// 定义行可读回，版本 1。
	maxVer, err := store.Definitions().MaxVersion(ctx, FlowIDOf(tenantID), "leave-demo")
	require.NoError(t, err)
	require.Equal(t, 1, maxVer)

	// Start：推进到审批节点阻塞，产生一条 302 的待办。
	started, _, err := eng.Start(ctx, flow.StartRequest{
		TenantID:     FlowIDOf(tenantID),
		Key:          "leave-demo",
		BusinessKey:  FlowIDOf(9001),
		BusinessType: "LEAVE_DEMO",
		StarterID:    FlowIDOf(starterID),
		Variables:    flow.Vars{"days": 3},
	})
	require.NoError(t, err)
	require.Equal(t, flow.InstanceRunning, started.Status)

	instanceID := FromFlowIDOrZero(started.ID)
	require.NotZero(t, instanceID)

	// 待办断言：302 名下恰一条 PENDING。
	pending, err := store.Tasks().ListPendingByAssignee(ctx, FlowIDOf(tenantID), FlowIDOf(approverID))
	require.NoError(t, err)
	require.Len(t, pending, 1)
	require.Equal(t, started.ID, pending[0].InstanceID)

	// CompleteTask：审批人通过 → 引擎推进到 END，实例 APPROVED。
	err = eng.CompleteTask(ctx, flow.CompleteTaskRequest{
		TaskID:  pending[0].ID,
		ActorID: FlowIDOf(approverID),
		Outcome: flow.OutcomeApprove,
		Comment: "同意",
	})
	require.NoError(t, err)

	inst, err := store.Instances().Get(ctx, started.ID)
	require.NoError(t, err)
	require.Equal(t, flow.InstanceApproved, inst.Status)
	require.Equal(t, FlowIDOf(starterID), inst.StarterID, "StarterID 经 created_by 列往返")
	require.Equal(t, FlowIDOf(9001), inst.BusinessKey)

	// 审批日志：SUBMIT（process.started）+ APPROVE（task.completed）两行。
	events, err := store.History().ListByInstance(ctx, started.ID)
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, flow.EventProcessStarted, events[0].Type)
	require.Equal(t, flow.EventTaskCompleted, events[1].Type)
	require.Equal(t, flow.OutcomeApprove, events[1].Payload["outcome"])
}

func TestFlowStoreSqlite_QueriesTxAuditAndHelpers(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	store := NewFlowStore(bctx, entClient)
	eng := newWorkflowTestEngine(t, store)
	ctx := viewer.WithSystemContext(context.Background())

	// Helper edge cases
	require.Equal(t, "", FlowIDPtrOf(nil))
	v42 := int64(42)
	require.Equal(t, "42", FlowIDPtrOf(&v42))
	_, err := FromFlowID("")
	require.Error(t, err)
	_, err = FromFlowID("not-a-number")
	require.Error(t, err)
	require.Nil(t, unmarshalStrings(""))
	require.Nil(t, unmarshalStrings("not-json"))
	require.Equal(t, []string{"a", "b"}, unmarshalStrings(`["a","b"]`))
	require.Equal(t, "", marshalStrings(nil))
	sVal := marshalStrings([]string{"g1", "g2"})
	require.NotEmpty(t, sVal)
	require.Equal(t, []string{"g1", "g2"}, unmarshalStrings(sVal))

	// WithTx: normal + nested + rollback
	require.NoError(t, store.WithTx(ctx, func(txCtx context.Context) error {
		return store.WithTx(txCtx, func(nestedCtx context.Context) error {
			return nil
		})
	}))
	sentinel := errors.New("rollback me")
	require.ErrorIs(t, store.WithTx(ctx, func(txCtx context.Context) error {
		return sentinel
	}), sentinel)

	// Deploy + Start instance
	const tenantID = int64(7)
	_, err = eng.Deploy(ctx, flow.DeployRequest{
		TenantID: FlowIDOf(tenantID),
		Key:      "leave-extra",
		Data:     []byte(simpleDefJSON),
	})
	require.NoError(t, err)

	defs, err := store.Definitions().List(ctx, FlowIDOf(tenantID), "leave-extra")
	require.NoError(t, err)
	require.NotEmpty(t, defs)

	started, _, err := eng.Start(ctx, flow.StartRequest{
		TenantID:     FlowIDOf(tenantID),
		Key:          "leave-extra",
		BusinessKey:  FlowIDOf(888),
		BusinessType: "LEAVE_EXTRA",
		StarterID:    FlowIDOf(501),
	})
	require.NoError(t, err)
	instanceID := FromFlowIDOrZero(started.ID)

	// Instances List & ListByStatus
	allInsts, err := store.Instances().List(ctx, FlowIDOf(tenantID))
	require.NoError(t, err)
	require.Len(t, allInsts, 1)

	runningInsts, err := store.Instances().ListByStatus(ctx, flow.InstanceRunning)
	require.NoError(t, err)
	require.Len(t, runningInsts, 1)

	approvedInsts, err := store.Instances().ListByStatus(ctx, flow.InstanceApproved)
	require.NoError(t, err)
	require.Empty(t, approvedInsts)

	// AppendAuditLog
	require.NoError(t, store.AppendAuditLog(ctx, tenantID, 501, instanceID, "approve", workflowlog.LogActionForward, "handoff"))
	logs, err := entClient.Client().WorkflowLog.Query().All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, logs)

	// SuspendedInstanceIDs: empty input, then with child_instance_id token
	emptyMap, err := store.SuspendedInstanceIDs(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, emptyMap)

	childTok, err := entClient.Client().WorkflowToken.Create().
		SetInstanceID(instanceID).
		SetNodeID("sub").
		SetTokenStatus(workflowtoken.TokenStatusWaiting).
		SetChildInstanceID(99999).
		SetDueAt(time.Now().Add(-time.Minute)).
		Save(ctx)
	require.NoError(t, err)

	susp, err := store.SuspendedInstanceIDs(ctx, []int64{instanceID})
	require.NoError(t, err)
	require.True(t, susp[instanceID])

	// Tokens().ListDueTimers + Delete
	dueTimers, err := store.Tokens().ListDueTimers(ctx, time.Now())
	require.NoError(t, err)
	require.Len(t, dueTimers, 1)
	require.NoError(t, store.Tokens().Delete(ctx, FlowIDOf(childTok.ID)))

	dueTimers, err = store.Tokens().ListDueTimers(ctx, time.Now())
	require.NoError(t, err)
	require.Empty(t, dueTimers)

	// Tasks().ListUnclaimedByGroups + ListDue
	_, err = entClient.Client().WorkflowTask.Create().
		SetTenantID(tenantID).
		SetInstanceID(instanceID).
		SetNodeID("grp").
		SetTaskStatus(workflowtask.TaskStatusPending).
		SetCandidateGroups(`["hr","finance"]`).
		SetDueAt(time.Now().Add(-time.Minute)).
		Save(ctx)
	require.NoError(t, err)

	unclaimed, err := store.Tasks().ListUnclaimedByGroups(ctx, FlowIDOf(tenantID), []string{"finance"})
	require.NoError(t, err)
	require.Len(t, unclaimed, 1)

	dueTasks, err := store.Tasks().ListDue(ctx, time.Now())
	require.NoError(t, err)
	require.Len(t, dueTasks, 1)

	// Get missing IDs return ErrNotFound
	_, err = store.Instances().Get(ctx, "999999")
	require.ErrorIs(t, err, flow.ErrNotFound)
	_, err = store.Tokens().Get(ctx, "999999")
	require.ErrorIs(t, err, flow.ErrNotFound)
	_, err = store.Tasks().Get(ctx, "999999")
	require.ErrorIs(t, err, flow.ErrNotFound)
}
