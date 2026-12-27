package models

import (
	"time"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// NotificationDelivery 对应表 sys_notification_deliveries - 通知投递台账表
// 一条通知 × 一个渠道 × 一个收件人 = 一行。平台级全局表（无租户隔离）：
// 收件地址跨租户，读侧只开放给平台管理员。
type NotificationDelivery struct {
	mixin.AutoIncrementID64

	EventType       *string    `gorm:"column:event_type;type:varchar(128);comment:业务事件类型"`
	Channel         *string    `gorm:"column:channel;type:varchar(128);comment:投递渠道;uniqueIndex:uidx_sys_notification_delivery_request_channel,priority:2"`
	ChannelId       *int64     `gorm:"column:channel_id;type:int unsigned;comment:实际选中的渠道配置ID"`
	RecipientUserId *int64     `gorm:"column:recipient_user_id;type:int unsigned;comment:收件用户ID（直发模式可为空）;index:idx_sys_notification_delivery_recipient_user"`
	RelatedId       *int64     `gorm:"column:related_id;type:int unsigned;comment:关联业务对象ID（按事件类型解释）"`
	Target          *string    `gorm:"column:target;type:varchar(255);comment:投递目标（脱敏后的地址）"`
	Status          *string    `gorm:"column:status;type:varchar(128);comment:投递状态"`
	LastError       *string    `gorm:"column:last_error;type:varchar(255);comment:最近一次失败原因"`
	RequestId       *string    `gorm:"column:request_id;type:varchar(64);comment:派发请求ID（幂等锚）;uniqueIndex:uidx_sys_notification_delivery_request_channel,priority:1"`
	Attempts        *uint32    `gorm:"column:attempts;type:int unsigned;default:0;comment:实际尝试投递次数（含首次）"`
	SentAt          *time.Time `gorm:"column:sent_at;type:datetime;comment:投递完成时间"`
	ProviderId      *string    `gorm:"column:provider_id;type:varchar(255);comment:服务商侧的消息/请求 ID（扩展渠道回执带回，对账用）"`

	mixin.TimeAt
	mixin.OperatorID64
}

// TableName 指定表名
func (NotificationDelivery) TableName() string {
	return "sys_notification_deliveries"
}
