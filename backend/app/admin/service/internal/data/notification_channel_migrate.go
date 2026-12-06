package data

import (
	"context"
	"database/sql"
)

// 渠道租户化（2026-12-06）的一次性索引迁移。
//
// 背景：sys_notification_channels 的 name 唯一约束从全局唯一放宽为
// (tenant_id, name) 复合唯一——租户自有渠道与平台渠道可以同名。ent 的
// Schema.Create 只加不删（缺 WithDropIndex；开了则是全局行为，会波及其他表
// 的手工索引），所以新复合索引由 atlas diff 建出后，**旧全局唯一索引留在库里**：
// 不摘除它，租户 B 建与租户 A 同名的渠道仍会被旧索引拒绝，复合唯一的放宽等于
// 没生效。这里按 api_endpoint_migrate.go 的先例做幂等摘除。
//
// 由 ent_client.go 的建库回调在 Schema.Create 之后调用（此时新复合索引已建，
// 摘旧索引纯放宽）；best-effort：失败 WARN 不阻断启动（温和迁移原则），残留的
// 旧索引只影响"跨租户同名"，不影响既有功能。

const legacyChannelNameIndex = "uidx_sys_notification_channel_name"

// DropLegacyNotificationChannelNameIndex 摘除渠道表的全局 name 唯一索引
// （幂等：索引不存在时各方言的 IF EXISTS / 容错分支直接跳过）。
func DropLegacyNotificationChannelNameIndex(ctx context.Context, db *sql.DB, dialect string) error {
	if db == nil {
		return nil
	}
	var q string
	switch dialect {
	case "postgres":
		q = `DROP INDEX IF EXISTS ` + legacyChannelNameIndex
	case "mysql":
		q = `ALTER TABLE sys_notification_channels DROP INDEX ` + legacyChannelNameIndex
	case "sqlite3", "sqlite":
		q = `DROP INDEX IF EXISTS ` + legacyChannelNameIndex
	default:
		return nil // 未知方言：留给显式运维处理，不盲跑 SQL
	}
	if _, err := db.ExecContext(ctx, q); err != nil {
		return err
	}
	return nil
}
