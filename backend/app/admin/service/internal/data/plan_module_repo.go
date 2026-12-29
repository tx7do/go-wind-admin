package data

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/plan"
	"go-wind-admin/app/admin/service/internal/data/ent/planmodule"
	"go-wind-admin/app/admin/service/internal/data/ent/predicate"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
)

type PlanModuleRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper

	mapper     *mapper.CopierMapper[identityV1.PlanModule, ent.PlanModule]
	moduleConv *mapper.EnumTypeConverter[identityV1.Module, planmodule.Module]

	repository *entCrud.Repository[
		ent.PlanModuleQuery, ent.PlanModuleSelect,
		ent.PlanModuleCreate, ent.PlanModuleCreateBulk,
		ent.PlanModuleUpdate, ent.PlanModuleUpdateOne,
		ent.PlanModuleDelete,
		predicate.PlanModule,
		identityV1.PlanModule, ent.PlanModule,
	]
}

func NewPlanModuleRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
) *PlanModuleRepo {
	repo := &PlanModuleRepo{
		log:       ctx.NewLoggerHelper("plan-module/repo/admin-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[identityV1.PlanModule, ent.PlanModule](),
		moduleConv: mapper.NewEnumTypeConverter[identityV1.Module, planmodule.Module](
			identityV1.Module_name, identityV1.Module_value,
		),
	}

	repo.init()

	return repo
}

func (r *PlanModuleRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.PlanModuleQuery, ent.PlanModuleSelect,
		ent.PlanModuleCreate, ent.PlanModuleCreateBulk,
		ent.PlanModuleUpdate, ent.PlanModuleUpdateOne,
		ent.PlanModuleDelete,
		predicate.PlanModule,
		identityV1.PlanModule, ent.PlanModule,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.moduleConv.NewConverterPair())
}

func (r *PlanModuleRepo) Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().PlanModule.Query()
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query count failed: %s", err.Error())
		return 0, identityV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *PlanModuleRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListPlanModuleResponse, error) {
	if req == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().PlanModule.Query().WithPlan()

	whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
	if err != nil {
		r.log.Errorf(ctx, "parse list param error [%s]", err.Error())
		return nil, identityV1.ErrorBadRequest("invalid query parameter")
	}

	entities, err := builder.All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query plan module list failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("query plan module list failed")
	}

	dtos := make([]*identityV1.PlanModule, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		if entity.Edges.Plan != nil {
			dto.PlanId = &entity.Edges.Plan.ID
		}
		fillPlanModuleCode(dto, entity)
		dtos = append(dtos, dto)
	}

	count, err := r.Count(ctx, whereSelectors)
	if err != nil {
		return nil, err
	}

	return &identityV1.ListPlanModuleResponse{
		Total: int64(count),
		Items: dtos,
	}, nil
}

func (r *PlanModuleRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().PlanModule.Query().
		Where(planmodule.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query exist failed: %s", err.Error())
		return false, identityV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

func (r *PlanModuleRepo) Get(ctx context.Context, req *identityV1.GetPlanModuleRequest) (*identityV1.PlanModule, error) {
	if req == nil {
		return nil, identityV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().PlanModule.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *identityV1.GetPlanModuleRequest_Id:
		whereCond = append(whereCond, planmodule.IDEQ(req.GetId()))
	}
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}
	if viewMask := req.GetViewMask(); viewMask != nil && len(viewMask.GetPaths()) > 0 {
		builder.Select(viewMask.GetPaths()...)
	}

	entity, err := builder.Only(ctx)
	if err != nil {
		return nil, err
	}
	dto := r.mapper.ToDTO(entity)
	fillPlanModuleCode(dto, entity)
	return dto, nil
}

// fillPlanModuleCode rewrites the module fields on a DTO from its entity row:
// the effective code (module_code column or the legacy built-in enum) goes to
// module_code, and the legacy enum is set only when the code names a built-in
// module. Custom business codes stay readable end to end (issue #29).
func fillPlanModuleCode(dto *identityV1.PlanModule, entity *ent.PlanModule) {
	if dto == nil || entity == nil {
		return
	}
	legacy := ""
	if entity.Module != nil {
		legacy = string(*entity.Module)
	}
	code := EffectiveModuleCode(entity.ModuleCode, legacy)
	if code == "" {
		dto.ModuleCode = nil
		dto.Module = nil
		return
	}
	dto.ModuleCode = trans.Ptr(code)
	if enum, ok := BuiltinModuleValue(code); ok {
		dto.Module = trans.Ptr(enum)
	} else {
		dto.Module = nil
	}
}

func (r *PlanModuleRepo) Create(ctx context.Context, req *identityV1.CreatePlanModuleRequest) (err error) {
	if req == nil || req.Data == nil {
		return identityV1.ErrorBadRequest("invalid parameter")
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf(ctx, "start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf(ctx, "transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf(ctx, "transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	builder := tx.PlanModule.Create().
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	// module_code 明文优先（自定义业务模块码原样透传）；否则内置枚举映射为
	// 枚举名。legacy module 枚举列仅在 code 命中内置模块时写入（ent 枚举
	// 校验器拒绝未知值，自定义 code 只落 module_code 列）。
	if code := RequestModuleCode(req.Data.ModuleCode, req.Data.Module); code != "" {
		builder.SetNillableModuleCode(trans.Ptr(code))
		if enum, ok := BuiltinModuleValue(code); ok {
			builder.SetNillableModule(r.moduleConv.ToEntity(&enum))
		}
	}

	// 此前守卫倒置（PlanId == nil 才设置），导致 plan_id 永远写空、
	// 套餐模块关联自始无法通过 API 建立。有值即设置。
	if req.Data.PlanId != nil {
		builder.SetPlanID(req.Data.GetPlanId())
	}

	if req.Data.Id != nil {
		builder.SetID(req.GetData().GetId())
	}

	if _, err = builder.Save(ctx); err != nil {
		r.log.Errorf(ctx, "insert plan module failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("insert plan module failed")
	}

	return nil
}

func (r *PlanModuleRepo) Update(ctx context.Context, req *identityV1.UpdatePlanModuleRequest) (err error) {
	if req == nil || req.Data == nil {
		return identityV1.ErrorBadRequest("invalid parameter")
	}
	if req.GetId() == 0 {
		return identityV1.ErrorBadRequest("id is required")
	}

	// 如果不存在则创建
	if req.GetAllowMissing() {
		var exist bool
		exist, err = r.IsExist(ctx, req.GetId())
		if err != nil {
			return err
		}
		if !exist {
			createReq := &identityV1.CreatePlanModuleRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf(ctx, "start transaction failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf(ctx, "transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf(ctx, "transaction commit failed: %s", commitErr.Error())
			err = identityV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	builder := tx.PlanModule.UpdateOneID(req.GetId())
	_, err = r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *identityV1.PlanModule) {
			builder.
				SetNillableUpdatedBy(req.Data.UpdatedBy).
				SetUpdatedAt(time.Now())

			// module_code 明文优先（自定义业务模块码原样透传）；否则内置枚举
			// 映射为枚举名。code 命中内置模块时同步写 legacy 枚举列，否则清空
			// legacy 列（旧值不可残留——「改回自定义/清空」语义）。空值 = 不更新。
			if code := RequestModuleCode(req.Data.ModuleCode, req.Data.Module); code != "" {
				builder.SetNillableModuleCode(trans.Ptr(code))
				if enum, ok := BuiltinModuleValue(code); ok {
					builder.SetNillableModule(r.moduleConv.ToEntity(&enum))
				} else {
					builder.ClearModule()
				}
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(planmodule.FieldID, req.GetId()))
		},
	)
	if err != nil {
		r.log.Errorf(ctx, "update plan module failed: %s", err.Error())
		return identityV1.ErrorInternalServerError("update plan module failed")
	}

	return err
}

func (r *PlanModuleRepo) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return identityV1.ErrorBadRequest("invalid parameter")
	}

	if err := r.entClient.Client().PlanModule.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return identityV1.ErrorNotFound("plan module not found")
		}

		r.log.Errorf(ctx, "delete one data failed: %s", err.Error())

		return identityV1.ErrorInternalServerError("delete failed")
	}

	return nil
}

// ListModuleCodesByPlanId 返回指定套餐允许的模块编码集合（有效 code：module_code
// 列优先，旧行回退内置枚举列）。用于菜单树过滤和请求拦截的白名单判定；
// 字符串集合同时覆盖内置模块与自定义业务模块（issue #29）。
func (r *PlanModuleRepo) ListModuleCodesByPlanId(ctx context.Context, planId int64) (map[string]bool, error) {
	if planId == 0 {
		return nil, nil
	}
	entities, err := r.entClient.Client().PlanModule.Query().
		Where(planmodule.HasPlanWith(plan.IDEQ(planId))).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query plan modules by plan id failed: %s", err.Error())
		return nil, identityV1.ErrorInternalServerError("query plan modules failed")
	}
	result := make(map[string]bool, len(entities))
	for _, e := range entities {
		legacy := ""
		if e.Module != nil {
			legacy = string(*e.Module)
		}
		if code := EffectiveModuleCode(e.ModuleCode, legacy); code != "" {
			result[code] = true
		}
	}
	return result, nil
}
