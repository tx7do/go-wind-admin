package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiAgentApp 对应表 sys_ai_agent_apps - AI Agent 编排应用
// 可视化画布定义的图（DSL 存 graph 列）。
type AiAgentApp struct {
	mixin.AutoIncrementID64

	Name        *string `gorm:"column:name;type:varchar(255);comment:应用名称（租户内唯一）"`
	Description *string `gorm:"column:description;type:varchar(255);comment:应用描述"`
	Graph       *string `gorm:"column:graph;type:text;comment:图 DSL（JSON：nodes/edges，五种节点）"`
	Enabled     *bool   `gorm:"column:enabled;type:tinyint(1);default:1;comment:是否启用（停用的应用拒绝运行）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (AiAgentApp) TableName() string {
	return "sys_ai_agent_apps"
}
