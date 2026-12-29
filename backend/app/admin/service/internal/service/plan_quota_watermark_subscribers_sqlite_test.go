// 水位扫描服务的订阅扇出（PLAN_EXPIRING 到期窗口）SQLite 集成测试。
//
// notifyPlanExpiringSubscribers 只依赖 entClient 与扇出缝，因此这里用最小环境：
// 真 entClient 播种租户（窗口内/已到期/窗口外/非 ON 四种布局）+ 记录取名的扇出
// 替身，直接调私有方法断言。QUOTA_EXCEEDED 的扇出点在 AsyncPlanQuotaWatermarkScan
// 的租户循环里（渲染清单后、管理员检查前），其触发布局由数据层
// quota_watermark_scan_test.go 的 ScanQuotaWatermarks 用例覆盖，此处不重复整套
// 套餐/配额播种——两条扇出走的是同一个 DispatchToSubscribersForTenant 缝。
package service

import (
	"context"
	"testing"
	"time"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/stretchr/testify/require"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/tenant"
	"go-wind-admin/app/admin/service/internal/data/enttest"

	"go-wind-admin/pkg/task"

	entUser "go-wind-admin/app/admin/service/internal/data/ent/user"
	planquota "go-wind-admin/app/admin/service/internal/data/ent/planquota"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
)

// recordingSubscriber TenantEventSubscriber 替身：记下每次定向扇出供断言。
type recordingSubscriber struct {
	calls []subscriberFanoutCall
}

type subscriberFanoutCall struct {
	tenantID  int64
	eventType notificationV1.EventType
	title     string
	content   string
	relatedID int64
}

func (r *recordingSubscriber) DispatchToSubscribersForTenant(_ context.Context, tenantID int64, eventType notificationV1.EventType, title, content string, relatedId int64) {
	r.calls = append(r.calls, subscriberFanoutCall{
		tenantID:  tenantID,
		eventType: eventType,
		title:     title,
		content:   content,
		relatedID: relatedId,
	})
}

func newWatermarkSubscriberEnv(t *testing.T) (*PlanQuotaWatermarkService, *recordingSubscriber, *entCrud.EntClient[*ent.Client]) {
	t.Helper()

	entClient := enttest.NewEntClientForTest(t)
	rec := &recordingSubscriber{}
	svc := &PlanQuotaWatermarkService{
		log:         bLogger.NewHelper(bLogger.NopLogger()),
		entClient:   entClient,
		subscribers: rec,
	}
	return svc, rec, entClient
}

// newInternalMessageServiceForTestWithClient 与 newInternalMessageServiceForTest
// 同构，但复用调用方的 entClient（水位链路要求全部仓库同库）。
func newInternalMessageServiceForTestWithClient(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *InternalMessageService {
	t.Helper()
	return &InternalMessageService{
		log:                          bLogger.NewHelper(bLogger.NopLogger()),
		internalMessageRepo:          data.NewInternalMessageRepoForTest(entClient),
		internalMessageCategoryRepo:  data.NewInternalMessageCategoryRepoForTest(entClient),
		internalMessageRecipientRepo: data.NewInternalMessageRecipientRepoForTest(entClient),
		userRepo:                     &internalMessageServiceUserRepoStub{},
		authenticator:                nil,
		clientType:                   authenticationV1.ClientType_admin,
		internalMessagePublisher:     noopInternalMessagePublisher{},
		notifier:                     unwiredNotifier{},
	}
}

func TestPlanQuotaWatermarkSqlite_PlanExpiringFanout(t *testing.T) {
	svc, rec, entClient := newWatermarkSubscriberEnv(t)

	now := time.Now()

	// 四租户布局：窗口内即将到期 / 已到期未处置 / 窗口外 / 非 ON（已被处置）。
	seed := func(name string, expiredAt time.Time, status *tenant.Status) int64 {
		builder := entClient.Client().Tenant.Create().SetName(name).SetNillableExpiredAt(&expiredAt)
		if status != nil {
			builder = builder.SetStatus(*status)
		}
		created, err := builder.Save(context.Background())
		require.NoError(t, err)
		return created.ID
	}
	expiringID := seed("即将到期租户", now.Add(3*24*time.Hour), nil)
	expiredID := seed("已到期租户", now.Add(-2*24*time.Hour), nil)
	farID := seed("远期租户", now.Add(30*24*time.Hour), nil)
	offStatus := tenant.StatusExpired
	offID := seed("已处置租户", now.Add(-1*24*time.Hour), &offStatus)

	// 只有"即将到期租户"配了订阅（订阅已并入路由规则：租户 5/租户 N 的订阅规则行）。
	ruleRepo := data.NewNotificationRuleRepoForTest(entClient)
	_, err := ruleRepo.Create(
		viewer.WithSystemContext(context.Background()),
		&notificationV1.NotificationRule{
			EventType: notificationV1.EventType_PLAN_EXPIRING.Enum(),
			Channel:   notificationV1.Channel_EMAIL.Enum(),
			TenantId:  trans.Ptr(expiringID),
			Emails:    []string{"expiring@example.com"},
			IsEnabled: trans.Ptr(true),
		}, 2101,
	)
	require.NoError(t, err)

	svc.notifyPlanExpiringSubscribers(viewer.WithSystemContext(context.Background()), now)

	require.Len(t, rec.calls, 2, "窗口内两个租户各扇出一次（已到期催办 + 即将到期提醒），窗口外与非 ON 不发")
	seen := make(map[int64]subscriberFanoutCall, len(rec.calls))
	for _, c := range rec.calls {
		seen[c.tenantID] = c
		require.Equal(t, notificationV1.EventType_PLAN_EXPIRING, c.eventType)
		require.EqualValues(t, c.tenantID, c.relatedID, "related_id 指回租户本体")
	}
	require.Contains(t, seen, expiringID, "窗口内租户被扇出")
	require.Contains(t, seen, expiredID, "已到期未处置的租户每日催办")

	// 话术分档：已过期说"已过期"，未过期说"剩余"（标题都带租户名）。
	require.Contains(t, seen[expiredID].content, "已过期")
	require.Contains(t, seen[expiringID].content, "剩余")
	require.Contains(t, seen[expiringID].title, "即将到期租户")

	// 窗口外与非 ON 的租户不在扇出名单里。
	require.NotContains(t, seen, farID, "距到期 30 天的租户不提醒")
	require.NotContains(t, seen, offID, "非 ON（已被处置）的租户不再催办")

	// 订阅名单本身没有行（已到期租户没配订阅）也不报错：扇出是 no-op，
	// 台账零新增——补一次显式调用验证静默路径。
	before, err := data.NewNotificationDeliveryRepoForTest(entClient).List(
		viewer.WithSystemContext(context.Background()),
		&paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))},
	)
	require.NoError(t, err)
	svc.notifyPlanExpiringSubscribers(viewer.WithSystemContext(context.Background()), now.Add(24*time.Hour))
	after, err := data.NewNotificationDeliveryRepoForTest(entClient).List(
		viewer.WithSystemContext(context.Background()),
		&paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))},
	)
	require.NoError(t, err)
	require.Equal(t, before.GetTotal(), after.GetTotal(), "无订阅行的租户扇出是 no-op（fail-open 的另一半）")
}

// ---- AsyncPlanQuotaWatermarkScan 全链路（扫描→归组→渲染→站内信→扇出）----
//
// 数据层 ScanQuotaWatermarks 的判定矩阵由 quota_watermark_scan_test.go 覆盖；
// 这里把服务链路钉住：命中租户归组为一条站内信、收件行落管理员、订阅扇出缝
// 被调、deliverOne 的消息+收件双写。

// TestPlanQuotaWatermarkSqlite_ScanDeliversGroupedMessage 命中租户的完整投递链。
func TestPlanQuotaWatermarkSqlite_ScanDeliversGroupedMessage(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	client := entClient.Client()

	plan, err := client.Plan.Create().Save(ctx)
	require.NoError(t, err)
	require.NoError(t, client.PlanQuota.Create().
		SetPlanID(plan.ID).
		SetQuotaType(planquota.QuotaTypeApiCall).
		SetQuotaValue(2).
		Exec(ctx))
	// 管理员用户行：服务链要查 User（locale 判定 + 存在性），不能只靠 tenant.admin_user_id
	adminUser, uerr := client.User.Create().
		SetUsername("wm-admin").
		SetStatus(entUser.StatusNormal).
		Save(ctx)
	require.NoError(t, uerr, "种子管理员用户应成功")
	hitTenant, err := client.Tenant.Create().
		SetName("水位租户扫描").
		SetCode("WM_SCAN").
		SetStatus(tenant.StatusOn).
		SetAdminUserID(adminUser.ID).
		SetPlanID(plan.ID).
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, client.ApiAuditLog.Create().SetTenantID(hitTenant.ID).Exec(ctx))
	require.NoError(t, client.ApiAuditLog.Create().SetTenantID(hitTenant.ID).Exec(ctx))

	rec := &recordingSubscriber{}
	msgSvc := newInternalMessageServiceForTestWithClient(t, entClient)
	svc := &PlanQuotaWatermarkService{
		log:              bLogger.NewHelper(bLogger.NewStdLogger()),
		tenantUsageRepo:  data.NewTenantUsageRepoForTest(entClient, nil),
		aiUsageLogRepo:   data.NewAiUsageLogRepoForTest(entClient),
		internalMessages: msgSvc,
		internalMsgRepo:  data.NewInternalMessageRepoForTest(entClient),
		entClient:        entClient,
		subscribers:      rec,
	}
	// RegisterSubscriberFanout 换装：扇出缝替换为计数替身（装配缝语义）
	fresh := &recordingSubscriber{}
	svc.RegisterSubscriberFanout(fresh)
	require.Len(t, fresh.calls, 0, "装配本身不触发扇出")
	svc.RegisterSubscriberFanout(rec)

	require.NoError(t, svc.AsyncPlanQuotaWatermarkScan("plan_quota_watermark", &task.PlanQuotaWatermarkTaskData{}))

	// 站内信主行：标题含租户名
	messages, err := client.InternalMessage.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, messages, 1, "命中租户应产出一条站内信")
	require.Contains(t, *messages[0].Title, "水位租户扫描")

	// 收件行落管理员 77
	recipients, err := client.InternalMessageRecipient.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, recipients, 1)
	require.Equal(t, adminUser.ID, *recipients[0].RecipientUserID)

	// 订阅扇出缝被调
	require.Len(t, rec.calls, 1)
	require.Equal(t, hitTenant.ID, rec.calls[0].tenantID)
}

// TestPlanQuotaWatermarkSqlite_ScanNoHits 空命中：不出消息、不扇出、不报错。
func TestPlanQuotaWatermarkSqlite_ScanNoHits(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	rec := &recordingSubscriber{}
	svc := &PlanQuotaWatermarkService{
		log:             bLogger.NewHelper(bLogger.NopLogger()),
		tenantUsageRepo: data.NewTenantUsageRepoForTest(entClient, nil),
		aiUsageLogRepo:  data.NewAiUsageLogRepoForTest(entClient),
		internalMsgRepo: data.NewInternalMessageRepoForTest(entClient),
		entClient:       entClient,
		subscribers:     rec,
	}
	require.NoError(t, svc.AsyncPlanQuotaWatermarkScan("plan_quota_watermark", &task.PlanQuotaWatermarkTaskData{}))
	require.Empty(t, rec.calls)

	// 空表扫描也无消息
	n, err := entClient.Client().InternalMessage.Query().Count(enttest.NewSystemContext(context.Background()))
	require.NoError(t, err)
	require.Zero(t, n)
}

// TestPlanQuotaWatermarkSqlite_DeliverOne deliverOne：消息行 + 收件行双写。
func TestPlanQuotaWatermarkSqlite_DeliverOne(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	msgSvc := newInternalMessageServiceForTestWithClient(t, entClient)
	svc := &PlanQuotaWatermarkService{
		log:              bLogger.NewHelper(bLogger.NopLogger()),
		internalMessages: msgSvc,
		internalMsgRepo:  data.NewInternalMessageRepoForTest(entClient),
		entClient:        entClient,
	}
	require.NoError(t, svc.deliverOne(ctx, 77, "水位标题", "水位正文"))

	messages, err := entClient.Client().InternalMessage.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, messages, 1)
	require.Equal(t, "水位标题", *messages[0].Title)

	recipients, err := entClient.Client().InternalMessageRecipient.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, recipients, 1)
	require.Equal(t, int64(77), *recipients[0].RecipientUserID)
}
