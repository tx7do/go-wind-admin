package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiProvider 对应表 sys_ai_providers - AI 模型提供商
// 一行 = 一个可调用的模型端点配置，"怎么调"在 service 层的客户端工厂。
type AiProvider struct {
	mixin.AutoIncrementID64

	Name           *string `gorm:"column:name;type:varchar(255);comment:提供商显示名称"`
	ModelType      *string `gorm:"column:model_type;type:varchar(128);comment:模型部署形态"`
	ModelName      *string `gorm:"column:model_name;type:varchar(255);comment:模型名称"`
	BaseUrl        *string `gorm:"column:base_url;type:varchar(255);comment:云端 OpenAI 兼容 API 地址"`
	Organization   *string `gorm:"column:organization;type:varchar(255);comment:OpenAI Organization"`
	ApiKey         *string `gorm:"column:api_key;type:varchar(255);comment:API Key（AES-GCM 加密落库，enc: 前缀）"`
	ApiKeyHint     *string `gorm:"column:api_key_hint;type:varchar(255);comment:API Key 脱敏提示（如 sk-***abcd）"`
	LocalHost      *string `gorm:"column:local_host;type:varchar(255);comment:本地模型主机"`
	LocalPort      *int32  `gorm:"column:local_port;type:int;comment:本地模型端口"`
	TimeoutSeconds *int32  `gorm:"column:timeout_seconds;type:int;comment:连接超时秒数"`
	SystemPrompt   *string `gorm:"column:system_prompt;type:text;comment:系统提示词"`
	IsDefault      *bool   `gorm:"column:is_default;type:tinyint(1);default:0;comment:是否默认提供商"`
	Remark         *string `gorm:"column:remark;type:varchar(255);comment:备注"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.IsEnabled
}

// TableName 指定表名
func (AiProvider) TableName() string {
	return "sys_ai_providers"
}
