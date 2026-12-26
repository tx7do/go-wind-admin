package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	internalMessageV1 "go-wind-admin/api/gen/go/internal_message/service/v1"
	scriptV1 "go-wind-admin/api/gen/go/script/service/v1"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

// TestScriptService_RequiresPlatformAdmin 脚本以平台权限在服务端执行：
// 平台侧（租户 0）的普通用户不得写入或试运行脚本。
func TestScriptService_RequiresPlatformAdmin(t *testing.T) {
	svc, client := newScriptServiceForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	admin := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)})
	user := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 7})

	draft := func(name, source string) *scriptV1.Script {
		return &scriptV1.Script{
			Name:      trans.Ptr(name),
			Language:  scriptV1.Language_LUA.Enum(),
			Source:    trans.Ptr(source),
			IsEnabled: trans.Ptr(false),
		}
	}

	_, err := svc.Create(admin, &scriptV1.CreateScriptRequest{Data: draft("guard_admin", "return 1")})
	require.NoError(t, err)
	row, err := client.Script.Query().Only(ctx)
	require.NoError(t, err)

	t.Run("create", func(t *testing.T) {
		_, err := svc.Create(user, &scriptV1.CreateScriptRequest{Data: draft("guard_user", "return 1")})
		require.True(t, adminV1.IsForbidden(err), "got %v", err)
	})
	t.Run("update", func(t *testing.T) {
		_, err := svc.Update(user, &scriptV1.UpdateScriptRequest{Id: row.ID, Data: draft("guard_admin", "return 2")})
		require.True(t, adminV1.IsForbidden(err), "got %v", err)
	})
	t.Run("test run", func(t *testing.T) {
		resp, err := svc.TestRun(user, &scriptV1.TestRunScriptRequest{
			Target: &scriptV1.TestRunScriptRequest_Draft{Draft: draft("guard_run", "local x = 1")},
		})
		require.True(t, adminV1.IsForbidden(err), "script ran: success=%v err=%v", resp.GetSuccess(), err)
	})
	t.Run("delete", func(t *testing.T) {
		_, err := svc.Delete(user, &scriptV1.DeleteScriptRequest{Ids: []int64{row.ID}})
		require.True(t, adminV1.IsForbidden(err), "got %v", err)
	})
}

// TestRedisCacheMonitorService_RequiresPlatformAdmin Redis 运行信息是全平台口径。
func TestRedisCacheMonitorService_RequiresPlatformAdmin(t *testing.T) {
	svc := &RedisCacheMonitorService{log: bLogger.NewHelper(bLogger.NopLogger())}

	_, err := svc.Get(tenantUserCtx(201, 5), nil)
	require.True(t, adminV1.IsForbidden(err), "got %v", err)

	admin := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)})
	_, err = svc.Get(admin, nil)
	require.NoError(t, err)
}

// TestInternalMessageService_AccessControl 消息管理归管理员；普通用户只能读
// 自己发出或收到的消息（收件箱详情页要读消息本体）。
func TestInternalMessageService_AccessControl(t *testing.T) {
	const tenantID, sender, recipient, outsider = int64(5), int64(201), int64(202), int64(203)

	svc := newInternalMessageServiceForTest(t)
	tenantAdmin := auth.NewContext(tenantUserCtx(299, tenantID), &authenticationV1.UserTokenPayload{
		UserId: 299, TenantId: trans.Ptr(tenantID), IsTenantAdmin: trans.Ptr(true),
	})

	msg, err := svc.internalMessageRepo.Create(tenantUserCtx(sender, tenantID), &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:     trans.Ptr("title"),
			Content:   trans.Ptr("BUGHUNT-MARKER-PRIVATE"),
			Status:    internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:      internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
			CreatedBy: trans.Ptr(sender),
		},
	})
	require.NoError(t, err)
	_, err = svc.internalMessageRecipientRepo.Create(tenantUserCtx(sender, tenantID), &internalMessageV1.InternalMessageRecipient{
		TenantId:        trans.Ptr(tenantID),
		MessageId:       trans.Ptr(msg.GetId()),
		RecipientUserId: trans.Ptr(recipient),
		Status:          trans.Ptr(internalMessageV1.InternalMessageRecipient_RECEIVED),
	})
	require.NoError(t, err)

	get := &internalMessageV1.GetInternalMessageRequest{QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: msg.GetId()}}
	for name, uid := range map[string]int64{"sender": sender, "recipient": recipient} {
		t.Run(name+" reads the message", func(t *testing.T) {
			got, err := svc.GetMessage(tenantUserCtx(uid, tenantID), get)
			require.NoError(t, err)
			require.Equal(t, "BUGHUNT-MARKER-PRIVATE", got.GetContent())
		})
	}
	t.Run("tenant admin lists messages", func(t *testing.T) {
		list, err := svc.ListMessage(tenantAdmin, &paginationV1.PagingRequest{})
		require.NoError(t, err)
		require.Len(t, list.GetItems(), 1)
	})

	user := tenantUserCtx(outsider, tenantID)
	t.Run("other user get", func(t *testing.T) {
		got, err := svc.GetMessage(user, get)
		require.True(t, adminV1.IsForbidden(err), "content=%q err=%v", got.GetContent(), err)
	})
	t.Run("other user list", func(t *testing.T) {
		list, err := svc.ListMessage(user, &paginationV1.PagingRequest{})
		require.True(t, adminV1.IsForbidden(err), "items=%d err=%v", len(list.GetItems()), err)
	})
	t.Run("other user create", func(t *testing.T) {
		_, err := svc.CreateMessage(user, &internalMessageV1.CreateInternalMessageRequest{Data: &internalMessageV1.InternalMessage{Title: trans.Ptr("x")}})
		require.True(t, adminV1.IsForbidden(err), "got %v", err)
	})
	t.Run("other user send", func(t *testing.T) {
		_, err := svc.SendMessage(user, &internalMessageV1.SendMessageRequest{Title: trans.Ptr("x"), Content: "x"})
		require.True(t, adminV1.IsForbidden(err), "got %v", err)
	})
	t.Run("other user update", func(t *testing.T) {
		_, err := svc.UpdateMessage(user, &internalMessageV1.UpdateInternalMessageRequest{
			Id: msg.GetId(), Data: &internalMessageV1.InternalMessage{Content: trans.Ptr("changed")},
		})
		require.True(t, adminV1.IsForbidden(err), "got %v", err)
	})
	t.Run("other user delete", func(t *testing.T) {
		_, err := svc.DeleteMessage(user, &internalMessageV1.DeleteInternalMessageRequest{
			QueryBy: &internalMessageV1.DeleteInternalMessageRequest_Id{Id: msg.GetId()},
		})
		require.True(t, adminV1.IsForbidden(err), "got %v", err)
	})
	t.Run("platform user without admin role revoke", func(t *testing.T) {
		own, err := svc.internalMessageRepo.Create(tenantUserCtx(sender, tenantID), &internalMessageV1.CreateInternalMessageRequest{
			Data: &internalMessageV1.InternalMessage{Title: trans.Ptr("title"), CreatedBy: trans.Ptr(sender)},
		})
		require.NoError(t, err)
		_, err = svc.RevokeMessage(tenantUserCtx(9, 0), &internalMessageV1.RevokeMessageRequest{MessageId: own.GetId()})
		require.True(t, adminV1.IsForbidden(err), "got %v", err)
	})
	t.Run("workflow notification of an ordinary user", func(t *testing.T) {
		count := func() int {
			list, err := svc.internalMessageRepo.List(enttest.NewSystemContext(context.Background()), &paginationV1.PagingRequest{})
			require.NoError(t, err)
			return len(list.GetItems())
		}
		before := count()
		scheduler := &WorkflowTimeoutScheduler{log: svc.log, notificationService: svc}
		scheduler.sendNotify(user, []int64{recipient}, "approval", "please approve")
		require.Equal(t, before+1, count(), "server-side notifications are not restricted to administrators")
	})
}
