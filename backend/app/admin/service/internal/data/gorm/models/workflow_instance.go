package models

import (
	"time"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// WorkflowInstance 对应表 workflow_instances - 工作流实例表
type WorkflowInstance struct {
	mixin.AutoIncrementID64

	DefinitionId      *int64     `gorm:"column:definition_id;type:int unsigned;comment:流程定义ID（edge 外键）"`
	InstanceStatus    *string    `gorm:"column:instance_status;type:varchar(128);comment:实例状态"`
	FormData          *string    `gorm:"column:form_data;type:text;comment:申请表单数据（JSON 文本）"`
	BusinessType      *string    `gorm:"column:business_type;type:varchar(255);comment:业务单据类型（审批终结时回调业务模块）"`
	BusinessId        *int64     `gorm:"column:business_id;type:int unsigned;comment:业务单据ID"`
	DefinitionKey     *string    `gorm:"column:definition_key;type:varchar(255);comment:流程定义代码（go-wind-flow DefinitionKey）"`
	DefinitionVersion *int32     `gorm:"column:definition_version;type:int;comment:流程定义版本（在途实例锁定）"`
	ParentInstanceId  *int64     `gorm:"column:parent_instance_id;type:int unsigned;comment:父流程实例ID（子流程场景）"`
	ParentTokenId     *int64     `gorm:"column:parent_token_id;type:int unsigned;comment:父流程令牌ID（子流程场景）"`
	EndedAt           *time.Time `gorm:"column:ended_at;type:datetime;comment:实例终结时间"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (WorkflowInstance) TableName() string {
	return "workflow_instances"
}
