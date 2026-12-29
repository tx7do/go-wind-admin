// repo_testkit14.go 测试专用构造器（ForTest 契约：与生产构造器逐字段一致，
// 仅 log 换 NopLogger；entClient 由调用方传入，测试场景为 enttest.NewEntClientForTest
// 的 SQLite 内存库）。
//
// 命名空间说明：编号跳到 14 是刻意的——13 预留给并行进行的 workflow 仓测试套件，
// 避免同批改动撞文件。
package data

import (
	"time"

	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/redis/go-redis/v9"

	entCrud "github.com/tx7do/go-crud/entgo"
	"go-wind-admin/app/admin/service/internal/data/ent"
)

// NewServerMonitorRepoForTest 与生产 NewServerMonitorRepo 逐字段一致
//（log 换 NopLogger，driverName 显式给定）。
func NewServerMonitorRepoForTest(entClient *entCrud.EntClient[*ent.Client], driverName string) *ServerMonitorRepo {
	return &ServerMonitorRepo{
		log:        bLogger.NewHelper(bLogger.NopLogger()),
		db:         entClient.DB(),
		driverName: driverName,
		startTime:  time.Now().Add(-time.Minute),
	}
}

// NewServerMonitorRepoForTestWithoutDB 构造未配置数据库连接的降级形态
//（对齐生产 db 为 nil 的边界，如配置缺失时）。
func NewServerMonitorRepoForTestWithoutDB() *ServerMonitorRepo {
	return &ServerMonitorRepo{
		log:        bLogger.NewHelper(bLogger.NopLogger()),
		db:         nil,
		driverName: "sqlite",
		startTime:  time.Now().Add(-time.Minute),
	}
}

// NewRedisCacheMonitorRepoForTest 与生产 NewRedisCacheMonitorRepo 逐字段一致
//（log 换 NopLogger）。rdb 可传 miniredis 假实例客户端或 nil（走 fail-soft 降级）。
func NewRedisCacheMonitorRepoForTest(rdb *redis.Client) *RedisCacheMonitorRepo {
	return &RedisCacheMonitorRepo{
		rdb: rdb,
		log: bLogger.NewHelper(bLogger.NopLogger()),
	}
}
