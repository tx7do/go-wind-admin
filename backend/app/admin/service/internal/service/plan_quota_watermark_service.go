package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	entCrud "github.com/tx7do/go-crud/entgo"

	internalMessageV1 "go-wind-admin/api/gen/go/internal_message/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/tenant"
	"go-wind-admin/app/admin/service/internal/data/ent/user"
	"go-wind-admin/pkg/mailtext"
	"go-wind-admin/pkg/task"
)

// PlanQuotaWatermarkService 套餐配额水位通知：定时扫描全部 ON 租户四类配额
// （USER_LIMIT / STORAGE / API_CALL / AI_TOKENS 月度）的用量水位（数据层
// ScanQuotaWatermarks，与计量同源），对达到阈值的租户按其管理员偏好语言渲染
// 站内信告警并投递给租户管理员（sys_tenants.admin_user_id）。
//
// 与硬执行（quota_enforcer / quota_gate，超限拒绝）互补：这里是到达上限之前的
// 提前告警。扫描频率即告警频率上限（每日一条，无状态：不记录"已通知"）。
// TenantEventSubscriber 租户级事件的订阅扇出缝（接口属于消费者：本服务只需要
// "定向扇出"——只发当事租户自己的订阅名单，与平台级事件的全租户扇出不同）。
// 由 NotificationService 实现，装配期注入；nil 时订阅扇出静默跳过（水位通知的
// 站内信主通道不依赖它）。
type TenantEventSubscriber interface {
	DispatchToSubscribersForTenant(ctx context.Context, tenantID int64, eventType notificationV1.EventType, title, content string, relatedId int64)
}

type PlanQuotaWatermarkService struct {
	log *bLogger.Helper

	tenantUsageRepo  *data.TenantUsageRepo
	aiUsageLogRepo   *data.AiUsageLogRepo
	internalMessages *InternalMessageService
	internalMsgRepo  *data.InternalMessageRepo
	entClient        *entCrud.EntClient[*ent.Client]
	subscribers      TenantEventSubscriber
}

func NewPlanQuotaWatermarkService(
	ctx *bootstrap.Context,
	tenantUsageRepo *data.TenantUsageRepo,
	aiUsageLogRepo *data.AiUsageLogRepo,
	internalMessages *InternalMessageService,
	internalMsgRepo *data.InternalMessageRepo,
	entClient *entCrud.EntClient[*ent.Client],
	subscribers TenantEventSubscriber,
) *PlanQuotaWatermarkService {
	return &PlanQuotaWatermarkService{
		log:              ctx.NewLoggerHelper("plan-quota-watermark/service/admin-service"),
		tenantUsageRepo:  tenantUsageRepo,
		aiUsageLogRepo:   aiUsageLogRepo,
		internalMessages: internalMessages,
		internalMsgRepo:  internalMsgRepo,
		entClient:        entClient,
		subscribers:      subscribers,
	}
}

// RegisterSubscriberFanout 装配期注入订阅扇出缝（与站内信投递解耦：nil 时
// 订阅扇出静默跳过，站内信主通道照常）。
func (s *PlanQuotaWatermarkService) RegisterSubscriberFanout(sub TenantEventSubscriber) {
	s.subscribers = sub
}

// AsyncPlanQuotaWatermarkScan 水位扫描任务 handler（task_system.md §5.7）：
// 扫描 → 命中租户按租户归组（一租户一条消息，多维度命中合并为同一张清单）→
// 按租户管理员偏好语言渲染 → 站内信投递。
func (s *PlanQuotaWatermarkService) AsyncPlanQuotaWatermarkScan(taskType string, payload *task.PlanQuotaWatermarkTaskData) error {
	// asynq ctx 不带 viewer；跨租户扫描与站内信落库都需要 viewer，用系统查看器。
	ctx := viewer.WithSystemContext(context.Background())

	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)

	hits, err := s.tenantUsageRepo.ScanQuotaWatermarks(ctx, s.aiUsageLogRepo, monthStart)
	if err != nil {
		s.log.Errorf(ctx, "quota watermark: scan failed: %v", err)
		return err
	}
	if len(hits) == 0 {
		s.log.Infof(ctx, "quota watermark: no tenant over watermark, nothing to deliver")
		return nil
	}

	grouped := make(map[int64][]data.QuotaWatermarkHit)
	adminOf := make(map[int64]int64)
	nameOf := make(map[int64]string)
	for _, h := range hits {
		grouped[h.TenantID] = append(grouped[h.TenantID], h)
		adminOf[h.TenantID] = h.AdminUserID
		nameOf[h.TenantID] = h.TenantName
	}

	// 投递失败语义（与审计日报 deliverToPlatformUsers 同型）：单租户失败记日志后
	// 继续其余租户、不向上报错重试——asynq 重试会整任务重跑，重复投递已成功的
	// 租户；全部尝试都失败才报错（此时无任何收件行落库，重试无重复副作用）。
	attempted, failed := 0, 0
	for tenantID, tenantHits := range grouped {
		adminID := adminOf[tenantID]
		if adminID == 0 {
			// 无可投递的管理员：留运维日志（平台应当知道的事），不计入投递尝试。
			s.log.Warnf(ctx, "quota watermark: tenant %d [%s] over watermark in %d dimension(s) but has no admin user, no notification sent",
				tenantID, nameOf[tenantID], len(tenantHits))
			continue
		}
		attempted++
		admin, uerr := s.entClient.Client().User.Query().
			Where(user.IDEQ(adminID), user.DeletedAtIsNil()).
			Only(ctx)
		if uerr != nil || admin == nil {
			s.log.Errorf(ctx, "quota watermark: query admin user %d of tenant %d failed: %v", adminID, tenantID, uerr)
			failed++
			continue
		}
		locale := mailtext.LocaleZhCN
		if admin.Locale != nil {
			if l, ok := mailtext.LocaleOfTag(*admin.Locale); ok {
				locale = l
			}
		}
		title := watermarkTitle(locale, nameOf[tenantID])
		content := watermarkBody(locale, nameOf[tenantID], tenantHits)

		// 订阅扇出（QUOTA_EXCEEDED，租户级定向）：把同一份双语清单补投给该租户
		// 自己配的邮箱/Webhook/站内信名单。放在管理员检查之前——订阅名单是独立
		// 通道，没设管理员的租户也可能配了名单；扇出失败只记日志，不影响站内信。
		if s.subscribers != nil {
			s.subscribers.DispatchToSubscribersForTenant(ctx, tenantID, notificationV1.EventType_QUOTA_EXCEEDED, title, content, tenantID)
		}

		if derr := s.deliverOne(ctx, adminID, title, content); derr != nil {
			s.log.Errorf(ctx, "quota watermark: deliver to admin %d of tenant %d failed: %v", adminID, tenantID, derr)
			failed++
		}
	}
	if attempted > 0 && failed == attempted {
		return fmt.Errorf("quota watermark: all %d tenant notifications failed", failed)
	}
	s.log.Infof(ctx, "quota watermark: %d/%d tenants over watermark, %d delivered", len(grouped), len(grouped), attempted-failed)

	// 到期提醒（PLAN_EXPIRING，租户级定向）：同一趟每日任务顺带检查套餐窗口，
	// 不另起任务。频率上限 = 扫描频率（每日至多一份/租户，无"已通知"状态，
	// 与水位告警同一哲学）——已到期未处置的 READONLY 租户每日催办一次直到续费。
	s.notifyPlanExpiringSubscribers(ctx, now)
	return nil
}

// deliverOne 建一条站内信行并向单个收件人投递收件行（审计日报 deliverMessage 的
// 单收件人形态）。静音时段由 sendNotification 内核处理（只抑制实时推送，收件行
// 照落）。
func (s *PlanQuotaWatermarkService) deliverOne(ctx context.Context, recipientUserID int64, title, content string) error {
	now := time.Now()
	msg, err := s.internalMsgRepo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:     &title,
			Content:   trans.Ptr(content),
			Status:    trans.Ptr(internalMessageV1.InternalMessage_PUBLISHED),
			Type:      trans.Ptr(internalMessageV1.InternalMessage_NOTIFICATION),
			CreatedBy: trans.Ptr(int64(0)),
			CreatedAt: timeutil.TimeToTimestamppb(&now),
		},
	})
	if err != nil {
		return err
	}
	return s.internalMessages.sendNotification(ctx, msg.GetId(), recipientUserID, 0, &now, title, content)
}

// ---- 水位告警文案（站内信，按租户管理员偏好语言渲染） ----
//
// 与 ai_digest_service.go 的日报文案同一条链：站内信不是事务性邮件，文案不进
// pkg/mailtext；语言标签归一复用 mailtext.Locale/LocaleOfTag，文案表留在本
// 服务内、是其唯一出口，未设置或未识别回落中文。配额类型名不做翻译
// （USER_LIMIT 等技术名与用量页 / 闸门报错口径一致）。
type watermarkCopy struct {
	title      string // %s=租户名
	tenantLine string // %s=租户名
	quotaHead  string // %d=水位百分比
	quotaLine  string // %s=类型名 %d=已用 %d=上限 %d=百分比
	footer     string
}

var watermarkTables = map[mailtext.Locale]watermarkCopy{
	mailtext.LocaleZhCN: {
		title:      "套餐配额水位告警（%s）",
		tenantLine: "租户：%s\n",
		quotaHead:  "以下配额的用量已达到 %d%% 水位：\n",
		quotaLine:  "  - %s：已用 %d / 上限 %d（%d%%）\n",
		footer:     "请尽快检查用量并与平台管理员联系调整套餐配额；用量到达上限后，相关操作将被拒绝。\n",
	},
	mailtext.LocaleEnUS: {
		title:      "Plan Quota Watermark Alert (%s)",
		tenantLine: "Tenant: %s\n",
		quotaHead:  "The usage of the following quotas has reached the %d%% watermark:\n",
		quotaLine:  "  - %s: used %d / limit %d (%d%%)\n",
		footer:     "Please review your usage soon and contact the platform administrator to adjust the plan quotas; once a limit is reached, the related operations will be rejected.\n",
	},
}

func watermarkCopyOf(locale mailtext.Locale) watermarkCopy {
	if cp, ok := watermarkTables[locale]; ok {
		return cp
	}
	return watermarkTables[mailtext.LocaleZhCN]
}

func watermarkTitle(locale mailtext.Locale, tenantName string) string {
	return fmt.Sprintf(watermarkCopyOf(locale).title, tenantName)
}

func watermarkBody(locale mailtext.Locale, tenantName string, hits []data.QuotaWatermarkHit) string {
	cp := watermarkCopyOf(locale)
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(cp.tenantLine, tenantName))
	sb.WriteString(fmt.Sprintf(cp.quotaHead, int(math.Round(data.QuotaWatermarkThreshold*100))))
	for _, h := range hits {
		sb.WriteString(fmt.Sprintf(cp.quotaLine, h.QuotaType, h.Used, h.Limit, h.RatioPct))
	}
	sb.WriteString(cp.footer)
	return sb.String()
}

// notifyPlanExpiringSubscribers 扫 status==ON 且 expired_at 在窗口内（已到期
// 未处置，或距到期不足 7 天）的租户，按其管理员偏好语言渲染到期提醒并定向扇出
// 给该租户的订阅名单。与配额水位扇出同一条缝；单租户失败只记日志不中断（下一轮
// 扫描自然重试）。未设管理员的租户按中文兜底渲染——名单文案总得有语言，中文是
// 框架默认语言（watermark 对无管理员的租户整条跳过站内信，这里扇出不依赖管理员
// 存在，只是借其偏好定语言）。
func (s *PlanQuotaWatermarkService) notifyPlanExpiringSubscribers(ctx context.Context, now time.Time) {
	if s.subscribers == nil {
		return
	}

	// 过久的历史到期不催（>30 天未处置多半是弃租户，别再骚扰它的名单）。
	windowStart := now.Add(-30 * 24 * time.Hour)
	windowEnd := now.Add(7 * 24 * time.Hour)

	tenants, err := s.entClient.Client().Tenant.Query().
		Where(
			tenant.StatusEQ(tenant.StatusOn),
			tenant.ExpiredAtNotNil(),
			tenant.ExpiredAtGTE(windowStart),
			tenant.ExpiredAtLTE(windowEnd),
		).
		All(ctx)
	if err != nil {
		s.log.Errorf(ctx, "plan expiry: query tenants in expiry window failed: %v", err)
		return
	}
	if len(tenants) == 0 {
		s.log.Infof(ctx, "plan expiry: no tenant inside the expiry window")
		return
	}

	for _, t := range tenants {
		locale := mailtext.LocaleZhCN
		if t.AdminUserID != nil && *t.AdminUserID != 0 {
			admin, aerr := s.entClient.Client().User.Query().
				Where(user.IDEQ(*t.AdminUserID), user.DeletedAtIsNil()).
				Only(ctx)
			if aerr == nil && admin != nil && admin.Locale != nil {
				if l, ok := mailtext.LocaleOfTag(*admin.Locale); ok {
					locale = l
				}
			}
		}
		if t.ExpiredAt == nil {
			continue
		}
		tenantName := ""
		if t.Name != nil {
			tenantName = *t.Name
		}
		title, content := planExpiryText(locale, tenantName, *t.ExpiredAt, now)
		s.subscribers.DispatchToSubscribersForTenant(ctx, t.ID, notificationV1.EventType_PLAN_EXPIRING, title, content, t.ID)
	}
	s.log.Infof(ctx, "plan expiry: %d tenant(s) inside the expiry window, subscribers fanned out", len(tenants))
}

// ---- 到期提醒文案（与水位告警同款形态：表留本服务、未识别回落中文） ----
//
// 已到期与即将到期是两段话术：前者催续费（处置已在路上），后者提醒提前安排。
type planExpiryCopy struct {
	title        string // %s=租户名
	expiredLine  string // 已到期：%s=租户名 %s=到期日 %d=已过天数
	expiringLine string // 即将到期：%s=租户名 %s=到期日 %d=剩余天数
	footer       string
}

var planExpiryTables = map[mailtext.Locale]planExpiryCopy{
	mailtext.LocaleZhCN: {
		title:        "套餐到期提醒（%s）",
		expiredLine:  "租户：%s\n套餐已于 %s 到期（已过期 %d 天），平台将按套餐策略执行只读/停用处置，相关业务功能可能陆续不可用。\n",
		expiringLine: "租户：%s\n套餐将于 %s 到期（剩余 %d 天），到期后平台将按套餐策略执行只读/停用处置，请提前安排续费。\n",
		footer:       "本提醒来自订阅配置，可在「通知订阅」页调整渠道或停用。\n",
	},
	mailtext.LocaleEnUS: {
		title:        "Plan Expiry Reminder (%s)",
		expiredLine:  "Tenant: %s\nThe plan expired on %s (%d days ago); the platform will enforce read-only or blocking policies per the plan settings, and related features may become unavailable.\n",
		expiringLine: "Tenant: %s\nThe plan will expire on %s (%d days left); once it expires the platform will enforce read-only or blocking policies per the plan settings. Please arrange the renewal in advance.\n",
		footer:       "This reminder comes from your subscription settings; adjust or disable the channels on the Notification Subscriptions page.\n",
	},
}
func planExpiryCopyOf(locale mailtext.Locale) planExpiryCopy {
	if cp, ok := planExpiryTables[locale]; ok {
		return cp
	}
	return planExpiryTables[mailtext.LocaleZhCN]
}

// planExpiryText 渲染到期提醒：days>0 = 已过期天数，<0 = 剩余天数（当日到期算 0，按即将到期话术）。
func planExpiryText(locale mailtext.Locale, tenantName string, expiredAt time.Time, now time.Time) (string, string) {
	cp := planExpiryCopyOf(locale)
	date := expiredAt.In(time.Local).Format("2006-01-02")
	days := int(now.Sub(expiredAt).Hours() / 24)
	title := fmt.Sprintf(cp.title, tenantName)
	var sb strings.Builder
	if days > 0 {
		sb.WriteString(fmt.Sprintf(cp.expiredLine, tenantName, date, days))
	} else {
		sb.WriteString(fmt.Sprintf(cp.expiringLine, tenantName, date, -days))
	}
	sb.WriteString(cp.footer)
	return title, sb.String()
}
