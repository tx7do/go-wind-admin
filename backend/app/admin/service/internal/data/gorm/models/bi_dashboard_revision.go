package models

import (
	"gorm.io/datatypes"

	"github.com/tx7do/go-crud/gorm/mixin"
)

// BiDashboardRevision 对应表 sys_bi_dashboard_revisions - BI 仪表盘版本快照表
// 每次成功保存把保存前的 payload/name/version 留一行快照，恢复 = 把快照写回主表。
// 只增不改不删，主表删除时级联清理。
type BiDashboardRevision struct {
	mixin.AutoIncrementID64

	DashboardId *int64          `gorm:"column:dashboard_id;type:int unsigned;comment:所属仪表盘 ID;uniqueIndex:uidx_bi_revisions_dash_version,priority:1"`
	Version     *uint32         `gorm:"column:version;type:int unsigned;default:0;comment:快照对应的仪表盘版本号（保存前的旧版本）;uniqueIndex:uidx_bi_revisions_dash_version,priority:2"`
	Name        *string         `gorm:"column:name;type:varchar(255);comment:保存前的名称快照（恢复时一并写回）"`
	Payload     *datatypes.JSON `gorm:"column:payload;type:json;comment:保存前的仪表盘 JSON 快照"`
	Source      *string         `gorm:"column:source;type:varchar(128);comment:快照来源（SAVE=常规保存触发 RESTORE=恢复前留底）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (BiDashboardRevision) TableName() string {
	return "sys_bi_dashboard_revisions"
}
