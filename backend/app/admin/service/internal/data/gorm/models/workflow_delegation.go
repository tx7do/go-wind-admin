package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// WorkflowDelegation 对应表 workflow_delegations - 工作流审批委托表
// 审批人指定代理人，待办自动转发。
type WorkflowDelegation struct {
	mixin.AutoIncrementID64

	DelegatorUserId *int64 `gorm:"column:delegator_user_id;type:int unsigned;comment:委托人用户ID（原审批人）"`
	DelegateUserId  *int64 `gorm:"column:delegate_user_id;type:int unsigned;comment:被委托人用户ID（代理人）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (WorkflowDelegation) TableName() string {
	return "workflow_delegations"
}
