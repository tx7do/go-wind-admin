package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiKnowledgeBase 对应表 sys_ai_knowledge_bases - AI 知识库
// 聚合文档，检索注入对话上下文（RAG）。
type AiKnowledgeBase struct {
	mixin.AutoIncrementID64

	Name           *string `gorm:"column:name;type:varchar(255);comment:知识库名称"`
	Description    *string `gorm:"column:description;type:varchar(255);comment:描述"`
	ProviderId     *int64  `gorm:"column:provider_id;type:int unsigned;comment:向量化使用的模型提供商ID"`
	EmbeddingModel *string `gorm:"column:embedding_model;type:varchar(255);comment:embedding 模型名"`
	UserId         *int64  `gorm:"column:user_id;type:int unsigned;comment:创建人用户ID"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (AiKnowledgeBase) TableName() string {
	return "sys_ai_knowledge_bases"
}
