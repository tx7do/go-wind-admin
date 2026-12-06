package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/aggregator"
	"github.com/tx7do/go-utils/sliceutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-admin/app/admin/service/internal/data"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"

	"github.com/tx7do/go-crud/viewer"
	"go-wind-admin/pkg/constants"
	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/passwordcrypto"
)

type UserService struct {
	adminV1.UserServiceHTTPServer

	log *bLogger.Helper

	// quotaNotifier 配额硬限被拒的即时通知缝（QUOTA_EXCEEDED 第二触发点）。
	// Register 模式注入（构造参数会波及全部测试构造点）；nil = 静默跳过。
	quotaNotifier QuotaRejectionNotifier

	userRepo           data.UserRepo
	userCredentialRepo *data.UserCredentialRepo

	roleRepo     *data.RoleRepo
	positionRepo *data.PositionRepo
	orgUnitRepo  *data.OrgUnitRepo
	tenantRepo   *data.TenantRepo
	usageRepo    *data.TenantUsageRepo

	membershipRepo *data.MembershipRepo

	authenticator *data.Authenticator
}

func NewUserService(
	ctx *bootstrap.Context,
	userRepo data.UserRepo,
	roleRepo *data.RoleRepo,
	userCredentialRepo *data.UserCredentialRepo,
	positionRepo *data.PositionRepo,
	orgUnitRepo *data.OrgUnitRepo,
	tenantRepo *data.TenantRepo,
	usageRepo *data.TenantUsageRepo,
	membershipRepo *data.MembershipRepo,
	authenticator *data.Authenticator,
) *UserService {
	svc := &UserService{
		log:                ctx.NewLoggerHelper("user/service/admin-service"),
		userRepo:           userRepo,
		roleRepo:           roleRepo,
		userCredentialRepo: userCredentialRepo,
		positionRepo:       positionRepo,
		orgUnitRepo:        orgUnitRepo,
		tenantRepo:         tenantRepo,
		usageRepo:          usageRepo,
		membershipRepo:     membershipRepo,
		authenticator:      authenticator,
	}

	svc.init()

	return svc
}

func (s *UserService) init() {
	ctx := viewer.WithSystemContext(context.Background())

	if count, _ := s.userRepo.Count(ctx, nil); count == 0 {
		if err := s.createDefaultUser(ctx); err != nil {
			s.log.Errorf(ctx, "init default user data failed: %v", err)
		}
		return
	}

	// 自愈历史缺陷：空库部署时默认凭证曾因 admin 不满足等保口令复杂度被拒
	// （issue #58），初始化半途而废——用户行已建、凭证行缺失且错误被吞，
	// admin 从此无法登录。正常路径下每个用户创建时必带凭证，凭证表为空
	// 只可能是初始化半途失败所致；彼时 admin 是空表首行，id 必为 1，按种子补种。
	if count, _ := s.userCredentialRepo.Count(ctx, nil); count == 0 {
		if err := s.createDefaultUserCredentials(ctx, 0); err != nil {
			s.log.Errorf(ctx, "reseed default user credentials failed: %v", err)
		}
	}
}

func (s *UserService) extractRelationIDs(
	users []*identityV1.User,
	roleSet aggregator.ResourceMap[int64, *permissionV1.Role],
	tenantSet aggregator.ResourceMap[int64, *identityV1.Tenant],
	orgUnitSet aggregator.ResourceMap[int64, *identityV1.OrgUnit],
	posSet aggregator.ResourceMap[int64, *identityV1.Position],
) {
	for _, v := range users {
		if v == nil {
			continue
		}

		if id := v.GetTenantId(); id > 0 {
			tenantSet[id] = nil
		}

		if id := v.GetRoleId(); id > 0 {
			roleSet[id] = nil
		}
		for _, roleId := range v.RoleIds {
			if roleId > 0 {
				roleSet[roleId] = nil
			}
		}

		if v.GetOrgUnitId() > 0 {
			orgUnitSet[v.GetOrgUnitId()] = nil
		}
		if len(v.OrgUnitIds) > 0 {
			for _, orgID := range v.OrgUnitIds {
				if orgID > 0 {
					orgUnitSet[orgID] = nil
				}
			}
		}

		if v.GetPositionId() > 0 {
			posSet[v.GetPositionId()] = nil
		}
		if len(v.PositionIds) > 0 {
			for _, posID := range v.PositionIds {
				if posID > 0 {
					posSet[posID] = nil
				}
			}
		}

	}
}

func (s *UserService) fetchRelationInfo(
	ctx context.Context,
	roleSet aggregator.ResourceMap[int64, *permissionV1.Role],
	tenantSet aggregator.ResourceMap[int64, *identityV1.Tenant],
	orgUnitSet aggregator.ResourceMap[int64, *identityV1.OrgUnit],
	posSet aggregator.ResourceMap[int64, *identityV1.Position],
) error {
	if len(roleSet) > 0 {
		roleIds := make([]int64, 0, len(roleSet))
		for id := range roleSet {
			roleIds = append(roleIds, id)
		}

		roles, err := s.roleRepo.ListRolesByRoleIds(ctx, roleIds)
		if err != nil {
			s.log.Errorf(context.Background(), "query roles err: %v", err)
			return err
		}

		for _, role := range roles {
			roleSet[role.GetId()] = role
		}
	}

	if len(tenantSet) > 0 {
		tenantIds := make([]int64, 0, len(tenantSet))
		for id := range tenantSet {
			tenantIds = append(tenantIds, id)
		}

		tenants, err := s.tenantRepo.ListTenantsByIds(ctx, tenantIds)
		if err != nil {
			s.log.Errorf(context.Background(), "query tenants err: %v", err)
			return err
		}

		for _, tenant := range tenants {
			tenantSet[tenant.GetId()] = tenant
		}
	}

	if len(orgUnitSet) > 0 {
		orgUnitIds := make([]int64, 0, len(orgUnitSet))
		for id := range orgUnitSet {
			orgUnitIds = append(orgUnitIds, id)
		}

		orgUnits, err := s.orgUnitRepo.ListOrgUnitsByIds(ctx, orgUnitIds)
		if err != nil {
			s.log.Errorf(context.Background(), "query orgUnits err: %v", err)
			return err
		}

		for _, orgUnit := range orgUnits {
			orgUnitSet[orgUnit.GetId()] = orgUnit
		}
	}

	if len(posSet) > 0 {
		posIds := make([]int64, 0, len(posSet))
		for id := range posSet {
			posIds = append(posIds, id)
		}

		positions, err := s.positionRepo.ListPositionByIds(ctx, posIds)
		if err != nil {
			s.log.Errorf(context.Background(), "query positions err: %v", err)
			return err
		}

		for _, position := range positions {
			posSet[position.GetId()] = position
		}
	}

	return nil
}

func (s *UserService) bindRelations(
	users []*identityV1.User,
	roleSet aggregator.ResourceMap[int64, *permissionV1.Role],
	tenantSet aggregator.ResourceMap[int64, *identityV1.Tenant],
	orgUnitSet aggregator.ResourceMap[int64, *identityV1.OrgUnit],
	posSet aggregator.ResourceMap[int64, *identityV1.Position],
) {
	aggregator.PopulateMulti(
		users,
		roleSet,
		func(ou *identityV1.User) []int64 { return ou.GetRoleIds() },
		func(ou *identityV1.User, r []*permissionV1.Role) {
			for _, role := range r {
				ou.RoleNames = append(ou.RoleNames, role.GetName())
				ou.Roles = append(ou.Roles, role.GetCode())
			}
		},
	)
	aggregator.Populate(
		users,
		roleSet,
		func(ou *identityV1.User) int64 { return ou.GetRoleId() },
		func(ou *identityV1.User, r *permissionV1.Role) {
			ou.RoleNames = append(ou.RoleNames, r.GetName())
			ou.Roles = append(ou.Roles, r.GetCode())
		},
	)

	aggregator.Populate(
		users,
		tenantSet,
		func(ou *identityV1.User) int64 { return ou.GetTenantId() },
		func(ou *identityV1.User, r *identityV1.Tenant) {
			ou.TenantName = r.Name
		},
	)

	aggregator.PopulateMulti(
		users,
		posSet,
		func(ou *identityV1.User) []int64 { return ou.GetPositionIds() },
		func(ou *identityV1.User, r []*identityV1.Position) {
			for _, pos := range r {
				ou.PositionNames = append(ou.PositionNames, pos.GetName())
			}
		},
	)
	aggregator.Populate(
		users,
		posSet,
		func(ou *identityV1.User) int64 { return ou.GetPositionId() },
		func(ou *identityV1.User, r *identityV1.Position) {
			ou.PositionName = r.Name
		},
	)

	aggregator.PopulateMulti(
		users,
		orgUnitSet,
		func(ou *identityV1.User) []int64 { return ou.GetOrgUnitIds() },
		func(ou *identityV1.User, orgs []*identityV1.OrgUnit) {
			for _, org := range orgs {
				ou.OrgUnitNames = append(ou.OrgUnitNames, org.GetName())
			}
		},
	)
	aggregator.Populate(
		users,
		orgUnitSet,
		func(ou *identityV1.User) int64 { return ou.GetOrgUnitId() },
		func(ou *identityV1.User, org *identityV1.OrgUnit) {
			ou.OrgUnitName = org.Name
		},
	)
}

func (s *UserService) enrichRelations(ctx context.Context, users []*identityV1.User) error {
	var roleSet = make(aggregator.ResourceMap[int64, *permissionV1.Role])
	var tenantSet = make(aggregator.ResourceMap[int64, *identityV1.Tenant])
	var orgUnitSet = make(aggregator.ResourceMap[int64, *identityV1.OrgUnit])
	var posSet = make(aggregator.ResourceMap[int64, *identityV1.Position])

	s.extractRelationIDs(users, roleSet, tenantSet, orgUnitSet, posSet)
	if err := s.fetchRelationInfo(ctx, roleSet, tenantSet, orgUnitSet, posSet); err != nil {
		return err
	}
	s.bindRelations(users, roleSet, tenantSet, orgUnitSet, posSet)
	return nil
}

func (s *UserService) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListUserResponse, error) {
	resp, err := s.userRepo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	// 平台种子账号（tenant 0 的 admin）不在租户侧用户管理里展示（issue #23）：
	// 它带平台身份，租户侧改不动也删不掉；详情按 id/用户名仍可读。
	if operator, oerr := auth.FromContext(ctx); oerr == nil && operator.GetTenantId() > 0 {
		if kept := sliceutil.Filter(resp.GetItems(), func(u *identityV1.User, _ int, _ []*identityV1.User) bool {
			return u.GetUsername() != constants.DefaultAdminUserName
		}); len(kept) != len(resp.GetItems()) {
			resp.Items = kept
			if resp.Total > 0 {
				resp.Total--
			}
		}
	}

	_ = s.enrichRelations(ctx, resp.Items)

	return resp, nil
}

func (s *UserService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.CountUserResponse, error) {
	count, err := s.userRepo.Count(ctx, req)
	if err != nil {
		return nil, err
	}

	return &identityV1.CountUserResponse{
		Count: int64(count),
	}, nil
}

func (s *UserService) Get(ctx context.Context, req *identityV1.GetUserRequest) (*identityV1.User, error) {
	resp, err := s.userRepo.Get(ctx, req)
	if err != nil {
		// 租户上下文读平台种子账号（issue #23）：仓储层租户 scope 强制
		// tenant_id = 操作人租户，种子行属 tenant 0，在这里会被判 NOT_FOUND。
		// 行是真实存在的，详情页应当能打开，写操作另由 requireSeedUserWritable 锁住。
		if resp = s.getPlatformSeedUserAsFallback(ctx, req); resp == nil {
			return nil, err
		}
	}

	fakeItems := []*identityV1.User{resp}
	_ = s.enrichRelations(ctx, fakeItems)

	return resp, nil
}

// getPlatformSeedUserAsFallback 在租户上下文下按 id/用户名回查平台种子账号。
// 仅当原查询确实失败、操作人处于租户上下文、且回查命中的是 tenant 0 的
// 种子用户名时返回该行；否则返回 nil，调用方继续抛原错误。
func (s *UserService) getPlatformSeedUserAsFallback(
	ctx context.Context, req *identityV1.GetUserRequest,
) *identityV1.User {
	operator, oerr := auth.FromContext(ctx)
	if oerr != nil || operator.GetTenantId() <= 0 {
		return nil
	}

	platformCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId:          operator.UserId,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
	})

	probe, perr := s.userRepo.Get(platformCtx, req)
	if perr != nil || !isPlatformSeedUser(probe) {
		return nil
	}

	return probe
}

// isPlatformSeedUser 判定是否为平台种子账号（tenant 0 且用户名为种子值）。
// 只按用户名判会把其他租户的同名 admin 误判成种子行，必须叠加租户条件。
func isPlatformSeedUser(u *identityV1.User) bool {
	return u != nil && u.GetTenantId() == 0 && u.GetUsername() == constants.DefaultAdminUserName
}

// requireSeedUserWritable 挡住租户侧对平台种子账号的写操作（issue #23）：
// 它带平台身份，租户侧改/删/改密都会与平台侧产生分叉，故一律 403（而非 404——
// 行是存在的，报不存在会把排查带偏）。平台侧不受影响。
func (s *UserService) requireSeedUserWritable(ctx context.Context, target *identityV1.User, action string) error {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return err
	}
	if operator.GetTenantId() <= 0 || !isPlatformSeedUser(target) {
		return nil
	}

	s.log.Errorf(ctx, "operator [%d] (tenant %d) cannot %s platform seed user [%d]",
		operator.GetUserId(), operator.GetTenantId(), action, target.GetId())

	return adminV1.ErrorForbidden("platform seed account is read-only for tenants")
}

func (s *UserService) Create(ctx context.Context, req *identityV1.CreateUserRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 服务内管理闸门（纵深防御，authz 出厂 noop）：建号即授权（Create 必带角色），
	// 此前无任何管理权限判断，租户普通用户可建号自授 tenant:manager。
	if err = requireTenantOrPlatformAdmin(ctx, s.log, "user create"); err != nil {
		return nil, err
	}

	// 获取操作者的用户信息
	_, err = s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.UserId,
		},
	})
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)
	if operator.GetTenantId() > 0 {
		req.Data.TenantId = operator.TenantId
	}

	var roleIds []int64
	if len(req.Data.GetRoleIds()) > 0 {
		roleIds = req.Data.GetRoleIds()
	}
	if req.Data.RoleId != nil && *req.Data.RoleId > 0 {
		roleIds = append(roleIds, *req.Data.RoleId)
	}
	roleIds = sliceutil.Unique(roleIds)
	if len(roleIds) == 0 {
		s.log.Errorf(ctx, "role_ids is required")
		return nil, adminV1.ErrorBadRequest("role_ids is required")
	}

	var queryString string
	if operator.GetTenantId() > 0 || req.Data.GetTenantId() > 0 {
		queryString = fmt.Sprintf(`{"id__in": "[%s]", "type": "TENANT", "tenant_id": %d}`,
			uint64SliceToString(roleIds),
			req.Data.GetTenantId(),
		)
	} else {
		queryString = fmt.Sprintf(`{"id__in": "[%s]", "type": "SYSTEM"}`,
			uint64SliceToString(roleIds),
		)
	}
	roles, err := s.roleRepo.List(ctx, &paginationV1.PagingRequest{
		NoPaging: trans.Ptr(true),
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: queryString,
		},
	})
	if err != nil {
		s.log.Errorf(ctx, "query roles err: %v", err)
		return nil, err
	}

	if len(roles.Items) != len(roleIds) {
		s.log.Errorf(ctx, "some roles not found, requested role ids: %v", roleIds)
		return nil, adminV1.ErrorBadRequest("some roles not found")
	}
	if len(roles.Items) == 0 {
		s.log.Errorf(ctx, "at least one role is required")
		return nil, adminV1.ErrorBadRequest("at least one role is required")
	}

	req.Data.RoleId = nil
	req.Data.RoleIds = roleIds

	// 套餐 USER_LIMIT 硬限制：租户用户创建前检查配额（平台用户/计量失败 fail-open）
	// P2 修复：判定租户以操作者为准——此前 DTO 里塞任意 tenantId 即以该租户判定，
	// 判定租户与 ent 落库租户（强制 viewer 租户）不一致：配额硬限制失效，顺带
	// 获得他家租户"是否达用户上限"的 oracle。仅平台管理员允许按参数指定租户。
	targetTenantID := req.Data.GetTenantId()
	if operator.GetTenantId() > 0 {
		targetTenantID = operator.GetTenantId()
	}
	if targetTenantID > 0 && s.usageRepo != nil {
		usage, uerr := s.usageRepo.GetUsage(ctx, targetTenantID)
		if uerr == nil {
			if limit, ok := quotaLimitFromUsages(usage.GetQuotas(), identityV1.PlanQuota_USER_LIMIT); ok {
				if int64(usage.GetUserCount()) >= limit {
					// 被拒即通知（实现方自带 24h 冷却 + 异步）：订阅了 QUOTA_EXCEEDED
					// 的名单在"第一个用户建不进去"的当下就知道，不必等每日水位扫描。
					if s.quotaNotifier != nil {
						s.quotaNotifier.NotifyQuotaRejectedAsync(ctx, targetTenantID, "USER_LIMIT", limit, int64(usage.GetUserCount()))
					}
					return nil, quotaExceededError("USER_LIMIT", limit, usage.GetUserCount())
				}
			}
		}
	}

	// 创建用户 + 凭证同一事务（此前两步各自独立落库：凭证步失败时用户行
	// 已存在，前端收到报错但列表里能看到半创建用户——"报错但已创建"）。
	tx, finishTx, terr := s.tenantRepo.BeginTx(ctx)
	if terr != nil {
		return nil, terr
	}
	committed := false
	defer func() {
		if ferr := finishTx(committed); ferr != nil {
			s.log.Errorf(ctx, "finish user create tx err: %v", ferr)
		}
	}()

	// 创建用户
	var user *identityV1.User
	if user, err = s.userRepo.CreateWithTx(ctx, tx, req.Data); err != nil {
		return nil, err
	}

	if len(req.GetPassword()) == 0 {
		// 如果没有设置密码，则设置为默认密码。
		req.Password = trans.Ptr(constants.DefaultUserPassword)
	}

	if len(req.GetPassword()) > 0 {
		// 传输形态统一入口（rsa-v1 信封优先，旧 base64+AES 兼容）；解密失败
		// 按明文兜底——创建表单的历史形态直传明文，与 ChangeCredential 的
		// need_decrypt 严格语义不同，这里两种形态都要能落库。
		credential := req.GetPassword()
		if plain, derr := passwordcrypto.DecryptTransferPassword(credential); derr == nil {
			credential = plain
		}
		if err = s.userCredentialRepo.CreateWithTx(ctx, tx, &authenticationV1.UserCredential{
			UserId:   user.Id,
			TenantId: user.TenantId,

			IdentityType: authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:   req.Data.Username,

			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr(credential),

			IsPrimary: trans.Ptr(true),
			Status:    authenticationV1.UserCredential_ENABLED.Enum(),
		}); err != nil {
			return nil, err
		}
	}

	committed = true
	return &emptypb.Empty{}, nil
}

func (s *UserService) Update(ctx context.Context, req *identityV1.UpdateUserRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 服务内管理闸门（纵深防御，同 Create）：改角色关联/状态/密码都是管理动作。
	if err = requireTenantOrPlatformAdmin(ctx, s.log, "user update"); err != nil {
		return nil, err
	}

	// 平台种子账号对租户侧只读（issue #23）：下面的仓储写入仍带租户 scope，
	// 种子行属 tenant 0，不在这里提前挡住会一路走到仓储层才报 NOT_FOUND。
	if target, gerr := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{Id: req.GetId()},
	}); gerr == nil {
		if err = s.requireSeedUserWritable(ctx, target, "update"); err != nil {
			return nil, err
		}
	}

	// 获取操作者的用户信息
	_, err = s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.UserId,
		},
	})
	if err != nil {
		return nil, err
	}

	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	req.Data.Id = trans.Ptr(req.GetId())

	if operator.GetTenantId() > 0 {
		req.Data.TenantId = operator.TenantId
	}

	var roleIds []int64
	if len(req.Data.GetRoleIds()) > 0 {
		roleIds = req.Data.GetRoleIds()
	}
	if req.Data.RoleId != nil && *req.Data.RoleId > 0 {
		roleIds = append(roleIds, *req.Data.RoleId)
	}
	roleIds = sliceutil.Unique(roleIds)
	if len(roleIds) == 0 {
		s.log.Errorf(ctx, "role_ids is required")
		return nil, adminV1.ErrorBadRequest("role_ids is required")
	}

	var queryString string
	if operator.GetTenantId() > 0 || req.Data.GetTenantId() > 0 {
		queryString = fmt.Sprintf(`{"id__in": "[%s]", "type": "TENANT", "tenant_id": %d}`,
			uint64SliceToString(roleIds),
			req.Data.GetTenantId(),
		)
	} else {
		queryString = fmt.Sprintf(`{"id__in": "[%s]", "type": "SYSTEM"}`,
			uint64SliceToString(roleIds),
		)
	}
	roles, err := s.roleRepo.List(ctx, &paginationV1.PagingRequest{
		NoPaging: trans.Ptr(true),
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: queryString,
		},
	})
	if err != nil {
		s.log.Errorf(ctx, "query roles err: %v", err)
		return nil, err
	}

	if len(roles.Items) != len(roleIds) {
		s.log.Errorf(ctx, "some roles not found, requested role ids: %v", roleIds)
		return nil, adminV1.ErrorBadRequest("some roles not found")
	}
	if len(roles.Items) == 0 {
		s.log.Errorf(ctx, "at least one role is required")
		return nil, adminV1.ErrorBadRequest("at least one role is required")
	}

	req.Data.RoleId = nil
	req.Data.RoleIds = roleIds

	// 更新用户
	if err = s.userRepo.Update(ctx, req); err != nil {
		s.log.Error(ctx, err.Error())
		return nil, err
	}

	// 处置类状态变更即时吊销存量会话（P2 修复）：状态检查只发生在登录/刷新，
	// 冻结/禁用后其未过期的 access token（TTL 1.5h）此前仍全功能可用。
	// 仅在请求显式携带 Status 且非 NORMAL 时触发（部分更新的 nil 不可当作
	// "改为未指定状态"），幂等：目标已是该状态时重复吊销无副作用。
	if req.Data.Status != nil && req.Data.GetStatus() != identityV1.User_NORMAL {
		if revErr := s.authenticator.RevokeUserTokenAllClientTypes(ctx, req.GetId()); revErr != nil {
			s.log.Errorf(ctx, "revoke tokens after status change to [%s] failed for user [%d]: %v",
				req.Data.GetStatus().String(), req.GetId(), revErr)
		}
	}

	if len(req.GetPassword()) > 0 {
		// 跨租户防护：非平台超级管理员重置密码前，校验目标用户真实租户
		// 注意：此处不能用 req.Data.GetTenantId()，因为上方已将其覆盖为操作者租户
		var targetUsername string
		if !operator.GetIsPlatformAdmin() {
			targetUser, gerr := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
				QueryBy: &identityV1.GetUserRequest_Id{Id: req.GetId()},
			})
			if gerr != nil {
				return nil, gerr
			}
			if targetUser.GetTenantId() != operator.GetTenantId() {
				s.log.Errorf(ctx, "operator [%d] (tenant %d) has no permission to reset password of cross-tenant user [%d] (tenant %d)",
					operator.GetUserId(), operator.GetTenantId(), targetUser.GetId(), targetUser.GetTenantId())
				return nil, adminV1.ErrorForbidden("no permission to reset password of user in other tenant")
			}
			// 防 IDOR：必须用 DB 中已校验租户的目标用户名，而非请求体里可伪造的 username。
			// 否则攻击者可用 id=本租户用户 + username=他租户用户 绕过上面的租户校验。
			targetUsername = targetUser.GetUsername()
		} else {
			// 平台管理员：无跨租户限制，但仍按 id 从 DB 取 username——
			// 既校验目标用户存在，也保证重置目标与请求 id 严格一致
			// （避免 id=甲 + username=乙 的参数错位实际重置了乙）
			targetUser, gerr := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
				QueryBy: &identityV1.GetUserRequest_Id{Id: req.GetId()},
			})
			if gerr != nil {
				return nil, gerr
			}
			targetUsername = targetUser.GetUsername()
		}

		if err = s.userCredentialRepo.ResetCredential(ctx, &authenticationV1.ResetCredentialRequest{
			IdentityType:  authenticationV1.UserCredential_USERNAME,
			Identifier:    targetUsername,
			NewCredential: req.GetPassword(),
			NeedDecrypt:   true, // 前端 AES 密文传输，解密后才走复杂度/哈希
		}); err != nil {
			return nil, err
		}

		// 重置密码成功后吊销目标用户全部令牌，强制其重新登录，
		// 防止凭据已泄露的场景下旧令牌继续可用。
		if err = s.authenticator.RevokeUserTokenAllClientTypes(ctx, req.GetId()); err != nil {
			s.log.Errorf(ctx, "revoke tokens after password reset failed for user [%d]: %v", req.GetId(), err)
		}
	}

	return &emptypb.Empty{}, nil
}

func (s *UserService) Delete(ctx context.Context, req *identityV1.DeleteUserRequest) (*emptypb.Empty, error) {
	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 服务内管理闸门（纵深防御，同 Create）。
	if err = requireTenantOrPlatformAdmin(ctx, s.log, "user delete"); err != nil {
		return nil, err
	}

	// 平台种子账号对租户侧只读（issue #23），同 Update。
	if target, gerr := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{Id: req.GetId()},
	}); gerr == nil {
		if err = s.requireSeedUserWritable(ctx, target, "delete"); err != nil {
			return nil, err
		}
	}

	// 获取操作者的用户信息
	_, err = s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.UserId,
		},
	})
	if err != nil {
		return nil, err
	}

	// 获取将被删除的用户信息
	target, err := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: req.GetId(),
		},
	})
	if err != nil {
		return nil, err
	}

	// 禁止删除默认超级管理员：初始化时创建的平台级 admin（恒为 id=1，
	// 即便后续改名也由 id 兜底保护）。误删会导致系统失去超级管理员且无法自动重建。
	// 租户侧对种子行已由上方 requireSeedUserWritable 先判 403，此处是平台侧
	// （以及未来新增入口）的第二道闸门，故保留为 400。
	if target.GetId() == 1 ||
		(target.GetUsername() == constants.DefaultAdminUserName && target.GetTenantId() == 0) {
		s.log.Errorf(ctx, "operator [%d] attempted to delete default admin user [%d]",
			operator.GetUserId(), target.GetId())
		return nil, adminV1.ErrorBadRequest("default admin cannot be deleted")
	}

	// 禁止删除自己：误删自身账号将导致当前会话立即失去管理能力。
	if target.GetId() == operator.GetUserId() {
		s.log.Errorf(ctx, "operator [%d] attempted to delete self", operator.GetUserId())
		return nil, adminV1.ErrorBadRequest("cannot delete yourself")
	}

	// 删除用户
	if err = s.userRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	// 删除成功即吊销该用户全部存量会话：删除路径此前与状态处置一样没有吊销，
	// 被删用户的未过期 access token 仍可用最长 1.5h。
	if revErr := s.authenticator.RevokeUserTokenAllClientTypes(ctx, req.GetId()); revErr != nil {
		s.log.Errorf(ctx, "revoke tokens after user delete failed for user [%d]: %v", req.GetId(), revErr)
	}

	return &emptypb.Empty{}, nil
}

func (s *UserService) UserExists(ctx context.Context, req *identityV1.UserExistsRequest) (*identityV1.UserExistsResponse, error) {
	return s.userRepo.UserExists(ctx, req)
}

// EditUserPassword 修改用户密码
func (s *UserService) EditUserPassword(ctx context.Context, req *identityV1.EditUserPasswordRequest) (*emptypb.Empty, error) {
	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 服务内管理闸门（纵深防御，authz 出厂 noop）：改他人密码是管理员动作，
	// 用户改自己的密码走个人中心的 ChangePassword。此前无闸门，任意租户普通用户
	// 可重置本租户管理员（含 tenant:manager）的密码完成租户接管。
	if err = requireTenantOrPlatformAdmin(ctx, s.log, "edit user password"); err != nil {
		return nil, err
	}

	// 获取目标用户信息
	u, err := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: req.GetUserId(),
		},
	})
	if err != nil {
		return nil, err
	}

	// 跨租户防护：非平台超级管理员只能重置本租户用户的密码
	if !operator.GetIsPlatformAdmin() && u.GetTenantId() != operator.GetTenantId() {
		s.log.Errorf(ctx, "operator [%d] (tenant %d) has no permission to reset password of cross-tenant user [%d] (tenant %d)",
			operator.GetUserId(), operator.GetTenantId(), u.GetId(), u.GetTenantId())
		return nil, adminV1.ErrorForbidden("no permission to reset password of user in other tenant")
	}

	if err = s.userCredentialRepo.ResetCredential(ctx, &authenticationV1.ResetCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    u.GetUsername(),
		NewCredential: req.GetNewPassword(),
		NeedDecrypt:   true, // 前端 AES 密文传输，解密后才走复杂度/哈希
	}); err != nil {
		s.log.Errorf(ctx, "reset user password err: %v", err)
		return nil, err
	}

	// 重置密码成功后吊销目标用户全部令牌，强制其重新登录。
	if err = s.authenticator.RevokeUserTokenAllClientTypes(ctx, u.GetId()); err != nil {
		s.log.Errorf(ctx, "revoke tokens after password reset failed for user [%d]: %v", u.GetId(), err)
	}

	return &emptypb.Empty{}, nil
}

// createDefaultUser 创建默认用户，即超级用户
func (s *UserService) createDefaultUser(ctx context.Context) error {
	var err error

	// 创建默认用户
	var defaultUserID int64
	for _, user := range constants.DefaultUsers {
		var created *identityV1.User
		if created, err = s.userRepo.Create(ctx, &identityV1.CreateUserRequest{
			Data: user,
		}); err != nil {
			s.log.Errorf(ctx, "create default user err: %v", err)
			return err
		}
		if created.GetId() > 0 {
			defaultUserID = created.GetId()
		}
	}

	// 创建默认用户凭证（绑定实际生成的用户 ID，auto_increment 不保证首行是 1）
	if err = s.createDefaultUserCredentials(ctx, defaultUserID); err != nil {
		return err
	}

	switch constants.DefaultUserTenantRelationType {
	default:
		fallthrough
	case constants.UserTenantRelationOneToOne:
		// 创建默认用户角色关联关系
		for _, userRole := range constants.DefaultUserRoles {
			if err = s.userRepo.AssignUserRole(ctx, userRole); err != nil {
				s.log.Errorf(ctx, "create default user role relation err: %v", err)
				return err
			}
		}

	case constants.UserTenantRelationOneToMany:
		// 创建默认用户租户关联关系
		for _, membership := range constants.DefaultMemberships {
			if err = s.membershipRepo.AssignTenantMembershipWith(ctx, membership); err != nil {
				s.log.Errorf(ctx, "create default user membership err: %v", err)
				return err
			}
		}
	}

	return err
}

// createDefaultUserCredentials 种入默认用户凭证。
// overrideUserID > 0 时覆盖种子里的 UserId（初始化路径绑定实际生成的用户 ID）；
// 为 0 时保留种子原值（自愈补种路径，此时 admin 即空表首行 id=1）。
func (s *UserService) createDefaultUserCredentials(ctx context.Context, overrideUserID int64) error {
	for _, userCredential := range constants.DefaultUserCredentials {
		credential := proto.Clone(userCredential).(*authenticationV1.UserCredential)
		if overrideUserID > 0 {
			credential.UserId = trans.Ptr(overrideUserID)
		}
		if err := s.userCredentialRepo.Create(ctx, &authenticationV1.CreateUserCredentialRequest{
			Data: credential,
		}); err != nil {
			s.log.Errorf(ctx, "create default user credential err: %v", err)
			return err
		}
	}
	return nil
}

// uint64SliceToString 把 int64 切片格式化为逗号分隔的十进制串（同 go-utils/sliceutil.NumberSliceToString 语义，ID 升 64 位后本地化）。
func uint64SliceToString(ids []int64) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatInt(id, 10))
	}
	return strings.Join(parts, ",")
}

// RegisterQuotaRejectionNotifier 装配期注入配额硬限拒绝的即时通知缝
// （monitorAlertService.RegisterNotifier 同款模式：构造期 nil，装配期覆盖）。
func (s *UserService) RegisterQuotaRejectionNotifier(n QuotaRejectionNotifier) {
	s.quotaNotifier = n
}
