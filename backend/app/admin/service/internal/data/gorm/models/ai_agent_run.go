package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiAgentRun 对应表 sys_ai_agent_runs - AI Agent 运行记录
// 同步执行一次图 = 一行，trace 存逐节点执行轨迹（JSON），用量与 sys_ai_usage_logs 同源累计。
type AiAgentRun struct {
	mixin.AutoIncrementID64

	AppId            *int64  `gorm:"column:app_id;type:int unsigned;comment:应用ID"`
	Status           *string `gorm:"column:status;type:varchar(128);comment:运行状态"`
	Input            *string `gorm:"column:input;type:text;comment:运行入参 JSON（start 节点声明的变量）"`
	Output           *string `gorm:"column:output;type:text;comment:产出（到达的 end 节点渲染值）"`
	Error            *string `gorm:"column:error;type:text;comment:失败原因"`
	Trace            *string `gorm:"column:trace;type:text;comment:逐节点执行轨迹 JSON"`
	PromptTokens     *uint32 `gorm:"column:prompt_tokens;type:int unsigned;default:0;comment:输入 token 合计"`
	CompletionTokens *uint32 `gorm:"column:completion_tokens;type:int unsigned;default:0;comment:输出 token 合计"`
	TotalTokens      *uint32 `gorm:"column:total_tokens;type:int unsigned;default:0;comment:总 token 合计"`
	DurationMs       *uint32 `gorm:"column:duration_ms;type:int unsigned;default:0;comment:总耗时（毫秒）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (AiAgentRun) TableName() string {
	return "sys_ai_agent_runs"
}
