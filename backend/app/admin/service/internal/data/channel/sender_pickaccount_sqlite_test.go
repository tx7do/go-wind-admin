package channel

// 渠道 Sender 的 pickAccount / Precheck 仓储侧测试（SQLite 内存库）。
//
// 三个 Sender（EMAIL/SMS/EXT settings）共享同一条判据：一切"渠道用不了"
// 都包成 ErrChannelNotConfigured，服务层据此把台账记 SKIPPED（没拨过号）
// 而非 FAILED（拨过号被拒）。这里把每条判据逐一钉住：
//   - 无渠道可用（空表/全停用）；
//   - 类型不符（WEBHOOK 配置不能当 SMTP 用，EMAIL 不能当 SMS 用）；
//   - 停用行不能被选中（显式 ID 指到停用行必须失败）；
//   - 不存在的渠道 ID；
//   - 配置缺失（SMTP 必填段为空 / SMS 必填项缺失）时 Precheck 报配置类错误。

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/notificationchannel"
	"go-wind-admin/app/admin/service/internal/data/enttest"

	entCrud "github.com/tx7do/go-crud/entgo"
)

type channelTestEnv struct {
	client  *data.NotificationChannelRepo
	ent     *ent.Client
	entRaw  *entCrud.EntClient[*ent.Client] // DB() 裸口（模拟历史脏数据用）
	ctx     context.Context
	seedSeq int // name 唯一约束（tenant_id,name）需要每行名字不同
}

func newChannelTestEnv(t *testing.T) *channelTestEnv {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	env := &channelTestEnv{
		client: data.NewNotificationChannelRepoForTest(entClient),
		ent:    entClient.Client(),
		entRaw: entClient,
		ctx:    enttest.NewSystemContext(context.Background()),
	}
	return env
}

// seedChannel 直接落一行渠道（绕开 repo Create 的派生逻辑，只摆 pickAccount
// 消费的最小列集），返回行 ID。
func (e *channelTestEnv) seedChannel(t *testing.T, mutate func(*ent.NotificationChannelCreate)) int64 {
	t.Helper()
	e.seedSeq++
	b := e.ent.NotificationChannel.Create().
		SetName(fmt.Sprintf("测试渠道-%d", e.seedSeq))
	if mutate != nil {
		mutate(b)
	}
	row, err := b.Save(e.ctx)
	require.NoError(t, err, "种子渠道行应写入成功")
	return row.ID
}

func (e *channelTestEnv) seedEmailChannel(t *testing.T, status notificationchannel.Status) int64 {
	t.Helper()
	return e.seedChannel(t, func(b *ent.NotificationChannelCreate) {
		b.SetType(notificationchannel.TypeEmail).
			SetSMTPHost("smtp.example.com").
			SetSMTPUsername("noreply@example.com").
			SetSMTPFrom("noreply@example.com").
			SetSMTPTLS("START_TLS").
			SetStatus(status)
	})
}

func (e *channelTestEnv) seedSmsChannel(t *testing.T, status notificationchannel.Status) int64 {
	t.Helper()
	return e.seedChannel(t, func(b *ent.NotificationChannelCreate) {
		b.SetType(notificationchannel.TypeSms).
			SetSmsProvider("ALIYUN").
			SetSmsAccessKeyID("ak").
			SetSmsAccessSecret("sk").
			SetSmsSignName("签名").
			SetSmsTemplateCode("SMS_123").
			SetStatus(status)
	})
}

func (e *channelTestEnv) seedWebhookChannel(t *testing.T) int64 {
	t.Helper()
	return e.seedChannel(t, func(b *ent.NotificationChannelCreate) {
		b.SetType(notificationchannel.TypeWebhook).
			SetWebhookURL("https://hooks.example.com/x").
			SetStatus(notificationchannel.StatusOn)
	})
}

func (e *channelTestEnv) seedSettingsChannel(t *testing.T, status notificationchannel.Status) int64 {
	t.Helper()
	store, err := NormalizeSettingsForStore("WECOM_APP",
		`{"corpId":"corp-x","corpSecret":"secret-y","agentId":1000002,"apiBase":""}`)
	require.NoError(t, err, "WECOM_APP 必填项齐全时规范化应成功")
	return e.seedChannel(t, func(b *ent.NotificationChannelCreate) {
		b.SetType(notificationchannel.TypeWecomApp).
			SetSettings(store).
			SetStatus(status)
	})
}

// ---- EMAIL ----

func TestEmailPrecheck_ErrorsOnEmptyTable(t *testing.T) {
	env := newChannelTestEnv(t)
	err := NewEmailSender(env.client).Precheck(env.ctx, 0)
	require.ErrorIs(t, err, ErrChannelNotConfigured, "空表自选应报渠道不可用")
}

func TestEmailPrecheck_ErrorsOnDisabledRow(t *testing.T) {
	env := newChannelTestEnv(t)
	id := env.seedEmailChannel(t, notificationchannel.StatusOff)
	err := NewEmailSender(env.client).Precheck(env.ctx, id)
	require.ErrorIs(t, err, ErrChannelNotConfigured, "停用行显式指定应报渠道不可用")
	require.Contains(t, err.Error(), "disabled", "错误应点名停用原因")
}

func TestEmailPrecheck_ErrorsOnWrongType(t *testing.T) {
	env := newChannelTestEnv(t)
	id := env.seedWebhookChannel(t)
	err := NewEmailSender(env.client).Precheck(env.ctx, id)
	require.ErrorIs(t, err, ErrChannelNotConfigured, "WEBHOOK 配置不能当 SMTP 用")
	require.Contains(t, err.Error(), "not an EMAIL channel")
}

func TestEmailPrecheck_ErrorsOnUnknownID(t *testing.T) {
	env := newChannelTestEnv(t)
	err := NewEmailSender(env.client).Precheck(env.ctx, 424242)
	require.ErrorIs(t, err, ErrChannelNotConfigured)
	require.Contains(t, err.Error(), "not found")
}

func TestEmailPrecheck_PassesOnConfiguredRow(t *testing.T) {
	env := newChannelTestEnv(t)
	id := env.seedEmailChannel(t, notificationchannel.StatusOn)
	require.NoError(t, NewEmailSender(env.client).Precheck(env.ctx, id),
		"完整 SMTP 配置 + START_TLS 应通过自检（不拨号）")
}

func TestEmailPrecheck_ErrorsOnUnsupportedTlsMode(t *testing.T) {
	env := newChannelTestEnv(t)
	id := env.seedEmailChannel(t, notificationchannel.StatusOn)
	// 枚举外的 TLS 模式无法经 ent 写入（schema 校验拦截），只能来自演示 SQL 的
	// 存量行——用裸 SQL 模拟历史脏数据。
	_, err := env.entRaw.DB().ExecContext(env.ctx,
		"UPDATE sys_notification_channels SET smtp_tls = 'SSL_TLS' WHERE id = ?", id)
	require.NoError(t, err, "裸 SQL 置入历史脏数据应成功")
	err = NewEmailSender(env.client).Precheck(env.ctx, id)
	require.ErrorIs(t, err, ErrChannelNotConfigured, "枚举外的 TLS 模式应在拨号前拦截")
	require.Contains(t, err.Error(), "NONE/START_TLS/SSL")
}

// ---- SMS ----

func TestSmsPrecheck_ErrorsOnEmptyTable(t *testing.T) {
	env := newChannelTestEnv(t)
	err := NewSmsSender(env.client).Precheck(env.ctx, 0)
	require.ErrorIs(t, err, ErrChannelNotConfigured)
}

func TestSmsPrecheck_ErrorsOnWrongTypeAndDisabled(t *testing.T) {
	env := newChannelTestEnv(t)
	webhookID := env.seedWebhookChannel(t)
	err := NewSmsSender(env.client).Precheck(env.ctx, webhookID)
	require.ErrorIs(t, err, ErrChannelNotConfigured)
	require.Contains(t, err.Error(), "is not an SMS channel")

	emailID := env.seedEmailChannel(t, notificationchannel.StatusOff)
	err = NewSmsSender(env.client).Precheck(env.ctx, emailID)
	require.ErrorIs(t, err, ErrChannelNotConfigured, "停用的 EMAIL 行也不该被 SMS 选中")
}

func TestSmsPrecheck_PassesOnConfiguredRow(t *testing.T) {
	env := newChannelTestEnv(t)
	id := env.seedSmsChannel(t, notificationchannel.StatusOn)
	require.NoError(t, NewSmsSender(env.client).Precheck(env.ctx, id),
		"ALIYUN 必填四项齐全应通过自检（不拨号）")
}

func TestSmsPrecheck_ErrorsOnIncompleteCredentials(t *testing.T) {
	env := newChannelTestEnv(t)
	id := env.seedChannel(t, func(b *ent.NotificationChannelCreate) {
		b.SetType(notificationchannel.TypeSms).
			SetSmsProvider("ALIYUN").
			SetSmsAccessKeyID("ak").
			// 缺 access_secret / sign_name / template_code
			SetStatus(notificationchannel.StatusOn)
	})
	err := NewSmsSender(env.client).Precheck(env.ctx, id)
	require.ErrorIs(t, err, ErrChannelNotConfigured, "必填项缺失应报配置类错误（SKIPPED 语义）")
	require.Contains(t, err.Error(), "sms_access_secret", "错误应点名第一个缺失字段")
}

func TestSmsChannelIdentifier(t *testing.T) {
	require.Equal(t, notificationV1.Channel_SMS, NewSmsSender(nil).Channel())
}

// Send 无目标/无 code 的早退分支（选账号之前）。
func TestSmsSend_EarlyRejects(t *testing.T) {
	sender := NewSmsSender(nil)
	ctx := context.Background()

	_, err := sender.Send(ctx, nil)
	require.Error(t, err, "nil 请求应被拒绝")

	_, err = sender.Send(ctx, &SendRequest{Target: ""})
	require.Error(t, err, "空目标应被拒绝")
}

// ---- EXT settings ----

func TestSettingsPrecheck_ErrorsOnEmptyTable(t *testing.T) {
	env := newChannelTestEnv(t)
	err := NewSettingsSender(env.client).Precheck(env.ctx, 0)
	require.ErrorIs(t, err, ErrChannelNotConfigured, "无 settings 行时自选应报渠道不可用")
}

func TestSettingsPrecheck_PassesOnConfiguredRow(t *testing.T) {
	env := newChannelTestEnv(t)
	id := env.seedSettingsChannel(t, notificationchannel.StatusOn)
	require.NoError(t, NewSettingsSender(env.client).Precheck(env.ctx, id),
		"WECOM_APP 必填项齐全应通过自检")
}

func TestSettingsPrecheck_ErrorsOnDisabledOrWrongType(t *testing.T) {
	env := newChannelTestEnv(t)
	disabledID := env.seedSettingsChannel(t, notificationchannel.StatusOff)
	err := NewSettingsSender(env.client).Precheck(env.ctx, disabledID)
	require.ErrorIs(t, err, ErrChannelNotConfigured)
	require.Contains(t, err.Error(), "disabled")

	webhookID := env.seedWebhookChannel(t)
	err = NewSettingsSender(env.client).Precheck(env.ctx, webhookID)
	require.ErrorIs(t, err, ErrChannelNotConfigured)
	require.Contains(t, err.Error(), "is not an EXT settings channel")
}

// Send 缺目标守卫：WECOM_APP 声明 NeedsTarget，无 target 的投递在构造
// notify.Service 之前就拒绝（配置类错误，不产生台账 FAILED 拨号噪音）。
func TestSettingsSend_RequiresTargetWhenSchemaSays(t *testing.T) {
	env := newChannelTestEnv(t)
	id := env.seedSettingsChannel(t, notificationchannel.StatusOn)

	_, err := NewSettingsSender(env.client).Send(env.ctx, &SendRequest{ChannelID: id})
	require.ErrorIs(t, err, ErrChannelNotConfigured)
	require.Contains(t, err.Error(), "requires a target", "错误应点名缺运行目标")
	require.Contains(t, err.Error(), "成员 UserID", "错误应带出 schema 的 TargetLabel")
}

func TestSettingsSend_NilRequest(t *testing.T) {
	env := newChannelTestEnv(t)
	_, err := NewSettingsSender(env.client).Send(env.ctx, nil)
	require.Error(t, err)
}

func TestSettingsChannelIdentifier(t *testing.T) {
	require.Equal(t, notificationV1.Channel_EXT, NewSettingsSender(nil).Channel())
}

// BuildSettingsService 未知类型的错误分支。
func TestBuildSettingsService_UnknownType(t *testing.T) {
	_, err := BuildSettingsService("NOT_A_CHANNEL", map[string]any{})
	require.Error(t, err)
	require.True(t, errors.Is(err, err) && err != nil)
	require.Contains(t, err.Error(), "unknown settings channel type")
}

// ---- pickAccount 补充分支 ----

// 自选分支（channelID=0）命中启用行：Precheck 经解密 → 校验全链路通过。
func TestSettingsPrecheck_AutoPicksFirstEnabled(t *testing.T) {
	env := newChannelTestEnv(t)
	env.seedSettingsChannel(t, notificationchannel.StatusOn)
	require.NoError(t, NewSettingsSender(env.client).Precheck(env.ctx, 0),
		"自选策略应命中唯一启用的 WECOM_APP 行")
}

// settings 列损坏（非法 JSON）→ 解密/解析失败 → 配置类错误而非 panic。
func TestSettingsPrecheck_ErrorsOnCorruptedSettings(t *testing.T) {
	env := newChannelTestEnv(t)
	id := env.seedChannel(t, func(b *ent.NotificationChannelCreate) {
		b.SetType(notificationchannel.TypeWecomApp).
			SetSettings("not-a-json{{{").
			SetStatus(notificationchannel.StatusOn)
	})
	err := NewSettingsSender(env.client).Precheck(env.ctx, id)
	require.ErrorIs(t, err, ErrChannelNotConfigured, "损坏的 settings 应按配置类失败处理")
}

// SMS Send 走到选账号的失败路径：有 code 但渠道不可用 → ErrChannelNotConfigured
//（此时未拨号，台账应记 SKIPPED）。
func TestSmsSend_PropagatesAccountPickFailure(t *testing.T) {
	env := newChannelTestEnv(t)
	_, err := NewSmsSender(env.client).Send(env.ctx, &SendRequest{
		Target:    "13800138000",
		ChannelID: 987654,
		Params:    map[string]string{"code": "123456"},
	})
	require.ErrorIs(t, err, ErrChannelNotConfigured)
	require.Contains(t, err.Error(), "not found")
}
