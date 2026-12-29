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

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	entMembershipOrgUnit "go-wind-admin/app/admin/service/internal/data/ent/membershiporgunit"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newMembershipOrgUnitRepoSqlite 用 enttest helper 构造一个可直接做关联 CRUD 的 MembershipOrgUnitRepo。
// 白盒构造逐字段复刻 NewMembershipOrgUnitRepo 的初始化（仅 log 换 NopLogger、entClient 换测试 client）。
func newMembershipOrgUnitRepoSqlite(t *testing.T) *MembershipOrgUnitRepo {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	return &MembershipOrgUnitRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.MembershipOrgUnit_Status, entMembershipOrgUnit.Status](
			identityV1.MembershipOrgUnit_Status_name,
			identityV1.MembershipOrgUnit_Status_value,
		),
	}
}

// TestMembershipOrgUnitRepoSqlite_AssignListAndClean 覆盖 MembershipOrgUnitRepo 的关联生命周期：
// AssignMembershipOrgUnits（写入）→ ent client 直查确认落库 →
// ListOrgUnitIDs/ListMembershipIDs（正反向查询）→ CleanRelationsByMembershipID（清理）→ 计数归零。
func TestMembershipOrgUnitRepoSqlite_AssignListAndClean(t *testing.T) {
	repo := newMembershipOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		testMembershipID = int64(8201)
		testUnitA        = int64(9201)
		testUnitB        = int64(9202)
	)

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	// 无论断言成败都释放事务连接：Commit 成功后 Rollback 返回 ErrTxDone 被忽略；
	// 断言失败（Goexit）时回滚，避免残留写锁阻塞后续测试。
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipOrgUnits(ctx, tx, testMembershipID, []*identityV1.MembershipOrgUnit{
		{
			MembershipId: trans.Ptr(testMembershipID),
			OrgUnitId:    trans.Ptr(testUnitA),
			IsPrimary:    trans.Ptr(false),
			Status:       trans.Ptr(identityV1.MembershipOrgUnit_ACTIVE),
		},
		{
			MembershipId: trans.Ptr(testMembershipID),
			OrgUnitId:    trans.Ptr(testUnitB),
			IsPrimary:    trans.Ptr(true),
			Status:       trans.Ptr(identityV1.MembershipOrgUnit_ACTIVE),
		},
	}), "批量分配两条成员-单元关联应成功")
	require.NoError(t, tx.Commit())

	// ent client 直查：两条关联确实落库
	rowCount, err := repo.entClient.Client().MembershipOrgUnit.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, rowCount, "sys_membership_org_units 应有 2 条关联记录")

	// 正向：按成员列出单元 ID
	unitIDs, err := repo.ListOrgUnitIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{testUnitA, testUnitB}, unitIDs, "按成员查询应返回两条关联的单元 ID")

	// 反向：按单元列出成员 ID（含多单元批量变体，按单元逐个收集不去重）
	membershipIDs, err := repo.ListMembershipIDs(ctx, testUnitA, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testMembershipID}, membershipIDs, "按单元查询应返回关联的成员 ID")
	membershipIDsByUnits, err := repo.ListMembershipIDsByOrgUnitIDs(ctx, []int64{testUnitA, testUnitB}, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testMembershipID, testMembershipID}, membershipIDsByUnits, "按单元列表查询应每单元各返回一份关联")

	// 清理：按成员删除全部关联
	tx2, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.CleanRelationsByMembershipID(ctx, tx2, testMembershipID))
	require.NoError(t, tx2.Commit())

	rowCount, err = repo.entClient.Client().MembershipOrgUnit.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, rowCount, "清理后 sys_membership_org_units 计数应归零")

	empty, err := repo.ListOrgUnitIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Empty(t, empty, "清理后按成员查询应无单元 ID")
}

// TestMembershipOrgUnitRepoSqlite_RemoveAndCleanByOrgUnit 验证
// RemoveOrgUnitsFromMembership 的单向解除语义与按单元清理路径。
func TestMembershipOrgUnitRepoSqlite_RemoveAndCleanByOrgUnit(t *testing.T) {
	repo := newMembershipOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		testMembershipID = int64(8202)
		testUnitA        = int64(9203)
		testUnitB        = int64(9204)
	)

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipOrgUnits(ctx, tx, testMembershipID, []*identityV1.MembershipOrgUnit{
		// 两行 is_primary 取不同值：sys_membership_org_units 上 (tenant_id, membership_id, is_primary)
		// 是唯一索引，同主键的两行会被唯一约束拒绝。
		{MembershipId: trans.Ptr(testMembershipID), OrgUnitId: trans.Ptr(testUnitA), IsPrimary: trans.Ptr(false), Status: trans.Ptr(identityV1.MembershipOrgUnit_ACTIVE)},
		{MembershipId: trans.Ptr(testMembershipID), OrgUnitId: trans.Ptr(testUnitB), IsPrimary: trans.Ptr(true), Status: trans.Ptr(identityV1.MembershipOrgUnit_ACTIVE)},
	}))
	require.NoError(t, tx.Commit())

	// 单向解除 unitA：仅剩 unitB
	require.NoError(t, repo.RemoveOrgUnitsFromMembership(ctx, testMembershipID, []int64{testUnitA}))

	unitIDs, err := repo.ListOrgUnitIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testUnitB}, unitIDs, "解除后应仅保留未被移除的关联")

	// 按单元清理：unitB 的关联被整体删除
	tx2, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.CleanRelationsByOrgUnitIDs(ctx, tx2, []int64{testUnitB}))
	require.NoError(t, tx2.Commit())

	rowCount, err := repo.entClient.Client().MembershipOrgUnit.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, rowCount, "按单元清理后 sys_membership_org_units 计数应归零")
}

// TestMembershipOrgUnitRepoSqlite_ExcludeExpired 验证 ListOrgUnitIDs/ListMembershipIDs 的
// excludeExpired 语义：过期（end_at 早于当前时刻）的关联在过滤后被排除。
func TestMembershipOrgUnitRepoSqlite_ExcludeExpired(t *testing.T) {
	repo := newMembershipOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		testMembershipID = int64(8203)
		testUnitOK       = int64(9205)
		testUnitExp      = int64(9206)
	)

	past := timestamppb.New(time.Now().Add(-1 * time.Hour))

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipOrgUnits(ctx, tx, testMembershipID, []*identityV1.MembershipOrgUnit{
		// 同上：is_primary 取不同值以满足唯一索引。
		{MembershipId: trans.Ptr(testMembershipID), OrgUnitId: trans.Ptr(testUnitOK), IsPrimary: trans.Ptr(false), Status: trans.Ptr(identityV1.MembershipOrgUnit_ACTIVE)},
		{MembershipId: trans.Ptr(testMembershipID), OrgUnitId: trans.Ptr(testUnitExp), IsPrimary: trans.Ptr(true), Status: trans.Ptr(identityV1.MembershipOrgUnit_ACTIVE), EndAt: past},
	}))
	require.NoError(t, tx.Commit())

	// 不过滤：两条都可见
	all, err := repo.ListOrgUnitIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Len(t, all, 2, "不过滤时应返回全部 2 条关联")

	// 过滤过期：仅剩未过期那条
	active, err := repo.ListOrgUnitIDs(ctx, testMembershipID, true)
	require.NoError(t, err)
	require.Equal(t, []int64{testUnitOK}, active, "过滤过期后应仅返回未过期关联")

	// 反向过滤同理
	activeMemberships, err := repo.ListMembershipIDs(ctx, testUnitExp, true)
	require.NoError(t, err)
	require.Empty(t, activeMemberships, "过期单元在过滤后的反向查询中不应出现")

	// 收尾清理
	tx2, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, tx2, []int64{testMembershipID}))
	require.NoError(t, tx2.Commit())

	rowCount, err := repo.entClient.Client().MembershipOrgUnit.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, rowCount, "清理后 sys_membership_org_units 计数应归零")
}

// TestMembershipOrgUnitRepoSqlite_GuardsAndCleanByOrgUnitID 验证零值/空集早退守卫
// 与此前未覆盖的单单元清理路径（CleanRelationsByOrgUnitID，非零 ID 真实删除）。
func TestMembershipOrgUnitRepoSqlite_GuardsAndCleanByOrgUnitID(t *testing.T) {
	repo := newMembershipOrgUnitRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 零值/空集早退：不触库、不报错（tx 传 nil 以证早退发生在使用 tx 之前）
	require.NoError(t, repo.CleanRelationsByMembershipID(ctx, nil, 0), "membershipID=0 应直接返回")
	require.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, nil, nil), "空 membership 集合应直接返回")
	require.NoError(t, repo.CleanRelationsByOrgUnitID(ctx, nil, 0), "orgUnitID=0 应直接返回")
	require.NoError(t, repo.CleanRelationsByOrgUnitIDs(ctx, nil, []int64{}), "空单元集合应直接返回")
	require.NoError(t, repo.RemoveOrgUnitsFromMembership(ctx, 0, []int64{9201}), "membershipID=0 应直接返回")
	require.NoError(t, repo.RemoveOrgUnitsFromMembership(ctx, 8201, nil), "空 ids 应直接返回")
	require.NoError(t, repo.AssignMembershipOrgUnits(ctx, nil, 0, []*identityV1.MembershipOrgUnit{
		{MembershipId: trans.Ptr(int64(8201)), OrgUnitId: trans.Ptr(int64(9201))},
	}), "membershipID=0 的分配应直接返回")

	unitIDs, err := repo.ListOrgUnitIDs(ctx, 0, false)
	require.NoError(t, err)
	require.Empty(t, unitIDs, "membershipID=0 应返回空集")

	membershipIDs, err := repo.ListMembershipIDs(ctx, 0, false)
	require.NoError(t, err)
	require.Empty(t, membershipIDs, "orgUnitID=0 应返回空集")

	byUnits, err := repo.ListMembershipIDsByOrgUnitIDs(ctx, nil, false)
	require.NoError(t, err)
	require.Nil(t, byUnits, "空单元集合应返回 nil")

	// 单单元清理：两个单元各挂一条关联，按 unitA 清理后仅剩 unitB
	const (
		testMembershipID = int64(8401)
		testUnitA        = int64(9401)
		testUnitB        = int64(9402)
	)
	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipOrgUnits(ctx, tx, testMembershipID, []*identityV1.MembershipOrgUnit{
		{MembershipId: trans.Ptr(testMembershipID), OrgUnitId: trans.Ptr(testUnitA), IsPrimary: trans.Ptr(false), Status: trans.Ptr(identityV1.MembershipOrgUnit_ACTIVE)},
		{MembershipId: trans.Ptr(testMembershipID), OrgUnitId: trans.Ptr(testUnitB), IsPrimary: trans.Ptr(true), Status: trans.Ptr(identityV1.MembershipOrgUnit_ACTIVE)},
	}))
	require.NoError(t, repo.CleanRelationsByOrgUnitID(ctx, tx, testUnitA), "按单单元清理应成功")
	require.NoError(t, tx.Commit())

	unitIDs, err = repo.ListOrgUnitIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testUnitB}, unitIDs, "单单元清理后应仅剩另一单元的关联")
}

// TestNewMembershipOrgUnitRepo 覆盖生产构造器：经 bootstrap 测试上下文真实装配，
// 并以一次零依赖读操作验证装配可用。
func TestNewMembershipOrgUnitRepo(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, bLogger.NopLogger())
	repo := NewMembershipOrgUnitRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	ids, err := repo.ListOrgUnitIDs(ctx, 0, false)
	require.NoError(t, err, "生产构造器装配的 repo 应可读库")
	require.Empty(t, ids, "零 ID 查询应返回空集")
}
