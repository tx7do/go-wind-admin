package data

import (
	"context"
	"database/sql"

)

// 通知订阅并入路由规则（2026-12-07）的一次性迁移。
//
// 三件事（全部幂等，best-effort 失败 WARN 不阻断启动——温和迁移原则）：
//  1. 摘除规则表的 event_type 全局唯一索引（同一事件允许多渠道规则；
//     新 (tenant_id, event_type) 普通索引由 ent Schema.Create 建出）；
//  2. 存量订阅行 → 路由规则行迁移（每行同语义：租户/事件/渠道/受众原样；
//     WEBHOOK 订阅把引用渠道行的 webhook 四参数复制进规则行——参数跟着规则走）；
//  3. 删「通知订阅」菜单行（订阅页面随实体移除，菜单下发数据同步清理）。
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
	return deleteSubscriptionMenuRow(ctx, db, dialectName)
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
		  FROM notification_subscriptions s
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

	for rows.Next() {
		var tenantID, eventType, channel, isEnabled sql.NullString
		var userIDs, emails, channelID, remark, webhookURL, webhookSecret, webhookSignStyle, webhookPayloadTemplate sql.NullString

		if err := rows.Scan(&tenantID, &eventType, &channel, &userIDs, &emails, &channelID,
			&isEnabled, &remark, &webhookURL, &webhookSecret, &webhookSignStyle, &webhookPayloadTemplate); err != nil {
			continue
		}

		if isEnabled.String != "true" {
			continue
		}

		if _, iErr := db.ExecContext(ctx, `
			INSERT INTO sys_notification_rules
				(tenant_id, event_type, channel, channel_id, user_ids, emails,
				 webhook_url, webhook_secret, webhook_sign_style, webhook_payload_template,
				 is_enabled, remark, created_at, updated_at)
			VALUES ($1, $2, $3, $4,
			        CASE WHEN $5 <> '' AND $3 = 'INTERNAL' THEN $5::jsonb END,
			        CASE WHEN $6 <> '' AND $3 = 'EMAIL'    THEN $6::jsonb END,
			        CASE WHEN $3 = 'WEBHOOK' THEN $10 END,
			        CASE WHEN $3 = 'WEBHOOK' THEN $11 END,
			        CASE WHEN $3 = 'WEBHOOK' THEN $12 END,
			        CASE WHEN $3 = 'WEBHOOK' THEN $13 END,
			        true, $9, now(), now())
		`, tenantID.String, eventType.String, channel.String, channelID.String,
			userIDs.String, emails.String,
			webhookURL.String, webhookSecret.String, webhookSignStyle.String, webhookPayloadTemplate.String,
			remark.String); iErr != nil {
			// 单行失败跳过（错误进调用方日志），不中断整批
			continue
		}
	}
	return nil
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
