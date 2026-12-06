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

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"

	"go-wind-admin/pkg/middleware/auth"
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

	// 只有"即将到期租户"配了订阅（Create 走租户谓词强制落它自己的行）。
	subCtx := auth.NewContext(
		viewer.WithContext(context.Background(), viewer.NewUserContext(2101, expiringID, 0, "", nil)),
		&authenticationV1.UserTokenPayload{UserId: 2101, TenantId: trans.Ptr(expiringID), IsTenantAdmin: trans.Ptr(true)},
	)
	subRepo := data.NewNotificationSubscriptionRepoForTest(entClient)
	subID, err := subRepo.Create(subCtx, &notificationV1.NotificationSubscription{
		EventType: notificationV1.EventType_PLAN_EXPIRING.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Emails:    []string{"expiring@example.com"},
		IsEnabled: trans.Ptr(true),
	}, 2101)
	require.NoError(t, err)
	require.NotZero(t, subID)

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
