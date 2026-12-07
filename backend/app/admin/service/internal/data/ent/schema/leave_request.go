package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// LeaveRequest 工作流示例业务单据（M4）：请假申请。
//
// 它的存在只有一个目的——演示业务模块与工作流引擎的完整接线：
// 业务 service 创建本表一行（PENDING）→ 服务端 SubmitApply(businessType="leave",
// businessId=行ID) → 审批终结经 WorkflowEventRegistry 回调回写 status。
// 语义以 trade 仓 oa_leave_application 为参照做了减法：不做请假类型/余额/考勤
// 工作日折算，days 由服务端按日历日计算。接法见 service/leave_request_service.go。
type LeaveRequest struct {
	ent.Schema
}

func (LeaveRequest) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_leave_requests",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("工作流示例业务：请假申请单（M4 demo）"),
	}
}

// Fields of the LeaveRequest.
func (LeaveRequest) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("leave_type").
			Comment("请假类型（demo 不做类型子表）").
			NamedValues(
				"Personal", "PERSONAL",
				"Annual", "ANNUAL",
				"Sick", "SICK",
				"Compensatory", "COMPENSATORY",
			).
			Optional().
			Nillable(),

		field.Time("start_date").
			Comment("开始日期（含）"),

		field.Time("end_date").
			Comment("结束日期（含）"),

		field.Float("days").
			Comment("请假天数（服务端按日历日含首尾计算）").
			Default(0),

		field.String("reason").
			Comment("请假事由").
			MaxLen(512).
			Default(""),

		field.Enum("status").
			Comment("单据状态（审批终结由 WorkflowEventRegistry 回调回写）").
			NamedValues(
				"Pending", "PENDING",
				"Approved", "APPROVED",
				"Rejected", "REJECTED",
				"Withdrawn", "WITHDRAWN",
			).
			Default("PENDING").
			Nillable(),

		field.Int64("instance_id").
			Comment("关联工作流实例ID（SubmitApply 成功后回填）").
			Optional().
			Nillable(),
	}
}

// Mixin of the LeaveRequest.
func (LeaveRequest) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.Remark{},
		mixin.TenantID[int64]{},
	}
}

// Indexes of the LeaveRequest.
func (LeaveRequest) Indexes() []ent.Index {
	return []ent.Index{
		// 审批进度反查：实例 ID → 单据（列表页展示审批状态、回调防伪造校验都走它）
		index.Fields("tenant_id", "instance_id").
			StorageKey("idx_sys_leave_requests_tenant_instance"),

		// 我的申请 + 状态筛选（租户内高频查询）
		index.Fields("tenant_id", "status").
			StorageKey("idx_sys_leave_requests_tenant_status"),
		index.Fields("tenant_id", "created_by").
			StorageKey("idx_sys_leave_requests_tenant_creator"),

		index.Fields("tenant_id").
			StorageKey("idx_sys_leave_requests_tenant_id"),
		index.Fields("status").
			StorageKey("idx_sys_leave_requests_status"),
		index.Fields("created_at").
			StorageKey("idx_sys_leave_requests_created_at"),
	}
}

// Policy 租户写隔离冗余防线：库层 TenantPrivacy（随 TenantID mixin）为主，
// 本守卫为独立第二道（同 access_key 口径）。demo 表不接数据范围 V1
// （无 org_unit_id 列，不满足 DataScopeQueryPolicy 前置条件）。
func (LeaveRequest) Policy() ent.Policy {
	return &TenantMutationGuardPolicy{}
}
