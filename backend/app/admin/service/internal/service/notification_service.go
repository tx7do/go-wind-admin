package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/id"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	internalMessageV1 "go-wind-admin/api/gen/go/internal_message/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"

	"github.com/tx7do/go-crud/viewer"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/channel"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/tenant"
	"go-wind-admin/app/admin/service/internal/data/ent/user"
	"go-wind-admin/pkg/mailtext"
	"go-wind-admin/pkg/opsconf"
	"go-wind-admin/pkg/task"
)

// NotificationService 通知投递：把"某个业务事件要通知某人"落成一次真实投递 + 一条台账。
//
// 与站内信（InternalMessageService）的分工：站内信是"消息本体 + 收件箱"的内容域，
// 本服务是"某事件经某渠道投递出去的结果"的投递域。站内信自己也是一种渠道
// （InternalMessageSender 注册为 Channel_INTERNAL），生产点经 Notifier 缝走这里。
type NotificationService struct {
	adminV1.NotificationServiceHTTPServer

	log          *bLogger.Helper
	deliveryRepo *data.NotificationDeliveryRepo
	ruleRepo     *data.NotificationRuleRepo
	templateRepo *data.NotificationTemplateRepo
	channelRepo  *data.NotificationChannelRepo
	channels     *channel.Registry
	entClient    *entCrud.EntClient[*ent.Client]

	// internalMessageRepo 站内信消息本体：INTERNAL 规则扇出到非消息类事件
	// （审批完成/告警/配额）时先建一条消息本体，收件行才有父消息可挂。
	internalMessageRepo *data.InternalMessageRepo

	// quotaNotifyRdb 硬限拒绝通知的冷却锚（SETNX 24h）。nil = 未接线（测试环境/
	// Redis 降级），拒绝通知整体跳过——冷却依赖 Redis，没有它就在请求路径上挂
	// goroutine 等于拒绝风暴里再放一群投递 goroutine。
	quotaNotifyRdb *redis.Client

	// quotaNotifyLocal 进程内冷却缓存（键 "租户:类型" → 上次通知的 UnixNano）：
	// 第一层防线。API_CALL 的拒绝路径在超限风暴下可能每秒上千个请求，逐请求打
	// Redis SETNX 不可接受——本地冷却没过直接返回，本地过期才去碰 Redis 定夺。
	// 多实例语义：本地过期但 SETNX 失败 = 另一实例已通知，同样回填本地，24h 内
	// 本实例不再碰 Redis。命中/回填都是一次原子 Store，无需互斥。
	quotaNotifyLocal sync.Map

	// taskEnqueuer 异步派发能力。默认 nil（asynq 未配置）＝全部事件走同步投递；
	// 配置后由 asynq_server.go 的 RegisterTaskEnqueuer 注入。
	taskEnqueuer TaskEnqueuer

	// 归档集清理（AsyncArchivedCleanup）用的连接信息，与 TaskMonitorService 同源同口径；
	// asynq 未配置时 asynqUri 为空串，清理 handler 直接 no-op（同步投递形态不会产生归档任务）。
	asynqUri string
	queue    string

	// archivedInspector 懒构造：Redis 不可达不拒启，每轮清理重试。
	archivedInspector *asynq.Inspector
}

func NewNotificationService(
	ctx *bootstrap.Context,
	deliveryRepo *data.NotificationDeliveryRepo,
	ruleRepo *data.NotificationRuleRepo,
	templateRepo *data.NotificationTemplateRepo,
	channelRepo *data.NotificationChannelRepo,
	channelRegistry *channel.Registry,
	entClient *entCrud.EntClient[*ent.Client],
	quotaNotifyRdb *redis.Client,
	internalMessageRepo *data.InternalMessageRepo,
) *NotificationService {
	var asynqUri, queue string
	if cfg := ctx.GetConfig(); cfg != nil && cfg.GetServer() != nil && cfg.GetServer().GetAsynq() != nil {
		asynqUri = cfg.GetServer().GetAsynq().GetUri()
		queue = asynqQueueName(cfg.GetServer().GetAsynq().GetQueues())
	}

	return &NotificationService{
		log:                 ctx.NewLoggerHelper("notification/service/admin-service"),
		deliveryRepo:        deliveryRepo,
		ruleRepo:            ruleRepo,
		templateRepo:        templateRepo,
		channelRepo:         channelRepo,
		channels:            channelRegistry,
		entClient:           entClient,
		quotaNotifyRdb:      quotaNotifyRdb,
		asynqUri:            asynqUri,
		queue:               queue,
		internalMessageRepo: internalMessageRepo,
	}
}

// RegisterTaskEnqueuer 注入 asynq 任务入队能力，与 InternalMessageService 同模式：
// 构造期留 nil（＝纯同步投递），装配期由 NewAsynqServer 覆盖。
func (s *NotificationService) RegisterTaskEnqueuer(enqueuer TaskEnqueuer) {
	s.taskEnqueuer = enqueuer
}

// dispatchRoute 一次投递的路由结论：走哪个渠道、要不要交给队列。
//
// 两个答案来自同一行 sys_notification_rules（见 resolveRoute），刻意不分开取：
// "渠道"与"派发方式"是同一个决定的两面，分两处查会允许它们在两次读之间漂移。
type dispatchRoute struct {
	channel notificationV1.Channel
	isAsync bool
}

// resolveRoute 决定本次投递的渠道与派发方式。
//
// 数据源是 sys_notification_rules（§3.5 的 Go 静态表已在 P2-C 整表平移进 DB）。
// 每次都查库、不在进程内缓存：这张表存在的意义就是"不发版改路由"，缓存会让改完规则后的
// 行为取决于进程何时重启；代价是一次投递多一条走 event_type 唯一索引的读，量级可忽略。
//
// 请求显式带 channel 时覆盖规则行的渠道（配置页测试投递就靠它点名某一条渠道）。
// 规则缺行/停用时是否放行这个显式渠道，判据是"这次投递的决定是否完整"：
// 点了名的渠道 + 同步投递是一个完整决定，放它过去；两者都没有则必须报错——
// 没有路由的事件不是"暂时没配好"，而是"没人决定过它该发去哪"，静默丢掉等于吞掉一条通知。
func (s *NotificationService) resolveRoute(ctx context.Context, req *notificationV1.SendDirectNotificationRequest) (*dispatchRoute, error) {
	// 规则租户化后同一事件可有多行（平台路由规则 + 各租户订阅规则）：
	// 路由解析取首条——repo 按 tenant_id 升序排，平台规则排最前，
	// 内置事件（验证码等只有平台一行）行为与旧版一致。
	rules, err := s.ruleRepo.ListEnabledByEventType(ctx, req.GetEventType())
	if err != nil {
		return nil, err
	}

	if len(rules) == 0 {
		if ch := req.GetChannel(); ch != notificationV1.Channel_CHANNEL_UNSPECIFIED {
			return &dispatchRoute{channel: ch}, nil
		}
		return nil, fmt.Errorf("no enabled channel routing rule for event type %s: configure it on the notification-rules page", req.GetEventType().String())
	}

	rule := rules[0]
	ch := req.GetChannel()
	if ch == notificationV1.Channel_CHANNEL_UNSPECIFIED {
		ch = rule.GetChannel()
	}

	return &dispatchRoute{channel: ch, isAsync: rule.GetIsAsync()}, nil
}

const (
	// notificationDispatchMaxRetry 异步派发的重试上限。
	// 短（3 次）是因为载荷带一次性验证码：重试到第 10 次时验证码早过期了，
	// 多出来的尝试只是把明文 OTP 在 Redis 里多留几轮。
	notificationDispatchMaxRetry = 3

	// notificationDispatchMaxAttempts 一次派发的总尝试次数 = 首次 + 重试额度。
	// asynq 的 MaxRetry 只数"重试"，台账的 attempts 数"尝试（含首次）"，
	// 差这一行换算写在常量里，别让 handler 拿 attempts 去比 MaxRetry。
	notificationDispatchMaxAttempts = notificationDispatchMaxRetry + 1

	// notificationDispatchTimeout 单次尝试的超时。
	// mailer 用 DialContext 拨号，故该超时能真正掐断 SMTP 握手（否则 asynq 的超时只杀任务、不杀连接）。
	notificationDispatchTimeout = 30 * time.Second
)

// SendDirect 投递一条通知并落台账。实现 Notifier 接口。
//
// 台账先落 SENDING 再投递：进程在 SMTP 握手中途被杀时，留下一条永远停在 SENDING 的行，
// 这就是"发了一半"的唯一线索（若改成发完再写，这种情况连痕迹都没有）。
//
// 规则行标为异步的事件不在这里等投递结果：入队即返回 SENDING，
// 结论由 AsyncNotificationDispatch 回写同一行台账（见 dispatchAsync 的三种出口）。
//
// 不读 auth.FromContext：找回密码等场景没有操作人（免鉴权），系统任务同理。
// 操作人由调用方显式传入 OperatorUserId，只用于台账归类。
func (s *NotificationService) SendDirect(ctx context.Context, req *notificationV1.SendDirectNotificationRequest) (*notificationV1.SendNotificationResponse, error) {
	if req == nil || req.GetTarget() == "" {
		return nil, errors.New("notification target is required")
	}

	// webhook 参数跟着规则走：请求没自带（事件生产方直发、渠道页测试）时现读该事件的
	// 首条启用 WEBHOOK 规则补全，否则直发的 WEBHOOK 通知会因为"渠道行没参数"发不出去。
	s.attachWebhookRuleParams(ctx, req)

	// 模板渲染在落台账之前：异步派发的载荷装的是渲染结果，重试不再解析模板，
	// 台账里存的 title/content（经 sender 落库）与实际发出的字节一致。
	if req.GetTemplateCode() != "" {
		if err := s.applyTemplate(ctx, req); err != nil {
			return nil, err
		}
	}

	route, err := s.resolveRoute(ctx, req)
	if err != nil {
		return nil, err
	}

	return s.sendViaRoute(ctx, req, route, 0)
}

// sendViaRoute 用给定的路由结论执行投递（台账 → 发送器 → 异步/同步）。
//
// 规则驱动的扇出（dispatchRuleToSubscriber）直接传入该规则自己的路由：同一事件
// 现在可有多条规则、各自 is_async 不同，再按"事件首条规则"反查就会用错派发方式
// （A 规则同步投递时可能被 B 规则的异步开关改道进队列）。
//
// ruleID 只进异步载荷（handler 按它回读规则参数）；同步路径忽略。
func (s *NotificationService) sendViaRoute(
	ctx context.Context,
	req *notificationV1.SendDirectNotificationRequest,
	route *dispatchRoute,
	ruleID int64,
) (*notificationV1.SendNotificationResponse, error) {
	if req.GetTitle() == "" || req.GetContent() == "" {
		return nil, errors.New("notification title and content are required")
	}

	ch := route.channel

	now := time.Now()
	delivery, err := s.deliveryRepo.Create(ctx, &notificationV1.NotificationDelivery{
		EventType:       trans.Ptr(req.GetEventType()),
		Channel:         trans.Ptr(ch),
		ChannelId:       req.ChannelId,
		RecipientUserId: req.RecipientUserId,
		RelatedId:       req.RelatedId,
		RequestId:       trans.Ptr(resolveRequestId(req)),
		Target:          trans.Ptr(maskTarget(ch, req.GetTarget())),
		Status:          trans.Ptr(notificationV1.DeliveryStatus_SENDING),
		CreatedBy:       req.OperatorUserId,
		CreatedAt:       timeutil.TimeToTimestamppb(&now),
	})
	if err != nil {
		return nil, err
	}
	deliveryId := delivery.GetId()

	sender, registered := s.channels.Sender(ch)
	if !registered {
		// 路由表指向了没有实现的渠道 = 代码 bug，不是配置问题 → FAILED。
		reason := fmt.Sprintf("channel %s is not registered", ch.String())
		recordErr := s.markResult(ctx, deliveryId, &data.DeliveryOutcome{
			Status:    notificationV1.DeliveryStatus_FAILED,
			LastError: reason,
		})
		// 这次调用本来就失败了，所以回写失败可以并进来一起报（errors.Join 保留 errors.Is 链）。
		return &notificationV1.SendNotificationResponse{
			DeliveryId: deliveryId,
			Status:     notificationV1.DeliveryStatus_FAILED,
		}, errors.Join(errors.New(reason), recordErr)
	}

	if route.isAsync {
		if resp, dispatched, dispatchErr := s.dispatchAsync(ctx, deliveryId, req, sender, ruleID); dispatched {
			return resp, dispatchErr
		}
	}

	return s.deliver(ctx, deliveryId, req, sender)
}

// attachWebhookRuleParams webhook 参数从规则行补全（参数跟着规则走）。
//
// 只在两件事同时成立时动手：渠道是 WEBHOOK、且请求没自带参数（WebhookUrl 空）。
// 后者覆盖了扇出路径（规则行已组好参数）与显式点名地址的调用方，
// 直发路径因此不必知道参数存在。
//
// 查询失败只记日志不改走：没有参数时 sender 会回落到渠道行同名列（存量兼容），
// 真发不出去也由台账写明白，比在这里把一条通知拦下来更诚实。
// 取首条启用规则的口径与 resolveRoute 一致（tenant 升序 ⇒ 平台规则优先）。
func (s *NotificationService) attachWebhookRuleParams(ctx context.Context, req *notificationV1.SendDirectNotificationRequest) {
	if req.GetWebhookUrl() != "" || req.GetChannel() != notificationV1.Channel_WEBHOOK {
		return
	}

	rules, err := s.ruleRepo.ListEnabledByEventType(ctx, req.GetEventType())
	if err != nil {
		s.log.Warnf(ctx, "resolve webhook rule params of event [%s] failed: %s", req.GetEventType().String(), err.Error())
		return
	}
	for _, rule := range rules {
		if rule.GetChannel() != notificationV1.Channel_WEBHOOK || rule.GetWebhookUrl() == "" {
			continue
		}
		req.WebhookUrl = rule.WebhookUrl
		req.WebhookSignStyle = rule.WebhookSignStyle
		req.WebhookPayloadTemplate = rule.WebhookPayloadTemplate
		// 这条查询是投递内部视图（未脱敏），密钥是落库态密文，按 DecryptIfNeeded 解出明文。
		// 解密失败只记日志：发出去的请求会缺签名（对端验签失败），台账会写下那一行，
		// 在这里把整条通知拦下来反而让"为什么没收到"多一处无从查询的断点。
		if raw := rule.GetWebhookSecret(); raw != "" {
			secret, decErr := crypto.DecryptIfNeeded(raw)
			if decErr != nil {
				s.log.Errorf(ctx, "decrypt webhook secret of rule [%d] failed, dispatch unsigned: %s", rule.GetId(), decErr.Error())
			} else {
				req.WebhookSecret = trans.Ptr(secret)
			}
		}
		return
	}
}

// ---- 订阅扇出（DispatchToSubscribers）----
//
// 语义是"默认投递之外的增量"：事件生产方先走自己的默认投递（告警规则的 target、
// 广播的全员、事务性事件的当事人），再调这里按各租户/平台的订阅名单补投。
// 无订阅行 = 什么都不发生——扇出不承担也不该承担主投递职责（fail-open，
// 与偏好层同一哲学）。设计见 docs/notification_domain_design.md「订阅」一节。

// DispatchToSubscribers 把一次事件按全部启用规则扇出（订阅已并入路由规则）。
// 任何一条规则的失败只记日志、不中断其余行：规则彼此独立，A 租户的 webhook 坏了
// 不该吞掉 B 租户的钉钉群。不返回错误——调用方（事件生产方）对扇出结论无事可做，
// 台账已留全部痕迹。无匹配规则 = 什么都不发生——扇出不承担主投递职责（fail-open）。
func (s *NotificationService) DispatchToSubscribers(ctx context.Context, eventType notificationV1.EventType, title, content string, relatedId int64) {
	rules, err := s.ruleRepo.ListEnabledByEventType(ctx, eventType)
	if err != nil {
		s.log.Errorf(ctx, "dispatch rules of event [%s] failed: %s", eventType.String(), err.Error())
		return
	}

	for _, rule := range rules {
		deliveryIDs, err := s.dispatchRuleWith(ctx, rule, 0, relatedId, 0, func(mailtext.Locale) (string, string) {
			return title, content
		})
		if err != nil {
			s.log.Errorf(ctx, "dispatch event [%s] via rule [%d] (%s → %s) failed after [%d] deliveries: %v",
				eventType.String(), rule.GetId(), rule.GetEventType().String(), rule.GetChannel().String(), len(deliveryIDs), err)
			continue
		}
		s.log.Infof(ctx, "dispatch event [%s] via rule [%d]: [%d] deliveries", eventType.String(), rule.GetId(), len(deliveryIDs))
	}
}

// DispatchToSubscribersForTenant 租户级事件的定向扇出：只发给当事租户自己的规则。
//
// 与 DispatchToSubscribers（平台级事件）的分工：PLAN_EXPIRING / QUOTA_EXCEEDED /
// APPROVAL_FINISHED 这类事件是"某个租户发生的事"，转发进别家租户的名单没有意义。
// tenantID <= 0 直接返回——平台自身没有套餐/配额，租户级事件对它不适用；
// 调用方（水位扫描任务/工作流引擎）持 SystemContext，租户谓词由 repo 显式带参。
func (s *NotificationService) DispatchToSubscribersForTenant(ctx context.Context, tenantID int64, eventType notificationV1.EventType, title, content string, relatedId int64) {
	if tenantID <= 0 {
		return
	}

	// 平台规则（tenant=0，平台管理员在规则页建的带订阅者规则）+ 当事租户规则
	// 都参与扇出：平台规则是"平台管理员替所有租户配的通知"，租户规则是租户自己配的。
	platformRules, err := s.ruleRepo.ListEnabledByEventType(ctx, eventType)
	if err != nil {
		s.log.Errorf(ctx, "dispatch platform rules of event [%s] failed: %s", eventType.String(), err.Error())
		return
	}
	tenantRules, err := s.ruleRepo.ListEnabledByEventTypeForTenant(ctx, tenantID, eventType)
	if err != nil {
		s.log.Errorf(ctx, "dispatch tenant rules of event [%s] for tenant [%d] failed: %s", eventType.String(), tenantID, err.Error())
		return
	}

	rules := append(platformRules, tenantRules...)
	for _, rule := range rules {
		// 平台规则只有带了订阅者才参与租户级扇出（纯路由行没有受众，投不出东西）
		if rule.GetTenantId() == 0 && len(rule.GetUserIds()) == 0 && len(rule.GetEmails()) == 0 && len(rule.GetPhones()) == 0 {
			continue
		}
		deliveryIDs, err := s.dispatchRuleWith(ctx, rule, tenantID, relatedId, 0, func(mailtext.Locale) (string, string) {
			return title, content
		})
		if err != nil {
			s.log.Errorf(ctx, "dispatch event [%s] for tenant [%d] via rule [%d] failed after [%d] deliveries: %v",
				eventType.String(), tenantID, rule.GetId(), len(deliveryIDs), err)
			continue
		}
		s.log.Infof(ctx, "dispatch event [%s] for tenant [%d] via rule [%d]: [%d] deliveries",
			eventType.String(), tenantID, rule.GetId(), len(deliveryIDs))
	}
}

// DispatchToSubscribersLocalized 实现 Notifier 的本地化变体。行级扇出与
// DispatchToSubscribers 完全同一条链（含失败语义），差别只在正文来源：
// render 按收件人语言逐人生成（见 dispatchRuleWith）。
func (s *NotificationService) DispatchToSubscribersLocalized(ctx context.Context, eventType notificationV1.EventType, relatedId int64, render func(mailtext.Locale) (string, string)) {
	if render == nil {
		s.log.Errorf(ctx, "localized subscriber dispatch of event [%s] skipped: renderer not wired", eventType.String())
		return
	}

	rules, err := s.ruleRepo.ListEnabledByEventType(ctx, eventType)
	if err != nil {
		s.log.Errorf(ctx, "localized dispatch rules of event [%s] failed: %s", eventType.String(), err.Error())
		return
	}

	for _, rule := range rules {
		deliveryIDs, err := s.dispatchRuleWith(ctx, rule, 0, relatedId, 0, render)
		if err != nil {
			s.log.Errorf(ctx, "localized dispatch of event [%s] via rule [%d] failed after [%d] deliveries: %v",
				eventType.String(), rule.GetId(), len(deliveryIDs), err)
			continue
		}
		s.log.Infof(ctx, "localized dispatch of event [%s] via rule [%d]: [%d] deliveries",
			eventType.String(), rule.GetId(), len(deliveryIDs))
	}
}

// dispatchRuleWith 把一条规则扇出到全部订阅者，正文由 render 按需生成：
//   - INTERNAL：逐订阅者查偏好语言后渲染（收件人是站内信用户，身份即语言锚）；
//   - EMAIL / SMS / WEBHOOK：无收件人身份，按中文（框架默认语言）渲染一份。
//
// tenantID 是事件的当事租户（0 = 平台级事件无租户语义）。INTERNAL 扇出到非
// INTERNAL_MESSAGE 事件时要在该租户下建消息本体，见 internalMessageAnchor。
//
// 失败语义与正文来源解耦：遇错即停并带已完成台账返回（同行内订阅者失败通常是
// 共享原因，逐个撞一遍只是复制错误 N 份），规则间互不影响由调用方保证。
func (s *NotificationService) dispatchRuleWith(
	ctx context.Context,
	rule *notificationV1.NotificationRule,
	tenantID, relatedId, operatorUserID int64,
	render func(mailtext.Locale) (string, string),
) ([]int64, error) {
	if render == nil {
		return nil, adminV1.ErrorBadRequest("content renderer is required")
	}
	var deliveryIDs []int64

	switch rule.GetChannel() {
	case notificationV1.Channel_INTERNAL:
		// INTERNAL sender 要求 RelatedID 是一条**存在的**站内信消息本体（收件行
		// 挂在它下面，收件箱按父消息回填标题正文）：INTERNAL_MESSAGE 事件生产方
		// 已经建好本体，其余事件（审批完成/告警/配额）由这里先建一条。
		anchorID, err := s.internalMessageAnchor(ctx, rule, tenantID, relatedId, operatorUserID, render)
		if err != nil {
			return nil, err
		}
		for _, uid := range rule.GetUserIds() {
			title, content := render(s.userLocale(ctx, uid))
			deliveryID, err := s.dispatchRuleToSubscriber(ctx, rule, strconv.FormatInt(uid, 10), trans.Ptr(uid), title, content, anchorID, operatorUserID, nil, "")
			if err != nil {
				return deliveryIDs, err
			}
			deliveryIDs = append(deliveryIDs, deliveryID)
		}

	case notificationV1.Channel_EMAIL:
		// 逐地址一条而非一封多收件人：台账按收件人留状态（谁成了谁败一眼可查），
		// maskTarget 的脱敏口径也是按单地址设计的。
		title, content := render(mailtext.LocaleZhCN)
		for _, mail := range rule.GetEmails() {
			deliveryID, err := s.dispatchRuleToSubscriber(ctx, rule, mail, nil, title, content, relatedId, operatorUserID, nil, "")
			if err != nil {
				return deliveryIDs, err
			}
			deliveryIDs = append(deliveryIDs, deliveryID)
		}

	case notificationV1.Channel_SMS:
		// 逐手机号一条：模板 ID 用规则级 sms_template_code（覆盖渠道行同名值）。
		title, content := render(mailtext.LocaleZhCN)
		for _, phone := range rule.GetPhones() {
			deliveryID, err := s.dispatchRuleToSubscriber(ctx, rule, phone, nil, title, content, relatedId, operatorUserID, nil, rule.GetSmsTemplateCode())
			if err != nil {
				return deliveryIDs, err
			}
			deliveryIDs = append(deliveryIDs, deliveryID)
		}

	case notificationV1.Channel_WEBHOOK:
		// webhook 参数跟规则走：地址/密钥/风格/模板全部来自规则行。
		// 密钥是落库态密文，按 DecryptIfNeeded 解出明文；地址缺失显式报错。
		title, content := render(mailtext.LocaleZhCN)
		secret := ""
		if raw := rule.GetWebhookSecret(); raw != "" {
			decrypted, decErr := crypto.DecryptIfNeeded(raw)
			if decErr != nil {
				return nil, adminV1.ErrorInternalServerError("decrypt webhook secret of rule [%d] failed", rule.GetId())
			}
			secret = decrypted
		}
		if rule.GetWebhookUrl() == "" {
			return nil, adminV1.ErrorBadRequest("rule [%d] has no webhook_url configured", rule.GetId())
		}
		deliveryID, err := s.dispatchRuleToSubscriber(ctx, rule, rule.GetWebhookUrl(), nil, title, content, relatedId, operatorUserID, &channel.WebhookParams{
			ID:              rule.GetId(),
			URL:             rule.GetWebhookUrl(),
			Secret:          secret,
			SignStyle:       rule.GetWebhookSignStyle(),
			PayloadTemplate: rule.GetWebhookPayloadTemplate(),
		}, "")
		if err != nil {
			return nil, err
		}
		deliveryIDs = append(deliveryIDs, deliveryID)

	default:
		return nil, adminV1.ErrorBadRequest("channel %s is not supported for rules", rule.GetChannel().String())
	}

	return deliveryIDs, nil
}

// internalMessageAnchor 定出本次站内信扇出挂靠的消息本体 ID：
//   - INTERNAL_MESSAGE 事件：relatedId 就是生产方已建好的消息本体（站内信页/工作流
//     直发），订阅者直接挂到这条消息上——旧订阅语义原样保留；
//   - 其余事件（审批完成/告警/配额）：relatedId 是业务对象（审批实例/告警规则），
//     没有消息本体。收件行必须挂在一条消息上（收件箱按父消息回填标题正文），
//     所以先按本条规则的文案建一条 PUBLISHED 通知，再把订阅者挂上去。
//
// 一条规则一次扇出只建一个本体（N 个订阅者共享），与全员广播"一消息多收件行"同形。
// 归属租户 = 事件当事租户；平台级事件（tenantID=0）取规则自己的租户列（同为 0）。
func (s *NotificationService) internalMessageAnchor(
	ctx context.Context,
	rule *notificationV1.NotificationRule,
	tenantID, relatedId, operatorUserID int64,
	render func(mailtext.Locale) (string, string),
) (int64, error) {
	if rule.GetEventType() == notificationV1.EventType_INTERNAL_MESSAGE {
		if relatedId == 0 {
			return 0, adminV1.ErrorBadRequest("INTERNAL_MESSAGE fan-out requires related_id = the message body id")
		}
		return relatedId, nil
	}
	if s.internalMessageRepo == nil {
		return 0, adminV1.ErrorInternalServerError("internal message body cannot be created: message repo is not wired")
	}

	ownerTenantID := tenantID
	if ownerTenantID <= 0 {
		ownerTenantID = rule.GetTenantId()
	}

	title, content := render(mailtext.LocaleZhCN)
	msg, err := s.internalMessageRepo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			TenantId:  trans.Ptr(ownerTenantID),
			Title:     trans.Ptr(title),
			Content:   trans.Ptr(content),
			Status:    trans.Ptr(internalMessageV1.InternalMessage_PUBLISHED),
			Type:      trans.Ptr(internalMessageV1.InternalMessage_NOTIFICATION),
			CreatedBy: trans.Ptr(operatorUserID),
		},
	})
	if err != nil {
		return 0, err
	}
	return msg.GetId(), nil
}

// userLocale 查站内信收件人的偏好语言。查询失败/未设置/未识别一律回落中文——
// 与 mailtext 的全局兜底口径一致；语言只影响措辞不影响到达，查询抖动不值得
// 让扇出为它停。
func (s *NotificationService) userLocale(ctx context.Context, userID int64) mailtext.Locale {
	if s.entClient == nil {
		return mailtext.LocaleZhCN
	}
	u, err := s.entClient.Client().User.Query().
		Where(user.IDEQ(userID)).
		Only(ctx)
	if err != nil || u == nil || u.Locale == nil || *u.Locale == "" {
		return mailtext.LocaleZhCN
	}
	if l, ok := mailtext.LocaleOfTag(*u.Locale); ok {
		return l
	}
	return mailtext.LocaleZhCN
}

// dispatchRuleToSubscriber 单订阅者投递：显式带规则行 = 完整决定（渠道/参数/
// 订阅者一体），不经路由表（同 resolveRoute 对"请求点名渠道"的放行语义）。
// 派发方式跟随**规则自己的** is_async：同一事件可有多条规则、各自开关不同，
// 按"事件首条规则"反查会用错派发方式（本规则同步时被别的规则改道进队列）。
func (s *NotificationService) dispatchRuleToSubscriber(
	ctx context.Context,
	rule *notificationV1.NotificationRule,
	target string,
	recipientUserID *int64,
	title, content string,
	relatedId, operatorUserID int64,
	webhook *channel.WebhookParams,
	smsTemplateCode string,
) (int64, error) {
	req := &notificationV1.SendDirectNotificationRequest{
		EventType:       rule.GetEventType(),
		Channel:         rule.Channel,
		ChannelId:       rule.ChannelId,
		Target:          target,
		RecipientUserId: recipientUserID,
		Title:           title,
		Content:         content,
		RelatedId:       trans.Ptr(relatedId),
		OperatorUserId:  trans.Ptr(operatorUserID),
	}
	// webhook 参数以"本次投递的目标"为准（dispatchRuleWith 已按规则行组装账号）
	if webhook != nil {
		req.WebhookUrl = trans.Ptr(webhook.URL)
		req.WebhookSecret = trans.Ptr(webhook.Secret)
		req.WebhookSignStyle = trans.Ptr(webhook.SignStyle)
		req.WebhookPayloadTemplate = trans.Ptr(webhook.PayloadTemplate)
	}
	if smsTemplateCode != "" {
		req.SmsTemplateCode = trans.Ptr(smsTemplateCode)
	}

	route := &dispatchRoute{channel: rule.GetChannel(), isAsync: rule.GetIsAsync()}
	resp, err := s.sendViaRoute(ctx, req, route, rule.GetId())
	if err != nil {
		s.log.Errorf(ctx, "rule [%d] dispatch (%s → %s) failed (delivery=%d): %v",
			rule.GetId(), rule.GetChannel().String(), maskTarget(rule.GetChannel(), target), resp.GetDeliveryId(), err)
		return resp.GetDeliveryId(), err
	}

	return resp.GetDeliveryId(), nil
}

func (s *NotificationService) NotifyQuotaRejectedAsync(ctx context.Context, tenantID int64, quotaType string, limit, current int64) {
	if s.quotaNotifyRdb == nil || tenantID <= 0 {
		return
	}
	key := fmt.Sprintf("%d:%s", tenantID, quotaType)

	// 第一层：进程内冷却。命中即返回，把拒绝风暴挡在 Redis 之外。
	now := time.Now().UnixNano()
	if v, cached := s.quotaNotifyLocal.Load(key); cached && now-v.(int64) < int64(quotaRejectedCooldownTTL) {
		return
	}

	// 第二层：Redis SETNX 定夺（多实例唯一的真相源）。
	redisKey := fmt.Sprintf("gowind:quota-notify:%s", key)
	acquired, err := s.quotaNotifyRdb.SetNX(ctx, redisKey, 1, quotaRejectedCooldownTTL).Result()
	if err != nil {
		s.log.Errorf(ctx, "quota rejected notify: cooldown check failed (key=%s): %s", redisKey, err.Error())
		return
	}
	// 无论拿到与否都回填本地：拿到 = 本实例通知；没拿到 = 另一实例已通知。
	// 两种情况下本实例 24h 内都不必再碰 Redis。
	s.quotaNotifyLocal.Store(key, now)
	if !acquired {
		return // 冷却期内：本租户本配额类型 24h 内已通知过
	}

	go func() {
		bg := viewer.WithSystemContext(context.Background())

		locale, tenantName := s.resolveTenantLocaleAndName(bg, tenantID)

		title, content := quotaRejectedText(locale, tenantName, quotaType, limit, current)
		s.DispatchToSubscribersForTenant(bg, tenantID, notificationV1.EventType_QUOTA_EXCEEDED, title, content, tenantID)
	}()
}

// ---- 配额超限即时通知文案（与水位/到期同款形态：表留本服务、未识别回落中文） ----
type quotaRejectedCopy struct {
	title string // %s=租户名
	body  string // %s=租户名 %s=类型 %d=已用 %d=上限
}

var quotaRejectedTables = map[mailtext.Locale]quotaRejectedCopy{
	mailtext.LocaleZhCN: {
		title: "配额已超限（%s）",
		body:  "租户：%s\n配额 %s 已达上限（已用 %d / 上限 %d），相关操作已被直接拒绝。\n本条是超限发生时的即时通知（每 24 小时最多一条）；每日水位提前告警另发，两者互为补充。\n",
	},
	mailtext.LocaleEnUS: {
		title: "Quota Limit Reached (%s)",
		body:  "Tenant: %s\nQuota %s has reached its limit (used %d / limit %d); related operations are being rejected.\nThis is an instant notice raised when a request gets rejected (at most one per 24 hours); the daily watermark alert complements it.\n",
	},
}

func quotaRejectedCopyOf(locale mailtext.Locale) quotaRejectedCopy {
	if cp, ok := quotaRejectedTables[locale]; ok {
		return cp
	}
	return quotaRejectedTables[mailtext.LocaleZhCN]
}

// quotaRejectedText 渲染超限即时通知。
func quotaRejectedText(locale mailtext.Locale, tenantName, quotaType string, limit, current int64) (string, string) {
	cp := quotaRejectedCopyOf(locale)
	title := fmt.Sprintf(cp.title, tenantName)
	body := fmt.Sprintf(cp.body, tenantName, quotaType, current, limit)
	return title, body
}

// resolveTenantLocaleAndName 解析租户名与管理员偏好语言（通知文案取语种）。
// 租户/管理员任一环节查不到时回落默认（中文 + 空名）。
func (s *NotificationService) resolveTenantLocaleAndName(ctx context.Context, tenantID int64) (mailtext.Locale, string) {
	locale := mailtext.LocaleZhCN
	tenantName := ""
	if t, terr := s.entClient.Client().Tenant.Query().
		Where(tenant.IDEQ(tenantID)).
		Only(ctx); terr == nil && t != nil {
		if t.Name != nil {
			tenantName = *t.Name
		}
		if t.AdminUserID != nil && *t.AdminUserID != 0 {
			if admin, aerr := s.entClient.Client().User.Query().
				Where(user.IDEQ(*t.AdminUserID), user.DeletedAtIsNil()).
				Only(ctx); aerr == nil && admin != nil && admin.Locale != nil {
				if l, ok := mailtext.LocaleOfTag(*admin.Locale); ok {
					locale = l
				}
			}
		}
	}
	return locale, tenantName
}

// ---- 审批单完结订阅通知（APPROVAL_FINISHED，工作流域） ----

type approvalFinishedCopy struct {
	title string // %s=租户名
	body  string // %s=租户名 %d=实例ID %s=终态
}

var approvalFinishedTables = map[mailtext.Locale]approvalFinishedCopy{
	mailtext.LocaleZhCN: {
		title: "审批单已完结（%s）",
		body:  "租户：%s\n审批单 #%d 已到达终态：%s。\n本条为租户级订阅通知（补充收件人名单）；流程参与者的站内信另行直发，互不替代。\n",
	},
	mailtext.LocaleEnUS: {
		title: "Approval Finished (%s)",
		body:  "Tenant: %s\nApproval instance #%d has reached a terminal state: %s.\nThis is a tenant-level subscription notice (supplementary recipients); participants receive their own in-app messages directly.\n",
	},
}

func approvalFinishedCopyOf(locale mailtext.Locale) approvalFinishedCopy {
	if cp, ok := approvalFinishedTables[locale]; ok {
		return cp
	}
	return approvalFinishedTables[mailtext.LocaleZhCN]
}

// approvalFinishedStatusText 实例终态的展示文本（枚举缺失回落原值）。
func approvalFinishedStatusText(locale mailtext.Locale, status workflowV1.WorkflowInstance_InstanceStatus) string {
	if locale == mailtext.LocaleEnUS {
		switch status {
		case workflowV1.WorkflowInstance_APPROVED:
			return "Approved"
		case workflowV1.WorkflowInstance_REJECTED:
			return "Rejected"
		case workflowV1.WorkflowInstance_WITHDRAWN:
			return "Withdrawn"
		case workflowV1.WorkflowInstance_SUSPENDED:
			return "Suspended"
		}
		return status.String()
	}
	switch status {
	case workflowV1.WorkflowInstance_APPROVED:
		return "已通过"
	case workflowV1.WorkflowInstance_REJECTED:
		return "已驳回"
	case workflowV1.WorkflowInstance_WITHDRAWN:
		return "已撤回"
	case workflowV1.WorkflowInstance_SUSPENDED:
		return "挂起"
	}
	return status.String()
}

// DispatchApprovalFinished 审批单完结的租户级定向扇出（APPROVAL_FINISHED）：
// 由 WorkflowNotifier 在引擎实例终结事件触发，发给该租户自己的订阅名单。
// related_id 指向 sys_workflow_instances.id。静默条件：租户无效
// （订阅已并入路由规则——扇出改读规则表，repo 检查随订阅实体移除）。
func (s *NotificationService) DispatchApprovalFinished(ctx context.Context, tenantID, instanceID int64, status workflowV1.WorkflowInstance_InstanceStatus) {
	if tenantID <= 0 {
		return
	}
	bg := viewer.WithSystemContext(context.Background())
	locale, tenantName := s.resolveTenantLocaleAndName(bg, tenantID)
	cp := approvalFinishedCopyOf(locale)
	title := fmt.Sprintf(cp.title, tenantName)
	body := fmt.Sprintf(cp.body, tenantName, instanceID, approvalFinishedStatusText(locale, status))
	s.DispatchToSubscribersForTenant(bg, tenantID, notificationV1.EventType_APPROVAL_FINISHED, title, body, instanceID)
}

// ---- 配额硬限拒绝的即时通知（QUOTA_EXCEEDED 第二触发点）----
//
// 与水位扫描（每日提前告警）互补：这一条发生在"已经被拒绝"的当下。调用点在
// 请求路径上，所以冷却、渲染、扇出全部不许等待——见 NotifyQuotaRejectedAsync。

// quotaRejectedCooldownTTL 硬限拒绝通知的冷却窗：持续超限期间每个被拒请求都会
// 进本入口，24h 一报与水位扫描的每日节奏对齐（两路通知最坏叠加成一天两封）。
const quotaRejectedCooldownTTL = 24 * time.Hour

// resolveRequestId 台账的幂等锚：调用方给了就用，没给则服务端生成。
//
// 生成而非留空：这一列是排障时"一次调用 → 若干条投递"的唯一抓手，三个生产点今天都不传，
// 留空等于让台账里最该串起来的那条线全是 NULL。
func resolveRequestId(req *notificationV1.SendDirectNotificationRequest) string {
	if v := strings.TrimSpace(req.GetRequestId()); v != "" {
		return v
	}
	return id.NewGUIDv4(false)
}

// applyTemplate 按 template_code 解析模板并渲染 title/content，覆盖请求里的同名入参。
//
// 模板不存在/停用/渲染失败一律报错上抛：调用方显式点名了一个模板，静默降级为直发
// 等于把"文案没人管"藏进成功日志。停用与不存在分开说——前者是运营动作，后者是代码 bug。
func (s *NotificationService) applyTemplate(ctx context.Context, req *notificationV1.SendDirectNotificationRequest) error {
	if s.templateRepo == nil {
		return fmt.Errorf("notification template %q not found: template repo is not wired", req.GetTemplateCode())
	}
	tpl, err := s.templateRepo.GetByCode(ctx, req.GetTemplateCode())
	if err != nil {
		return err
	}
	if tpl == nil {
		return fmt.Errorf("notification template %q not found", req.GetTemplateCode())
	}
	if !tpl.GetIsEnabled() {
		return fmt.Errorf("notification template %q is disabled", req.GetTemplateCode())
	}

	title, err := renderTemplate(tpl.GetTitleTemplate(), req.GetTemplateVars())
	if err != nil {
		return fmt.Errorf("render template %q title: %w", req.GetTemplateCode(), err)
	}
	content, err := renderTemplate(tpl.GetContentTemplate(), req.GetTemplateVars())
	if err != nil {
		return fmt.Errorf("render template %q content: %w", req.GetTemplateCode(), err)
	}

	req.Title = title
	req.Content = content
	return nil
}

// deliver 当场投递并回写台账结论。同步事件、以及入队失败的兜底共用这一条路。
func (s *NotificationService) deliver(
	ctx context.Context,
	deliveryId int64,
	req *notificationV1.SendDirectNotificationRequest,
	sender channel.Sender,
) (*notificationV1.SendNotificationResponse, error) {
	outcome, sendErr := s.sendOnce(ctx, req, sender)
	// 当场投递就是一次尝试：不让 attempts 只在异步路径有意义，否则"SENT 但 attempts=0"
	// 这种行会逼着每个读台账的人先回忆哪条路写过这一列。
	outcome.Attempts = trans.Ptr(uint32(1))

	recordErr := s.markResult(ctx, deliveryId, outcome)
	resp := &notificationV1.SendNotificationResponse{
		DeliveryId: deliveryId,
		Status:     outcome.Status,
	}
	if sendErr != nil {
		// 投递本来就失败：两个事实一起报，调用方没有"重发"可失去（它已经在处理一次失败了）。
		return resp, errors.Join(sendErr, recordErr)
	}

	// 信已经出去了，回写失败**不回错**给业务侧：找回密码的调用方看到 error 就再生成一封验证码，
	// 于是"台账写砸"这个可观测性缺陷被换成了"用户收到两封信"。markResult 的日志带 delivery id，
	// 台账那一行停在 SENDING，由 notification_delivery_sweep 定案（它会把 attempts 一起留着）。
	return resp, nil
}

// sendOnce 拨一次 + 给出该写进台账的结论，但不落库（写不写、什么时候写由调用方决定）。
//
// 分类只有一条判据：渠道有没有"真的试过"。配置类错误（没配/没启用/类型不对）＝一条都没发出去
// → SKIPPED；其余（认证被拒、连接超时、对方 5xx）＝拨过号了 → FAILED。
// 找回密码的回话文案就靠这个区分，异步路径还靠它决定"值不值得重试"（见 AsyncNotificationDispatch）。
func (s *NotificationService) sendOnce(
	ctx context.Context,
	req *notificationV1.SendDirectNotificationRequest,
	sender channel.Sender,
) (*data.DeliveryOutcome, error) {
	sendReq := &channel.SendRequest{
		Target:          req.GetTarget(),
		Title:           req.GetTitle(),
		Content:         req.GetContent(),
		EventType:       req.GetEventType(),
		ChannelID:       req.GetChannelId(),
		RecipientUserID: req.GetRecipientUserId(),
		OperatorUserID:  req.GetOperatorUserId(),
		RelatedID:       req.GetRelatedId(),
		Params:          req.GetParams(),
		SmsTemplateCode: req.GetSmsTemplateCode(),
	}
	// 规则自带 webhook 参数：组装成账号参数直通发送器（参数跟着规则走）。
	if req.GetWebhookUrl() != "" {
		sendReq.Webhook = &channel.WebhookParams{
			ID:              req.GetRelatedId(), // 规则 ID 由调用方写入，仅作日志锚点
			URL:             req.GetWebhookUrl(),
			Secret:          req.GetWebhookSecret(), // 读取侧已解出明文，这里只透传
			SignStyle:       req.GetWebhookSignStyle(),
			PayloadTemplate: req.GetWebhookPayloadTemplate(),
		}
	}
	receipt, sendErr := sender.Send(ctx, sendReq)
	if sendErr == nil {
		sentAt := time.Now()
		return &data.DeliveryOutcome{
			Status: notificationV1.DeliveryStatus_SENT,
			SentAt: &sentAt,
			// 自选渠道时 Create 阶段还没有 channel_id（策略在 Sender 内部），发完补上。
			ChannelID:  pickedChannelId(receipt),
			ProviderID: pickedProviderId(receipt),
		}, nil
	}

	status := notificationV1.DeliveryStatus_FAILED
	if errors.Is(sendErr, channel.ErrChannelNotConfigured) {
		status = notificationV1.DeliveryStatus_SKIPPED
	}
	s.log.Errorf(ctx, "notify [%s] via %s to [%s] failed: %s",
		req.GetEventType().String(), sender.Channel().String(),
		maskTarget(sender.Channel(), req.GetTarget()), sendErr.Error())

	return &data.DeliveryOutcome{
		Status: status, LastError: sendErr.Error(),
		// 失败也补这一格：账号已选出却发不出去，"走的哪条配置"恰恰是排障要先知道的那件事。
		// 压根没选出账号时 receipt 是 nil，这一格继续留空 —— 那才是它该空的两种情形之一。
		ChannelID:  pickedChannelId(receipt),
		ProviderID: pickedProviderId(receipt),
	}, sendErr
}

// dispatchAsync 把投递交给 asynq。三种出口：
//
//  1. 预检判定渠道用不了 → 当场落 SKIPPED/FAILED 并返回错误（dispatched=true）；
//  2. 入队成功 → 返回 SENDING，本次请求到此为止（dispatched=true）；
//  3. 队列不可用（未配 asynq / Redis 报错）→ dispatched=false，调用方走同步投递。
//
// 出口 1 存在的理由就是"载荷带正文"的代价：验证码一旦进队列，就要等它被消费或过期，
// 而"SMTP 压根没配"这种错误在同步请求里一次查库就能判定。找回密码的调用方把 error 原文
// 回显给用户（"未配置邮件服务，请联系管理员"），异步化会让它先收到"已发送"再石沉大海。
//
// 载荷只带 target/title/content/rule_id：渠道、事件、收件人、操作人都是台账已有的事实，
// 再抄一份进 Redis 只是多一个会漂移的副本；规则参数（webhook 密钥/短信模板）同理不入载荷，
// handler 按 rule_id 现读规则行（密钥现解），队列里不多留一份密文。
func (s *NotificationService) dispatchAsync(
	ctx context.Context,
	deliveryId int64,
	req *notificationV1.SendDirectNotificationRequest,
	sender channel.Sender,
	ruleID int64,
) (*notificationV1.SendNotificationResponse, bool, error) {
	if s.taskEnqueuer == nil {
		return nil, false, nil
	}

	if prechecker, ok := sender.(channel.Prechecker); ok {
		if err := prechecker.Precheck(ctx, req.GetChannelId()); err != nil {
			status := notificationV1.DeliveryStatus_FAILED
			if errors.Is(err, channel.ErrChannelNotConfigured) {
				status = notificationV1.DeliveryStatus_SKIPPED
			}
			recordErr := s.markResult(ctx, deliveryId, &data.DeliveryOutcome{Status: status, LastError: err.Error()})
			s.log.Errorf(ctx, "precheck notify [%s] via %s failed: %s",
				req.GetEventType().String(), sender.Channel().String(), err.Error())

			// 预检失败 = 这条调用已经要把错误回给业务侧（找回密码的回话靠它），所以回写失败并进来一起报。
			return &notificationV1.SendNotificationResponse{
				DeliveryId: deliveryId,
				Status:     status,
			}, true, errors.Join(err, recordErr)
		}
	}

	if err := s.taskEnqueuer.NewTask(
		task.NotificationDispatchTaskType,
		&task.NotificationDispatchTaskData{
			DeliveryId: deliveryId,
			Target:     req.GetTarget(),
			Title:      req.GetTitle(),
			Content:    req.GetContent(),
			Params:     req.GetParams(),
			RuleId:     ruleID,
		},
		asynq.MaxRetry(notificationDispatchMaxRetry),
		asynq.Timeout(notificationDispatchTimeout),
	); err != nil {
		// 队列挂了不能顺带把通知丢掉：退回同步投递，结论照旧当场给出。
		s.log.Errorf(ctx, "enqueue dispatch for delivery [%d] failed, falling back to inline send: %s",
			deliveryId, err.Error())
		return nil, false, nil
	}

	return &notificationV1.SendNotificationResponse{
		DeliveryId: deliveryId,
		Status:     notificationV1.DeliveryStatus_SENDING,
	}, true, nil
}

// AsyncNotificationDispatch 消费 notification_dispatch 任务：读回台账 → 记一次尝试 → 投递 → 回写结论。
//
// 幂等靠台账状态而不是任务 ID：status 不再是 SENDING 就说明这一行已经有了结论（ SENT/FAILED/SKIPPED），
// asynq 的重投或归档后手工重跑都在这里止步，不会再发第二封。
// 由此推出重试的写法：还有额度的失败**必须**留在 SENDING，否则重投一进门就被这道幂等门挡掉，
// 重试额度等于没有（下面逐条注明）。
// 这是"至少一次投递 + 结果行幂等"，不是精确一次：进程在"邮件已发出、结论未回写"之间被杀，
// 重试仍会再发一封 —— ent 给不了条件更新（CAS）的影响行数，本就不该假装能做到。
// 同一条性质在 P2-5 之后有第二个触发口：**结论回写失败也返回错误**，于是 asynq 会重投、
// 可能再发一封。刻意如此 —— 让"重试后台账终于对上"胜过"台账把已送达的一行走成 swept/FAILED"。
// 下面每条 markResult 的去处都注明了这一点（两处 SkipRetry 分支例外，它们从没拨过号）。
//
// 不注入 viewer：台账无租户列；渠道表虽有 tenant_id 列（渠道租户化）但刻意
// 不挂自动租户策略（schema 头注释），无 viewer 也能按 ID 直查——异步派发
// 的渠道解析不依赖任何租户上下文，这条链路上的读写本来就不经租户谓词
// （站内信广播 handler 必须注入，是因为它按受众拉用户表）。
func (s *NotificationService) AsyncNotificationDispatch(ctx context.Context, _ string, payload *task.NotificationDispatchTaskData) error {
	if payload == nil || payload.DeliveryId == 0 {
		return errors.New("notification dispatch payload is empty")
	}
	deliveryId := payload.DeliveryId

	row, err := s.deliveryRepo.Get(ctx, deliveryId)
	if err != nil {
		// 台账行是入队之前单独提交的，这里读不到＝DB 侧临时故障（或行被手工删了）→ 交给重试。
		return err
	}
	if row.GetStatus() != notificationV1.DeliveryStatus_SENDING {
		s.log.Infof(ctx, "delivery [%d] already settled as %s, skip dispatch", deliveryId, row.GetStatus().String())
		return nil
	}

	sender, registered := s.channels.Sender(row.GetChannel())
	if !registered {
		// 装配期之后渠道不会消失，走到这里只能是代码 bug：重试不会改变结论。
		reason := fmt.Sprintf("channel %s is not registered", row.GetChannel().String())
		recordErr := s.markResult(ctx, deliveryId, &data.DeliveryOutcome{
			Status:    notificationV1.DeliveryStatus_FAILED,
			LastError: reason,
		})
		// SkipRetry 保住：这一行从没拨过号，为一次没落库的结论重投，等于把明文验证码在队列里多留一轮。
		// 代价写在 markResult 的日志里（这一行由 notification_delivery_sweep 定案）。
		return errors.Join(fmt.Errorf("%s: %w", reason, asynq.SkipRetry), recordErr)
	}

	// 先记账再拨号：attempts 是"这一次真的试过"的痕迹，若和结论一起写，
	// 进程死在握手中途就只剩下一个孤零零的 SENDING，看不出试到第几次。
	attempts := row.GetAttempts() + 1
	if err = s.deliveryRepo.MarkAttempted(ctx, deliveryId, attempts); err != nil {
		return err
	}

	outcome, sendErr := s.sendOnce(ctx, s.withRuleParams(ctx, dispatchRequest(row, payload), payload.RuleId), sender)
	if sendErr == nil {
		// 唯一的"上抛即补救"出口：信已发出而结论没落库，这一行还停在 SENDING，
		// 交给 asynq 重试比留给清扫写成 FAILED 诚实 —— 代价是重试会再拨一次号（第二封信），
		// 这正是 P2-3 已经认下的"至少一次投递"，不是新引入的语义。
		return s.markResult(ctx, deliveryId, outcome)
	}

	// 配置类错误（渠道在这之间被关掉/删了）重试不会改变结论，而载荷里是明文验证码：
	// 立刻定案 SKIPPED 并跳过重试，别把 OTP 留在归档队列里等过期。
	if outcome.Status == notificationV1.DeliveryStatus_SKIPPED {
		recordErr := s.markResult(ctx, deliveryId, outcome)
		// SkipRetry 优先于回写失败：理由同上面"渠道未注册"那条，从没拨过号的行不值得多留一轮载荷。
		return errors.Join(fmt.Errorf("%w: %v", asynq.SkipRetry, sendErr), recordErr)
	}

	// 还有重试额度时**不**定案：状态留在 SENDING，只把这次的报错写进去。
	// 若在这里直接写 FAILED，asynq 重投时会撞上上面那道"status 已非 SENDING"的幂等门，
	// 于是重试额度形同虚设 —— 而 450 忙线、连接超时这类恰恰是最该重试的。
	//
	// channel_id 跟着一起写，两个理由：① 进程死在重试中途时，这一行最后是被清扫定案的
	// （swept 那条 outcome 里没有任何渠道事实），不现在写就永远问不出它拨过哪条配置；
	// ② 下一次尝试从台账读回它并显式钉住同一条配置（dispatchRequest），于是"这条投递走的
	// 哪条 SMTP"对整行只有一个答案，不会前两次拨 A、第三次因为 A 被停用而改拨 B。
	if attempts < notificationDispatchMaxAttempts {
		recordErr := s.markResult(ctx, deliveryId, &data.DeliveryOutcome{
			Status:    notificationV1.DeliveryStatus_SENDING,
			LastError: outcome.LastError,
			ChannelID: outcome.ChannelID,
		})
		// 这一格回写的正是"上一次为什么失败"，写丢了不致命（下一次尝试会带着 sendErr 再来一遍），
		// 所以只并进返回值让 asynq 看见，不改变"继续重试"这个结论。
		return errors.Join(sendErr, recordErr)
	}

	// 额度用尽：最后一次尝试写 FAILED，台账就此闭环（asynq 那边同时进归档）。
	return errors.Join(sendErr, s.markResult(ctx, deliveryId, outcome))
}

// dispatchRequest 从台账行 + 载荷还原一次投递意图。
//
// target/title/content 一律取载荷：台账的 target 是脱敏后的（只够排障、不够投递），
// 正文压根没有列。其余字段（渠道、事件、收件人、操作人、关联对象）都来自台账行，
// Redis 里不多留一份身份副本。
func dispatchRequest(row *notificationV1.NotificationDelivery, payload *task.NotificationDispatchTaskData) *notificationV1.SendDirectNotificationRequest {
	return &notificationV1.SendDirectNotificationRequest{
		Target:          payload.Target,
		Title:           payload.Title,
		Content:         payload.Content,
		EventType:       row.GetEventType(),
		Channel:         row.Channel,
		ChannelId:       row.ChannelId,
		RecipientUserId: row.RecipientUserId,
		OperatorUserId:  row.CreatedBy,
		RelatedId:       row.RelatedId,
		RequestId:       row.RequestId,
		Params:          payload.Params,
	}
}

// withRuleParams 异步回放时按规则 ID 补回规则级参数（webhook 四参数 / 短信模板 ID）。
//
// 为什么参数不直接进载荷：webhook 密钥明文不该在 Redis 里多留一份副本。规则行是
// 参数唯一真相源，回放时现读（未脱敏视图）并按 DecryptIfNeeded 现解，与入队时取值一致。
//
// 规则在队列期间被删/停用/换渠道：只记日志、按台账事实继续投递。发送器会用自己的
// 兜底（渠道行同名参数 / 空模板报错）给出结论落进台账——为一次配置变更把已入队的
// 通知丢掉，比发一封缺参数的更糟。
func (s *NotificationService) withRuleParams(
	ctx context.Context,
	req *notificationV1.SendDirectNotificationRequest,
	ruleID int64,
) *notificationV1.SendDirectNotificationRequest {
	if ruleID == 0 {
		return req
	}

	rule, err := s.ruleRepo.GetForDispatch(ctx, ruleID)
	if err != nil {
		s.log.Warnf(ctx, "reload rule [%d] params for async dispatch failed, dispatch with ledger facts only: %s", ruleID, err.Error())
		return req
	}
	if rule.GetChannel() != req.GetChannel() {
		s.log.Warnf(ctx, "rule [%d] channel changed (%s → %s) while queued, dispatch with ledger facts only",
			ruleID, req.GetChannel().String(), rule.GetChannel().String())
		return req
	}

	switch req.GetChannel() {
	case notificationV1.Channel_WEBHOOK:
		req.WebhookUrl = rule.WebhookUrl
		req.WebhookSignStyle = rule.WebhookSignStyle
		req.WebhookPayloadTemplate = rule.WebhookPayloadTemplate
		if raw := rule.GetWebhookSecret(); raw != "" {
			if secret, decErr := crypto.DecryptIfNeeded(raw); decErr != nil {
				s.log.Errorf(ctx, "decrypt webhook secret of rule [%d] failed, dispatch unsigned: %s", ruleID, decErr.Error())
			} else {
				req.WebhookSecret = trans.Ptr(secret)
			}
		}
	case notificationV1.Channel_SMS:
		if code := rule.GetSmsTemplateCode(); code != "" {
			req.SmsTemplateCode = trans.Ptr(code)
		}
	}

	return req
}

// pickedChannelId 把回执里的渠道 ID 转成台账的可选列（0/无回执 → nil，表示不修改）。
func pickedChannelId(receipt *channel.SendReceipt) *int64 {
	if receipt == nil || receipt.ChannelID == 0 {
		return nil
	}
	return trans.Ptr(receipt.ChannelID)
}

// pickedProviderId 把回执里的服务商消息 ID 转成台账的可选列（空/无回执 → nil，表示不修改）。
func pickedProviderId(receipt *channel.SendReceipt) *string {
	if receipt == nil || receipt.ProviderID == "" {
		return nil
	}
	return trans.Ptr(receipt.ProviderID)
}

const (
	// deliverySweepDefaultStaleAfter 一行台账在 SENDING 待多久算"再也不会有结论"。
	//
	// 15 分钟是照着异步派发的预算放的：最多 4 次尝试 × asynq.Timeout 30s，加 asynq v0.26 的默认退避
	// `n^4 + 15 + rand(0..29)*(n+1)` 秒。n 是 msg.Retried，首次失败时还是 0（asynq 只在 Retry 里
	// 自增计数，processor.go 用自增前的值算延迟），所以三次退避落在 15~44 / 16~74 / 31~118 秒
	// （第 4 次失败时 Retried 已到 MaxRetry，直接归档、不再退避）——退避带随机数，预算是个区间：
	// **退避合计 62~236s，加满 4 次 30s 的处理时间后最坏 ≈ 356s ≈ 5.9 分钟**。实测两抽
	// ~101s（P2-3 快失败）与 ~179s（P2-5 回写失败）都是"尝试本身很快"的抽样，落在 62~236 里，
	// 不能当上界用。阈值取缺省 15 分钟 = 最坏预算的 2.5 倍，余量是给队列积压的。
	deliverySweepDefaultStaleAfter = 15 * time.Minute

	// deliverySweepMinStaleAfter 环境变量允许调到的下限。
	// 低于上面 5.9 分钟的最坏预算就会把"还在重试"的投递扫成 FAILED —— 而定案的行会被
	// AsyncNotificationDispatch 的幂等门挡掉，等于清扫亲手取消了一次还能救的投递。宁慢不误。
	// 10 分钟这个数是 P2-5 实测之后从 5 分钟抬上来的：5 分钟(300s) 仍落在最坏预算之内。
	// 首稿的"退避 2s/17s/82s ≈ 221s"是 asynq 旧版公式（无随机项、且漏了 n 从 0 起算），
	// 中间一版按 n=1,2,3 算出的"16~74/31~118/96~210 ⇒ 最坏 504s"同样不对。
	deliverySweepMinStaleAfter = 10 * time.Minute

	// deliverySweepBatch 单批上限：一次清扫不止一批时循环推进，
	// 每批的 UPDATE 都会把行移出 SENDING 集合，所以循环必然收敛（并发定案的行返回 0 也会退出）。
	deliverySweepBatch = 500

	// archivedCleanupDefaultRetention 归档任务的保留期缺省 24h。
	// 归档意味着台账侧早已被 notification_delivery_sweep 定案（最坏 ~16 分钟），
	// 这里的周期只影响"明文 OTP 载荷在 Redis 里躺多久"；24h 是"足够能查证"与"不留敏感载荷"的折中。
	archivedCleanupDefaultRetention = 24 * time.Hour

	// archivedCleanupMinRetention 环境变量允许调到的下限 1h：清理 cron 本身是每小时，
	// 更低的保留期等不到下一轮执行就过期了，没有意义。
	archivedCleanupMinRetention = 1 * time.Hour

	// archivedCleanupPageSize 归档集分页大小（asynq 单页上限 100）。
	archivedCleanupPageSize = 100

	// archivedCleanupMaxPages 分页收集的页数上限（100 页 × 100 条），
	// 防异常堆积的归档集把一轮清理拖成无限循环。
	archivedCleanupMaxPages = 100
)

// AsyncDeliverySweep 清扫超期未结算的台账行：SENDING 待够久 → FAILED + 原因。
//
// 系统级常驻定时任务（每 5 分钟），handler 在此、周期调度在 TaskService.startAllTask 末尾注册，
// 不写入 sys_tasks 表（与到期扫描/审计归档同构：代码常驻、管理页不可见不可停）。
//
// 补的洞：台账先落 SENDING 再投递，于是"进程死在拨号中途""结论回写失败（P2-5 之后会上抛，
// 但同步路径不能因此回错给调用方、SkipRetry 两支也不为重投）""Redis 里有任务但没有消费者"
// 三种情况都会留下一行永远停在 SENDING 的记录。
// 在这之前代码里四个 SENDING 写入点全是"开始"，没有任何一处能把非终态行推向终态。
//
// 代价必须写清楚：清扫与"迟但会到"是互斥的。若任务只是排在队列里没被消费（服务停了半小时），
// 清扫会先把行定案，等服务起来后幂等门会挡掉这次投递 —— 用户收不到那封验证码。
// 这正是阈值要明显大于派发预算的原因，也是它可经环境变量放宽的原因；
// 反过来，阈值太小会误伤正在重试的行，所以下限被钉死。
//
// 阈值走 configs/ops.yaml 的 ops.notification.delivery_stale_minutes（分钟），缺省 15、下限 10。
func (s *NotificationService) AsyncDeliverySweep(taskType string, taskData *task.NotificationDeliverySweepTaskData) error {
	// SystemContext 与同族的两个系统级任务保持一致；台账本身没有租户列，这一层今天不改变读写范围。
	ctx := viewer.WithSystemContext(context.Background())

	staleAfter := s.deliveryStaleAfter(ctx)
	reason := fmt.Sprintf("swept by %s: still SENDING %s after creation, no delivery conclusion written back",
		taskType, staleAfter)

	var swept int
	for {
		count, err := s.deliveryRepo.SweepStaleSending(ctx, time.Now().Add(-staleAfter), reason, deliverySweepBatch)
		if err != nil {
			s.log.Errorf(ctx, "AsyncDeliverySweep: sweep failed: %s", err.Error())
			return err
		}
		swept += count
		if count < deliverySweepBatch {
			break
		}
	}

	if swept > 0 {
		s.log.Warnf(ctx, "AsyncDeliverySweep: %d stale deliveries settled as FAILED (staleAfter=%s)", swept, staleAfter)
	}

	return nil
}

// deliveryStaleAfter 解析超期阈值（configs/ops.yaml 的
// ops.notification.delivery_stale_minutes），非正值按缺省、低于下限抬回下限，并留日志。
func (s *NotificationService) deliveryStaleAfter(ctx context.Context) time.Duration {
	minutes := opsconf.NotificationDeliveryStaleMinutes()
	after, clamped := staleAfterFromMinutes(minutes)
	if clamped {
		s.log.Warnf(ctx, "ops.notification.delivery_stale_minutes=%d 低于异步派发的重试预算，抬到下限 %s", minutes, deliverySweepMinStaleAfter)
	}
	return after
}

// staleAfterFromMinutes 阈值解析（纯函数，可测）：非正值按缺省 15；
// 低于异步派发重试预算（下限 10 分钟）的值抬回下限。
func staleAfterFromMinutes(minutes int32) (time.Duration, bool) {
	if minutes <= 0 {
		return deliverySweepDefaultStaleAfter, false
	}
	if after := time.Duration(minutes) * time.Minute; after >= deliverySweepMinStaleAfter {
		return after, false
	}
	return deliverySweepMinStaleAfter, true
}

// AsyncArchivedCleanup 清理 asynq 归档集里超保留期的通知派发任务（决策点 7 的收尾）。
//
// 系统级常驻定时任务（每小时整点），handler 在此、周期调度在 TaskService.startAllTask 末尾注册，
// 不写入 sys_tasks 表（与台账清扫同构）。它收的尾：重试耗尽的任务被 asynq 移进
// asynq:{<queue>}:archived 后没有任何代码再碰它，而派发载荷带明文一次性验证码——
// 台账侧那条线由 notification_delivery_sweep 结算，两边不同步是有意的（Redis 载荷有保留期、
// Postgres 台账是永久结论），本任务负责把前者的窗口钉死。
//
// 只删 NotificationDispatchTaskType 一个类型：队列无命名空间，共库部署下归档集里可能躺着
// 别的生产者的任务，不能越界代删。先分页收集再统一删除，避免"边删边翻页"的游标漂移；
// 单条删除失败不中断整轮（可能已被并发取走），错误逐条留痕。
func (s *NotificationService) AsyncArchivedCleanup(taskType string, taskData *task.NotificationArchivedCleanupTaskData) error {
	ctx := viewer.WithSystemContext(context.Background())

	inspector, err := s.getArchivedInspector()
	if err != nil {
		s.log.Errorf(ctx, "AsyncArchivedCleanup: build inspector failed: %s", err.Error())
		return err
	}
	if inspector == nil {
		// asynq 未配置：全部事件走同步投递，归档集根本不会产生任务，无事可做。
		return nil
	}

	retention := s.archivedRetention(ctx)
	cutoff := time.Now().Add(-retention)

	var victims []*asynq.TaskInfo
	for page := 1; page <= archivedCleanupMaxPages; page++ {
		tasks, err := inspector.ListArchivedTasks(s.queue, asynq.PageSize(archivedCleanupPageSize), asynq.Page(page))
		if err != nil {
			if errors.Is(err, asynq.ErrQueueNotFound) {
				// 队列还没建（没有任何任务投过）：不是错误，是"无事可清"。
				return nil
			}
			s.log.Errorf(ctx, "AsyncArchivedCleanup: list archived tasks failed (queue=%s, page=%d): %s", s.queue, page, err.Error())
			return err
		}
		for _, ti := range tasks {
			if shouldDeleteArchivedNotification(ti, task.NotificationDispatchTaskType, cutoff) {
				victims = append(victims, ti)
			}
		}
		if len(tasks) < archivedCleanupPageSize {
			break
		}
	}

	deleted := 0
	for _, ti := range victims {
		if err := inspector.DeleteTask(s.queue, ti.ID); err != nil {
			s.log.Errorf(ctx, "AsyncArchivedCleanup: delete archived task %s failed: %s", ti.ID, err.Error())
			continue
		}
		deleted++
	}

	if deleted > 0 {
		s.log.Warnf(ctx, "AsyncArchivedCleanup: removed %d archived %s tasks (queue=%s, retention=%s)",
			deleted, task.NotificationDispatchTaskType, s.queue, retention)
	}

	return nil
}

// getArchivedInspector 懒构造 Inspector（口径同 TaskMonitorService.getInspector）。
// asynq 未配置（asynqUri 为空）返回 (nil, nil)，handler 据此 no-op。
func (s *NotificationService) getArchivedInspector() (*asynq.Inspector, error) {
	if s.archivedInspector != nil {
		return s.archivedInspector, nil
	}
	if s.asynqUri == "" {
		return nil, nil
	}
	connOpt, err := asynq.ParseRedisURI(s.asynqUri)
	if err != nil {
		return nil, fmt.Errorf("parse asynq redis uri failed: %w", err)
	}
	s.archivedInspector = asynq.NewInspector(connOpt)
	return s.archivedInspector, nil
}

// archivedRetention 解析归档保留期（configs/ops.yaml 的
// ops.notification.archived_retention_hours，小时），非正值按缺省、低于下限抬回
// 下限，并留日志（口径同 deliveryStaleAfter）。
func (s *NotificationService) archivedRetention(ctx context.Context) time.Duration {
	hours := opsconf.NotificationArchivedRetentionHours()
	d, clamped := archivedRetentionFromHours(hours)
	if clamped {
		s.log.Warnf(ctx, "ops.notification.archived_retention_hours=%d 低于清理周期粒度，抬到下限 %s", hours, archivedCleanupMinRetention)
	}
	return d
}

// archivedRetentionFromHours 保留期解析（纯函数，可测）：非正值按缺省 24；
// 低于清理周期粒度（下限 1 小时）的值抬回下限。
func archivedRetentionFromHours(hours int32) (time.Duration, bool) {
	if hours <= 0 {
		return archivedCleanupDefaultRetention, false
	}
	if d := time.Duration(hours) * time.Hour; d >= archivedCleanupMinRetention {
		return d, false
	}
	return archivedCleanupMinRetention, true
}

// shouldDeleteArchivedNotification 判断一条归档任务是否该删：类型匹配且最后失败时间早于 cutoff。
// LastFailedAt 为零值（异常态）不删——宁可漏删不误删；排序按 LastFailedAt 降序，
// 超保留期的都在队尾，分页收集天然把新失败留在前几页。
func shouldDeleteArchivedNotification(ti *asynq.TaskInfo, wantType string, cutoff time.Time) bool {
	if ti == nil || ti.Type != wantType {
		return false
	}
	if ti.LastFailedAt.IsZero() {
		return false
	}
	return ti.LastFailedAt.Before(cutoff)
}

// markResult 回写台账结果，并把失败**上抛**给调用方：结论落没落库是事实，不该只活在日志里。
//
// 但"上抛到哪里"分两条，而且这条不能错：
//   - 异步路径交给 asynq —— 重试是这条链路唯一的补救机制（见 AsyncNotificationDispatch 的逐条注）；
//   - 同步路径只在"这次投递本来就失败"时并进返回值。**发送成功而回写失败时绝不把错误回给业务调用方**：
//     找回密码的调用方一看错就会重发一封验证码，那才是真事故；台账这一行留给 notification_delivery_sweep 定案。
//
// 这里刻意不做进程内重试：异步侧的重试机制就是 asynq，再造一个只会把"重投递"和"重写台账"
// 两件事混成一个计数器；而同步侧无论重试几次都不改变"不能回错给调用方"这个结论。
func (s *NotificationService) markResult(ctx context.Context, deliveryId int64, outcome *data.DeliveryOutcome) error {
	if err := s.deliveryRepo.MarkResult(ctx, deliveryId, outcome); err != nil {
		s.log.Errorf(ctx, "write back delivery [%d] result [%s] failed, the row keeps its previous status (notification_delivery_sweep will settle it): %s",
			deliveryId, outcome.Status.String(), err.Error())

		return err
	}

	return nil
}

// ListNotificationDelivery 台账读接口。三张通知表里只有台账带 recipient 租户标记，
// 但表本身不按租户隔离（见 ent/schema/notification_delivery.go 的 Mixin），所以租户侧
// 一旦放行就是全平台投递记录；判定与渠道/规则同一条缝，理由见 requirePlatformAdmin。
func (s *NotificationService) ListNotificationDelivery(ctx context.Context, req *paginationV1.PagingRequest) (*notificationV1.ListNotificationDeliveryResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "notification deliveries"); err != nil {
		return nil, err
	}

	return s.deliveryRepo.List(ctx, req)
}

func (s *NotificationService) GetNotificationDelivery(ctx context.Context, req *notificationV1.GetNotificationDeliveryRequest) (*notificationV1.NotificationDelivery, error) {
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	if err := requirePlatformAdmin(ctx, s.log, "notification deliveries"); err != nil {
		return nil, err
	}

	return s.deliveryRepo.Get(ctx, req.GetId())
}

// maskTarget 投递目标的台账脱敏：邮箱留首字符与完整域名，其余一律只留末 4 位。
//
// 台账要能排障（"到底发给了谁"），但不能变成一张全平台明文邮箱表——
// 收件地址本身已由 sys_user_credentials 持有，脱敏后的形态足以定位到人。
//
// INTERNAL 渠道原样存：它的"地址"就是收件用户 ID，本平台内部主键，台账本就只对
// 平台管理员开放。掩成 `****1024` 只会把台账里唯一可读的字段变成噪音。
func maskTarget(ch notificationV1.Channel, target string) string {
	if ch == notificationV1.Channel_INTERNAL {
		return target
	}

	at := strings.LastIndex(target, "@")
	if at > 0 && at < len(target)-1 {
		local := target[:at]
		return local[:1] + "***" + target[at:]
	}

	if len(target) <= 4 {
		return "****"
	}
	return "****" + target[len(target)-4:]
}
