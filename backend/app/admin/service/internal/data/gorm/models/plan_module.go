package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// PlanModule 对应表 sys_plan_modules
type PlanModule struct {
	mixin.AutoIncrementID64

	Module     *string `gorm:"column:module;type:varchar(128);comment:模块"`
	ModuleCode *string `gorm:"column:module_code;type:varchar(128);comment:功能模块编码（字符串；与内置枚举 module 并存，自定义业务模块用此字段）"`

	mixin.TimeAt
	mixin.OperatorID64
}

// TableName 指定表名
func (PlanModule) TableName() string {
	return "sys_plan_modules"
}
