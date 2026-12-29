package service

// UserProfileService 联系方式绑定（BindContact / VerifyContact）的端到端测试。
//
// 两条绑定链路（邮箱走 CONTACT_BIND_CODE 事件、手机号显式点名 SMS 渠道——
// 存量库没有 PHONE_BIND_CODE 路由规则行，依赖路由等于让手机绑定在老实例必败）
// 与防 CSRF 的 verify-and-delete 消费型验证码全部走真组件：
// vcodeCache 用 miniredis，notifier 用 fakeNotifier，凭证/用户仓库用 SQLite。
// 验证码经 miniredis 直读（消费即删，测试无法从响应拿到）。

import (
	"context"
	"errors"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	bBootstrap "github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent/usercredential"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

// newContactBindServiceForTest 白盒装配 UserProfileService 的绑定链路：
// vcodeCache=miniredis 真 Redis，notifier=fake 桩，凭证/用户仓库=SQLite。
func newContactBindServiceForTest(t *testing.T) (*UserProfileService, *fakeNotifier, *miniredis.Miniredis) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bctx := bBootstrap.NewContextWithParam(
		context.Background(),
		&conf.AppInfo{},
		&conf.Bootstrap{Data: &conf.Data{Redis: &conf.Data_Redis{Addr: mr.Addr()}}},
		bLogger.NopLogger(),
	)

	configRepo := data.NewConfigRepoForTest(entClient, rdb)
	userCredentialRepo := data.NewUserCredentialRepoForTest(entClient, data.NewPasswordCrypto(), configRepo)

	notifier := &fakeNotifier{}
	stub := &userProfileUserRepoStub{}
	svc := &UserProfileService{
		log:                bLogger.NewHelper(bLogger.NopLogger()),
		userRepo:           stub,
		userCredentialRepo: userCredentialRepo,
		notifier:           notifier,
		vcodeCache:         data.NewVCodeCache(bctx, rdb),
		mailer:             nil, // renderContactBindCode 走 mailtext 回落
	}
	return svc, notifier, mr
}

// contactBindOperator 操作人上下文（租户用户 9/7）。
func contactBindOperator(ctx context.Context) context.Context {
	return auth.NewContext(enttest.NewSystemContext(ctx), &authenticationV1.UserTokenPayload{
		UserId:   9,
		TenantId: trans.Ptr(int64(7)),
	})
}

// savedBindContactVCode 直读 miniredis 拿绑定验证码（消费即删语义下唯一取法）。
func savedBindContactVCode(t *testing.T, mr *miniredis.Miniredis, contact string) string {
	t.Helper()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	val, err := rdb.Get(context.Background(), "gowind:vcode:bind_contact:"+contact).Result()
	require.NoError(t, err, "绑定验证码应已写入 Redis")
	return val
}

// TestUserProfileContact_BindContactEmail 邮箱绑定第一步：CONTACT_BIND_CODE 事件
// 出站，验证码落 Redis，且未创建任何凭证（凭证只在第二步 VerifyContact 建）。
func TestUserProfileContact_BindContactEmail(t *testing.T) {
	svc, notifier, mr := newContactBindServiceForTest(t)
	ctx := contactBindOperator(context.Background())

	_, err := svc.BindContact(ctx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Email{Email: &identityV1.BindEmailRequest{Email: "new@example.com"}},
	})
	require.NoError(t, err)

	require.Len(t, notifier.reqs, 1, "应经 notifier 直发一条验证码")
	req := notifier.reqs[0]
	require.Equal(t, notificationV1.EventType_CONTACT_BIND_CODE, req.GetEventType())
	require.Equal(t, "new@example.com", req.GetTarget())
	require.NotEmpty(t, req.GetContent(), "邮箱验证码应带渲染正文（mailtext 回落）")

	savedBindContactVCode(t, mr, "new@example.com") // 验证码已落 Redis
}

// TestUserProfileContact_BindContactPhone 手机号绑定第一步：显式点名 SMS 渠道
// （不依赖路由规则行），code 经 params 交给渠道。
func TestUserProfileContact_BindContactPhone(t *testing.T) {
	svc, notifier, mr := newContactBindServiceForTest(t)
	ctx := contactBindOperator(context.Background())

	_, err := svc.BindContact(ctx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Phone{Phone: &identityV1.BindPhoneRequest{Phone: "13800138000"}},
	})
	require.NoError(t, err)

	require.Len(t, notifier.reqs, 1)
	req := notifier.reqs[0]
	require.Equal(t, notificationV1.EventType_PHONE_BIND_CODE, req.GetEventType())
	require.Equal(t, notificationV1.Channel_SMS, req.GetChannel(), "手机绑定必须显式点名 SMS 渠道")
	require.NotEmpty(t, req.GetParams()["code"], "短信正文由服务商模板渲染，code 应经 params 传递")
	require.Equal(t, "13800138000", req.GetTarget())

	savedBindContactVCode(t, mr, "13800138000")
}

// TestUserProfileContact_BindContactGuards 入参守卫：空手机号 / 非法手机号 /
// 空邮箱 / 无联系方式，全部 400 且不出站。
func TestUserProfileContact_BindContactGuards(t *testing.T) {
	svc, notifier, _ := newContactBindServiceForTest(t)
	ctx := contactBindOperator(context.Background())

	cases := []struct {
		name string
		req  *identityV1.BindContactRequest
	}{
		{"空手机号", &identityV1.BindContactRequest{Contact: &identityV1.BindContactRequest_Phone{Phone: &identityV1.BindPhoneRequest{Phone: "  "}}}},
		{"非法手机号", &identityV1.BindContactRequest{Contact: &identityV1.BindContactRequest_Phone{Phone: &identityV1.BindPhoneRequest{Phone: "not-a-phone"}}}},
		{"空邮箱", &identityV1.BindContactRequest{Contact: &identityV1.BindContactRequest_Email{Email: &identityV1.BindEmailRequest{Email: ""}}}},
		{"无联系方式", &identityV1.BindContactRequest{}},
	}
	for _, c := range cases {
		_, err := svc.BindContact(ctx, c.req)
		require.Error(t, err, "%s 应被拒绝", c.name)
	}
	require.Empty(t, notifier.reqs, "守卫拒绝的请求不应出站")
}

// TestUserProfileContact_BindContactThrottled 发码频控：同联系方式 60s 内
// 第二次直接 400（该端点已鉴权，超频告知调用方而非静默）。
func TestUserProfileContact_BindContactThrottled(t *testing.T) {
	svc, _, _ := newContactBindServiceForTest(t)
	ctx := contactBindOperator(context.Background())

	req := &identityV1.BindContactRequest{Contact: &identityV1.BindContactRequest_Email{Email: &identityV1.BindEmailRequest{Email: "throttle@example.com"}}}
	_, err := svc.BindContact(ctx, req)
	require.NoError(t, err, "首次发码应成功")

	_, err = svc.BindContact(ctx, req)
	require.Error(t, err, "窗口内第二次发码应被频控拒绝")
}

// TestUserProfileContact_VerifyContactEmail 第二步：验证码校验通过后创建
// EMAIL 凭证（占位哈希 + ENABLED）并把 email 字段同步进 user 表。
func TestUserProfileContact_VerifyContactEmail(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bctx := bBootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{},
		&conf.Bootstrap{Data: &conf.Data{Redis: &conf.Data_Redis{Addr: mr.Addr()}}}, bLogger.NopLogger())
	configRepo := data.NewConfigRepoForTest(entClient, rdb)
	notifier := &fakeNotifier{}
	stub := &userProfileUserRepoStub{}
	svc := &UserProfileService{
		log:                bLogger.NewHelper(bLogger.NopLogger()),
		userRepo:           stub,
		userCredentialRepo: data.NewUserCredentialRepoForTest(entClient, data.NewPasswordCrypto(), configRepo),
		notifier:           notifier,
		vcodeCache:         data.NewVCodeCache(bctx, rdb),
	}
	ctx := contactBindOperator(context.Background())

	// 第一步：发码（顺带真实落入 miniredis）
	_, err := svc.BindContact(ctx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Email{Email: &identityV1.BindEmailRequest{Email: "verify@example.com"}},
	})
	require.NoError(t, err)
	code := savedBindContactVCode(t, mr, "verify@example.com")

	// 第二步：消费验证码完成绑定
	_, err = svc.VerifyContact(ctx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Email{Email: &identityV1.EmailVerification{Email: "verify@example.com", Code: code}},
	})
	require.NoError(t, err)

	// 凭证行：EMAIL 类型、占位哈希、启用、非主凭证
	rows, qErr := entClient.Client().UserCredential.Query().All(enttest.NewSystemContext(context.Background()))
	require.NoError(t, qErr)
	require.Len(t, rows, 1, "绑定成功应恰好落一条凭证")
	require.Equal(t, usercredential.IdentityTypeEmail, *rows[0].IdentityType)
	require.Equal(t, usercredential.CredentialTypePasswordHash, *rows[0].CredentialType)
	require.NotNil(t, rows[0].IsPrimary)
	require.False(t, *rows[0].IsPrimary, "绑定凭证不是主凭证")

	// user 表同步：email 字段更新被记录（经 stub userRepo.Update）
	require.Len(t, stub.capturedUpdates, 1, "user 表 email 字段应同步更新")
	upd := stub.capturedUpdates[0]
	require.Contains(t, upd.GetUpdateMask().GetPaths(), "email", "掩码应只含 email")
	require.Equal(t, "verify@example.com", upd.GetData().GetEmail())
}

// TestUserProfileContact_VerifyContactPhone 手机号绑定第二步：PHONE 凭证 +
// user 表 mobile 字段同步。
func TestUserProfileContact_VerifyContactPhone(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bctx := bBootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{},
		&conf.Bootstrap{Data: &conf.Data{Redis: &conf.Data_Redis{Addr: mr.Addr()}}}, bLogger.NopLogger())
	configRepo := data.NewConfigRepoForTest(entClient, rdb)
	stub := &userProfileUserRepoStub{}
	svc := &UserProfileService{
		log:                bLogger.NewHelper(bLogger.NopLogger()),
		userRepo:           stub,
		userCredentialRepo: data.NewUserCredentialRepoForTest(entClient, data.NewPasswordCrypto(), configRepo),
		notifier:           &fakeNotifier{},
		vcodeCache:         data.NewVCodeCache(bctx, rdb),
	}
	ctx := contactBindOperator(context.Background())

	_, err := svc.BindContact(ctx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Phone{Phone: &identityV1.BindPhoneRequest{Phone: "13900139000"}},
	})
	require.NoError(t, err)
	code := savedBindContactVCode(t, mr, "13900139000")

	_, err = svc.VerifyContact(ctx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Phone{Phone: &identityV1.PhoneVerification{Phone: "13900139000", Code: code}},
	})
	require.NoError(t, err)

	rows, qErr := entClient.Client().UserCredential.Query().All(enttest.NewSystemContext(context.Background()))
	require.NoError(t, qErr)
	require.Len(t, rows, 1)
	require.Equal(t, usercredential.IdentityTypePhone, *rows[0].IdentityType, "手机绑定应落 PHONE 类型凭证")

	require.Len(t, stub.capturedUpdates, 1)
	require.Contains(t, stub.capturedUpdates[0].GetUpdateMask().GetPaths(), "mobile")
	require.Equal(t, "13900139000", stub.capturedUpdates[0].GetData().GetMobile())
}

// TestUserProfileContact_VerifyContactGuards 验证码守卫：缺参 400；错码 400
// （消费型验证码 verify-and-delete——错码不消耗正确码的存在性）；验证通过后
// 同码重放 400（已删除）。
func TestUserProfileContact_VerifyContactGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bctx := bBootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{},
		&conf.Bootstrap{Data: &conf.Data{Redis: &conf.Data_Redis{Addr: mr.Addr()}}}, bLogger.NopLogger())
	configRepo := data.NewConfigRepoForTest(entClient, rdb)
	svc := &UserProfileService{
		log:                bLogger.NewHelper(bLogger.NopLogger()),
		userRepo:           &userProfileUserRepoStub{},
		userCredentialRepo: data.NewUserCredentialRepoForTest(entClient, data.NewPasswordCrypto(), configRepo),
		notifier:           &fakeNotifier{},
		vcodeCache:         data.NewVCodeCache(bctx, rdb),
	}
	ctx := contactBindOperator(context.Background())

	// 缺 code / 缺联系方式
	_, err := svc.VerifyContact(ctx, &identityV1.VerifyContactRequest{})
	require.Error(t, err, "无联系方式应 400")

	// 未发码直接校验 → 错码
	_, err = svc.VerifyContact(ctx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Email{Email: &identityV1.EmailVerification{Email: "ghost@example.com", Code: "000000"}},
	})
	require.Error(t, err, "未发码的联系方式应校验失败")

	// 正常发码后：错码失败 → 正码成功 → 重放失败
	_, err = svc.BindContact(ctx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Email{Email: &identityV1.BindEmailRequest{Email: "replay@example.com"}},
	})
	require.NoError(t, err)
	code := savedBindContactVCode(t, mr, "replay@example.com")

	_, err = svc.VerifyContact(ctx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Email{Email: &identityV1.EmailVerification{Email: "replay@example.com", Code: "wrong"}},
	})
	require.Error(t, err, "错码应被拒绝")

	_, err = svc.VerifyContact(ctx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Email{Email: &identityV1.EmailVerification{Email: "replay@example.com", Code: code}},
	})
	require.NoError(t, err, "正码应通过")

	_, err = svc.VerifyContact(ctx, &identityV1.VerifyContactRequest{
		Contact: &identityV1.VerifyContactRequest_Email{Email: &identityV1.EmailVerification{Email: "replay@example.com", Code: code}},
	})
	require.Error(t, err, "同码重放应失败（verify-and-delete）")
}

// TestUserProfileContact_SendDirectFailure 出站失败语义：
// 一般失败 → "send verification message failed"；
// 渠道未配置（SKIPPED）→ 邮箱/手机分别给出明确的配置指引文案。
func TestUserProfileContact_SendDirectFailure(t *testing.T) {
	svc, notifier, _ := newContactBindServiceForTest(t)
	ctx := contactBindOperator(context.Background())

	// 一般投递失败
	notifier.err = context.DeadlineExceeded
	_, err := svc.BindContact(ctx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Email{Email: &identityV1.BindEmailRequest{Email: "fail@example.com"}},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "send verification message failed")

	// 邮箱渠道未配置：SendDirect 返回错误 + SKIPPED 台账状态（生产语义——
	// SKIPPED 分支只在 err!=nil 时被检查）
	notifier.err = errors.New("channel skipped")
	notifier.resp = &notificationV1.SendNotificationResponse{Status: notificationV1.DeliveryStatus_SKIPPED}
	_, err = svc.BindContact(ctx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Email{Email: &identityV1.BindEmailRequest{Email: "skip@example.com"}},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "email channel is not configured")

	// 手机渠道未配置（SKIPPED）
	_, err = svc.BindContact(ctx, &identityV1.BindContactRequest{
		Contact: &identityV1.BindContactRequest_Phone{Phone: &identityV1.BindPhoneRequest{Phone: "13800138000"}},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "sms channel is not configured")
}

// 编译期引用守卫：emptypb 与 notification 枚举形状漂移即刻编译失败。
var _ = emptypb.Empty{}
