package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	notificationChannelV1 "go-wind-admin/api/gen/go/notification_channel/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/pkg/middleware/auth"
)

// subscribableEventTypes 事件白名单：订阅页能配哪些业务事件。
//
// 白名单是产品决定不是技术限制——订阅表/扇出链路本身对 event_type 通用，接一个新事件
// 只需：生产方在事件发生处调一次 DispatchToSubscribers + 这里加一行 + 三端下拉各加一项。
// PASSWORD_RESET_CODE 等事务性事件的受众由定义固定（当事人自己），永远不该进这个名单。
// INTERNAL_MESSAGE 的扇出点在平台级广播（executeBroadcast，租户级广播不触发），
// 且只允许 EMAIL/WEBHOOK 渠道（见 validateSubscription 的广播覆盖说明）。
var subscribableEventTypes = map[notificationV1.EventType]bool{
	notificationV1.EventType_MONITOR_ALERT:    true,
	notificationV1.EventType_INTERNAL_MESSAGE: true,
	notificationV1.EventType_PLAN_EXPIRING:    true,
	notificationV1.EventType_QUOTA_EXCEEDED:   true,
}

// tenantScopedEventTypes 租户级事件：扇出定向只发当事租户自己的名单（不再向
// 全租户广播——租户 5 的套餐到期不该进租户 6 的钉钉群），且平台自身（tenant 0，
// 没有套餐与配额）不能订阅。触发点在水位扫描任务（plan_billing.md §7.3）。
var tenantScopedEventTypes = map[notificationV1.EventType]bool{
	notificationV1.EventType_PLAN_EXPIRING:  true,
	notificationV1.EventType_QUOTA_EXCEEDED: true,
}

// NotificationSubscriptionService 通知订阅管理（租户级自服数据）。
//
// 与渠道/规则/模板三个平台级管理服务的口径差异：这里的守卫是 requireTenantOrPlatformAdmin
// ——租户管理员管本租户的名单（库层租户谓词自动隔离），平台管理员（平台视图 tid==0）
// 按库层既有语义全量放行、有全景。本服务不参与投递决策：事件发生时的扇出在
// NotificationService.DispatchToSubscribers，这里只管名单的增删改查与一次测试投递
// （复用同一条扇出链）。
type NotificationSubscriptionService struct {
	adminV1.NotificationSubscriptionServiceHTTPServer

	log    *bLogger.Helper
	repo   *data.NotificationSubscriptionRepo
	channel *data.NotificationChannelRepo
	dispatch *NotificationService
}

func NewNotificationSubscriptionService(
	ctx *bootstrap.Context,
	repo *data.NotificationSubscriptionRepo,
	channelRepo *data.NotificationChannelRepo,
	dispatch *NotificationService,
) *NotificationSubscriptionService {
	return &NotificationSubscriptionService{
		log:      ctx.NewLoggerHelper("notification-subscription/service/admin-service"),
		repo:     repo,
		channel:  channelRepo,
		dispatch: dispatch,
	}
}

func (s *NotificationSubscriptionService) ListNotificationSubscription(ctx context.Context, req *paginationV1.PagingRequest) (*notificationV1.ListNotificationSubscriptionResponse, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification subscriptions"); err != nil {
		return nil, err
	}

	return s.repo.List(ctx, req)
}

func (s *NotificationSubscriptionService) GetNotificationSubscription(ctx context.Context, req *notificationV1.GetNotificationSubscriptionRequest) (*notificationV1.NotificationSubscription, error) {
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification subscriptions"); err != nil {
		return nil, err
	}

	return s.repo.Get(ctx, req.GetId())
}

func (s *NotificationSubscriptionService) CreateNotificationSubscription(ctx context.Context, req *notificationV1.CreateNotificationSubscriptionRequest) (*notificationV1.NotificationSubscription, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification subscriptions"); err != nil {
		return nil, err
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err := validateSubscription(req.Data); err != nil {
		return nil, err
	}
	if err := s.validateWebhookChannel(ctx, operator, req.Data); err != nil {
		return nil, err
	}

	if err = s.validateTenantScopedEvent(operator, req.Data); err != nil {
		return nil, err
	}

	id, err := s.repo.Create(ctx, req.Data, operator.UserId)
	if err != nil {
		return nil, err
	}

	return s.repo.Get(ctx, id)
}

func (s *NotificationSubscriptionService) UpdateNotificationSubscription(ctx context.Context, req *notificationV1.UpdateNotificationSubscriptionRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification subscriptions"); err != nil {
		return nil, err
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err := validateSubscription(req.Data); err != nil {
		return nil, err
	}
	if err := s.validateWebhookChannel(ctx, operator, req.Data); err != nil {
		return nil, err
	}

	if err = s.validateTenantScopedEvent(operator, req.Data); err != nil {
		return nil, err
	}

	if err = s.repo.Update(ctx, req, operator.UserId); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *NotificationSubscriptionService) DeleteNotificationSubscription(ctx context.Context, req *notificationV1.DeleteNotificationSubscriptionRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification subscriptions"); err != nil {
		return nil, err
	}

	if err := s.repo.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// TestDispatchNotificationSubscription 按这条订阅的受众当场走一遍扇出链（逐收件人落台账）。
//
// 与规则页测试投递同一句设计：管理员要知道的是真投递会发生什么，所以走的是与真实事件
// 完全相同的代码路径（DispatchSubscription），不做"测试模式"的特殊分支。收件人没配齐
// （如 WEBHOOK 渠道行已停用）当场以 4xx 报原始错误，不把失败塞进日志换一句"操作失败"。
func (s *NotificationSubscriptionService) TestDispatchNotificationSubscription(ctx context.Context, req *notificationV1.TestDispatchSubscriptionRequest) (*notificationV1.TestDispatchSubscriptionResponse, error) {
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	if err := requireTenantOrPlatformAdmin(ctx, s.log, "notification subscriptions"); err != nil {
		return nil, err
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	sub, err := s.repo.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err = validateSubscription(sub); err != nil {
		return nil, err
	}

	title, content := req.GetTitle(), req.GetContent()
	if title == "" {
		title = "[TEST] " + sub.GetEventType().String() + " subscription test"
	}
	if content == "" {
		content = fmt.Sprintf("This is a test dispatch of your %s notification subscription (id %d). If you received it, the subscription works.",
			sub.GetEventType().String(), sub.GetId())
	}

	deliveryIDs, err := s.dispatch.DispatchSubscription(ctx, sub, title, content, sub.GetId(), operator.UserId)
	if err != nil {
		s.log.Errorf(ctx, "test dispatch of subscription [%d] failed: %v", sub.GetId(), err)
		return nil, adminV1.ErrorBadRequest("%s", err.Error())
	}

	s.log.Infof(ctx, "test dispatch of subscription [%d] dispatched to [%d] recipients", sub.GetId(), len(deliveryIDs))

	return &notificationV1.TestDispatchSubscriptionResponse{DeliveryIds: deliveryIDs}, nil
}

// validateSubscription 白名单 + 渠道↔受众列匹配校验。
//
// 三档受众各占一列、一行只允许一种真相源（schema 注释同款口径）：INTERNAL 必须带
// user_ids、EMAIL 必须带 emails、WEBHOOK 必须钉 channel_id。配错就拒绝创建，
// 不做静默纠正——静默的空受众会让管理员以为配好了，真出事时一条通知都没发出去。
func validateSubscription(sub *notificationV1.NotificationSubscription) error {
	if !subscribableEventTypes[sub.GetEventType()] {
		return adminV1.ErrorBadRequest("event type %s is not subscribable", sub.GetEventType().String())
	}

	// 广播事件的默认投递已经把站内信发给了全部用户：INTERNAL 渠道的订阅行只会
	// 造成逐人重复投递（fan-out 的语义是"补充"，不是"重放"），保存当场拒绝——
	// 广播的转发增量只存在于 EMAIL / WEBHOOK。
	if sub.GetEventType() == notificationV1.EventType_INTERNAL_MESSAGE && sub.GetChannel() == notificationV1.Channel_INTERNAL {
		return adminV1.ErrorBadRequest(
			"the broadcast already reaches every in-app recipient: subscribe to INTERNAL_MESSAGE via the EMAIL or WEBHOOK channel instead")
	}

	switch sub.GetChannel() {
	case notificationV1.Channel_INTERNAL:
		if len(sub.GetUserIds()) == 0 {
			return adminV1.ErrorBadRequest("user_ids is required for the INTERNAL channel")
		}
	case notificationV1.Channel_EMAIL:
		if len(sub.GetEmails()) == 0 {
			return adminV1.ErrorBadRequest("emails is required for the EMAIL channel")
		}
		for _, mail := range sub.GetEmails() {
			if addr := strings.TrimSpace(mail); addr == "" || !strings.Contains(addr, "@") || strings.ContainsAny(addr, " \t") {
				return adminV1.ErrorBadRequest("invalid email address [%s]", mail)
			}
		}
	case notificationV1.Channel_WEBHOOK:
		if sub.GetChannelId() == 0 {
			return adminV1.ErrorBadRequest("channel_id is required for the WEBHOOK channel")
		}
	default:
		return adminV1.ErrorBadRequest("channel %s is not supported for subscriptions", sub.GetChannel().String())
	}

	return nil
}

// validateTenantScopedEvent 租户级事件 × 平台自身的组合拒绝：tenant 0 没有套餐
// 与配额，PLAN_EXPIRING / QUOTA_EXCEEDED 对它永远不发生——建了就是一行永远
// 沉默的名单，保存当场拒绝（租户管理员建自己租户的不受影响，租户谓词落自己的行）。
func (s *NotificationSubscriptionService) validateTenantScopedEvent(operator *authenticationV1.UserTokenPayload, sub *notificationV1.NotificationSubscription) error {
	if operator.GetTenantId() == 0 && tenantScopedEventTypes[sub.GetEventType()] {
		return adminV1.ErrorBadRequest(
			"event type %s is tenant-scoped: the platform itself (tenant 0) has no plan or quota, so it can never occur for tenant 0",
			sub.GetEventType().String())
	}
	return nil
}

// validateWebhookChannel WEBHOOK 行的渠道引用核身：渠道必须存在、类型必须是 WEBHOOK。
// 启用状态不在创建时拦（渠道可能事后停用，扇出侧按启用状态现判），但地址配置
// 的对错在保存当场就能回答，别等真出事才在台账里看见。
func (s *NotificationSubscriptionService) validateWebhookChannel(ctx context.Context, operator *authenticationV1.UserTokenPayload, sub *notificationV1.NotificationSubscription) error {
	if sub.GetChannel() != notificationV1.Channel_WEBHOOK {
		return nil
	}

	ch, err := s.channel.Get(ctx, sub.GetChannelId())
	if err != nil {
		return err
	}
	if ch.GetType() != notificationChannelV1.NotificationChannel_WEBHOOK {
		return adminV1.ErrorBadRequest("channel [%d] is a %s channel, not WEBHOOK", ch.GetId(), ch.GetType().String())
	}

	// 归属严格 own：租户订阅引用的必须是自己的渠道行（租户自配的钉钉/企微
	// URL 就落在这里）；平台管理员（tenant 0）引用平台渠道行。引用他租户或
	// 平台的行统一回 NotFound——不泄露存在性。
	if ch.GetTenantId() != operator.GetTenantId() {
		return adminV1.ErrorNotFound("notification channel not found")
	}

	return nil
}
