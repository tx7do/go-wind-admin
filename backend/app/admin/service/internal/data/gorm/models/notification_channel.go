package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// NotificationChannel 对应表 sys_notification_channels - 通知渠道表
// tenant_id=0 为平台全局渠道（找回密码/验证码等系统能力共用 SMTP 池），租户自有渠道落自己的 tenant_id。
// 刻意用普通列而非 mixin.TenantID64 自动策略：本表被大量系统内部路径直查（asynq 异步派发的
// ctx 没有 viewer、事务性邮件需要跨租户读平台 SMTP 池），租户隔离由服务层手动谓词承担。
type NotificationChannel struct {
	mixin.AutoIncrementID64

	TenantID *int64  `gorm:"column:tenant_id;type:int unsigned;default:0;comment:归属租户（0=平台全局；租户自有渠道仅 WEBHOOK/EXT_* 类型）;uniqueIndex:uidx_sys_notification_channel_tenant_name,priority:1"`
	Name     *string `gorm:"column:name;type:varchar(255);comment:渠道名称;uniqueIndex:uidx_sys_notification_channel_tenant_name,priority:2"`
	Type     *string `gorm:"column:type;type:varchar(128);comment:渠道类型（EMAIL/WEBHOOK/SMS 老三样 + EXT_* 扩展渠道）"`

	Settings         *string `gorm:"column:settings;type:text;comment:扩展渠道配置 JSON（sensitive 字段值加密）"`
	SmtpHost         *string `gorm:"column:smtp_host;type:varchar(255);comment:SMTP 服务器地址"`
	SmtpPort         *uint32 `gorm:"column:smtp_port;type:int unsigned;comment:SMTP 端口（25/465/587）"`
	SmtpUsername     *string `gorm:"column:smtp_username;type:varchar(255);comment:SMTP 用户名"`
	SmtpPassword     *string `gorm:"column:smtp_password;type:varchar(255);comment:SMTP 密码/授权码（加密存储）"`
	SmtpFrom         *string `gorm:"column:smtp_from;type:varchar(255);comment:发件人地址"`
	SmtpFromName     *string `gorm:"column:smtp_from_name;type:varchar(255);comment:发件人显示名"`
	SmtpTls          *string `gorm:"column:smtp_tls;type:varchar(128);comment:加密方式"`
	WebhookUrl       *string `gorm:"column:webhook_url;type:varchar(255);comment:Deprecated：已移到通知路由规则行"`
	WebhookSecret    *string `gorm:"column:webhook_secret;type:varchar(255);comment:Deprecated：已移到通知路由规则行"`
	WebhookSignStyle *string `gorm:"column:webhook_sign_style;type:varchar(128);comment:Deprecated：已移到通知路由规则行（签名位置/算法与应答判据）"`
	WebhookPayload   *string `gorm:"column:webhook_payload_template;type:varchar(255);comment:Deprecated：已移到通知路由规则行（载荷模板）"`
	SmsProvider      *string `gorm:"column:sms_provider;type:varchar(128);comment:短信服务商（仅 SMS 渠道）"`
	SmsAccessKeyId   *string `gorm:"column:sms_access_key_id;type:varchar(255);comment:短信访问密钥 ID（仅 SMS 渠道）"`
	SmsAccessSecret  *string `gorm:"column:sms_access_secret;type:varchar(255);comment:短信访问密钥 Secret（加密存储，仅 SMS 渠道）"`
	SmsSignName      *string `gorm:"column:sms_sign_name;type:varchar(255);comment:短信签名（仅 SMS 渠道）"`
	SmsTemplateCode  *string `gorm:"column:sms_template_code;type:varchar(255);comment:Deprecated：短信模板 ID 已移到通知路由规则行"`
	SmsAppId         *string `gorm:"column:sms_app_id;type:varchar(255);comment:短信应用 ID（腾讯云 SmsSdkAppId）"`
	SmsRegion        *string `gorm:"column:sms_region;type:varchar(255);comment:服务地域（腾讯云必填）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.Remark
	mixin.SwitchStatus
}

// TableName 指定表名
func (NotificationChannel) TableName() string {
	return "sys_notification_channels"
}
