package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// WorkflowTask holds the schema definition for the WorkflowTask entity.
type WorkflowTask struct {
	ent.Schema
}

func (WorkflowTask) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "workflow_tasks",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("工作流任务表"),
	}
}

// Fields of the WorkflowTask.
func (WorkflowTask) Fields() []ent.Field {
	return []ent.Field{
		field.String("node_id").
			Comment("图节点ID").
			Optional().
			Nillable(),

		field.Int64("assignee_user_id").
			Comment("指派审批人ID").
			Optional().
			Nillable(),

		field.Time("reminded_at").
			Comment("最近一次超时催办时间；非空表示已催办过，避免重复催办").
			Optional().
			Nillable(),

		field.Time("escalated_at").
			Comment("超时自动升级时间；非空表示已升级过，避免沿组织树连环上转").
			Optional().
			Nillable(),

		field.Enum("task_status").
			Comment("任务状态").
			NamedValues(
				"Pending", "PENDING",
				"Approved", "APPROVED",
				"Rejected", "REJECTED",
				"Cancelled", "CANCELLED",
			).
			Default("PENDING").
			Optional().
			Nillable(),

		field.Int64("token_id").
			Comment("执行令牌ID（go-wind-flow TokenID，会签/或签兄弟任务分组）").
			Optional().
			Nillable(),

		field.String("task_name").
			Comment("节点名称（go-wind-flow Task.Name）").
			Optional().
			Nillable(),

		field.String("outcome").
			Comment("办结结果（APPROVE/REJECT）").
			Optional().
			Nillable(),

		field.String("comment").
			Comment("办结意见").
			Optional().
			Nillable(),

		field.Time("due_at").
			Comment("到期时刻（节点定时器，go-wind-flow Timer）").
			Optional().
			Nillable(),

		field.Time("ended_at").
			Comment("办结时间").
			Optional().
			Nillable(),

		field.String("candidate_groups").
			Comment("候选组（JSON 字符串数组，待认领任务）").
			Optional().
			Nillable(),
	}
}

// Mixin of the WorkflowTask.
func (WorkflowTask) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.TenantID[int64]{},
	}
}

// Edges of the WorkflowTask.
func (WorkflowTask) Edges() []ent.Edge {
	return []ent.Edge{
		// 反向：任务→实例。外鍵列名（instance_id）與 Required 約束在正向
		// edge.To（WorkflowInstance.Edges）側宣告，此處僅宣告 Ref + Unique。
		edge.From("instance", WorkflowInstance.Type).
			Ref("tasks").
			Unique(),
	}
}

func (WorkflowTask) Indexes() []ent.Index {
	return []ent.Index{
		// 租户筛选
		index.Fields("tenant_id").
			StorageKey("idx_workflow_task_tenant"),

		// 按租户 + 指派审批人 + 任务状态，用于“待办”列表
		index.Fields("tenant_id", "assignee_user_id", "task_status").
			StorageKey("idx_workflow_task_tenant_assignee_status"),

		// 按令牌查同组任务（会签/或签收敛判定）
		index.Fields("token_id").
			StorageKey("idx_workflow_task_token"),

		// 到期任务扫描（go-wind-flow CheckDueTasks）
		index.Fields("task_status", "due_at").
			StorageKey("idx_workflow_task_status_due"),
	}
}
