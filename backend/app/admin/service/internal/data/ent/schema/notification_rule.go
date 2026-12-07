package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// NotificationRule holds the schema definition for the NotificationRule entity.
//
// 通知路由规则：**事件 → 渠道 + 渠道参数 + 订阅者** 的一体化配置点（2026-12-07
// 重构：原"订阅"实体并入本表——每条规则直接设定订阅者，订阅就是针对规则的订阅）。
//
// 两种角色按 tenant_id 区分：
//   - 平台路由规则（tenant_id=0）：内置事件的渠道映射（找回密码/换绑验证码等），
//     供 SendDirect 路由解析；播种见 service/notification_rule_service.go 的 init
//     （空表才播，删掉不复活）。
//   - 租户订阅规则（tenant_id>0）：租户为业务事件（告警/配额/审批完成等）配置的
//     通知规则，带受众与渠道参数，由扇出路径逐规则投递。
//
// 同一事件允许多条规则（多渠道扇出）：唯一 event_type 索引已由迁移钩子摘除。
// 租户隔离与 sys_notification_channels 同款：不挂 TenantID mixin（异步派发 ctx
// 无 viewer，mixin 策略会 fail-closed），tenant_id 普通列 + 服务层手动谓词。
//
// webhook 四参数与短信模板 ID 跟着规则走（"这次投递发成什么形状"是规则的事）；
// 渠道只留账号级基础参数（SMTP 全套、SMS 服务商密钥/签名）。见 docs/notification_domain_design.md。
type NotificationRule struct {
	ent.Schema
}

func (NotificationRule) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_notification_rules",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("通知路由规则表（事件类型 → 渠道 + 参数 + 订阅者）"),
	}
}

// Fields of the NotificationRule.
func (NotificationRule) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("tenant_id").
			Comment("归属租户（0=平台路由规则；>0=租户订阅规则）").
			Default(0).
			Optional().
			Nillable(),

		// 枚举列一律 Optional().Nillable()：copier 的枚举转换是"指针↔指针对"，
		// 值型枚举列配可选指针 DTO 字段会失配并把 DTO 落成零值枚举（同 sys_notification_deliveries）。
		field.Enum("event_type").
			Comment("业务事件类型（全量 11 值，与 proto EventType 逐字同名）").
			NamedValues(
				"PasswordResetCode", "PASSWORD_RESET_CODE",
				"ContactBindCode", "CONTACT_BIND_CODE",
				"ChannelTestEmail", "CHANNEL_TEST_EMAIL",
				"InternalMessage", "INTERNAL_MESSAGE",
				"MonitorAlert", "MONITOR_ALERT",
				"ChannelTestSms", "CHANNEL_TEST_SMS",
				"PhoneBindCode", "PHONE_BIND_CODE",
				"ChannelTestExt", "CHANNEL_TEST_EXT",
				"PlanExpiring", "PLAN_EXPIRING",
				"QuotaExceeded", "QUOTA_EXCEEDED",
				"ApprovalFinished", "APPROVAL_FINISHED",
			).
			Optional().
			Nillable(),

		field.Enum("channel").
			Comment("投递渠道").
			NamedValues(
				"Email", "EMAIL",
				"Sms", "SMS",
				"Webhook", "WEBHOOK",
				"Internal", "INTERNAL",
				"Ext", "EXT",
			).
			Optional().
			Nillable(),

		field.Int64("channel_id").
			Comment("凭证渠道行ID（SMS/EMAIL/EXT 规则指定用哪条渠道的账号；WEBHOOK 规则不需要，nil）").
			Optional().
			Nillable(),

		field.Bool("is_async").
			Comment("是否异步派发（true = 入队 asynq，请求不等投递结论）").
			Default(false).
			Optional().
			Nillable(),

		// WEBHOOK 规则四参数：跟着规则走（"这次投递发成什么形状"是规则的事），
		// 渠道行的同名列已废弃（保留列兼容，服务层不再读取）。
		field.String("webhook_url").
			Comment("Webhook 回调地址（仅 WEBHOOK 规则；替代渠道行同名列）").
			Optional().
			Nillable(),
		field.String("webhook_secret").
			Comment("Webhook 签名密钥（EncryptIfNeeded 加密存储，仅 WEBHOOK 规则）").
			Sensitive().
			Optional().
			Nillable(),
		field.Enum("webhook_sign_style").
			Comment("Webhook 出站风格（签名位置/算法与应答判据，仅 WEBHOOK 规则）").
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

		// 短信模板 ID 跟着规则走：渠道行只留服务商账号/签名，模板按规则选。
		field.String("sms_template_code").
			Comment("短信模板 ID（服务商侧审核通过的模板，仅 SMS 规则；覆盖渠道行同名值）").
			Optional().
			Nillable(),

		// 订阅者（受众）三列：按渠道各占一列（原订阅实体的受众语义平移）。
		field.JSON("user_ids", []int64{}).
			Comment("站内信收件用户ID列表（仅 INTERNAL 渠道；逐人一条台账）").
			Optional(),

		field.JSON("emails", []string{}).
			Comment("收件邮箱列表（仅 EMAIL 渠道；逐地址一条台账）").
			Optional(),

		field.JSON("phones", []string{}).
			Comment("收件手机号列表（仅 SMS 规则；逐号码一条台账）").
			Optional(),
	}
}

// Mixin of the NotificationRule.
func (NotificationRule) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.IsEnabled{},
		mixin.Remark{},
	}
}

// Indexes of the NotificationRule.
func (NotificationRule) Indexes() []ent.Index {
	return []ent.Index{
		// 同一事件允许多条规则（多渠道扇出）；旧唯一索引
		// uidx_sys_notification_rule_event_type 由迁移钩子摘除（ent 只加不删）。
		index.Fields("tenant_id", "event_type").
			StorageKey("idx_sys_notification_rule_tenant_event"),
	}
}
