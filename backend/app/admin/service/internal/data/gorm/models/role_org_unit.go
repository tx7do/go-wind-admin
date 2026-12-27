package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// RoleOrgUnit 对应表 sys_role_org_units - 角色与组织单元关联表
// 仅承载 Role.data_scope = SELECTED_UNITS 档位下的自定义授权单元集（对应若依 sys_role_dept）。
type RoleOrgUnit struct {
	mixin.AutoIncrementID64

	// ent 侧唯一索引是 (tenant_id, role_id, org_unit_id)；tenant_id 列在 mixin.TenantID64
	// 内无法在此打复合索引标签，与 task.go 同款偏差：gorm 侧退化为 (role_id, org_unit_id) 唯一。
	RoleId    *int64 `gorm:"column:role_id;type:int unsigned;comment:角色ID（关联sys_roles.id）;index:idx_rou_tenant_role;uniqueIndex:uix_rou_tenant_role_org_unit,priority:1"`
	OrgUnitId *int64 `gorm:"column:org_unit_id;type:int unsigned;comment:组织单元ID（关联org_units.id）;uniqueIndex:uix_rou_tenant_role_org_unit,priority:2"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.TenantID64
}

// TableName 指定表名
func (RoleOrgUnit) TableName() string {
	return "sys_role_org_units"
}
