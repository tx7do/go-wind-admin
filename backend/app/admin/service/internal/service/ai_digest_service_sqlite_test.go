// AiDigestService 审计日报链路的 SQLite 内存库集成测试（白盒，包内测试）。
//
// 文案纯函数（digestCopyOf/digestTitle/digestFacts/buildPlainDigest）已有
// ai_digest_copy_test.go；这里补此前 0% 的任务链路：
//   - AsyncAiAuditDigest：无审计行直接跳过；有昨日审计行 → 聚合 → 按收件用户
//     偏好语言分组 → LLM 不可用（scriptRuntime 未接 aiProviderRepo）降级纯统计
//     → 站内信 + 收件行落库（zh/en 两个语言组、组内多收件人）；
//   - deliverToPlatformUsers：无平台用户跳过、单组投递失败不阻断其余组；
//   - deliverMessage：消息行落库 + 逐人投递。
//
// 说明：日报时间窗是 [昨日 00:00, 今日 00:00)，种子行用 ent 直插把 created_at
// 钉在昨日（repo.Create 恒取 now，进不了窗口）。
package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	entCrud "github.com/tx7do/go-crud/entgo"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/operationauditlog"
	"go-wind-admin/app/admin/service/internal/data/ent/user"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/task"
)

// newAiDigestSvcForTest 白盒构造 AiDigestService：审计仓/站内信仓真库，
// scriptRuntime 走 newScriptRuntimeForTest（aiProviderRepo 未装配 → summarize
// 必失败 → 走纯统计兜底，正好覆盖降级分支），internalMessages 白盒装配。
func newAiDigestSvcForTest(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *AiDigestService {
	t.Helper()
	recipientRepo := data.NewInternalMessageRecipientRepoForTest(entClient)
	internalMessages := &InternalMessageService{
		log:                          bLogger.NewHelper(bLogger.NopLogger()),
		internalMessageRecipientRepo: recipientRepo,
		// 平台用户（tenant 0）的收件租户解析：91/92 → 0
		userRepo:                   &internalMessageServiceUserRepoStub{tenantByUserID: map[int64]int64{91: 0, 92: 0}},
		notificationPreferenceRepo: nil,
		internalMessagePublisher:   noopInternalMessagePublisher{},
	}
	return &AiDigestService{
		log:              bLogger.NewHelper(bLogger.NopLogger()),
		auditRepo:        data.NewOperationAuditLogRepoForTest(entClient),
		internalMessages: internalMessages,
		internalMsgRepo:  data.NewInternalMessageRepoForTest(entClient),
		scriptRuntime:    newScriptRuntimeForTest(t, entClient, false),
		entClient:        entClient,
	}
}

// aiDigestSeedYesterdayOps 直插 3 行昨日审计（2 成功 1 失败，2 个用户，2 种动作）。
func aiDigestSeedYesterdayOps(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context) {
	t.Helper()
	yesterday := time.Now().AddDate(0, 0, -1)
	rows := []struct {
		action  operationauditlog.Action
		userID  int64
		success bool
	}{
		{operationauditlog.ActionCreate, 91, true},
		{operationauditlog.ActionCreate, 91, true},
		{operationauditlog.ActionDelete, 92, false},
	}
	for _, r := range rows {
		at := yesterday.Add(-time.Hour)
		builder := entClient.Client().OperationAuditLog.Create().
			SetCreatedAt(at).
			SetAction(r.action).
			SetUserID(r.userID).
			SetUsername("digest-user").
			SetSuccess(r.success)
		require.NoError(t, builder.Exec(ctx), "播种昨日审计行应成功")
	}
}

// aiDigestSeedPlatformUsers 直插平台侧收件用户：zh 默认语言 + en 偏好各一。
func aiDigestSeedPlatformUsers(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context) {
	t.Helper()
	_, err := entClient.Client().User.Create().
		SetUsername("digest-zh-user").SetStatus(user.StatusNormal).SetNillableTenantID(trans.Ptr(int64(0))).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().User.Create().
		SetUsername("digest-en-user").SetEmail("digest-en@example.com").SetLocale("en-US").
		SetStatus(user.StatusNormal).SetNillableTenantID(trans.Ptr(int64(0))).
		Save(ctx)
	require.NoError(t, err)
}

// TestAiDigestService_Sqlite_AsyncAiAuditDigest 日报任务端到端（降级纯统计形态）。
func TestAiDigestService_Sqlite_AsyncAiAuditDigest(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	svc := newAiDigestSvcForTest(t, entClient)

	// ① 无昨日审计：跳过，不落任何站内信
	require.NoError(t, svc.AsyncAiAuditDigest(task.AiAuditDigestTaskType, &task.AiAuditDigestTaskData{}))
	messages, err := entClient.Client().InternalMessage.Query().All(ctx)
	require.NoError(t, err)
	require.Empty(t, messages, "无审计行应直接跳过")

	// ② 有昨日审计 + 平台收件人：两个语言组各一条消息
	aiDigestSeedYesterdayOps(t, entClient, ctx)
	aiDigestSeedPlatformUsers(t, entClient, ctx)
	require.NoError(t, svc.AsyncAiAuditDigest(task.AiAuditDigestTaskType, &task.AiAuditDigestTaskData{}))

	messages, err = entClient.Client().InternalMessage.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, messages, 2, "zh/en 两个语言组应各落一条日报消息")

	recipients, err := entClient.Client().InternalMessageRecipient.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, recipients, 2, "两个平台用户各应有一条收件行")

	// 降级文案带统计事实（LLM 不可用时落 buildPlainDigest 形态）
	foundStats := false
	for _, m := range messages {
		require.NotNil(t, m.Title)
		if m.Content != nil && (strings.Contains(*m.Content, "操作审计") || strings.Contains(*m.Content, "operation audit")) {
			foundStats = true
			require.Contains(t, *m.Content, "3", "总数应为 3 行种子审计")
		}
	}
	require.True(t, foundStats, "至少一组应携带纯统计兜底文案")
}

// TestAiDigestService_Sqlite_DeliverGuards 无平台用户跳过、未装配站内信缝时
// 不炸（internalMessages nil → deliverMessage 直接失败仅记日志，不向上炸）。
func TestAiDigestService_Sqlite_DeliverGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	svc := newAiDigestSvcForTest(t, entClient)

	// 有审计但无平台用户：跳过投递，无消息行
	aiDigestSeedYesterdayOps(t, entClient, ctx)
	require.NoError(t, svc.AsyncAiAuditDigest(task.AiAuditDigestTaskType, &task.AiAuditDigestTaskData{}))
	messages, err := entClient.Client().InternalMessage.Query().All(ctx)
	require.NoError(t, err)
	require.Empty(t, messages, "无收件人不应落消息行")

	// deliverMessage：未装配 internalMessages 时（nil 缝）单人投递失败仅记日志，
	// 消息行照落、函数不报错（对齐"辅功能失败不阻断"语义）
	svcNoNotify := &AiDigestService{
		log:             bLogger.NewHelper(bLogger.NopLogger()),
		internalMsgRepo: data.NewInternalMessageRepoForTest(entClient),
	}
	users, err := entClient.Client().User.Query().All(ctx)
	require.NoError(t, err)
	require.NotPanics(t, func() {
		err = svcNoNotify.deliverMessage(ctx, users, "标题", "内容")
	})
	require.NoError(t, err, "消息行落库成功即返回 nil；投递失败仅记日志")

	// deliverToPlatformUsers 单组失败不阻断其余组：收件人租户解析失败（userRepo
	// 桩未登记 uid）只让该用户投递失败，zh 组其余用户照常。
	aiDigestSeedPlatformUsers(t, entClient, ctx)
	stats := &data.AuditDigestStats{Total: 5, Failed: 1, Users: 2,
		TopActions: []data.AuditActionCount{{Action: "CREATE", Count: 5}}}
	require.NoError(t, svc.deliverToPlatformUsers(ctx, "2026-12-28", stats))
}
