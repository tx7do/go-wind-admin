package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	demoV1 "go-wind-admin/api/gen/go/demo/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	printV1 "go-wind-admin/api/gen/go/print/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

func TestValidateRuleAudienceAndEnsureOwned(t *testing.T) {
	// INTERNAL
	require.Error(t, validateRuleAudience(&notificationV1.NotificationRule{Channel: notificationV1.Channel_INTERNAL.Enum()}))
	require.NoError(t, validateRuleAudience(&notificationV1.NotificationRule{
		Channel: notificationV1.Channel_INTERNAL.Enum(),
		UserIds: []int64{1},
	}))

	// EMAIL
	require.Error(t, validateRuleAudience(&notificationV1.NotificationRule{Channel: notificationV1.Channel_EMAIL.Enum()}))
	require.NoError(t, validateRuleAudience(&notificationV1.NotificationRule{
		Channel: notificationV1.Channel_EMAIL.Enum(),
		Emails:  []string{"a@b.com"},
	}))

	// SMS (missing phones, missing template code, valid)
	require.Error(t, validateRuleAudience(&notificationV1.NotificationRule{Channel: notificationV1.Channel_SMS.Enum()}))
	require.Error(t, validateRuleAudience(&notificationV1.NotificationRule{
		Channel: notificationV1.Channel_SMS.Enum(),
		Phones:  []string{"13800138000"},
	}))
	require.NoError(t, validateRuleAudience(&notificationV1.NotificationRule{
		Channel:         notificationV1.Channel_SMS.Enum(),
		Phones:          []string{"13800138000"},
		SmsTemplateCode: trans.Ptr("SMS_001"),
	}))

	// WEBHOOK
	require.Error(t, validateRuleAudience(&notificationV1.NotificationRule{Channel: notificationV1.Channel_WEBHOOK.Enum()}))
	require.NoError(t, validateRuleAudience(&notificationV1.NotificationRule{
		Channel:    notificationV1.Channel_WEBHOOK.Enum(),
		WebhookUrl: trans.Ptr("https://example.com/hook"),
	}))

	// ensureRuleOwned
	svc := &NotificationRuleService{log: bLogger.NewHelper(bLogger.NopLogger())}
	require.Error(t, svc.ensureRuleOwned(context.Background(), &notificationV1.NotificationRule{}))

	platCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
	})
	require.NoError(t, svc.ensureRuleOwned(platCtx, &notificationV1.NotificationRule{TenantId: trans.Ptr(int64(99))}))

	t1Ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   2,
		TenantId: trans.Ptr(int64(1)),
	})
	require.NoError(t, svc.ensureRuleOwned(t1Ctx, &notificationV1.NotificationRule{TenantId: trans.Ptr(int64(1))}))
	require.Error(t, svc.ensureRuleOwned(t1Ctx, &notificationV1.NotificationRule{TenantId: trans.Ptr(int64(2))}))
	require.Error(t, svc.ensureRuleOwned(t1Ctx, &notificationV1.NotificationRule{TenantId: trans.Ptr(int64(0))}))
}

func TestLeaveRequestService_TerminalCallbackAndStatusMap(t *testing.T) {
	// leaveStatusOf
	s, ok := leaveStatusOf(workflowV1.WorkflowInstance_APPROVED)
	require.True(t, ok)
	require.Equal(t, demoV1.LeaveStatus_APPROVED, s)

	s, ok = leaveStatusOf(workflowV1.WorkflowInstance_REJECTED)
	require.True(t, ok)
	require.Equal(t, demoV1.LeaveStatus_REJECTED, s)

	s, ok = leaveStatusOf(workflowV1.WorkflowInstance_WITHDRAWN)
	require.True(t, ok)
	require.Equal(t, demoV1.LeaveStatus_WITHDRAWN, s)

	_, ok = leaveStatusOf(workflowV1.WorkflowInstance_SUSPENDED)
	require.False(t, ok)

	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	repo := data.NewLeaveRequestRepo(bctx, entClient)
	svc := &LeaveRequestService{
		log:  bLogger.NewHelper(bLogger.NopLogger()),
		repo: repo,
	}
	sysCtx := enttest.NewSystemContext(context.Background())

	// No request bound yet -> returns silently
	svc.onInstanceTerminal(sysCtx, 1, 777, 1, workflowV1.WorkflowInstance_APPROVED)

	today := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	id, err := repo.Create(sysCtx, 1, 10, &demoV1.ApplyLeaveRequest{
		LeaveType: demoV1.LeaveType_ANNUAL,
		Reason:    "callback test",
	}, today, today, 1)
	require.NoError(t, err)
	require.NoError(t, repo.SetInstanceID(sysCtx, 1, id, 888))

	// Business mismatch -> skipped, stays PENDING
	svc.onInstanceTerminal(sysCtx, 1, 888, id+1, workflowV1.WorkflowInstance_APPROVED)
	row, err := repo.Get(sysCtx, 1, id)
	require.NoError(t, err)
	require.Equal(t, demoV1.LeaveStatus_PENDING, row.GetStatus())

	// Unmapped status -> skipped, stays PENDING
	svc.onInstanceTerminal(sysCtx, 1, 888, id, workflowV1.WorkflowInstance_SUSPENDED)
	row, err = repo.Get(sysCtx, 1, id)
	require.NoError(t, err)
	require.Equal(t, demoV1.LeaveStatus_PENDING, row.GetStatus())

	// Happy writeback -> APPROVED
	svc.onInstanceTerminal(sysCtx, 1, 888, id, workflowV1.WorkflowInstance_APPROVED)
	row, err = repo.Get(sysCtx, 1, id)
	require.NoError(t, err)
	require.Equal(t, demoV1.LeaveStatus_APPROVED, row.GetStatus())

	// Replay -> idempotent, stays APPROVED
	svc.onInstanceTerminal(sysCtx, 1, 888, id, workflowV1.WorkflowInstance_REJECTED)
	row, err = repo.Get(sysCtx, 1, id)
	require.NoError(t, err)
	require.Equal(t, demoV1.LeaveStatus_APPROVED, row.GetStatus())
}

func TestMiscGuards_RenderPdfAndIsTruthyEnv(t *testing.T) {
	ptSvc := &PrintTemplateService{log: bLogger.NewHelper(bLogger.NopLogger())}
	_, err := ptSvc.RenderPdf(context.Background(), nil)
	require.Error(t, err)
	_, err = ptSvc.RenderPdf(context.Background(), &printV1.RenderPrintTemplateRequest{Html: "   "})
	require.Error(t, err)

	require.True(t, isTruthyEnv("1"))
	require.True(t, isTruthyEnv("true"))
	require.True(t, isTruthyEnv("YES"))
	require.False(t, isTruthyEnv("0"))
	require.False(t, isTruthyEnv(""))
}
