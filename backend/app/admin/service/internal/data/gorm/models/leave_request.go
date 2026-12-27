package models

import (
	"time"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// LeaveRequest 对应表 sys_leave_requests - 工作流示例业务：请假申请单（M4 demo）
// 业务 service 创建本表一行（PENDING）→ SubmitApply(businessType="leave") →
// 审批终结经 WorkflowEventRegistry 回调回写 status。
type LeaveRequest struct {
	mixin.AutoIncrementID64

	LeaveType  *string    `gorm:"column:leave_type;type:varchar(128);comment:请假类型"`
	StartDate  *time.Time `gorm:"column:start_date;type:datetime;comment:开始日期（含）"`
	EndDate    *time.Time `gorm:"column:end_date;type:datetime;comment:结束日期（含）"`
	Days       *float64   `gorm:"column:days;type:double;default:0;comment:请假天数（服务端按日历日含首尾计算）"`
	Reason     *string    `gorm:"column:reason;type:varchar(512);default:'';comment:请假事由"`
	Status     *string    `gorm:"column:status;type:varchar(128);comment:单据状态（审批终结由 WorkflowEventRegistry 回调回写）;index:idx_sys_leave_requests_status"`
	InstanceId *int64     `gorm:"column:instance_id;type:int unsigned;comment:关联工作流实例ID（SubmitApply 成功后回填）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.Remark
	mixin.TenantID64
}

// TableName 指定表名
func (LeaveRequest) TableName() string {
	return "sys_leave_requests"
}
