package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/pkg/mailtext"
	"go-wind-admin/pkg/task"
)

func TestNotificationService_ArchivedCleanupAndHelpers(t *testing.T) {
	// archivedRetentionFromHours branches
	d, clamped := archivedRetentionFromHours(0)
	require.Equal(t, archivedCleanupDefaultRetention, d)
	require.False(t, clamped)

	d, clamped = archivedRetentionFromHours(-5)
	require.Equal(t, archivedCleanupDefaultRetention, d)
	require.False(t, clamped)

	d, clamped = archivedRetentionFromHours(48)
	require.Equal(t, 48*time.Hour, d)
	require.False(t, clamped)

	// approvalFinishedStatusText zh-CN & en-US
	require.Equal(t, "Approved", approvalFinishedStatusText(mailtext.LocaleEnUS, workflowV1.WorkflowInstance_APPROVED))
	require.Equal(t, "Rejected", approvalFinishedStatusText(mailtext.LocaleEnUS, workflowV1.WorkflowInstance_REJECTED))
	require.Equal(t, "Withdrawn", approvalFinishedStatusText(mailtext.LocaleEnUS, workflowV1.WorkflowInstance_WITHDRAWN))
	require.Equal(t, "Suspended", approvalFinishedStatusText(mailtext.LocaleEnUS, workflowV1.WorkflowInstance_SUSPENDED))
	require.Equal(t, "99", approvalFinishedStatusText(mailtext.LocaleEnUS, workflowV1.WorkflowInstance_InstanceStatus(99)))

	require.Equal(t, "已通过", approvalFinishedStatusText(mailtext.LocaleZhCN, workflowV1.WorkflowInstance_APPROVED))
	require.Equal(t, "已驳回", approvalFinishedStatusText(mailtext.LocaleZhCN, workflowV1.WorkflowInstance_REJECTED))
	require.Equal(t, "已撤回", approvalFinishedStatusText(mailtext.LocaleZhCN, workflowV1.WorkflowInstance_WITHDRAWN))
	require.Equal(t, "挂起", approvalFinishedStatusText(mailtext.LocaleZhCN, workflowV1.WorkflowInstance_SUSPENDED))
	require.Equal(t, "99", approvalFinishedStatusText(mailtext.LocaleZhCN, workflowV1.WorkflowInstance_InstanceStatus(99)))

	// Empty asynqUri -> no-op
	noopSvc := &NotificationService{log: bLogger.NewHelper(bLogger.NopLogger())}
	insp, err := noopSvc.getArchivedInspector()
	require.NoError(t, err)
	require.Nil(t, insp)
	require.NoError(t, noopSvc.AsyncArchivedCleanup(task.NotificationArchivedCleanupTaskType, nil))

	// Invalid asynqUri -> error
	badSvc := &NotificationService{
		asynqUri: "invalid-uri",
		queue:    "default",
		log:      bLogger.NewHelper(bLogger.NopLogger()),
	}
	require.Error(t, badSvc.AsyncArchivedCleanup(task.NotificationArchivedCleanupTaskType, nil))

	// Miniredis: uninitialized queue returns nil (no-op), then initialized queue runs cleanly
	mr := miniredis.RunT(t)
	svc := &NotificationService{
		asynqUri: "redis://" + mr.Addr(),
		queue:    "default",
		log:      bLogger.NewHelper(bLogger.NopLogger()),
	}
	require.NoError(t, svc.AsyncArchivedCleanup(task.NotificationArchivedCleanupTaskType, nil))

	client := asynq.NewClient(asynq.RedisClientOpt{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	_, err = client.Enqueue(asynq.NewTask("demo:other", []byte(`{}`)), asynq.Queue("default"))
	require.NoError(t, err)

	require.NoError(t, svc.AsyncArchivedCleanup(task.NotificationArchivedCleanupTaskType, nil))

	// archivedRetention direct call
	ret := svc.archivedRetention(context.Background())
	require.Greater(t, ret, time.Duration(0))
}
