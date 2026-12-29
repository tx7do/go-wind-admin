package service

import (
	"context"

	"github.com/tx7do/go-crud/viewer"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-admin/app/admin/service/internal/data"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"

	"go-wind-admin/pkg/middleware/auth"
)

type PlanModuleService struct {
	adminV1.PlanModuleServiceHTTPServer

	log            *bLogger.Helper
	planModuleRepo *data.PlanModuleRepo
}

func NewPlanModuleService(
	ctx *bootstrap.Context,
	planModuleRepo *data.PlanModuleRepo,
) *PlanModuleService {
	svc := &PlanModuleService{
		log:            ctx.NewLoggerHelper("plan-module/service/admin-service"),
		planModuleRepo: planModuleRepo,
	}

	svc.init()

	return svc
}

// init 启动期补齐业务模块注册表内置行（fill-missing 按 code，不覆盖管理员
// 对既有行的改名/停用；自定义业务模块的 seed 复用同一张表登记）。
func (s *PlanModuleService) init() {
	ctx := viewer.WithSystemContext(context.Background())
	if err := s.planModuleRepo.SeedDefaultBusinessModules(ctx); err != nil {
		s.log.Errorf(ctx, "seed default business modules failed: %v", err)
	}
}

// ListBusinessModules 查询业务模块注册表（套餐模块白名单下拉的数据源）。
func (s *PlanModuleService) ListBusinessModules(ctx context.Context, _ *emptypb.Empty) (*identityV1.ListBusinessModulesResponse, error) {
	items, err := s.planModuleRepo.ListBusinessModules(ctx)
	if err != nil {
		return nil, err
	}
	return &identityV1.ListBusinessModulesResponse{Items: items}, nil
}

func (s *PlanModuleService) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListPlanModuleResponse, error) {
	return s.planModuleRepo.List(ctx, req)
}

func (s *PlanModuleService) Get(ctx context.Context, req *identityV1.GetPlanModuleRequest) (*identityV1.PlanModule, error) {
	return s.planModuleRepo.Get(ctx, req)
}

func (s *PlanModuleService) Create(ctx context.Context, req *identityV1.CreatePlanModuleRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	// 套餐/配额/白名单定义是计费与租户闸门的源头数据，与租户管理同登记在
	// MODULE_TENANT（租户自助用量使其常态在白名单内），仅平台管理员可改。
	if err = requirePlatformAdmin(ctx, s.log, "plan management"); err != nil {
		return nil, err
	}

	if err = s.planModuleRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *PlanModuleService) Update(ctx context.Context, req *identityV1.UpdatePlanModuleRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(req.GetId())

	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	// 套餐/配额/白名单定义是计费与租户闸门的源头数据，与租户管理同登记在
	// MODULE_TENANT（租户自助用量使其常态在白名单内），仅平台管理员可改。
	if err = requirePlatformAdmin(ctx, s.log, "plan management"); err != nil {
		return nil, err
	}

	if err = s.planModuleRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *PlanModuleService) Delete(ctx context.Context, req *identityV1.DeletePlanModuleRequest) (*emptypb.Empty, error) {
	if err := requirePlatformAdmin(ctx, s.log, "plan management"); err != nil {
		return nil, err
	}

	if err := s.planModuleRepo.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
