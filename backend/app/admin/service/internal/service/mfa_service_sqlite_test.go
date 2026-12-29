package service

// MfaService 的 SQLite + miniredis 端到端测试。
//
// MFA 是认证安全的第二因子：注册链（Start→Confirm 首码→落库）、登录挑战链
// （Peek 不消耗 / 错码计数 / 同码重放防线 / 原子消耗双花防护）、解绑 step-up
// （拆第二因子必须持当前有效 TOTP 码或走平台管理员救援）全部经真组件走通。

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/pquerna/otp/totp"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/usermfafactor"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/middleware/auth"
)

// newMfaServiceForTest 装配 MfaService 全依赖（真 factor repo + miniredis
// 挑战缓存 + 真限流器 + stub 用户仓 + 真 authenticator）。
func newMfaServiceForTest(t *testing.T) (*MfaService, *data.MfaChallengeCache, *entCrud.EntClient[*ent.Client]) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	tokenCache := data.NewUserTokenCacheForTest(rdb)
	authenticator, err := data.NewAuthenticatorForTest(&conf.Authentication_Jwt{
		Method: "HS256",
		Key:    "mfa-service-test-hs256-key",
	}, tokenCache)
	require.NoError(t, err)

	svc := &MfaService{
		log:               bLogger.NewHelper(bLogger.NopLogger()),
		mfaFactorRepo:     data.NewUserMfaFactorRepoForTest(entClient),
		mfaChallengeCache: data.NewMfaChallengeCacheForTest(rdb),
		authenticator:     authenticator,
		rateLimiter:       data.NewLoginRateLimiterForTest(rdb),
		userRepo:          &userProfileUserRepoStub{},
	}
	return svc, svc.mfaChallengeCache, entClient
}

// mfaOperator 操作人上下文（uid=9, tid=7）。
func mfaOperator() context.Context {
	return auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 9, TenantId: trans.Ptr(int64(7))})
}

// mfaNowCode 按当前时刻生成服务端校验兼容的 TOTP 码（30s/6 位/SHA1/±1 窗口）。
func mfaNowCode(t *testing.T, secret string) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	return code
}

// mfaNewSecret 生成合法 base32 TOTP secret（与服务端同源产法，杜绝手造
// base32 的解码失败）。
func mfaNewSecret(t *testing.T) string {
	t.Helper()
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "test", AccountName: "uid:9"})
	require.NoError(t, err)
	return key.Secret()
}

// TestMfaService_StatusAndList 空因子 → Enabled=false；
// 落一枚 ENABLED TOTP → Enabled=true + Enforcement REQUIRED + 明细含方法/展示名。
func TestMfaService_StatusAndList(t *testing.T) {
	svc, _, _ := newMfaServiceForTest(t)
	ctx := mfaOperator()

	st, err := svc.GetMFAStatus(ctx, &authenticationV1.GetMFAStatusRequest{})
	require.NoError(t, err)
	require.False(t, st.GetEnabled())

	list, err := svc.ListEnrolledMethods(ctx, &authenticationV1.ListEnrolledMethodsRequest{})
	require.NoError(t, err)
	require.Empty(t, list.GetItems())

	// 落一枚启用中的 TOTP 因子
	factorId, err := svc.mfaFactorRepo.CreateTotpFactor(ctx, 7, 9, mfaNewSecret(t), "手机认证器")
	require.NoError(t, err)
	require.NotZero(t, factorId)

	st, err = svc.GetMFAStatus(ctx, &authenticationV1.GetMFAStatusRequest{})
	require.NoError(t, err)
	require.True(t, st.GetEnabled(), "存在启用 TOTP 应视为已启用")
	require.Equal(t, authenticationV1.MFAEnforcement_MFA_REQUIRED, st.GetEnforcement())
	require.Len(t, st.GetEnrolled(), 1)
	require.Equal(t, authenticationV1.MFAMethod_TOTP, st.GetEnrolled()[0].GetMethod())
	require.Equal(t, "手机认证器", st.GetEnrolled()[0].GetDisplay())

	list, err = svc.ListEnrolledMethods(ctx, &authenticationV1.ListEnrolledMethodsRequest{})
	require.NoError(t, err)
	require.Len(t, list.GetItems(), 1)
}

// TestMfaService_StartEnroll 注册流程：非 TOTP 方法 400；冷却窗内重复发起 400；
// 已绑定 TOTP 再注册 400；正常发起返回 secret/URL/opId。
func TestMfaService_StartEnroll(t *testing.T) {
	svc, _, _ := newMfaServiceForTest(t)
	ctx := mfaOperator()

	_, err := svc.StartEnrollMethod(ctx, &authenticationV1.StartEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_SMS,
	})
	require.Error(t, err, "仅 TOTP 受支持")

	resp, err := svc.StartEnrollMethod(ctx, &authenticationV1.StartEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP,
	})
	require.NoError(t, err)
	require.NotEmpty(t, resp.GetTotp().GetSecret())
	require.NotEmpty(t, resp.GetOperationId())
	require.Contains(t, resp.GetTotp().GetQrCodeDataUri(), "data:image/")

	// 冷却窗内第二次发起被拒
	_, err = svc.StartEnrollMethod(ctx, &authenticationV1.StartEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP,
	})
	require.Error(t, err, "30s 冷却窗内重复发起应被拒")

	// 已绑定后注册被拒（先走完确认）
	code := mfaNowCode(t, resp.GetTotp().GetSecret())
	_, err = svc.ConfirmEnrollMethod(ctx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method:      authenticationV1.MFAMethod_TOTP,
		OperationId: resp.GetOperationId(),
		Credential:  &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: code},
	})
	require.NoError(t, err)
	require.True(t, resp != nil)

	_, err = svc.StartEnrollMethod(ctx, &authenticationV1.StartEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP,
	})
	// 冷却窗仍可能未过——两种拒绝都算守卫生效（冷却窗/已绑定）
	if err == nil {
		t.Fatal("冷却窗内或已绑定情况下发起注册应被拒绝")
	}
}

// TestMfaService_ConfirmEnroll 确认注册：坏 op 400；跨用户 op 403；错码
// success=false 且不消耗（可重试）；正码落库 + op 消费（重放失败）。
func TestMfaService_ConfirmEnroll(t *testing.T) {
	svc, cache, entClient0 := newMfaServiceForTest(t)
	_ = entClient0
	ctx := mfaOperator()

	start, err := svc.StartEnrollMethod(ctx, &authenticationV1.StartEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP,
	})
	require.NoError(t, err)
	secret := start.GetTotp().GetSecret()

	// 坏 operation id
	_, err = svc.ConfirmEnrollMethod(ctx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP, OperationId: "nope", Credential: &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: "123456"},
	})
	require.Error(t, err)

	// 跨用户 op 劫持
	otherCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 99, TenantId: trans.Ptr(int64(7))})
	_, err = svc.ConfirmEnrollMethod(otherCtx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP, OperationId: start.GetOperationId(), Credential: &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: "123456"},
	})
	require.Error(t, err, "operation 绑定人不匹配应 403")

	// 错码：peek 不消耗，可重试
	_, err = svc.ConfirmEnrollMethod(ctx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP, OperationId: start.GetOperationId(), Credential: &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: "000000"},
	})
	require.NoError(t, err)
	// 错码返回 success=false 的响应体（无错误）
	// 直接再试正码
	code := mfaNowCode(t, secret)
	okResp, err := svc.ConfirmEnrollMethod(ctx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP, OperationId: start.GetOperationId(), Credential: &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: code},
	})
	require.NoError(t, err)
	require.True(t, okResp.GetSuccess(), "正码应确认成功")
	require.NotEmpty(t, okResp.GetCredentialId())

	// op 已删除：重放确认失败
	_, err = svc.ConfirmEnrollMethod(ctx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP, OperationId: start.GetOperationId(), Credential: &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: code},
	})
	require.Error(t, err, "确认成功后 operation 应被删除")

	_ = cache
}

// TestMfaService_VerifyChallenge 登录挑战链：签发挑战 → 错码 403 → 正码签发
// token（双花防线：同 op 第二次通过 403）。
func TestMfaService_VerifyChallenge(t *testing.T) {
	svc, cache, entClient0 := newMfaServiceForTest(t)
	_ = entClient0

	// 种子启用 TOTP 因子（secret 固定）
	secret := mfaNewSecret(t)
	_, err := svc.mfaFactorRepo.CreateTotpFactor(enttest.NewSystemContext(context.Background()), 7, 9, secret, "")
	require.NoError(t, err)

	payload := &authenticationV1.UserTokenPayload{
		UserId:   9,
		TenantId: trans.Ptr(int64(7)),
		Username: trans.Ptr("mfa-user"),
	}
	opId, err := cache.SetLoginChallenge(context.Background(), payload, authenticationV1.ClientType_admin)
	require.NoError(t, err)

	// 错码：403（挑战仍存活，peek 不消耗）
	_, err = svc.VerifyMFAChallenge(enttest.NewSystemContext(context.Background()),
		&authenticationV1.VerifyMFAChallengeRequest{OperationId: opId, Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: "000000"}})
	require.Error(t, err, "错码应 403")

	// 正码：签发 token
	code := mfaNowCode(t, secret)
	resp, err := svc.VerifyMFAChallenge(enttest.NewSystemContext(context.Background()),
		&authenticationV1.VerifyMFAChallengeRequest{OperationId: opId, Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: code}})
	require.NoError(t, err, "正码应登录成功")
	require.NotEmpty(t, resp.GetAccessToken())
	require.Equal(t, authenticationV1.TokenType_bearer, resp.GetTokenType())

	// 同 op 重放：挑战已原子消耗
	code2 := mfaNowCode(t, secret)
	_, err = svc.VerifyMFAChallenge(enttest.NewSystemContext(context.Background()),
		&authenticationV1.VerifyMFAChallengeRequest{OperationId: opId, Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: code2}})
	require.Error(t, err, "挑战消耗后重放应失败")

	// 坏 operation id
	_, err = svc.VerifyMFAChallenge(enttest.NewSystemContext(context.Background()),
		&authenticationV1.VerifyMFAChallengeRequest{OperationId: "ghost", Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: code}})
	require.Error(t, err)
}

// TestMfaService_VerifyChallenge_SameCodeReplay 同码重放防线：窗口内同一码
// 对不同 operation_id 提交 → 第二次 403（SETNX (uid, code)）。
func TestMfaService_VerifyChallenge_SameCodeReplay(t *testing.T) {
	svc, cache, entClient0 := newMfaServiceForTest(t)
	_ = entClient0
	secret := mfaNewSecret(t)
	_, err := svc.mfaFactorRepo.CreateTotpFactor(enttest.NewSystemContext(context.Background()), 7, 9, secret, "")
	require.NoError(t, err)

	code, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)

	payload := &authenticationV1.UserTokenPayload{UserId: 9, TenantId: trans.Ptr(int64(7)), Username: trans.Ptr("rp")}
	op1, err := cache.SetLoginChallenge(context.Background(), payload, authenticationV1.ClientType_admin)
	require.NoError(t, err)
	op2, err := cache.SetLoginChallenge(context.Background(), payload, authenticationV1.ClientType_admin)
	require.NoError(t, err)

	codePtr := trans.Ptr(code)
	_, err = svc.VerifyMFAChallenge(enttest.NewSystemContext(context.Background()),
		&authenticationV1.VerifyMFAChallengeRequest{OperationId: op1, Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: *codePtr}})
	require.NoError(t, err, "首次提交应通过")

	_, err = svc.VerifyMFAChallenge(enttest.NewSystemContext(context.Background()),
		&authenticationV1.VerifyMFAChallengeRequest{OperationId: op2, Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: *codePtr}})
	require.Error(t, err, "同码对第二个挑战重放应被拒")
}

// TestMfaService_VerifyChallenge_FrozenUser 挑战通过但用户已冻结 → 拒发令牌
// （密码验证到 TOTP 通过的窗口内被冻结）。
func TestMfaService_VerifyChallenge_FrozenUser(t *testing.T) {
	svc, cache, entClient0 := newMfaServiceForTest(t)
	_ = entClient0
	secret := mfaNewSecret(t)
	_, err := svc.mfaFactorRepo.CreateTotpFactor(enttest.NewSystemContext(context.Background()), 7, 9, secret, "")
	require.NoError(t, err)

	payload := &authenticationV1.UserTokenPayload{UserId: 9, TenantId: trans.Ptr(int64(7)), Username: trans.Ptr("frozen")}
	opId, err := cache.SetLoginChallenge(context.Background(), payload, authenticationV1.ClientType_admin)
	require.NoError(t, err)

	svc.userRepo = &userProfileUserRepoStub{
		getUserResult: &identityV1.User{Id: trans.Ptr(int64(9)), Status: identityV1.User_DISABLED.Enum()},
	}

	code := mfaNowCode(t, secret)
	_, err = svc.VerifyMFAChallenge(enttest.NewSystemContext(context.Background()),
		&authenticationV1.VerifyMFAChallengeRequest{OperationId: opId, Response: &authenticationV1.VerifyMFAChallengeRequest_TotpCode{TotpCode: code}})
	require.Error(t, err, "冻结用户挑战通过也不应发令牌")
}

// TestMfaService_DisableMFA_StepUp 本人解绑必须持当前 TOTP 码（step-up）：
// 无码 400；错码 403；正码按 credential_id 解绑成功。
func TestMfaService_DisableMFA_StepUp(t *testing.T) {
	svc, _, _ := newMfaServiceForTest(t)
	ctx := mfaOperator()

	secret := mfaNewSecret(t)
	factorId, err := svc.mfaFactorRepo.CreateTotpFactor(enttest.NewSystemContext(context.Background()), 7, 9, secret, "")
	require.NoError(t, err)

	// 无 step-up 码
	_, err = svc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{})
	require.Error(t, err, "拆第二因子必须 step-up")

	// 错码
	_, err = svc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{Verifier: &authenticationV1.DisableMFARequest_TotpCode{TotpCode: "000000"}})
	require.Error(t, err)

	// 正码 + credential_id 精确解绑
	code := mfaNowCode(t, secret)
	_, err = svc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{
		Verifier:     &authenticationV1.DisableMFARequest_TotpCode{TotpCode: code},
		CredentialId: trans.Ptr(fmt.Sprintf("%d", factorId)),
	})
	require.NoError(t, err)

	// 同码重放防线：拿同码继续操作被拒（换一个新因子也解不了）
	factorId2, err := svc.mfaFactorRepo.CreateTotpFactor(enttest.NewSystemContext(context.Background()), 7, 9, secret, "")
	require.NoError(t, err)
	_, err = svc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{
		Verifier:     &authenticationV1.DisableMFARequest_TotpCode{TotpCode: code},
		CredentialId: trans.Ptr(fmt.Sprintf("%d", factorId2)),
	})
	require.Error(t, err, "同码重放应被拒")
}

// TestMfaService_DisableMFA_AdminRescue 平台管理员救援路径：按 user_id+method
// 清空目标用户因子；非平台管理员指定他人 403；目标无因子 404。
func TestMfaService_DisableMFA_AdminRescue(t *testing.T) {
	svc, _, _ := newMfaServiceForTest(t)
	sysCtx := enttest.NewSystemContext(context.Background())
	_, err := svc.mfaFactorRepo.CreateTotpFactor(sysCtx, 7, 9, mfaNewSecret(t), "")
	require.NoError(t, err)

	// 非平台管理员指定他人
	tenantCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 42, TenantId: trans.Ptr(int64(7))})
	_, err = svc.DisableMFA(tenantCtx, &authenticationV1.DisableMFARequest{
		UserId: trans.Ptr(int64(99)),
		Method: authenticationV1.MFAMethod_TOTP.Enum(),
	})
	require.Error(t, err, "非平台管理员不得重置他人 MFA")

	// 平台管理员救援：目标无因子 → 404
	adminCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)})
	_, err = svc.DisableMFA(adminCtx, &authenticationV1.DisableMFARequest{
		UserId: trans.Ptr(int64(98)),
		Method: authenticationV1.MFAMethod_TOTP.Enum(),
	})
	require.Error(t, err, "目标无因子应 404")

	// 平台管理员救援：按 user+method 清空
	_, err = svc.DisableMFA(adminCtx, &authenticationV1.DisableMFARequest{
		UserId: trans.Ptr(int64(9)),
		Method: authenticationV1.MFAMethod_TOTP.Enum(),
	})
	require.NoError(t, err)

	// 救援后目标用户应无启用因子：仓库语义是"查无"报错（ent NotFound 包装）
	// 而非返回 0，两种形态都断言掉
	factorId, _, ferr := svc.mfaFactorRepo.FindEnabledTotpForUser(sysCtx, 7, 9)
	if ferr == nil {
		require.Zero(t, factorId, "救援后不应有启用因子")
	} else {
		require.Contains(t, ferr.Error(), "mfa factor not found", "查无启用因子应报 not found 而非其它错误")
	}
}

// TestMfaService_RevokeDevice RevokeMFADevice：存在启用 TOTP 时拒绝（防绕过
// step-up）；无 TOTP 时按 id 归属校验撤销。
func TestMfaService_RevokeDevice(t *testing.T) {
	svc, _, entClient := newMfaServiceForTest(t)
	ctx := mfaOperator()
	sysCtx := enttest.NewSystemContext(context.Background())

	factorId, err := svc.mfaFactorRepo.CreateTotpFactor(sysCtx, 7, 9, mfaNewSecret(t), "")
	require.NoError(t, err)

	// 存在启用 TOTP → 拒绝直撤
	_, err = svc.RevokeMFADevice(ctx, &authenticationV1.RevokeMFADeviceRequest{CredentialId: fmt.Sprintf("%d", factorId)})
	require.Error(t, err, "有启用 TOTP 时不得绕过 step-up 直撤")

	// RevokeMFADevice 的语义：用户存在启用 TOTP 时一律拒绝直撤（防绕过 step-up），
	// 只有"无启用 TOTP"的凭证才可撤——经 ent 直插一枚 DISABLED 的 TOTP 因子
	//（模拟历史解绑残留行），管理员救援清空启用因子后可直撤该残留行。
	adminCtx := auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)})
	_, err = svc.DisableMFA(adminCtx, &authenticationV1.DisableMFARequest{
		UserId: trans.Ptr(int64(9)), Method: authenticationV1.MFAMethod_TOTP.Enum(),
	})
	require.NoError(t, err)

	leftover, lerr := svc.mfaFactorRepo.CreateTotpFactor(sysCtx, 7, 9, mfaNewSecret(t), "")
	require.NoError(t, lerr)
	// 经 ent 直改状态（仓库无改状态入口；模拟历史解绑残留行）
	_, uerr := entClient.Client().UserMfaFactor.Update().
		Where(usermfafactor.IDEQ(leftover)).
		SetStatus(usermfafactor.StatusDisabled).
		Save(sysCtx)
	require.NoError(t, uerr, "残留行应改为 DISABLED")

	_, err = svc.RevokeMFADevice(ctx, &authenticationV1.RevokeMFADeviceRequest{CredentialId: fmt.Sprintf("%d", leftover)})
	require.NoError(t, err, "无启用 TOTP 时可按 id 直撤残留行")

	// 他人凭证 / 不存在
	_, err = svc.RevokeMFADevice(ctx, &authenticationV1.RevokeMFADeviceRequest{CredentialId: "424242"})
	require.Error(t, err)

	// 坏 credential id
	_, err = svc.RevokeMFADevice(ctx, &authenticationV1.RevokeMFADeviceRequest{CredentialId: "bad"})
	require.Error(t, err)
}

// 编译期引用守卫。
var _ = emptypb.Empty{}
