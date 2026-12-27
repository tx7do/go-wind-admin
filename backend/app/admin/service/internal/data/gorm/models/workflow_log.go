package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// WorkflowLog 对应表 workflow_logs - 工作流审批日志表（append-only）
type WorkflowLog struct {
	mixin.AutoIncrementID64

	InstanceId *int64  `gorm:"column:instance_id;type:int unsigned;comment:所属流程实例ID（edge 外键）"`
	NodeId     *string `gorm:"column:node_id;type:varchar(255);comment:图节点ID"`
	LogAction  *string `gorm:"column:log_action;type:varchar(128);comment:日志动作"`
	Comment    *string `gorm:"column:comment;type:varchar(255);comment:审批意见"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (WorkflowLog) TableName() string {
	return "workflow_logs"
}
