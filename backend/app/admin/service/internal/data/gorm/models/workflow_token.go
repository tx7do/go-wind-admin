package models

import (
	"time"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// WorkflowToken 对应表 workflow_tokens - 工作流令牌表（go-wind-flow Token 状态机持久化）
// 引擎内部数据，不面向客户端——故不带租户/操作人 mixin（由 instance_id 关联到租户）。
type WorkflowToken struct {
	mixin.AutoIncrementID64

	InstanceId      *int64     `gorm:"column:instance_id;type:int unsigned;comment:所属流程实例ID（edge 外键）"`
	NodeId          *string    `gorm:"column:node_id;type:varchar(255);comment:令牌当前所在节点ID"`
	TokenStatus     *string    `gorm:"column:token_status;type:varchar(128);comment:令牌状态"`
	ParentId        *int64     `gorm:"column:parent_id;type:int unsigned;comment:fork 产生的子令牌指向分叉源令牌"`
	ChildInstanceId *int64     `gorm:"column:child_instance_id;type:int unsigned;comment:阻塞于子流程节点时记录的子流程实例ID"`
	DueAt           *time.Time `gorm:"column:due_at;type:datetime;comment:阻塞于定时器节点时的到期时刻"`
	Locals          *string    `gorm:"column:locals;type:text;comment:令牌级局部变量（JSON 文本，并行分支隔离）"`

	mixin.TimeAt
}

// TableName 指定表名
func (WorkflowToken) TableName() string {
	return "workflow_tokens"
}
