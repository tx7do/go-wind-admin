package server

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/app/admin/service/internal/service"
)

func TestNewAsynqServer_NilConfigAndMiniredis(t *testing.T) {
	// nil config returns (nil, nil)
	bctxNil := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, bLogger.NopLogger())
	srv, err := NewAsynqServer(bctxNil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, srv)

	// Real wiring against miniredis + SQLite ent client
	mr := miniredis.RunT(t)
	entClient := enttest.NewEntClientForTest(t)

	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Asynq: &conf.Server_Asynq{
				RedisClientOpts: &conf.Server_Asynq_Uri{
					Uri: "redis://" + mr.Addr(),
				},
			},
		},
	}
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, cfg, bLogger.NopLogger())

	taskRepo := data.NewTaskRepo(bctx, entClient)
	taskSvc := service.NewTaskService(bctx, taskRepo, nil, nil, nil, nil, nil)
	msgSvc := service.NewInternalMessageService(bctx, nil, nil, nil, nil, nil, nil, 0)
	notifSvc := service.NewNotificationService(bctx, nil, nil, nil, nil, nil, nil, nil, nil)
	wfTimeout := service.NewWorkflowTimeoutScheduler(bctx, nil, nil, nil, nil, nil, nil, nil)
	monitorSvc := service.NewMonitorAlertService(bctx, nil, nil, nil, entClient)
	scriptRT := service.NewScriptRuntime(bctx, nil, nil, nil, nil, nil, nil)
	aiKnowSvc := &service.AiKnowledgeService{}
	aiDigestSvc := service.NewAiDigestService(bctx, nil, nil, nil, nil, entClient)
	watermarkSvc := service.NewPlanQuotaWatermarkService(bctx, nil, nil, nil, nil, entClient, nil)
	aiAgentSvc := service.NewAiAgentService(bctx, nil, nil, nil, nil, nil, nil, nil, nil)
	aiQuerySvc := service.NewAiQueryService(bctx, nil, nil, entClient, nil, nil)
	auditWriteHandler := &AuditLogWriteHandler{}

	srv, err = NewAsynqServer(bctx, taskSvc, msgSvc, notifSvc, monitorSvc, scriptRT, aiKnowSvc, aiDigestSvc, watermarkSvc, aiAgentSvc, aiQuerySvc, auditWriteHandler, wfTimeout)
	require.NoError(t, err)
	require.NotNil(t, srv)
}
