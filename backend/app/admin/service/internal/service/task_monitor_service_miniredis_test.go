package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	taskV1 "go-wind-admin/api/gen/go/task/service/v1"
	"go-wind-admin/pkg/middleware/auth"
)

func TestTaskMonitorService_InspectSystemTasksWithMiniredis(t *testing.T) {
	mr := miniredis.RunT(t)
	uri := "redis://" + mr.Addr()

	svc := &TaskMonitorService{
		asynqUri: uri,
		queue:    "default",
		log:      bLogger.NewHelper(bLogger.NopLogger()),
	}

	adminCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		Username:        trans.Ptr("admin"),
		Roles:           []string{"super:admin"},
		IsPlatformAdmin: trans.Ptr(true),
	})
	userCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   2,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("user"),
		Roles:    []string{"tenant:user"},
	})

	// Non-admin rejected
	_, err := svc.InspectSystemTasks(userCtx, &taskV1.InspectSystemTasksRequest{})
	require.Error(t, err)

	// Invalid URI returns error
	badSvc := &TaskMonitorService{
		asynqUri: "not-a-redis-uri",
		queue:    "default",
		log:      bLogger.NewHelper(bLogger.NopLogger()),
	}
	_, err = badSvc.InspectSystemTasks(adminCtx, &taskV1.InspectSystemTasksRequest{})
	require.Error(t, err)

	// NewTaskMonitorService constructor with nil config
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	constructed := NewTaskMonitorService(bctx)
	require.NotNil(t, constructed)

	// Uninitialized queue in asynq returns queue-not-found error
	_, err = svc.InspectSystemTasks(adminCtx, &taskV1.InspectSystemTasksRequest{})
	require.Error(t, err)

	// Enqueue a pending task and a scheduled task into miniredis
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	_, err = client.Enqueue(asynq.NewTask("demo:pending", []byte(`{}`)), asynq.Queue("default"))
	require.NoError(t, err)

	_, err = client.Enqueue(asynq.NewTask("demo:pending", []byte(`{}`)), asynq.Queue("default"), asynq.ProcessIn(10*time.Second))
	require.NoError(t, err)

	// Inspect sees pending task summary
	resp, err := svc.InspectSystemTasks(adminCtx, &taskV1.InspectSystemTasksRequest{})
	require.NoError(t, err)
	require.Equal(t, "default", resp.GetQueue())
	require.NotEmpty(t, resp.GetSummaries())
	require.Equal(t, "demo:pending", resp.GetSummaries()[0].GetTaskType())
	require.Equal(t, uint32(1), resp.GetSummaries()[0].GetPending())

	// Second call reuses cached inspector
	insp1, err := svc.getInspector()
	require.NoError(t, err)
	insp2, err := svc.getInspector()
	require.NoError(t, err)
	require.Same(t, insp1, insp2)
}
