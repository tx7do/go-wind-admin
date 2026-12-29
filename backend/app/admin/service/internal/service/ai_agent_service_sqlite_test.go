// AiAgentService 服务 RPC 层的 SQLite 内存库集成测试（白盒，包内测试）。
//
// 引擎/脚本/HTTP 节点的缝已有 ai_agent_engine_test.go / ai_agent_http_node_test.go /
// ai_tools_test.go / ai_agent_run_task_sqlite_test.go / ai_agent_revision_sqlite_test.go；
// 这里只补服务 RPC 层此前未覆盖的缺口：
//   - CRUD 读口与入参守卫（List/Get/Create/Delete/ListRuns/GetRun/ListRevisions/
//     RestoreRevision 的 nil/零值 400 分支）；
//   - Create 的操作人/租户注入与非法图 400（先拦后建，不落行）；
//   - Run 守卫：应用不存在/停用/图损坏 400，执行期失败落 FAILED 台账；
//   - Run 配额闸：租户套餐 AI_TOKENS 用尽后拒绝发起（平台用户不限）；
//   - loadSubflowGraph 真实现（应用缺失/停用/图损坏/合法）；
//   - runLLMForAgent（假 OpenAI SSE）：提供商禁用/不存在/无默认 → 错误，
//     正常路径 → 答案回传 + 用量流水落库；
//   - searchKnowledgeForAgent 无 baseId 报错；
//   - Register 两个装配缝（幂等覆盖、nil 不覆盖）。
package service

import (
	"context"
	"testing"

	"github.com/sashabaranov/go-openai"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	aiV1 "go-wind-admin/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/aiagentrun"
	"go-wind-admin/app/admin/service/internal/data/ent/planquota"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/sseevent"
)

// aiAgentSvcOperator 平台管理员操作者上下文（平台用户不过 AI_TOKENS 配额闸）。
func aiAgentSvcOperator(ctx context.Context, userID int64) context.Context {
	return auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId: userID, TenantId: trans.Ptr(int64(0)), IsPlatformAdmin: trans.Ptr(true),
	})
}

// newAiAgentSvcForTest 白盒构造 AiAgentService：全量 repo 走 testkit 构造器，
// SSE 发布者用 ai_chat 测试的记录桩（断言推送帧），scriptRuntime 按需装配。
func newAiAgentSvcForTest(t *testing.T, entClient *entCrud.EntClient[*ent.Client], withScript bool) (*AiAgentService, *aiChatPublisherStub) {
	t.Helper()
	pub := &aiChatPublisherStub{}
	svc := &AiAgentService{
		log:           bLogger.NewHelper(bLogger.NopLogger()),
		appRepo:       data.NewAiAgentAppRepoForTest(entClient),
		runRepo:       data.NewAiAgentRunRepoForTest(entClient),
		providerRepo:  data.NewAiProviderRepoForTest(entClient),
		knowledgeRepo: nil,
		usageLogRepo:  data.NewAiUsageLogRepoForTest(entClient),
		revisionRepo:  data.NewAiAgentRevisionRepoForTest(entClient),
		runPublisher:  pub,
	}
	if withScript {
		svc.scriptRuntime = newScriptRuntimeForTest(t, entClient, true)
	}
	return svc, pub
}

// aiAgentSvcSeedApp 直插一行应用（enabled 可指定，graph 可空）。
func aiAgentSvcSeedApp(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, name, graph string, enabled bool) int64 {
	t.Helper()
	row, err := entClient.Client().AiAgentApp.Create().
		SetName(name).
		SetNillableGraph(trans.Ptr(graph)).
		SetEnabled(enabled).
		SetNillableTenantID(trans.Ptr(int64(0))).
		Save(ctx)
	require.NoError(t, err)
	return row.ID
}

// TestAiAgentService_Sqlite_CrudGuards CRUD 读口与入参守卫。
func TestAiAgentService_Sqlite_CrudGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc, _ := newAiAgentSvcForTest(t, entClient, false)
	ctx := enttest.NewSystemContext(context.Background())

	// List 空表
	resp, err := svc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Empty(t, resp.GetItems())

	// Get 守卫：nil req / 零 id
	_, err = svc.Get(ctx, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "id is required")
	_, err = svc.Get(ctx, &aiV1.GetAiAgentAppRequest{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "id is required")

	// Create 守卫：nil req / nil data / 非法图（400 且不落行）
	opCtx := aiAgentSvcOperator(ctx, 42)
	_, err = svc.Create(opCtx, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid parameter")
	_, err = svc.Create(opCtx, &aiV1.CreateAiAgentAppRequest{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid parameter")
	_, err = svc.Create(opCtx, &aiV1.CreateAiAgentAppRequest{Data: &aiV1.AiAgentApp{
		Name: trans.Ptr("坏图应用"), Graph: trans.Ptr("{not-json"),
	}})
	require.Error(t, err, "无法解析的图必须在 Create 阶段被 400")
	_, err = svc.Create(opCtx, &aiV1.CreateAiAgentAppRequest{Data: &aiV1.AiAgentApp{
		Name: trans.Ptr("无终点的图"), Graph: trans.Ptr(`{"nodes":[{"id":"start_1","type":"start","data":{}}]}`),
	}})
	require.Error(t, err, "过不了静态校验的图必须在 Create 阶段被 400")

	rows, err := entClient.Client().AiAgentApp.Query().All(ctx)
	require.NoError(t, err)
	require.Empty(t, rows, "被拒绝的 Create 不应落任何行")

	// Create 成功：空图（先建壳后画图）+ 操作人/租户注入
	created, err := svc.Create(opCtx, &aiV1.CreateAiAgentAppRequest{Data: &aiV1.AiAgentApp{
		Name: trans.Ptr("空壳应用"),
	}})
	require.NoError(t, err)
	require.NotNil(t, created.GetId())
	require.Equal(t, "空壳应用", created.GetName())
	require.EqualValues(t, 42, created.GetCreatedBy(), "CreatedBy 应注入操作人")

	// Get 命中
	got, err := svc.Get(opCtx, &aiV1.GetAiAgentAppRequest{Id: created.GetId()})
	require.NoError(t, err)
	require.Equal(t, "空壳应用", got.GetName())

	// List 一行
	resp, err = svc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetTotal())

	// Delete 守卫 + 成功
	_, err = svc.Delete(opCtx, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "id is required")
	_, err = svc.Delete(opCtx, &aiV1.DeleteAiAgentAppRequest{})
	require.Error(t, err)
	_, err = svc.Delete(opCtx, &aiV1.DeleteAiAgentAppRequest{Id: created.GetId()})
	require.NoError(t, err)
	resp, err = svc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Empty(t, resp.GetItems(), "删除后列表应为空")
}

// TestAiAgentService_Sqlite_Revisions 读口与守卫（SAVE/RESTORE 语义已在
// ai_agent_revision_sqlite_test.go 全覆盖，这里只补 RPC 守卫分支）。
func TestAiAgentService_Sqlite_Revisions(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc, _ := newAiAgentSvcForTest(t, entClient, false)
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := aiAgentSvcOperator(ctx, 43)

	// ListRevisions 守卫：nil req / 零 appId
	_, err := svc.ListRevisions(opCtx, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "appId is required")
	_, err = svc.ListRevisions(opCtx, &aiV1.ListAiAgentRevisionsRequest{})
	require.Error(t, err)

	// RestoreRevision 守卫：nil req / 零 id / 快照不存在 / 快照图非法
	_, err = svc.RestoreRevision(opCtx, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "id is required")
	_, err = svc.RestoreRevision(opCtx, &aiV1.RestoreAiAgentRevisionRequest{})
	require.Error(t, err)
	_, err = svc.RestoreRevision(opCtx, &aiV1.RestoreAiAgentRevisionRequest{Id: 424242})
	require.Error(t, err, "恢复不存在的快照应报错")

	// 落一行非法快照图：恢复必须 400 且不写任何新快照/不改主表
	appID := aiAgentSvcSeedApp(t, entClient, ctx, "恢复守卫应用", agentGraphV1, true)
	badSnap, err := entClient.Client().AiAgentRevision.Create().
		SetAppID(appID).
		SetGraph("{broken").
		SetSource("SAVE").
		Save(ctx)
	require.NoError(t, err)
	snapBefore, err := entClient.Client().AiAgentRevision.Query().All(ctx)
	require.NoError(t, err)
	_, err = svc.RestoreRevision(opCtx, &aiV1.RestoreAiAgentRevisionRequest{Id: badSnap.ID})
	require.Error(t, err, "快照 graph 过不了静态校验必须 400")
	snapAfter, err := entClient.Client().AiAgentRevision.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, snapAfter, len(snapBefore), "被拒绝的恢复不应留下任何 RESTORE 快照")

	// ListRevisions 正常返回
	items, err := svc.ListRevisions(opCtx, &aiV1.ListAiAgentRevisionsRequest{AppId: appID})
	require.NoError(t, err)
	require.Len(t, items.GetItems(), 1)
}

// TestAiAgentService_Sqlite_RunGuards Run 的入参与应用状态守卫、
// 执行期失败落 FAILED 台账。
func TestAiAgentService_Sqlite_RunGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc, _ := newAiAgentSvcForTest(t, entClient, true)
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := aiAgentSvcOperator(ctx, 44)

	// 守卫：nil req / 零 id / 应用不存在
	_, err := svc.Run(opCtx, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "id is required")
	_, err = svc.Run(opCtx, &aiV1.RunAiAgentAppRequest{})
	require.Error(t, err)
	_, err = svc.Run(opCtx, &aiV1.RunAiAgentAppRequest{Id: 424242})
	require.Error(t, err, "不存在的应用必须报错")

	// 停用应用：400，不落台账
	disabledID := aiAgentSvcSeedApp(t, entClient, ctx, "停用应用", agentGraphV1, false)
	_, err = svc.Run(opCtx, &aiV1.RunAiAgentAppRequest{Id: disabledID})
	require.Error(t, err)
	require.Contains(t, err.Error(), "ai agent app is disabled")

	// 图损坏：400
	brokenID := aiAgentSvcSeedApp(t, entClient, ctx, "坏图应用", "{broken", true)
	_, err = svc.Run(opCtx, &aiV1.RunAiAgentAppRequest{Id: brokenID})
	require.Error(t, err)
	require.Contains(t, err.Error(), "not valid JSON")

	// 执行期失败（脚本抛错）：Run 返回台账行，状态 FAILED，error 带出
	failGraph := `{"nodes":[` +
		`{"id":"start_1","type":"start","position":{"x":0,"y":0},"data":{"inputVars":[{"name":"question","label":"问题","required":true}]}},` +
		`{"id":"script_1","type":"script","position":{"x":0,"y":0},"data":{"language":"lua","source":"function execute()\n  error(\"boom\")\nend"}},` +
		`{"id":"end_1","type":"end","position":{"x":0,"y":0},"data":{"output":"never"}}` +
		`],"edges":[` +
		`{"id":"e1","source":"start_1","target":"script_1"},` +
		`{"id":"e2","source":"script_1","target":"end_1"}]}`
	failAppID := aiAgentSvcSeedApp(t, entClient, ctx, "必败应用", failGraph, true)
	run, err := svc.Run(opCtx, &aiV1.RunAiAgentAppRequest{
		Id:    failAppID,
		Input: map[string]string{"question": "必败"},
	})
	require.NoError(t, err, "图执行失败不等于 RPC 失败：结论落台账")
	require.Equal(t, aiV1.AiAgentRun_FAILED, run.GetStatus())
	require.Contains(t, run.GetError(), "boom")

	runs, err := entClient.Client().AiAgentRun.Query().
		Where(aiagentrun.AppIDEQ(failAppID)).
		All(ctx)
	require.NoError(t, err)
	require.Len(t, runs, 1)
	require.Equal(t, aiagentrun.StatusFailed, runs[0].Status)

	// GetRun / ListRuns
	_, err = svc.GetRun(opCtx, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "id is required")
	gotRun, err := svc.GetRun(opCtx, &aiV1.GetAiAgentRunRequest{Id: run.GetId()})
	require.NoError(t, err)
	require.Equal(t, run.GetId(), gotRun.GetId())
	listRuns, err := svc.ListRuns(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), listRuns.GetTotal())
}

// TestAiAgentService_Sqlite_RunHappy SSE 推送帧与成功落账（script 冒烟图）。
func TestAiAgentService_Sqlite_RunHappy(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc, pub := newAiAgentSvcForTest(t, entClient, true)
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := aiAgentSvcOperator(ctx, 45)

	appID := aiAgentSvcSeedApp(t, entClient, ctx, "成功冒烟应用", agentRunTaskSmokeGraph, true)
	run, err := svc.Run(opCtx, &aiV1.RunAiAgentAppRequest{
		Id:    appID,
		Input: map[string]string{"question": "你好"},
	})
	require.NoError(t, err)
	require.Equal(t, aiV1.AiAgentRun_SUCCEEDED, run.GetStatus())
	require.Contains(t, run.GetOutput(), "脚本输出:你好")
	require.NotEmpty(t, run.GetTrace())

	frames := pub.named(sseevent.AgentRun)
	require.NotEmpty(t, frames, "Run 应经 SSE 发布者推出至少一帧事件")
	for _, f := range frames {
		require.Equal(t, "45", string(f.streamId), "流 ID 应为操作人用户 ID")
	}
}

// TestAiAgentService_Sqlite_RunQuotaExceeded 租户套餐 AI_TOKENS 配额闸：
// 当月用量达限额后 Run 拒绝发起（平台用户不受闸）。
func TestAiAgentService_Sqlite_RunQuotaExceeded(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc, _ := newAiAgentSvcForTest(t, entClient, false)
	ctx := enttest.NewSystemContext(context.Background())

	// 种子：租户 → 套餐 → AI_TOKENS 配额 100
	plan, err := entClient.Client().Plan.Create().
		SetNillableName(trans.Ptr("配额测试套餐")).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().PlanQuota.Create().
		SetPlan(plan).
		SetQuotaType(planquota.QuotaTypeAiTokens).
		SetQuotaValue(100).
		Save(ctx)
	require.NoError(t, err)
	tenant, err := entClient.Client().Tenant.Create().
		SetNillableName(trans.Ptr("配额测试租户")).
		SetNillableCode(trans.Ptr("AGENT_QUOTA_TENANT")).
		SetPlan(plan).
		Save(ctx)
	require.NoError(t, err)

	// 当月用量打到限额
	require.NoError(t, svc.usageLogRepo.Create(ctx, &aiV1.AiUsageLog{
		UserId:      trans.Ptr(int64(9)),
		TenantId:    trans.Ptr(tenant.ID),
		TotalTokens: trans.Ptr(uint32(100)),
	}))

	appID := aiAgentSvcSeedApp(t, entClient, ctx, "配额应用", agentGraphV1, true)
	tenantOpCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId: 9, TenantId: trans.Ptr(tenant.ID),
	})
	_, err = svc.Run(tenantOpCtx, &aiV1.RunAiAgentAppRequest{Id: appID})
	require.Error(t, err)
	require.Contains(t, err.Error(), "ai token quota exceeded")

	// 平台用户（tenant 0）不过配额闸：同应用可发起（图合法 → 执行成功）
	runsBefore, err := entClient.Client().AiAgentRun.Query().All(ctx)
	require.NoError(t, err)
	platCtx := aiAgentSvcOperator(ctx, 1)
	_, err = svc.Run(platCtx, &aiV1.RunAiAgentAppRequest{Id: appID})
	require.NoError(t, err)
	runsAfter, err := entClient.Client().AiAgentRun.Query().All(ctx)
	require.NoError(t, err)
	require.Equal(t, len(runsBefore)+1, len(runsAfter), "平台用户不受配额闸限制")
}

// TestAiAgentService_Sqlite_SubflowGraph loadSubflowGraph 真实现四分支。
func TestAiAgentService_Sqlite_SubflowGraph(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc, _ := newAiAgentSvcForTest(t, entClient, false)
	ctx := enttest.NewSystemContext(context.Background())

	// 应用不存在
	_, _, err := svc.loadSubflowGraph(ctx, 424242)
	require.Error(t, err)

	// 停用
	disabledID := aiAgentSvcSeedApp(t, entClient, ctx, "停用子图", agentGraphV1, false)
	_, _, err = svc.loadSubflowGraph(ctx, disabledID)
	require.Error(t, err)
	require.Contains(t, err.Error(), "is disabled")

	// 图损坏
	brokenID := aiAgentSvcSeedApp(t, entClient, ctx, "坏图子图", "{broken", true)
	_, _, err = svc.loadSubflowGraph(ctx, brokenID)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid graph")

	// 合法：返回应用名与解析后的图
	okID := aiAgentSvcSeedApp(t, entClient, ctx, "合法子图", agentGraphV1, true)
	name, g, err := svc.loadSubflowGraph(ctx, okID)
	require.NoError(t, err)
	require.Equal(t, "合法子图", name)
	require.NotNil(t, g)
	require.Len(t, g.Nodes, 2)
}

// TestAiAgentService_Sqlite_LLMNode runLLMForAgent：提供商守卫 + 假 LLM
// 正常路径（答案回传 + 用量流水落库）。
func TestAiAgentService_Sqlite_LLMNode(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc, _ := newAiAgentSvcForTest(t, entClient, false)
	ctx := enttest.NewSystemContext(context.Background())
	operator := &authenticationV1.UserTokenPayload{UserId: 46, TenantId: trans.Ptr(int64(0))}

	node := func(data map[string]any) *agentGraphNode {
		return &agentGraphNode{ID: "llm_1", Type: "llm", Data: data}
	}

	// 无任何提供商：默认解析失败
	_, _, err := svc.runLLMForAgent(operator)(ctx, node(map[string]any{}), "sys", "hi")
	require.Error(t, err)

	// 显式指定不存在的提供商
	_, _, err = svc.runLLMForAgent(operator)(ctx, node(map[string]any{"providerId": float64(424242)}), "sys", "hi")
	require.Error(t, err)

	// 显式指定已禁用的提供商
	disabledID := aiChatSeedProvider(t, entClient, ctx, "Agent 停用提供商", "http://127.0.0.1:9/v1", false, false)
	_, _, err = svc.runLLMForAgent(operator)(ctx, node(map[string]any{"providerId": float64(disabledID)}), "sys", "hi")
	require.Error(t, err)
	require.Contains(t, err.Error(), "is disabled")

	// 正常路径：默认启用提供商 + 假 LLM（SSE 纯文本 + usage 帧）
	srv, bodies := startAiChatFakeLLM(t)
	defaultID := aiChatSeedProvider(t, entClient, ctx, "Agent 默认提供商", srv.URL+"/v1", true, true)
	answer, usage, err := svc.runLLMForAgent(operator)(ctx,
		node(map[string]any{"model": "test-model"}), "你是系统", "帮我总结")
	require.NoError(t, err)
	require.Equal(t, "你好，世界", answer)
	require.Equal(t, int64(18), usage.Total, "usage 帧的 total_tokens 应带出")

	// 请求消息形态：system + user 两条
	require.NotEmpty(t, bodies())
	last := bodies()[len(bodies())-1]
	msgs, ok := last["messages"].([]any)
	require.True(t, ok)
	require.Len(t, msgs, 2)

	// 用量流水落库（usage.TotalTokens>0 分支）
	logs, err := svc.usageLogRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, logs.GetItems(), "LLM 节点应落一条用量流水")
	require.Equal(t, defaultID, logs.GetItems()[0].GetProviderId())
	require.EqualValues(t, 18, logs.GetItems()[0].GetTotalTokens())

	// temperature 透传（有值分支不炸即可）
	_, _, err = svc.runLLMForAgent(operator)(ctx,
		node(map[string]any{"model": "test-model", "temperature": 0.5}), "", "再来一次")
	require.NoError(t, err)
}

// TestAiAgentService_Sqlite_KnowledgeNodeGuard searchKnowledgeForAgent
// 无 baseId 必须报错（不触网）。
func TestAiAgentService_Sqlite_KnowledgeNodeGuard(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc, _ := newAiAgentSvcForTest(t, entClient, false)
	ctx := enttest.NewSystemContext(context.Background())
	operator := &authenticationV1.UserTokenPayload{UserId: 47, TenantId: trans.Ptr(int64(0))}

	_, _, err := svc.searchKnowledgeForAgent(operator)(ctx,
		&agentGraphNode{ID: "kb_1", Type: "knowledge", Data: map[string]any{}}, "查询")
	require.Error(t, err)
	require.Contains(t, err.Error(), "no baseId")
}

// TestAiAgentService_Sqlite_RegisterSeams 两个装配缝：幂等覆盖、nil 不覆盖。
func TestAiAgentService_Sqlite_RegisterSeams(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc, pub := newAiAgentSvcForTest(t, entClient, false)

	require.NotNil(t, svc.runPublisher, "缺省应为 noop 发布者")

	im := &InternalMessageService{}
	svc.RegisterInternalMessageNotifier(nil)
	require.Nil(t, svc.internalMessages, "nil 注入不应覆盖")
	svc.RegisterInternalMessageNotifier(im)
	require.Same(t, im, svc.internalMessages)

	svc.RegisterAiAgentRunPublisher(nil)
	require.NotNil(t, svc.runPublisher, "nil 注入不应覆盖")
	svc.RegisterAiAgentRunPublisher(pub)
	require.Same(t, pub, svc.runPublisher)
}

// TestAiAgentService_Sqlite_NoopPublisher noop 发布者的 Publish 空实现可安全调用。
func TestAiAgentService_Sqlite_NoopPublisher(t *testing.T) {
	noop := noopAiAgentRunPublisher{}
	noop.Publish(context.Background(), "1", nil)
	require.False(t, noop.TryPublish(context.Background(), "1", nil))

	// openai 包引用守卫（本文件通过 go-openai 构造消息形态断言）
	_ = openai.ChatMessageRoleUser
}
