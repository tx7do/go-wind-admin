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
	entMembershipPosition "go-wind-admin/app/admin/service/internal/data/ent/membershipposition"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newMembershipPositionRepoSqlite 用 enttest helper 构造一个可直接做关联 CRUD 的 MembershipPositionRepo。
// 白盒构造逐字段复刻 NewMembershipPositionRepo 的初始化（仅 log 换 NopLogger、entClient 换测试 client）。
func newMembershipPositionRepoSqlite(t *testing.T) *MembershipPositionRepo {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	return &MembershipPositionRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.MembershipPosition_Status, entMembershipPosition.Status](
			identityV1.MembershipPosition_Status_name,
			identityV1.MembershipPosition_Status_value,
		),
	}
}

// TestMembershipPositionRepoSqlite_AssignListAndClean 覆盖 MembershipPositionRepo 的关联生命周期：
// AssignMembershipPositions（写入）→ ent client 直查确认落库 →
// ListPositionIDs/ListMembershipIDs（正反向查询）→ CleanRelationsByMembershipID（清理）→ 计数归零。
func TestMembershipPositionRepoSqlite_AssignListAndClean(t *testing.T) {
	repo := newMembershipPositionRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		testMembershipID = int64(8301)
		testPosA         = int64(9301)
		testPosB         = int64(9302)
	)

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	// 无论断言成败都释放事务连接：Commit 成功后 Rollback 返回 ErrTxDone 被忽略；
	// 断言失败（Goexit）时回滚，避免残留写锁阻塞后续测试。
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipPositions(ctx, tx, testMembershipID, []*identityV1.MembershipPosition{
		{
			MembershipId: trans.Ptr(testMembershipID),
			PositionId:   trans.Ptr(testPosA),
			Status:       trans.Ptr(identityV1.MembershipPosition_ACTIVE),
		},
		{
			MembershipId: trans.Ptr(testMembershipID),
			PositionId:   trans.Ptr(testPosB),
			Status:       trans.Ptr(identityV1.MembershipPosition_ACTIVE),
		},
	}), "批量分配两条成员-岗位关联应成功")
	require.NoError(t, tx.Commit())

	// ent client 直查：两条关联确实落库
	rowCount, err := repo.entClient.Client().MembershipPosition.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, rowCount, "sys_membership_positions 应有 2 条关联记录")

	// 正向：按成员列出岗位 ID
	positionIDs, err := repo.ListPositionIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{testPosA, testPosB}, positionIDs, "按成员查询应返回两条关联的岗位 ID")

	// 反向：按岗位列出成员 ID（含多岗位批量变体，按岗位逐个收集不去重）
	membershipIDs, err := repo.ListMembershipIDs(ctx, testPosA, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testMembershipID}, membershipIDs, "按岗位查询应返回关联的成员 ID")
	membershipIDsByPositions, err := repo.ListMembershipIDsByPositionIDs(ctx, []int64{testPosA, testPosB}, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testMembershipID, testMembershipID}, membershipIDsByPositions, "按岗位列表查询应每岗位各返回一份关联")

	// 清理：按成员删除全部关联
	tx2, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.CleanRelationsByMembershipID(ctx, tx2, testMembershipID))
	require.NoError(t, tx2.Commit())

	rowCount, err = repo.entClient.Client().MembershipPosition.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, rowCount, "清理后 sys_membership_positions 计数应归零")

	empty, err := repo.ListPositionIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Empty(t, empty, "清理后按成员查询应无岗位 ID")
}

// TestMembershipPositionRepoSqlite_RemoveAndCleanByPosition 验证
// RemovePositionsFromMembership 的单向解除语义与按岗位清理路径。
func TestMembershipPositionRepoSqlite_RemoveAndCleanByPosition(t *testing.T) {
	repo := newMembershipPositionRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		testMembershipID = int64(8302)
		testPosA         = int64(9303)
		testPosB         = int64(9304)
	)

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipPositions(ctx, tx, testMembershipID, []*identityV1.MembershipPosition{
		{MembershipId: trans.Ptr(testMembershipID), PositionId: trans.Ptr(testPosA), Status: trans.Ptr(identityV1.MembershipPosition_ACTIVE)},
		{MembershipId: trans.Ptr(testMembershipID), PositionId: trans.Ptr(testPosB), Status: trans.Ptr(identityV1.MembershipPosition_ACTIVE)},
	}))
	require.NoError(t, tx.Commit())

	// 单向解除 posA：仅剩 posB
	require.NoError(t, repo.RemovePositionsFromMembership(ctx, testMembershipID, []int64{testPosA}))

	positionIDs, err := repo.ListPositionIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testPosB}, positionIDs, "解除后应仅保留未被移除的关联")

	// 按岗位清理：posB 的关联被整体删除
	tx2, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.CleanRelationsByPositionIDs(ctx, tx2, []int64{testPosB}))
	require.NoError(t, tx2.Commit())

	rowCount, err := repo.entClient.Client().MembershipPosition.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, rowCount, "按岗位清理后 sys_membership_positions 计数应归零")
}

// TestMembershipPositionRepoSqlite_ExcludeExpired 验证 ListPositionIDs/ListMembershipIDs 的
// excludeExpired 语义：过期（end_at 早于当前时刻）的关联在过滤后被排除。
func TestMembershipPositionRepoSqlite_ExcludeExpired(t *testing.T) {
	repo := newMembershipPositionRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		testMembershipID = int64(8303)
		testPosOK        = int64(9305)
		testPosExp       = int64(9306)
	)

	past := timestamppb.New(time.Now().Add(-1 * time.Hour))

	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipPositions(ctx, tx, testMembershipID, []*identityV1.MembershipPosition{
		{MembershipId: trans.Ptr(testMembershipID), PositionId: trans.Ptr(testPosOK), Status: trans.Ptr(identityV1.MembershipPosition_ACTIVE)},
		{MembershipId: trans.Ptr(testMembershipID), PositionId: trans.Ptr(testPosExp), Status: trans.Ptr(identityV1.MembershipPosition_ACTIVE), EndAt: past},
	}))
	require.NoError(t, tx.Commit())

	// 不过滤：两条都可见
	all, err := repo.ListPositionIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Len(t, all, 2, "不过滤时应返回全部 2 条关联")

	// 过滤过期：仅剩未过期那条
	active, err := repo.ListPositionIDs(ctx, testMembershipID, true)
	require.NoError(t, err)
	require.Equal(t, []int64{testPosOK}, active, "过滤过期后应仅返回未过期关联")

	// 反向过滤同理
	activeMemberships, err := repo.ListMembershipIDs(ctx, testPosExp, true)
	require.NoError(t, err)
	require.Empty(t, activeMemberships, "过期岗位在过滤后的反向查询中不应出现")

	// 收尾清理
	tx2, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, tx2, []int64{testMembershipID}))
	require.NoError(t, tx2.Commit())

	rowCount, err := repo.entClient.Client().MembershipPosition.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, rowCount, "清理后 sys_membership_positions 计数应归零")
}

// TestMembershipPositionRepoSqlite_GuardsAndCleanByPositionID 验证零值/空集早退守卫
// 与此前未覆盖的单岗位清理路径（CleanRelationsByPositionID，非零 ID 真实删除）。
func TestMembershipPositionRepoSqlite_GuardsAndCleanByPositionID(t *testing.T) {
	repo := newMembershipPositionRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 零值/空集早退：不触库、不报错（tx 传 nil 以证早退发生在使用 tx 之前）
	require.NoError(t, repo.CleanRelationsByMembershipID(ctx, nil, 0), "membershipID=0 应直接返回")
	require.NoError(t, repo.CleanRelationsByMembershipIDs(ctx, nil, nil), "空 membership 集合应直接返回")
	require.NoError(t, repo.CleanRelationsByPositionID(ctx, nil, 0), "positionID=0 应直接返回")
	require.NoError(t, repo.CleanRelationsByPositionIDs(ctx, nil, []int64{}), "空岗位集合应直接返回")
	require.NoError(t, repo.RemovePositionsFromMembership(ctx, 0, []int64{9301}), "membershipID=0 应直接返回")
	require.NoError(t, repo.RemovePositionsFromMembership(ctx, 8301, nil), "空 ids 应直接返回")
	require.NoError(t, repo.AssignMembershipPositions(ctx, nil, 0, []*identityV1.MembershipPosition{
		{MembershipId: trans.Ptr(int64(8301)), PositionId: trans.Ptr(int64(9301))},
	}), "membershipID=0 的分配应直接返回")

	positionIDs, err := repo.ListPositionIDs(ctx, 0, false)
	require.NoError(t, err)
	require.Empty(t, positionIDs, "membershipID=0 应返回空集")

	membershipIDs, err := repo.ListMembershipIDs(ctx, 0, false)
	require.NoError(t, err)
	require.Empty(t, membershipIDs, "positionID=0 应返回空集")

	byPositions, err := repo.ListMembershipIDsByPositionIDs(ctx, nil, false)
	require.NoError(t, err)
	require.Nil(t, byPositions, "空岗位集合应返回 nil")

	// 单岗位清理：两个岗位各挂一条关联，按岗位甲清理后仅剩岗位乙
	const (
		testMembershipID = int64(8501)
		testPosA         = int64(9501)
		testPosB         = int64(9502)
	)
	tx, err := repo.entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	require.NoError(t, repo.AssignMembershipPositions(ctx, tx, testMembershipID, []*identityV1.MembershipPosition{
		{MembershipId: trans.Ptr(testMembershipID), PositionId: trans.Ptr(testPosA), Status: trans.Ptr(identityV1.MembershipPosition_ACTIVE)},
		{MembershipId: trans.Ptr(testMembershipID), PositionId: trans.Ptr(testPosB), Status: trans.Ptr(identityV1.MembershipPosition_ACTIVE)},
	}))
	require.NoError(t, repo.CleanRelationsByPositionID(ctx, tx, testPosA), "按单岗位清理应成功")
	require.NoError(t, tx.Commit())

	positionIDs, err = repo.ListPositionIDs(ctx, testMembershipID, false)
	require.NoError(t, err)
	require.Equal(t, []int64{testPosB}, positionIDs, "单岗位清理后应仅剩另一岗位的关联")
}

// TestNewMembershipPositionRepo 覆盖生产构造器：经 bootstrap 测试上下文真实装配，
// 并以一次零依赖读操作验证装配可用。
func TestNewMembershipPositionRepo(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, bLogger.NopLogger())
	repo := NewMembershipPositionRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	ids, err := repo.ListPositionIDs(ctx, 0, false)
	require.NoError(t, err, "生产构造器装配的 repo 应可读库")
	require.Empty(t, ids, "零 ID 查询应返回空集")
}
