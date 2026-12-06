package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// NotificationChannel holds the schema definition for the NotificationChannel entity.
// 通知渠道：tenant_id=0 为平台全局渠道（找回密码/验证码等系统能力共用 SMTP 池），
// 租户自有渠道（WEBHOOK/EXT_* 群机器人与 IM 应用，租户管理员自配）落自己的 tenant_id。
// 刻意用普通列而非 mixin.TenantID 自动策略：本表被大量系统内部路径直查——asynq
// 异步派发的 ctx 没有 viewer（TenantPrivacy 会 fail-closed 全灭）、找回密码等
// 事务性邮件需要跨租户读平台 SMTP 池——自动租户谓词会把认证链路打挂或静默改行为
// （docs/notification_domain_design.md「渠道租户化」一节）。租户隔离由
// NotificationChannelService 手动谓词承担（List 过滤 own、Create 强制落 viewer
// 租户、Get/Delete 归属校验）；内部派发路径不带谓词。
type NotificationChannel struct {
	ent.Schema
}

func (NotificationChannel) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_notification_channels",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("通知渠道表"),
	}
}

// Fields of the NotificationChannel.
func (NotificationChannel) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("tenant_id").
			Comment("归属租户（0=平台全局；租户自有渠道仅 WEBHOOK/EXT_* 类型）").
			Default(0).
			Optional().
			Nillable(),
		field.String("name").
			Comment("渠道名称").
			NotEmpty(),
		field.Enum("type").
			Comment("渠道类型（EMAIL/WEBHOOK/SMS 老三样 + EXT_* 扩展渠道）").
			NamedValues(
				"Email", "EMAIL",
				"Webhook", "WEBHOOK",
				"Sms", "SMS",
				// EXT_* 扩展渠道（settings 列整包配置；成员名与 proto Type 枚举逐字相同）
				"WecomApp", "WECOM_APP",
				"DingtalkApp", "DINGTALK_APP",
				"FeishuApp", "FEISHU_APP",
				"Wechat", "WECHAT",
				"Telegram", "TELEGRAM",
				"Slack", "SLACK",
				"Discord", "DISCORD",
				"Teams", "TEAMS",
				"Gchat", "GCHAT",
				"Webex", "WEBEX",
				"Line", "LINE",
				"Matrix", "MATRIX",
				"Mattermost", "MATTERMOST",
				"Rocketchat", "ROCKETCHAT",
				"Zulip", "ZULIP",
				"Bark", "BARK",
				"Ntfy", "NTFY",
				"Gotify", "GOTIFY",
				"Serverchan", "SERVERCHAN",
				"Wxpusher", "WXPUSHER",
				"Pushover", "PUSHOVER",
				"Pushbullet", "PUSHBULLET",
				"Pushdeer", "PUSHDEER",
				"Jpush", "JPUSH",
				"Getui", "GETUI",
				"Huaweisms", "HUAWEISMS",
				"Yunpian", "YUNPIAN",
				"Twilio", "TWILIO",
				"Vonage", "VONAGE",
				"Whatsapp", "WHATSAPP",
				"Mailgun", "MAILGUN",
				"Sendgrid", "SENDGRID",
				"Postmark", "POSTMARK",
				"Ifttt", "IFTTT",
				"Join", "JOIN",
				"Homeassistant", "HOMEASSISTANT",
				"Datadog", "DATADOG",
				"Opsgenie", "OPSGENIE",
				"Pagerduty", "PAGERDUTY",
			).
			Default("EMAIL"),
		field.Text("settings").
			Comment("扩展渠道配置 JSON（sensitive 字段值 EncryptIfNeeded 加密）").
			Optional().
			Nillable(),
		field.String("smtp_host").
			Comment("SMTP 服务器地址").
			Optional().
			Nillable(),
		field.Uint32("smtp_port").
			Comment("SMTP 端口（25/465/587）").
			Optional().
			Nillable(),
		field.String("smtp_username").
			Comment("SMTP 用户名").
			Optional().
			Nillable(),
		field.String("smtp_password").
			Comment("SMTP 密码/授权码（EncryptIfNeeded 加密存储）").
			Sensitive().
			Optional().
			Nillable(),
		field.String("smtp_from").
			Comment("发件人地址").
			Optional().
			Nillable(),
		field.String("smtp_from_name").
			Comment("发件人显示名（如 GoWind，收件客户端直接显示该名）").
			Optional().
			Nillable(),
		field.Enum("smtp_tls").
			Comment("加密方式").
			NamedValues(
				"None", "NONE",
				"StartTls", "START_TLS",
				"Ssl", "SSL",
			).
			Default("START_TLS").
			Optional().
			Nillable(),

		// WEBHOOK 渠道的两列：SMTP 那几列对它没有意义，见 docs §6 决策点 2（选 A：按渠道加列，
		// 不上 settings JSON——SMTP 会因此变成两种真相源）。
		field.String("webhook_url").
			Comment("Webhook 回调地址（仅 WEBHOOK 渠道）").
			Optional().
			Nillable(),
		field.String("webhook_secret").
			Comment("Webhook 签名密钥（EncryptIfNeeded 加密存储，仅 WEBHOOK 渠道）").
			Sensitive().
			Optional().
			Nillable(),
		// 出站风格与载荷模板：同属"这一条 webhook 到底发成什么形状"，所以跟着渠道行走，
		// 不进规则表（规则表答的是"这个事件走哪个渠道"）。见 docs §4 N。
		field.Enum("webhook_sign_style").
			Comment("Webhook 出站风格（签名位置/算法与应答判据，仅 WEBHOOK 渠道）").
			NamedValues(
				"Custom", "CUSTOM",
				"None", "NONE",
				"Dingtalk", "DINGTALK",
				"Feishu", "FEISHU",
				"Wecom", "WECOM",
			).
			Default("CUSTOM").
			Optional().
			Nillable(),
		field.String("webhook_payload_template").
			Comment("Webhook 载荷模板（{{占位符}} 渲染；留空则用该风格的内置默认 JSON）").
			Optional().
			Nillable(),

		// SMS 渠道的各列：同 WEBHOOK 的按渠道加列决策——SMTP/WEBHOOK 那些列对它没有意义，
		// 也不上 settings JSON（同一行只允许一种真相源）。密钥走 EncryptIfNeeded 加密存储。
		field.Enum("sms_provider").
			Comment("短信服务商（仅 SMS 渠道）").
			NamedValues(
				"Aliyun", "ALIYUN",
				"Tencent", "TENCENT",
			).
			Default("ALIYUN").
			Optional().
			Nillable(),
		field.String("sms_access_key_id").
			Comment("短信访问密钥 ID（仅 SMS 渠道）").
			Optional().
			Nillable(),
		field.String("sms_access_secret").
			Comment("短信访问密钥 Secret（EncryptIfNeeded 加密存储，仅 SMS 渠道）").
			Sensitive().
			Optional().
			Nillable(),
		field.String("sms_sign_name").
			Comment("短信签名（服务商侧已备案的签名名，仅 SMS 渠道）").
			Optional().
			Nillable(),
		field.String("sms_template_code").
			Comment("短信验证码模板 ID（服务商侧审核通过的模板，仅 SMS 渠道）").
			Optional().
			Nillable(),
		field.String("sms_app_id").
			Comment("短信应用 ID（腾讯云 SmsSdkAppId 必填；阿里云留空）").
			Optional().
			Nillable(),
		field.String("sms_region").
			Comment("服务地域（腾讯云必填如 ap-guangzhou；阿里云留空）").
			Optional().
			Nillable(),
	}
}

// Mixin of the NotificationChannel.
func (NotificationChannel) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.Remark{},
		mixin.SwitchStatus{},
	}
}

// Indexes of the NotificationChannel.
func (NotificationChannel) Indexes() []ent.Index {
	return []ent.Index{
		// 复合唯一：同名在不同租户各自可用（全局唯一是平台全局时代的约束，
		// 租户化后放宽为 (tenant_id, name)；ent 迁移只加不删，旧全局唯一索引用
		// notification_channel_migrate.go 的幂等摘除钩子清理）。
		index.Fields("tenant_id", "name").Unique().
			StorageKey("uidx_sys_notification_channel_tenant_name"),
	}
}
