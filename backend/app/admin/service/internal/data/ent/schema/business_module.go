package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// BusinessModule holds the schema definition for the BusinessModule entity.
// The business module registry: the built-in enum modules and any custom
// business module (seeded by a business module or administered) register here.
// Plan whitelists and module classification compare code strings; the enum
// fields on Menu/Api/PlanModule coexist with code fields for compatibility.
type BusinessModule struct {
	ent.Schema
}

func (BusinessModule) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_business_modules",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("业务模块注册表"),
	}
}

// Fields of the BusinessModule.
func (BusinessModule) Fields() []ent.Field {
	return []ent.Field{
		field.String("code").
			Comment("模块编码（内置模块枚举名或自定义业务模块 code）").
			NotEmpty().
			Optional().
			Nillable(),

		field.String("name").
			Comment("模块展示名").
			Optional().
			Nillable(),
	}
}

// Mixin of the BusinessModule.
func (BusinessModule) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.SwitchStatus{},
		mixin.SortOrder{},
		mixin.Remark{},
	}
}

// Indexes of the BusinessModule.
func (BusinessModule) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("code").
			Unique().
			StorageKey("uix_sys_business_modules_code"),

		index.Fields("sort_order").
			StorageKey("idx_sys_business_modules_sort_order"),
	}
}
