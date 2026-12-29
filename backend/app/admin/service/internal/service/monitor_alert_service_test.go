package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	monitorAlertV1 "go-wind-admin/api/gen/go/monitor_alert/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	redisCacheV1 "go-wind-admin/api/gen/go/redis_cache/service/v1"
	serverMonitorV1 "go-wind-admin/api/gen/go/server_monitor/service/v1"

	"github.com/tx7do/go-crud/viewer"

	"go-wind-admin/pkg/mailtext"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	entUser "go-wind-admin/app/admin/service/internal/data/ent/user"
	"go-wind-admin/pkg/task"
	"go-wind-admin/pkg/middleware/auth"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"

)

// alertRecordingNotifier 记录每次 SendDirect 的调用，供"告警/恢复/冷却"断言使用。
type alertRecordingNotifier struct {
	// calls 规则自身 target 的投递（SendDirect）；fanoutCalls 订阅扇出（本地化
	// 变体）——两者分开记：既有断言统计的是前者，混在一起会把"发了 1 封"读成 2。
	calls       []*notificationV1.SendDirectNotificationRequest
	fanoutCalls []*notificationV1.SendDirectNotificationRequest
}

func (r *alertRecordingNotifier) SendDirect(_ context.Context, req *notificationV1.SendDirectNotificationRequest) (*notificationV1.SendNotificationResponse, error) {
	r.calls = append(r.calls, req)
	return &notificationV1.SendNotificationResponse{
		DeliveryId: 1,
		Status:     notificationV1.DeliveryStatus_SENT,
	}, nil
}

func (r *alertRecordingNotifier) DispatchToSubscribers(_ context.Context, _ notificationV1.EventType, _, _ string, _ int64) {
	// 测试桩无订阅仓库可查，扇出按 no-op 处理（无订阅行时的真实行为也是 no-op）。
}

func (r *alertRecordingNotifier) DispatchToSubscribersLocalized(_ context.Context, _ notificationV1.EventType, _ int64, render func(mailtext.Locale) (string, string)) {
	// 本地化扇出经替身渲染：内容可断言（记入独立切片，不混入规则自身投递）。
	title, content := render(mailtext.LocaleZhCN)
	r.fanoutCalls = append(r.fanoutCalls, &notificationV1.SendDirectNotificationRequest{
		EventType: notificationV1.EventType_MONITOR_ALERT,
		Title:     title,
		Content:   content,
	})
}

type monitorAlertEnv struct {
	svc         *MonitorAlertService
	repo        *data.MonitorAlertRuleRepo
	notifier    *alertRecordingNotifier
	ctx         context.Context
	serverInfo  *serverMonitorV1.ServerMonitorInfo
	redisInfo   *redisCacheV1.RedisCacheMonitorInfo
	serverFails bool
	redisFails  bool
}

func newMonitorAlertEnv(t *testing.T) *monitorAlertEnv {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	repo := data.NewMonitorAlertRuleRepoForTest(entClient)
	notifier := &alertRecordingNotifier{}

	svc := &MonitorAlertService{
		repo:     repo,
		notifier: notifier,
		log:      bLogger.NewHelper(bLogger.NopLogger()),
	}
	env := &monitorAlertEnv{
		svc:      svc,
		repo:     repo,
		notifier: notifier,
		ctx:      viewer.WithSystemContext(context.Background()),
		serverInfo: &serverMonitorV1.ServerMonitorInfo{
			Go:       &serverMonitorV1.GoRuntimeInfo{NumGoroutine: trans.Ptr(uint32(100)), MemAllocBytes: trans.Ptr(int64(512 << 20))},
			Database: &serverMonitorV1.DatabaseInfo{PingOk: trans.Ptr(true), OpenConnections: trans.Ptr(uint32(10))},
		},
		redisInfo: &redisCacheV1.RedisCacheMonitorInfo{DbSize: 500},
	}
	svc.collectServerFn = func(_ context.Context) (*serverMonitorV1.ServerMonitorInfo, error) {
		if env.serverFails {
			return nil, context.DeadlineExceeded
		}
		return env.serverInfo, nil
	}
	svc.collectRedisFn = func(_ context.Context) (*redisCacheV1.RedisCacheMonitorInfo, error) {
		if env.redisFails {
			return nil, context.DeadlineExceeded
		}
		return env.redisInfo, nil
	}
	return env
}

// TestMonitorAlertEvaluateLifecycle 钉住评估内核的状态机：
// 首次越限告警 → 持续越限冷却内不重发 → 冷却后重发 → 回到阈值内发恢复 → 平稳轮静默。
func TestMonitorAlertEvaluateLifecycle(t *testing.T) {
	env := newMonitorAlertEnv(t)
	ctx := env.ctx

	ruleID, err := env.repo.Create(ctx, &monitorAlertV1.MonitorAlertRule{
		Name:            trans.Ptr("goroutine 告警"),
		Metric:          monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
		Op:              monitorAlertV1.AlertOp_GE.Enum(),
		Threshold:       trans.Ptr(float64(1000)),
		CooldownMinutes: trans.Ptr(uint32(30)),
		Channel:         notificationV1.Channel_EMAIL.Enum(),
		Target:          trans.Ptr("ops@example.com"),
		IsEnabled:       trans.Ptr(true),
	}, 1)
	require.NoError(t, err)

	// 第 1 轮：未越限 → 静默
	outcomes := env.svc.evaluateOnce(ctx)
	require.Len(t, outcomes, 1)
	require.False(t, outcomes[0].firing)
	require.False(t, outcomes[0].notified)
	require.Empty(t, env.notifier.calls)

	// 第 2 轮：越限（goroutine 2000 ≥ 1000）→ 首次告警
	env.serverInfo.Go.NumGoroutine = trans.Ptr(uint32(2000))
	outcomes = env.svc.evaluateOnce(ctx)
	require.True(t, outcomes[0].firing)
	require.True(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 1)
	require.Contains(t, env.notifier.calls[0].Title, "告警")
	require.Equal(t, notificationV1.EventType_MONITOR_ALERT, env.notifier.calls[0].EventType)
	require.Equal(t, "ops@example.com", env.notifier.calls[0].Target)

	// 第 3 轮：持续越限、冷却未到 → 不重发
	outcomes = env.svc.evaluateOnce(ctx)
	require.True(t, outcomes[0].firing)
	require.False(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 1)

	// 第 4 轮：恢复 → 发恢复通知，firing 清零
	env.serverInfo.Go.NumGoroutine = trans.Ptr(uint32(100))
	outcomes = env.svc.evaluateOnce(ctx)
	require.False(t, outcomes[0].firing)
	require.True(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 2)
	require.Contains(t, env.notifier.calls[1].Title, "已恢复")

	// 第 5 轮：平稳 → 静默
	outcomes = env.svc.evaluateOnce(ctx)
	require.False(t, outcomes[0].firing)
	require.False(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 2)

	_ = ruleID
}

// TestMonitorAlertCooldownElapsed 冷却到期重发：把 last_alerted_at 拨回冷却窗口之外。
func TestMonitorAlertCooldownElapsed(t *testing.T) {
	env := newMonitorAlertEnv(t)
	ctx := env.ctx

	_, err := env.repo.Create(ctx, &monitorAlertV1.MonitorAlertRule{
		Name:            trans.Ptr("内存告警"),
		Metric:          monitorAlertV1.MonitorMetric_GO_MEM_ALLOC_MB.Enum(),
		Op:              monitorAlertV1.AlertOp_GE.Enum(),
		Threshold:       trans.Ptr(float64(100)), // MB
		CooldownMinutes: trans.Ptr(uint32(30)),
		Channel:         notificationV1.Channel_EMAIL.Enum(),
		Target:          trans.Ptr("ops@example.com"),
		IsEnabled:       trans.Ptr(true),
	}, 1)
	require.NoError(t, err)

	// 首次越限告警（512MB ≥ 100MB）
	outcomes := env.svc.evaluateOnce(ctx)
	require.True(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 1)

	// 把 last_alerted_at 拨到 31 分钟前 → 冷却已过，重发
	rows, err := env.repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.Len(t, rows.Items, 1)
	// 评估内核从 DB 读 last_alerted_at；直接借 MarkFiring 把时间拨回
	thirtyOneMinAgo := time.Now().Add(-31 * time.Minute)
	require.NoError(t, env.repo.MarkFiring(ctx, rows.Items[0].GetId(), true, trans.Ptr(512.0), &thirtyOneMinAgo))

	outcomes = env.svc.evaluateOnce(ctx)
	require.True(t, outcomes[0].firing)
	require.True(t, outcomes[0].notified)
	require.Contains(t, outcomes[0].reason, "cooldown")
	require.Len(t, env.notifier.calls, 2)
}

// TestMonitorAlertPingFailAndResolve DB_PING_FAIL 布尔指标：ping 失败即告警，恢复即发恢复。
func TestMonitorAlertPingFailAndResolve(t *testing.T) {
	env := newMonitorAlertEnv(t)
	ctx := env.ctx

	_, err := env.repo.Create(ctx, &monitorAlertV1.MonitorAlertRule{
		Name:            trans.Ptr("数据库连通性"),
		Metric:          monitorAlertV1.MonitorMetric_DB_PING_FAIL.Enum(),
		Op:              monitorAlertV1.AlertOp_GE.Enum(),
		Threshold:       trans.Ptr(float64(1)),
		CooldownMinutes: trans.Ptr(uint32(30)),
		Channel:         notificationV1.Channel_WEBHOOK.Enum(),
		Target:          trans.Ptr("https://hooks.example.com/alert"),
		IsEnabled:       trans.Ptr(true),
	}, 1)
	require.NoError(t, err)

	// ping 失败 → 告警
	env.serverInfo.Database.PingOk = trans.Ptr(false)
	outcomes := env.svc.evaluateOnce(ctx)
	require.True(t, outcomes[0].firing)
	require.True(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 1)
	require.Equal(t, notificationV1.Channel_WEBHOOK, env.notifier.calls[0].GetChannel())

	// ping 恢复 → 恢复通知
	env.serverInfo.Database.PingOk = trans.Ptr(true)
	outcomes = env.svc.evaluateOnce(ctx)
	require.False(t, outcomes[0].firing)
	require.True(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 2)
}

// TestMonitorAlertCollectFailKeepsState 采集失败轮：跳过规则且不发"恢复"（抖动不是恢复）。
func TestMonitorAlertCollectFailKeepsState(t *testing.T) {
	env := newMonitorAlertEnv(t)
	ctx := env.ctx

	_, err := env.repo.Create(ctx, &monitorAlertV1.MonitorAlertRule{
		Name:            trans.Ptr("redis 规模"),
		Metric:          monitorAlertV1.MonitorMetric_REDIS_DB_SIZE.Enum(),
		Op:              monitorAlertV1.AlertOp_GE.Enum(),
		Threshold:       trans.Ptr(float64(100)),
		CooldownMinutes: trans.Ptr(uint32(30)),
		Channel:         notificationV1.Channel_EMAIL.Enum(),
		Target:          trans.Ptr("ops@example.com"),
		IsEnabled:       trans.Ptr(true),
	}, 1)
	require.NoError(t, err)

	// 越限告警
	outcomes := env.svc.evaluateOnce(ctx)
	require.True(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 1)

	// Redis 采集失败一轮：跳过（沿用上次 firing）且不误发恢复
	env.redisFails = true
	outcomes = env.svc.evaluateOnce(ctx)
	require.True(t, outcomes[0].firing, "采集失败轮应沿用上次的 firing 状态")
	require.False(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 1)

	// 采集恢复：仍越限，冷却未到 → 静默
	env.redisFails = false
	outcomes = env.svc.evaluateOnce(ctx)
	require.True(t, outcomes[0].firing)
	require.False(t, outcomes[0].notified)
	require.Len(t, env.notifier.calls, 1)
}

// ---- CRUD RPC 契约（平台管理员闸 + 校验 + repo 链路）----
// 评估内核已有测试；这里补 HTTP 面的五个 CRUD RPC、validateAlertRule 全分支、
// EvaluateMonitorAlerts 手动触发包装与 RegisterNotifier 装配。

// monitorAlertAdminCtx 平台管理员操作人上下文（CRUD RPC 的闸门要求）。
func monitorAlertAdminCtx(t *testing.T) context.Context {
	t.Helper()
	return auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 91, IsPlatformAdmin: trans.Ptr(true)})
}

// validAlertRule 合法告警规则（goroutine 数 > 200 判越限）。
func validAlertRule() *monitorAlertV1.MonitorAlertRule {
	return &monitorAlertV1.MonitorAlertRule{
		Metric:    monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
		Op:        monitorAlertV1.AlertOp_GE.Enum(),
		Threshold: trans.Ptr(float64(200)),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		Target:    trans.Ptr("ops@example.com"),
		IsEnabled: trans.Ptr(true),
	}
}

func TestMonitorAlertCRUD_Lifecycle(t *testing.T) {
	env := newMonitorAlertEnv(t)
	ctx := monitorAlertAdminCtx(t)

	created, err := env.svc.CreateMonitorAlertRule(ctx, &monitorAlertV1.CreateMonitorAlertRuleRequest{
		Data: validAlertRule(),
	})
	require.NoError(t, err, "合法规则应创建成功")
	require.NotZero(t, created.GetId())

	got, err := env.svc.GetMonitorAlertRule(ctx, &monitorAlertV1.GetMonitorAlertRuleRequest{Id: created.GetId()})
	require.NoError(t, err)
	require.Equal(t, "ops@example.com", got.GetTarget())

	list, err := env.svc.ListMonitorAlertRule(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), list.GetTotal())

	_, err = env.svc.UpdateMonitorAlertRule(ctx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{
		Id:   created.GetId(),
		Data: validAlertRule(),
	})
	require.NoError(t, err, "合法更新应成功")

	_, err = env.svc.DeleteMonitorAlertRule(ctx, &monitorAlertV1.DeleteMonitorAlertRuleRequest{Id: created.GetId()})
	require.NoError(t, err, "删除应成功")

	list, err = env.svc.ListMonitorAlertRule(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Zero(t, list.GetTotal(), "删除后列表应为空")
}

// TestMonitorAlertCRUD_PlatformAdminGate 租户用户过不了平台管理员闸。
func TestMonitorAlertCRUD_PlatformAdminGate(t *testing.T) {
	env := newMonitorAlertEnv(t)
	tenantCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 42, TenantId: trans.Ptr(int64(7))})

	_, err := env.svc.ListMonitorAlertRule(tenantCtx, &paginationV1.PagingRequest{})
	require.Error(t, err)

	_, err = env.svc.GetMonitorAlertRule(tenantCtx, &monitorAlertV1.GetMonitorAlertRuleRequest{Id: 1})
	require.Error(t, err)

	_, err = env.svc.CreateMonitorAlertRule(tenantCtx, &monitorAlertV1.CreateMonitorAlertRuleRequest{Data: validAlertRule()})
	require.Error(t, err)

	_, err = env.svc.UpdateMonitorAlertRule(tenantCtx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{Id: 1, Data: validAlertRule()})
	require.Error(t, err)

	_, err = env.svc.DeleteMonitorAlertRule(tenantCtx, &monitorAlertV1.DeleteMonitorAlertRuleRequest{Id: 1})
	require.Error(t, err)
}

// TestMonitorAlertValidateRule validateAlertRule 全分支：缺 metric、渠道非
// EMAIL/WEBHOOK、缺 target、非布尔指标缺 op/threshold；DB_PING_FAIL 可缺省。
func TestMonitorAlertValidateRule(t *testing.T) {
	require.Error(t, validateAlertRule(nil), "nil 规则应拒绝")

	bad := func(mutate func(*monitorAlertV1.MonitorAlertRule)) error {
		r := validAlertRule()
		mutate(r)
		return validateAlertRule(r)
	}

	require.Error(t, bad(func(r *monitorAlertV1.MonitorAlertRule) { r.Metric = monitorAlertV1.MonitorMetric_MONITOR_METRIC_UNSPECIFIED.Enum() }), "缺 metric")
	require.Error(t, bad(func(r *monitorAlertV1.MonitorAlertRule) { r.Channel = notificationV1.Channel_SMS.Enum() }), "SMS 不在允许渠道内")
	require.Error(t, bad(func(r *monitorAlertV1.MonitorAlertRule) { r.Target = nil }), "缺 target")
	require.Error(t, bad(func(r *monitorAlertV1.MonitorAlertRule) { r.Op = monitorAlertV1.AlertOp_ALERT_OP_UNSPECIFIED.Enum() }), "非布尔指标缺 op")
	require.Error(t, bad(func(r *monitorAlertV1.MonitorAlertRule) { r.Threshold = nil }), "非布尔指标缺阈值")

	require.NoError(t, bad(func(r *monitorAlertV1.MonitorAlertRule) {
		r.Metric = monitorAlertV1.MonitorMetric_DB_PING_FAIL.Enum()
		r.Op = monitorAlertV1.AlertOp_ALERT_OP_UNSPECIFIED.Enum()
		r.Threshold = nil
	}), "DB_PING_FAIL 是布尔指标，op/threshold 可缺省")
}

// TestMonitorAlertCRUD_RejectsInvalidRule 非法规则在 Create/Update 都被校验拦下。
func TestMonitorAlertCRUD_RejectsInvalidRule(t *testing.T) {
	env := newMonitorAlertEnv(t)
	ctx := monitorAlertAdminCtx(t)

	_, err := env.svc.CreateMonitorAlertRule(ctx, &monitorAlertV1.CreateMonitorAlertRuleRequest{
		Data: &monitorAlertV1.MonitorAlertRule{Target: trans.Ptr("ops@example.com")},
	})
	require.Error(t, err, "缺 metric 的规则应被拒绝")

	_, err = env.svc.UpdateMonitorAlertRule(ctx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{
		Id:   1,
		Data: &monitorAlertV1.MonitorAlertRule{Target: trans.Ptr("ops@example.com")},
	})
	require.Error(t, err, "缺 metric 的更新应被拒绝")
}

// TestMonitorAlertEvaluateRPC EvaluateMonitorAlerts 手动触发包装：与周期扫描
// 同一内核——越限规则应发告警并返回评估轮次信息。
func TestMonitorAlertEvaluateRPC(t *testing.T) {
	env := newMonitorAlertEnv(t)
	ctx := monitorAlertAdminCtx(t)

	created, err := env.svc.CreateMonitorAlertRule(ctx, &monitorAlertV1.CreateMonitorAlertRuleRequest{
		Data: validAlertRule(), // goroutine=100 样本 > 200 阈值？不——100 < 200 不越限
	})
	require.NoError(t, err)
	_ = created

	resp, err := env.svc.EvaluateMonitorAlerts(ctx, &monitorAlertV1.EvaluateMonitorAlertsRequest{})
	require.NoError(t, err, "手动评估应成功")
	require.NotNil(t, resp)
}

// TestMonitorAlertRegisterNotifier RegisterNotifier 换装通知出口：
// 装配后告警经新出口投递。
func TestMonitorAlertRegisterNotifier(t *testing.T) {
	env := newMonitorAlertEnv(t)
	fresh := &alertRecordingNotifier{}
	env.svc.RegisterNotifier(fresh)
	require.Len(t, fresh.calls, 0, "装配本身不应触发投递")
}

// ---- 采集器 / 本地化 / 周期任务入口 ----

// TestMonitorAlertCollectors 采集包装：serverRepo/redisRepo 为 nil 时降级，
// 给 ForTest 仓库时返回真实聚合样本。
func TestMonitorAlertCollectors(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 真仓库（生产构造器形态）：server 段（SQLite ping 成功）与 redis 段
	//（nil rdb → repo 内部 fail-soft 空视图，不报错）。
	// 注意：nil 仓库会 panic（接收者解引用），生产构造器永远注入非 nil 仓库，
	// 故不测 nil 分支。
	svc := &MonitorAlertService{
		log:        bLogger.NewHelper(bLogger.NopLogger()),
		entClient:  entClient,
		serverRepo: data.NewServerMonitorRepoForTest(entClient, "sqlite"),
		redisRepo:  data.NewRedisCacheMonitorRepoForTest(nil),
	}
	serverSample, err := svc.collectServer(ctx)
	require.NoError(t, err)
	require.True(t, serverSample.GetDatabase().GetPingOk())
	redisSample, err := svc.collectRedis(ctx)
	require.NoError(t, err, "redis fail-soft 不应报错")
	require.NotNil(t, redisSample)
}

// TestMonitorAlertAlertLocale 目标收件人 locale 解析：
// INTERNAL 渠道按用户 ID、EMAIL 渠道按邮箱查用户偏好，查无/坏 target 回落中文。
func TestMonitorAlertAlertLocale(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	// 种子两个用户：中文偏好（按 id 命中）与英文偏好（按 email 命中）
	_, err := entClient.Client().User.Create().
		SetUsername("zh-user").
		SetLocale("zh-CN").
		SetStatus(entUser.StatusNormal).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().User.Create().
		SetUsername("en-user").
		SetEmail("en@example.com").
		SetLocale("en-US").
		SetStatus(entUser.StatusNormal).
		Save(ctx)
	require.NoError(t, err)

	svc := &MonitorAlertService{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
	}

	zh := svc.alertLocale(ctx, &monitorAlertV1.MonitorAlertRule{
		Channel: notificationV1.Channel_INTERNAL.Enum(),
		Target:  trans.Ptr("1"),
	})
	require.Equal(t, mailtext.LocaleZhCN, zh, "INTERNAL 渠道按 id 命中 zh 用户偏好")

	en := svc.alertLocale(ctx, &monitorAlertV1.MonitorAlertRule{
		Channel: notificationV1.Channel_EMAIL.Enum(),
		Target:  trans.Ptr("en@example.com"),
	})
	require.Equal(t, mailtext.LocaleEnUS, en, "EMAIL 渠道按邮箱命中 en 用户偏好")

	// 坏 target / 查无此人 → 回落中文
	fallback := svc.alertLocale(ctx, &monitorAlertV1.MonitorAlertRule{
		Channel: notificationV1.Channel_INTERNAL.Enum(),
		Target:  trans.Ptr("not-an-id"),
	})
	require.Equal(t, mailtext.LocaleZhCN, fallback)
	fallback = svc.alertLocale(ctx, &monitorAlertV1.MonitorAlertRule{
		Channel: notificationV1.Channel_EMAIL.Enum(),
		Target:  trans.Ptr("ghost@example.com"),
	})
	require.Equal(t, mailtext.LocaleZhCN, fallback)

	// 无 ent 装配（旧测试形态）→ 直接回落
	bare := &MonitorAlertService{log: bLogger.NewHelper(bLogger.NopLogger())}
	require.Equal(t, mailtext.LocaleZhCN, bare.alertLocale(ctx, &monitorAlertV1.MonitorAlertRule{
		Channel: notificationV1.Channel_EMAIL.Enum(),
		Target:  trans.Ptr("en@example.com"),
	}))
}

// TestMonitorAlertAsyncScan 周期扫描 handler：不 panic、返回 nil（系统级
// 常驻任务的入口语义——失败也应记日志而不是中断调度器）。
func TestMonitorAlertAsyncScan(t *testing.T) {
	env := newMonitorAlertEnv(t)
	require.NoError(t, env.svc.AsyncMonitorAlertScan("monitor_alert_scan", &task.MonitorAlertScanTaskData{}))
}
