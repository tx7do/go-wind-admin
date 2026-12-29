package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	biV1 "go-wind-admin/api/gen/go/bi/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
	printV1 "go-wind-admin/api/gen/go/print/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent/aiprovider"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

func TestPrintTemplateGenerate_WithMockOpenAI(t *testing.T) {
	validTemplate := `{"unit":"mm","paperSize":"A4","orientation":"portrait","schemaVersion":1,"elements":[{"id":"el1","type":"text","options":{"left":10,"top":10,"width":80,"height":10,"formatter":"单号：{orderNo}"}}]}`
	badTemplate := `{"unit":"mm","elements":[{"id":"el1","type":"script_hack","options":{}}]}`

	mode := "valid"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch mode {
		case "empty":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      "cmpl-empty",
				"choices": []any{},
				"usage":   map[string]any{"total_tokens": 5},
			})
		case "invalid":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "cmpl-bad",
				"choices": []any{
					map[string]any{"message": map[string]any{"role": "assistant", "content": badTemplate}},
				},
				"usage": map[string]any{"total_tokens": 12},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "cmpl-ok",
				"choices": []any{
					map[string]any{"message": map[string]any{"role": "assistant", "content": validTemplate}},
				},
				"usage": map[string]any{"total_tokens": 42},
			})
		}
	}))
	defer srv.Close()

	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	sysCtx := enttest.NewSystemContext(context.Background())

	_, err := entClient.Client().AiProvider.Create().
		SetName("mock-openai").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-test").
		SetModelName("gpt-4o-mini").
		SetIsDefault(true).
		Save(sysCtx)
	require.NoError(t, err)

	svc := NewPrintTemplateService(
		bctx,
		data.NewPrintTemplateRepo(bctx, entClient),
		data.NewAiProviderRepo(bctx, entClient),
		data.NewAiUsageLogRepo(bctx, entClient),
		nil,
		nil,
	)

	// Nil / empty description rejected
	_, err = svc.GenerateTemplate(sysCtx, nil)
	require.Error(t, err)
	_, err = svc.GenerateTemplate(sysCtx, &printV1.GeneratePrintTemplateRequest{Description: "   "})
	require.Error(t, err)

	// Missing auth rejected
	_, err = svc.GenerateTemplate(sysCtx, &printV1.GeneratePrintTemplateRequest{Description: "出库单"})
	require.Error(t, err)

	opCtx := auth.NewContext(sysCtx, &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		Username:        trans.Ptr("admin"),
		IsPlatformAdmin: trans.Ptr(true),
	})

	// Happy path
	resp, err := svc.GenerateTemplate(opCtx, &printV1.GeneratePrintTemplateRequest{
		Description: "出库单",
		ResourceKey: "outbound_order",
	})
	require.NoError(t, err)
	require.Contains(t, resp.GetPayload(), "orderNo")
	require.Equal(t, uint32(42), resp.GetTotalTokens())

	// Rejected by sanitizer
	mode = "invalid"
	_, err = svc.GenerateTemplate(opCtx, &printV1.GeneratePrintTemplateRequest{
		Description: "bad",
		PaperSize:   "A5",
		Orientation: "landscape",
	})
	require.Error(t, err)

	// Empty choices
	mode = "empty"
	_, err = svc.GenerateTemplate(opCtx, &printV1.GeneratePrintTemplateRequest{Description: "empty"})
	require.Error(t, err)

	// truncateForLog helper
	require.Equal(t, "short", truncateForLog("short"))
	long := strings.Repeat("x", 2100)
	require.True(t, strings.HasSuffix(truncateForLog(long), "...(truncated)"))

	// countTemplatesInTenant helper
	require.Equal(t, int64(0), svc.countTemplatesInTenant(sysCtx, 1))
}

func TestRemainingServiceHelpers(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	sysCtx := enttest.NewSystemContext(context.Background())
	adminCtx := auth.NewContext(sysCtx, &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		Username:        trans.Ptr("admin"),
		IsPlatformAdmin: trans.Ptr(true),
	})

	// NotificationChannelService.ListChannelSchemas
	ncSvc := NewNotificationChannelService(bctx, data.NewNotificationChannelRepo(bctx, entClient), nil, nil)
	_, err := ncSvc.ListChannelSchemas(sysCtx, &emptypb.Empty{})
	require.Error(t, err)
	schemas, err := ncSvc.ListChannelSchemas(adminCtx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotNil(t, schemas)

	// BiDashboardService.ListRevisions
	biSvc := NewBiDashboardService(bctx, data.NewBiDashboardRepo(bctx, entClient), data.NewBiDashboardRevisionRepo(bctx, entClient))
	_, err = biSvc.ListRevisions(sysCtx, nil)
	require.Error(t, err)
	_, err = biSvc.ListRevisions(sysCtx, &biV1.ListBiDashboardRevisionsRequest{})
	require.Error(t, err)
	revs, err := biSvc.ListRevisions(sysCtx, &biV1.ListBiDashboardRevisionsRequest{DashboardId: 1})
	require.NoError(t, err)
	require.Equal(t, uint32(0), revs.GetTotal())

	// PermissionService.Count
	permApiRepo := data.NewPermissionApiRepo(bctx, entClient)
	permMenuRepo := data.NewPermissionMenuRepo(bctx, entClient)
	rolePermRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, permApiRepo, permMenuRepo, rolePermRepo)
	permGroupRepo := data.NewPermissionGroupRepo(bctx, entClient)
	permSvc := &PermissionService{
		log:            bLogger.NewHelper(bLogger.NopLogger()),
		permissionRepo: permRepo,
	}
	cntResp, err := permSvc.Count(adminCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(0), cntResp.GetCount())

	// PermissionGroupService.Delete (missing -> idempotent nil)
	pgSvc := NewPermissionGroupService(bctx, permGroupRepo, permRepo)
	_, err = pgSvc.Delete(adminCtx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: 99999}})
	require.NoError(t, err)

	// renderRuleTestNotification fallback
	subject, body := renderRuleTestNotification(sysCtx, nil, 7, "ALERT")
	require.NotEmpty(t, subject)
	require.NotEmpty(t, body)

	// agentDataInt branches (JSON float64 > 0, otherwise default)
	require.Equal(t, 7, agentDataInt(map[string]any{"n": float64(7)}, "n", 0))
	require.Equal(t, 99, agentDataInt(map[string]any{"n": float64(-1)}, "n", 99))
	require.Equal(t, 99, agentDataInt(nil, "n", 99))
	require.Equal(t, 99, agentDataInt(map[string]any{}, "n", 99))

	// aiIsScriptTool with nil runtime
	require.False(t, aiIsScriptTool(nil, "nope"))
}
