package service

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/aggregator"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-admin/app/admin/service/internal/data"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"

	"github.com/tx7do/go-utils/authorizer"
	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/passwordcrypto"
)

type TenantService struct {
	adminV1.TenantServiceHTTPServer

	log *bLogger.Helper

	tenantRepo          *data.TenantRepo
	tenantUsageRepo     *data.TenantUsageRepo
	userRepo            data.UserRepo
	userCredentialsRepo *data.UserCredentialRepo
	roleRepo            *data.RoleRepo

	authorizer *authorizer.Authorizer
}

func NewTenantService(
	ctx *bootstrap.Context,
	tenantRepo *data.TenantRepo,
	tenantUsageRepo *data.TenantUsageRepo,
	userRepo data.UserRepo,
	userCredentialsRepo *data.UserCredentialRepo,
	roleRepo *data.RoleRepo,
	authorizer *authorizer.Authorizer,
) *TenantService {
	return &TenantService{
		log:                 ctx.NewLoggerHelper("tenant/service/admin-service"),
		tenantRepo:          tenantRepo,
		tenantUsageRepo:     tenantUsageRepo,
		userRepo:            userRepo,
		userCredentialsRepo: userCredentialsRepo,
		roleRepo:            roleRepo,
		authorizer:          authorizer,
	}
}

func (s *TenantService) extractRelationIDs(
	tenants []*identityV1.Tenant,
	userSet aggregator.ResourceMap[int64, *identityV1.User],
) {
	for _, t := range tenants {
		if t.GetAdminUserId() > 0 {
			userSet[t.GetAdminUserId()] = nil
		}
	}
}

func (s *TenantService) fetchRelationInfo(
	ctx context.Context,
	userSet aggregator.ResourceMap[int64, *identityV1.User],
) error {
	if len(userSet) > 0 {
		userIds := make([]int64, 0, len(userSet))
		for id := range userSet {
			userIds = append(userIds, id)
		}

		users, err := s.userRepo.ListUsersByIds(ctx, userIds)
		if err != nil {
			s.log.Errorf(context.Background(), "query users err: %v", err)
			return err
		}

		for _, u := range users {
			userSet[u.GetId()] = u
		}
	}

	return nil
}

func (s *TenantService) bindRelations(
	tenants []*identityV1.Tenant,
	userSet aggregator.ResourceMap[int64, *identityV1.User],
) {
	aggregator.Populate(
		tenants,
		userSet,
		func(ou *identityV1.Tenant) int64 { return ou.GetAdminUserId() },
		func(ou *identityV1.Tenant, r *identityV1.User) {
			ou.AdminUserName = r.Username
		},
	)
}

func (s *TenantService) enrichRelations(ctx context.Context, tenants []*identityV1.Tenant) error {
	var userSet = make(aggregator.ResourceMap[int64, *identityV1.User])
	s.extractRelationIDs(tenants, userSet)
	if err := s.fetchRelationInfo(ctx, userSet); err != nil {
		return err
	}
	s.bindRelations(tenants, userSet)

	// 回填 member_count：按各租户 ID 批量统计用户数
	tenantIDs := make([]int64, 0, len(tenants))
	for _, t := range tenants {
		if t != nil && t.Id != nil && *t.Id > 0 {
			tenantIDs = append(tenantIDs, *t.Id)
		}
	}
	counts, err := s.userRepo.CountByTenantIDs(ctx, tenantIDs)
	if err != nil {
		s.log.Errorf(ctx, "enrich member_count failed: %s", err.Error())
	} else {
		for _, t := range tenants {
			if t != nil && t.Id != nil {
				if cnt, ok := counts[*t.Id]; ok {
					val := int32(cnt)
					t.MemberCount = &val
				}
			}
		}
	}

	return nil
}

func (s *TenantService) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListTenantResponse, error) {
	// 读口同写口收平台管理员（P2 修复）：租户名录含全平台客户名称/状态/到期/套餐，
	// 租户侧自查走 MyTenantUsageService，不经本服务。
	if err := requirePlatformAdmin(ctx, s.log, "tenant list"); err != nil {
		return nil, err
	}
	resp, err := s.tenantRepo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	_ = s.enrichRelations(ctx, resp.Items)

	return resp, nil
}

func (s *TenantService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.CountTenantResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "tenant count"); err != nil {
		return nil, err
	}

	count, err := s.tenantRepo.Count(ctx, req)
	if err != nil {
		return nil, err
	}

	return &identityV1.CountTenantResponse{
		Count: int64(count),
	}, nil
}

func (s *TenantService) Get(ctx context.Context, req *identityV1.GetTenantRequest) (*identityV1.Tenant, error) {
	if err := requirePlatformAdmin(ctx, s.log, "tenant detail"); err != nil {
		return nil, err
	}
	resp, err := s.tenantRepo.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	fakeItems := []*identityV1.Tenant{resp}
	_ = s.enrichRelations(ctx, fakeItems)

	return resp, nil
}

func (s *TenantService) Create(ctx context.Context, req *identityV1.CreateTenantRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	// 租户管理是平台专用功能：租户与套餐同登记在 MODULE_TENANT（租户自助用量
	// 使其常态在白名单内），闸门缺失时租户操作者可改任意租户的套餐/到期/状态。
	if err = requirePlatformAdmin(ctx, s.log, "tenant management"); err != nil {
		return nil, err
	}

	if _, err = s.tenantRepo.Create(ctx, req.Data); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *TenantService) Update(ctx context.Context, req *identityV1.UpdateTenantRequest) (*emptypb.Empty, error) {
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

	// 租户表没有 tenant_id 列、无法靠数据层隔离挡跨租户篡改，仅平台管理员可改。
	if err = requirePlatformAdmin(ctx, s.log, "tenant management"); err != nil {
		return nil, err
	}

	if err = s.tenantRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *TenantService) Delete(ctx context.Context, req *identityV1.DeleteTenantRequest) (*emptypb.Empty, error) {
	if err := requirePlatformAdmin(ctx, s.log, "tenant management"); err != nil {
		return nil, err
	}

	if err := s.tenantRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *TenantService) TenantExists(ctx context.Context, req *identityV1.TenantExistsRequest) (*identityV1.TenantExistsResponse, error) {
	// 唯一消费方是平台管理员的租户抽屉 code/name 查重，随读口一并收闸。
	if err := requirePlatformAdmin(ctx, s.log, "tenant exists"); err != nil {
		return nil, err
	}
	return s.tenantRepo.TenantExists(ctx, req)
}

// CreateTenantWithAdminUser 创建租户及其管理员用户
func (s *TenantService) CreateTenantWithAdminUser(ctx context.Context, req *identityV1.CreateTenantWithAdminUserRequest) (*emptypb.Empty, error) {
	if err := requirePlatformAdmin(ctx, s.log, "tenant management"); err != nil {
		return nil, err
	}

	if req.Tenant == nil || req.User == nil {
		s.log.Error(ctx, "invalid parameter: tenant or user is nil", req)
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Tenant.CreatedBy = trans.Ptr(operator.UserId)
	req.User.CreatedBy = trans.Ptr(operator.UserId)

	// Check if tenant code or name already exists
	// 此前只检查 err、丢弃 Exist：重复 code/name 不会被拦，直到 DB 唯一约束报原始 500。
	tenantExistsResp, err := s.tenantRepo.TenantExists(ctx, &identityV1.TenantExistsRequest{
		Code: req.GetTenant().GetCode(),
		Name: req.GetTenant().GetName(),
	})
	if err != nil {
		s.log.Errorf(ctx, "check tenant exists err: %v", err)
		return nil, err
	}
	if tenantExistsResp.GetExist() {
		return nil, adminV1.ErrorBadRequest("tenant with given code or name already exists")
	}

	// 注意：此处不再做 admin username 的全局查重。
	// username 仅在 (tenant_id, username) 维度唯一（见 ent/schema/user.go 唯一索引），
	// 不同租户允许使用相同 username。此前按 username 跨租户全局查重会误判冲突、
	// 且在平台上下文(tid=0)下跨租户泄露用户名存在性。租户内唯一性由 DB 唯一索引保证。

	tx, finishTx, err := s.tenantRepo.BeginTx(ctx)
	if err != nil {
		s.log.Errorf(ctx, "begin tx err: %v", err)
		return nil, err
	}
	// 事务成败由 committed 标志驱动（finishTx(true)=commit / (false)=rollback），
	// 不再依赖 BeginTx 的 cleanup 闭包——旧闭包按 BeginTx 自己的命名返回 err
	// 判向，恒为 nil，失败路径永远 commit（半数据照常提交）。
	committed := false
	defer func() {
		if ferr := finishTx(committed); ferr != nil {
			s.log.Errorf(ctx, "finish tenant tx err: %v", ferr)
		}

		if committed {
			_ = s.authorizer.ResetPolicies(ctx)
		}
	}()

	// Create tenant
	var tenant *identityV1.Tenant
	if tenant, err = s.tenantRepo.CreateWithTx(ctx, tx, req.Tenant); err != nil {
		s.log.Errorf(ctx, "create tenant err: %v", err)
		return nil, err
	}

	req.User.TenantId = tenant.Id

	// copy tenant manager role to tenant
	var role *permissionV1.Role
	if role, err = s.roleRepo.CreateTenantRoleFromTemplate(ctx, tx, tenant.GetId(), operator.GetUserId()); err != nil {
		s.log.Errorf(ctx, "copy tenant admin role template to tenant err: %v", err)
		return nil, err
	}

	// Create tenant admin user
	var adminUser *identityV1.User
	req.User.RoleId = role.Id
	//req.User.Status = identityV1.User_NORMAL.Enum()
	if adminUser, err = s.userRepo.CreateWithTx(ctx, tx, req.User); err != nil {
		s.log.Errorf(ctx, "create tenant admin user err: %v", err)
		return nil, err
	}

	// Create user credential
	// 传输形态统一解密（与 user_service.Create 同款）：前端发的是 AES/rsa-v1
	// 密文，直接落库会让这个管理员**永远无法登录**（登录侧先把传输密文解成
	// 明文再比哈希，两边对不上）。解密失败按明文兜底（与创建用户表单的
	// 历史形态一致）。
	adminCredential := req.GetPassword()
	if plain, derr := passwordcrypto.DecryptTransferPassword(adminCredential); derr == nil {
		adminCredential = plain
	}
	if err = s.userCredentialsRepo.CreateWithTx(ctx, tx, &authenticationV1.UserCredential{
		UserId:         adminUser.Id,
		TenantId:       tenant.Id,
		IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
		Identifier:     adminUser.Username,
		CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
		Credential:     trans.Ptr(adminCredential),
		IsPrimary:      trans.Ptr(true),
		Status:         authenticationV1.UserCredential_ENABLED.Enum(),
	}); err != nil {
		s.log.Errorf(ctx, "create tenant admin user credential err: %v", err)
		return nil, err
	}

	// assign admin user id to tenant
	if err = s.tenantRepo.AssignTenantAdmin(ctx, tx, *tenant.Id, *adminUser.Id); err != nil {
		s.log.Errorf(ctx, "assign admin user id to tenant err: %v", err)
		return nil, err
	}

	committed = true
	return &emptypb.Empty{}, nil
}

// GetUsage 查询租户用量与配额。
// 平台管理员可查任意租户；租户操作者只能查自己租户（租户自助用量另有
// 钉死 operator 租户的 MyTenantUsageService，此处是管理页口径）。
func (s *TenantService) GetUsage(ctx context.Context, req *identityV1.GetTenantUsageRequest) (*identityV1.TenantUsage, error) {
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if !operator.GetIsPlatformAdmin() && operator.GetTenantId() != req.GetId() {
		return nil, adminV1.ErrorForbidden("no permission to view other tenant usage")
	}

	return s.tenantUsageRepo.GetUsage(ctx, req.GetId())
}

// CleanupData 清理租户数据（保留租户记录，状态改为 OFF）
func (s *TenantService) CleanupData(ctx context.Context, req *identityV1.CleanupTenantDataRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 清理租户数据会把租户置 OFF，是平台级处置动作，仅平台管理员。
	if err := requirePlatformAdmin(ctx, s.log, "tenant management"); err != nil {
		return nil, err
	}

	if err := s.tenantUsageRepo.CleanupTenantData(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// ListDeletedTenants 回收站：分页查询已删除（停车）租户。
// 行为面已落地：删除=停车（deleted_at + status OFF，见 TenantRepo.Delete），
// 本查询带 SkipSoftDelete 旁路 + DeletedAtNotNil 收窄。
func (s *TenantService) ListDeletedTenants(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListTenantResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "tenant management"); err != nil {
		return nil, err
	}
	return s.tenantRepo.ListDeleted(ctx, req)
}

// RestoreTenant 回收站：恢复停车租户（清删除标记并置回在营态）。
func (s *TenantService) RestoreTenant(ctx context.Context, req *identityV1.RestoreTenantRequest) (*emptypb.Empty, error) {
	if err := requirePlatformAdmin(ctx, s.log, "tenant management"); err != nil {
		return nil, err
	}
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}
	if err := s.tenantRepo.Restore(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// PurgeTenant 回收站：彻底删除停车租户（硬删行与残余关联，不可逆）。
// 先清租户用量/配额残余（复用 CleanupTenantData，其内部会把租户置 OFF——
// 停车行本就是 OFF，幂等），再硬删行。
func (s *TenantService) PurgeTenant(ctx context.Context, req *identityV1.PurgeTenantRequest) (*emptypb.Empty, error) {
	if err := requirePlatformAdmin(ctx, s.log, "tenant management"); err != nil {
		return nil, err
	}
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}
	if err := s.tenantUsageRepo.CleanupTenantData(ctx, req.GetId()); err != nil {
		s.log.Errorf(ctx, "purge tenant: cleanup residual data failed: %s", err.Error())
		return nil, err
	}
	if err := s.tenantRepo.Purge(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
