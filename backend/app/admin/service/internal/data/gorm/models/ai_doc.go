package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiDoc 对应表 sys_ai_docs - AI 知识库文档
// 一份纯文本，切片向量化后落入 AiChunk。
type AiDoc struct {
	mixin.AutoIncrementID64

	BaseId       *int64  `gorm:"column:base_id;type:int unsigned;comment:所属知识库ID（edge 外键）"`
	Name         *string `gorm:"column:name;type:varchar(255);comment:文档名称"`
	ChunkCount   *uint32 `gorm:"column:chunk_count;type:int unsigned;comment:切片数"`
	Status       *string `gorm:"column:status;type:varchar(255);comment:状态：READY/FAILED"`
	ErrorMessage *string `gorm:"column:error_message;type:text;comment:失败原因"`
	UserId       *int64  `gorm:"column:user_id;type:int unsigned;comment:上传人用户ID"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (AiDoc) TableName() string {
	return "sys_ai_docs"
}
