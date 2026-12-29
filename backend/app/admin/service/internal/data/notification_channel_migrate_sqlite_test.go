package data

// notification_channel_migrate 的迁移端到端测试（SQLite 方言）。
//
// 迁移背景：sys_notification_channels 的 name 唯一约束从全局唯一放宽为
// (tenant_id, name) 复合唯一，ent 的 Schema.Create 只加不删，旧全局唯一索引
// 需要这里幂等摘除。测试钉住三件事：
//   - 摘除确实发生（索引消失、表数据不受影响）；
//   - 幂等：索引不存在时再执行不报错；
//   - 防御面：nil db 直接返回、未知方言不盲跑 SQL。

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

// newChannelMigrationSQLiteDB 起一个独立 modernc SQLite 内存库并建出带
// 旧全局唯一索引的渠道表（模拟存量库形态）。suffix 区分同测试内的多个库
// （cache=shared 下同名 URI 会共享同一个库）。
func newChannelMigrationSQLiteDB(t *testing.T, suffix string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:enttest_channel_migrate_"+t.Name()+"_"+suffix+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(context.Background(), `
CREATE TABLE sys_notification_channels (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 0,
    name TEXT NOT NULL,
    type TEXT
);
CREATE UNIQUE INDEX `+"`"+legacyChannelNameIndex+"`"+` ON sys_notification_channels (name);`)
	require.NoError(t, err)

	// 预置两行同名渠道（旧索引下它们分属不同租户——正是放宽唯一约束要解决的场景）
	// 预置两行不同名渠道（旧全局唯一索引在位时同名行插不进去——这正是要摘它的原因）
	_, err = db.ExecContext(context.Background(), `
INSERT INTO sys_notification_channels (tenant_id, name, type) VALUES (1, 'ops-webhook', 'webhook');
INSERT INTO sys_notification_channels (tenant_id, name, type) VALUES (2, 'ops-webhook-2', 'webhook');`)
	require.NoError(t, err)
	return db
}

// channelNameIndexExists 查询旧索引是否仍存在。
func channelNameIndexExists(t *testing.T, db *sql.DB) bool {
	t.Helper()
	var cnt int
	require.NoError(t, db.QueryRowContext(context.Background(),
		`SELECT count(*) FROM sqlite_master WHERE type='index' AND name=?`, legacyChannelNameIndex).Scan(&cnt))
	return cnt > 0
}

func TestDropLegacyNotificationChannelNameIndex(t *testing.T) {
	ctx := context.Background()

	// sqlite3 方言（ent 驱动方言名）
	db := newChannelMigrationSQLiteDB(t, "a")
	require.True(t, channelNameIndexExists(t, db), "建表后旧索引应存在")

	// 旧索引在位：跨租户同名渠道被拒（复合唯一放宽要解决的正是这个）
	_, err := db.ExecContext(ctx,
		`INSERT INTO sys_notification_channels (tenant_id, name, type) VALUES (2, 'ops-webhook', 'webhook')`)
	require.Error(t, err, "旧索引在位时跨租户同名渠道应被拒")

	require.NoError(t, DropLegacyNotificationChannelNameIndex(ctx, db, "sqlite3"), "sqlite3 方言迁移应成功")
	require.False(t, channelNameIndexExists(t, db), "迁移后旧全局唯一索引应被摘除")

	// 迁移后：跨租户同名渠道可建（放宽生效）
	_, err = db.ExecContext(ctx,
		`INSERT INTO sys_notification_channels (tenant_id, name, type) VALUES (2, 'ops-webhook', 'webhook')`)
	require.NoError(t, err, "摘除旧索引后跨租户同名渠道应可建")

	// 表数据不受影响
	var cnt int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM sys_notification_channels`).Scan(&cnt))
	require.Equal(t, 3, cnt, "摘索引不应动表数据")

	// 幂等：索引已不存在时再执行零操作不报错
	require.NoError(t, DropLegacyNotificationChannelNameIndex(ctx, db, "sqlite3"))
	require.False(t, channelNameIndexExists(t, db))

	// sqlite 方言别名同语义
	db2 := newChannelMigrationSQLiteDB(t, "b")
	require.NoError(t, DropLegacyNotificationChannelNameIndex(ctx, db2, "sqlite"))
	require.False(t, channelNameIndexExists(t, db2))

	// 未知方言：不盲跑 SQL、原样返回 nil（留给显式运维处理）
	db3 := newChannelMigrationSQLiteDB(t, "c")
	require.NoError(t, DropLegacyNotificationChannelNameIndex(ctx, db3, "oracle"), "未知方言应跳过")
	require.True(t, channelNameIndexExists(t, db3), "未知方言不得摘索引")

	// nil db：直接返回 nil 不 panic
	require.NoError(t, DropLegacyNotificationChannelNameIndex(ctx, nil, "sqlite3"))
}

// TestDropLegacyNotificationChannelNameIndex_OtherDialects 覆盖剩余方言分支：
//   - postgres 分支的 DROP INDEX IF EXISTS 与 SQLite 方言同构，可在内存库上真执行；
//   - mysql 分支的 ALTER TABLE ... DROP INDEX 在 SQLite 上必然失败——用于钉住
//     “方言 SQL 执行失败必须原样返回错误”的传播行为（best-effort 由调用方
//     ent_client.go 的 WARN 兜底，函数本身不得吞错）。
//
// 注：postgres/mysql 的真实方言行为属 PG/MySQL 专属环境，此处仅在 SQLite 上
// 验证分支可达与错误传播，不模拟方言语义。
func TestDropLegacyNotificationChannelNameIndex_OtherDialects(t *testing.T) {
	ctx := context.Background()

	// postgres 分支：SQL 同构，摘除应真实发生
	db := newChannelMigrationSQLiteDB(t, "pg")
	require.True(t, channelNameIndexExists(t, db), "建表后旧索引应存在")
	require.NoError(t, DropLegacyNotificationChannelNameIndex(ctx, db, "postgres"), "postgres 分支应成功")
	require.False(t, channelNameIndexExists(t, db), "postgres 分支应摘除旧索引")

	// mysql 分支：方言 SQL 在 SQLite 上执行失败，错误必须原样上抛
	db2 := newChannelMigrationSQLiteDB(t, "mysql")
	err := DropLegacyNotificationChannelNameIndex(ctx, db2, "mysql")
	require.Error(t, err, "mysql 方言 SQL 在 SQLite 上应执行失败并返回错误")
	require.True(t, channelNameIndexExists(t, db2), "失败的迁移不得改动表结构")
}
