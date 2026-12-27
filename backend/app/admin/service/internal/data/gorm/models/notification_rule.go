package models

import (
	"gorm.io/datatypes"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// NotificationRule 对应表 sys_notification_rules - 通知路由规则表（事件类型 → 渠道 + 参数 + 订阅者）
// tenant_id=0 为平台路由规则（内置事件的渠道映射，SendDirect 路由解析），
// tenant_id>0 为租户订阅规则（业务事件的通知规则，扇出路径逐规则投递）。
// 刻意不挂 TenantID mixin（异步派发 ctx 无 viewer，mixin 策略会 fail-closed），
// tenant_id 普通列 + 服务层手动谓词。
type NotificationRule struct {
	mixin.AutoIncrementID64

	TenantID  *int64  `gorm:"column:tenant_id;type:int unsigned;default:0;comment:归属租户（0=平台路由规则；>0=租户订阅规则）;index:idx_sys_notification_rule_tenant_event,priority:1"`
	EventType *string `gorm:"column:event_type;type:varchar(128);comment:业务事件类型（与 proto EventType 逐字同名）;index:idx_sys_notification_rule_tenant_event,priority:2"`
	Channel   *string `gorm:"column:channel;type:varchar(128);comment:投递渠道"`
	ChannelId *int64  `gorm:"column:channel_id;type:int unsigned;comment:凭证渠道行ID（SMS/EMAIL/EXT 规则指定用哪条渠道；WEBHOOK 规则不需要）"`
	IsAsync   *bool   `gorm:"column:is_async;type:tinyint(1);default:0;comment:是否异步派发（true = 入队 asynq）"`

	WebhookUrl       *string `gorm:"column:webhook_url;type:varchar(255);comment:Webhook 回调地址（仅 WEBHOOK 规则）"`
	WebhookSecret    *string `gorm:"column:webhook_secret;type:varchar(255);comment:Webhook 签名密钥（加密存储，仅 WEBHOOK 规则）"`
	WebhookSignStyle *string `gorm:"column:webhook_sign_style;type:varchar(128);comment:Webhook 出站风格（仅 WEBHOOK 规则）"`
	WebhookPayload   *string `gorm:"column:webhook_payload_template;type:varchar(255);comment:Webhook 载荷模板（{{占位符}} 渲染）"`
	SmsTemplateCode  *string `gorm:"column:sms_template_code;type:varchar(255);comment:短信模板 ID（仅 SMS 规则；覆盖渠道行同名值）"`

	UserIds *datatypes.JSON `gorm:"column:user_ids;type:json;comment:站内信收件用户ID列表（仅 INTERNAL 渠道）"`
	Emails  *datatypes.JSON `gorm:"column:emails;type:json;comment:收件邮箱列表（仅 EMAIL 渠道）"`
	Phones  *datatypes.JSON `gorm:"column:phones;type:json;comment:收件手机号列表（仅 SMS 规则）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.IsEnabled
	mixin.Remark
}

// TableName 指定表名
func (NotificationRule) TableName() string {
	return "sys_notification_rules"
}
