package models

import (
	"time"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiConversation 对应表 sys_ai_conversations - AI 对话会话
// 归属用户，聚合消息。
type AiConversation struct {
	mixin.AutoIncrementID64

	Title         *string    `gorm:"column:title;type:varchar(255);comment:会话标题"`
	ProviderId    *int64     `gorm:"column:provider_id;type:int unsigned;comment:会话使用的提供商ID（0=未指定）"`
	UserId        *int64     `gorm:"column:user_id;type:int unsigned;comment:归属用户ID"`
	LastMessageAt *time.Time `gorm:"column:last_message_at;type:datetime;comment:最近一条消息时间"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (AiConversation) TableName() string {
	return "sys_ai_conversations"
}
