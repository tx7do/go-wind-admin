// AiQueryService 智能问数的 SQLite 内存库 + 假 LLM 集成测试（白盒，包内测试）。
//
// 安全纯函数（sanitizeSQL 家族/extractSQL/白名单结构校验）已有
// ai_query_extract_test.go / ai_query_service_sanitize_test.go / ai_query_tables_test.go /
// ai_query_structure_test.go；这里补此前 0% 的服务链路：
//   - Ask 全链路（假 OpenAI JSON 端点两段式：先回 SQL、再回自然语言结论）：
//     平台路径端到端（建表/种子行 → NL→SQL → 护栏 → 只读执行 → 结论 → 用量落库）、
//     守卫（无身份/空问题/配额超限）、执行错误（ErrorMessage 带出且 SQL 照回）、
//     模型输出被护栏拒绝（写操作 400）、历史轮次里的恶意 SQL 被剔除；
//     租户路径：强制 tenant_id 谓词 + 表重写为本租户子查询后可执行；
//   - RunScheduledQuery / AsyncAiQueryRun（站内信回传）/ pushInternalMessage；
//   - 纯函数补口：stringifyCellValue / langName / stripSQLFence / correctTableName。
//
// 说明：aiQueryTableWhitelist 的表在 SQLite 里手工建最小形（问数面向 PG 生产库，
// SQLite 只承担"护栏后的 SQL 可执行"这层语义）。
package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	aiV1 "go-wind-admin/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/aiprovider"
	"go-wind-admin/app/admin/service/internal/data/ent/planquota"
	"go-wind-admin/app/admin/service/internal/data/ent/user"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/task"
)

// aiQueryFakeLLM 两段式假 LLM：NL→SQL 请求回固定 SQL；结论请求（system 含
// "数据分析助手"）回固定文本。记录全部请求 body 供断言。
type aiQueryFakeLLM struct {
	mu       sync.Mutex
	bodies   []map[string]any
	sqlText  string
	answerTx string
}

func startAiQueryFakeLLM(t *testing.T, fake *aiQueryFakeLLM) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		fake.mu.Lock()
		fake.bodies = append(fake.bodies, body)
		fake.mu.Unlock()

		content := fake.sqlText
		if msgs, ok := body["messages"].([]any); ok {
			for _, m := range msgs {
				if mm, ok := m.(map[string]any); ok && mm["role"] == "system" {
					if c, _ := mm["content"].(string); strings.Contains(c, "数据分析助手") {
						content = fake.answerTx
					}
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-x",
			"object":  "chat.completion",
			"created": 1700000000,
			"model":   "test-model",
			"choices": []any{map[string]any{
				"index":         0,
				"message":       map[string]any{"role": "assistant", "content": content},
				"finish_reason": "stop",
			}},
			"usage": map[string]any{"prompt_tokens": 20, "completion_tokens": 10, "total_tokens": 30},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// newAiQuerySvcForTest 白盒构造 AiQueryService。
func newAiQuerySvcForTest(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *AiQueryService {
	t.Helper()
	return &AiQueryService{
		log:          bLogger.NewHelper(bLogger.NopLogger()),
		providerRepo: data.NewAiProviderRepoForTest(entClient),
		usageRepo:    data.NewAiUsageLogRepoForTest(entClient),
		entClient:    entClient,
	}
}

// aiQuerySeedUsersTable 在 ent 迁移自带的 sys_users 表里种 3 个用户
// （alice/bob 正常态，carol 停用态；bob/carol 归属租户 7）。
func aiQuerySeedUsersTable(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context) {
	t.Helper()
	_, err := entClient.Client().User.Create().
		SetUsername("alice").SetStatus(user.StatusNormal).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().User.Create().
		SetUsername("bob").SetStatus(user.StatusNormal).SetNillableTenantID(trans.Ptr(int64(7))).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().User.Create().
		SetUsername("carol").SetStatus(user.StatusDisabled).SetNillableTenantID(trans.Ptr(int64(7))).Save(ctx)
	require.NoError(t, err)
}

// aiQuerySeedDefaultProvider 直插默认启用提供商（指向假服务）。
func aiQuerySeedDefaultProvider(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, baseURL string) {
	t.Helper()
	_, err := entClient.Client().AiProvider.Create().
		SetNillableName(trans.Ptr("问数假模型")).
		SetNillableModelType(trans.Ptr(aiprovider.ModelTypeCLOUD)).
		SetNillableModelName(trans.Ptr("test-model")).
		SetNillableBaseURL(trans.Ptr(baseURL)).
		SetNillableAPIKey(trans.Ptr("sk-plain-test-key")).
		SetNillableIsEnabled(trans.Ptr(true)).
		SetNillableIsDefault(trans.Ptr(true)).
		Save(ctx)
	require.NoError(t, err)
}

func aiQueryOperator(ctx context.Context, userID, tenantID int64) context.Context {
	return auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId: userID, TenantId: trans.Ptr(tenantID), IsPlatformAdmin: trans.Ptr(tenantID == 0),
	})
}

// TestAiQueryService_Sqlite_AskPlatformEndToEnd 平台路径全链路。
func TestAiQueryService_Sqlite_AskPlatformEndToEnd(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	aiQuerySeedUsersTable(t, entClient, ctx)

	fake := &aiQueryFakeLLM{
		sqlText:  "SELECT id, username, status FROM sys_users WHERE status = 'NORMAL' ORDER BY id LIMIT 50",
		answerTx: "共有 2 个正常态用户：alice 与 bob。",
	}
	aiQuerySeedDefaultProvider(t, entClient, ctx, startAiQueryFakeLLM(t, fake).URL+"/v1")
	svc := newAiQuerySvcForTest(t, entClient)

	// 守卫：无身份 / 空问题
	_, err := svc.Ask(ctx, &aiV1.AskAiQueryRequest{Question: "有几个启用用户"})
	require.Error(t, err)
	opCtx := aiQueryOperator(ctx, 70, 0)
	_, err = svc.Ask(opCtx, &aiV1.AskAiQueryRequest{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "question is required")

	// 全链路：SQL → 执行 → 结论 → 用量
	resp, err := svc.Ask(opCtx, &aiV1.AskAiQueryRequest{
		Question:   "有几个启用用户",
		WithAnswer: trans.Ptr(true),
	})
	require.NoError(t, err)
	require.Contains(t, resp.GetSql(), "FROM sys_users")
	require.Equal(t, []string{"id", "username", "status"}, resp.GetColumns())
	require.Equal(t, uint32(2), resp.GetRowCount(), "应只有 2 行正常态用户")
	require.NotEmpty(t, resp.GetRows())
	require.Equal(t, "共有 2 个正常态用户：alice 与 bob。", resp.GetAnswer())
	require.Equal(t, uint32(60), resp.GetTotalTokens(), "两段调用 usage 应合计（30+30）")

	logs, err := svc.usageRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, logs.GetItems(), 1, "应落一条用量流水")
	require.EqualValues(t, 60, logs.GetItems()[0].GetTotalTokens())

	// 历史轮次：恶意 SQL 必须被剔除（只留问题与结果摘要），请求体里不出现
	resp2, err := svc.Ask(opCtx, &aiV1.AskAiQueryRequest{
		Question: "那按租户分呢",
		History: []*aiV1.AiQueryHistoryItem{
			{Question: "上一问", Sql: "DELETE FROM sys_users", ResultSummary: "2 行"},
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, resp2.GetRows())
	fake.mu.Lock()
	last := fake.bodies[len(fake.bodies)-1]
	fake.mu.Unlock()
	raw, _ := json.Marshal(last)
	require.NotContains(t, string(raw), "DELETE FROM sys_users", "被护栏剔除的历史 SQL 不得进提示词")
}

// TestAiQueryService_Sqlite_AskGuards 护栏拒绝与执行错误分支。
func TestAiQueryService_Sqlite_AskGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	aiQuerySeedUsersTable(t, entClient, ctx)

	// 模型回写操作 → 护栏 400
	fake := &aiQueryFakeLLM{sqlText: "DELETE FROM sys_users"}
	aiQuerySeedDefaultProvider(t, entClient, ctx, startAiQueryFakeLLM(t, fake).URL+"/v1")
	svc := newAiQuerySvcForTest(t, entClient)
	opCtx := aiQueryOperator(ctx, 71, 0)
	_, err := svc.Ask(opCtx, &aiV1.AskAiQueryRequest{Question: "清空用户"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "generated sql rejected")

	// 模型回白名单外表 → 400
	fake.sqlText = "SELECT * FROM pg_catalog.pg_tables LIMIT 1"
	_, err = svc.Ask(opCtx, &aiV1.AskAiQueryRequest{Question: "列出所有表"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "not in the whitelist")

	// 执行错误：SQL 合法且表在白名单，但列不存在 → SQL 照回 + ErrorMessage 带出（RPC 本身不失败）
	fake.sqlText = "SELECT no_such_col FROM sys_roles WHERE id = 1 LIMIT 1"
	resp, err := svc.Ask(opCtx, &aiV1.AskAiQueryRequest{Question: "查角色"})
	require.NoError(t, err)
	require.NotEmpty(t, resp.GetSql())
	require.NotEmpty(t, resp.GetErrorMessage(), "执行失败应带出数据库错误文本")

	// 无任何提供商 → 500
	emptyClient := enttest.NewEntClientForTest(t)
	emptySvc := newAiQuerySvcForTest(t, emptyClient)
	_, err = emptySvc.Ask(aiQueryOperator(ctx, 72, 0), &aiV1.AskAiQueryRequest{Question: "问点啥"})
	require.Error(t, err)
}

// TestAiQueryService_Sqlite_AskQuotaExceeded 租户配额闸：AI_TOKENS 用尽后拒绝发起。
func TestAiQueryService_Sqlite_AskQuotaExceeded(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	plan, err := entClient.Client().Plan.Create().SetNillableName(trans.Ptr("问数配额套餐")).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().PlanQuota.Create().
		SetPlan(plan).SetQuotaType(planquota.QuotaTypeAiTokens).SetQuotaValue(10).Save(ctx)
	require.NoError(t, err)
	tenant, err := entClient.Client().Tenant.Create().
		SetNillableName(trans.Ptr("问数配额租户")).SetPlan(plan).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, newAiQuerySvcForTest(t, entClient).usageRepo.Create(ctx, &aiV1.AiUsageLog{
		TenantId: trans.Ptr(tenant.ID), TotalTokens: trans.Ptr(uint32(10)),
	}))

	svc := newAiQuerySvcForTest(t, entClient)
	_, err = svc.Ask(aiQueryOperator(ctx, 73, tenant.ID), &aiV1.AskAiQueryRequest{Question: "问点啥"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "ai token quota exceeded")
}

// TestAiQueryService_Sqlite_AskTenantPath 租户路径：谓词强制 + 表重写为本租户
// 子查询后可执行，只回本租户行。
func TestAiQueryService_Sqlite_AskTenantPath(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	aiQuerySeedUsersTable(t, entClient, ctx)

	fake := &aiQueryFakeLLM{
		sqlText: "SELECT id, username FROM sys_users WHERE tenant_id = 7 AND status = 'NORMAL' LIMIT 10",
	}
	aiQuerySeedDefaultProvider(t, entClient, ctx, startAiQueryFakeLLM(t, fake).URL+"/v1")
	svc := newAiQuerySvcForTest(t, entClient)

	resp, err := svc.Ask(aiQueryOperator(ctx, 74, 7), &aiV1.AskAiQueryRequest{Question: "本租户正常态用户"})
	require.NoError(t, err)
	require.Equal(t, uint32(1), resp.GetRowCount(), "表已重写为本租户子查询，应只回 bob 一行")
	require.Contains(t, resp.GetSql(), "tenant_id = 7")
	require.Contains(t, resp.GetSql(), "(SELECT * FROM sys_users WHERE tenant_id = 7) AS sys_users",
		"外表引用应被替换为本租户子查询")
}

// TestAiQueryService_Sqlite_ScheduledAndAsync 定时问数链路：
// RunScheduledQuery 格式化输出、AsyncAiQueryRun 空问题报错、正常执行落站内信
// 并向平台用户投递收件行。
func TestAiQueryService_Sqlite_ScheduledAndAsync(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	aiQuerySeedUsersTable(t, entClient, ctx)

	fake := &aiQueryFakeLLM{
		sqlText: "SELECT username FROM sys_users WHERE status = 'NORMAL' LIMIT 20",
	}
	aiQuerySeedDefaultProvider(t, entClient, ctx, startAiQueryFakeLLM(t, fake).URL+"/v1")

	recipientRepo := data.NewInternalMessageRecipientRepoForTest(entClient)
	internalMessages := &InternalMessageService{
		log:                          bLogger.NewHelper(bLogger.NopLogger()),
		internalMessageRecipientRepo: recipientRepo,
		userRepo:                     &internalMessageServiceUserRepoStub{tenantByUserID: map[int64]int64{91: 0, 92: 0}},
		notificationPreferenceRepo:   nil,
		internalMessagePublisher:     noopInternalMessagePublisher{},
	}
	svc := newAiQuerySvcForTest(t, entClient)
	svc.internalMessages = internalMessages
	svc.internalMsgRepo = data.NewInternalMessageRepoForTest(entClient)

	// 平台用户种子（收件人）
	_, err := entClient.Client().User.Create().SetUsername("plat-zh").SetLocale("zh-CN").
		SetStatus(user.StatusNormal).SetNillableTenantID(trans.Ptr(int64(0))).Save(ctx)
	require.NoError(t, err)

	// RunScheduledQuery：格式化文本
	out, err := svc.RunScheduledQuery(ctx, "启用用户有哪些", "zh-CN")
	require.NoError(t, err)
	require.Contains(t, out, "问题：启用用户有哪些")
	require.Contains(t, out, "SQL：")
	require.Contains(t, out, "alice", "结果行应包含种子用户名")

	// AsyncAiQueryRun：nil 载荷 / 空问题报错（nil 守卫防 worker panic）
	require.Error(t, svc.AsyncAiQueryRun(task.AiQueryRunTaskType, nil))
	require.Error(t, svc.AsyncAiQueryRun(task.AiQueryRunTaskType, &task.AiQueryRunTaskData{}))

	// 正常：站内信 + 平台用户收件行
	require.NoError(t, svc.AsyncAiQueryRun(task.AiQueryRunTaskType, &task.AiQueryRunTaskData{Question: "正常态用户有哪些"}))
	messages, err := entClient.Client().InternalMessage.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, messages, 1)
	require.Contains(t, *messages[0].Title, "AI 问数结果")

	recipients, err := recipientRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	// 平台侧（tenant 0）用户 = 种子 alice + 本测试的 plat-zh，各一条收件行
	require.Len(t, recipients.GetItems(), 2, "应向全部平台用户投递收件行")
}

// TestAiQueryService_Sqlite_ReadOnlyTx 只读事务执行段：多行/多列/错误路径。
func TestAiQueryService_Sqlite_ReadOnlyTx(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	aiQuerySeedUsersTable(t, entClient, ctx)
	svc := newAiQuerySvcForTest(t, entClient)

	columns, rows, err := svc.executeReadOnly(ctx, "SELECT id, username, created_at FROM sys_users ORDER BY id LIMIT 10")
	require.NoError(t, err)
	require.Len(t, columns, 3)
	require.Len(t, rows, 3)
	require.Contains(t, rows[0].GetValues(), "alice")

	// BeginTx 失败路径（db 已关）
	closed := enttest.NewEntClientForTest(t)
	closedDB := closed.DB()
	require.NoError(t, closedDB.Close())
	closedSvc := &AiQueryService{log: bLogger.NewHelper(bLogger.NopLogger()), entClient: closed}
	_, _, err = closedSvc.executeReadOnly(ctx, "SELECT 1")
	require.Error(t, err)
}

// ---- 纯函数补口 ----

func TestAiQueryService_StringifyCellValue(t *testing.T) {
	at := time.Date(2026, 12, 1, 8, 30, 0, 0, time.Local)
	require.Equal(t, "", stringifyCellValue(nil))
	require.Equal(t, "2026-12-01 08:30:00", stringifyCellValue(at))
	require.Equal(t, "abc", stringifyCellValue([]byte("abc")))
	require.Equal(t, "42", stringifyCellValue(42))
	require.Equal(t, "3.5", stringifyCellValue(3.5))
}

func TestAiQueryService_LangName(t *testing.T) {
	require.Equal(t, "English", langName("en-US"))
	require.Equal(t, "English", langName("en"))
	require.Equal(t, "中文", langName("zh-CN"))
	require.Equal(t, "中文", langName(""))
	require.Equal(t, "Traditional Chinese", langName("zh-TW"))
	require.Equal(t, "Traditional Chinese", langName("zh-HK"))
	require.Equal(t, "Japanese", langName("ja-JP"))
	require.Equal(t, "Korean", langName("ko-KR"))
	require.Equal(t, "Spanish", langName("es-ES"))
	require.Equal(t, "French", langName("fr-FR"))
}

func TestAiQueryService_StripSQLFence(t *testing.T) {
	require.Equal(t, "SELECT 1", stripSQLFence("```sql\nSELECT 1\n```"))
	require.Equal(t, "SELECT 1", stripSQLFence("```SQL\nSELECT 1\n```"))
	require.Equal(t, "SELECT 1", stripSQLFence("```\nSELECT 1\n```"))
	require.Equal(t, "SELECT 1", stripSQLFence("  SELECT 1  "))
	require.Equal(t, "SELECT 1", stripSQLFence("```sql\nSELECT 1"), "无闭合围栏也剥前缀围栏")
}

func TestAiQueryService_CorrectTableName(t *testing.T) {
	wl := aiQueryTableWhitelist
	got, ok := correctTableName("sys_users", wl)
	require.True(t, ok)
	require.Equal(t, "sys_users", got)
	got, ok = correctTableName("users", wl) // 补 sys_ 前缀
	require.True(t, ok)
	require.Equal(t, "sys_users", got)
	got, ok = correctTableName("sys_user", wl) // 补复数
	require.True(t, ok)
	require.Equal(t, "sys_users", got)
	got, ok = correctTableName("user", wl) // 前缀 + 复数
	require.True(t, ok)
	require.Equal(t, "sys_users", got)
	got, ok = correctTableName("userss", wl) // 去复数回溯（userss → user → sys_users）
	require.True(t, ok)
	require.Equal(t, "sys_users", got)
	_, ok = correctTableName("pg_tables", wl)
	require.False(t, ok, "白名单外不可纠正")
}
