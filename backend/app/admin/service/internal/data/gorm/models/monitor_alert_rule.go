package models

import (
	"time"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// MonitorAlertRule 对应表 monitor_alert_rules - 监控告警规则表
// 指标阈值 → 触发通知（显式渠道 + 目标，不经路由表）。平台全局（监控是平台域）。
type MonitorAlertRule struct {
	mixin.AutoIncrementID64

	Name            *string    `gorm:"column:name;type:varchar(255);comment:规则名称"`
	Metric          *string    `gorm:"column:metric;type:varchar(128);comment:监控指标"`
	Op              *string    `gorm:"column:op;type:varchar(128);comment:比较运算（DB_PING_FAIL 忽略本列）"`
	Threshold       *float64   `gorm:"column:threshold;type:double;comment:阈值（DB_PING_FAIL 忽略本列）"`
	CooldownMinutes *uint32    `gorm:"column:cooldown_minutes;type:int unsigned;default:30;comment:重复告警冷却（分钟）：持续越限时按此间隔重发"`
	Channel         *string    `gorm:"column:channel;type:varchar(128);comment:告警渠道（显式指定，不经路由表）"`
	Target          *string    `gorm:"column:target;type:varchar(255);comment:投递目标：EMAIL 为收件地址，WEBHOOK 为回调 URL"`
	IsEnabled       *bool      `gorm:"column:is_enabled;type:tinyint(1);default:1;comment:是否启用;index:idx_monitor_alert_enabled"`
	LastFiring      *bool      `gorm:"column:last_firing;type:tinyint(1);default:0;comment:上次扫描是否越限（区分「首次触发」与「恢复」）"`
	LastValue       *float64   `gorm:"column:last_value;type:double;comment:上次扫描的指标值"`
	LastAlertedAt   *time.Time `gorm:"column:last_alerted_at;type:datetime;comment:上次告警时间（冷却判断锚）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.Remark
}

// TableName 指定表名
func (MonitorAlertRule) TableName() string {
	return "monitor_alert_rules"
}
