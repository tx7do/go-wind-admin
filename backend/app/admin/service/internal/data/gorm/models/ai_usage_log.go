package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiUsageLog 对应表 sys_ai_usage_logs - AI 调用用量流水
// 每次成功的模型调用一行，配额按 total_tokens 聚合。只增不改不删（留档对账），
// 无 operator/软删除字段。
type AiUsageLog struct {
	mixin.AutoIncrementID64

	ProviderId       *int64  `gorm:"column:provider_id;type:int unsigned;comment:提供商ID"`
	ConversationId   *int64  `gorm:"column:conversation_id;type:int unsigned;comment:会话ID（0=非对话调用）"`
	UserId           *int64  `gorm:"column:user_id;type:int unsigned;comment:发起用户ID"`
	ModelName        *string `gorm:"column:model_name;type:varchar(255);comment:模型名称"`
	PromptTokens     *uint32 `gorm:"column:prompt_tokens;type:int unsigned;comment:输入 token 数"`
	CompletionTokens *uint32 `gorm:"column:completion_tokens;type:int unsigned;comment:输出 token 数"`
	TotalTokens      *uint32 `gorm:"column:total_tokens;type:int unsigned;comment:总 token 数"`
	DurationMs       *uint32 `gorm:"column:duration_ms;type:int unsigned;comment:调用耗时（毫秒）"`

	mixin.CreatedAt
	mixin.TenantID64
}

// TableName 指定表名
func (AiUsageLog) TableName() string {
	return "sys_ai_usage_logs"
}
