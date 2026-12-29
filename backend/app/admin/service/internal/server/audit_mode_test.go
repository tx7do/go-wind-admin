package server

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	bConfig "github.com/tx7do/kratos-bootstrap/config"

	auditV1 "go-wind-admin/api/gen/go/audit/service/v1"
	auditconf "go-wind-admin/api/gen/go/conf/v1"
	"go-wind-admin/pkg/audit"
)

// TestAuditAsyncEnabledFromConfig 零值配置按同步；显式 true 按异步
// （proto3 optional 的 getter 对 nil 安全，缺段部署天然落同步）。
func TestAuditAsyncEnabledFromConfig(t *testing.T) {
	require.False(t, auditAsyncEnabledFrom(&auditconf.AuditConfig{}), "零值配置应按同步处理")
	require.True(t, auditAsyncEnabledFrom(&auditconf.AuditConfig{
		Audit: &auditconf.AuditConfig_Audit{AsyncWrite: trans.Ptr(true)},
	}), "async_write=true 应开启异步")
	require.False(t, auditAsyncEnabledFrom(&auditconf.AuditConfig{
		Audit: &auditconf.AuditConfig_Audit{AsyncWrite: trans.Ptr(false)},
	}), "async_write=false 应为同步")
}

// TestKratosConfigScanFillsAuditConfig 端到端装载契约验证：kratos config 目录
// 源 + Scan 必须能把 audit.yaml 的 audit.async_write 灌进 AuditConfig——
// 这是 RegisterAuditBootstrapConfig 通道生效的前提。
func TestKratosConfigScanFillsAuditConfig(t *testing.T) {
	dir := t.TempDir()
	body := "audit:\n  async_write: true\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "audit.yaml"), []byte(body), 0o644))

	provider, err := bConfig.NewConfigProvider(dir)
	require.NoError(t, err)
	require.NoError(t, provider.Load())

	cfg := &auditconf.AuditConfig{}
	require.NoError(t, provider.Scan(cfg))
	require.True(t, cfg.GetAudit().GetAsyncWrite(), "Scan 应把 audit.async_write 灌进 AuditConfig")
}

// TestRegisterAuditBootstrapConfig_Idempotent 重复注册被 RegisterConfig 去重，
// 不应 panic 或产生重复项。
func TestRegisterAuditBootstrapConfig_Idempotent(t *testing.T) {
	require.NotPanics(t, func() {
		RegisterAuditBootstrapConfig()
		RegisterAuditBootstrapConfig()
	})
	require.False(t, AuditConfigProto.GetAudit().GetAsyncWrite(), "未装载前应保持零值（同步默认）")
}

// fakeEnqueuer 捕获 NewTask 调用的最小 enqueuer。
type fakeEnqueuer struct {
	taskTypes []string
}

func (f *fakeEnqueuer) NewTask(typeName string, _ any, _ ...asynq.Option) error {
	f.taskTypes = append(f.taskTypes, typeName)
	return nil
}

// TestWriteAuditLog_SyncModeIsDefault 同步模式（enqueuer 为空）应直接落库：
// syncWrite 被调用一次、ctx 带防递归 Sink 标记、不产生任何入队动作。
func TestWriteAuditLog_SyncModeIsDefault(t *testing.T) {
	var called int
	var gotCtx context.Context
	err := writeAuditLog(context.Background(), nil, nil, "api",
		&auditV1.ApiAuditLog{}, time.Now(), func(wctx context.Context) error {
			called++
			gotCtx = wctx
			return nil
		})
	require.NoError(t, err)
	require.Equal(t, 1, called, "同步模式应恰好落库一次")
	require.NotNil(t, gotCtx)
	require.True(t, audit.IsSinking(gotCtx), "同步落库 ctx 应带防递归 Sink 标记")
}

// TestWriteAuditLog_AsyncMode 异步模式（enqueuer 非空）应入队且不落库。
func TestWriteAuditLog_AsyncMode(t *testing.T) {
	fake := &fakeEnqueuer{}
	dto := &auditV1.ApiAuditLog{Username: trans.Ptr("async_probe")}

	require.NoError(t, writeAuditLog(context.Background(), fake, nil, "api", dto, time.Now(),
		func(context.Context) error {
			t.Fatal("异步入队成功时不应走同步落库")
			return nil
		}))
	require.Len(t, fake.taskTypes, 1, "应入队一个任务")
	require.Equal(t, "audit_log_write", fake.taskTypes[0], "任务类型应为 audit_log_write")
}

// failingEnqueuer NewTask 恒失败的 enqueuer（asynq 不可用/积压熔断的模拟）。
type failingEnqueuer struct{ calls int }

func (f *failingEnqueuer) NewTask(string, any, ...asynq.Option) error {
	f.calls++
	return errors.New("redis connection refused")
}

// fallbackLoggerFunc 函数 → fallbackLogger 适配。
type fallbackLoggerFunc func(ctx context.Context, format string, args ...any)

func (f fallbackLoggerFunc) Warnf(ctx context.Context, format string, args ...any) {
	f(ctx, format, args...)
}

// TestWriteAuditLog_AsyncFailureFallsBackToSync 入队失败必须回退同步落库
//（宁可慢不可丢——异步化的核心安全语义），并把告警经 fallbackLogger 带出。
func TestWriteAuditLog_AsyncFailureFallsBackToSync(t *testing.T) {
	fake := &failingEnqueuer{}
	var warned int
	fakeLog := fallbackLoggerFunc(func(context.Context, string, ...any) { warned++ })

	var called int
	err := writeAuditLog(context.Background(), fake, fakeLog, "login",
		&auditV1.LoginAuditLog{}, time.Now(), func(wctx context.Context) error {
			called++
			require.True(t, audit.IsSinking(wctx), "回退落库同样要带防递归 Sink 标记")
			return nil
		})
	require.NoError(t, err, "回退同步成功后整体应成功")
	require.Equal(t, 1, fake.calls, "应尝试入队一次")
	require.Equal(t, 1, called, "入队失败应恰好回退同步落库一次")
	require.Equal(t, 1, warned, "回退应产生一次告警")
}

// TestRegisterTrustedProxiesBootstrapConfig_Idempotent 可信代理配置注册幂等。
func TestRegisterTrustedProxiesBootstrapConfig_Idempotent(t *testing.T) {
	require.NotPanics(t, func() {
		RegisterTrustedProxiesBootstrapConfig()
		RegisterTrustedProxiesBootstrapConfig()
	})
}
