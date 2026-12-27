package models

import (
	"github.com/tx7do/go-crud/gorm/mixin"
)

// NotificationTemplate 对应表 notification_templates - 通知模板表
// 可复用的标题/正文占位模板，平台全局（不挂租户），code 是 SendDirect 与测试渲染的引用锚。
type NotificationTemplate struct {
	mixin.AutoIncrementID64

	Name            *string `gorm:"column:name;type:varchar(255);comment:模板名称"`
	Code            *string `gorm:"column:code;type:varchar(255);comment:模板编码（全局唯一，发送方以 template_code 引用）;uniqueIndex:uk_notification_tpl_code"`
	TitleTemplate   *string `gorm:"column:title_template;type:varchar(255);comment:标题模板，支持 {{var}} 占位符"`
	ContentTemplate *string `gorm:"column:content_template;type:text;comment:正文模板，支持 {{var}} 占位符"`

	mixin.TimeAt
	mixin.OperatorID64
	mixin.IsEnabled
	mixin.Remark
}

// TableName 指定表名
func (NotificationTemplate) TableName() string {
	return "notification_templates"
}
