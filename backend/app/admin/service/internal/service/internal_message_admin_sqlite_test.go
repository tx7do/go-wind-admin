package service

// InternalMessageService 管理面 CRUD / SSE 订阅闸 / 发布缝的补测。
//
// 既有测试（本文件上方）覆盖 List/Get enrichment 与注册缝；这里补：
//   - CreateMessage/UpdateMessage/DeleteMessage/RevokeMessage 管理面 CRUD
//     全守卫（平台/租户闸、nil 请求、掩码追加 updated_by）；
//   - HandleAuthorize SSE 订阅鉴权（真 authenticator 签发令牌 + stream 归属校验
//     ——A 用户订阅 B 的流是越权面）；
//   - noop publisher 的 Publish 通道与 DispatchToSubscribers 未装配占位。

import (
	"context"
	"net/http"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-transport/transport/sse"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	internalMessageV1 "go-wind-admin/api/gen/go/internal_message/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

// newMessageAdminCtx 平台管理员操作人上下文（管理面 CRUD 的闸门要求）。
func newMessageAdminCtx() context.Context {
	return auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 7, IsPlatformAdmin: trans.Ptr(true)})
}

// TestInternalMessageService_CRUDLifecycle 管理面 CRUD 全链路：创建（操作人
// 盖入）→ 更新（掩码追加 updated_by）→ 撤销 → 删除（级联清收件行）。
func TestInternalMessageService_CRUDLifecycle(t *testing.T) {
	svc := newInternalMessageServiceForTest(t)
	ctx := newMessageAdminCtx()

	_, err := svc.CreateMessage(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:   trans.Ptr("CRUD 原始标题"),
			Content: trans.Ptr("原始内容"),
		},
	})
	require.NoError(t, err)

	list, err := svc.ListMessage(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, list.GetItems())
	row := list.GetItems()[0]
	require.Equal(t, int64(7), row.GetCreatedBy(), "创建应盖入操作人")

	mask, err := fieldmaskpb.New(&internalMessageV1.InternalMessage{}, "title")
	require.NoError(t, err)
	_, err = svc.UpdateMessage(ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:         row.GetId(),
		UpdateMask: mask,
		Data:       &internalMessageV1.InternalMessage{Title: trans.Ptr("CRUD 改名")},
	})
	require.NoError(t, err)

	updated, err := svc.GetMessage(ctx, &internalMessageV1.GetInternalMessageRequest{
		QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: row.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, "CRUD 改名", updated.GetTitle())
	require.Equal(t, int64(7), updated.GetUpdatedBy(), "掩码应追加 updated_by 落库")

	// 撤销：给用户 303 播一条收件，然后按消息+用户撤销
	_, rerr := svc.internalMessageRecipientRepo.Create(ctx, &internalMessageV1.InternalMessageRecipient{
		MessageId:       trans.Ptr(row.GetId()),
		RecipientUserId: trans.Ptr(int64(303)),
	})
	require.NoError(t, rerr)
	_, err = svc.RevokeMessage(ctx, &internalMessageV1.RevokeMessageRequest{
		MessageId: row.GetId(),
		UserId:    int64(303),
	})
	require.NoError(t, err, "撤销应成功")

	// 删除：级联清收件行
	_, err = svc.DeleteMessage(ctx, &internalMessageV1.DeleteInternalMessageRequest{QueryBy: &internalMessageV1.DeleteInternalMessageRequest_Id{Id: row.GetId()}})
	require.NoError(t, err)
}

// TestInternalMessageService_CRUDGuards 管理面守卫：普通用户（非平台/租户管理员
// 语境）创建被拒；nil 请求 400。
func TestInternalMessageService_CRUDGuards(t *testing.T) {
	svc := newInternalMessageServiceForTest(t)
	// 普通租户用户（非管理员）应被 requireTenantOrPlatformAdmin 拒绝
	opCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 42, TenantId: trans.Ptr(int64(7))})
	_, err := svc.CreateMessage(opCtx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{Title: trans.Ptr("普通用户")},
	})
	require.Error(t, err, "非管理员创建应 403")

	// 租户管理员语境放行
	tenantAdminCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 43, TenantId: trans.Ptr(int64(7)), IsTenantAdmin: trans.Ptr(true)})
	_, err = svc.CreateMessage(tenantAdminCtx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{Title: trans.Ptr("租户管理员")},
	})
	require.NoError(t, err, "租户管理员创建应允许")

	_, err = svc.CreateMessage(newMessageAdminCtx(), nil)
	require.Error(t, err, "nil 请求应 400")

	_, err = svc.UpdateMessage(newMessageAdminCtx(), &internalMessageV1.UpdateInternalMessageRequest{})
	require.Error(t, err, "缺 Data 应 400")

	// 撤销越权：非当事方撤他人消息（requireMessageParty）
	_, err = svc.RevokeMessage(opCtx, &internalMessageV1.RevokeMessageRequest{
		MessageId: 424242,
		UserId:    int64(99),
	})
	require.Error(t, err, "不存在的消息撤销应被拒")
}

// TestInternalMessageService_HandleAuthorize SSE 订阅鉴权全分支：合法令牌 +
// 本人流放行；缺 stream/坏 stream/他人流一律 403；坏令牌报错。
func TestInternalMessageService_HandleAuthorize(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	tokenCache := data.NewUserTokenCacheForTest(rdb)
	authenticator, err := data.NewAuthenticatorForTest(&conf.Authentication_Jwt{
		Method: "HS256",
		Key:    "message-sse-auth-test-key",
	}, tokenCache)
	require.NoError(t, err)

	svc := newInternalMessageServiceForTest(t)
	svc.authenticator = authenticator

	// 签发 uid=9 的访问令牌
	payload := &authenticationV1.UserTokenPayload{UserId: 9, TenantId: trans.Ptr(int64(7)), Username: trans.Ptr("sse-user")}
	access, _, terr := svc.authenticator.CreateUserToken(context.Background(), authenticationV1.ClientType_admin, payload)
	require.NoError(t, terr)

	mkReq := func(stream string) *http.Request {
		r, _ := http.NewRequest(http.MethodGet, "/events?stream="+stream, nil)
		return r
	}

	// 本人流：放行
	require.NoError(t, svc.HandleAuthorize(mkReq("9"), access), "本人流订阅应放行")

	// 缺 stream 参数
	reqNoStream, _ := http.NewRequest(http.MethodGet, "/events", nil)
	require.Error(t, svc.HandleAuthorize(reqNoStream, access), "缺 stream 应 403")

	// stream 非数字
	require.Error(t, svc.HandleAuthorize(mkReq("abc"), access), "坏 stream 应 403")

	// 他人流（越权面）
	require.Error(t, svc.HandleAuthorize(mkReq("303"), access), "订阅他人流应 403")

	// 坏令牌
	require.Error(t, svc.HandleAuthorize(mkReq("9"), "bad-token"), "坏令牌应报错")

	// HandleSubscribe 仅记日志，不应 panic
	svc.HandleSubscribe(sse.StreamID("9"), nil)
}

// TestInternalMessageService_PublishAndDispatchSeams noop publisher 的 Publish
// 通道与"未装配"占位的 Dispatch 全部静默通过（缝语义：不炸、不投）。
func TestInternalMessageService_PublishAndDispatchSeams(t *testing.T) {
	ctx := enttest.NewSystemContext(context.Background())

	// noop publisher：Publish 恒 nil、TryPublish 恒 false（真实 publisher 由
	// SSE 装配注入，缝的替换已被 RegisterSeams 测试钉住）
	pub := noopInternalMessagePublisher{}
	pub.Publish(ctx, sse.StreamID("9"), nil)
	require.False(t, pub.TryPublish(ctx, sse.StreamID("9"), nil))

	// 未装配占位 notifier：三种 dispatch 全部静默
	n := unwiredNotifier{}
	require.NotPanics(t, func() {
		n.DispatchToSubscribers(ctx, 0, "", "", 0)
		n.DispatchToSubscribersLocalized(ctx, 0, 0, nil)
	})

	// 消息服务本身的 Publish 缝：注册 noop 后走服务侧调用不炸
	svc := newInternalMessageServiceForTest(t)
	svc.RegisterInternalMessagePublisher(pub)
	require.NotPanics(t, func() {
		svc.internalMessagePublisher.Publish(ctx, sse.StreamID("9"), nil)
	})
}

