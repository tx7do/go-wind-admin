package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

func TestScriptRuntime_ResyncListenerAndHasTool(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())

	// nil redis paths are safe no-ops
	nilRT := NewScriptRuntime(bctx, nil, nil, nil, nil, nil, nil)
	require.False(t, nilRT.HasScriptTool("definitely_not_a_script_tool"))
	nilRT.NotifyResync(context.Background())
	nilRT.StartResyncListener(context.Background())
	nilRT.StopResyncListener()

	// miniredis pub/sub path: start listener, publish notify, stop cleanly (idempotent)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	entClient := enttest.NewEntClientForTest(t)
	scriptRepo := data.NewScriptRepo(bctx, entClient)

	rt := NewScriptRuntime(bctx, scriptRepo, rdb, nil, nil, nil, nil)
	ctx, cancel := context.WithCancel(enttest.NewSystemContext(context.Background()))
	defer cancel()

	rt.StartResyncListener(ctx)
	time.Sleep(30 * time.Millisecond)
	rt.NotifyResync(ctx)
	time.Sleep(30 * time.Millisecond)
	rt.StopResyncListener()
	// Idempotent stop
	rt.StopResyncListener()
}
