package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/user"
	"go-wind-admin/app/admin/service/internal/data/ent/userorgunit"
	"go-wind-admin/app/admin/service/internal/data/ent/userposition"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// timeNowForTest 落库时间戳（测试种子统一入口）。
func timeNowForTest() time.Time { return time.Now() }

// seedResolverUser 落一条用户（指定状态），返回用户 ID。
func seedResolverUser(t *testing.T, entClient *ent.Client, ctx context.Context, tid int64, username string, status user.Status) int64 {
	t.Helper()
	row, err := entClient.User.Create().
		SetTenantID(tid).
		SetUsername(username).
		SetStatus(status).
		SetCreatedAt(timeNowForTest()).
		Save(ctx)
	require.NoError(t, err)
	return row.ID
}

// TestWorkflowResolverRepoSqlite_ResolveOrgLeader LEADER 解析：主组织负责人命中、
// 无负责人组织继续找下一条、悬空归属跳过、无归属报错。
func TestWorkflowResolverRepoSqlite_ResolveOrgLeader(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowResolverRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	const tid = int64(5)
	const uid = int64(301)

	// 用户 301 的两条归属：
	//   - 主归属（is_primary）→ 组织 A 无负责人（走"无负责人继续下一条"分支）；
	//   - 次归属 → 组织 B 负责人是 999（命中）。
	orgA, err := entClient.Client().OrgUnit.Create().
		SetTenantID(tid).
		SetName("org-a").
		SetCreatedAt(timeNowForTest()).
		Save(ctx)
	require.NoError(t, err)
	orgB, err := entClient.Client().OrgUnit.Create().
		SetTenantID(tid).
		SetName("org-b").
		SetLeaderID(999).
		SetCreatedAt(timeNowForTest()).
		Save(ctx)
	require.NoError(t, err)

	_, err = entClient.Client().UserOrgUnit.Create().
		SetTenantID(tid).
		SetUserID(uid).
		SetOrgUnitID(orgA.ID).
		SetIsPrimary(true).
		SetStatus(userorgunit.StatusActive).
		SetCreatedAt(timeNowForTest()).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().UserOrgUnit.Create().
		SetTenantID(tid).
		SetUserID(uid).
		SetOrgUnitID(orgB.ID).
		SetIsPrimary(false).
		SetStatus(userorgunit.StatusActive).
		SetCreatedAt(timeNowForTest()).
		Save(ctx)
	require.NoError(t, err)

	leader, err := repo.ResolveOrgLeader(ctx, tid, uid)
	require.NoError(t, err, "次归属组织负责人应命中")
	require.Equal(t, int64(999), leader)

	// 悬空归属（组织行不存在）：跳过后无有效归属 → 报错。
	_, err = entClient.Client().UserOrgUnit.Create().
		SetTenantID(tid).
		SetUserID(302).
		SetOrgUnitID(999999).
		SetIsPrimary(true).
		SetStatus(userorgunit.StatusActive).
		SetCreatedAt(timeNowForTest()).
		Save(ctx)
	require.NoError(t, err)
	_, err = repo.ResolveOrgLeader(ctx, tid, 302)
	require.Error(t, err, "悬空归属应回落为 no org leader found")

	// 无任何归属 → 报错。
	_, err = repo.ResolveOrgLeader(ctx, tid, 303)
	require.Error(t, err, "无归属用户应报错")

	// 他租户不可见。
	_, err = repo.ResolveOrgLeader(ctx, 6, uid)
	require.Error(t, err, "他租户不应解析到本租户组织")
}

// TestWorkflowResolverRepoSqlite_ResolveRoleUsers ROLE 解析：成员去重、零值剔除、
// 空成员报错；ResolveRoleIDByCode 命中与未命中。
func TestWorkflowResolverRepoSqlite_ResolveRoleUsers(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowResolverRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	const tid = int64(5)

	// 空成员 → 报错。
	_, err := repo.ResolveRoleUsers(ctx, tid, 10)
	require.Error(t, err, "角色无成员应报错")

	// 成员 1/0/2 → 剔除 0 → [1,2]（userrole 表有 (tenant,user,role) 唯一索引，
	// 重复成员在库层被拦，repo 的 seen 去重兜底零值剔除）。
	for _, uid := range []int64{1, 0, 2} {
		_, err = entClient.Client().UserRole.Create().
			SetTenantID(tid).
			SetRoleID(10).
			SetUserID(uid).
			Save(ctx)
		require.NoError(t, err)
	}
	members, err := repo.ResolveRoleUsers(ctx, tid, 10)
	require.NoError(t, err)
	require.Len(t, members, 2, "零值成员应被剔除")
	require.ElementsMatch(t, []int64{1, 2}, members)

	// ResolveRoleIDByCode：命中。
	roleRow, err := entClient.Client().Role.Create().
		SetTenantID(tid).
		SetName("审批组").
		SetCode("approver-group").
		Save(ctx)
	require.NoError(t, err)
	roleID, err := repo.ResolveRoleIDByCode(ctx, tid, "approver-group")
	require.NoError(t, err)
	require.Equal(t, int64(roleRow.ID), roleID)

	// 未命中 → (0, nil)。
	roleID, err = repo.ResolveRoleIDByCode(ctx, tid, "no-such-code")
	require.NoError(t, err, "查无此编码应返回 (0, nil)")
	require.Zero(t, roleID)
}

// TestWorkflowResolverRepoSqlite_UsernamesAndActive 批量姓名解析与在职校验。
func TestWorkflowResolverRepoSqlite_UsernamesAndActive(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowResolverRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	const tid = int64(5)

	u1 := seedResolverUser(t, entClient.Client(), ctx, tid, "zhangsan", user.StatusNormal)
	u2 := seedResolverUser(t, entClient.Client(), ctx, tid, "lisi", user.StatusNormal)
	u3 := seedResolverUser(t, entClient.Client(), ctx, tid, "wangwu", user.StatusDisabled)

	// 空输入 → 空 map。
	names, err := repo.ResolveUsernames(ctx, tid, nil)
	require.NoError(t, err)
	require.Empty(t, names)

	names, err = repo.ResolveUsernames(ctx, tid, []int64{u1, u2, u3, 999999})
	require.NoError(t, err, "查不到的用户不应报错")
	require.Len(t, names, 3)
	require.Equal(t, "zhangsan", names[u1])
	require.Equal(t, "lisi", names[u2])
	require.Equal(t, "wangwu", names[u3], "禁用用户姓名仍可解析（列表展示回填）")
	require.NotContains(t, names, int64(999999))

	// UserIsActive：0 → (false, nil)；Normal → true；Disabled → false。
	active, err := repo.UserIsActive(ctx, tid, 0)
	require.NoError(t, err)
	require.False(t, active)

	active, err = repo.UserIsActive(ctx, tid, u1)
	require.NoError(t, err)
	require.True(t, active, "Normal 用户应判定在职")

	active, err = repo.UserIsActive(ctx, tid, u3)
	require.NoError(t, err)
	require.False(t, active, "Disabled 用户应判定不在职")

	// 他租户用户不可见。
	active, err = repo.UserIsActive(ctx, 6, u1)
	require.NoError(t, err)
	require.False(t, active, "跨租户用户应判定不可用")
}

// TestWorkflowResolverRepoSqlite_PositionHolders POSITION 解析：在职持有人、
// 非 ACTIVE 状态剔除、无人报错。
func TestWorkflowResolverRepoSqlite_PositionHolders(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowResolverRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	const tid = int64(5)

	// 无人持有 → 报错。
	_, err := repo.ResolvePositionHolders(ctx, tid, 7)
	require.Error(t, err)

	// 持有人 1/2 在职，3 休假（LEAVE，剔除）。
	for _, tc := range []struct {
		uid    int64
		status userposition.Status
	}{
		{1, userposition.StatusActive},
		{2, userposition.StatusActive},
		{3, userposition.StatusLeave},
	} {
		_, err = entClient.Client().UserPosition.Create().
			SetTenantID(tid).
			SetPositionID(7).
			SetUserID(tc.uid).
			SetStatus(tc.status).
			Save(ctx)
		require.NoError(t, err)
	}

	holders, err := repo.ResolvePositionHolders(ctx, tid, 7)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{1, 2}, holders, "非 ACTIVE 状态应被剔除")

	// 他租户持有不计。
	_, err = entClient.Client().UserPosition.Create().
		SetTenantID(6).
		SetPositionID(7).
		SetUserID(8).
		Save(ctx)
	require.NoError(t, err)
	holders, err = repo.ResolvePositionHolders(ctx, tid, 7)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{1, 2}, holders, "他租户持有人不应计入")
}
