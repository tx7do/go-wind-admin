package data

import (
	"context"
	"strings"

	"github.com/tx7do/go-utils/trans"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/businessmodule"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	"go-wind-admin/pkg/constants"
)

// ListBusinessModules 查询业务模块注册表（sys_business_modules），按 sort_order、
// id 升序返回。调用方为套餐白名单下拉的数据源 RPC。
func (r *PlanModuleRepo) ListBusinessModules(ctx context.Context) ([]*identityV1.BusinessModule, error) {
	rows, err := r.entClient.Client().BusinessModule.Query().
		Order(ent.Asc(businessmodule.FieldSortOrder), ent.Asc(businessmodule.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query business module list failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("query business module list failed")
	}

	items := make([]*identityV1.BusinessModule, 0, len(rows))
	for _, row := range rows {
		item := &identityV1.BusinessModule{
			Code: row.Code,
			Name: row.Name,
		}
		if row.Status != nil {
			item.Status = trans.Ptr(string(*row.Status))
		}
		if row.SortOrder != nil {
			item.Sort = trans.Ptr(int32(*row.SortOrder))
		}
		items = append(items, item)
	}
	return items, nil
}

// SeedDefaultBusinessModules 内置业务模块注册表种子：按 code 补齐缺失行
// （fill-missing，管理员对既有行的改名/停用不会被覆盖）；自定义业务模块的
// seed 复用同一张表登记即可。
func (r *PlanModuleRepo) SeedDefaultBusinessModules(ctx context.Context) error {
	for _, m := range constants.DefaultBusinessModules {
		code := strings.TrimSpace(m.GetCode())
		if code == "" {
			continue
		}
		exist, err := r.entClient.Client().BusinessModule.Query().
			Where(businessmodule.CodeEQ(code)).
			Exist(ctx)
		if err != nil {
			return err
		}
		if exist {
			continue
		}
		builder := r.entClient.Client().BusinessModule.Create().
			SetCode(code).
			SetNillableName(m.Name)
		if m.Status != nil {
			builder.SetStatus(businessmodule.Status(*m.Status))
		}
		if m.Sort != nil {
			builder.SetSortOrder(uint32(*m.Sort))
		}
		if _, err = builder.Save(ctx); err != nil {
			return err
		}
	}
	return nil
}
