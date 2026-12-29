package data

import (
	"context"
	"time"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	entCrud "github.com/tx7do/go-crud/entgo"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/api"
	"go-wind-admin/app/admin/service/internal/data/ent/apiauditlog"
	"go-wind-admin/app/admin/service/internal/data/ent/plan"
	"go-wind-admin/app/admin/service/internal/data/ent/planmodule"
	"go-wind-admin/app/admin/service/internal/data/ent/tenant"

	"github.com/tx7do/go-crud/viewer"
	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
)

// TenantAccessCheckerImpl 是 TenantAccessChecker 接口的 data 层实现。
// 仅对租户用户（tenantId>0）调用（中间件已保证），平台管理员（tid=0）不会进入此检查。
type TenantAccessCheckerImpl struct {
	entClient *ent.Client
	log       *bLogger.Helper

	// quotaGateNotifier API_CALL 被拒的即时通知缝；Register 模式注入
	// （闸门构造早于通知域，wiring 在两者就绪后补挂），nil = 静默跳过。
	quotaGateNotifier QuotaGateNotifier
}

// RegisterQuotaGateNotifier 装配期注入 API_CALL 被拒的即时通知缝。实现方自带
// 进程内冷却缓存 + Redis SETNX 双层去重，被拒风暴下不会逐请求打 Redis。
func (c *TenantAccessCheckerImpl) RegisterQuotaGateNotifier(n QuotaGateNotifier) {
	c.quotaGateNotifier = n
}

func NewTenantAccessCheckerImpl(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
) *TenantAccessCheckerImpl {
	return &TenantAccessCheckerImpl{
		entClient: entClient.Client(),
		log:       ctx.NewLoggerHelper("tenant-access-checker/admin-service"),
	}
}

// CheckTenantAccess 实现 auth.TenantAccessChecker。
// tenantId 由中间件保证 > 0。
func (c *TenantAccessCheckerImpl) CheckTenantAccess(ctx context.Context, tenantId int64, path string, method string) error {
	sysCtx := viewer.WithSystemContext(ctx)

	// 1. 查租户状态与到期时间（WithPlan(WithQuotas) 预载套餐及其配额边：
	// expiry_policy 供第 2 步，API_CALL 上限供第 4 步——与 GetUsage 同一预载形态）
	t, err := c.entClient.Tenant.Query().
		Where(tenant.IDEQ(tenantId)).
		WithPlan(func(q *ent.PlanQuery) { q.WithQuotas() }).
		Only(sysCtx)
	if err != nil || t == nil {
		c.log.Errorf(ctx, "tenant access check: tenant %d not found: %v", tenantId, err)
		return adminV1.ErrorForbidden("access denied")
	}

	if t.Status != nil && *t.Status != tenant.StatusOn {
		return adminV1.ErrorForbidden("tenant is not active")
	}

	// 2. 到期只读判定（READONLY 策略 + 已到期）
	planId := int64(0)
	var planExpiryPolicy plan.ExpiryPolicy
	if t.Edges.Plan != nil {
		planId = t.Edges.Plan.ID
		if t.Edges.Plan.ExpiryPolicy != nil {
			planExpiryPolicy = *t.Edges.Plan.ExpiryPolicy
		}
	}
	planExpired := t.ExpiredAt != nil && !t.ExpiredAt.IsZero() && t.ExpiredAt.Before(time.Now())

	if planExpired && planExpiryPolicy == plan.ExpiryPolicyReadonly {
		switch method {
		case "GET", "HEAD", "OPTIONS":
			// 只读放行，但仍需过白名单（见第 3 步）
		default:
			return adminV1.ErrorForbidden("tenant is read-only due to expiry")
		}
	}

	// 3. 套餐模块白名单：以模块编码字符串（business_module_code 列优先，
	// 旧行回退内置枚举列）与套餐白名单比较——同时覆盖内置模块与自定义业务
	// 模块 code（issue #29）。
	a, aerr := c.entClient.Api.Query().
		Where(api.PathEQ(path), api.MethodEQ(method)).
		Only(sysCtx)
	if aerr != nil || a == nil {
		// 找不到对应 API 记录，无法判定模块。fail-closed 拒绝。
		c.log.Errorf(ctx, "tenant access check: api not found for %s %s", method, path)
		return adminV1.ErrorForbidden("access denied")
	}

	legacyModule := ""
	if a.BusinessModule != nil {
		legacyModule = string(*a.BusinessModule)
	}
	bizModule := EffectiveModuleCode(a.BusinessModuleCode, legacyModule)

	if bizModule == "" || bizModule == "MODULE_UNSPECIFIED" {
		// 未归类模块：不在任何白名单内，拒绝。
		return adminV1.ErrorForbidden("module not allowed")
	}

	if planId == 0 {
		// 租户未关联套餐，无白名单，拒绝所有业务模块。
		return adminV1.ErrorForbidden("no subscription plan")
	}

	// 套餐存在但一个白名单模块都没配：给出专属提示——笼统的 "module not
	// allowed" 会把租户管理员引向一个怎么配置都满足不了的模块名上。
	totalModules, werr := c.entClient.PlanModule.Query().
		Where(planmodule.HasPlanWith(plan.IDEQ(planId))).
		Count(sysCtx)
	if werr != nil {
		c.log.Errorf(ctx, "tenant access check: whitelist query failed: %v", werr)
		return adminV1.ErrorForbidden("access denied")
	}
	if totalModules == 0 {
		return adminV1.ErrorForbidden("tenant plan has no whitelisted modules")
	}

	allowed, lerr := c.isModuleAllowed(sysCtx, planId, bizModule)
	if lerr != nil {
		c.log.Errorf(ctx, "tenant access check: whitelist query failed: %v", lerr)
		return adminV1.ErrorForbidden("access denied")
	}
	if !allowed {
		return adminV1.ErrorForbidden("module not allowed")
	}

	// 4. 套餐配额：API_CALL 调用量（plan_billing.md §7.2）。上限取自第 1 步预载的
	// 套餐配额边，当前计数与 §7.1 ApiCallCount 同源（sys_api_audit_logs 按租户
	// COUNT，活表现存行数即口径）。判定函数与 fail-open 语义见 quota_gate.go。
	if t.Edges.Plan != nil {
		limit, hasLimit := apiCallLimitFromPlanQuotas(t.Edges.Plan.Edges.Quotas)
		if hasLimit {
			cnt, cerr := c.entClient.ApiAuditLog.Query().
				Where(apiauditlog.TenantIDEQ(tenantId)).
				Count(sysCtx)
			if cerr != nil {
				// 计量查询失败 fail-open：配额基础设施抖动不阻断租户业务。
				c.log.Errorf(ctx, "tenant access check: api call metering for tenant %d failed: %v", tenantId, cerr)
				return nil
			}
			if qerr := checkApiCallQuota(limit, true, cnt); qerr != nil {
				c.log.Warnf(ctx, "tenant access check: tenant %d request %s %s blocked by API_CALL quota (limit %d, current %d)", tenantId, method, path, limit, cnt)
				// 被拒即通知（实现方自带 24h 冷却 + 异步 + 进程内缓存）：调用方集成
				// 立刻知道请求在 403，不必等每日水位扫描。拒绝路径是冷路径，但
				// 超限期间的拒绝量可能很高，冷却去重由实现方负责。
				if c.quotaGateNotifier != nil {
					c.quotaGateNotifier.NotifyQuotaRejectedAsync(ctx, tenantId, "API_CALL", limit, int64(cnt))
				}
				return qerr
			}
		}
	}

	return nil
}

// isModuleAllowed 查询套餐白名单是否包含指定模块编码（module_code 列优先，
// 旧行回退枚举列；字符串比较同时覆盖内置模块与自定义业务模块 code）。
func (c *TenantAccessCheckerImpl) isModuleAllowed(ctx context.Context, planId int64, moduleCode string) (bool, error) {
	rows, err := c.entClient.PlanModule.Query().
		Where(planmodule.HasPlanWith(plan.IDEQ(planId))).
		All(ctx)
	if err != nil {
		return false, err
	}
	for _, row := range rows {
		legacy := ""
		if row.Module != nil {
			legacy = string(*row.Module)
		}
		if EffectiveModuleCode(row.ModuleCode, legacy) == moduleCode {
			return true, nil
		}
	}
	return false, nil
}
