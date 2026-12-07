package data

import (
	"context"
	"database/sql"
	"strings"
)

// 通知订阅并入路由规则（2026-12-07）的一次性迁移。
//
// 四件事（全部幂等，best-effort 失败 WARN 不阻断启动——温和迁移原则）：
//  1. 摘除规则表的 event_type 全局唯一索引（同一事件允许多渠道规则；
//     新 (tenant_id, event_type) 普通索引由 ent Schema.Create 建出）；
//  2. 存量订阅行 → 路由规则行迁移（每行同语义：租户/事件/渠道/受众原样；
//     WEBHOOK 订阅把引用渠道行的 webhook 四参数复制进规则行——参数跟着规则走）；
//  3. WEBHOOK/SMS 参数落位回填：渠道行的 webhook 四参数与短信模板 ID 复制到
//     **所有**引用它的规则行（渠道行只剩账号级基础参数，参数唯一真相源是规则行）；
//  4. 删「通知订阅」菜单行（订阅页面随实体移除，菜单下发数据同步清理）。
//
// 由 ent_client.go 的建库回调在 Schema.Create 之后调用；失败 WARN 不阻断。

const legacyRuleEventTypeIndex = "uidx_sys_notification_rule_event_type"

// MigrateNotificationRuleFromSubscription 执行订阅并入路由规则的迁移。
func MigrateNotificationRuleFromSubscription(ctx context.Context, db *sql.DB, dialectName string) error {
	if db == nil {
		return nil
	}
	if err := dropLegacyRuleEventTypeIndex(ctx, db, dialectName); err != nil {
		return err
	}
	if err := migrateSubscriptionRowsToRules(ctx, db, dialectName); err != nil {
		return err
	}
	if err := backfillRuleChannelParams(ctx, db, dialectName); err != nil {
		return err
	}
	return deleteSubscriptionMenuRow(ctx, db, dialectName)
}

// backfillRuleChannelParams 把渠道行上的 webhook 四参数与短信模板 ID 回填到引用它的
// 规则行（幂等：只填规则行当前为空的那一格，已填过的不动）。
//
// 背景：参数从渠道行挪到规则行后，渠道行只留账号级基础参数（SMTP 全套 / 短信服务商
// 密钥与签名 / 扩展渠道 settings）。存量实例的规则行是空的，运行期回落到渠道行值，
// 这条回填把回落的结果**落定**——此后渠道行那几列彻底不再被读取（列保留兼容）。
func backfillRuleChannelParams(ctx context.Context, db *sql.DB, dialectName string) error {
	switch dialectName {
	case "postgres", "mysql", "sqlite3", "sqlite":
	default:
		return nil // 未知方言：留给显式运维处理，不盲跑 SQL
	}

	// 一条 UPDATE ... FROM/JOIN 而不是逐行：规则行与渠道行是同库同表族的静态数据，
	// 走两条 UPDATE 分开写比把两种渠道的参数塞进一条 CASE 更好读。
	webhook := `
		UPDATE sys_notification_rules
		   SET webhook_url              = COALESCE(sys_notification_rules.webhook_url, c.webhook_url),
		       webhook_secret           = COALESCE(sys_notification_rules.webhook_secret, c.webhook_secret),
		       webhook_sign_style       = COALESCE(sys_notification_rules.webhook_sign_style, c.webhook_sign_style),
		       webhook_payload_template = COALESCE(sys_notification_rules.webhook_payload_template, c.webhook_payload_template)
		  FROM sys_notification_channels c
		 WHERE sys_notification_rules.channel_id = c.id
		   AND sys_notification_rules.channel = 'WEBHOOK'
		   AND (sys_notification_rules.webhook_url IS NULL OR sys_notification_rules.webhook_url = '')`

	if dialectName == "mysql" {
		webhook = `
		UPDATE sys_notification_rules r
		  JOIN sys_notification_channels c ON c.id = r.channel_id
		   SET r.webhook_url              = COALESCE(r.webhook_url, c.webhook_url),
		       r.webhook_secret           = COALESCE(r.webhook_secret, c.webhook_secret),
		       r.webhook_sign_style       = COALESCE(r.webhook_sign_style, c.webhook_sign_style),
		       r.webhook_payload_template = COALESCE(r.webhook_payload_template, c.webhook_payload_template)
		 WHERE r.channel = 'WEBHOOK'
		   AND (r.webhook_url IS NULL OR r.webhook_url = '')`
	}
	if _, err := db.ExecContext(ctx, webhook); err != nil {
		return err
	}

	sms := `
		UPDATE sys_notification_rules
		   SET sms_template_code = c.sms_template_code
		  FROM sys_notification_channels c
		 WHERE sys_notification_rules.channel_id = c.id
		   AND sys_notification_rules.channel = 'SMS'
		   AND (sys_notification_rules.sms_template_code IS NULL OR sys_notification_rules.sms_template_code = '')
		   AND c.sms_template_code IS NOT NULL AND c.sms_template_code <> ''`
	if dialectName == "mysql" {
		sms = `
		UPDATE sys_notification_rules r
		  JOIN sys_notification_channels c ON c.id = r.channel_id
		   SET r.sms_template_code = c.sms_template_code
		 WHERE r.channel = 'SMS'
		   AND (r.sms_template_code IS NULL OR r.sms_template_code = '')
		   AND c.sms_template_code IS NOT NULL AND c.sms_template_code <> ''`
	}
	if _, err := db.ExecContext(ctx, sms); err != nil {
		return err
	}

	return nil
}

// dropLegacyRuleEventTypeIndex 摘除规则表的 event_type 全局唯一索引（幂等）。
func dropLegacyRuleEventTypeIndex(ctx context.Context, db *sql.DB, dialectName string) error {
	var q string
	switch dialectName {
	case "postgres":
		q = `DROP INDEX IF EXISTS ` + legacyRuleEventTypeIndex
	case "mysql":
		q = `ALTER TABLE sys_notification_rules DROP INDEX ` + legacyRuleEventTypeIndex
	case "sqlite3", "sqlite":
		q = `DROP INDEX IF EXISTS ` + legacyRuleEventTypeIndex
	default:
		return nil // 未知方言：留给显式运维处理，不盲跑 SQL
	}
	if _, err := db.ExecContext(ctx, q); err != nil {
		return err
	}
	return nil
}

// migrateSubscriptionRowsToRules 存量订阅行 → 路由规则行（幂等：仅插入当前
// 不存在同 (tenant_id, event_type, channel) 规则行的订阅）。
//
// WEBHOOK 订阅的受众是"引用渠道行ID"（地址现读渠道行）——迁移把引用渠道行的
// webhook 四参数复制进规则行（参数跟着规则走，渠道行同名列已废弃）。
func migrateSubscriptionRowsToRules(ctx context.Context, db *sql.DB, dialectName string) error {
	rows, err := db.QueryContext(ctx, `
		SELECT s.tenant_id, s.event_type, s.channel, s.user_ids, s.emails, s.channel_id,
		       s.is_enabled, s.remark, c.webhook_url, c.webhook_secret, c.webhook_sign_style, c.webhook_payload_template
		  FROM sys_notification_subscriptions s
		  LEFT JOIN sys_notification_channels c ON c.id = s.channel_id
		 WHERE s.is_enabled = true
		   AND NOT EXISTS (
		       SELECT 1 FROM sys_notification_rules r
		        WHERE r.tenant_id = s.tenant_id
		          AND r.event_type = s.event_type
		          AND r.channel = s.channel
		   )
		 ORDER BY s.id
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	// 先把命中行全部读进内存再逐条插入：迁移在遍历游标的同时还要写，sqlite 的
	// 同一连接上"边读边写"会另开连接/卡住游标，先读完最稳。
	type subRow struct {
		tenantID, eventType, channel, isEnabled                                    sql.NullString
		userIDs, emails, channelID, remark, webhookURL, webhookSecret, style, tmpl sql.NullString
	}
	var subs []subRow
	for rows.Next() {
		var r subRow
		if err := rows.Scan(&r.tenantID, &r.eventType, &r.channel, &r.userIDs, &r.emails, &r.channelID,
			&r.isEnabled, &r.remark, &r.webhookURL, &r.webhookSecret, &r.style, &r.tmpl); err != nil {
			// 单行失败跳过，不中断整批（扫描错误在这里没有可用的日志句柄，调用方已在 SQL 层可见）
			continue
		}
		subs = append(subs, r)
	}
	_ = rows.Close()

	insert := buildSubscriptionRuleInsert(dialectName)
	for _, r := range subs {
		// 方言差异：sqlite 的 BOOLEAN 读出来是 0/1 文本，pg 是 "true"/"t"
		if !isTruthy(r.isEnabled.String) {
			continue
		}

		if _, iErr := db.ExecContext(ctx, insert, r.tenantID.String, r.eventType.String, r.channel.String, r.channelID.String,
			r.userIDs.String, r.emails.String,
			r.webhookURL.String, r.webhookSecret.String, r.style.String, r.tmpl.String,
			r.remark.String); iErr != nil {
			// 单行失败跳过，不中断整批
			continue
		}
	}
	return nil
}

// isTruthy 判定布尔列文本（pg 的 t/true、sqlite/mysql 的 1）。
func isTruthy(v string) bool {
	switch v {
	case "1", "t", "true", "TRUE":
		return true
	}
	return false
}

// buildSubscriptionRuleInsert 按方言拼插入语句：
//   - 时间戳：sqlite 没有 now()（只有装了扩展才有），用 datetime('now')；
//   - 受众列是 JSON：pg/mysql 要 ::jsonb 转型，sqlite 无此类型（裸串照存）。
//
// 所有条件列都写成 `CASE WHEN 条件 THEN <列表达式> END`：sqlite（modernc）在 THEN
// 分支只有裸参数、又没有列引用时会按 NULL 处理，带上 `$n` 自身作为列表达式即正常。
func buildSubscriptionRuleInsert(dialectName string) string {
	nowExpr := "now()"
	if dialectName == "sqlite3" || dialectName == "sqlite" {
		nowExpr = "datetime('now')"
	}

	q := `
			INSERT INTO sys_notification_rules
				(tenant_id, event_type, channel, channel_id, user_ids, emails,
				 webhook_url, webhook_secret, webhook_sign_style, webhook_payload_template,
				 is_enabled, remark, created_at, updated_at)
			VALUES ($1, $2, $3, $4,
			        CASE WHEN $5 <> '' THEN JSONMARK5 END,
			        CASE WHEN $6 <> '' THEN JSONMARK6 END,
			        CASE WHEN $3 = 'WEBHOOK' THEN $7 END,
			        CASE WHEN $3 = 'WEBHOOK' THEN $8 END,
			        CASE WHEN $3 = 'WEBHOOK' THEN $9 END,
			        CASE WHEN $3 = 'WEBHOOK' THEN $10 END,
			        true, $11, NOWMARK, NOWMARK)`
	// 受众列不按渠道挑拣：迁移是保真搬运，旧订阅的 audience 列可能带着与渠道不匹配的
	// 历史值（如 WEBHOOK 行上有 emails），原样搬到规则行，让数据可查好过静默丢弃；
	// 新建/编辑时的渠道-受众校验由规则服务负责，迁移不替历史数据做"清理"。
	jsonCast := func(col string) string { return col + "::jsonb" }
	if dialectName == "sqlite3" || dialectName == "sqlite" {
		// sqlite 没有 jsonb 类型，裸串照存
		jsonCast = func(col string) string { return col }
	}
	q = strings.NewReplacer("JSONMARK5", jsonCast("$5"), "JSONMARK6", jsonCast("$6")).Replace(q)
	return strings.ReplaceAll(q, "NOWMARK", nowExpr)
}

// deleteSubscriptionMenuRow 删「通知订阅」菜单行（幂等：按 title/code 匹配；
// 规则页面接管其职能，菜单下发数据同步清理——ele/vben 菜单为后端下发）。
func deleteSubscriptionMenuRow(ctx context.Context, db *sql.DB, dialectName string) error {
	var q string
	switch dialectName {
	case "postgres":
		q = `DELETE FROM sys_menus WHERE deleted_at IS NULL AND (name = 'notification_subscription' OR path LIKE '%notification-subscription%')`
	case "mysql":
		q = `DELETE FROM sys_menus WHERE deleted_at IS NULL AND (name = 'notification_subscription' OR path LIKE '%notification-subscription%')`
	case "sqlite3", "sqlite":
		q = `DELETE FROM sys_menus WHERE deleted_at IS NULL AND (name = 'notification_subscription' OR path LIKE '%notification-subscription%')`
	default:
		return nil
	}
	if _, err := db.ExecContext(ctx, q); err != nil {
		return err
	}
	return nil
}
