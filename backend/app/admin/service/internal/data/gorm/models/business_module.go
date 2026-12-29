package models

import "github.com/tx7do/go-crud/gorm/mixin"

// BusinessModule 对应表 sys_business_modules
type BusinessModule struct {
	mixin.AutoIncrementID64

	Code *string `gorm:"column:code;type:varchar(128);comment:模块编码（内置模块枚举名或自定义业务模块 code）"`
	Name *string `gorm:"column:name;type:varchar(255);comment:模块展示名"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.SwitchStatus
	mixin.SortOrder
	mixin.Remark
}

// TableName 指定表名
func (BusinessModule) TableName() string {
	return "sys_business_modules"
}
