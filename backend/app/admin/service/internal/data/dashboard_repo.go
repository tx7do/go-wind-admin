package data

import (
	"context"
	"database/sql"
	"sort"
	"time"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	entCrud "github.com/tx7do/go-crud/entgo"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/loginauditlog"
	"go-wind-admin/app/admin/service/internal/data/ent/operationauditlog"
	"go-wind-admin/app/admin/service/internal/data/ent/task"
	"go-wind-admin/app/admin/service/internal/data/ent/user"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
)

// DistributionRow 是按字段分组聚合后的扫描结构。
// ent sql.Scan 按列名匹配 struct 字段（见 ent scan.go columnName）：
// 优先匹配 `sql` tag，否则字段名小写。因此分组列必须用 sql tag 显式标注列名。
// 两个分布接口分别返回 action / status 列，故此 struct 同时声明两个字段，
// 每次扫描只会填充其中之一，由 service 层归并到 Value。
type DistributionRow struct {
	Action string `sql:"action"`
	Status string `sql:"status"`
	Count  int    `sql:"count"`
}

// TrendRow 是登录与操作趋势按日分桶后的结果项，由 service 层使用。
type TrendRow struct {
	Date           string
	Count          int
	SuccessCount   int
	FailedCount    int
	OperationCount int
}

// RankingRow 是高频活跃用户或异常登录失败 IP 排行项。
type RankingRow struct {
	Label       string
	Count       int
	FailedCount int
}

// DashboardRepo 聚合多张表做只读统计。
// 多租户隔离由 ent Policy 的 EvalQuery 在 prepareQuery 阶段自动注入，
// HTTP 请求经 auth 中间件已注入 viewer，因此这里不需要手动 where tenant_id。
type DashboardRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper
}

func NewDashboardRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *DashboardRepo {
	return &DashboardRepo{
		log:       ctx.NewLoggerHelper("dashboard/repo/admin-service"),
		entClient: entClient,
	}
}

// startOfToday 返回今日零点（本地时区）。
func startOfToday() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

// CountActiveUsers 统计用户总数（软删/租户隔离由 ent Policy 自动处理）。
func (r *DashboardRepo) CountActiveUsers(ctx context.Context) (int, error) {
	count, err := r.entClient.Client().User.Query().Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count users failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count users failed")
	}
	return count, nil
}

// CountRoles 统计角色总数。
func (r *DashboardRepo) CountRoles(ctx context.Context) (int, error) {
	count, err := r.entClient.Client().Role.Query().Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count roles failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count roles failed")
	}
	return count, nil
}

// CountTodayLogins 统计今日登录次数（action_type = LOGIN 且 created_at >= 今日零点）。
func (r *DashboardRepo) CountTodayLogins(ctx context.Context) (int, error) {
	today := startOfToday()
	count, err := r.entClient.Client().LoginAuditLog.Query().
		Where(
			loginauditlog.ActionTypeEQ(loginauditlog.ActionTypeLogin),
			loginauditlog.CreatedAtGTE(today),
		).
		Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count today logins failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count today logins failed")
	}
	return count, nil
}

// CountTodayOperations 统计今日操作审计条数（created_at >= 今日零点）。
func (r *DashboardRepo) CountTodayOperations(ctx context.Context) (int, error) {
	today := startOfToday()
	count, err := r.entClient.Client().OperationAuditLog.Query().
		Where(operationauditlog.CreatedAtGTE(today)).
		Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count today operations failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count today operations failed")
	}
	return count, nil
}

// CountLoginsInRange 统计 [start, end) 窗口内的登录次数（action_type = LOGIN）。
func (r *DashboardRepo) CountLoginsInRange(ctx context.Context, start, end time.Time) (int, error) {
	count, err := r.entClient.Client().LoginAuditLog.Query().
		Where(
			loginauditlog.ActionTypeEQ(loginauditlog.ActionTypeLogin),
			loginauditlog.CreatedAtGTE(start),
			loginauditlog.CreatedAtLT(end),
		).
		Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count logins in range failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count logins in range failed")
	}
	return count, nil
}

// CountTodayLoginFailures 统计今日登录失败次数。
func (r *DashboardRepo) CountTodayLoginFailures(ctx context.Context) (int, error) {
	today := startOfToday()
	count, err := r.entClient.Client().LoginAuditLog.Query().
		Where(
			loginauditlog.ActionTypeEQ(loginauditlog.ActionTypeLogin),
			loginauditlog.StatusEQ(loginauditlog.StatusFailed),
			loginauditlog.CreatedAtGTE(today),
		).
		Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count today login failures failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count today login failures failed")
	}
	return count, nil
}

// CountOperationsInRange 统计 [start, end) 窗口内的操作审计条数。
func (r *DashboardRepo) CountOperationsInRange(ctx context.Context, start, end time.Time) (int, error) {
	count, err := r.entClient.Client().OperationAuditLog.Query().
		Where(
			operationauditlog.CreatedAtGTE(start),
			operationauditlog.CreatedAtLT(end),
		).
		Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count operations in range failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count operations in range failed")
	}
	return count, nil
}

// CountTodayOperationFailures 统计今日操作审计失败条数。
func (r *DashboardRepo) CountTodayOperationFailures(ctx context.Context) (int, error) {
	today := startOfToday()
	count, err := r.entClient.Client().OperationAuditLog.Query().
		Where(
			operationauditlog.SuccessEQ(false),
			operationauditlog.CreatedAtGTE(today),
		).
		Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count today operation failures failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count today operation failures failed")
	}
	return count, nil
}

// CountTenants 统计租户总数（仅平台视角调用）。
func (r *DashboardRepo) CountTenants(ctx context.Context) (int, error) {
	count, err := r.entClient.Client().Tenant.Query().Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count tenants failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count tenants failed")
	}
	return count, nil
}

// CountRecentUsers 统计 since 之后新增的用户数。
func (r *DashboardRepo) CountRecentUsers(ctx context.Context, since time.Time) (int, error) {
	count, err := r.entClient.Client().User.Query().
		Where(user.CreatedAtGTE(since)).
		Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count recent users failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count recent users failed")
	}
	return count, nil
}

// CountTasks 统计启用中的定时任务数与总数。
func (r *DashboardRepo) CountTasks(ctx context.Context) (enabled int, total int, err error) {
	total, err = r.entClient.Client().Task.Query().Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count total tasks failed: %s", err.Error())
		return 0, 0, adminV1.ErrorInternalServerError("count tasks failed")
	}
	enabled, err = r.entClient.Client().Task.Query().
		Where(task.EnableEQ(true)).
		Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count enabled tasks failed: %s", err.Error())
		return 0, 0, adminV1.ErrorInternalServerError("count enabled tasks failed")
	}
	return enabled, total, nil
}

// LoginTrend 统计近 days 天每日登录（总/成功/失败）与操作审计次数。
// ent 的 GroupBy 只支持已有列、不支持 DATE() 等原生表达式，故只 Select 必要列并在内存按天分桶补零。
func (r *DashboardRepo) LoginTrend(ctx context.Context, days int) ([]TrendRow, error) {
	if days <= 0 {
		days = 7
	}
	today := startOfToday()
	start := today.AddDate(0, 0, -(days - 1))

	type loginRow struct {
		CreatedAt time.Time            `sql:"created_at"`
		Status    loginauditlog.Status `sql:"status"`
	}
	var loginLogs []loginRow
	err := r.entClient.Client().LoginAuditLog.Query().
		Where(
			loginauditlog.ActionTypeEQ(loginauditlog.ActionTypeLogin),
			loginauditlog.CreatedAtGTE(start),
		).
		Select(loginauditlog.FieldCreatedAt, loginauditlog.FieldStatus).
		Scan(ctx, &loginLogs)
	if err != nil {
		r.log.Errorf(ctx, "login trend select failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("login trend query failed")
	}

	type opRow struct {
		CreatedAt time.Time `sql:"created_at"`
	}
	var opLogs []opRow
	err = r.entClient.Client().OperationAuditLog.Query().
		Where(operationauditlog.CreatedAtGTE(start)).
		Select(operationauditlog.FieldCreatedAt).
		Scan(ctx, &opLogs)
	if err != nil {
		r.log.Errorf(ctx, "operation trend select failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("operation trend query failed")
	}

	// 按日期初始化桶，保证无记录的日期也有零值，结果按日期升序。
	loc := today.Location()
	buckets := make([]TrendRow, 0, days)
	idx := make(map[string]int, days)
	for i := 0; i < days; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		idx[d] = i
		buckets = append(buckets, TrendRow{Date: d})
	}
	for _, lg := range loginLogs {
		d := lg.CreatedAt.In(loc).Format("2006-01-02")
		if i, ok := idx[d]; ok {
			buckets[i].Count++
			switch lg.Status {
			case loginauditlog.StatusSuccess:
				buckets[i].SuccessCount++
			case loginauditlog.StatusFailed:
				buckets[i].FailedCount++
			}
		}
	}
	for _, op := range opLogs {
		d := op.CreatedAt.In(loc).Format("2006-01-02")
		if i, ok := idx[d]; ok {
			buckets[i].OperationCount++
		}
	}
	return buckets, nil
}

// OperationActionDistribution 按操作类型（action）分组统计，days > 0 时限定近 days 天窗口。
func (r *DashboardRepo) OperationActionDistribution(ctx context.Context, days ...int) ([]DistributionRow, error) {
	q := r.entClient.Client().OperationAuditLog.Query()
	if len(days) > 0 && days[0] > 0 {
		start := startOfToday().AddDate(0, 0, -(days[0] - 1))
		q = q.Where(operationauditlog.CreatedAtGTE(start))
	}
	var rows []DistributionRow
	err := q.
		GroupBy(operationauditlog.FieldAction).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &rows)
	if err != nil {
		r.log.Errorf(ctx, "operation action distribution failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("operation action distribution query failed")
	}
	return rows, nil
}

// LoginStatusDistribution 按登录状态（status）分组统计，days > 0 时限定近 days 天窗口。
func (r *DashboardRepo) LoginStatusDistribution(ctx context.Context, days ...int) ([]DistributionRow, error) {
	q := r.entClient.Client().LoginAuditLog.Query()
	if len(days) > 0 && days[0] > 0 {
		start := startOfToday().AddDate(0, 0, -(days[0] - 1))
		q = q.Where(loginauditlog.CreatedAtGTE(start))
	}
	var rows []DistributionRow
	err := q.
		GroupBy(loginauditlog.FieldStatus).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &rows)
	if err != nil {
		r.log.Errorf(ctx, "login status distribution failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("login status distribution query failed")
	}
	return rows, nil
}

// TopActiveUsers 统计近 days 天内操作审计次数最多的前 limit 名用户（纯 Ent 查询，兼容 PG/SQLite）。
func (r *DashboardRepo) TopActiveUsers(ctx context.Context, days, limit int) ([]RankingRow, error) {
	if days <= 0 {
		days = 7
	}
	if limit <= 0 {
		limit = 5
	}
	if limit > 20 {
		limit = 20
	}
	start := startOfToday().AddDate(0, 0, -(days - 1))

	type opUserRow struct {
		Username string `sql:"username"`
		Success  bool   `sql:"success"`
	}
	var rows []opUserRow
	err := r.entClient.Client().OperationAuditLog.Query().
		Where(operationauditlog.CreatedAtGTE(start)).
		Select(operationauditlog.FieldUsername, operationauditlog.FieldSuccess).
		Scan(ctx, &rows)
	if err != nil {
		r.log.Errorf(ctx, "top active users select failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("top active users query failed")
	}

	agg := make(map[string]*RankingRow)
	for _, row := range rows {
		name := row.Username
		if name == "" {
			continue
		}
		item, ok := agg[name]
		if !ok {
			item = &RankingRow{Label: name}
			agg[name] = item
		}
		item.Count++
		if !row.Success {
			item.FailedCount++
		}
	}

	out := make([]RankingRow, 0, len(agg))
	for _, item := range agg {
		out = append(out, *item)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// TopFailedLoginIPs 统计近 days 天内登录失败次数最多的前 limit 个来源 IP（纯 Ent 查询，兼容 PG/SQLite）。
func (r *DashboardRepo) TopFailedLoginIPs(ctx context.Context, days, limit int) ([]RankingRow, error) {
	if days <= 0 {
		days = 7
	}
	if limit <= 0 {
		limit = 5
	}
	if limit > 20 {
		limit = 20
	}
	start := startOfToday().AddDate(0, 0, -(days - 1))

	type ipRow struct {
		IPAddress string `sql:"ip_address"`
	}
	var rows []ipRow
	err := r.entClient.Client().LoginAuditLog.Query().
		Where(
			loginauditlog.ActionTypeEQ(loginauditlog.ActionTypeLogin),
			loginauditlog.StatusEQ(loginauditlog.StatusFailed),
			loginauditlog.CreatedAtGTE(start),
		).
		Select(loginauditlog.FieldIPAddress).
		Scan(ctx, &rows)
	if err != nil {
		r.log.Errorf(ctx, "top failed login ips select failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("top failed login ips query failed")
	}

	counts := make(map[string]int)
	for _, row := range rows {
		if row.IPAddress == "" {
			continue
		}
		counts[row.IPAddress]++
	}

	out := make([]RankingRow, 0, len(counts))
	for ip, c := range counts {
		out = append(out, RankingRow{Label: ip, Count: c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ── 安全与异常洞察（审计明细的行为模式挖掘，非页面聚合数字的复述） ──────

// UserBehaviorRow 按用户聚合的 24h 操作行为。
type UserBehaviorRow struct {
	UserID    int64 `sql:"user_id"`
	Username  string `sql:"username"`
	Total     int    `sql:"total"`
	Failed    int    `sql:"failed"`
	Sensitive int    `sql:"sensitive"`
	Night     int    `sql:"night"`
}

// LoginFailRow 24h 内登录失败集中的账号。
type LoginFailRow struct {
	Username string `sql:"username"`
	Fails    int    `sql:"fails"`
	LastIP   string `sql:"last_ip"`
}

// SensitiveOpRow 24h 内的敏感操作明细（DELETE/EXPORT/ASSIGN）。
type SensitiveOpRow struct {
	Username     string    `sql:"username"`
	Action       string    `sql:"action"`
	ResourceType string    `sql:"resource_type"`
	ResourceID   string    `sql:"resource_id"`
	CreatedAt    time.Time `sql:"created_at"`
}

// UserBehavior24h 按用户聚合近 24h 操作行为：
// 总数 / 失败 / 敏感（DELETE/EXPORT/ASSIGN）/ 深夜（本地 0-6 点）。
func (r *DashboardRepo) UserBehavior24h(ctx context.Context) ([]UserBehaviorRow, error) {
	rows, err := r.entClient.DB().QueryContext(ctx,
		`SELECT user_id, MAX(username) AS username,
		        COUNT(*) AS total,
		        SUM(CASE WHEN success = false THEN 1 ELSE 0 END) AS failed,
		        SUM(CASE WHEN action IN ('DELETE','EXPORT','ASSIGN') THEN 1 ELSE 0 END) AS sensitive,
		        SUM(CASE WHEN EXTRACT(HOUR FROM created_at AT TIME ZONE 'Asia/Shanghai') < 6 THEN 1 ELSE 0 END) AS night
		 FROM sys_operation_audit_logs
		 WHERE created_at >= NOW() - INTERVAL '24 hours' AND user_id IS NOT NULL
		 GROUP BY user_id
		 ORDER BY total DESC`,
	)
	if err != nil {
		r.log.Errorf(ctx, "user behavior 24h query failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("query user behavior failed")
	}
	defer func() { _ = rows.Close() }()

	out := make([]UserBehaviorRow, 0, 16)
	for rows.Next() {
		var row UserBehaviorRow
		var username sql.NullString
		if err = rows.Scan(&row.UserID, &username, &row.Total, &row.Failed, &row.Sensitive, &row.Night); err != nil {
			r.log.Errorf(ctx, "scan user behavior failed: %s", err.Error())
			return nil, adminV1.ErrorInternalServerError("scan user behavior failed")
		}
		row.Username = username.String
		out = append(out, row)
	}
	return out, rows.Err()
}

// LoginFailAccounts 24h 内登录失败次数达到阈值的账号（疑似口令尝试）。
func (r *DashboardRepo) LoginFailAccounts(ctx context.Context, minFails int) ([]LoginFailRow, error) {
	rows, err := r.entClient.DB().QueryContext(ctx,
		`SELECT COALESCE(username, ''), COUNT(*) AS fails, MAX(ip_address) AS last_ip
		 FROM sys_login_audit_logs
		 WHERE created_at >= NOW() - INTERVAL '24 hours' AND status = 'FAILED'
		 GROUP BY COALESCE(username, '') HAVING COUNT(*) >= $1
		 ORDER BY fails DESC`,
		minFails,
	)
	if err != nil {
		r.log.Errorf(ctx, "login fail accounts query failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("query login fails failed")
	}
	defer func() { _ = rows.Close() }()

	out := make([]LoginFailRow, 0, 4)
	for rows.Next() {
		var row LoginFailRow
		if err = rows.Scan(&row.Username, &row.Fails, &row.LastIP); err != nil {
			r.log.Errorf(ctx, "scan login fail failed: %s", err.Error())
			return nil, adminV1.ErrorInternalServerError("scan login fails failed")
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// SensitiveOps24h 24h 内敏感操作明细（DELETE/EXPORT/ASSIGN，按时间倒序，最多 limit 条）。
func (r *DashboardRepo) SensitiveOps24h(ctx context.Context, limit int) ([]SensitiveOpRow, error) {
	rows, err := r.entClient.DB().QueryContext(ctx,
		`SELECT COALESCE(username,''), action, resource_type, COALESCE(resource_id,''), created_at
		 FROM sys_operation_audit_logs
		 WHERE created_at >= NOW() - INTERVAL '24 hours' AND action IN ('DELETE','EXPORT','ASSIGN')
		 ORDER BY created_at DESC
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		r.log.Errorf(ctx, "sensitive ops query failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("query sensitive ops failed")
	}
	defer func() { _ = rows.Close() }()

	out := make([]SensitiveOpRow, 0, limit)
	for rows.Next() {
		var row SensitiveOpRow
		if err = rows.Scan(&row.Username, &row.Action, &row.ResourceType, &row.ResourceID, &row.CreatedAt); err != nil {
			r.log.Errorf(ctx, "scan sensitive op failed: %s", err.Error())
			return nil, adminV1.ErrorInternalServerError("scan sensitive ops failed")
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
