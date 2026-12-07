package data

import (
	"context"

	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/orgunit"
	"go-wind-admin/app/admin/service/internal/data/ent/role"
	"go-wind-admin/app/admin/service/internal/data/ent/user"
	"go-wind-admin/app/admin/service/internal/data/ent/userorgunit"
	"go-wind-admin/app/admin/service/internal/data/ent/userposition"
	"go-wind-admin/app/admin/service/internal/data/ent/userrole"
)

// WorkflowResolverRepo 工作流审批人动态解析数据源。LEADER/POSITION/ROLE 类型的寻人
// 经 user_org_unit / org_unit / user_position / user_role 多跳外键查询完成（这些表之间无 ent
// edge，应用层拼接查询链）。
type WorkflowResolverRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper
}

func NewWorkflowResolverRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
) *WorkflowResolverRepo {
	return &WorkflowResolverRepo{
		log:       ctx.NewLoggerHelper("workflow-resolver/repo/core-service"),
		entClient: entClient,
	}
}

// ResolveOrgLeader 解析用户主组织单元的负责人（LEADER 审批人类型）。
// 链路：user_org_unit（ACTIVE，is_primary 优先）→ org_unit.leader_id（指向 user）。
// 无组织归属或组织未设负责人时返回明确错误——在提交/推进时即失败，避免流程挂起。
func (r *WorkflowResolverRepo) ResolveOrgLeader(ctx context.Context, tenantID int64, userID int64) (int64, error) {
	links, err := r.entClient.Client().UserOrgUnit.Query().
		Where(
			userorgunit.UserIDEQ(userID),
			userorgunit.StatusEQ(userorgunit.StatusActive),
			userorgunit.TenantIDEQ(tenantID),
		).
		Order(ent.Desc(userorgunit.FieldIsPrimary)).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query user org links failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("query user org links failed")
	}
	for _, link := range links {
		if link.OrgUnitID == nil || *link.OrgUnitID == 0 {
			continue
		}
		unit, err := r.entClient.Client().OrgUnit.Query().
			Where(
				orgunit.IDEQ(*link.OrgUnitID),
				orgunit.TenantIDEQ(tenantID),
			).
			Only(ctx)
		if err != nil {
			continue // 无效组织归属，尝试下一条
		}
		if unit.LeaderID != nil && *unit.LeaderID != 0 {
			return *unit.LeaderID, nil
		}
	}
	return 0, adminV1.ErrorBadRequest("no org leader found for user")
}

// ResolveRoleUsers 解析指定角色下的全部用户（ROLE 审批人类型，admin 相对 OA 的
// 增量规则：租户管理员最常用的“审批组”语义）。仅统计用户角色关联行——
// 角色本身是否启用由登录鉴权链路管辖，审批解析不二次过滤（避免双重语义）。
func (r *WorkflowResolverRepo) ResolveRoleUsers(ctx context.Context, tenantID int64, roleID int64) ([]int64, error) {
	links, err := r.entClient.Client().UserRole.Query().
		Where(
			userrole.RoleIDEQ(roleID),
			userrole.TenantIDEQ(tenantID),
		).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query role users failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("query role users failed")
	}
	userIDs := make([]int64, 0, len(links))
	seen := map[int64]bool{}
	for _, link := range links {
		if link.UserID != nil && *link.UserID != 0 && !seen[*link.UserID] {
			seen[*link.UserID] = true
			userIDs = append(userIDs, *link.UserID)
		}
	}
	if len(userIDs) == 0 {
		return nil, adminV1.ErrorBadRequest("no user found for role")
	}
	return userIDs, nil
}

// ResolveRoleIDByCode 按角色编码取本租户的角色 ID（LEAVE demo 自举定义用：
// ROLE 审批人规则在 admin 的 IdentityProvider 里按**角色 ID** 解析
// （FromFlowIDOrZero），与库注释的"角色编码"不同——编码在定义创建期就得
// 换算成 ID 焊进 node_config）。查无此编码返回 0，由调用方决定回落。
func (r *WorkflowResolverRepo) ResolveRoleIDByCode(ctx context.Context, tenantID int64, code string) (int64, error) {
	entity, err := r.entClient.Client().Role.Query().
		Where(
			role.TenantIDEQ(tenantID),
			role.CodeEQ(code),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		r.log.Errorf(ctx, "query role id by code [%s] failed: %s", code, err.Error())
		return 0, adminV1.ErrorInternalServerError("query role failed")
	}
	if entity.ID == 0 {
		return 0, nil
	}
	return entity.ID, nil
}

// ResolveUsernames 批量解析用户姓名（sys_users.username），供列表展示回填。
// 查不到的用户不出现在结果里。
func (r *WorkflowResolverRepo) ResolveUsernames(ctx context.Context, tenantID int64, userIDs []int64) (map[int64]string, error) {
	names := make(map[int64]string, len(userIDs))
	if len(userIDs) == 0 {
		return names, nil
	}
	entities, err := r.entClient.Client().User.Query().
		Where(
			user.IDIn(userIDs...),
			user.TenantIDEQ(tenantID),
		).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query user names failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("query user names failed")
	}
	for _, u := range entities {
		if u.Username != nil && *u.Username != "" {
			names[u.ID] = *u.Username
		}
	}
	return names, nil
}

// UserIsActive 校验目标用户存在且处于 Normal 状态（非禁用/过期/关闭）。
// 用于转办目标校验，防止把待办转给不存在或不可用账号。
func (r *WorkflowResolverRepo) UserIsActive(ctx context.Context, tenantID int64, userID int64) (bool, error) {
	if userID == 0 {
		return false, nil
	}
	count, err := r.entClient.Client().User.Query().
		Where(
			user.IDEQ(userID),
			user.TenantIDEQ(tenantID),
			user.StatusEQ(user.StatusNormal),
		).
		Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "check user active failed: %s", err.Error())
		return false, adminV1.ErrorInternalServerError("check user active failed")
	}
	return count > 0, nil
}

// ResolvePositionHolders 解析指定职位的在职持有者（POSITION 审批人类型，可解析出多人，
// 用于会签/或签的多人节点）。
func (r *WorkflowResolverRepo) ResolvePositionHolders(ctx context.Context, tenantID int64, positionID int64) ([]int64, error) {
	links, err := r.entClient.Client().UserPosition.Query().
		Where(
			userposition.PositionIDEQ(positionID),
			userposition.StatusEQ(userposition.StatusActive),
			userposition.TenantIDEQ(tenantID),
		).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query position holders failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("query position holders failed")
	}
	userIDs := make([]int64, 0, len(links))
	for _, link := range links {
		if link.UserID != nil && *link.UserID != 0 {
			userIDs = append(userIDs, *link.UserID)
		}
	}
	if len(userIDs) == 0 {
		return nil, adminV1.ErrorBadRequest("no active holder found for position")
	}
	return userIDs, nil
}
