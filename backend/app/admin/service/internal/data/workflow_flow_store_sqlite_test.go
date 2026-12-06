package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-wind-flow/contrib/exprlang"
	"github.com/tx7do/go-wind-flow/flow"
	"github.com/tx7do/go-wind-flow/format/windjson"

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
