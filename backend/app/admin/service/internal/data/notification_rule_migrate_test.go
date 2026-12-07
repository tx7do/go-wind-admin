package data

// notification_rule_migrate 的迁移测试：订阅行并入规则行 + 渠道参数回填规则行。
//
// 迁移是数据破坏性操作（删表内容、摘索引），钉两类不变量：
//   - 值搬到位、且**只搬到该去的地方**（webhook 参数只进 WEBHOOK 规则、短信模板只进 SMS 规则）；
//   - 幂等：重复执行不覆盖规则行已有的值（管理员的编辑不能被重跑迁移回滚）。
//
// 另钉一条 sqlite 专用坑：`CASE WHEN ... THEN $n END` 的 THEN 分支里只有参数、没有
// 列引用时，modernc 会按 NULL 处理（同位置带上列引用就正常）——受众列与 webhook
// 参数列因此都写成 `CASE WHEN 条件 THEN <列表达式> END`，别图省事删掉。

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

// newRuleMigrationSQLiteDB 起一个独立 modernc SQLite 内存库，建出迁移函数的输入形态：
// 旧规则表（无受众列/参数列）+ 旧订阅表 + 渠道表。
func newRuleMigrationSQLiteDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:enttest_rule_migrate_"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(context.Background(), `
CREATE TABLE sys_notification_channels (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT,
    type TEXT,
    webhook_url TEXT,
    webhook_secret TEXT,
    webhook_sign_style TEXT,
    webhook_payload_template TEXT,
    sms_template_code TEXT
);
CREATE TABLE sys_notification_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER,
    event_type TEXT,
    channel TEXT,
    channel_id INTEGER,
    is_async BOOLEAN,
    is_enabled BOOLEAN,
    remark TEXT,
    webhook_url TEXT,
    webhook_secret TEXT,
    webhook_sign_style TEXT,
    webhook_payload_template TEXT,
    sms_template_code TEXT,
    user_ids TEXT,
    emails TEXT,
    phones TEXT,
    created_by INTEGER,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
CREATE UNIQUE INDEX uidx_sys_notification_rule_event_type ON sys_notification_rules (event_type);
CREATE TABLE sys_notification_subscriptions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER,
    event_type TEXT,
    channel TEXT,
    channel_id INTEGER,
    is_enabled BOOLEAN,
    remark TEXT,
    user_ids TEXT,
    emails TEXT,
    phones TEXT,
    created_by INTEGER,
    created_at TIMESTAMP
);
CREATE TABLE sys_menus (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT,
    path TEXT,
    parent_id INTEGER,
    deleted_at TIMESTAMP
);`)
	require.NoError(t, err)
	return db
}

// 渠道参数只回填到同渠道的规则行，且已有值不被覆盖。
func TestBackfillRuleChannelParams(t *testing.T) {
	db := newRuleMigrationSQLiteDB(t)
	ctx := context.Background()

	_, err := db.ExecContext(ctx, `
INSERT INTO sys_notification_channels (id, name, type, webhook_url, webhook_secret, webhook_sign_style, webhook_payload_template, sms_template_code)
VALUES (1, 'hook', 'WEBHOOK', 'https://example.com/hook', 'sec', 'NONE', '{"t":"{{title}}"}', NULL),
       (2, 'sms', 'SMS', NULL, NULL, NULL, NULL, 'SMS_100');
INSERT INTO sys_notification_rules (id, tenant_id, event_type, channel, channel_id, is_enabled)
VALUES (10, 5, 'MONITOR_ALERT', 'WEBHOOK', 1, 1),
       (11, 5, 'QUOTA_EXCEEDED', 'SMS', 2, 1),
       (12, 5, 'PLAN_EXPIRING', 'WEBHOOK', 1, 1);`)
	require.NoError(t, err)

	// 12 号规则已自带地址：回填不许盖掉
	_, err = db.ExecContext(ctx, `UPDATE sys_notification_rules SET webhook_url = 'https://own.example/x' WHERE id = 12`)
	require.NoError(t, err)

	require.NoError(t, backfillRuleChannelParams(ctx, db, "sqlite3"))

	type row struct {
		url, secret, style, tpl, sms string
	}
	get := func(id int) row {
		var r row
		require.NoError(t, db.QueryRowContext(ctx,
			`SELECT COALESCE(webhook_url,''), COALESCE(webhook_secret,''), COALESCE(webhook_sign_style,''),
			        COALESCE(webhook_payload_template,''), COALESCE(sms_template_code,'')
			   FROM sys_notification_rules WHERE id = ?`, id).
			Scan(&r.url, &r.secret, &r.style, &r.tpl, &r.sms))
		return r
	}

	got := get(10)
	require.Equal(t, "https://example.com/hook", got.url, "渠道行的 URL 要回填进引用它的规则行")
	require.Equal(t, "sec", got.secret, "密钥同样回填（迁移只搬密文，不解密）")
	require.Equal(t, "NONE", got.style)
	require.Equal(t, `{"t":"{{title}}"}`, got.tpl)
	require.Empty(t, got.sms, "WEBHOOK 规则不该被灌短信模板")

	require.Equal(t, "SMS_100", get(11).sms, "短信模板回填进 SMS 规则")
	require.Empty(t, get(11).url, "SMS 规则不该被灌 webhook 地址")

	require.Equal(t, "https://own.example/x", get(12).url, "规则行已有值不被覆盖")

	// 幂等：再跑一次，管理员后续改过的值（模拟）不被渠道行旧值回滚
	_, err = db.ExecContext(ctx, `UPDATE sys_notification_rules SET webhook_url = 'https://edited.example/y' WHERE id = 10`)
	require.NoError(t, err)
	require.NoError(t, backfillRuleChannelParams(ctx, db, "sqlite3"))
	require.Equal(t, "https://edited.example/y", get(10).url)
}

// 端到端：订阅行变成规则行（受众/租户/渠道原样），旧唯一索引摘除后同事件可并存多行。
func TestMigrateNotificationRuleFromSubscription(t *testing.T) {
	db := newRuleMigrationSQLiteDB(t)
	ctx := context.Background()

	_, err := db.ExecContext(ctx, `
INSERT INTO sys_notification_channels (id, name, type, webhook_url, webhook_sign_style)
VALUES (1, 'hook', 'WEBHOOK', 'https://example.com/hook', 'DINGTALK');
INSERT INTO sys_notification_subscriptions (id, tenant_id, event_type, channel, channel_id, is_enabled, emails, created_by)
VALUES (7, 5, 'MONITOR_ALERT', 'WEBHOOK', 1, 1, '["a@b.c"]', 42);`)
	require.NoError(t, err)

	require.NoError(t, MigrateNotificationRuleFromSubscription(ctx, db, "sqlite3"))

	var (
		tenantID  int64
		eventType string
		channelID int64
		emails    string
		url       string
	)
	require.NoError(t, db.QueryRowContext(ctx,
		`SELECT tenant_id, event_type, COALESCE(channel_id, 0), COALESCE(emails, ''), COALESCE(webhook_url, '')
		   FROM sys_notification_rules`).
		Scan(&tenantID, &eventType, &channelID, &emails, &url))
	require.Equal(t, int64(5), tenantID)
	require.Equal(t, "MONITOR_ALERT", eventType)
	require.Equal(t, int64(1), channelID)
	require.Equal(t, `["a@b.c"]`, emails, "受众列原样搬过去")
	require.Equal(t, "https://example.com/hook", url, "webhook 参数跟着规则走")

	// 索引摘除后同一事件可以再插一行（多渠道）
	_, err = db.ExecContext(ctx,
		`INSERT INTO sys_notification_rules (tenant_id, event_type, channel) VALUES (5, 'MONITOR_ALERT', 'EMAIL')`)
	require.NoError(t, err, "event_type 唯一索引必须已摘除")

	// 幂等：再跑一次不重复插行
	require.NoError(t, MigrateNotificationRuleFromSubscription(ctx, db, "sqlite3"))
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sys_notification_rules`).Scan(&count))
	require.Equal(t, 2, count)
}
