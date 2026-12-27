package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// PrintTemplate 对应表 print_templates - 单据打印模板表
// payload 存设计器（go-wind-print 内核）的 TemplateData JSON（毫米布局，含 schemaVersion），
// 服务端不解析只透传；paper_size/orientation 冗余成列供列表页直显。
type PrintTemplate struct {
	mixin.AutoIncrementID64

	// ent 侧唯一索引是 (code, tenant_id)；tenant_id 列在 mixin.TenantID64 内无法在此打
	// 复合索引标签，与 task.go 同款偏差：gorm 侧退化为 code 单列唯一（同 task.go 口径）。
	Name        *string `gorm:"column:name;type:varchar(255);comment:模板名称（展示用）"`
	Code        *string `gorm:"column:code;type:varchar(255);comment:模板编码，租户内唯一，业务侧按编码取模板;uniqueIndex:uidx_print_templates_code"`
	ResourceKey *string `gorm:"column:resource_key;type:varchar(255);comment:绑定资源标识;index:idx_print_templates_resource_key"`
	Payload     *string `gorm:"column:payload;type:text;comment:模板 JSON（go-wind-print TemplateData：毫米布局 + schemaVersion，服务端不解析只透传）"`
	IsBuiltIn   *bool   `gorm:"column:is_built_in;type:tinyint(1);default:0;comment:是否系统内置模板（内置禁删，可复制派生）"`
	PaperSize   *string `gorm:"column:paper_size;type:varchar(255);comment:纸张尺寸冗余列（A4/A5/80mm 等）"`
	Orientation *string `gorm:"column:orientation;type:varchar(255);comment:纸张方向冗余列（portrait/landscape）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.IsEnabled
	mixin.SortOrder
	mixin.TenantID64
}

// TableName 指定表名
func (PrintTemplate) TableName() string {
	return "print_templates"
}
