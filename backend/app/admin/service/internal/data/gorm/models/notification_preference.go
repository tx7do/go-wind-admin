package models

import (
	"gorm.io/datatypes"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// NotificationPreference 对应表 notification_preferences - 用户通知偏好表（静音时段 + 分类退订）
// 每用户一行。刻意不挂 TenantID mixin：偏好跟着人走而不是跟着租户走（全员广播在
// SystemContext 下按页处理全平台受众），唯一访问锚是 user_id。
type NotificationPreference struct {
	mixin.AutoIncrementID64

	UserID           *int64          `gorm:"column:user_id;type:int unsigned;comment:用户ID（唯一，每用户一行）;uniqueIndex"`
	QuietEnabled     *bool           `gorm:"column:quiet_enabled;type:tinyint(1);default:0;comment:是否启用实时推送静音时段（只抑制 SSE 实时推送，收件行照常落库）"`
	QuietStartMinute *int32          `gorm:"column:quiet_start_minute;type:int;default:1320;comment:静音开始：自当日 00:00 起的分钟数（0-1439）"`
	QuietEndMinute   *int32          `gorm:"column:quiet_end_minute;type:int;default:480;comment:静音结束：跨零点窗口 start > end 合法"`
	MutedCategoryIds *datatypes.JSON `gorm:"column:muted_category_ids;type:json;comment:退订的站内信分类ID列表（仅约束全员广播）"`

	mixin.TimeAt
	mixin.OperatorID64
}

// TableName 指定表名
func (NotificationPreference) TableName() string {
	return "notification_preferences"
}
