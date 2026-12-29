package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

func newNotificationTemplateServiceForTest(t *testing.T) (*NotificationTemplateService, context.Context, context.Context) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	repo := data.NewNotificationTemplateRepo(bctx, entClient)
	svc := NewNotificationTemplateService(bctx, repo)

	sysCtx := enttest.NewSystemContext(context.Background())
	adminCtx := auth.NewContext(sysCtx, &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		Username:        trans.Ptr("admin"),
		Roles:           []string{"super:admin"},
		IsPlatformAdmin: trans.Ptr(true),
	})
	userCtx := auth.NewContext(sysCtx, &authenticationV1.UserTokenPayload{
		UserId:   2,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("tenant-user"),
		Roles:    []string{"tenant:user"},
	})
	return svc, adminCtx, userCtx
}

func TestNotificationTemplateService_CRUDAndRender(t *testing.T) {
	svc, adminCtx, userCtx := newNotificationTemplateServiceForTest(t)

	// Non-admin rejected across endpoints
	_, err := svc.ListNotificationTemplate(userCtx, &paginationV1.PagingRequest{})
	require.Error(t, err)
	_, err = svc.GetNotificationTemplate(userCtx, &notificationV1.GetNotificationTemplateRequest{QueryBy: &notificationV1.GetNotificationTemplateRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = svc.CreateNotificationTemplate(userCtx, &notificationV1.CreateNotificationTemplateRequest{})
	require.Error(t, err)
	_, err = svc.UpdateNotificationTemplate(userCtx, &notificationV1.UpdateNotificationTemplateRequest{})
	require.Error(t, err)
	_, err = svc.DeleteNotificationTemplate(userCtx, &notificationV1.DeleteNotificationTemplateRequest{Id: 1})
	require.Error(t, err)
	_, err = svc.RenderNotificationTemplate(userCtx, &notificationV1.RenderNotificationTemplateRequest{Id: 1})
	require.Error(t, err)

	// Nil guards
	_, err = svc.CreateNotificationTemplate(adminCtx, nil)
	require.Error(t, err)
	_, err = svc.UpdateNotificationTemplate(adminCtx, nil)
	require.Error(t, err)
	_, err = svc.GetNotificationTemplate(adminCtx, &notificationV1.GetNotificationTemplateRequest{})
	require.Error(t, err)

	// Create
	created, err := svc.CreateNotificationTemplate(adminCtx, &notificationV1.CreateNotificationTemplateRequest{
		Data: &notificationV1.NotificationTemplate{
			Code:            trans.Ptr("welcome_mail"),
			Name:            trans.Ptr("Welcome Mail"),
			TitleTemplate:   trans.Ptr("Hello {{name}}"),
			ContentTemplate: trans.Ptr("Code is {{code}}."),
		},
	})
	require.NoError(t, err)
	require.Greater(t, created.GetId(), int64(0))
	require.Equal(t, "welcome_mail", created.GetCode())

	// Get by id and by code and missing code
	byID, err := svc.GetNotificationTemplate(adminCtx, &notificationV1.GetNotificationTemplateRequest{
		QueryBy: &notificationV1.GetNotificationTemplateRequest_Id{Id: created.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, created.GetId(), byID.GetId())

	byCode, err := svc.GetNotificationTemplate(adminCtx, &notificationV1.GetNotificationTemplateRequest{
		QueryBy: &notificationV1.GetNotificationTemplateRequest_Code{Code: "welcome_mail"},
	})
	require.NoError(t, err)
	require.Equal(t, created.GetId(), byCode.GetId())

	_, err = svc.GetNotificationTemplate(adminCtx, &notificationV1.GetNotificationTemplateRequest{
		QueryBy: &notificationV1.GetNotificationTemplateRequest_Code{Code: "no_such_code"},
	})
	require.Error(t, err)

	// List
	list, err := svc.ListNotificationTemplate(adminCtx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), list.GetTotal())

	// Render success + missing placeholder errors
	rendered, err := svc.RenderNotificationTemplate(adminCtx, &notificationV1.RenderNotificationTemplateRequest{
		Id:        created.GetId(),
		Variables: map[string]string{"name": "Alice", "code": "123456"},
	})
	require.NoError(t, err)
	require.Equal(t, "Hello Alice", rendered.GetTitle())
	require.Equal(t, "Code is 123456.", rendered.GetContent())

	_, err = svc.RenderNotificationTemplate(adminCtx, &notificationV1.RenderNotificationTemplateRequest{
		Id:        created.GetId(),
		Variables: map[string]string{"code": "123456"},
	})
	require.Error(t, err)

	_, err = svc.RenderNotificationTemplate(adminCtx, &notificationV1.RenderNotificationTemplateRequest{
		Id:        created.GetId(),
		Variables: map[string]string{"name": "Alice"},
	})
	require.Error(t, err)

	// Update
	_, err = svc.UpdateNotificationTemplate(adminCtx, &notificationV1.UpdateNotificationTemplateRequest{
		Id: created.GetId(),
		Data: &notificationV1.NotificationTemplate{
			Id:   trans.Ptr(created.GetId()),
			Name: trans.Ptr("Welcome Mail V2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// Delete
	_, err = svc.DeleteNotificationTemplate(adminCtx, &notificationV1.DeleteNotificationTemplateRequest{
		Id: created.GetId(),
	})
	require.NoError(t, err)

	_, err = svc.GetNotificationTemplate(adminCtx, &notificationV1.GetNotificationTemplateRequest{
		QueryBy: &notificationV1.GetNotificationTemplateRequest_Id{Id: created.GetId()},
	})
	require.Error(t, err)
}

func TestRenderTemplate_EdgeCases(t *testing.T) {
	out, err := renderTemplate("", map[string]string{"a": "1"})
	require.NoError(t, err)
	require.Equal(t, "", out)

	// Empty vars with static text passes; with placeholder fails
	out, err = renderTemplate("plain text", nil)
	require.NoError(t, err)
	require.Equal(t, "plain text", out)

	_, err = renderTemplate("hello {{user}}", nil)
	require.Error(t, err)

	// Unclosed brace preserved as literal
	out, err = renderTemplate("json {\"k\": {{unclosed}", map[string]string{"x": "1"})
	require.NoError(t, err)
	require.Equal(t, "json {\"k\": {{unclosed}", out)

	// Empty placeholder preserved as literal
	out, err = renderTemplate("empty {{ }} end", map[string]string{"x": "1"})
	require.NoError(t, err)
	require.Equal(t, "empty {{ }} end", out)

	// currentUserId without auth context returns 0
	require.Equal(t, int64(0), currentUserId(context.Background()))
}
