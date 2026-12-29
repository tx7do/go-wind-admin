// AiContentService 服务 RPC 层的 SQLite 内存库 + 假 LLM 测试（白盒，包内测试）。
//
// 纯函数（collectMenuIndexDocs / placeEmbeddingBatch）与 visibleMenuIDs 权限链
// 已有 ai_content_service_test.go / ai_content_permission_test.go；这里补：
//   - GenerateContent 全链路（假 OpenAI 兼容 JSON 端点）：守卫（无身份/空主题）、
//     无提供商、LLM 失败/空 choices → 500、正常 → 内容 + 用量流水落库；
//   - SemanticSearch 分支：无身份、空查询早退、无可见菜单早退（不触网）、
//     平台用户 embed 后 SQLite 无 pgvector 索引表 → 500（fail-closed 不泄露）；
//   - BuildMenuSearchIndex / RebuildSearchIndex 在 SQLite 上的失败路径
//     （pgvector 扩展缺失 → 错误原样带出，PG 全链路另有 *_pg_test.go 门控覆盖）。
package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	aiV1 "go-wind-admin/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/aiprovider"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

// aiContentSvcNewOperator 指定用户/租户的操作者上下文。
func aiContentSvcNewOperator(ctx context.Context, userID int64, tenantID int64) context.Context {
	return auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId: userID, TenantId: trans.Ptr(tenantID), IsPlatformAdmin: trans.Ptr(tenantID == 0),
	})
}

// newAiContentSvcForTest 白盒构造 AiContentService（provider/usage/menu 仓真库）。
func newAiContentSvcForTest(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *AiContentService {
	t.Helper()
	return &AiContentService{
		log:          bLogger.NewHelper(bLogger.NopLogger()),
		providerRepo: data.NewAiProviderRepoForTest(entClient),
		usageRepo:    data.NewAiUsageLogRepoForTest(entClient),
		menuRepo:     data.NewMenuRepoForTest(entClient),
		entClient:    entClient,
	}
}

// aiContentFakeLLM 假 OpenAI 兼容 JSON 端点（非流式）：chat 返回固定文本 + usage，
// embeddings 返回 4 维向量。可选注入空 choices / 500 / 空向量形态。
type aiContentFakeLLM struct {
	mu        sync.Mutex
	emptyChat bool
	failChat  bool
	emptyVec  bool
}

func startAiContentFakeLLM(t *testing.T, fake *aiContentFakeLLM) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if fake.failChat {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		choices := []map[string]any{{
			"message":       map[string]any{"role": "assistant", "content": " 生成的内容 "},
			"finish_reason": "stop",
		}}
		if fake.emptyChat {
			choices = []map[string]any{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": choices,
			"usage":   map[string]any{"prompt_tokens": 9, "completion_tokens": 6, "total_tokens": 15},
		})
	})
	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		vec := []float64{0.1, 0.2, 0.3, 0.4}
		if fake.emptyVec {
			vec = nil
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":  []map[string]any{{"index": 0, "embedding": vec}},
			"usage": map[string]any{"prompt_tokens": 3, "total_tokens": 3},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// aiContentSvcSeedProvider 直插启用默认提供商。
func aiContentSvcSeedProvider(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, baseURL string) int64 {
	t.Helper()
	row, err := entClient.Client().AiProvider.Create().
		SetNillableName(trans.Ptr("内容假模型")).
		SetNillableModelType(trans.Ptr(aiprovider.ModelTypeCLOUD)).
		SetNillableModelName(trans.Ptr("test-model")).
		SetNillableBaseURL(trans.Ptr(baseURL)).
		SetNillableAPIKey(trans.Ptr("sk-plain-test-key")).
		SetNillableIsEnabled(trans.Ptr(true)).
		SetNillableIsDefault(trans.Ptr(true)).
		Save(ctx)
	require.NoError(t, err)
	return row.ID
}

// TestAiContentService_Sqlite_GenerateContent 生成内容全链路与守卫。
func TestAiContentService_Sqlite_GenerateContent(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newAiContentSvcForTest(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())
	fake := &aiContentFakeLLM{}

	// 无身份
	_, err := svc.GenerateContent(ctx, &aiV1.GenerateContentRequest{Topic: "主题"})
	require.Error(t, err)

	opCtx := aiContentSvcNewOperator(ctx, 60, 0)

	// 空主题
	_, err = svc.GenerateContent(opCtx, &aiV1.GenerateContentRequest{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "topic is required")

	// 无提供商
	_, err = svc.GenerateContent(opCtx, &aiV1.GenerateContentRequest{Topic: "主题"})
	require.Error(t, err)

	// LLM 500 → 内部错误
	aiContentSvcSeedProvider(t, entClient, ctx, startAiContentFakeLLM(t, fake).URL+"/v1")
	fake.failChat = true
	_, err = svc.GenerateContent(opCtx, &aiV1.GenerateContentRequest{Topic: "主题"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "ai content generate failed")

	// 空 choices → 内部错误
	fake.failChat = false
	fake.emptyChat = true
	_, err = svc.GenerateContent(opCtx, &aiV1.GenerateContentRequest{Topic: "主题"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "empty choices")

	// 正常：内容回传（首尾空白裁剪）+ 用量流水落库
	fake.emptyChat = false
	resp, err := svc.GenerateContent(opCtx, &aiV1.GenerateContentRequest{
		Topic: "给角色写描述",
		Scene: aiV1.ContentScene_DESCRIPTION,
		Lang:  trans.Ptr("zh-CN"),
	})
	require.NoError(t, err)
	require.Equal(t, "生成的内容", resp.GetContent(), "应裁掉模型输出的首尾空白")
	require.EqualValues(t, 15, resp.GetTotalTokens())

	logs, err := svc.usageRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, logs.GetItems(), 1, "应落一条用量流水")
	require.EqualValues(t, 15, logs.GetItems()[0].GetTotalTokens())

	// 未知场景回落 GENERAL：只验证不炸
	_, err = svc.GenerateContent(opCtx, &aiV1.GenerateContentRequest{
		Topic: "主题", Scene: aiV1.ContentScene(999), MaxLength: trans.Ptr(uint32(50)),
	})
	require.NoError(t, err)
}

// TestAiContentService_Sqlite_SemanticSearchBranches 语义搜索的守卫与降级分支。
func TestAiContentService_Sqlite_SemanticSearchBranches(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newAiContentSvcForTest(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())
	fake := &aiContentFakeLLM{}
	aiContentSvcSeedProvider(t, entClient, ctx, startAiContentFakeLLM(t, fake).URL+"/v1")

	// 无身份
	_, err := svc.SemanticSearch(ctx, &aiV1.SemanticSearchRequest{Query: "菜单"})
	require.Error(t, err)

	opCtx := aiContentSvcNewOperator(ctx, 61, 0)

	// 空查询：直接空结果，不触网
	resp, err := svc.SemanticSearch(opCtx, &aiV1.SemanticSearchRequest{})
	require.NoError(t, err)
	require.Empty(t, resp.GetItems())

	// 平台用户：embed 成功 → SQLite 无 pgvector 索引表 → 500（错误不外泄细节）
	fake.emptyVec = false
	_, err = svc.SemanticSearch(opCtx, &aiV1.SemanticSearchRequest{Query: "菜单", Limit: trans.Ptr(uint32(3))})
	require.Error(t, err)
	require.Contains(t, err.Error(), "semantic search failed")

	// 空 embedding 响应 → 内部错误
	fake.emptyVec = true
	_, err = svc.SemanticSearch(opCtx, &aiV1.SemanticSearchRequest{Query: "菜单"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "empty embedding")

	// 租户用户无可见菜单：embed 之前早退，不触网（把假服务调坏也不影响）
	fake.emptyVec = false
	fake.failChat = false
	tenantCtx := aiContentSvcNewOperator(ctx, 62, 7)
	svc.userRepo = &userStubRepo{usersByID: map[int64]*identityV1.User{
		62: {Id: trans.Ptr(int64(62)), RoleIds: nil},
	}}
	emptyResp, err := svc.SemanticSearch(tenantCtx, &aiV1.SemanticSearchRequest{Query: "菜单"})
	require.NoError(t, err)
	require.Empty(t, emptyResp.GetItems(), "无可见菜单应直接返回空（省一次向量调用）")
}

// TestAiContentService_Sqlite_RebuildSearchIndex SQLite 上索引表建不起来
// （pgvector 扩展缺失），错误必须原样带出而不是静默成功。
func TestAiContentService_Sqlite_RebuildSearchIndex(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	svc := newAiContentSvcForTest(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := aiContentSvcNewOperator(ctx, 63, 0)

	_, err := svc.RebuildSearchIndex(opCtx, nil)
	require.Error(t, err, "SQLite 无 pgvector：重建必须报错")
	require.Contains(t, err.Error(), "rebuild search index failed")

	_, err = svc.BuildMenuSearchIndex(opCtx)
	require.Error(t, err)
	require.Contains(t, err.Error(), "create search index table", "SQLite 建 pgvector 索引表必然失败")
}
