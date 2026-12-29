package data

import (
	"context"
	"testing"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/timestamppb"

	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
	entMembershipRole "go-wind-admin/app/admin/service/internal/data/ent/membershiprole"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newMembershipRoleRepoSqlite 用 enttest helper 构造一个可直接做关联 CRUD 的 MembershipRoleRepo。
// 白盒构造逐字段复刻 NewMembershipRoleRepo 的初始化（仅 log 换 NopLogger、entClient 换测试 client）。
func newMembershipRoleRepoSqlite(t *testing.T) *MembershipRoleRepo {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	return &MembershipRoleRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.MembershipRole_Status, entMembershipRole.Status](
			permissionV1.MembershipRole_Status_name,
			permissionV1.MembershipRole_Status_value,
		),
	}
}

// TestMembershipRoleRepoSqlite_AssignListAndClean 覆盖 MembershipRoleRepo 的关联生命周期：
// AssignMembershipRoles（写入）→ ent client 直查确认落库 →
// ListRoleIDs/ListMembershipIDs（正反向查询）→ CleanRelationsByMembershipID（清理）→ 计数归零。
func TestMembershipRoleRepoSqlite_AssignListAndClean(t *testing.T) {
	repo := newMembershipRoleRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		testMembershipID = int64(8101)
		testRoleA        = int64(9101)
		testRoleB        = int64(9102)
	)

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	// 无论断言成败都释放事务连接：Commit 成功后 Rollback 返回 ErrTxDone 被忽略；
	// 断言失败（Goexit）时回滚，避免残留写锁阻塞后续测试。
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipRoles(ctx, tx, testMembershipID, []*permissionV1.MembershipRole{
		{
			MembershipId: trans.Ptr(testMembershipID),
			RoleId:       trans.Ptr(testRoleA),
			Status:       trans.Ptr(permissionV1.MembershipRole_ACTIVE),
		},
		{
			MembershipId: trans.Ptr(testMembershipID),
			RoleId:       trans.Ptr(testRoleB),
			Status:       trans.Ptr(permissionV1.MembershipRole_ACTIVE),
		},
	}), "批量分配两条成员-角色关联应成功")
	require.NoError(t, tx.Commit())

	// ent client 直查：两条关联确实落库
	rowCount, err := repo.entClient.Client().MembershipRole.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, rowCount, "sys_membership_roles 应有 2 条关联记录")

	// 正向：按成员列出角色 ID
	roleIDs, err := repo.ListRoleIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{testRoleA, testRoleB}, roleIDs, "按成员查询应返回两条关联的角色 ID")

	// 反向：按角色列出成员 ID（含多角色批量变体，按角色逐个收集不去重）
	membershipIDs, err := repo.ListMembershipIDs(ctx, testRoleA, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testMembershipID}, membershipIDs, "按角色查询应返回关联的成员 ID")
	membershipIDsByRoles, err := repo.ListMembershipIDsByRoleIDs(ctx, []int64{testRoleA, testRoleB}, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testMembershipID, testMembershipID}, membershipIDsByRoles, "按角色列表查询应每角色各返回一份关联")

	// 清理：按成员删除全部关联
	tx2, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.CleanRelationsByMembershipID(ctx, tx2, testMembershipID))
	require.NoError(t, tx2.Commit())

	rowCount, err = repo.entClient.Client().MembershipRole.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, rowCount, "清理后 sys_membership_roles 计数应归零")

	empty, err := repo.ListRoleIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Empty(t, empty, "清理后按成员查询应无角色 ID")
}

// TestMembershipRoleRepoSqlite_RemoveRolesFromMembership 验证 RemoveRolesFromMembership
// 的单向解除语义与按角色清理路径。
func TestMembershipRoleRepoSqlite_RemoveRolesFromMembership(t *testing.T) {
	repo := newMembershipRoleRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		testMembershipID = int64(8102)
		testRoleA        = int64(9103)
		testRoleB        = int64(9104)
	)

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipRoles(ctx, tx, testMembershipID, []*permissionV1.MembershipRole{
		{MembershipId: trans.Ptr(testMembershipID), RoleId: trans.Ptr(testRoleA), Status: trans.Ptr(permissionV1.MembershipRole_ACTIVE)},
		{MembershipId: trans.Ptr(testMembershipID), RoleId: trans.Ptr(testRoleB), Status: trans.Ptr(permissionV1.MembershipRole_ACTIVE)},
	}))
	require.NoError(t, tx.Commit())

	// 单向解除 roleA：仅剩 roleB
	require.NoError(t, repo.RemoveRolesFromMembership(ctx, testMembershipID, []int64{testRoleA}))

	roleIDs, err := repo.ListRoleIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testRoleB}, roleIDs, "解除后应仅保留未被移除的关联")

	// 按角色清理：roleB 的关联被整体删除
	tx2, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.CleanRelationsByRoleIDs(ctx, tx2, []int64{testRoleB}))
	require.NoError(t, tx2.Commit())

	rowCount, err := repo.entClient.Client().MembershipRole.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, rowCount, "按角色清理后 sys_membership_roles 计数应归零")
}

// TestMembershipRoleRepoSqlite_ExcludeExpired 验证 ListRoleIDs/ListMembershipIDs 的
// excludeExpired 语义：过期（end_at 早于当前时刻）的关联在过滤后被排除。
func TestMembershipRoleRepoSqlite_ExcludeExpired(t *testing.T) {
	repo := newMembershipRoleRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		testMembershipID = int64(8103)
		testRoleOK       = int64(9105)
		testRoleExp      = int64(9106)
	)

	past := timestamppb.New(time.Now().Add(-1 * time.Hour))

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipRoles(ctx, tx, testMembershipID, []*permissionV1.MembershipRole{
		{MembershipId: trans.Ptr(testMembershipID), RoleId: trans.Ptr(testRoleOK), Status: trans.Ptr(permissionV1.MembershipRole_ACTIVE)},
		{MembershipId: trans.Ptr(testMembershipID), RoleId: trans.Ptr(testRoleExp), Status: trans.Ptr(permissionV1.MembershipRole_ACTIVE), EndAt: past},
	}))
	require.NoError(t, tx.Commit())

	// 不过滤：两条都可见
	all, err := repo.ListRoleIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Len(t, all, 2, "不过滤时应返回全部 2 条关联")

	// 过滤过期：仅剩未过期那条
	active, err := repo.ListRoleIDs(ctx, testMembershipID, true)
	require.NoError(t, err)
	require.Equal(t, []int64{testRoleOK}, active, "过滤过期后应仅返回未过期关联")

	// 反向过滤同理
	activeMemberships, err := repo.ListMembershipIDs(ctx, testRoleExp, true)
	require.NoError(t, err)
	require.Empty(t, activeMemberships, "过期角色在过滤后的反向查询中不应出现")

	// 收尾清理
	tx2, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, tx2, []int64{testMembershipID}))
	require.NoError(t, tx2.Commit())

	rowCount, err := repo.entClient.Client().MembershipRole.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, rowCount, "清理后 sys_membership_roles 计数应归零")
}

// TestMembershipRoleRepoSqlite_GuardsAndCleanByRoleID 验证零值/空集早退守卫
// 与此前未覆盖的单角色清理路径（CleanRelationsByRoleID，非零 ID 真实删除）。
func TestMembershipRoleRepoSqlite_GuardsAndCleanByRoleID(t *testing.T) {
	repo := newMembershipRoleRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 零值/空集早退：不触库、不报错（tx 传 nil 以证早退发生在使用 tx 之前）
	require.NoError(t, repo.CleanRelationsByMembershipID(ctx, nil, 0), "membershipID=0 应直接返回")
	require.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, nil, nil), "空 membership 集合应直接返回")
	require.NoError(t, repo.CleanRelationsByRoleID(ctx, nil, 0), "roleID=0 应直接返回")
	require.NoError(t, repo.CleanRelationsByRoleIDs(ctx, nil, []int64{}), "空角色集合应直接返回")
	require.NoError(t, repo.RemoveRolesFromMembership(ctx, 0, []int64{9601}), "membershipID=0 应直接返回")
	require.NoError(t, repo.RemoveRolesFromMembership(ctx, 8601, nil), "空 ids 应直接返回")
	require.NoError(t, repo.AssignMembershipRoles(ctx, nil, 0, []*permissionV1.MembershipRole{
		{MembershipId: trans.Ptr(int64(8601)), RoleId: trans.Ptr(int64(9601))},
	}), "membershipID=0 的分配应直接返回")

	roleIDs, err := repo.ListRoleIDs(ctx, 0, false)
	require.NoError(t, err)
	require.Empty(t, roleIDs, "membershipID=0 应返回空集")

	membershipIDs, err := repo.ListMembershipIDs(ctx, 0, false)
	require.NoError(t, err)
	require.Empty(t, membershipIDs, "roleID=0 应返回空集")

	byRoles, err := repo.ListMembershipIDsByRoleIDs(ctx, nil, false)
	require.NoError(t, err)
	require.Nil(t, byRoles, "空角色集合应返回 nil")

	// 单角色清理：两个角色各挂一条关联，按角色甲清理后仅剩角色乙
	const (
		testMembershipID = int64(8602)
		testRoleA        = int64(9603)
		testRoleB        = int64(9604)
	)
	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipRoles(ctx, tx, testMembershipID, []*permissionV1.MembershipRole{
		{MembershipId: trans.Ptr(testMembershipID), RoleId: trans.Ptr(testRoleA), Status: trans.Ptr(permissionV1.MembershipRole_ACTIVE)},
		{MembershipId: trans.Ptr(testMembershipID), RoleId: trans.Ptr(testRoleB), Status: trans.Ptr(permissionV1.MembershipRole_ACTIVE)},
	}))
	require.NoError(t, repo.CleanRelationsByRoleID(ctx, tx, testRoleA), "按单角色清理应成功")
	require.NoError(t, tx.Commit())

	roleIDs, err = repo.ListRoleIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testRoleB}, roleIDs, "单角色清理后应仅剩另一角色的关联")
}

// TestNewMembershipRoleRepo 覆盖生产构造器：经 bootstrap 测试上下文真实装配，
// 并以一次零依赖读操作验证装配可用。
func TestNewMembershipRoleRepo(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, bLogger.NopLogger())
	repo := NewMembershipRoleRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	ids, err := repo.ListRoleIDs(ctx, 0, false)
	require.NoError(t, err, "生产构造器装配的 repo 应可读库")
	require.Empty(t, ids, "零 ID 查询应返回空集")
}
