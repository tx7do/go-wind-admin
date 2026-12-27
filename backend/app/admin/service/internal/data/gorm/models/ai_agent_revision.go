package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiAgentRevision 对应表 sys_ai_agent_revisions - AI Agent 应用版本快照表
// 每次成功更新把更新前的 graph 留一行快照（SAVE），恢复 = 把快照写回主表。
// 只增不改不删，主表删除时级联清理。
type AiAgentRevision struct {
	mixin.AutoIncrementID64

	AppId  *int64  `gorm:"column:app_id;type:int unsigned;comment:所属应用 ID"`
	Graph  *string `gorm:"column:graph;type:text;comment:更新前的图 DSL 快照"`
	Source *string `gorm:"column:source;type:varchar(128);comment:快照来源（SAVE=常规更新触发 RESTORE=恢复前留底）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (AiAgentRevision) TableName() string {
	return "sys_ai_agent_revisions"
}
