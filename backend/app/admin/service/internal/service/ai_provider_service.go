package service

import (
	"context"
	"strings"
	"time"

	"github.com/sashabaranov/go-openai"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	appCrypto "github.com/tx7do/go-utils/crypto"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	aiV1 "go-wind-admin/api/gen/go/ai/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/pkg/middleware/auth"
)

type AiProviderService struct {
	adminV1.AiProviderServiceHTTPServer
	log  *bLogger.Helper
	repo *data.AiProviderRepo
}

func NewAiProviderService(ctx *bootstrap.Context, repo *data.AiProviderRepo) *AiProviderService {
	return &AiProviderService{
		log:  ctx.NewLoggerHelper("ai_provider/service/admin-service"),
		repo: repo,
	}
}

func (s *AiProviderService) List(ctx context.Context, req *paginationV1.PagingRequest) (*aiV1.ListAiProviderResponse, error) {
	return s.repo.List(ctx, req)
}

func (s *AiProviderService) Get(ctx context.Context, req *aiV1.GetAiProviderRequest) (*aiV1.AiProvider, error) {
	return s.repo.Get(ctx, req)
}

// Create 创建提供商；api_key 明文经全局加密器（GOWIND_CRYPTO_KEY，未配置则明文落库——
// 与全局加密既有语义一致）加密后落库，hint 只存脱敏形态。
func (s *AiProviderService) Create(ctx context.Context, req *aiV1.CreateAiProviderRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	req.Data.CreatedBy = trans.Ptr(operator.UserId)
	req.Data.UpdatedBy = trans.Ptr(operator.UserId)

	// Provider 是全局表（无 tenant_id 列），存的平台级 LLM API key；AI 模块
	// 对租户套餐常态白名单，缺闸门时租户可改全局供应商（把端点指到自己服务
	// 器即可吸走全平台 AI 流量）。仅平台管理员可增删改。
	if err = requirePlatformAdmin(ctx, s.log, "ai provider management"); err != nil {
		return nil, err
	}

	if err = s.sealApiKey(req.Data); err != nil {
		return nil, err
	}

	if err = s.repo.Create(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *AiProviderService) Update(ctx context.Context, req *aiV1.UpdateAiProviderRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	req.Data.Id = trans.Ptr(req.GetId())
	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	// api_key 语义：DTO 里 key 明文非空 → 加密落库并刷新 hint（mask 已含 api_key，照常写）；
	// key 为空 → 本次请求不改 key，把 api_key/api_key_hint 摘出 mask 且清空 DTO
	//（否则空值会经 FilterByFieldMask 被当成"显式清空"写库，把已存的 key 抹掉）。
	hasNewKey := req.Data.ApiKey != nil && *req.Data.ApiKey != ""
	if hasNewKey {
		if err = s.sealApiKey(req.Data); err != nil {
			return nil, err
		}
		if req.UpdateMask != nil {
			req.UpdateMask.Paths = append(req.UpdateMask.Paths, "api_key_hint")
		}
	} else {
		req.Data.ApiKey = nil
		req.Data.ApiKeyHint = nil
		if req.UpdateMask != nil {
			req.UpdateMask.Paths = removeMaskPaths(req.UpdateMask.Paths, "api_key", "api_key_hint")
		}
	}

	// 与 Create 同口径：全局供应商仅平台管理员可改。
	if err = requirePlatformAdmin(ctx, s.log, "ai provider management"); err != nil {
		return nil, err
	}

	if err = s.repo.Update(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *AiProviderService) Delete(ctx context.Context, req *aiV1.DeleteAiProviderRequest) (*emptypb.Empty, error) {
	if err := requirePlatformAdmin(ctx, s.log, "ai provider management"); err != nil {
		return nil, err
	}

	if err := s.repo.Delete(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

const (
	// testConnectionDefaultTimeout 测试连接默认超时（避免按钮长时间卡住）。
	testConnectionDefaultTimeout = 15 * time.Second
	testConnectionMaxTimeout     = 30 * time.Second
)

// TestConnection 测试已保存的 AI 提供商连通性（发一次极轻量 ChatCompletion，不落会话表）。
// 仅平台管理员可调用；鉴权/参数/不存在返回错误码，其余配置与上游失败统一放进响应体的
// ok=false + errorMessage，便于前端直接呈现排障信息。
func (s *AiProviderService) TestConnection(ctx context.Context, req *aiV1.TestAiProviderRequest) (*aiV1.TestAiProviderResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "ai provider test connection"); err != nil {
		return nil, err
	}
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	provider, err := s.repo.GetEntityByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	modelName := ptrStrOr(provider.ModelName, "")
	if modelName == "" {
		return &aiV1.TestAiProviderResponse{
			Ok:           false,
			ErrorMessage: "model name is not configured",
		}, nil
	}

	client, err := newOpenAIClientForProvider(ctx, provider)
	if err != nil {
		return &aiV1.TestAiProviderResponse{
			Ok:           false,
			Model:        modelName,
			ErrorMessage: err.Error(),
		}, nil
	}

	timeout := testConnectionDefaultTimeout
	if provider.TimeoutSeconds != nil && *provider.TimeoutSeconds > 0 {
		custom := time.Duration(*provider.TimeoutSeconds) * time.Second
		if custom > testConnectionMaxTimeout {
			custom = testConnectionMaxTimeout
		}
		timeout = custom
	}
	testCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	_, err = client.CreateChatCompletion(testCtx, openai.ChatCompletionRequest{
		Model: modelName,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: "ping"},
		},
		MaxTokens: 1,
	})
	latencyMs := uint32(time.Since(start).Milliseconds())
	if err != nil {
		s.log.Warnf(ctx, "ai provider test connection failed: id=%d model=%s latency=%dms: %v", provider.ID, modelName, latencyMs, err)
		return &aiV1.TestAiProviderResponse{
			Ok:           false,
			Model:        modelName,
			LatencyMs:    latencyMs,
			ErrorMessage: err.Error(),
		}, nil
	}

	return &aiV1.TestAiProviderResponse{
		Ok:        true,
		Model:     modelName,
		LatencyMs: latencyMs,
	}, nil
}

// sealApiKey 加密明文 key 并生成脱敏 hint（Create 路径）。
func (s *AiProviderService) sealApiKey(data *aiV1.AiProvider) error {
	if data == nil || data.ApiKey == nil || *data.ApiKey == "" {
		data.ApiKeyHint = nil
		return nil
	}
	plain := *data.ApiKey
	encrypted, err := appCrypto.EncryptIfNeeded(plain)
	if err != nil {
		s.log.Errorf(context.Background(), "encrypt ai provider api key failed: %v", err)
		return adminV1.ErrorInternalServerError("encrypt api key failed")
	}
	data.ApiKey = trans.Ptr(encrypted)
	data.ApiKeyHint = trans.Ptr(maskApiKey(plain))
	return nil
}

// maskApiKey 脱敏：保留前 3 后 4，中间以 *** 代替；过短则整体打码。
func maskApiKey(plain string) string {
	plain = strings.TrimSpace(plain)
	if len(plain) <= 7 {
		return "***"
	}
	return plain[:3] + "***" + plain[len(plain)-4:]
}

// removeMaskPaths 从 update mask 中移除指定路径（保持语义清晰，避免空值清写）。
func removeMaskPaths(paths []string, removed ...string) []string {
	drop := make(map[string]struct{}, len(removed))
	for _, p := range removed {
		drop[p] = struct{}{}
	}
	kept := make([]string, 0, len(paths))
	for _, p := range paths {
		if _, ok := drop[p]; ok {
			continue
		}
		kept = append(kept, p)
	}
	return kept
}
