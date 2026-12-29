// 跨包（service 层）测试装配：导出免 bootstrap.Context 的 repo 构造器，
// 字段初始化必须与生产 NewXxxRepo 逐字段一致，改生产构造器须同步此处。
//
// 说明：
//   - 本文件为批 15（user_repo / membership_repo 补测）所需的构造器：
//     NewUserRepoForTest 逐字段复刻生产 NewUserRepo（log 换 NopLogger），其四个
//     关联子仓（UserRoleRepo / UserOrgUnitRepo / UserPositionRepo / MembershipRepo）
//     由本文件内的 testkit 私有/导出构造器在同一 entclient 上组装，装配关系对齐
//     cmd/server/wiring_ent.go 的仓储层装配小节。
//   - NewMembershipRepoForTest 逐字段复刻生产 NewMembershipRepo（log 换 NopLogger），
//     三个关联子仓（MembershipRoleRepo / MembershipPositionRepo / MembershipOrgUnitRepo）
//     同样由 testkit 私有构造器组装。
package data

import (
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/tx7do/go-utils/mapper"

	"go-wind-admin/app/admin/service/internal/data/ent"
	entMembership "go-wind-admin/app/admin/service/internal/data/ent/membership"
	entMembershipOrgUnit "go-wind-admin/app/admin/service/internal/data/ent/membershiporgunit"
	entMembershipPosition "go-wind-admin/app/admin/service/internal/data/ent/membershipposition"
	entMembershipRole "go-wind-admin/app/admin/service/internal/data/ent/membershiprole"
	entUser "go-wind-admin/app/admin/service/internal/data/ent/user"
	entUserPosition "go-wind-admin/app/admin/service/internal/data/ent/userposition"
	entUserRole "go-wind-admin/app/admin/service/internal/data/ent/userrole"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
)

// NewUserRepoForTest 逐字段复刻 user_repo.go 的 NewUserRepo（log 换 NopLogger），
// 并调用 init()。四个关联子仓在同一 entclient 上组装（见文件头说明）。
func NewUserRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *userRepo {
	repo := &userRepo{
		log:             bLogger.NewHelper(bLogger.NopLogger()),
		entClient:       entClient,
		mapper:          mapper.NewCopierMapper[identityV1.User, ent.User](),
		genderConverter: mapper.NewEnumTypeConverter[identityV1.User_Gender, entUser.Gender](identityV1.User_Gender_name, identityV1.User_Gender_value),
		statusConverter: mapper.NewEnumTypeConverter[identityV1.User_Status, entUser.Status](identityV1.User_Status_name, identityV1.User_Status_value),
		userRoleRepo:    testkitUserRoleRepo(entClient),
		userOrgUnitRepo: testkitUserOrgUnitRepo(entClient),
		userPositionRepo: &UserPositionRepo{
			log:       bLogger.NewHelper(bLogger.NopLogger()),
			entClient: entClient,
			statusConverter: mapper.NewEnumTypeConverter[identityV1.UserPosition_Status, entUserPosition.Status](
				identityV1.UserPosition_Status_name,
				identityV1.UserPosition_Status_value,
			),
		},
		membershipRepo: NewMembershipRepoForTest(entClient),
	}

	repo.init()

	return repo
}

// testkitUserRoleRepo 复刻 user_role_repo.go 的 NewUserRoleRepo。
func testkitUserRoleRepo(entClient *entCrud.EntClient[*ent.Client]) *UserRoleRepo {
	return &UserRoleRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.UserRole_Status, entUserRole.Status](
			permissionV1.UserRole_Status_name,
			permissionV1.UserRole_Status_value,
		),
	}
}

// NewMembershipRepoForTest 逐字段复刻 membership_repo.go 的 NewMembershipRepo
// （log 换 NopLogger；三个关联子仓由 testkit 私有构造器组装），并调用 init()。
func NewMembershipRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *MembershipRepo {
	repo := &MembershipRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[identityV1.Membership, ent.Membership](),
		statusConverter: mapper.NewEnumTypeConverter[identityV1.Membership_Status, entMembership.Status](
			identityV1.Membership_Status_name,
			identityV1.Membership_Status_value,
		),
		membershipRoleRepo:     testkitMembershipRoleRepo(entClient),
		membershipPositionRepo: testkitMembershipPositionRepo(entClient),
		membershipOrgUnitRepo:  testkitMembershipOrgUnitRepo(entClient),
	}

	repo.init()

	return repo
}

// testkitMembershipRoleRepo 复刻 membership_role_repo.go 的 NewMembershipRoleRepo。
func testkitMembershipRoleRepo(entClient *entCrud.EntClient[*ent.Client]) *MembershipRoleRepo {
	return &MembershipRoleRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.MembershipRole_Status, entMembershipRole.Status](
			permissionV1.MembershipRole_Status_name,
			permissionV1.MembershipRole_Status_value,
		),
	}
}

// testkitMembershipPositionRepo 复刻 membership_position_repo.go 的 NewMembershipPositionRepo。
func testkitMembershipPositionRepo(entClient *entCrud.EntClient[*ent.Client]) *MembershipPositionRepo {
	return &MembershipPositionRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.MembershipPosition_Status, entMembershipPosition.Status](
			identityV1.MembershipPosition_Status_name,
			identityV1.MembershipPosition_Status_value,
		),
	}
}

// testkitMembershipOrgUnitRepo 复刻 membership_org_unit_repo.go 的 NewMembershipOrgUnitRepo。
func testkitMembershipOrgUnitRepo(entClient *entCrud.EntClient[*ent.Client]) *MembershipOrgUnitRepo {
	return &MembershipOrgUnitRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.MembershipOrgUnit_Status, entMembershipOrgUnit.Status](
			identityV1.MembershipOrgUnit_Status_name,
			identityV1.MembershipOrgUnit_Status_value,
		),
	}
}