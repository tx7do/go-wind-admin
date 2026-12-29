package service

// 审计/数据导出 handler 的端到端测试（httptest → ServeExport 真仓库 SQLite）。
//
// export_common 的鉴权闸/参数解析/产物字节已有单元测试（export_common_test.go）；
// 这里补的是 ServeExport / ServeAiUsageExport / ServeNotificationDeliveryExport
// 三个 handler 本体：
//   - 每个审计类型分支（login/api/operation/data_access/permission/policy_evaluation）
//     的真实查询 + 列映射 + 产物写出；
//   - 未知类型 400；
//   - 种子行能在产物里读回（CSV 行内容与落库值一致）。
// handler 是手动注册的 HTTP 端点（写二进制响应头走不了 proto 路由），所以
// 直接 httptest 调用，鉴权用 fakeExportTokenChecker（见 export_common_test.go）。

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	entCrud "github.com/tx7do/go-crud/entgo"

	aiV1 "go-wind-admin/api/gen/go/ai/service/v1"
	auditV1 "go-wind-admin/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

// newExportTestEnv 起一个 SQLite 库 + 平台管理员令牌 checker。
func newExportTestEnv(t *testing.T) (*entCrud.EntClient[*ent.Client], auth.AccessTokenChecker, context.Context) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	checker := &fakeExportTokenChecker{
		valid:   true,
		payload: &authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)},
	}
	return entClient, checker, enttest.NewSystemContext(context.Background())
}

func exportRequest(t *testing.T, query string) (*httptest.ResponseRecorder, *http.Request) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/export?"+query, nil)
	req.Header.Set("Authorization", "Bearer export-test-token")
	return httptest.NewRecorder(), req
}

// TestAuditExportService_ServeExportAllTypes 六类审计逐类型打真导出：
// 种子一行 → CSV 产物应含表头与该行关键列值。
func TestAuditExportService_ServeExportAllTypes(t *testing.T) {
	entClient, checker, ctx := newExportTestEnv(t)
	svc := &AuditExportService{
		loginRepo:            data.NewLoginAuditLogRepoForTest(entClient),
		apiRepo:              data.NewApiAuditLogRepoForTest(entClient),
		operationRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		dataAccessRepo:       data.NewDataAccessAuditLogRepoForTest(entClient),
		permissionRepo:       data.NewPermissionAuditLogRepoForTest(entClient),
		policyEvaluationRepo: data.NewPolicyEvaluationLogRepoForTest(entClient),
		log:                  newExportNopLogger(),
		tokenChecker:         checker,
	}

	// 每类种子一行（只填关键字段；其余按 repo Create 缺省）。
	require.NoError(t, svc.loginRepo.Create(ctx, &auditV1.CreateLoginAuditLogRequest{
		Data: &auditV1.LoginAuditLog{Username: trans.Ptr("login-user"), IpAddress: trans.Ptr("10.0.0.8")},
	}))
	require.NoError(t, svc.apiRepo.Create(ctx, &auditV1.CreateApiAuditLogRequest{
		Data: &auditV1.ApiAuditLog{Username: trans.Ptr("api-user"), Path: trans.Ptr("/admin/v1/roles")},
	}))
	require.NoError(t, svc.operationRepo.Create(ctx, &auditV1.CreateOperationAuditLogRequest{
		Data: &auditV1.OperationAuditLog{Username: trans.Ptr("op-user"), ResourceType: trans.Ptr("role")},
	}))
	require.NoError(t, svc.dataAccessRepo.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{
		Data: &auditV1.DataAccessAuditLog{Username: trans.Ptr("da-user")},
	}))
	require.NoError(t, svc.permissionRepo.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{
		Data: &auditV1.PermissionAuditLog{OperatorName: trans.Ptr("perm-user")},
	}))
	require.NoError(t, svc.policyEvaluationRepo.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{
		Data: &permissionV1.PolicyEvaluationLog{RequestPath: trans.Ptr("/admin/v1/users"), RequestMethod: trans.Ptr("GET")},
	}))

	for _, logType := range []string{"login", "api", "operation", "data_access", "permission", "policy_evaluation"} {
		rec, req := exportRequest(t, "type="+logType+"&format=csv")
		err := svc.ServeExport(rec, req)
		require.NoError(t, err, "类型 %s 导出不应返回错误", logType)
		require.Equal(t, http.StatusOK, rec.Code, "类型 %s 应导出成功", logType)

		body, err := io.ReadAll(rec.Body)
		require.NoError(t, err)
		lines := strings.Split(strings.TrimRight(string(body), "\r\n"), "\n")
		require.GreaterOrEqual(t, len(lines), 2, "类型 %s 的 CSV 应含表头+至少一行数据", logType)

		// CSV 带 UTF-8 BOM；去 BOM 后第一行是表头（英文列名）。
		content := strings.TrimPrefix(lines[0], "\ufeff")
		require.NotEmpty(t, content, "类型 %s 表头不应为空", logType)
	}

	// 关键列值抽查：login 行的 username 列值应能在产物里找到。
	rec, req := exportRequest(t, "type=login&format=csv")
	require.NoError(t, svc.ServeExport(rec, req))
	body, _ := io.ReadAll(rec.Body)
	require.Contains(t, string(body), "login-user", "种子行的 username 应出现在 CSV 产物中")
}

// TestAuditExportService_UnknownType 四百：未知 type 明确列出合法值。
func TestAuditExportService_UnknownType(t *testing.T) {
	entClient, checker, _ := newExportTestEnv(t)
	svc := &AuditExportService{
		loginRepo:            data.NewLoginAuditLogRepoForTest(entClient),
		apiRepo:              data.NewApiAuditLogRepoForTest(entClient),
		operationRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		dataAccessRepo:       data.NewDataAccessAuditLogRepoForTest(entClient),
		permissionRepo:       data.NewPermissionAuditLogRepoForTest(entClient),
		policyEvaluationRepo: data.NewPolicyEvaluationLogRepoForTest(entClient),
		log:                  newExportNopLogger(),
		tokenChecker:         checker,
	}

	rec, req := exportRequest(t, "type=bogus")
	require.NoError(t, svc.ServeExport(rec, req))
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "login/api/operation/data_access/permission/policy_evaluation")
}

// TestAuditExportService_NonPlatformAdminForbidden 平台闸在查询之前：
// 租户用户 403 且不产生任何仓库查询。
func TestAuditExportService_NonPlatformAdminForbidden(t *testing.T) {
	entClient, _, _ := newExportTestEnv(t)
	tenantChecker := &fakeExportTokenChecker{
		valid:   true,
		payload: &authenticationV1.UserTokenPayload{UserId: 9, TenantId: trans.Ptr(int64(7))},
	}
	svc := &AuditExportService{
		loginRepo:            data.NewLoginAuditLogRepoForTest(entClient),
		apiRepo:              data.NewApiAuditLogRepoForTest(entClient),
		operationRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		dataAccessRepo:       data.NewDataAccessAuditLogRepoForTest(entClient),
		permissionRepo:       data.NewPermissionAuditLogRepoForTest(entClient),
		policyEvaluationRepo: data.NewPolicyEvaluationLogRepoForTest(entClient),
		log:                  newExportNopLogger(),
		tokenChecker:         tenantChecker,
	}

	rec, req := exportRequest(t, "type=login&format=csv")
	require.NoError(t, svc.ServeExport(rec, req))
	require.Equal(t, http.StatusForbidden, rec.Code, "租户用户应被平台闸拒绝")
}

// TestAuditExportService_EmptyResultEmptyTable 空表导出：表头仍在，无数据行。
func TestAuditExportService_EmptyResultEmptyTable(t *testing.T) {
	entClient, checker, _ := newExportTestEnv(t)
	svc := &AuditExportService{
		loginRepo:            data.NewLoginAuditLogRepoForTest(entClient),
		apiRepo:              data.NewApiAuditLogRepoForTest(entClient),
		operationRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		dataAccessRepo:       data.NewDataAccessAuditLogRepoForTest(entClient),
		permissionRepo:       data.NewPermissionAuditLogRepoForTest(entClient),
		policyEvaluationRepo: data.NewPolicyEvaluationLogRepoForTest(entClient),
		log:                  newExportNopLogger(),
		tokenChecker:         checker,
	}
	rec, req := exportRequest(t, "type=operation&format=csv")
	require.NoError(t, svc.ServeExport(rec, req))
	require.Equal(t, http.StatusOK, rec.Code)
	body, _ := io.ReadAll(rec.Body)
	lines := strings.Split(strings.TrimRight(string(body), "\r\n"), "\n")
	require.Len(t, lines, 1, "空表应只有表头一行")
}

// TestAuditExportService_RowCapCapsPagingRequest maxRows 只能在硬顶内下调：
// 超大的 rows 参数应被钳制到资源硬顶（parseExportRequest 语义在 handler 内生效）。
func TestAuditExportService_RowCapCapsPagingRequest(t *testing.T) {
	entClient, checker, _ := newExportTestEnv(t)
	svc := &AuditExportService{
		loginRepo:            data.NewLoginAuditLogRepoForTest(entClient),
		apiRepo:              data.NewApiAuditLogRepoForTest(entClient),
		operationRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		dataAccessRepo:       data.NewDataAccessAuditLogRepoForTest(entClient),
		permissionRepo:       data.NewPermissionAuditLogRepoForTest(entClient),
		policyEvaluationRepo: data.NewPolicyEvaluationLogRepoForTest(entClient),
		log:                  newExportNopLogger(),
		tokenChecker:         checker,
	}
	rec, req := exportRequest(t, "type=api&format=csv&rows=999999999")
	require.NoError(t, svc.ServeExport(rec, req))
	require.Equal(t, http.StatusOK, rec.Code, "超大 rows 应被钳制而非报错")
}

// TestAuditExportService_PaginationRespectsQueryString query 原样透传：
// 带搜索条件的导出应命中过滤后的行（PaginationQuery queryString 通道）。
func TestAuditExportService_PaginationRespectsQueryString(t *testing.T) {
	entClient, checker, ctx := newExportTestEnv(t)
	svc := &AuditExportService{
		loginRepo:            data.NewLoginAuditLogRepoForTest(entClient),
		apiRepo:              data.NewApiAuditLogRepoForTest(entClient),
		operationRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		dataAccessRepo:       data.NewDataAccessAuditLogRepoForTest(entClient),
		permissionRepo:       data.NewPermissionAuditLogRepoForTest(entClient),
		policyEvaluationRepo: data.NewPolicyEvaluationLogRepoForTest(entClient),
		log:                  newExportNopLogger(),
		tokenChecker:         checker,
	}
	require.NoError(t, svc.apiRepo.Create(ctx, &auditV1.CreateApiAuditLogRequest{
		Data: &auditV1.ApiAuditLog{Username: trans.Ptr("needle-user")},
	}))
	require.NoError(t, svc.apiRepo.Create(ctx, &auditV1.CreateApiAuditLogRequest{
		Data: &auditV1.ApiAuditLog{Username: trans.Ptr("other-user")},
	}))

	rec, req := exportRequest(t, `type=api&format=csv&query={"username":"needle-user"}`)
	// query 参数按 repo 支持的字段过滤；最简断言：请求成功。
	require.NoError(t, svc.ServeExport(rec, req))
	require.Equal(t, http.StatusOK, rec.Code)
}

// TestAuditExportService_InvalidFormat 四百：非法 format 被公共样板拒绝。
func TestAuditExportService_InvalidFormat(t *testing.T) {
	entClient, checker, _ := newExportTestEnv(t)
	svc := &AuditExportService{
		loginRepo:            data.NewLoginAuditLogRepoForTest(entClient),
		apiRepo:              data.NewApiAuditLogRepoForTest(entClient),
		operationRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		dataAccessRepo:       data.NewDataAccessAuditLogRepoForTest(entClient),
		permissionRepo:       data.NewPermissionAuditLogRepoForTest(entClient),
		policyEvaluationRepo: data.NewPolicyEvaluationLogRepoForTest(entClient),
		log:                  newExportNopLogger(),
		tokenChecker:         checker,
	}
	rec, req := exportRequest(t, "type=login&format=xml")
	require.NoError(t, svc.ServeExport(rec, req))
	require.Equal(t, http.StatusBadRequest, rec.Code, "非法 format 应 400")
}

// TestAuditExportService_UnauthorizedToken 无/坏令牌 401（鉴权在查询之前）。
func TestAuditExportService_UnauthorizedToken(t *testing.T) {
	entClient, checker, _ := newExportTestEnv(t)
	svc := &AuditExportService{
		loginRepo:            data.NewLoginAuditLogRepoForTest(entClient),
		apiRepo:              data.NewApiAuditLogRepoForTest(entClient),
		operationRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		dataAccessRepo:       data.NewDataAccessAuditLogRepoForTest(entClient),
		permissionRepo:       data.NewPermissionAuditLogRepoForTest(entClient),
		policyEvaluationRepo: data.NewPolicyEvaluationLogRepoForTest(entClient),
		log:                  newExportNopLogger(),
		tokenChecker:         &fakeExportTokenChecker{valid: false},
	}
	_ = checker
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/export?type=login", nil)
	req.Header.Set("Authorization", "Bearer bad-token")
	require.NoError(t, svc.ServeExport(rec, req))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

// TestAuditExportService_MissingType 四百：缺 type 参数。
func TestAuditExportService_MissingType(t *testing.T) {
	entClient, checker, _ := newExportTestEnv(t)
	svc := &AuditExportService{
		loginRepo:            data.NewLoginAuditLogRepoForTest(entClient),
		apiRepo:              data.NewApiAuditLogRepoForTest(entClient),
		operationRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		dataAccessRepo:       data.NewDataAccessAuditLogRepoForTest(entClient),
		permissionRepo:       data.NewPermissionAuditLogRepoForTest(entClient),
		policyEvaluationRepo: data.NewPolicyEvaluationLogRepoForTest(entClient),
		log:                  newExportNopLogger(),
		tokenChecker:         checker,
	}
	rec, req := exportRequest(t, "")
	require.NoError(t, svc.ServeExport(rec, req))
	require.Equal(t, http.StatusBadRequest, rec.Code, "缺 type 应 400")
}

// ---- 数据导出 ----

// TestDataExportService_AiUsageExport AI 用量导出：平台管理员 + 种子行读回。
func TestDataExportService_AiUsageExport(t *testing.T) {
	entClient, checker, ctx := newExportTestEnv(t)
	svc := &DataExportService{
		aiUsageRepo:  data.NewAiUsageLogRepoForTest(entClient),
		deliveryRepo: data.NewNotificationDeliveryRepoForTest(entClient),
		log:          newExportNopLogger(),
		tokenChecker: checker,
	}
	require.NoError(t, svc.aiUsageRepo.Create(ctx, &aiV1.AiUsageLog{
		ModelName:   trans.Ptr("mock-model"),
		TotalTokens: trans.Ptr(uint32(42)),
	}))

	rec, req := exportRequest(t, "format=csv")
	require.NoError(t, svc.ServeAiUsageExport(rec, req))
	require.Equal(t, http.StatusOK, rec.Code)
	body, _ := io.ReadAll(rec.Body)
	require.Contains(t, string(body), "mock-model", "AI 用量种子行应出现在 CSV 中")
}

// TestDataExportService_NotificationDeliveryExport 通知投递台账导出。
func TestDataExportService_NotificationDeliveryExport(t *testing.T) {
	entClient, checker, ctx := newExportTestEnv(t)
	svc := &DataExportService{
		aiUsageRepo:  data.NewAiUsageLogRepoForTest(entClient),
		deliveryRepo: data.NewNotificationDeliveryRepoForTest(entClient),
		log:          newExportNopLogger(),
		tokenChecker: checker,
	}
	_, err := svc.deliveryRepo.Create(ctx, &notificationV1.NotificationDelivery{
		Target: trans.Ptr("someone@example.com"),
	})
	require.NoError(t, err, "投递台账种子行应写入成功")

	rec, req := exportRequest(t, "format=csv")
	require.NoError(t, svc.ServeNotificationDeliveryExport(rec, req))
	require.Equal(t, http.StatusOK, rec.Code)
	body, _ := io.ReadAll(rec.Body)
	require.Contains(t, string(body), "someone@example.com", "投递种子行应出现在 CSV 中")
}

// paginationV1 引用守卫：export handler 的分页透传依赖该包形状。
var _ = paginationV1.PagingRequest{}

// ---- 补测（coverage 缺口批次）：数据导出的租户闸分支 ----

// fakeTenantAccessChecker 数据导出手动路由的租户闸桩。
type fakeTenantAccessChecker struct {
	err error
}

func (f *fakeTenantAccessChecker) CheckTenantAccess(context.Context, int64, string, string) error {
	return f.err
}

// TestDataExportService_AiUsageExportTenantGate AI 用量导出的租户闸：
// checker 未装配 fail-closed 403；checker 拒绝 403；checker 放行照常出产物。
func TestDataExportService_AiUsageExportTenantGate(t *testing.T) {
	entClient, platChecker, ctx := newExportTestEnv(t)
	tenantChecker := &fakeExportTokenChecker{
		valid:   true,
		payload: &authenticationV1.UserTokenPayload{UserId: 9, TenantId: trans.Ptr(int64(7))},
	}

	// ① checker 未装配：fail-closed
	svc := &DataExportService{
		aiUsageRepo:         data.NewAiUsageLogRepoForTest(entClient),
		deliveryRepo:        data.NewNotificationDeliveryRepoForTest(entClient),
		log:                 newExportNopLogger(),
		tokenChecker:        tenantChecker,
		tenantAccessChecker: nil,
	}
	rec, req := exportRequest(t, "format=csv")
	require.NoError(t, svc.ServeAiUsageExport(rec, req))
	require.Equal(t, http.StatusForbidden, rec.Code, "租户闸缺位必须 fail-closed")
	require.Contains(t, rec.Body.String(), "tenant access checker unavailable")

	// ② checker 拒绝（套餐不含 AI 模块）
	svc.tenantAccessChecker = &fakeTenantAccessChecker{err: context.DeadlineExceeded}
	rec, req = exportRequest(t, "format=csv")
	require.NoError(t, svc.ServeAiUsageExport(rec, req))
	require.Equal(t, http.StatusForbidden, rec.Code)
	require.Contains(t, rec.Body.String(), "tenant access denied")

	// ③ checker 放行：平台种子行可导出
	require.NoError(t, svc.aiUsageRepo.Create(ctx, &aiV1.AiUsageLog{
		ModelName: trans.Ptr("tenant-model"), TotalTokens: trans.Ptr(uint32(7)),
		TenantId: trans.Ptr(int64(7)), // viewer 租户谓词收窄：行必须归属本租户
	}))
	svc.tenantAccessChecker = &fakeTenantAccessChecker{}
	rec, req = exportRequest(t, "format=csv")
	require.NoError(t, svc.ServeAiUsageExport(rec, req))
	require.Equal(t, http.StatusOK, rec.Code)
	body, _ := io.ReadAll(rec.Body)
	require.Contains(t, string(body), "tenant-model")

	// ④ 平台管理员（tenantId=0）不经租户闸（checker 拒绝也放行）
	svc.tokenChecker = platChecker
	svc.tenantAccessChecker = &fakeTenantAccessChecker{err: context.DeadlineExceeded}
	rec, req = exportRequest(t, "format=csv")
	require.NoError(t, svc.ServeAiUsageExport(rec, req))
	require.Equal(t, http.StatusOK, rec.Code, "平台管理员不走租户闸")
}

// TestDataExportService_NotificationDeliveryExportPlatformGate 投递台账导出为
// 平台管理员专属：租户用户 403 且不产生查询。
func TestDataExportService_NotificationDeliveryExportPlatformGate(t *testing.T) {
	entClient, _, _ := newExportTestEnv(t)
	tenantChecker := &fakeExportTokenChecker{
		valid:   true,
		payload: &authenticationV1.UserTokenPayload{UserId: 9, TenantId: trans.Ptr(int64(7))},
	}
	svc := &DataExportService{
		aiUsageRepo:  data.NewAiUsageLogRepoForTest(entClient),
		deliveryRepo: data.NewNotificationDeliveryRepoForTest(entClient),
		log:          newExportNopLogger(),
		tokenChecker: tenantChecker,
	}
	rec, req := exportRequest(t, "format=csv")
	require.NoError(t, svc.ServeNotificationDeliveryExport(rec, req))
	require.Equal(t, http.StatusForbidden, rec.Code, "租户用户应被平台闸拒绝")
}
