package models

import (
	"time"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// WorkflowTask 对应表 workflow_tasks - 工作流任务表
type WorkflowTask struct {
	mixin.AutoIncrementID64

	InstanceId      *int64     `gorm:"column:instance_id;type:int unsigned;comment:所属流程实例ID（edge 外键）"`
	NodeId          *string    `gorm:"column:node_id;type:varchar(255);comment:图节点ID"`
	AssigneeUserId  *int64     `gorm:"column:assignee_user_id;type:int unsigned;comment:指派审批人ID"`
	RemindedAt      *time.Time `gorm:"column:reminded_at;type:datetime;comment:最近一次超时催办时间；非空表示已催办过"`
	EscalatedAt     *time.Time `gorm:"column:escalated_at;type:datetime;comment:超时自动升级时间；非空表示已升级过"`
	TaskStatus      *string    `gorm:"column:task_status;type:varchar(128);comment:任务状态"`
	TokenId         *int64     `gorm:"column:token_id;type:int unsigned;comment:执行令牌ID（go-wind-flow TokenID，会签/或签兄弟任务分组）"`
	TaskName        *string    `gorm:"column:task_name;type:varchar(255);comment:节点名称（go-wind-flow Task.Name）"`
	Outcome         *string    `gorm:"column:outcome;type:varchar(255);comment:办结结果（APPROVE/REJECT）"`
	Comment         *string    `gorm:"column:comment;type:varchar(255);comment:办结意见"`
	DueAt           *time.Time `gorm:"column:due_at;type:datetime;comment:到期时刻（节点定时器）"`
	EndedAt         *time.Time `gorm:"column:ended_at;type:datetime;comment:办结时间"`
	CandidateGroups *string    `gorm:"column:candidate_groups;type:text;comment:候选组（JSON 字符串数组，待认领任务）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (WorkflowTask) TableName() string {
	return "workflow_tasks"
}
