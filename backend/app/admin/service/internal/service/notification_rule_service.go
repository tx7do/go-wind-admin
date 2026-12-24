package service

import (
	"context"
	"strings"

	"github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"

	"github.com/tx7do/go-crud/viewer"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/pkg/constants"
	"go-wind-admin/pkg/mailtext"
	"go-wind-admin/pkg/middleware/auth"
)

// NotificationRuleService 通知路由规则管理（订阅已并入路由规则）。
//
// 这张表是投递域的唯一配置点：每条规则 = 事件 + 渠道 + 渠道参数 + 订阅者。
// 两种角色按 tenant_id 区分：
//   - 平台路由规则（tenant_id=0）：内置事件的渠道映射（找回密码验证码等），
//     平台管理员管理；
//   - 租户订阅规则（tenant_id>0）：租户管理员为订阅类事件（告警/配额/审批
//     完成等）建的通知规则，带受众与 webhook/短信参数。
//
// 本服务只管增删改查与测试投递，不参与投递决策：扇出与路由解析读同一张表。
type NotificationRuleService struct {
	adminV1.NotificationRuleServiceHTTPServer

	log      *bLogger.Helper
	repo     *data.NotificationRuleRepo
	channel  *data.NotificationChannelRepo
	notifier Notifier
}

func NewNotificationRuleService(
	ctx *bootstrap.Context,
	repo *data.NotificationRuleRepo,
	channelRepo *data.NotificationChannelRepo,
	notifier Notifier,
) *NotificationRuleService {
	svc := &NotificationRuleService{
		log:      ctx.NewLoggerHelper("notification-rule/service/admin-service"),
		repo:     repo,
		channel:  channelRepo,
		notifier: notifier,
	}

	svc.init()

	return svc
}

// init 空表播种默认路由（同 DefaultMenus 的 count==0 守卫）。
//
// 为什么不是"按键缺一补一"（config_service 的 SeedDefaults 形态）：规则行是可删的实体，
// 管理员删掉 INTERNAL_MESSAGE 一行是"这个事件不再通知"的决定，每次启动补回来就等于禁用无效。
// 代价必须写清楚：**新增一个事件类型时，已部署实例不会自动多出这一行**，
// 该事件的投递会立刻拿到"no enabled channel routing rule for event type X"这句报错
// （缝在这里不静默丢弃），修法是在规则页手工新增一行 —— 这与菜单新增要靠「菜单同步」同理。
func (s *NotificationRuleService) init() {
	ctx := viewer.WithSystemContext(context.Background())

	count, err := s.repo.Count(ctx)
	if err != nil {
		s.log.Errorf(ctx, "count notification rules failed, skip seeding: %s", err.Error())
		return
	}
	if count > 0 {
		return
	}

	for _, rule := range constants.DefaultNotificationRules {
		if _, err = s.repo.Create(ctx, rule, 0); err != nil {
			s.log.Errorf(ctx, "seed notification rule [%s] failed: %s", rule.GetEventType().String(), err.Error())
		}
	}
}

// ruleScopeFor 当前操作者的规则可见域：租户管理员只见自己租户的订阅规则，
// 平台管理员见平台路由规则（tenant=0）与全部租户规则（repo 按谓词收口）。
func ruleScopeFor(ctx context.Context) (tenantID int64, isPlatform bool, err error) {
	operator, oerr := auth.FromContext(ctx)
	if oerr != nil {
		return 0, false, oerr
	}
	if operator.GetIsPlatformAdmin() {
		return 0, true, nil
	}
	return operator.GetTenantId(), false, nil
}

// validateRuleAudience 受众与参数按渠道各归各位：INTERNAL→userIds、EMAIL→emails、
// SMS→phones（+模板ID）、WEBHOOK→webhookUrl（其余 webhook 三项可留空走默认）。
func validateRuleAudience(rule *notificationV1.NotificationRule) error {
	switch rule.GetChannel() {
	case notificationV1.Channel_INTERNAL:
		if len(rule.GetUserIds()) == 0 {
			return adminV1.ErrorBadRequest("INTERNAL rule requires at least one subscriber (userIds)")
		}
	case notificationV1.Channel_EMAIL:
		if len(rule.GetEmails()) == 0 {
			return adminV1.ErrorBadRequest("EMAIL rule requires at least one subscriber (emails)")
		}
	case notificationV1.Channel_SMS:
		if len(rule.GetPhones()) == 0 {
			return adminV1.ErrorBadRequest("SMS rule requires at least one subscriber (phones)")
		}
		if rule.GetSmsTemplateCode() == "" {
			return adminV1.ErrorBadRequest("SMS rule requires sms_template_code (provider-side approved template, per rule)")
		}
		// channel_id 可空：账号/签名是渠道行的事，模板已跟着规则走；不钉渠道时
		// 发送器取第一条启用的 SMS 渠道。只有真的没有任何启用渠道才会在投递时拦下。
	case notificationV1.Channel_WEBHOOK:
		// 参数全在规则行，连渠道行都不用——WEBHOOK 规则自成一条出站通道。
		if rule.GetWebhookUrl() == "" {
			return adminV1.ErrorBadRequest("WEBHOOK rule requires webhook_url")
		}
	}
	return nil
}

func (s *NotificationRuleService) ensureRuleOwned(ctx context.Context, rule *notificationV1.NotificationRule) error {
	tenantID, isPlatform, err := ruleScopeFor(ctx)
	if err != nil {
		return err
	}
	if isPlatform {
		return nil
	}
	if rule.GetTenantId() == 0 || rule.GetTenantId() != tenantID {
		return adminV1.ErrorForbidden("notification rule does not belong to current tenant")
	}
	return nil
}

func (s *NotificationRuleService) ListNotificationRule(ctx context.Context, req *paginationV1.PagingRequest) (*notificationV1.ListNotificationRuleResponse, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification rules"); err != nil {
		return nil, err
	}

	tenantID, _, err := ruleScopeFor(ctx)
	if err != nil {
		return nil, err
	}

	return s.repo.List(ctx, req, tenantID)
}

func (s *NotificationRuleService) GetNotificationRule(ctx context.Context, req *notificationV1.GetNotificationRuleRequest) (*notificationV1.NotificationRule, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification rules"); err != nil {
		return nil, err
	}

	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	dto, err := s.repo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	if err := s.ensureRuleOwned(ctx, dto); err != nil {
		return nil, err
	}

	return dto, nil
}

func (s *NotificationRuleService) CreateNotificationRule(ctx context.Context, req *notificationV1.CreateNotificationRuleRequest) (*notificationV1.NotificationRule, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification rules"); err != nil {
		return nil, err
	}

	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	tenantID, isPlatform, err := ruleScopeFor(ctx)
	if err != nil {
		return nil, err
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 租户管理员只能建订阅类事件的规则（验证码等平台内置事件不开放），
	// 且规则归属自动落操作者租户；平台管理员建平台规则（tenant=0）。
	if !isPlatform {
		if !isSubscribableEventForRule(req.Data.GetEventType()) {
			return nil, adminV1.ErrorBadRequest("event type %s is not subscribable for tenant rules", req.Data.GetEventType().String())
		}
		req.Data.TenantId = trans.Ptr(tenantID)
	} else {
		req.Data.TenantId = trans.Ptr(int64(0))
	}

	if err := validateRuleAudience(req.Data); err != nil {
		return nil, err
	}

	id, err := s.repo.Create(ctx, req.Data, operator.UserId)
	if err != nil {
		return nil, err
	}

	return s.repo.Get(ctx, id)
}

func (s *NotificationRuleService) UpdateNotificationRule(ctx context.Context, req *notificationV1.UpdateNotificationRuleRequest) (*emptypb.Empty, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification rules"); err != nil {
		return nil, err
	}

	if req == nil || req.Data == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	existing, err := s.repo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := s.ensureRuleOwned(ctx, existing); err != nil {
		return nil, err
	}

	tenantID, isPlatform, err := ruleScopeFor(ctx)
	if err != nil {
		return nil, err
	}
	if !isPlatform {
		if req.Data.EventType != nil && !isSubscribableEventForRule(req.Data.GetEventType()) {
			return nil, adminV1.ErrorBadRequest("event type %s is not subscribable for tenant rules", req.Data.GetEventType().String())
		}
		req.Data.TenantId = trans.Ptr(tenantID)
	}

	// 按 update_mask 合并到现有记录副本后再做受众校验，避免局部更新误拒或清空受众绕过。
	merged := &notificationV1.NotificationRule{
		Channel:         existing.Channel,
		UserIds:         existing.UserIds,
		Emails:          existing.Emails,
		Phones:          existing.Phones,
		SmsTemplateCode: existing.SmsTemplateCode,
		WebhookUrl:      existing.WebhookUrl,
	}
	mask := req.GetUpdateMask()
	if mask == nil || len(mask.GetPaths()) == 0 || hasMaskPath(mask, "channel") {
		if req.Data.Channel != nil {
			merged.Channel = req.Data.Channel
		}
	}
	if mask == nil || len(mask.GetPaths()) == 0 || hasMaskPath(mask, "user_ids", "userIds") {
		merged.UserIds = req.Data.UserIds
	}
	if mask == nil || len(mask.GetPaths()) == 0 || hasMaskPath(mask, "emails") {
		merged.Emails = req.Data.Emails
	}
	if mask == nil || len(mask.GetPaths()) == 0 || hasMaskPath(mask, "phones") {
		merged.Phones = req.Data.Phones
	}
	if mask == nil || len(mask.GetPaths()) == 0 || hasMaskPath(mask, "sms_template_code", "smsTemplateCode") {
		merged.SmsTemplateCode = req.Data.SmsTemplateCode
	}
	if mask == nil || len(mask.GetPaths()) == 0 || hasMaskPath(mask, "webhook_url", "webhookUrl") {
		merged.WebhookUrl = req.Data.WebhookUrl
	}
	if err := validateRuleAudience(merged); err != nil {
		return nil, err
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err = s.repo.Update(ctx, req, operator.UserId); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *NotificationRuleService) DeleteNotificationRule(ctx context.Context, req *notificationV1.DeleteNotificationRuleRequest) (*emptypb.Empty, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification rules"); err != nil {
		return nil, err
	}

	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	existing, err := s.repo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := s.ensureRuleOwned(ctx, existing); err != nil {
		return nil, err
	}

	if err := s.repo.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// TestDispatchNotification 按这条规则当场走一遍完整投递链：路由、渠道选择、脱敏、台账全部照旧。
//
// 刻意不"顺手把异步改成同步来测"：管理员要知道的是真投递会发生什么，改掉派发方式测的就不是
// 这条规则了。异步规则因此回 SENDING + 台账 ID，结论去台账页按那个 ID 看；
// 想当场拿到 SMTP 报错原文，用的是渠道配置页的「测试邮件」（CHANNEL_TEST_EMAIL 一条同步规则）。
//
// 失败时以 4xx 把原始错误回出去、不返回响应体（与 SendTestEmail 一致）：这个按钮唯一有用的
// 输出就是"为什么没发出去"，把它塞进日志换一句"操作失败"等于没做这个功能。
func (s *NotificationRuleService) TestDispatchNotification(ctx context.Context, req *notificationV1.TestDispatchNotificationRequest) (*notificationV1.TestDispatchNotificationResponse, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification rules"); err != nil {
		return nil, err
	}

	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	rule, err := s.repo.GetForDispatch(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := s.ensureRuleOwned(ctx, rule); err != nil {
		return nil, err
	}

	// 投递内部视图：密钥是落库态密文，测试投递要和真实扇出一样用明文签名。
	if raw := rule.GetWebhookSecret(); raw != "" {
		secret, decErr := crypto.DecryptIfNeeded(raw)
		if decErr != nil {
			return nil, adminV1.ErrorInternalServerError("decrypt webhook secret of rule [%d] failed", rule.GetId())
		}
		rule.WebhookSecret = trans.Ptr(secret)
	}

	eventType := rule.GetEventType()
	if ch := rule.GetChannel(); ch == notificationV1.Channel_INTERNAL {
		return nil, adminV1.ErrorBadRequest(
			"rule [%d] routes to %s: internal messages need a real message body, send one from the internal-message page instead",
			rule.GetId(), ch.String())
	}

	target, channelID, err := s.testDispatchTarget(ctx, rule, req.GetTarget())
	if err != nil {
		return nil, err
	}

	title, content := mailtext.RuleTestNotification(ctx, rule.GetId(), eventType.String())
	if req.GetTitle() != "" {
		title = req.GetTitle()
	}
	if req.GetContent() != "" {
		content = req.GetContent()
	}

	resp, err := s.notifier.SendDirect(ctx, &notificationV1.SendDirectNotificationRequest{
		EventType: eventType,
		Channel:   trans.Ptr(rule.GetChannel()),
		ChannelId: channelID,
		Target:    target,
		Title:     title,
		Content:   content,

		// 参数跟着规则走：webhook 四参数与短信模板 ID 原样带上，测试投递与真实扇出
		// 打的是同一条规则参数（否则测试通过、上线照旧发不出去）。
		WebhookUrl:             rule.WebhookUrl,
		WebhookSecret:          rule.WebhookSecret,
		WebhookSignStyle:       rule.WebhookSignStyle,
		WebhookPayloadTemplate: rule.WebhookPayloadTemplate,
		SmsTemplateCode:        rule.SmsTemplateCode,

		OperatorUserId: trans.Ptr(operator.UserId),
	})
	if err != nil {
		s.log.Errorf(ctx, "test dispatch of rule [%d] (%s → %s) to [%s] failed: %v",
			rule.GetId(), eventType.String(), rule.GetChannel().String(), target, err)

		return nil, adminV1.ErrorBadRequest("%s", err.Error())
	}

	s.log.Infof(ctx, "test dispatch of rule [%d] by operator [%d]: delivery [%d] %s",
		rule.GetId(), operator.UserId, resp.GetDeliveryId(), resp.GetStatus().String())

	return &notificationV1.TestDispatchNotificationResponse{
		DeliveryId: resp.GetDeliveryId(),
		Status:     resp.GetStatus(),
	}, nil
}

// testDispatchTarget 定出这次测试投递的目标地址，以及该钉住哪一条渠道配置。
//
// WEBHOOK 规则：参数跟着规则走——默认目标就是规则行登记的 webhook_url，
// channel_id 不钉（发送器直接用规则参数，不再按渠道行取账号）。
// 管理员填了 target 就用它（这是"我要发到这个地址"的显式决定）。
// EMAIL 没有可兜的收件地址，留空即报错。
func (s *NotificationRuleService) testDispatchTarget(ctx context.Context, rule *notificationV1.NotificationRule, requested string) (string, *int64, error) {
	if target := strings.TrimSpace(requested); target != "" {
		return target, nil, nil
	}

	if rule.GetChannel() == notificationV1.Channel_WEBHOOK {
		if rule.GetWebhookUrl() == "" {
			return "", nil, adminV1.ErrorBadRequest("rule [%d] has no webhook_url configured", rule.GetId())
		}
		return rule.GetWebhookUrl(), nil, nil
	}

	if rule.GetChannel() == notificationV1.Channel_SMS {
		// 没填号码就拿第一个订阅者的手机号试：短信模板/签名/密钥全链路都能被这一次跑穿，
		// 又不会往陌生号码发验证码。
		if phones := rule.GetPhones(); len(phones) > 0 {
			return phones[0], nil, nil
		}
	}

	return "", nil, adminV1.ErrorBadRequest("target is required for a %s channel", rule.GetChannel().String())
}

// isSubscribableEventForRule 租户可订阅的事件集（订阅类业务事件；验证码/渠道
// 测试等平台内置事件不开放给租户建规则）。
func isSubscribableEventForRule(t notificationV1.EventType) bool {
	switch t {
	case notificationV1.EventType_MONITOR_ALERT,
		notificationV1.EventType_INTERNAL_MESSAGE,
		notificationV1.EventType_PLAN_EXPIRING,
		notificationV1.EventType_QUOTA_EXCEEDED,
		notificationV1.EventType_APPROVAL_FINISHED:
		return true
	}
	return false
}
