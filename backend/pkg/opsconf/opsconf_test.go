package opsconf

// 运维调优参数载体（configs/ops.yaml）的读取语义测试。
//
// 消费方契约：未配置（Proto 零值）一律回落消费方自己的缺省值——这里钉住
// "零值载体上各读取器不 panic、返回零值"与"字段显式置值后透出"两条。

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	opsconfv1 "go-wind-admin/api/gen/go/conf/v1"
)

// TestUnsetProtoReturnsZeroValues 零值载体：全部读取器返回 0/空（未配置语义），
// 备份保留天数第二返回值 false（消费方按缺省 30 处理）。
func TestUnsetProtoReturnsZeroValues(t *testing.T) {
	backup := Proto.GetOps().GetBackup()
	_ = backup
	proto := &opsconfv1.OpsConfig{}
	saved := Proto
	Proto = proto
	t.Cleanup(func() { Proto = saved })

	require.Zero(t, NotificationDeliveryStaleMinutes(), "未配置应返回 0（消费方按缺省 15 处理）")
	require.Zero(t, NotificationArchivedRetentionHours(), "未配置应返回 0（消费方按缺省 24 处理）")
	require.Empty(t, AuditArchiveDir(), "未配置应返回空串（缺省 ./data/audit-archive）")
	require.Zero(t, AuditArchiveRetentionDays(), "未配置应返回 0（消费方按缺省 180 处理）")

	days, configured := BackupRetentionDays()
	require.Zero(t, days)
	require.False(t, configured, "未配置时第二返回值必须 false，0/负值留给显式关闭语义")
}

// TestSetProtoValuesRoundTrip 显式配置透出：各读取器原样返回配置值。
func TestSetProtoValuesRoundTrip(t *testing.T) {
	saved := Proto
	Proto = &opsconfv1.OpsConfig{
		Ops: &opsconfv1.OpsConfig_Ops{
			Notification: &opsconfv1.OpsConfig_Ops_Notification{
				DeliveryStaleMinutes:   trans.Ptr(int32(20)),
				ArchivedRetentionHours: trans.Ptr(int32(48)),
			},
			AuditArchive: &opsconfv1.OpsConfig_Ops_AuditArchive{
				Dir:           trans.Ptr("/var/audit"),
				RetentionDays: trans.Ptr(int32(365)),
			},
			Backup: &opsconfv1.OpsConfig_Ops_Backup{
				RetentionDays: trans.Ptr(int32(0)), // 显式 0 = 关闭自动清理
			},
		},
	}
	t.Cleanup(func() { Proto = saved })

	require.Equal(t, int32(20), NotificationDeliveryStaleMinutes())
	require.Equal(t, int32(48), NotificationArchivedRetentionHours())
	require.Equal(t, "/var/audit", AuditArchiveDir())
	require.Equal(t, int32(365), AuditArchiveRetentionDays())

	days, configured := BackupRetentionDays()
	require.Equal(t, int32(0), days)
	require.True(t, configured, "显式 0/负数是『关闭自动清理』的语义，必须与未配置区分")
}

// TestRegisterIsIdempotent 重复注册不 panic（config 包去重；Register 须在
// RunApp 前调用，多入口调用是合法用法）。
func TestRegisterIsIdempotent(t *testing.T) {
	require.NotPanics(t, func() {
		Register()
		Register()
	})
}
