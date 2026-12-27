package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// WorkflowDefinition 对应表 workflow_definitions - 工作流定义表
type WorkflowDefinition struct {
	mixin.AutoIncrementID64

	Code             *string `gorm:"column:code;type:varchar(255);comment:流程代码"`
	Version          *int32  `gorm:"column:version;type:int;comment:版本号"`
	NodeConfig       *string `gorm:"column:node_config;type:text;comment:节点配置（JSON 文本，go-wind-flow windjson 格式）"`
	FormSchema       *string `gorm:"column:form_schema;type:text;comment:表单 schema（JSON 文本）"`
	DefinitionStatus *string `gorm:"column:definition_status;type:varchar(128);comment:定义状态"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
	mixin.Remark
}

// TableName 指定表名
func (WorkflowDefinition) TableName() string {
	return "workflow_definitions"
}
