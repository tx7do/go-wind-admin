package server

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	auditV1 "go-wind-admin/api/gen/go/audit/service/v1"
	"go-wind-admin/pkg/audit"
)

// writeAuditConfFile 在临时目录写一份 server.yaml 审计段，返回目录路径。
func writeAuditConfFile(t *testing.T, asyncWrite string) string {
	t.Helper()
	dir := t.TempDir()
	body := "server:\n  audit:\n    async_write: " + asyncWrite + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "server.yaml"), []byte(body), 0o644))
	return dir
}

// TestAuditAsyncEnabledFromConfig server.yaml 的 audit.async_write 解析：
// 缺文件/缺段/显式 false 一律同步；true 开异步。
func TestAuditAsyncEnabledFromConfig(t *testing.T) {
	require.False(t, auditAsyncEnabledFrom(t.TempDir()), "server.yaml 缺失应按同步处理")

	dir := writeAuditConfFile(t, "true")
	require.True(t, auditAsyncEnabledFrom(dir), "async_write: true 应开启异步")

	dir = writeAuditConfFile(t, "false")
	require.False(t, auditAsyncEnabledFrom(dir), "async_write: false 应为同步")

	// 段缺失（只有别的配置键）也按同步
	dir2 := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir2, "server.yaml"), []byte("server:\n  rest:\n    addr: \":7788\"\n"), 0o644))
	require.False(t, auditAsyncEnabledFrom(dir2), "缺 audit 段应按同步处理")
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
