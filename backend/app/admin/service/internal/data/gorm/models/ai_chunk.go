package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// AiChunk 对应表 sys_ai_chunks - AI 知识库切片
// embedding 向量列不进本模型——ent 对 pgvector 自定义列类型支持受限，ent schema
// 也没有该列；它由启动期手写 SQL 补建（EnsureVectorColumnDim 定维 vector(1536)），
// 读写走原生 SQL，AutoMigrate 不负责它。
type AiChunk struct {
	mixin.AutoIncrementID64

	DocId      *int64  `gorm:"column:doc_id;type:int unsigned;comment:所属文档ID（edge 外键）"`
	Content    *string `gorm:"column:content;type:text;comment:切片文本"`
	ChunkIndex *uint32 `gorm:"column:chunk_index;type:int unsigned;comment:切片序号"`

	mixin.CreatedAt
	mixin.TenantID64
}

// TableName 指定表名
func (AiChunk) TableName() string {
	return "sys_ai_chunks"
}
