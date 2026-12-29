package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	entLoginAuditLog "go-wind-admin/app/admin/service/internal/data/ent/loginauditlog"
	entOperationAuditLog "go-wind-admin/app/admin/service/internal/data/ent/operationauditlog"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newDashboardRepoSqlite 用 enttest helper 构造 DashboardRepo，
// 逐字段复刻 NewDashboardRepo（log 换 NopLogger；该 repo 无 init()）。
func newDashboardRepoSqlite(t *testing.T) *DashboardRepo {
	t.Helper()
	return &DashboardRepo{
		entClient: enttest.NewEntClientForTest(t),
		log:       bLogger.NewHelper(bLogger.NopLogger()),
	}
}

// TestDashboardRepoSqlite_CountEmptyTables 验证空库时
// CountActiveUsers / CountRoles / CountTodayLogins / CountTodayOperations 均为 0。
func TestDashboardRepoSqlite_CountEmptyTables(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	n, err := repo.CountActiveUsers(ctx)
	require.NoError(t, err)
	require.Zero(t, n, "空库 CountActiveUsers 应为 0")

	n, err = repo.CountRoles(ctx)
	require.NoError(t, err)
	require.Zero(t, n, "空库 CountRoles 应为 0")

	n, err = repo.CountTodayLogins(ctx)
	require.NoError(t, err)
	require.Zero(t, n, "空库 CountTodayLogins 应为 0")

	n, err = repo.CountTodayOperations(ctx)
	require.NoError(t, err)
	require.Zero(t, n, "空库 CountTodayOperations 应为 0")
}

// TestDashboardRepoSqlite_CountUsersAndRoles 验证
// CountActiveUsers / CountRoles 的全表计数语义。
func TestDashboardRepoSqlite_CountUsersAndRoles(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, client.User.Create().SetUsername("sqlite_dash_user_a").Exec(ctx))
	require.NoError(t, client.User.Create().SetUsername("sqlite_dash_user_b").Exec(ctx))
	require.NoError(t, client.Role.Create().SetName("sqlite_dash_role").SetCode("SQLITE_DASH_ROLE").Exec(ctx))

	n, err := repo.CountActiveUsers(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, n, "CountActiveUsers 应统计全部 2 个用户")

	n, err = repo.CountRoles(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, n, "CountRoles 应统计全部 1 个角色")
}

// TestDashboardRepoSqlite_CountTodayLoginsAndOperations 验证当日计数：
// 只统计 action_type=LOGIN 的登录审计行（LOGOUT 行不计入）与全部操作审计行。
func TestDashboardRepoSqlite_CountTodayLoginsAndOperations(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	now := time.Now()
	for i := 0; i < 2; i++ {
		require.NoError(t, client.LoginAuditLog.Create().
			SetCreatedAt(now).
			SetActionType(entLoginAuditLog.ActionTypeLogin).
			Exec(ctx), "直插 LOGIN 登录审计行应成功")
	}
	require.NoError(t, client.LoginAuditLog.Create().
		SetCreatedAt(now).
		SetActionType(entLoginAuditLog.ActionTypeLogout).
		Exec(ctx), "直插 LOGOUT 登录审计行应成功")
	require.NoError(t, client.OperationAuditLog.Create().SetCreatedAt(now).Exec(ctx), "直插操作审计行应成功")
	require.NoError(t, client.OperationAuditLog.Create().SetCreatedAt(now).Exec(ctx), "直插操作审计行应成功")

	n, err := repo.CountTodayLogins(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, n, "今日登录计数应只统计 action_type=LOGIN 的 2 行（LOGOUT 不计入）")

	n, err = repo.CountTodayOperations(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, n, "今日操作计数应为全部 2 行操作审计")
}

// TestDashboardRepoSqlite_LoginTrend 验证按日分桶：
// 桶数恒等于 days（days<=0 时默认 7）、日期自最早到今日升序、无记录日期为 0，
// 且只统计 action_type=LOGIN 的行（LOGOUT 不计入）。
func TestDashboardRepoSqlite_LoginTrend(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	now := time.Now()
	for i := 0; i < 2; i++ {
		require.NoError(t, client.LoginAuditLog.Create().
			SetCreatedAt(now).
			SetActionType(entLoginAuditLog.ActionTypeLogin).
			Exec(ctx), "直插 LOGIN 登录审计行应成功")
	}
	require.NoError(t, client.LoginAuditLog.Create().
		SetCreatedAt(now).
		SetActionType(entLoginAuditLog.ActionTypeLogout).
		Exec(ctx), "直插 LOGOUT 登录审计行应成功")

	// days=3：3 个桶，前两日为 0，今日为 2（仅 LOGIN 行）
	trend, err := repo.LoginTrend(ctx, 3)
	require.NoError(t, err)
	require.Len(t, trend, 3, "days=3 应返回 3 个桶")
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for i, row := range trend {
		require.Equal(t, today.AddDate(0, 0, -(2-i)).Format("2006-01-02"), row.Date,
			"第 %d 个桶的日期应自最早日升序到今日", i)
		expected := 0
		if i == 2 {
			expected = 2
		}
		require.Equal(t, expected, row.Count, "第 %d 个桶的计数应为 %d", i, expected)
	}

	// days=0：默认 7 天窗口，今日桶为 2、其余为 0
	trend, err = repo.LoginTrend(ctx, 0)
	require.NoError(t, err)
	require.Len(t, trend, 7, "days<=0 应默认 7 天窗口")
	for i, row := range trend {
		require.Equal(t, today.AddDate(0, 0, -(6-i)).Format("2006-01-02"), row.Date,
			"第 %d 个桶的日期应自最早日升序到今日", i)
		expected := 0
		if i == 6 {
			expected = 2
		}
		require.Equal(t, expected, row.Count, "第 %d 个桶的计数应为 %d", i, expected)
	}
}

// TestDashboardRepoSqlite_LoginTrendNoData 验证空数据时全部桶为 0。
func TestDashboardRepoSqlite_LoginTrendNoData(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	trend, err := repo.LoginTrend(ctx, 4)
	require.NoError(t, err)
	require.Len(t, trend, 4)
	for _, row := range trend {
		require.Zero(t, row.Count, "无数据时所有桶应为 0")
	}
}

// TestDashboardRepoSqlite_OperationActionDistribution 验证操作审计按 action
// 分组的聚合计数。
func TestDashboardRepoSqlite_OperationActionDistribution(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	now := time.Now()
	for i := 0; i < 2; i++ {
		require.NoError(t, client.OperationAuditLog.Create().
			SetCreatedAt(now).
			SetAction(entOperationAuditLog.ActionCreate).
			Exec(ctx), "直插 action=CREATE 行应成功")
	}
	require.NoError(t, client.OperationAuditLog.Create().
		SetCreatedAt(now).
		SetAction(entOperationAuditLog.ActionRead).
		Exec(ctx), "直插 action=READ 行应成功")

	rows, err := repo.OperationActionDistribution(ctx)
	require.NoError(t, err)
	actual := map[string]int{}
	for _, row := range rows {
		actual[row.Action] += row.Count
	}
	require.Equal(t, map[string]int{"CREATE": 2, "READ": 1}, actual,
		"action 分布应按落库值聚合计数")
}

// TestDashboardRepoSqlite_LoginStatusDistribution 验证登录审计按 status
// 分组的聚合计数。
func TestDashboardRepoSqlite_LoginStatusDistribution(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	now := time.Now()
	for i := 0; i < 2; i++ {
		require.NoError(t, client.LoginAuditLog.Create().
			SetCreatedAt(now).
			SetStatus(entLoginAuditLog.StatusSuccess).
			Exec(ctx), "直插 status=SUCCESS 行应成功")
	}
	require.NoError(t, client.LoginAuditLog.Create().
		SetCreatedAt(now).
		SetStatus(entLoginAuditLog.StatusFailed).
		Exec(ctx), "直插 status=FAILED 行应成功")

	rows, err := repo.LoginStatusDistribution(ctx)
	require.NoError(t, err)
	actual := map[string]int{}
	for _, row := range rows {
		actual[row.Status] += row.Count
	}
	require.Equal(t, map[string]int{"SUCCESS": 2, "FAILED": 1}, actual,
		"status 分布应按落库值聚合计数")
}

// ---------------------------------------------------------------------------
// 以下为补测：区间计数、失败计数、租户/任务/新增用户计数、Top 排行、
// 分布接口的 days 窗口分支。PG 专属 SQL（NOW()/INTERVAL/$n 占位）的三个
// 24h 洞察方法不在 SQLite 测试范围（见文件外报告）。
// ---------------------------------------------------------------------------

// TestDashboardRepoSqlite_CountInRangeAndFailures 验证区间登录/操作计数与
// 当日失败计数（含 status=FAILED 与 success=false 两种失败语义）。
func TestDashboardRepoSqlite_CountInRangeAndFailures(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 今日：2 成功登录 + 2 失败登录 + 2 成功操作 + 1 失败操作；昨日 1 登录
	for i := 0; i < 2; i++ {
		require.NoError(t, client.LoginAuditLog.Create().
			SetCreatedAt(now).SetActionType(entLoginAuditLog.ActionTypeLogin).
			SetStatus(entLoginAuditLog.StatusSuccess).Exec(ctx))
		require.NoError(t, client.LoginAuditLog.Create().
			SetCreatedAt(now).SetActionType(entLoginAuditLog.ActionTypeLogin).
			SetStatus(entLoginAuditLog.StatusFailed).Exec(ctx))
	}
	require.NoError(t, client.LoginAuditLog.Create().
		SetCreatedAt(today.AddDate(0, 0, -1)).SetActionType(entLoginAuditLog.ActionTypeLogin).
		SetStatus(entLoginAuditLog.StatusSuccess).Exec(ctx), "昨日登录行不应计入今日窗口")

	for i := 0; i < 2; i++ {
		require.NoError(t, client.OperationAuditLog.Create().SetCreatedAt(now).SetSuccess(true).Exec(ctx))
	}
	require.NoError(t, client.OperationAuditLog.Create().SetCreatedAt(now).SetSuccess(false).Exec(ctx))

	// 今日失败计数
	fails, err := repo.CountTodayLoginFailures(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, fails, "今日登录失败计数应为 2")

	opFails, err := repo.CountTodayOperationFailures(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, opFails, "今日操作失败计数应为 1")

	// 区间计数：[今日, 明日) 应含今日全部；[昨日, 今日) 只含昨日那 1 条
	inToday, err := repo.CountLoginsInRange(ctx, today, today.AddDate(0, 0, 1))
	require.NoError(t, err)
	require.Equal(t, 4, inToday, "[今日,明日) 登录计数应为 4")

	inYesterday, err := repo.CountLoginsInRange(ctx, today.AddDate(0, 0, -1), today)
	require.NoError(t, err)
	require.Equal(t, 1, inYesterday, "[昨日,今日) 登录计数应为 1（今日零点起才算今日）")

	opInToday, err := repo.CountOperationsInRange(ctx, today, today.AddDate(0, 0, 1))
	require.NoError(t, err)
	require.Equal(t, 3, opInToday, "[今日,明日) 操作计数应为 3")
}

// TestDashboardRepoSqlite_CountTenantsAndRecentUsers 验证租户计数与 since 之后
// 新增用户计数。
func TestDashboardRepoSqlite_CountTenantsAndRecentUsers(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, client.Tenant.Create().SetName("dash租户A").SetCode("DASH_TENANT_A").Exec(ctx))
	require.NoError(t, client.Tenant.Create().SetName("dash租户B").SetCode("DASH_TENANT_B").Exec(ctx))

	n, err := repo.CountTenants(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, n, "租户计数应为 2")

	// created_at 为 Optional 无默认（NULL 不命中 GTE），直建用户须显式 SetCreatedAt
	require.NoError(t, client.User.Create().SetUsername("dash_recent_user").SetCreatedAt(time.Now()).Exec(ctx))
	recent, err := repo.CountRecentUsers(ctx, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	require.Equal(t, 1, recent, "1 小时前起的新增用户应为 1")

	old, err := repo.CountRecentUsers(ctx, time.Now().Add(time.Hour))
	require.NoError(t, err)
	require.Zero(t, old, "未来起点之前不应有新增用户")
}

// TestDashboardRepoSqlite_CountTasks 验证任务总数与启用数统计。
func TestDashboardRepoSqlite_CountTasks(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, client.Task.Create().SetName("dash任务启用").SetEnable(true).Exec(ctx))
	require.NoError(t, client.Task.Create().SetName("dash任务停用").SetEnable(false).Exec(ctx))

	enabled, total, err := repo.CountTasks(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, total, "任务总数应为 2")
	require.Equal(t, 1, enabled, "启用任务数应为 1")
}

// TestDashboardRepoSqlite_TopActiveUsers 验证高频活跃用户排行：
// 按操作次数降序、次数相同按 label 升序、limit 截断（上限 20）、空 username 跳过。
func TestDashboardRepoSqlite_TopActiveUsers(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	now := time.Now()
	// alice 3 次（1 失败），bob 2 次，空名 1 次（不计入）
	for i := 0; i < 3; i++ {
		require.NoError(t, client.OperationAuditLog.Create().
			SetCreatedAt(now).SetUsername("alice").SetSuccess(i != 0).Exec(ctx))
	}
	for i := 0; i < 2; i++ {
		require.NoError(t, client.OperationAuditLog.Create().
			SetCreatedAt(now).SetUsername("bob").SetSuccess(true).Exec(ctx))
	}
	require.NoError(t, client.OperationAuditLog.Create().
		SetCreatedAt(now).SetUsername("").SetSuccess(true).Exec(ctx))

	rows, err := repo.TopActiveUsers(ctx, 7, 5)
	require.NoError(t, err)
	require.Len(t, rows, 2, "空 username 行不计入排行")
	require.Equal(t, "alice", rows[0].Label, "次数最多者排第一")
	require.Equal(t, 3, rows[0].Count)
	require.Equal(t, 1, rows[0].FailedCount, "失败次数应单独累计")
	require.Equal(t, "bob", rows[1].Label)
	require.Equal(t, 2, rows[1].Count)
	require.Zero(t, rows[1].FailedCount)

	// limit 截断：limit=1 只留第一名
	rows, err = repo.TopActiveUsers(ctx, 7, 1)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "alice", rows[0].Label)

	// days<=0 / limit<=0 走默认值（7 天 / 5 条）且不报错
	rows, err = repo.TopActiveUsers(ctx, 0, 0)
	require.NoError(t, err)
	require.Len(t, rows, 2)
}

// TestDashboardRepoSqlite_TopFailedLoginIPs 验证登录失败 IP 排行：
// 仅统计 action=LOGIN 且 status=FAILED 的行、空 IP 跳过、降序排序与截断。
func TestDashboardRepoSqlite_TopFailedLoginIPs(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	now := time.Now()
	// 10.0.0.1 失败 3 次；10.0.0.2 失败 2 次；成功行与空 IP 行不计入
	for i := 0; i < 3; i++ {
		require.NoError(t, client.LoginAuditLog.Create().
			SetCreatedAt(now).SetActionType(entLoginAuditLog.ActionTypeLogin).
			SetStatus(entLoginAuditLog.StatusFailed).SetIPAddress("10.0.0.1").Exec(ctx))
	}
	for i := 0; i < 2; i++ {
		require.NoError(t, client.LoginAuditLog.Create().
			SetCreatedAt(now).SetActionType(entLoginAuditLog.ActionTypeLogin).
			SetStatus(entLoginAuditLog.StatusFailed).SetIPAddress("10.0.0.2").Exec(ctx))
	}
	require.NoError(t, client.LoginAuditLog.Create().
		SetCreatedAt(now).SetActionType(entLoginAuditLog.ActionTypeLogin).
		SetStatus(entLoginAuditLog.StatusSuccess).SetIPAddress("10.0.0.3").Exec(ctx))
	require.NoError(t, client.LoginAuditLog.Create().
		SetCreatedAt(now).SetActionType(entLoginAuditLog.ActionTypeLogin).
		SetStatus(entLoginAuditLog.StatusFailed).SetIPAddress("").Exec(ctx))

	rows, err := repo.TopFailedLoginIPs(ctx, 7, 5)
	require.NoError(t, err)
	require.Len(t, rows, 2, "成功行与空 IP 行不计入")
	require.Equal(t, "10.0.0.1", rows[0].Label)
	require.Equal(t, 3, rows[0].Count)
	require.Equal(t, "10.0.0.2", rows[1].Label)
	require.Equal(t, 2, rows[1].Count)

	// limit 截断
	rows, err = repo.TopFailedLoginIPs(ctx, 7, 1)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "10.0.0.1", rows[0].Label)
}

// TestDashboardRepoSqlite_DistributionDaysWindow 验证分布接口 days>0 时限定
// 近 days 天窗口（窗口外的行不计入）。
func TestDashboardRepoSqlite_DistributionDaysWindow(t *testing.T) {
	repo := newDashboardRepoSqlite(t)
	client := repo.entClient.Client()
	ctx := enttest.NewSystemContext(context.Background())

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	outside := today.AddDate(0, 0, -10) // 10 天前：3 天窗口外

	require.NoError(t, client.LoginAuditLog.Create().
		SetCreatedAt(now).SetActionType(entLoginAuditLog.ActionTypeLogin).
		SetStatus(entLoginAuditLog.StatusSuccess).Exec(ctx))
	require.NoError(t, client.LoginAuditLog.Create().
		SetCreatedAt(outside).SetActionType(entLoginAuditLog.ActionTypeLogin).
		SetStatus(entLoginAuditLog.StatusFailed).Exec(ctx), "窗口外失败行")

	rows, err := repo.LoginStatusDistribution(ctx, 3)
	require.NoError(t, err)
	actual := map[string]int{}
	for _, row := range rows {
		actual[row.Status] += row.Count
	}
	require.Equal(t, map[string]int{"SUCCESS": 1}, actual, "3 天窗口外的行不应计入")

	require.NoError(t, client.OperationAuditLog.Create().SetCreatedAt(now).SetAction(entOperationAuditLog.ActionCreate).Exec(ctx))
	require.NoError(t, client.OperationAuditLog.Create().SetCreatedAt(outside).SetAction(entOperationAuditLog.ActionCreate).Exec(ctx), "窗口外操作行")

	rows, err = repo.OperationActionDistribution(ctx, 3)
	require.NoError(t, err)
	actual = map[string]int{}
	for _, row := range rows {
		actual[row.Action] += row.Count
	}
	require.Equal(t, map[string]int{"CREATE": 1}, actual, "3 天窗口外的操作行不应计入")
}
