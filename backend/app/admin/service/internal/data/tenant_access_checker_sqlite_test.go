// 本文件对 TenantAccessCheckerImpl 做决策矩阵测试（SQLite 内存库）：
//
//	租户不存在 → fail-closed 拒绝；
//	租户状态 OFF/EXPIRED/FREEZE → 拒绝；
//	API 表无 (path,method) 记录 → fail-closed 拒绝；
//	API 有记录但未归类业务模块（UNSPECIFIED）→ 拒绝；
//	租户未挂套餐 → 拒绝；套餐白名单不含该模块 → 拒绝；白名单命中 → 放行；
//	已到期 + READONLY 策略：GET/HEAD/OPTIONS 放行、写方法拒绝；
//	未到期或非 READONLY 策略：不做只读门控（按白名单判定）。
//
// 另附模块编码字符串规则与自定义业务模块（ERP）白名单判定用例（issue #29）。
// 该闸门是租户隔离的 HTTP 层强制点，语义见 docs/tenant_isolation.md。
package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/go-kratos/kratos/v2/errors"

	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/api"
	"go-wind-admin/app/admin/service/internal/data/ent/plan"
	"go-wind-admin/app/admin/service/internal/data/ent/planmodule"
	"go-wind-admin/app/admin/service/internal/data/ent/tenant"
	enttest "go-wind-admin/app/admin/service/internal/data/enttest"
)

// newCheckerSqlite 白盒构造被测闸门（字段与生产构造器一致，仅 log 换 Nop）。
func newCheckerSqlite(t *testing.T) (*TenantAccessCheckerImpl, *ent.Client, context.Context) {
	t.Helper()
	client := enttest.NewEntClientForTest(t).Client()
	sysCtx := enttest.NewSystemContext(context.Background())
	return &TenantAccessCheckerImpl{
		entClient: client,
		log:       bLogger.NewHelper(bLogger.NopLogger()),
	}, client, sysCtx
}

// forbiddenMessage 取 kratos 错误的 message 文案（本闸门全部以 *errors.Error 返回）。
func forbiddenMessage(t *testing.T, err error) string {
	t.Helper()
	require.Error(t, err)
	e := errors.FromError(err)
	require.NotNil(t, e)
	return e.GetMessage()
}

// TestTenantAccessCheckerDecisionMatrix 决策矩阵逐分支断言。
func TestTenantAccessCheckerDecisionMatrix(t *testing.T) {
	pastTime := time.Now().Add(-24 * time.Hour)

	t.Run("租户不存在_failclosed", func(t *testing.T) {
		checker, _, _ := newCheckerSqlite(t)
		err := checker.CheckTenantAccess(context.Background(), 999, "/x", "GET")
		require.Contains(t, forbiddenMessage(t, err), "access denied")
	})

	t.Run("租户状态OFF_拒绝", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		tid := client.Tenant.Create().SetName("t-off").SetStatus(tenant.StatusOff).SaveX(sysCtx).ID
		err := checker.CheckTenantAccess(context.Background(), tid, "/x", "GET")
		require.Contains(t, forbiddenMessage(t, err), "tenant is not active")
	})

	t.Run("租户状态FREEZE_拒绝", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		tid := client.Tenant.Create().SetName("t-freeze").SetStatus(tenant.StatusFreeze).SaveX(sysCtx).ID
		err := checker.CheckTenantAccess(context.Background(), tid, "/x", "GET")
		require.Contains(t, forbiddenMessage(t, err), "tenant is not active")
	})

	t.Run("租户状态EXPIRED_拒绝", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		tid := client.Tenant.Create().SetName("t-exp").SetStatus(tenant.StatusExpired).SaveX(sysCtx).ID
		err := checker.CheckTenantAccess(context.Background(), tid, "/x", "GET")
		require.Contains(t, forbiddenMessage(t, err), "tenant is not active")
	})

	t.Run("API表无记录_failclosed", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		tid := client.Tenant.Create().SetName("t-noapi").SetStatus(tenant.StatusOn).SaveX(sysCtx).ID
		err := checker.CheckTenantAccess(context.Background(), tid, "/not/registered", "GET")
		require.Contains(t, forbiddenMessage(t, err), "access denied")
	})

	t.Run("API未归类模块_拒绝", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		tid := client.Tenant.Create().SetName("t-unclassified").SetStatus(tenant.StatusOn).SaveX(sysCtx).ID
		_ = client.Api.Create().SetPath("/t/unclassified").SetMethod("GET").SaveX(sysCtx) // business_module 留空 → UNSPECIFIED
		err := checker.CheckTenantAccess(context.Background(), tid, "/t/unclassified", "GET")
		require.Contains(t, forbiddenMessage(t, err), "module not allowed")
	})

	t.Run("租户未挂套餐_拒绝", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		tid := client.Tenant.Create().SetName("t-noplan").SetStatus(tenant.StatusOn).SaveX(sysCtx).ID
		_ = client.Api.Create().SetPath("/t/noplan").SetMethod("GET").SetBusinessModule(api.BusinessModuleDict).SaveX(sysCtx)
		err := checker.CheckTenantAccess(context.Background(), tid, "/t/noplan", "GET")
		require.Contains(t, forbiddenMessage(t, err), "no subscription plan")
	})

	t.Run("套餐白名单不含模块_拒绝", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		p := client.Plan.Create().SetExpiryPolicy(plan.ExpiryPolicyReadonly).SaveX(sysCtx)
		tid := client.Tenant.Create().SetName("t-nowhitelist").SetStatus(tenant.StatusOn).SetPlanID(p.ID).SaveX(sysCtx).ID
		_ = client.Api.Create().SetPath("/t/nowhitelist").SetMethod("GET").SetBusinessModule(api.BusinessModuleDict).SaveX(sysCtx)
		// 套餐白名单只挂 FILE，请求 DICT 模块 → 拒绝
		_ = client.PlanModule.Create().SetPlanID(p.ID).SetModule(planmodule.ModuleFile).SaveX(sysCtx)
		err := checker.CheckTenantAccess(context.Background(), tid, "/t/nowhitelist", "GET")
		require.Contains(t, forbiddenMessage(t, err), "module not allowed")
	})

	t.Run("白名单命中_放行", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		p := client.Plan.Create().SetExpiryPolicy(plan.ExpiryPolicyReadonly).SaveX(sysCtx)
		tid := client.Tenant.Create().SetName("t-allow").SetStatus(tenant.StatusOn).SetPlanID(p.ID).SaveX(sysCtx).ID
		_ = client.Api.Create().SetPath("/t/allow").SetMethod("GET").SetBusinessModule(api.BusinessModuleDict).SaveX(sysCtx)
		_ = client.PlanModule.Create().SetPlanID(p.ID).SetModule(planmodule.ModuleDict).SaveX(sysCtx)
		require.NoError(t, checker.CheckTenantAccess(context.Background(), tid, "/t/allow", "GET"))
	})

	t.Run("未到期READONLY_写方法放行", func(t *testing.T) {
		// 未到期：只读门控不生效（须同时满足已到期 + READONLY）
		checker, client, sysCtx := newCheckerSqlite(t)
		p := client.Plan.Create().SetExpiryPolicy(plan.ExpiryPolicyReadonly).SaveX(sysCtx)
		tid := client.Tenant.Create().SetName("t-notexpired").SetStatus(tenant.StatusOn).SetPlanID(p.ID).SaveX(sysCtx).ID
		_ = client.Api.Create().SetPath("/t/notexpired").SetMethod("POST").SetBusinessModule(api.BusinessModuleDict).SaveX(sysCtx)
		_ = client.PlanModule.Create().SetPlanID(p.ID).SetModule(planmodule.ModuleDict).SaveX(sysCtx)
		require.NoError(t, checker.CheckTenantAccess(context.Background(), tid, "/t/notexpired", "POST"))
	})

	t.Run("到期READONLY_GET放行", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		p := client.Plan.Create().SetExpiryPolicy(plan.ExpiryPolicyReadonly).SaveX(sysCtx)
		tid := client.Tenant.Create().SetName("t-readonly-get").SetStatus(tenant.StatusOn).
			SetNillableExpiredAt(&pastTime).SetPlanID(p.ID).SaveX(sysCtx).ID
		_ = client.Api.Create().SetPath("/t/readonlyget").SetMethod("GET").SetBusinessModule(api.BusinessModuleDict).SaveX(sysCtx)
		_ = client.PlanModule.Create().SetPlanID(p.ID).SetModule(planmodule.ModuleDict).SaveX(sysCtx)
		// 只读放行但仍过白名单：白名单未挂 FILE → FILE 模块即便 GET 也拒绝
		_ = client.Api.Create().SetPath("/t/readonlyget2").SetMethod("GET").SetBusinessModule(api.BusinessModuleFile).SaveX(sysCtx)
		require.NoError(t, checker.CheckTenantAccess(context.Background(), tid, "/t/readonlyget", "GET"))
		err := checker.CheckTenantAccess(context.Background(), tid, "/t/readonlyget2", "GET")
		require.Contains(t, forbiddenMessage(t, err), "module not allowed")
	})

	t.Run("到期READONLY_写方法拒绝", func(t *testing.T) {
		checker, client, sysCtx := newCheckerSqlite(t)
		p := client.Plan.Create().SetExpiryPolicy(plan.ExpiryPolicyReadonly).SaveX(sysCtx)
		tid := client.Tenant.Create().SetName("t-readonly-post").SetStatus(tenant.StatusOn).
			SetNillableExpiredAt(&pastTime).SetPlanID(p.ID).SaveX(sysCtx).ID
		_ = client.Api.Create().SetPath("/t/readonlypost").SetMethod("POST").SetBusinessModule(api.BusinessModuleDict).SaveX(sysCtx)
		_ = client.PlanModule.Create().SetPlanID(p.ID).SetModule(planmodule.ModuleDict).SaveX(sysCtx)
		err := checker.CheckTenantAccess(context.Background(), tid, "/t/readonlypost", "POST")
		require.Contains(t, forbiddenMessage(t, err), "read-only")
	})

	t.Run("到期BLOCKLOGIN_无只读门控", func(t *testing.T) {
		// 到期但策略为 BLOCK_LOGIN（≠READONLY）：只读门控不生效，按白名单判定
		checker, client, sysCtx := newCheckerSqlite(t)
		p := client.Plan.Create().SetExpiryPolicy(plan.ExpiryPolicyBlockLogin).SaveX(sysCtx)
		tid := client.Tenant.Create().SetName("t-blocklogin").SetStatus(tenant.StatusOn).
			SetNillableExpiredAt(&pastTime).SetPlanID(p.ID).SaveX(sysCtx).ID
		_ = client.Api.Create().SetPath("/t/blocklogin").SetMethod("POST").SetBusinessModule(api.BusinessModuleDict).SaveX(sysCtx)
		_ = client.PlanModule.Create().SetPlanID(p.ID).SetModule(planmodule.ModuleDict).SaveX(sysCtx)
		require.NoError(t, checker.CheckTenantAccess(context.Background(), tid, "/t/blocklogin", "POST"))
	})
}

// TestModuleCodeHelpers 生效模块编码的字符串规则：内置枚举→枚举名；显式
// module_code 明文优先；空值 = 未归类（issue #29）。
func TestModuleCodeHelpers(t *testing.T) {
	for name, v := range identityV1.Module_value {
		if v == int32(identityV1.Module_MODULE_UNSPECIFIED) {
			continue
		}
		enum, ok := BuiltinModuleValue(name)
		require.True(t, ok, "内置模块名应可映射: %s", name)
		require.Equal(t, identityV1.Module(v), enum)
	}
	_, ok := BuiltinModuleValue("ERP")
	require.False(t, ok, "自定义模块码不在内置枚举内")

	require.Equal(t, "ERP", RequestModuleCode(trans.Ptr("ERP"), nil), "module_code 明文优先")
	require.Equal(t, "DASHBOARD", RequestModuleCode(nil, identityV1.Module_DASHBOARD.Enum()), "枚举兜底映射为枚举名")
	require.Equal(t, "ERP", RequestModuleCode(trans.Ptr(" ERP "), identityV1.Module_DASHBOARD.Enum()), "明文优先且去空白")
	require.Equal(t, "", RequestModuleCode(nil, nil))

	require.Equal(t, "ERP", EffectiveModuleCode(trans.Ptr("ERP"), "DASHBOARD"), "列优先于旧枚举")
	require.Equal(t, "DASHBOARD", EffectiveModuleCode(nil, "DASHBOARD"), "旧行回退枚举列")
	require.Equal(t, "", EffectiveModuleCode(trans.Ptr("  "), ""))
}

// TestTenantAccessCheckerCustomModule 自定义业务模块 code 经套餐白名单配置
// 后放行（issue #29 的端到端语义钉扎）。
func TestTenantAccessCheckerCustomModule(t *testing.T) {
	checker, client, sysCtx := newCheckerSqlite(t)
	p := client.Plan.Create().SetExpiryPolicy(plan.ExpiryPolicyReadonly).SaveX(sysCtx)
	tid := client.Tenant.Create().SetName("t-erp").SetStatus(tenant.StatusOn).SetPlanID(p.ID).SaveX(sysCtx).ID
	_ = client.Api.Create().SetPath("/erp/v1/orders").SetMethod("GET").SetBusinessModuleCode("ERP").SaveX(sysCtx)
	_ = client.PlanModule.Create().SetPlanID(p.ID).SetModuleCode("ERP").SaveX(sysCtx)

	require.NoError(t, checker.CheckTenantAccess(context.Background(), tid, "/erp/v1/orders", "GET"),
		"自定义模块 ERP 经白名单配置后应放行")
}

// TestTenantAccessCheckerCustomModuleNotWhitelisted 自定义模块不在白名单内
// → 403 module not allowed；同名 ERP 白名单不能放行其他自定义模块。
func TestTenantAccessCheckerCustomModuleNotWhitelisted(t *testing.T) {
	checker, client, sysCtx := newCheckerSqlite(t)
	p := client.Plan.Create().SetExpiryPolicy(plan.ExpiryPolicyReadonly).SaveX(sysCtx)
	tid := client.Tenant.Create().SetName("t-erp2").SetStatus(tenant.StatusOn).SetPlanID(p.ID).SaveX(sysCtx).ID
	_ = client.Api.Create().SetPath("/erp/v1/invoices").SetMethod("GET").SetBusinessModuleCode("ERP").SaveX(sysCtx)
	_ = client.PlanModule.Create().SetPlanID(p.ID).SetModuleCode("FOTS").SaveX(sysCtx)

	err := checker.CheckTenantAccess(context.Background(), tid, "/erp/v1/invoices", "GET")
	require.Contains(t, forbiddenMessage(t, err), "module not allowed", "自定义模块不在白名单内应拒绝")
}

// TestTenantAccessCheckerLegacyEnumRowStillPasses 旧行兼容：api 只带内置枚举列
// （business_module=DICT）且白名单只带枚举列（module=Dict）仍放行；新旧混配
// （api 枚举列 + 白名单 module_code='DICT'）也按同码放行。
func TestTenantAccessCheckerLegacyEnumRowStillPasses(t *testing.T) {
	checker, client, sysCtx := newCheckerSqlite(t)
	p := client.Plan.Create().SetExpiryPolicy(plan.ExpiryPolicyReadonly).SaveX(sysCtx)
	tid := client.Tenant.Create().SetName("t-legacy").SetStatus(tenant.StatusOn).SetPlanID(p.ID).SaveX(sysCtx).ID
	_ = client.Api.Create().SetPath("/t/legacy-enum").SetMethod("GET").SetBusinessModule(api.BusinessModuleDict).SaveX(sysCtx)
	_ = client.PlanModule.Create().SetPlanID(p.ID).SetModule(planmodule.ModuleDict).SaveX(sysCtx)
	require.NoError(t, checker.CheckTenantAccess(context.Background(), tid, "/t/legacy-enum", "GET"))

	_ = client.Api.Create().SetPath("/t/legacy-mixed").SetMethod("GET").SetBusinessModule(api.BusinessModuleDict).SaveX(sysCtx)
	_ = client.PlanModule.Create().SetPlanID(p.ID).SetModuleCode("DICT").SaveX(sysCtx)
	require.NoError(t, checker.CheckTenantAccess(context.Background(), tid, "/t/legacy-mixed", "GET"))
}
