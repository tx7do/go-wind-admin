package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	redisCacheV1 "go-wind-admin/api/gen/go/redis_cache/service/v1"
	serverMonitorV1 "go-wind-admin/api/gen/go/server_monitor/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

// 两个监控服务（ServerMonitorService / RedisCacheMonitorService）是纯透传极简形态，
// 但透传层自身的守卫与错误传播仍值得钉住：
//   - ServerMonitorService.Get：repo 错误必须原样上抛（不吞错铁律）；
//   - RedisCacheMonitorService.Get：平台管理员闸门（requirePlatformAdmin）在
//     repo 调用之前——非平台管理员不该触发任何 Redis 命令。

// newServerMonitorServiceForTest 白盒构造 ServerMonitorService（对齐 NewServerMonitorService，
// log 用 NopLogger），repo 用 SQLite 内存库的 ForTest 构造。
func newServerMonitorServiceForTest(t *testing.T) (*ServerMonitorService, *data.ServerMonitorRepo) {
	t.Helper()
	repo := data.NewServerMonitorRepoForTest(enttest.NewEntClientForTest(t), "sqlite")
	svc := &ServerMonitorService{
		log:  bLogger.NewHelper(bLogger.NopLogger()),
		repo: repo,
	}
	return svc, repo
}

// TestServerMonitorService_GetPassthrough 验证 Get 把 repo 聚合视图原样带回。
func TestServerMonitorService_GetPassthrough(t *testing.T) {
	svc, _ := newServerMonitorServiceForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	info, err := svc.Get(ctx, &serverMonitorV1.GetServerMonitorRequest{})
	require.NoError(t, err, "Get 应透传 repo 成功结果")
	require.NotNil(t, info)
	require.NotNil(t, info.GetCollectedAt(), "聚合视图 collected_at 应被填充")
	require.True(t, info.GetDatabase().GetPingOk(), "SQLite 内存库 ping 应成功")
}

// TestServerMonitorService_GetDegradesWithoutDatabase 验证 db 未配置时
// repo 的 fail-soft 降级（ping 错误串而非报错）原样透传到服务层。
func TestServerMonitorService_GetDegradesWithoutDatabase(t *testing.T) {
	svc, _ := newServerMonitorServiceForTest(t)
	svc.repo = data.NewServerMonitorRepoForTestWithoutDB() // 无 db：按 repo 语义降级而非报错

	ctx := enttest.NewSystemContext(context.Background())
	info, err := svc.Get(ctx, &serverMonitorV1.GetServerMonitorRequest{})
	require.NoError(t, err, "db 未配置应走 fail-soft 降级而非错误")
	require.NotNil(t, info)
	require.False(t, info.GetDatabase().GetPingOk())
	require.Equal(t, "database client is not configured", info.GetDatabase().GetPingError())
}

// TestRedisCacheMonitorService_GateBlocksNonPlatformAdmin 验证平台管理员闸门：
// 非平台管理员返回 Forbidden，且 repo 未被触碰（nil rdb 也不会触发命令）。
func TestRedisCacheMonitorService_GateBlocksNonPlatformAdmin(t *testing.T) {
	svc := &RedisCacheMonitorService{
		log:  bLogger.NewHelper(bLogger.NopLogger()),
		repo: data.NewRedisCacheMonitorRepoForTest(nil),
	}
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId:          42,
		TenantId:        trans.Ptr(int64(1)),
		IsPlatformAdmin: trans.Ptr(false),
	})

	_, err := svc.Get(opCtx, &redisCacheV1.GetRedisCacheMonitorRequest{})
	require.Error(t, err, "非平台管理员应被闸门拒绝")
}

// TestRedisCacheMonitorService_GetPlatformAdminPassthrough 平台管理员放行后
// repo 透传（rdb=nil 走 repo 的 fail-soft 降级分支，返回空视图）。
func TestRedisCacheMonitorService_GetPlatformAdminPassthrough(t *testing.T) {
	svc := &RedisCacheMonitorService{
		log:  bLogger.NewHelper(bLogger.NopLogger()),
		repo: data.NewRedisCacheMonitorRepoForTest(nil),
	}
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId:          7,
		IsPlatformAdmin: trans.Ptr(true),
	})

	info, err := svc.Get(opCtx, &redisCacheV1.GetRedisCacheMonitorRequest{})
	require.NoError(t, err, "平台管理员 + rdb=nil 应走 fail-soft 空视图")
	require.NotNil(t, info)
}

// TestRedisCacheMonitorService_WithMiniredis 平台管理员 + 真 miniredis：
// 透传链路返回聚合视图（sections 非空）。
func TestRedisCacheMonitorService_WithMiniredis(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err, "miniredis 启动失败")
	t.Cleanup(mr.Close)

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	svc := &RedisCacheMonitorService{
		log:  bLogger.NewHelper(bLogger.NopLogger()),
		repo: data.NewRedisCacheMonitorRepoForTest(rdb),
	}
	ctx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId:          7,
		IsPlatformAdmin: trans.Ptr(true),
	})

	info, err := svc.Get(opCtx, &redisCacheV1.GetRedisCacheMonitorRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, info.GetSections(), "miniredis INFO 聚合应产出非空 sections")
}
