package server

import (
	"context"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	auditV1 "go-wind-admin/api/gen/go/audit/service/v1"
	"go-wind-admin/pkg/audit"
)

// TestAuditAsyncWriteEnabled GOWIND_AUDIT_ASYNC 开关解析：缺省/非法值一律按
// 同步处理（默认同步），true/1 显式开启异步。
func TestAuditAsyncWriteEnabled(t *testing.T) {
	t.Setenv("GOWIND_AUDIT_ASYNC", "")
	require.False(t, auditAsyncWriteEnabled(), "缺省应为同步模式")

	t.Setenv("GOWIND_AUDIT_ASYNC", "true")
	require.True(t, auditAsyncWriteEnabled(), "true 应开启异步")

	t.Setenv("GOWIND_AUDIT_ASYNC", "1")
	require.True(t, auditAsyncWriteEnabled(), "1 应开启异步")

	t.Setenv("GOWIND_AUDIT_ASYNC", "false")
	require.False(t, auditAsyncWriteEnabled(), "false 应为同步模式")

	t.Setenv("GOWIND_AUDIT_ASYNC", "garbage")
	require.False(t, auditAsyncWriteEnabled(), "非法取值应按同步处理")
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

// TestWriteAuditLog_AsyncMode 异步模式（enqueuer 非空）应入队且不落库；
// 入队失败时告警并回退同步落库（失败构造：nil enqueuer 不适用，这里只验成功路）。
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
