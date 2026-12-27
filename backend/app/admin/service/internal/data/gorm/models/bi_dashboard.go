package models

import (
	"gorm.io/datatypes"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// BiDashboard 对应表 bi_dashboards - BI 仪表盘表
// payload 存设计器 schema JSON 原文，服务端不解析只透传；chart_count/theme_key 冗余成列
// 供列表页直显；version 为乐观锁（更新需回传读到的版本，成功后 +1）。
type BiDashboard struct {
	mixin.AutoIncrementID64

	// ent 侧唯一索引是 (code, tenant_id)；tenant_id 列在 mixin.TenantID64 内无法在此打
	// 复合索引标签，与 task.go 同款偏差：gorm 侧退化为 code 单列唯一。
	Name       *string         `gorm:"column:name;type:varchar(255);comment:名称（展示用）"`
	Code       *string         `gorm:"column:code;type:varchar(255);comment:编码，租户内唯一，业务侧按编码取仪表盘;uniqueIndex:uidx_bi_dashboards_code"`
	Kind       *string         `gorm:"column:kind;type:varchar(128);comment:种类（DASHBOARD=仪表盘 SCREEN=大屏 TEMPLATE=可复用模板）;index:idx_bi_dashboards_kind"`
	Remark     *string         `gorm:"column:remark;type:varchar(255);comment:备注"`
	Payload    *datatypes.JSON `gorm:"column:payload;type:json;comment:仪表盘 JSON（数据集 + 图表布局 + 主题；服务端不解析只透传）"`
	ChartCount *uint32         `gorm:"column:chart_count;type:int unsigned;default:0;comment:图表数量冗余列（来自 payload.charts）"`
	ThemeKey   *string         `gorm:"column:theme_key;type:varchar(255);comment:主题预设冗余列（来自 payload.theme.key）"`
	Thumbnail  *string         `gorm:"column:thumbnail;type:varchar(255);comment:缩略图 URL（设计器导出 PNG 后上传）"`
	IsBuiltIn  *bool           `gorm:"column:is_built_in;type:tinyint(1);default:0;comment:是否系统内置（内置禁删，可复制派生）"`
	IsPublic   *bool           `gorm:"column:is_public;type:tinyint(1);default:0;comment:是否租户内共享（false 仅创建者可见）"`
	Version    *uint32         `gorm:"column:version;type:int unsigned;default:1;comment:版本号（乐观锁）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.IsEnabled
	mixin.SortOrder
	mixin.TenantID64
}

// TableName 指定表名
func (BiDashboard) TableName() string {
	return "bi_dashboards"
}
