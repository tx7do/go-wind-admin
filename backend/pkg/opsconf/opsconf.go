// Package opsconf 业务运维调优参数的配置载体（configs/ops.yaml）。
//
// 经 kratos-bootstrap config 包的 RegisterConfig 正规通道注册进引导装载
// （与 conf.Bootstrap 同一装载面——本地配置目录与远程配置源通吃），
// LoadBootstrapConfig 的 Scan 原地回填 Proto；main.go 须在 bootstrap.RunApp
// 之前调用 Register。零值=未配置，各消费方按各自缺省语义处理。
package opsconf

import (
	bConfig "github.com/tx7do/kratos-bootstrap/config"

	opsconfv1 "go-wind-admin/api/gen/go/conf/v1"
)

// Proto 注册进引导装载的运维参数载体（LoadBootstrapConfig 的 Scan 原地回填）。
var Proto = &opsconfv1.OpsConfig{}

// Register 把运维参数注册进引导装载；须在 bootstrap.RunApp 之前调用，
// 重复注册被 config 包去重，幂等安全。
func Register() {
	bConfig.RegisterConfig(Proto)
}

// NotificationDeliveryStaleMinutes 通知投递超期阈值（分钟）。
// 0=未配置（消费方按缺省 15 处理，下限 10）。
func NotificationDeliveryStaleMinutes() int32 {
	return Proto.GetOps().GetNotification().GetDeliveryStaleMinutes()
}

// NotificationArchivedRetentionHours 通知归档死信保留时长（小时）。
// 0=未配置（消费方按缺省 24 处理，下限 1）。
func NotificationArchivedRetentionHours() int32 {
	return Proto.GetOps().GetNotification().GetArchivedRetentionHours()
}

// AuditArchiveDir 审计归档 JSONL 输出目录；空=未配置（缺省 ./data/audit-archive）。
func AuditArchiveDir() string {
	return Proto.GetOps().GetAuditArchive().GetDir()
}

// AuditArchiveRetentionDays 库内审计保留天数。
// 0=未配置（缺省 180；已配置的非正值消费方也按缺省处理）。
func AuditArchiveRetentionDays() int32 {
	return Proto.GetOps().GetAuditArchive().GetRetentionDays()
}

// BackupRetentionDays 备份自动清理保留天数。第二返回值=false=未配置
// （消费方按缺省 30 处理）；已配置的 0/负数=显式关闭自动清理。
func BackupRetentionDays() (int32, bool) {
	b := Proto.GetOps().GetBackup()
	if b == nil || b.RetentionDays == nil {
		return 0, false
	}
	return *b.RetentionDays, true
}
