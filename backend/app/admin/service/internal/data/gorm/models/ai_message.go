package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiMessage 对应表 sys_ai_messages - AI 对话消息
// USER/ASSISTANT/SYSTEM 三种角色，ASSISTANT 行带 token 用量快照。
type AiMessage struct {
	mixin.AutoIncrementID64

	Role             *string `gorm:"column:role;type:varchar(128);comment:消息角色"`
	Content          *string `gorm:"column:content;type:text;comment:消息正文（Markdown）"`
	ModelName        *string `gorm:"column:model_name;type:varchar(255);comment:模型名称快照"`
	PromptTokens     *uint32 `gorm:"column:prompt_tokens;type:int unsigned;comment:输入 token 数"`
	CompletionTokens *uint32 `gorm:"column:completion_tokens;type:int unsigned;comment:输出 token 数"`
	DurationMs       *uint32 `gorm:"column:duration_ms;type:int unsigned;comment:生成耗时（毫秒）"`
	ErrorMessage     *string `gorm:"column:error_message;type:text;comment:生成失败原因"`
	UserId           *int64  `gorm:"column:user_id;type:int unsigned;comment:归属用户ID"`
	ConversationId   *int64  `gorm:"column:conversation_id;type:int unsigned;comment:所属会话ID（edge 外键）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (AiMessage) TableName() string {
	return "sys_ai_messages"
}
