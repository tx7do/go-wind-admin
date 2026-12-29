package models

import "github.com/tx7do/go-crud/gorm/mixin"

// Api 对应表 sys_apis
type Api struct {
	mixin.AutoIncrementID64

	Description       *string `gorm:"column:description;type:varchar(255);comment:描述"`
	Module            *string `gorm:"column:module;type:varchar(128);comment:所属业务模块"`
	ModuleDescription *string `gorm:"column:module_description;type:varchar(255);comment:业务模块描述"`
	Operation         *string `gorm:"column:operation;type:varchar(128);comment:接口操作名"`
	Path              *string `gorm:"column:path;type:varchar(255);comment:接口路径;uniqueIndex:uix_sys_api_res_path_method,priority:1"`
	Method            *string `gorm:"column:method;type:varchar(16);comment:请求方法;uniqueIndex:uix_sys_api_res_path_method,priority:2"`
	Scope             *string `gorm:"column:scope;type:varchar(32);default:ADMIN;comment:作用域"`
	BusinessModule     *string `gorm:"column:business_module;type:varchar(128);comment:业务模块"`
	BusinessModuleCode *string `gorm:"column:business_module_code;type:varchar(128);comment:所属业务功能模块编码（字符串；与内置枚举 business_module 并存，自定义业务模块用此字段）"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.SwitchStatus
}

// TableName 指定表名
func (Api) TableName() string {
	return "sys_apis"
}
