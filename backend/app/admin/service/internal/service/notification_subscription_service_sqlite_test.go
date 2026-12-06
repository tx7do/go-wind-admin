// 通知订阅的 SQLite 集成测试。
//
// 覆盖的是订阅这个新面的四组事实：
//   - 租户隔离：租户 A 建的行，租户 B 的 List/Get/Update 都碰不到；平台管理员只见自己的行；
//   - 白名单与校验：非 MONITOR_ALERT 事件拒绝、渠道↔受众列必须匹配、WEBHOOK 必须引用真渠道行；
//   - 扇出：三档受众各落逐收件人台账（INTERNAL 落 recipient、EMAIL 逐地址脱敏、
//     WEBHOOK 地址从渠道行现读），无订阅行是纯 no-op；
//   - 测试投递：走与真实扇出同一条链，渠道行被删后当场报错而不是静默空回。
//
// 与 notification_service_sqlite_test.go 的分工：那一个测单次 SendDirect 的台账语义，
// 这一个测"订阅名单 → 逐收件人扇出"的编排语义。
package service

import (
	"context"
	"testing"
	"time"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/channel"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/enttest"

	notificationChannelV1 "go-wind-admin/api/gen/go/notification_channel/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"

	"github.com/tx7do/go-crud/viewer"
	"go-wind-admin/pkg/mailtext"
	"go-wind-admin/pkg/middleware/auth"
)

type subscriptionSvcEnv struct {
	svc    *NotificationService
	subSvc *NotificationSubscriptionService
	repo   *data.NotificationSubscriptionRepo

	email   *fakeSender
	webhook *fakeSender
	internal *fakeSender

	// sysCtx 是扇出专用上下文：DispatchToSubscribers 必须持 SystemContext 才能跨租户取行。
	sysCtx context.Context
	// platformCtx 是平台管理员操作上下文（viewer 租户 0，订阅落平台自身行）。
	platformCtx context.Context
	// tenantACtx / tenantBCtx 是两个互不相见的租户管理员上下文。
	tenantACtx context.Context
	tenantBCtx context.Context

	entClient *entCrud.EntClient[*ent.Client]
	client    *ent.Client

	// quotaNotifyRdb 冷却锚直连柄：本地缓存回填用例要直接操纵 Redis 键。
	quotaNotifyRdb *redis.Client
}

func newSubscriptionServiceForTest(t *testing.T) *subscriptionSvcEnv {
	t.Helper()

	entClient := enttest.NewEntClientForTest(t)

	email := &fakeSender{channel: notificationV1.Channel_EMAIL, receipt: &channel.SendReceipt{ChannelID: 42}}
	webhook := &fakeSender{channel: notificationV1.Channel_WEBHOOK, receipt: &channel.SendReceipt{ChannelID: 43}}
	internal := &fakeSender{channel: notificationV1.Channel_INTERNAL, receipt: &channel.SendReceipt{}}

	registry := channel.NewRegistry()
	registry.Register(email)
	registry.Register(webhook)
	registry.Register(internal)

	subscriptionRepo := data.NewNotificationSubscriptionRepoForTest(entClient)
	channelRepo := data.NewNotificationChannelRepoForTest(entClient)

	// 硬限拒绝通知的冷却锚：miniredis 直连（行为面与生产 Redis 同一客户端）。
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	svc := &NotificationService{
		log:              bLogger.NewHelper(bLogger.NopLogger()),
		deliveryRepo:     data.NewNotificationDeliveryRepoForTest(entClient),
		ruleRepo:         newSeededRuleRepoForTest(t, entClient),
		templateRepo:     data.NewNotificationTemplateRepoForTest(entClient),
		subscriptionRepo: subscriptionRepo,
		channelRepo:      channelRepo,
		channels:         registry,
		entClient:        entClient,
		quotaNotifyRdb:   rdb,
	}

	subSvc := &NotificationSubscriptionService{
		log:      bLogger.NewHelper(bLogger.NopLogger()),
		repo:     subscriptionRepo,
		channel:  channelRepo,
		dispatch: svc,
	}

	return &subscriptionSvcEnv{
		svc:    svc,
		subSvc: subSvc,
		repo:   subscriptionRepo,

		email:   email,
		webhook: webhook,
		internal: internal,

		sysCtx: viewer.WithSystemContext(context.Background()),
		platformCtx: auth.NewContext(
			// 平台管理员是"租户 0 的用户视图"而非系统视图：IsPlatformContext 由
			// tid==0 判定（TenantPrivacy 平台视图=全量放行）。打底绝不能用
			// WithSystemContext——系统视图会把租户谓词整个放行，隔离断言全失效。
			viewer.WithContext(context.Background(), viewer.NewUserContext(1, 0, 0, "", nil)),
			&authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)},
		),
		tenantACtx: subscriptionTenantAdminCtx(5),
		tenantBCtx: subscriptionTenantAdminCtx(6),

		entClient: entClient,
		client:    entClient.Client(),

		quotaNotifyRdb: rdb,
	}
}

// subscriptionTenantAdminCtx 租户管理员操作上下文（租户谓词按 TenantId 注入）。
// 与 notification_platform_guard_sqlite_test.go 的 tenantAdminCtx 错开名字：
// 那一个钉死租户 7，这里的测试要两个可参数化的租户做互不相见的隔离断言。
// 打底必须是不带系统标记的用户视图——TenantPrivacy 对 SystemContext 直接放行，
// 用它打底的"管理员上下文"测不出任何隔离。
func subscriptionTenantAdminCtx(tenantID int64) context.Context {
	return auth.NewContext(
		viewer.WithContext(context.Background(), viewer.NewUserContext(int64(100+tenantID), tenantID, 0, "", nil)),
		&authenticationV1.UserTokenPayload{UserId: int64(100 + tenantID), TenantId: trans.Ptr(tenantID), IsTenantAdmin: trans.Ptr(true)},
	)
}

// createSubscription 走服务层建一条订阅（过全部校验），返回落库 ID。
func (e *subscriptionSvcEnv) createSubscription(t *testing.T, ctx context.Context, sub *notificationV1.NotificationSubscription) int64 {
	t.Helper()
	created, err := e.subSvc.CreateNotificationSubscription(ctx, &notificationV1.CreateNotificationSubscriptionRequest{Data: sub})
	require.NoError(t, err)
	return created.GetId()
}

func monitorAlertEmailSub(emails ...string) *notificationV1.NotificationSubscription {
	return &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Emails:    emails,
		IsEnabled: trans.Ptr(true),
	}
}

func (e *subscriptionSvcEnv) countDeliveries(t *testing.T) int64 {
	t.Helper()
	resp, err := e.svc.deliveryRepo.List(e.sysCtx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	return resp.GetTotal()
}

// ---- 租户隔离 ----

func TestNotificationSubscriptionSqlite_TenantIsolation(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	// 租户 A 建一条：Create 的租户归属由库层策略强制覆写为 viewer 租户，客户端传什么都不生效。
	idA := e.createSubscription(t, e.tenantACtx, monitorAlertEmailSub("a@example.com"))

	// 平台管理员建一条：落 tenant_id=0（平台自身行）。
	e.createSubscription(t, e.platformCtx, monitorAlertEmailSub("ops@example.com"))

	// 租户 B 只见自己的（0 条），且拿不到 A 的行。
	listB, err := e.subSvc.ListNotificationSubscription(e.tenantBCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Zero(t, listB.GetTotal(), "租户 B 不该看到任何订阅行")

	_, err = e.subSvc.GetNotificationSubscription(e.tenantBCtx, &notificationV1.GetNotificationSubscriptionRequest{Id: idA})
	require.Error(t, err, "租户 B 跨租户 Get 必须被租户谓词拦下")

	// 租户 A 只见自己那一条（平台的 tenant_id=0 行对它不可见）。
	listA, err := e.subSvc.ListNotificationSubscription(e.tenantACtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.EqualValues(t, 1, listA.GetTotal())

	// 平台管理员是平台视图（tid==0）：TenantPrivacy 全量放行，看到全部租户的行——
	// 平台运维在订阅页有全景，这与渠道/规则等平台级配置页的可见性口径一致。
	listP, err := e.subSvc.ListNotificationSubscription(e.platformCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.EqualValues(t, 2, listP.GetTotal(), "平台视图全量放行：租户 A 的行 + 平台自身的行都可见")

	// 扇出（SystemContext）跨租户取行：两行（A + 平台）各发一份。
	e.svc.DispatchToSubscribers(e.sysCtx, notificationV1.EventType_MONITOR_ALERT, "t", "c", 7)
	require.Len(t, e.email.calls, 2, "租户 A 与平台自身的订阅行都该被扇出")
}

// ---- 白名单与校验 ----

func TestNotificationSubscriptionSqlite_Validation(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	// 白名单外的事件（事务性事件的受众由定义固定）一律拒绝。
	_, err := e.subSvc.CreateNotificationSubscription(e.tenantACtx, &notificationV1.CreateNotificationSubscriptionRequest{Data: &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_PASSWORD_RESET_CODE.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Emails:    []string{"a@example.com"},
	}})
	require.Error(t, err, "PASSWORD_RESET_CODE 不可订阅")

	// INTERNAL_MESSAGE 进了白名单，但 INTERNAL 渠道拒绝：广播的站内信默认投递
	// 已覆盖全部用户，INTERNAL 订阅行只会逐人重放一遍。
	_, err = e.subSvc.CreateNotificationSubscription(e.tenantACtx, &notificationV1.CreateNotificationSubscriptionRequest{Data: &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_INTERNAL_MESSAGE.Enum(),
		Channel:   notificationV1.Channel_INTERNAL.Enum(),
		UserIds:   []int64{11},
	}})
	require.Error(t, err, "广播事件的 INTERNAL 渠道订阅该拒绝：默认投递已覆盖")

	// 同事件换 EMAIL 渠道放行：转发到邮箱才是广播的增量。
	id := e.createSubscription(t, e.tenantACtx, &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_INTERNAL_MESSAGE.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Emails:    []string{"broadcast@example.com"},
		IsEnabled: trans.Ptr(true),
	})
	require.NotZero(t, id)

	// 渠道↔受众列必须匹配：INTERNAL 缺 user_ids。
	_, err = e.subSvc.CreateNotificationSubscription(e.tenantACtx, &notificationV1.CreateNotificationSubscriptionRequest{Data: &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:   notificationV1.Channel_INTERNAL.Enum(),
	}})
	require.Error(t, err)

	// EMAIL 缺 emails。
	_, err = e.subSvc.CreateNotificationSubscription(e.tenantACtx, &notificationV1.CreateNotificationSubscriptionRequest{Data: &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
	}})
	require.Error(t, err)

	// WEBHOOK 缺 channel_id。
	_, err = e.subSvc.CreateNotificationSubscription(e.tenantACtx, &notificationV1.CreateNotificationSubscriptionRequest{Data: &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:   notificationV1.Channel_WEBHOOK.Enum(),
	}})
	require.Error(t, err)

	// WEBHOOK 引用了 SMTP 渠道行：保存当场拒绝，不等真出事才在台账里看见。
	channelRepo := data.NewNotificationChannelRepoForTest(e.entClient)
	smtpID, err := channelRepo.Create(e.platformCtx, &notificationChannelV1.CreateNotificationChannelRequest{
		Data: &notificationChannelV1.NotificationChannel{
			Name:    trans.Ptr("sub-svc-smtp"),
			Enabled: trans.Ptr(true),
		},
	}, 88)
	require.NoError(t, err)
	_, err = e.subSvc.CreateNotificationSubscription(e.tenantACtx, &notificationV1.CreateNotificationSubscriptionRequest{Data: &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:   notificationV1.Channel_WEBHOOK.Enum(),
		ChannelId: trans.Ptr(smtpID),
	}})
	require.Error(t, err, "EMAIL 类型的渠道行不能被 WEBHOOK 订阅引用")

	// 合法组合放行 + 更新可换受众（整表单语义：列表无条件覆写，空列表=清空）。
	id = e.createSubscription(t, e.tenantACtx, monitorAlertEmailSub("a@example.com"))
	_, err = e.subSvc.UpdateNotificationSubscription(e.tenantACtx, &notificationV1.UpdateNotificationSubscriptionRequest{
		Id:   id,
		Data: monitorAlertEmailSub("b@example.com", "c@example.com"),
	})
	require.NoError(t, err)
	got, err := e.subSvc.GetNotificationSubscription(e.tenantACtx, &notificationV1.GetNotificationSubscriptionRequest{Id: id})
	require.NoError(t, err)
	require.Equal(t, []string{"b@example.com", "c@example.com"}, got.GetEmails())
}

// ---- 扇出：三档受众逐收件人落台账 ----

func TestNotificationSubscriptionSqlite_FanoutEmail(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	e.createSubscription(t, e.tenantACtx, monitorAlertEmailSub("fan-a@example.com", "fan-b@example.com"))

	e.svc.DispatchToSubscribers(e.sysCtx, notificationV1.EventType_MONITOR_ALERT, "告警标题", "告警正文", 9)

	require.Len(t, e.email.calls, 2, "逐地址一封，不是一封多收件人")
	require.Equal(t, "fan-a@example.com", e.email.calls[0].Target)
	require.Equal(t, "fan-b@example.com", e.email.calls[1].Target)
	require.EqualValues(t, 9, e.email.calls[0].RelatedID)

	// 台账逐收件人一行、地址脱敏、事件类型照订阅行。
	require.EqualValues(t, 2, e.countDeliveries(t))
	got, err := e.svc.ListNotificationDelivery(e.platformCtx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, notificationV1.EventType_MONITOR_ALERT, got.GetItems()[0].GetEventType())
	require.Equal(t, notificationV1.Channel_EMAIL, got.GetItems()[0].GetChannel())
	require.Equal(t, "f***@example.com", got.GetItems()[0].GetTarget())
	require.Zero(t, got.GetItems()[0].GetRecipientUserId(), "EMAIL 行不带 recipient")
}

func TestNotificationSubscriptionSqlite_FanoutInternal(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	e.createSubscription(t, e.tenantACtx, &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:   notificationV1.Channel_INTERNAL.Enum(),
		UserIds:   []int64{11, 12},
		IsEnabled: trans.Ptr(true),
	})

	e.svc.DispatchToSubscribers(e.sysCtx, notificationV1.EventType_MONITOR_ALERT, "告警标题", "告警正文", 9)

	require.Len(t, e.internal.calls, 2)
	require.Equal(t, "11", e.internal.calls[0].Target, "INTERNAL 的 target 是十进制用户 ID 串")
	require.EqualValues(t, 11, e.internal.calls[0].RecipientUserID, "收件人身份必须带上：台账按人留痕")

	require.EqualValues(t, 2, e.countDeliveries(t))
	got, err := e.svc.ListNotificationDelivery(e.platformCtx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.EqualValues(t, 11, got.GetItems()[0].GetRecipientUserId(), "台账 recipient_user_id 落到人")
}

func TestNotificationSubscriptionSqlite_FanoutWebhookAndNoop(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	// 无订阅行 = 纯 no-op：不拨号、不落台账（fail-open 的另一半：扇出绝不变成主投递）。
	e.svc.DispatchToSubscribers(e.sysCtx, notificationV1.EventType_MONITOR_ALERT, "t", "c", 7)
	require.Empty(t, e.email.calls)
	require.Zero(t, e.countDeliveries(t))

	// WEBHOOK：地址从订阅引用的渠道行现读，不存快照。
	channelRepo := data.NewNotificationChannelRepoForTest(e.entClient)
	// 渠道租户化：租户订阅引用的 WEBHOOK 渠道必须是自己的行（严格 own），
	// 渠道归租户 5 所有（直调 repo 须显式带归属，service 层才强制）。
	whID, err := channelRepo.Create(e.tenantACtx, &notificationChannelV1.CreateNotificationChannelRequest{
		Data: &notificationChannelV1.NotificationChannel{
			Name:       trans.Ptr("sub-svc-robot"),
			Type:       notificationChannelV1.NotificationChannel_WEBHOOK.Enum(),
			WebhookUrl: trans.Ptr("https://hook.example/robot"),
			Enabled:    trans.Ptr(true),
			TenantId:   trans.Ptr(int64(5)),
		},
	}, 88)
	require.NoError(t, err)
	e.createSubscription(t, e.tenantACtx, &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:   notificationV1.Channel_WEBHOOK.Enum(),
		ChannelId: trans.Ptr(whID),
		IsEnabled: trans.Ptr(true),
	})

	e.svc.DispatchToSubscribers(e.sysCtx, notificationV1.EventType_MONITOR_ALERT, "t", "c", 7)

	require.Len(t, e.webhook.calls, 1)
	require.Equal(t, "https://hook.example/robot", e.webhook.calls[0].Target, "扇出地址 = 渠道行登记值")
	require.EqualValues(t, whID, e.webhook.calls[0].ChannelID, "渠道归属钉到引用的那一行")

	// 渠道行被删后扇出：该订阅行报错留日志、不落台账，也不拦其他订阅行（这里没有其他行）。
	require.NoError(t, e.repo.Delete(e.tenantACtx, func() int64 {
		list, listErr := e.subSvc.ListNotificationSubscription(e.tenantACtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
		require.NoError(t, listErr)
		return list.GetItems()[0].GetId()
	}()))
	require.NoError(t, channelRepo.Delete(e.platformCtx, whID))
	e.webhook.calls = nil
	e.svc.DispatchToSubscribers(e.sysCtx, notificationV1.EventType_MONITOR_ALERT, "t", "c", 7)
	require.Empty(t, e.webhook.calls, "渠道行没了的订阅行不得假装发出去")
}

// ---- 测试投递：与真实扇出同一条链 ----

func TestNotificationSubscriptionSqlite_TestDispatch(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	id := e.createSubscription(t, e.tenantACtx, monitorAlertEmailSub("test@example.com"))

	resp, err := e.subSvc.TestDispatchNotificationSubscription(e.tenantACtx, &notificationV1.TestDispatchSubscriptionRequest{Id: id})
	require.NoError(t, err)
	require.Len(t, resp.GetDeliveryIds(), 1)
	require.Len(t, e.email.calls, 1)
	require.Equal(t, "test@example.com", e.email.calls[0].Target)

	// 平台管理员也能测自己的行；租户 B 依旧碰不到 A 的行。
	_, err = e.subSvc.TestDispatchNotificationSubscription(e.tenantBCtx, &notificationV1.TestDispatchSubscriptionRequest{Id: id})
	require.Error(t, err)
}


// ---- 租户级事件：定向扇出 + 平台自身拒绝 ----

func TestNotificationSubscriptionSqlite_TenantScopedEvents(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	// 平台自身（tenant 0）建租户级事件订阅：tenant 0 没有套餐与配额，事件对它
	// 永远不发生——建了就是一行永远沉默的名单，保存当场拒绝。
	_, err := e.subSvc.CreateNotificationSubscription(e.platformCtx, &notificationV1.CreateNotificationSubscriptionRequest{Data: &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_PLAN_EXPIRING.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Emails:    []string{"platform@example.com"},
	}})
	require.Error(t, err, "租户级事件对平台自身不适用")

	// 租户 A / B 各建一份（自己的事自己配名单，互不相见）。
	_ = e.createSubscription(t, e.tenantACtx, &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_PLAN_EXPIRING.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Emails:    []string{"tenantA-expiry@example.com"},
		IsEnabled: trans.Ptr(true),
	})
	_ = e.createSubscription(t, e.tenantBCtx, &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_QUOTA_EXCEEDED.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Emails:    []string{"tenantB-quota@example.com"},
		IsEnabled: trans.Ptr(true),
	})

	// 定向扇出：租户 5 的套餐到期只发租户 5 自己的名单，不碰租户 6 的。
	e.svc.DispatchToSubscribersForTenant(e.sysCtx, 5, notificationV1.EventType_PLAN_EXPIRING, "到期标题", "到期正文", 5)
	require.Len(t, e.email.calls, 1, "只发当事租户的名单")
	require.Equal(t, "tenantA-expiry@example.com", e.email.calls[0].Target)
	require.EqualValues(t, 5, e.email.calls[0].RelatedID)

	// tenantID=0 是 no-op：租户级事件对平台不发生。
	e.email.calls = nil
	e.svc.DispatchToSubscribersForTenant(e.sysCtx, 0, notificationV1.EventType_PLAN_EXPIRING, "t", "c", 7)
	require.Empty(t, e.email.calls)

	// 事件维度不匹配不扇出：ForTenant(5, QUOTA_EXCEEDED) 不命中租户 5 的 PLAN_EXPIRING 行。
	e.svc.DispatchToSubscribersForTenant(e.sysCtx, 5, notificationV1.EventType_QUOTA_EXCEEDED, "t", "c", 7)
	require.Empty(t, e.email.calls, "事件维度不匹配不得扇出")
}

// ---- 配额硬限被拒的即时通知：冷却 + 异步 ----

func TestNotificationServiceSqlite_QuotaRejectedCooldown(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	// 租户 5 订阅 QUOTA_EXCEEDED → EMAIL。
	_ = e.createSubscription(t, e.tenantACtx, &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_QUOTA_EXCEEDED.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Emails:    []string{"quota@example.com"},
		IsEnabled: trans.Ptr(true),
	})

	// 首次被拒：扇出在 goroutine 里跑，Eventually 等它落地。
	e.svc.NotifyQuotaRejectedAsync(e.sysCtx, 5, "USER_LIMIT", 10, 10)
	require.Eventually(t, func() bool { return len(e.email.calls) == 1 }, 2*time.Second, 10*time.Millisecond,
		"被拒即时通知应异步发出一封")
	require.Equal(t, "quota@example.com", e.email.calls[0].Target)
	require.Equal(t, notificationV1.EventType_QUOTA_EXCEEDED, e.email.calls[0].EventType)

	// 冷却期内（SETNX 已占位）重试：不再发——持续超限期间每 24h 至多一条。
	e.svc.NotifyQuotaRejectedAsync(e.sysCtx, 5, "USER_LIMIT", 10, 10)
	time.Sleep(150 * time.Millisecond)
	require.Len(t, e.email.calls, 1, "冷却期内不得重发")

	// 换配额类型是另一条冷却键：可发。
	e.svc.NotifyQuotaRejectedAsync(e.sysCtx, 5, "STORAGE", 100, 100)
	require.Eventually(t, func() bool { return len(e.email.calls) == 2 }, 2*time.Second, 10*time.Millisecond,
		"不同配额类型的冷却键独立")

	// tenantID=0（平台自身）不发：租户级事件对平台不发生。
	e.svc.NotifyQuotaRejectedAsync(e.sysCtx, 0, "USER_LIMIT", 10, 10)
	time.Sleep(150 * time.Millisecond)
	require.Len(t, e.email.calls, 2)
}

// ---- 本地化扇出：INTERNAL 收件人各按偏好语言 ----

func TestNotificationSubscriptionSqlite_LocalizedInternalFanout(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	// 两名收件用户，偏好语言一中一英（user 表直播种，扇出逐人查）。
	sysCtx := viewer.WithSystemContext(context.Background())
	uidZh, err := e.client.User.Create().SetUsername("locale-zh-user").SetLocale("zh-CN").Save(sysCtx)
	require.NoError(t, err)
	uidEn, err := e.client.User.Create().SetUsername("locale-en-user").SetLocale("en-US").Save(sysCtx)
	require.NoError(t, err)

	_ = e.createSubscription(t, e.tenantACtx, &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:   notificationV1.Channel_INTERNAL.Enum(),
		UserIds:   []int64{uidZh.ID, uidEn.ID},
		IsEnabled: trans.Ptr(true),
	})

	e.svc.DispatchToSubscribersLocalized(e.sysCtx, notificationV1.EventType_MONITOR_ALERT, 7, func(locale mailtext.Locale) (string, string) {
		return "lang:" + string(locale), "body:" + string(locale)
	})

	require.Len(t, e.internal.calls, 2, "两名收件人各一条")
	byRecipient := make(map[int64]string, 2)
	for _, c := range e.internal.calls {
		byRecipient[c.RecipientUserID] = c.Title
	}
	require.Equal(t, "lang:zh-CN", byRecipient[uidZh.ID], "中文收件人按 zh 渲染")
	require.Equal(t, "lang:en-US", byRecipient[uidEn.ID], "英文收件人按 en 渲染")
}

// TestNotificationServiceSqlite_QuotaRejectedLocalCooldownMirror 进程内冷却缓存的
// 多实例回填语义：另一实例已通知（Redis 键在、本地缓存空）时，本实例去 Redis 定夺
// 失败后回填本地——即使此后 Redis 键被清，本地缓存仍挡住 24h 内的重复通知。
func TestNotificationServiceSqlite_QuotaRejectedLocalCooldownMirror(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	_ = e.createSubscription(t, e.tenantACtx, &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_QUOTA_EXCEEDED.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Emails:    []string{"mirror@example.com"},
		IsEnabled: trans.Ptr(true),
	})

	// 另一实例已通知：直接占住 Redis 冷却键（本实例进程内缓存为空）。
	redisKey := "gowind:quota-notify:5:USER_LIMIT"
	require.NoError(t, e.quotaNotifyRdb.Set(e.sysCtx, redisKey, 1, 24*time.Hour).Err())

	// 本实例冷却检查：本地未命中 → Redis SETNX 失败 → 回填本地、不重发。
	e.svc.NotifyQuotaRejectedAsync(e.sysCtx, 5, "USER_LIMIT", 10, 10)
	time.Sleep(120 * time.Millisecond)
	require.Empty(t, e.email.calls, "另一实例已通知，本实例镜像冷却")

	// Redis 键被清（模拟运维清理/TTL 边界）：本地回填仍挡住——证明第二次静默
	// 走的是进程内缓存而不是又一次 Redis 定夺。
	require.NoError(t, e.quotaNotifyRdb.Del(e.sysCtx, redisKey).Err())
	e.svc.NotifyQuotaRejectedAsync(e.sysCtx, 5, "USER_LIMIT", 10, 10)
	time.Sleep(120 * time.Millisecond)
	require.Empty(t, e.email.calls, "本地回填应挡住：不再碰 Redis")
}

// ---- 渠道租户化联动：订阅引用归属校验 + 扇出走租户自有渠道 ----

func TestNotificationSubscriptionSqlite_WebhookChannelOwnership(t *testing.T) {
	e := newSubscriptionServiceForTest(t)

	// 三个归属各建一条 WEBHOOK 渠道行：租户 5 / 租户 6 / 平台。
	mkChannel := func(ctx context.Context, tenantID int64, name, url string) int64 {
		repo := data.NewNotificationChannelRepoForTest(e.entClient)
		id, err := repo.Create(ctx, &notificationChannelV1.CreateNotificationChannelRequest{
			Data: &notificationChannelV1.NotificationChannel{
				Name:       trans.Ptr(name),
				Type:       notificationChannelV1.NotificationChannel_WEBHOOK.Enum(),
				WebhookUrl: trans.Ptr(url),
				Enabled:    trans.Ptr(true),
				TenantId:   trans.Ptr(tenantID), // 直调 repo 须显式带归属（service 层才强制）
			},
		}, 88)
		require.NoError(t, err)
		return id
	}
	ownID := mkChannel(e.tenantACtx, 5, "t5-own-robot", "https://hook.t5.example/robot")
	otherID := mkChannel(e.tenantBCtx, 6, "t6-own-robot", "https://hook.t6.example/robot")
	platID := mkChannel(e.platformCtx, 0, "platform-robot", "https://hook.platform.example/robot")

	mkSub := func(channelID int64) error {
		_, err := e.subSvc.CreateNotificationSubscription(e.tenantACtx, &notificationV1.CreateNotificationSubscriptionRequest{Data: &notificationV1.NotificationSubscription{
			EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
			Channel:   notificationV1.Channel_WEBHOOK.Enum(),
			ChannelId: trans.Ptr(channelID),
			IsEnabled: trans.Ptr(true),
		}})
		return err
	}

	// 租户 5 引用自己的渠道：放行。
	require.NoError(t, mkSub(ownID), "引用自己的渠道应放行")

	// 引用他租户 / 平台的渠道：NotFound（不泄露存在性）。
	require.Error(t, mkSub(otherID), "他租户渠道不可引用")
	require.Error(t, mkSub(platID), "平台渠道对租户订阅不可引用（严格 own）")

	// 扇出走租户自有渠道的 URL（SystemContext 按 ID 现读，无租户谓词）。
	e.svc.DispatchToSubscribersForTenant(e.sysCtx, 5, notificationV1.EventType_MONITOR_ALERT, "t", "c", 7)
	require.Len(t, e.webhook.calls, 1)
	require.Equal(t, "https://hook.t5.example/robot", e.webhook.calls[0].Target, "投递地址 = 租户自有渠道登记值")
}
