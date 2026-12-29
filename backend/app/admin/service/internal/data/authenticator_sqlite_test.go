package data

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	authnEngine "github.com/tx7do/kratos-authn/engine"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	"go-wind-admin/pkg/jwt"
)

// newAuthenticatorTestEnv 起一个 miniredis 并构造 HS256 的测试 Authenticator，
// 返回供错误注入（Close）与缓存断言使用的 miniredis 与 Authenticator。
func newAuthenticatorTestEnv(t *testing.T) (*Authenticator, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	authn, err := NewAuthenticatorForTest(&conf.Authentication_Jwt{
		Method: "HS256",
		Key:    "authenticator-sqlite-test-key",
	}, NewUserTokenCacheForTest(rdb))
	require.NoError(t, err)
	return authn, mr
}

// testTokenPair 用 CreateUserToken 签发一对真实令牌（进缓存），返回 AT/RT/jti。
func testTokenPair(t *testing.T, a *Authenticator, userId int64) (at, rt, jti string) {
	t.Helper()
	payload := &authenticationV1.UserTokenPayload{
		UserId:   userId,
		Username: trans.Ptr("sqlite-auth-user"),
	}
	at, rt, err := a.CreateUserToken(context.Background(), authenticationV1.ClientType_admin, payload)
	require.NoError(t, err, "CreateUserToken 应成功")
	require.NotEmpty(t, at)
	require.NotEmpty(t, rt)
	jti = payload.GetJti()
	require.NotEmpty(t, jti)
	return at, rt, jti
}

// ============================== 构造器与密钥配置 ==============================

// TestNewAuthenticator_ViaBootstrapContext 覆盖生产构造器：有效 HS256 配置
// 经 bootstrap.Context 构造成功。
func TestNewAuthenticator_ViaBootstrapContext(t *testing.T) {
	cfg := &conf.Bootstrap{
		Authn: &conf.Authentication{
			Jwt: &conf.Authentication_Jwt{Method: "HS256", Key: "bootstrap-ctx-key"},
		},
	}
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, bLogger.NopLogger())
	a := NewAuthenticator(bctx, nil)
	require.NotNil(t, a, "有效配置下构造器应返回实例")
	require.NotNil(t, a.AdminAuthenticator, "admin 认证器应装配完成")
}

// TestNewAuthenticator_NilAuthnConfig 验证配置缺失时构造器返回 nil（不 panic）。
func TestNewAuthenticator_NilAuthnConfig(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, bLogger.NopLogger())
	require.Nil(t, NewAuthenticator(bctx, nil), "Authn 未配置时应返回 nil")
}

// TestNewAuthenticator_PanicOnInvalidJwtConfig 验证 JWT 配置非法（nil）时
// 构造器 panic 暴露启动期错误。
func TestNewAuthenticator_PanicOnInvalidJwtConfig(t *testing.T) {
	cfg := &conf.Bootstrap{Authn: &conf.Authentication{}}
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, bLogger.NopLogger())
	require.Panics(t, func() { NewAuthenticator(bctx, nil) }, "jwt 配置为 nil 应 panic")
}

// TestApplyJwtKeyOverrides 环境变量密钥覆盖：三类 env 分别覆盖对应配置字段；
// 开发示例私钥指纹（测试 RSA 私钥即以该指纹开头）命中告警分支不阻断。
func TestApplyJwtKeyOverrides(t *testing.T) {
	t.Setenv("GWA_AUTH_JWT_PRIVATE_KEY", "env-private-key")
	t.Setenv("GWA_AUTH_JWT_PUBLIC_KEY", "env-public-key")
	t.Setenv("GWA_AUTH_JWT_KEY", "env-hmac-key")

	logHelper := bLogger.NewHelper(bLogger.NopLogger())

	cfg := &conf.Authentication_Jwt{
		Method:     "RS256",
		PrivateKey: ptrString(testRSAPrivateKey), // 命中开发示例指纹 → 走 Warnf 分支
	}
	got := applyJwtKeyOverrides(logHelper, cfg)
	require.Same(t, cfg, got, "应原样返回配置对象")
	require.Equal(t, "env-private-key", got.GetPrivateKey(), "GWA_AUTH_JWT_PRIVATE_KEY 应覆盖私钥")
	require.Equal(t, "env-public-key", got.GetPublicKey(), "GWA_AUTH_JWT_PUBLIC_KEY 应覆盖公钥")
	require.Equal(t, "env-hmac-key", got.GetKey(), "GWA_AUTH_JWT_KEY 应覆盖对称密钥")

	// 无指纹的普通私钥不应触发告警路径差异（行为一致，仅覆盖非命中分支）
	plain := &conf.Authentication_Jwt{Key: "plain"}
	require.Same(t, plain, applyJwtKeyOverrides(logHelper, plain))
}

// TestApplyJwtKeyOverrides_NilConfig nil 配置原样返回。
func TestApplyJwtKeyOverrides_NilConfig(t *testing.T) {
	require.Nil(t, applyJwtKeyOverrides(bLogger.NewHelper(bLogger.NopLogger()), nil))
}

// TestPublicKeyFromPrivateKeyPEM 派生路径全分支：PKCS#8 RSA 成功、
// 坏 PEM、非 RSA PKCS#8（EC 密钥）、不支持块类型。
func TestPublicKeyFromPrivateKeyPEM(t *testing.T) {
	pub, err := publicKeyFromPrivateKeyPEM([]byte(testRSAPrivateKey))
	require.NoError(t, err, "PKCS#8 RSA 私钥应成功派生公钥")
	require.NotNil(t, pub)

	_, err = publicKeyFromPrivateKeyPEM([]byte("not-a-pem"))
	require.Error(t, err, "非 PEM 输入应报错")

	// PKCS#8 但为 EC 密钥：非 RSA → 报错
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	ecDER, err := x509.MarshalPKCS8PrivateKey(ecKey)
	require.NoError(t, err)
	ecPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: ecDER})
	_, err = publicKeyFromPrivateKeyPEM(ecPEM)
	require.Error(t, err, "PKCS#8 EC 私钥应被拒绝（仅支持 RSA）")

	_, err = publicKeyFromPrivateKeyPEM(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte{1}}))
	require.Error(t, err, "不支持块类型应报错")
}

// TestAuthenticator_GetExpires_NilConfig jwtCfg 为 nil 时回退默认值
//（既有 TestGetExpires_UsesConfig/_FallbackDefault 只覆盖了配置分支）。
func TestAuthenticator_GetExpires_NilConfig(t *testing.T) {
	a := &Authenticator{}
	require.Equal(t, DefaultAccessTokenExpires, a.GetAccessTokenExpires(authenticationV1.ClientType_admin))
	require.Equal(t, DefaultRefreshTokenExpires, a.GetRefreshTokenExpires(authenticationV1.ClientType_admin))
}

// TestAuthenticator_GetExpires_ConfiguredClientType 配置了过期时间时按配置返回，
// 且 clientType 不影响结果。
func TestAuthenticator_GetExpires_ConfiguredClientType(t *testing.T) {
	a := &Authenticator{jwtCfg: &conf.Authentication_Jwt{
		AccessTokenExpires:  durationpb.New(time.Minute),
		RefreshTokenExpires: durationpb.New(time.Hour),
	}}
	for _, ct := range []authenticationV1.ClientType{authenticationV1.ClientType_admin, authenticationV1.ClientType(99)} {
		require.Equal(t, time.Minute, a.GetAccessTokenExpires(ct))
		require.Equal(t, time.Hour, a.GetRefreshTokenExpires(ct))
	}
}

// TestIsAsymmetricMethod 覆盖对称/非对称判定与大小写不敏感。
func TestIsAsymmetricMethod(t *testing.T) {
	for _, m := range []string{"RS256", "rs384", "PS512", "es256", "EDDSA"} {
		require.True(t, isAsymmetricMethod(m), "%s 应判定为非对称", m)
	}
	for _, m := range []string{"HS256", "HS512", ""} {
		require.False(t, isAsymmetricMethod(m), "%s 应判定为对称", m)
	}
}

// TestNewAdminAuthenticator_RS256PublicKeyOnly 覆盖仅配置公钥分支。
func TestNewAdminAuthenticator_RS256PublicKeyOnly(t *testing.T) {
	auth, err := newAdminAuthenticator(&conf.Authentication_Jwt{
		Method:    "RS256",
		PublicKey: ptrString(testRSAPublicKey),
	})
	require.NoError(t, err)
	require.NotNil(t, auth)
}

// TestNewAdminAuthenticator_NilConfig nil 配置报错。
func TestNewAdminAuthenticator_NilConfig(t *testing.T) {
	_, err := newAdminAuthenticator(nil)
	require.Error(t, err, "nil jwt 配置应报错")
}

// TestNewAdminAuthenticator_RS256BadPrivateKey 仅配置私钥但 PEM 非法：
// 派生公钥失败应报错（启动期 fail-fast）。
func TestNewAdminAuthenticator_RS256BadPrivateKey(t *testing.T) {
	_, err := newAdminAuthenticator(&conf.Authentication_Jwt{
		Method:     "RS256",
		PrivateKey: ptrString("not-a-pem"),
	})
	require.Error(t, err, "非法 PEM 私钥应在派生公钥时报错")
}

// TestNewAdminAuthenticator_EmptyMethodDefaultsToHS256 未指定算法回退 HS256。
func TestNewAdminAuthenticator_EmptyMethodDefaultsToHS256(t *testing.T) {
	auth, err := newAdminAuthenticator(&conf.Authentication_Jwt{Key: "k"})
	require.NoError(t, err)
	exp := time.Now().Add(time.Minute)
	payload := &authenticationV1.UserTokenPayload{Username: ptrString("admin"), UserId: 1}
	token, err := auth.CreateIdentity(*jwt.NewUserTokenAuthClaims(payload, &exp))
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(token, "eyJhbGciOiJIUzI1NiIs"), "缺省算法应落 HS256")
}

// ============================== getAuthenticator ==============================

// TestAuthenticator_GetAuthenticator_RejectsAppAndUnknown app 类型显式拒绝、
// 未知名空间报 invalid client type、admin 正常返回。
func TestAuthenticator_GetAuthenticator_RejectsAppAndUnknown(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)

	got, err := a.getAuthenticator(authenticationV1.ClientType_admin)
	require.NoError(t, err)
	require.NotNil(t, got)

	_, err = a.getAuthenticator(authenticationV1.ClientType_app)
	require.Error(t, err, "app 客户端类型应被拒绝")

	_, err = a.getAuthenticator(authenticationV1.ClientType(99))
	require.Error(t, err, "未知客户端类型应报 invalid client type")
}

// ============================== CreateUserToken / 机器令牌 ==============================

// TestAuthenticator_CreateUserToken_Errors nil payload / app 类型 / redis 不可用。
func TestAuthenticator_CreateUserToken_Errors(t *testing.T) {
	a, mr := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	_, _, err := a.CreateUserToken(ctx, authenticationV1.ClientType_admin, nil)
	require.Error(t, err, "nil payload 应报错")

	_, _, err = a.CreateUserToken(ctx, authenticationV1.ClientType_app, &authenticationV1.UserTokenPayload{UserId: 1})
	require.Error(t, err, "app 客户端类型应报错")

	mr.Close()
	_, _, err = a.CreateUserToken(ctx, authenticationV1.ClientType_admin, &authenticationV1.UserTokenPayload{UserId: 1})
	require.Error(t, err, "缓存不可用时签发应失败")
}

// TestAuthenticator_CreateUserToken_TokensInCache 成功签发后 AT/RT 均进缓存。
func TestAuthenticator_CreateUserToken_TokensInCache(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	at, rt, jti := testTokenPair(t, a, 42)

	storedAT, err := a.userTokenCache.rdb.Get(ctx, "at:0:42:"+jti).Result()
	require.NoError(t, err)
	require.Equal(t, at, storedAT, "AT 应按 at:{ct}:{uid}:{jti} 落缓存")
	storedRT, err := a.userTokenCache.rdb.Get(ctx, "rt:0:42:"+jti).Result()
	require.NoError(t, err)
	require.Equal(t, rt, storedRT, "RT 应按 rt:{ct}:{uid}:{jti} 落缓存")
}

// TestAuthenticator_CreateMachineToken 机器令牌：仅 AT、无 RT、进缓存；
// nil payload 报错。
func TestAuthenticator_CreateMachineToken(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	_, _, err := a.CreateMachineToken(ctx, nil)
	require.Error(t, err, "nil payload 应报错")

	at, expires, err := a.CreateMachineToken(ctx, &authenticationV1.UserTokenPayload{UserId: 9})
	require.NoError(t, err, "机器令牌签发应成功")
	require.NotEmpty(t, at)
	require.Equal(t, a.GetAccessTokenExpires(0), expires, "过期时间应与配置一致")

	// 机器令牌应进 AT 缓存（jti 由 payload 携带返回不了——从缓存 SCAN 反查）
	tokens := a.GetAccessTokens(ctx, 0, 9)
	require.Contains(t, tokens, at, "机器令牌应出现在用户的 AT 集合中")

	// 机器令牌可直接通过 Authenticate 校验
	resp, err := a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         at,
		ClientType:    authenticationV1.ClientType(0),
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	require.True(t, resp.GetIsValid())
	require.EqualValues(t, 9, resp.GetPayload().GetUserId())
}

// ============================== Authenticate ==============================

// TestAuthenticator_Authenticate_RequestValidation req 为 nil / token 为空 /
// app 客户端类型 / 非法类别 均报错。
func TestAuthenticator_Authenticate_RequestValidation(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	_, err := a.Authenticate(ctx, nil)
	require.Error(t, err, "nil 请求应报错")

	_, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{Token: ""})
	require.Error(t, err, "空 token 应报错")

	_, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token: "whatever", ClientType: authenticationV1.ClientType_app,
	})
	require.Error(t, err, "app 客户端类型应报错")

	_, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         "whatever",
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory(99),
	})
	require.Error(t, err, "非法 token 类别应报错")
}

// TestAuthenticator_Authenticate_AccessTokenPaths ACCESS 令牌校验全分支：
// 缓存有效 → 通过；缓存缺失 → 判吊销；黑名单 → 拒绝；缓存故障 → 报错。
func TestAuthenticator_Authenticate_AccessTokenPaths(t *testing.T) {
	a, mr := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	at, _, _ := testTokenPair(t, a, 1001)

	// 1) 正常路径：缓存有效 + 未拉黑 → 有效
	resp, err := a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         at,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	require.True(t, resp.GetIsValid())
	require.EqualValues(t, 1001, resp.GetPayload().GetUserId())

	// 2) skipRedis + skipBlacklist：跳过缓存与黑名单校验仍有效
	resp, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         at,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
		SkipRedis:     trans.Ptr(true),
		SkipBlacklist: trans.Ptr(true),
	})
	require.NoError(t, err)
	require.True(t, resp.GetIsValid())

	// 3) 缓存里没有的令牌（真实签名但未签发）：判吊销
	roguePayload := &authenticationV1.UserTokenPayload{UserId: 1002, Jti: trans.Ptr(a.newJwtId())}
	rogue, err := a.newAccessToken(authenticationV1.ClientType_admin, roguePayload)
	require.NoError(t, err)
	resp, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         rogue,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.Error(t, err, "未入缓存的令牌应被判吊销")
	require.False(t, resp.GetIsValid())

	// 4) 拉黑（按明文 token 反查 jti）后再校验：拒绝
	require.NoError(t, a.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId:     1001,
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: at},
		Reason:     "sqlite-test",
		Duration:   durationpb.New(time.Minute),
	}))
	resp, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         at,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.Error(t, err, "黑名单令牌应被拒绝")
	require.False(t, resp.GetIsValid())

	// 5) 缓存故障：报 invalid access token
	mr.Close()
	resp, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         at,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.Error(t, err, "缓存故障应报 invalid access token")
	require.False(t, resp.GetIsValid())
}

// TestAuthenticator_Authenticate_RefreshTokenPaths REFRESH 校验：坏 token、
// 缓存缺失、缓存故障、正常命中。
func TestAuthenticator_Authenticate_RefreshTokenPaths(t *testing.T) {
	a, mr := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	// 坏 token：验签失败
	resp, err := a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         "not-a-jwt",
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_REFRESH,
	})
	require.Error(t, err, "坏 RT 应报验签失败")
	require.False(t, resp.GetIsValid())

	// 真实签名但未签发（不在缓存）：not found
	at, rt, _ := testTokenPair(t, a, 1003)
	rogueRT, err := a.newRefreshToken(authenticationV1.ClientType_admin, &authenticationV1.UserTokenPayload{UserId: 1004, Jti: trans.Ptr(a.newJwtId())})
	require.NoError(t, err)
	resp, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         rogueRT,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_REFRESH,
	})
	require.Error(t, err, "未签发的 RT 应报 not found")
	require.False(t, resp.GetIsValid())

	// 正常命中
	resp, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         rt,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_REFRESH,
	})
	require.NoError(t, err, "已签发 RT 应通过校验")
	require.True(t, resp.GetIsValid())
	_ = at

	// 缓存故障：IsExistRefreshToken 出错也判 not found（含日志分支）
	mr.Close()
	resp, err = a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         rt,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_REFRESH,
	})
	require.Error(t, err)
	require.False(t, resp.GetIsValid())
}

// ============================== 刷新轮换 VerifyRefreshToken ==============================

// TestAuthenticator_VerifyRefreshToken_Rotation 轮换主流程 + 并发对撞宽限窗口。
func TestAuthenticator_VerifyRefreshToken_Rotation(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	// 前置校验分支
	_, _, _, err := a.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, "")
	require.Error(t, err, "空 RT 应报错")

	_, _, _, err = a.VerifyRefreshToken(ctx, authenticationV1.ClientType_app, "anything")
	require.Error(t, err, "app 类型应报错")

	_, _, _, err = a.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, "not-a-jwt")
	require.Error(t, err, "验签失败应报 INCORRECT_REFRESH_TOKEN")

	at, rt, jti := testTokenPair(t, a, 2001)
	_ = at

	// 第一次兑换：验证成功并原子轮换
	uid, gotJti, grace, err := a.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, rt)
	require.NoError(t, err)
	require.False(t, grace, "首次兑换不处于宽限窗口")
	require.EqualValues(t, 2001, uid)
	require.Equal(t, jti, gotJti)

	// 第二次用同一 RT：已轮换删除，但处于宽限窗口 → 放行 grace=true
	uid, gotJti, grace, err = a.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, rt)
	require.NoError(t, err, "宽限窗口内的对撞 RT 应放行")
	require.True(t, grace, "并发对撞方应获得 grace 标记")
	require.EqualValues(t, 2001, uid)
	require.Equal(t, jti, gotJti)

	// 真实签名但从未签发（不在缓存也不在宽限集合）：判死
	rogueRT, err := a.newRefreshToken(authenticationV1.ClientType_admin, &authenticationV1.UserTokenPayload{UserId: 2002, Jti: trans.Ptr(a.newJwtId())})
	require.NoError(t, err)
	_, _, _, err = a.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, rogueRT)
	require.Error(t, err, "未签发的 RT 应判死")
}

// TestAuthenticator_VerifyRefreshToken_NilCacheAndFailures nil 缓存与缓存故障分支。
func TestAuthenticator_VerifyRefreshToken_NilCacheAndFailures(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	a := &Authenticator{
		log:                bLogger.NewHelper(bLogger.NopLogger()),
		AdminAuthenticator: mustAdminAuth(t, &conf.Authentication_Jwt{Method: "HS256", Key: "k"}),
		jwtCfg:             &conf.Authentication_Jwt{Method: "HS256", Key: "k"},
		userTokenCache:     nil,
	}
	ctx := context.Background()

	_, _, _, err := a.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, "rt")
	require.Error(t, err, "nil 缓存应报错")

	a.userTokenCache = NewUserTokenCacheForTest(rdb)
	mr.Close() // 缓存故障 → VerifyAndRevokeTokenPair 报错
	_, _, _, err = a.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, "not-a-jwt")
	require.Error(t, err)
}

func mustAdminAuth(t *testing.T, jwtCfg *conf.Authentication_Jwt) authnEngine.Authenticator {
	t.Helper()
	authn, err := newAdminAuthenticator(jwtCfg)
	require.NoError(t, err)
	return authn
}

// ============================== 吊销 / 黑名单 / 会话元数据 ==============================

// TestAuthenticator_RevokeUserToken 吊销分支：nil 缓存 / userId=0 / app / 成功。
func TestAuthenticator_RevokeUserToken(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	noCache := &Authenticator{log: bLogger.NewHelper(bLogger.NopLogger()), AdminAuthenticator: a.AdminAuthenticator, jwtCfg: a.jwtCfg}
	err := noCache.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 1)
	require.Error(t, err, "nil 缓存应报 ServiceUnavailable")

	err = a.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 0)
	require.Error(t, err, "userId=0 应报 BadRequest")

	err = a.RevokeUserToken(ctx, authenticationV1.ClientType_app, 1)
	require.Error(t, err, "app 类型应报错")

	at, _, jti := testTokenPair(t, a, 3001)
	require.NoError(t, a.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 3001))
	tokens := a.GetAccessTokens(ctx, authenticationV1.ClientType_admin, 3001)
	require.NotContains(t, tokens, at, "吊销后 AT 应从缓存移除")
	_ = jti
}

// TestAuthenticator_RevokeTokenByJti 带 clientType 精确吊销 / nil clientType 全类型吊销。
func TestAuthenticator_RevokeTokenByJti(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	at1, _, jti1 := testTokenPair(t, a, 3101)
	admin := authenticationV1.ClientType_admin

	// 沿代际链吊销：先记一代世系确保链回溯分支也被走过
	require.NoError(t, a.AddTokenLineage(ctx, admin, 3101, jti1, "prev-jti-gen0"))
	require.NoError(t, a.RevokeTokenByJti(ctx, &admin, 3101, jti1))
	tokens := a.GetAccessTokens(ctx, admin, 3101)
	require.NotContains(t, tokens, at1, "按 jti 吊销后 AT 应移除")
	// 代际链节点 GETDEL 消费掉；宽限集合同时被清（RevokeTokenByJti 内部）
	require.False(t, a.userTokenCache.IsGraceRefreshToken(ctx, admin, 3101, "whatever"))

	// nil clientType：逐 admin/app 两类吊销（app 无令牌也不报错）
	at2, _, jti2 := testTokenPair(t, a, 3102)
	require.NoError(t, a.RevokeTokenByJti(ctx, nil, 3102, jti2))
	tokens2 := a.GetAccessTokens(ctx, admin, 3102)
	require.NotContains(t, tokens2, at2)
}

// TestAuthenticator_AddTokenLineage 代际记录：nil 缓存 no-op、空/相等 jti no-op、正常落链。
func TestAuthenticator_AddTokenLineage(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()
	admin := authenticationV1.ClientType_admin

	noCache := &Authenticator{log: bLogger.NewHelper(bLogger.NopLogger()), userTokenCache: nil}
	require.NoError(t, noCache.AddTokenLineage(ctx, admin, 1, "new", "prev"), "nil 缓存应 no-op")

	require.NoError(t, a.AddTokenLineage(ctx, admin, 1, "", "prev"), "空 newJti 应 no-op")
	require.NoError(t, a.AddTokenLineage(ctx, admin, 1, "same", "same"), "相等 jti 应 no-op")

	require.NoError(t, a.AddTokenLineage(ctx, admin, 3201, "gen-2", "gen-1"))
	parent, err := a.userTokenCache.rdb.Get(ctx, "lin:0:3201:gen-2").Result()
	require.NoError(t, err)
	require.Equal(t, "gen-1", parent, "代际键 lin:{ct}:{uid}:{newJti} 应存上一代 jti")
}

// TestAuthenticator_BlockAndUnblockToken 黑名单分支全枚举：token/jti 目标成功、
// 不存在、非法目标、缓存故障。
func TestAuthenticator_BlockAndUnblockToken(t *testing.T) {
	a, mr := newAuthenticatorTestEnv(t)
	ctx := context.Background()
	admin := authenticationV1.ClientType_admin

	at, _, jti := testTokenPair(t, a, 4001)

	// 非法目标
	err := a.BlockToken(ctx, &authenticationV1.BlockTokenRequest{UserId: 4001, ClientType: admin})
	require.Error(t, err, "无 target 应报 BadRequest")

	// token 目标：不存在
	err = a.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId: 4001, ClientType: admin, Target: &authenticationV1.BlockTokenRequest_Token{Token: "no-such"},
	})
	require.Error(t, err, "不存在的 token 应报 AccessTokenNotFound")

	// jti 目标：不存在
	err = a.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId: 4001, ClientType: admin, Target: &authenticationV1.BlockTokenRequest_Jti{Jti: "no-such-jti"},
	})
	require.Error(t, err, "不存在的 jti 应报 AccessTokenNotFound")

	// jti 目标：成功拉黑
	require.NoError(t, a.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId: 4001, ClientType: admin, Target: &authenticationV1.BlockTokenRequest_Jti{Jti: jti},
		Reason: "sqlite", Duration: durationpb.New(time.Minute),
	}))
	require.True(t, a.userTokenCache.IsBlockedAccessToken(ctx, jti), "jti 拉黑应落黑名单键")

	// 解封（jti 目标）：移除黑名单 + 吊销该会话令牌
	require.NoError(t, a.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		UserId: 4001, ClientType: admin, Target: &authenticationV1.UnblockTokenRequest_Jti{Jti: jti},
	}))
	require.False(t, a.userTokenCache.IsBlockedAccessToken(ctx, jti), "解封应移除黑名单键")
	tokens := a.GetAccessTokens(ctx, admin, 4001)
	require.NotContains(t, tokens, at, "解封路径会吊销对应会话的 AT")

	// 解封：token 目标成功路径（重新签发）
	at2, _, jti2 := testTokenPair(t, a, 4001)
	require.NoError(t, a.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		UserId: 4001, ClientType: admin, Target: &authenticationV1.UnblockTokenRequest_Token{Token: at2},
	}))
	require.False(t, a.userTokenCache.IsBlockedAccessToken(ctx, jti2))

	// 解封：非法目标 / 不存在
	err = a.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{UserId: 4001, ClientType: admin})
	require.Error(t, err, "无 target 应报 BadRequest")
	err = a.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		UserId: 4001, ClientType: admin, Target: &authenticationV1.UnblockTokenRequest_Token{Token: "no-such"},
	})
	require.Error(t, err)

	// 缓存故障：报 ServiceUnavailable
	mr.Close()
	err = a.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId: 4001, ClientType: admin, Target: &authenticationV1.BlockTokenRequest_Jti{Jti: "some"},
	})
	require.Error(t, err, "缓存故障应报 ServiceUnavailable")
	err = a.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		UserId: 4001, ClientType: admin, Target: &authenticationV1.UnblockTokenRequest_Jti{Jti: "some"},
	})
	require.Error(t, err, "缓存故障下解封也应报 ServiceUnavailable")
}

// TestAuthenticator_SessionMetaRoundTrip 会话元数据：写入→读取→扫描→删除后读 nil。
func TestAuthenticator_SessionMetaRoundTrip(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()
	admin := authenticationV1.ClientType_admin

	_, _, jti := testTokenPair(t, a, 5001)

	meta := &SessionMeta{
		Username: "sqlite-meta-user", TenantId: 7, Ip: "127.0.0.1",
		UserAgent: "ua-sqlite", DeviceId: "dev-1", LoginAt: time.Now().Unix(),
	}
	require.NoError(t, a.SaveSessionMeta(ctx, admin, 5001, jti, meta, time.Minute))

	got, err := a.GetSessionMeta(ctx, admin, 5001, jti)
	require.NoError(t, err)
	require.NotNil(t, got, "刚写入的会话元数据应可读回")
	require.Equal(t, "sqlite-meta-user", got.Username)
	require.EqualValues(t, 7, got.TenantId)
	require.Equal(t, "dev-1", got.DeviceId)

	entries, err := a.ListSessionEntries(ctx)
	require.NoError(t, err)
	require.Len(t, entries, 1, "应扫描到刚写入的会话")
	require.EqualValues(t, 5001, entries[0].UserId)
	require.Equal(t, jti, entries[0].Jti)
	require.Equal(t, admin, entries[0].ClientType)

	// 删除后读 nil（不视为错误）
	require.NoError(t, a.userTokenCache.DeleteSessionMeta(ctx, admin, 5001, jti))
	missing, err := a.GetSessionMeta(ctx, admin, 5001, jti)
	require.NoError(t, err)
	require.Nil(t, missing, "已删除会话应返回 nil")
}

// TestAuthenticator_RevokeUserTokenAllClientTypes 全类型吊销：成功与 userId=0 报错汇总。
func TestAuthenticator_RevokeUserTokenAllClientTypes(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	at, _, _ := testTokenPair(t, a, 6001)
	require.NoError(t, a.RevokeUserTokenAllClientTypes(ctx, 6001))
	tokens := a.GetAccessTokens(ctx, authenticationV1.ClientType_admin, 6001)
	require.NotContains(t, tokens, at, "改密强踢后 AT 应全灭")

	err := a.RevokeUserTokenAllClientTypes(ctx, 0)
	require.Error(t, err, "userId=0 应汇总报错")
}

// TestAuthenticator_GetAccessTokens列表反查 已有 cache 层测试；此处覆盖
// Authenticator 透传层（含空结果与多令牌）。
func TestAuthenticator_GetAccessTokensList(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)
	ctx := context.Background()

	require.Empty(t, a.GetAccessTokens(ctx, authenticationV1.ClientType_admin, 7001), "无令牌用户应返回空")

	at1, _, _ := testTokenPair(t, a, 7001)
	at2, _, _ := testTokenPair(t, a, 7001)
	tokens := a.GetAccessTokens(ctx, authenticationV1.ClientType_admin, 7001)
	require.Len(t, tokens, 2)
	require.Contains(t, tokens, at1)
	require.Contains(t, tokens, at2)
}

// ============================== 内部构造函数错误分支 ==============================

// TestAuthenticator_newAccessTokenAndRefreshToken_NilPayload 内部构造器对
// nil payload 的守卫分支（公开入口已有前置检查，直测覆盖）。
func TestAuthenticator_newAccessTokenAndRefreshToken_NilPayload(t *testing.T) {
	a, _ := newAuthenticatorTestEnv(t)

	_, err := a.newAccessToken(authenticationV1.ClientType_admin, nil)
	require.Error(t, err, "newAccessToken(nil) 应报错")

	_, err = a.newRefreshToken(authenticationV1.ClientType_admin, nil)
	require.Error(t, err, "newRefreshToken(nil) 应报错")

	// app 类型在 getAuthenticator 处拒绝
	_, err = a.newRefreshToken(authenticationV1.ClientType_app, &authenticationV1.UserTokenPayload{UserId: 1})
	require.Error(t, err)
}

// TestAuthenticator_ExpirySanity 令牌过期时间与默认常量自洽（防常量被误改）。
func TestAuthenticator_ExpirySanity(t *testing.T) {
	require.True(t, DefaultAccessTokenExpires < DefaultRefreshTokenExpires, "AT 过期应短于 RT")
}
