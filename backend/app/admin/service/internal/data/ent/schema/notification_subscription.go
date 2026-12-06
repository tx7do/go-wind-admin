package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// NotificationSubscription holds the schema definition for the NotificationSubscription entity.
//
// 通知订阅：租户（tenant_id=0 为平台自身）对某业务事件的补充投递名单——事件发生时除
// 生产方默认投递外，逐订阅行、逐收件人再投一份；无订阅行 = 行为与没有本表时完全一致
// （fail-open）。与路由规则表互补：规则（平台级）答"事件走哪个渠道"，订阅（租户级）
// 答"这个事件额外通知谁"。设计见 docs/notification_domain_design.md「订阅」一节。
//
// 受众三档按渠道各占一列（同一行只允许一种真相源，同 sys_notification_channels 的
// 按渠道加列决策）：INTERNAL→user_ids、EMAIL→emails、WEBHOOK→channel_id（投递地址
// 派发时从渠道行现读 webhook_url，不存快照）。事件白名单（MONITOR_ALERT +
// INTERNAL_MESSAGE 平台级广播，后者仅 EMAIL/WEBHOOK 渠道）由服务层校验；
// event_type 枚举列预置全量值，白名单扩值零迁移。
//
// 不设 DB 唯一约束：同一事件允许多行（站内信+钉钉群并存是常态），重复行=重复通知，
// 列表页可见即可——Postgres 的 NULL 不参与唯一比较，复合唯一索引护不住 channel_id
// 空的行，干脆不设（同 notification_preferences 口径）。
type NotificationSubscription struct {
	ent.Schema
}

func (NotificationSubscription) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "notification_subscriptions",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("通知订阅表（租户级事件收件人补充名单）"),
	}
}

// Fields of the NotificationSubscription.
func (NotificationSubscription) Fields() []ent.Field {
	return []ent.Field{
		// 枚举列一律 Optional().Nillable()：copier 的枚举转换是"指针↔指针对"，
		// 值型枚举列配可选指针 DTO 字段会失配并把 DTO 落成零值枚举（同 sys_notification_rules）。
		field.Enum("event_type").
			Comment("订阅的业务事件类型（服务层白名单校验：MONITOR_ALERT / INTERNAL_MESSAGE）").
			NamedValues(
				"PasswordResetCode", "PASSWORD_RESET_CODE",
				"ContactBindCode", "CONTACT_BIND_CODE",
				"ChannelTestEmail", "CHANNEL_TEST_EMAIL",
				"InternalMessage", "INTERNAL_MESSAGE",
				// 监控告警：与 proto 的 EventType 枚举逐字同名（EnumTypeConverter 按名字配对）
				"MonitorAlert", "MONITOR_ALERT",
				"ChannelTestSms", "CHANNEL_TEST_SMS",
				"PhoneBindCode", "PHONE_BIND_CODE",
				"ChannelTestExt", "CHANNEL_TEST_EXT",
				// 租户级事件（随水位扫描每日检查，定向扇出只发该租户自己的名单）
				"PlanExpiring", "PLAN_EXPIRING",
				"QuotaExceeded", "QUOTA_EXCEEDED",
			).
			Optional().
			Nillable(),

		// 渠道收窄三值（镜像 monitor_alert_rules 的显式渠道口径）：订阅行自带渠道 =
		// 完整决定，扇出时显式传 Channel、不查路由表（同"请求点名渠道放行"语义）。
		field.Enum("channel").
			Comment("本行投递渠道（INTERNAL/EMAIL/WEBHOOK）").
			NamedValues(
				"Internal", "INTERNAL",
				"Email", "EMAIL",
				"Webhook", "WEBHOOK",
			).
			Optional().
			Nillable(),

		field.JSON("user_ids", []int64{}).
			Comment("站内信收件用户ID列表（仅 INTERNAL 渠道；逐人一条台账）").
			Optional(),

		field.JSON("emails", []string{}).
			Comment("收件邮箱列表（仅 EMAIL 渠道；逐地址一条台账）").
			Optional(),

		field.Int64("channel_id").
			Comment("WEBHOOK 渠道配置ID（仅 WEBHOOK 渠道；派发时现读其 webhook_url）").
			Optional().
			Nillable(),
	}
}

// Mixin of the NotificationSubscription.
func (NotificationSubscription) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.IsEnabled{},
		mixin.Remark{},
		mixin.TenantID[int64]{},
	}
}

// Policy 租户写隔离冗余防线：与本仓其余带租户列表一致（库层 TenantPrivacy 为主，
// 本守卫为独立第二道，见 schema/tenant_mutation_guard.go 与 docs/tenant_isolation.md）。
func (NotificationSubscription) Policy() ent.Policy {
	return &TenantMutationGuardPolicy{}
}

// Indexes of the NotificationSubscription.
func (NotificationSubscription) Indexes() []ent.Index {
	return []ent.Index{
		// 扇出查询：SystemContext 下按事件取全租户启用行
		index.Fields("event_type", "is_enabled").StorageKey("idx_notification_subscription_event_enabled"),
		index.Fields("tenant_id", "event_type").StorageKey("idx_notification_subscription_tenant_event"),
	}
}
