package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/captcha"
	"github.com/tx7do/go-utils/geoip/geolite"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent/privacy"

	ktransport "github.com/go-kratos/kratos/v2/transport"
	khttp "github.com/go-kratos/kratos/v2/transport/http"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"

	"github.com/tx7do/go-utils/netutil"
	"go-wind-admin/pkg/constants"
	"go-wind-admin/pkg/middleware/auth"
)

// 验证码相关请求头（H5：登录强制验证码，通过 header 传递以避免改动 proto 与三套前端生成代码）。
const (
	headerCaptchaID    = "X-Captcha-Id"
	headerCaptchaValue = "X-Captcha-Value"
)

// CaptchaEnabled 控制登录是否启用验证码校验（渐进式闸门的总开关）。
// 开发/无 Redis 等环境可改为 false 跳过验证码校验，避免登录被验证码闸门阻断。
const CaptchaEnabled = true

// captchaRequiredThreshold 渐进式验证码阈值（issue #1 建议项）：同一 ip+用户名
// 的登录失败计数达到该值后，后续登录强制验证码。计数由登录失败自增
// （rateLimiter.CheckAndIncr）维护、登录成功 Reset，滑动窗口 loginFailKeyTTL
// 过期自然清零——阈值取 1 即「错一次下一次就要验证码」，与锁定闸门（阈值 5）
// 之间留出验证码阶段。
const captchaRequiredThreshold = 1

// refresh token cookie 相关常量。
// refresh token 以 HttpOnly Cookie 传输，Path 收窄到刷新端点，SameSite=Lax 阻断跨站 POST。
// refresh_exp 为非 HttpOnly 的过期时间戳 cookie，供前端定时器读取以调度主动刷新。
const (
	refreshTokenCookieName = "refresh_token"
	refreshExpCookieName   = "refresh_exp"
	refreshCookiePath      = "/admin/v1/refresh-token"
)

// resolveCookieSecure 按请求的实际传输层判断是否加 Secure 属性：
// TLS 直连或经可信反代（X-Forwarded-Proto: https）→ true；明文 HTTP → false。
// 依据：带 Secure 的 cookie 在明文 HTTP 下会被浏览器拒收，导致 refresh token 无法落地。
// 伪造 X-Forwarded-Proto 只会让 cookie 多加 Secure（存不下而非泄露），失败方向安全。
func resolveCookieSecure(htr *khttp.Transport) bool {
	req := htr.Request()
	if req == nil {
		return true
	}
	if req.TLS != nil {
		return true
	}
	return strings.EqualFold(req.Header.Get("X-Forwarded-Proto"), "https")
}

// setRefreshCookies 将 refresh token 及其过期时间戳写入 Set-Cookie 响应头。
// refresh_token cookie 为 HttpOnly（JS 不可读）+ Path 收窄到刷新端点；
// refresh_exp cookie 非 HttpOnly（前端定时器可读）+ Path=/（任意页面 JS 可读）。
// 两者均 SameSite=Lax（按站点判断，localhost 不同端口属同站，dev 直连后端可落地）；
// Secure 按 TLS 自适应（明文 HTTP 下省略，否则浏览器拒收）。
func setRefreshCookies(ctx context.Context, refreshToken string, refreshExpiresInSeconds int64) {
	tr, ok := ktransport.FromServerContext(ctx)
	if !ok {
		return
	}
	htr, hok := tr.(*khttp.Transport)
	if !hok {
		return
	}
	header := htr.ReplyHeader()
	cookieSecure := resolveCookieSecure(htr)

	// HttpOnly refresh token cookie：Path 收窄到刷新端点（纵深防御，仅刷新请求携带）
	rtCookie := &http.Cookie{
		Name:     refreshTokenCookieName,
		Value:    refreshToken,
		Path:     refreshCookiePath,
		MaxAge:   int(refreshExpiresInSeconds),
		Secure:   cookieSecure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	header.Add("Set-Cookie", rtCookie.String())

	// 非 HttpOnly 过期时间戳 cookie（只含 Unix 秒，无敏感信息）。
	// Path 必须为 /：前端 JS（bootstrap 静默恢复/刷新定时器）在任意页面路径读取
	// document.cookie 判断续期窗口——收窄到刷新端点会导致普通页面读不到、刷新即丢会话。
	expCookie := &http.Cookie{
		Name:     refreshExpCookieName,
		Value:    fmt.Sprintf("%d", time.Now().Unix()+refreshExpiresInSeconds),
		Path:     "/",
		MaxAge:   int(refreshExpiresInSeconds),
		Secure:   cookieSecure,
		HttpOnly: false,
		SameSite: http.SameSiteLaxMode,
	}
	header.Add("Set-Cookie", expCookie.String())
}

// clearRefreshCookies 向响应头写入 Max-Age=0 的清除 cookie，使浏览器立即删除 refresh token 相关 cookie。
// Secure 按 TLS 自适应，与 setRefreshCookies 同逻辑，保证属性匹配可删除。
func clearRefreshCookies(ctx context.Context) {
	tr, ok := ktransport.FromServerContext(ctx)
	if !ok {
		return
	}
	htr, hok := tr.(*khttp.Transport)
	if !hok {
		return
	}
	header := htr.ReplyHeader()
	cookieSecure := resolveCookieSecure(htr)

	// 两个 cookie 的 Path 不同（refresh_token 收窄到刷新端点、refresh_exp 为 /），
	// 清除时须各自匹配原 Path，否则浏览器因属性不匹配拒绝删除。
	for name, path := range map[string]string{
		refreshTokenCookieName: refreshCookiePath,
		refreshExpCookieName:   "/",
	} {
		cookie := &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     path,
			MaxAge:   -1,
			Secure:   cookieSecure,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		}
		header.Add("Set-Cookie", cookie.String())
	}
}

// normalizeLoginVerifyError 将登录凭证校验的多种细分错误统一对外成 INVALID_PASSWORD，
// 防止攻击者通过区分"用户不存在(404)/账号冻结(401)/密码错误(400)"来枚举有效用户名。
// 真实原因仍保留在服务端日志与审计中间件的 FailureReason 中，不影响可观测性。
func normalizeLoginVerifyError(err error) error {
	switch {
	case authenticationV1.IsUserNotFound(err),
		authenticationV1.IsUserFreeze(err),
		authenticationV1.IsInvalidPassword(err):
		return authenticationV1.ErrorInvalidPassword("invalid username or password")
	default:
		return err
	}
}

type AuthenticationService struct {
	adminV1.AuthenticationServiceHTTPServer

	log *bLogger.Helper

	userRepo           data.UserRepo
	userCredentialRepo *data.UserCredentialRepo

	roleRepo                *data.RoleRepo
	tenantRepo              *data.TenantRepo
	membershipRepo          *data.MembershipRepo
	orgUnitRepo             *data.OrgUnitRepo
	roleOrgUnitRepo         *data.RoleOrgUnitRepo
	roleFieldPermissionRepo *data.RoleFieldPermissionRepo
	permissionRepo          *data.PermissionRepo

	authenticator *data.Authenticator
	clientType    authenticationV1.ClientType

	captchaClient *captcha.Captcha
	rateLimiter   *data.LoginRateLimiter

	loginPolicyRepo *data.LoginPolicyRepo

	mfaFactorRepo     *data.UserMfaFactorRepo
	mfaChallengeCache *data.MfaChallengeCache
	ssoStateCache     *data.SsoStateCache
	geoClient         *geolite.Client

	vcodeCache *data.VCodeCache
	// notifier 是唯一的对外通知出口（找回密码验证码邮件）。
	// 此前这里持有 notificationChannelRepo 并直接调 mailer.SendMail——渠道选择策略
	// 与 SMTP 细节因此散落到登录链路里，改一处漏一处。
	notifier Notifier
	mailer   *TransactionMailer
}

func NewAuthenticationService(
	ctx *bootstrap.Context,
	userRepo data.UserRepo,
	userCredentialRepo *data.UserCredentialRepo,
	roleRepo *data.RoleRepo,
	tenantRepo *data.TenantRepo,
	membershipRepo *data.MembershipRepo,
	orgUnitRepo *data.OrgUnitRepo,
	roleOrgUnitRepo *data.RoleOrgUnitRepo,
	roleFieldPermissionRepo *data.RoleFieldPermissionRepo,
	permissionRepo *data.PermissionRepo,
	authenticator *data.Authenticator,
	clientType authenticationV1.ClientType,
	captchaClient *captcha.Captcha,
	rateLimiter *data.LoginRateLimiter,
	loginPolicyRepo *data.LoginPolicyRepo,
	mfaFactorRepo *data.UserMfaFactorRepo,
	mfaChallengeCache *data.MfaChallengeCache,
	ssoStateCache *data.SsoStateCache,
	geoClient *geolite.Client,
	mailer *TransactionMailer,
	vcodeCache *data.VCodeCache,
	notifier Notifier,
) *AuthenticationService {
	return &AuthenticationService{
		log:                     ctx.NewLoggerHelper("authn/service/admin-service"),
		userRepo:                userRepo,
		userCredentialRepo:      userCredentialRepo,
		tenantRepo:              tenantRepo,
		roleRepo:                roleRepo,
		membershipRepo:          membershipRepo,
		orgUnitRepo:             orgUnitRepo,
		roleOrgUnitRepo:         roleOrgUnitRepo,
		roleFieldPermissionRepo: roleFieldPermissionRepo,
		permissionRepo:          permissionRepo,
		authenticator:           authenticator,
		clientType:              clientType,
		captchaClient:           captchaClient,
		rateLimiter:             rateLimiter,
		loginPolicyRepo:         loginPolicyRepo,
		mfaFactorRepo:           mfaFactorRepo,
		mfaChallengeCache:       mfaChallengeCache,
		ssoStateCache:           ssoStateCache,
		geoClient:               geoClient,
		mailer:                  mailer,
		vcodeCache:              vcodeCache,
		notifier:                notifier,
	}
}

// checkLoginPolicies 拉取租户登录策略并按当前上下文匹配。
// userId 传 0 时只匹配全局条目（target_id 为空）；密码校验前与取到 user 后各调用一次。
// 匹配逻辑见 data.MatchLoginPolicy（纯函数，含单测）。
// 策略查询失败时 fail-open（仅告警）——登录可用性优先于策略拦截，与验证码开关的容错取向一致。
func (s *AuthenticationService) checkLoginPolicies(ctx context.Context, tenantID, userId int64, clientIP, deviceId string) (bool, string) {
	policies, err := s.loginPolicyRepo.ListForLogin(ctx, tenantID)
	if err != nil {
		s.log.Errorf(ctx, "list login policies failed for tenant [%d]: %s", tenantID, err.Error())
		return false, ""
	}
	return data.MatchLoginPolicy(policies, userId, clientIP, deviceId, s.resolveRegionFromIP(ctx, clientIP), time.Now())
}

// resolveRegionFromIP 把客户端 IP 解析为归属地串（取省，空=解析失败）。
// REGION 策略值与此串精确相等（大小写不敏感）即命中。
// geolite 客户端内嵌库，失败不阻断登录（REGION 维度按未判定处理）。
func (s *AuthenticationService) resolveRegionFromIP(ctx context.Context, clientIP string) string {
	if clientIP == "" || s.geoClient == nil {
		return ""
	}
	res, err := s.geoClient.Query(clientIP)
	if err != nil {
		return ""
	}
	return res.Province
}

func (s *AuthenticationService) resetContextForLogin(ctx context.Context) context.Context {
	// 没有 viewer 信息，使用空的 NoopContext
	ctx = viewer.WithContext(ctx, viewer.NewNoopContext())
	// 绕过隐私保护中间件
	ctx = privacy.DecisionContext(ctx, privacy.Allow)

	return ctx
}

// Login 登录
func (s *AuthenticationService) Login(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	switch req.GetGrantType() {
	case authenticationV1.GrantType_password:
		return s.doGrantTypePassword(ctx, req)

	case authenticationV1.GrantType_refresh_token:
		// refresh token 刷新已迁移到 /admin/v1/refresh-token 端点（HttpOnly Cookie 传输），
		// login 端点不再处理 refresh_token grant type。
		return nil, authenticationV1.ErrorInvalidGrantType("use /admin/v1/refresh-token for token refresh")

	case authenticationV1.GrantType_client_credentials:
		return s.doGrantTypeClientCredentials(ctx, req)

	default:
		return nil, authenticationV1.ErrorInvalidGrantType("invalid grant type")
	}
}

// containsPermission 检查权限代码列表中是否包含指定权限代码
func containsPermission(perms []string, target string) bool {
	for _, p := range perms {
		if p == target {
			return true
		}
	}
	return false
}

// authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne 一对一用户-租户关系的授权与丰富
func (s *AuthenticationService) authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(ctx context.Context, userID, tenantID int64, tokenPayload *authenticationV1.UserTokenPayload) error {
	hasBackendAccess := false

	if tenantID > 0 {
		// 检查租户状态
		tenant, _ := s.tenantRepo.Get(ctx, &identityV1.GetTenantRequest{
			QueryBy: &identityV1.GetTenantRequest_Id{Id: tenantID},
		})
		if tenant == nil || tenant.GetStatus() != identityV1.Tenant_ON {
			return authenticationV1.ErrorForbidden("insufficient authority")
		}
	}

	// 获取角色 ID 列表
	roleIDs, err := s.userRepo.ListRoleIDsByUserID(ctx, userID)
	if err != nil || len(roleIDs) == 0 {
		s.log.Errorf(ctx, "get roles by user [%d] failed [%v]", userID, err)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}

	// 获取权限 ID 列表
	permissionIDs, err := s.roleRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
	if err != nil || len(permissionIDs) == 0 {
		s.log.Errorf(ctx, "get permissions by role ids failed [%v]", err)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}

	// 获取权限代码列表
	permissionCodes, err := s.permissionRepo.GetPermissionCodesByIDs(ctx, permissionIDs)
	if err != nil || len(permissionCodes) == 0 {
		s.log.Errorf(ctx, "get permission codes by ids failed [%v]", err)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}

	// 检查是否包含系统访问后台权限
	if containsPermission(permissionCodes, constants.SystemAccessBackendPermissionCode) {
		hasBackendAccess = true
	}

	// 授权决策
	if !hasBackendAccess {
		s.log.Errorf(ctx, "user [%d] has no backend access permission", userID)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}

	// 获取角色代码列表
	roleCodes, err := s.roleRepo.ListRoleCodesByRoleIds(ctx, roleIDs)
	if err != nil || len(roleCodes) == 0 {
		s.log.Errorf(ctx, "list role codes by role ids failed [%v]", err)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}
	tokenPayload.Roles = roleCodes
	fillAdminFlags(tokenPayload, roleCodes)

	// 聚合角色级数据范围配置进令牌（dss/dsu 轨道；语义见 aggregateDataScopes）。
	s.aggregateDataScopes(ctx, tokenPayload.GetTenantId(), userID, roleIDs, tokenPayload)
	// 聚合角色级字段权限配置进令牌（hfs 轨道；语义见 aggregateHiddenFields）。
	s.aggregateHiddenFields(ctx, tokenPayload.GetTenantId(), roleIDs, tokenPayload)

	return nil
}

// authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToMany 一对多用户-租户关系的授权与丰富
func (s *AuthenticationService) authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToMany(ctx context.Context, userID, tenantID int64, tokenPayload *authenticationV1.UserTokenPayload) error {
	var memberships []*identityV1.Membership
	if tenantID > 0 {
		// 指定租户
		membership, err := s.membershipRepo.GetMembershipByUserTenant(ctx, userID, tenantID)
		if err != nil {
			s.log.Errorf(ctx, "get user [%d] membership for tenant [%d] failed [%s]", userID, tenantID, err.Error())
			return authenticationV1.ErrorForbidden("insufficient authority")
		}
		memberships = []*identityV1.Membership{membership}
	} else {
		var err error
		// 获取所有活跃成员身份
		memberships, err = s.membershipRepo.GetUserActiveMemberships(ctx, userID)
		if err != nil || len(memberships) == 0 {
			s.log.Errorf(ctx, "list user [%d] active memberships failed [%v]", userID, err)
			return authenticationV1.ErrorForbidden("insufficient authority")
		}
	}

	hasBackendAccess := false
	var validRoleIDs []int64
	for _, m := range memberships {
		if m.GetTenantId() > 0 {
			// 检查租户状态
			tenant, _ := s.tenantRepo.Get(ctx, &identityV1.GetTenantRequest{
				QueryBy: &identityV1.GetTenantRequest_Id{Id: m.GetTenantId()},
			})
			if tenant == nil || tenant.GetStatus() != identityV1.Tenant_ON {
				continue
			}
		}

		// 获取角色 ID 列表
		roleIDs, err := s.membershipRepo.GetRoleIDsByMembership(ctx, m.GetId())
		if err != nil || len(roleIDs) == 0 {
			s.log.Errorf(ctx, "get roles by membership [%d] failed [%v]", m.GetId(), err)
			continue
		}

		// 获取权限 ID 列表
		permissionIDs, err := s.roleRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
		if err != nil || len(permissionIDs) == 0 {
			s.log.Errorf(ctx, "get permissions by role ids failed [%v]", err)
			continue
		}

		// 获取权限代码列表
		permissionCodes, _ := s.permissionRepo.GetPermissionCodesByIDs(ctx, permissionIDs)

		s.log.Infof(ctx, "user [%d] membership [%d] permission codes: %v", userID, m.GetId(), permissionCodes)

		// 检查是否包含系统访问后台权限
		if containsPermission(permissionCodes, constants.SystemAccessBackendPermissionCode) {
			hasBackendAccess = true
			validRoleIDs = append(validRoleIDs, roleIDs...)
		}
	}

	// 授权决策
	if !hasBackendAccess {
		s.log.Errorf(ctx, "user [%d] has no backend access permission", userID)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}

	// 获取角色代码列表
	roleCodes, err := s.roleRepo.ListRoleCodesByRoleIds(ctx, validRoleIDs)
	if err != nil || len(roleCodes) == 0 {
		s.log.Errorf(ctx, "list role codes by role ids failed [%v]", err)
		return authenticationV1.ErrorForbidden("insufficient authority")
	}
	tokenPayload.Roles = roleCodes
	fillAdminFlags(tokenPayload, roleCodes)

	// 聚合角色级数据范围配置进令牌（dss/dsu 轨道；语义见 aggregateDataScopes）。
	s.aggregateDataScopes(ctx, tokenPayload.GetTenantId(), userID, validRoleIDs, tokenPayload)
	// 聚合角色级字段权限配置进令牌（hfs 轨道；语义见 aggregateHiddenFields）。
	s.aggregateHiddenFields(ctx, tokenPayload.GetTenantId(), validRoleIDs, tokenPayload)

	return nil
}

// authorizeAndEnrichUserTokenPayload 授权并丰富用户令牌载荷
func (s *AuthenticationService) authorizeAndEnrichUserTokenPayload(ctx context.Context, userID, tenantID int64, tokenPayload *authenticationV1.UserTokenPayload) error {
	switch constants.DefaultUserTenantRelationType {
	case constants.UserTenantRelationOneToOne:
		return s.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(ctx, userID, tenantID, tokenPayload)

	case constants.UserTenantRelationOneToMany:
		return s.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToMany(ctx, userID, tenantID, tokenPayload)

	default:
		s.log.Errorf(ctx, "unsupported user-tenant relation type: %d", constants.DefaultUserTenantRelationType)
		return authenticationV1.ErrorServiceUnavailable("unsupported user-tenant relation type")
	}
}

// resolveUserAuthority 解析用户权限信息
func (s *AuthenticationService) resolveUserAuthority(ctx context.Context, user *identityV1.User, tokenPayload *authenticationV1.UserTokenPayload) error {
	if user.GetStatus() != identityV1.User_NORMAL {
		s.log.Errorf(ctx, "user [%d] is [%v]", user.GetId(), user.GetStatus())
		return authenticationV1.ErrorForbidden("user is disabled")
	}

	if err := s.authorizeAndEnrichUserTokenPayload(ctx, user.GetId(), user.GetTenantId(), tokenPayload); err != nil {
		return err
	}

	return nil
}

// doGrantTypePassword 处理授权类型 - 密码
func (s *AuthenticationService) doGrantTypePassword(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	ctx = s.resetContextForLogin(ctx)

	// 取客户端 IP（供限流维度使用），失败不阻断登录
	clientIP := netutil.ClientIPFromContext(ctx)
	// 剥离 CR/LF，防止含换行的用户名注入文本日志行（伪造条目/行内注入）。
	username := strings.NewReplacer("\r", "", "\n", "").Replace(req.GetUsername())

	// ===== 租户解析（提前到限流预检之前）：tenant_code 留空视为平台（tenant 0）， =====
	// ===== 非空则按编号定位租户。解析后的 tenantID 限定后续凭证查询范围， =====
	// ===== 消除同名 identifier 跨租户歧义；identifier 反查依赖它，必须先行。 =====
	var tenantID int64 = 0
	if code := req.GetTenantCode(); strings.TrimSpace(code) != "" {
		tenant, _ := s.tenantRepo.Get(ctx, &identityV1.GetTenantRequest{
			QueryBy: &identityV1.GetTenantRequest_Code{Code: code},
		})
		// 查不到、或租户非启用状态，统一返回同一文案，防止通过返回差异枚举有效租户编号
		if tenant == nil || tenant.GetStatus() != identityV1.Tenant_ON {
			return nil, authenticationV1.ErrorBadRequest("invalid tenant")
		}
		tenantID = tenant.GetId()
	}

	// ===== identifier 智能解析（提前到限流预检之前）：输入含 @ 视为 email、 =====
	// ===== 纯数字视为 mobile，经 user 表反查得到真实 username 后仍走 USERNAME =====
	// ===== 维度凭证校验。未命中时原样返回，交由凭证校验走统一失败路径（防枚举）；
	// ===== mobile 多行歧义直接拒绝。
	// P2 修复：解析必须先于限流预检——此前 IsLocked 用原始输入、CheckAndIncr 用
	// 解析后 username，预检与计数的账号键不一致：admin 被锁后改用 admin@victim.com
	//（或大小写变体经 ci collation 命中同一用户）发起请求，预检查的是未锁的变体键
	// 照常放行，用户维度锁形同虚设。统一用解析后的 username 作限流键，让 email/
	// 手机号/大小写变体全部落到同一个账号键上。
	if resolved, _, rerr := s.userRepo.FindUsernameByIdentifier(ctx, tenantID, username); rerr != nil {
		return nil, rerr
	} else if resolved != username {
		username = resolved
	}

	// ===== H5 闸门 1：登录限流预检（按 IP + 用户名双维度）=====
	if s.rateLimiter != nil {
		if locked, lerr := s.rateLimiter.IsLocked(ctx, clientIP, username); lerr != nil {
			s.log.Errorf(ctx, "login rate limiter pre-check failed: %s", lerr.Error())
		} else if locked {
			s.log.Warnf(ctx, "login blocked by rate limiter: ip=%s, username=%s", clientIP, username)
			return nil, authenticationV1.ErrorBadRequest("too many login failures, please try again later")
		}
	}

	// ===== H5 闸门 2：渐进式验证码（同一 ip+用户名失败计数达阈值后强制；通过 HTTP Header 传递，避免改动 proto/前端生成代码）=====
	// 未达阈值直接放行；达到阈值后缺失返回 CAPTCHA_REQUIRED（三端登录页按此
	// reason 点亮验证码字段）、校验不通过返回 CAPTCHA_INVALID。
	if err := s.verifyLoginCaptcha(ctx, clientIP, username); err != nil {
		return nil, err
	}

	// ===== 登录策略闸门（全局部分）：target_id 为空的策略不依赖用户身份， =====
	// ===== 在密码校验之前拦截，被封锁的 IP 连 user 表查询都省掉。 =====
	// ===== 用户定向策略（target_id = userId）在取到 user 后二次检查。
	if s.loginPolicyRepo != nil {
		if blocked, reason := s.checkLoginPolicies(ctx, tenantID, 0, clientIP, req.GetDeviceId()); blocked {
			s.log.Warnf(ctx, "login blocked by policy: ip=%s username=%s reason=%s", clientIP, username, reason)
			return nil, authenticationV1.ErrorForbidden("login blocked by security policy")
		}
	}

	// ===== 凭证校验：在解析出的 tenant 范围内查单条凭证并校验密码 =====
	// 注意用解析后的 username 局部变量（可能是 email/mobile 反查所得），而非 req 原始输入
	var matchedUserID int64
	var err error
	matchedUserID, err = s.userCredentialRepo.FindUserCredential(ctx, tenantID, authenticationV1.UserCredential_USERNAME, username, req.GetPassword(), true)
	if err != nil {
		// 服务端日志保留真实原因（USER_NOT_FOUND / USER_FREEZE / INVALID_PASSWORD），便于运维排查
		s.log.Errorf(ctx, "verify user credential failed for username [%s]: %s", username, err.Error())

		// H5：登录失败时自增失败计数（按 IP + 用户名双维度）
		if s.rateLimiter != nil {
			if _, _, _, cerr := s.rateLimiter.CheckAndIncr(ctx, clientIP, username); cerr != nil {
				s.log.Errorf(ctx, "login rate limiter incr failed: %s", cerr.Error())
			}
		}

		// 对客户端统一返回同一文案，避免通过 HTTP 状态码/reason 枚举有效用户名（H11）
		return nil, normalizeLoginVerifyError(err)
	}

	// 获取用户信息（按凭证归属的 user_id 精确查找，避免同 identifier 多租户歧义）
	var user *identityV1.User
	user, err = s.userRepo.Get(ctx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: matchedUserID}})
	if err != nil {
		s.log.Errorf(ctx, "get user by id [%d] failed [%s]", matchedUserID, err.Error())
		return nil, err
	}

	// 纵深防御：凭证行的 tenant 必须与用户行的 tenant 一致，否则拒绝登录
	if user.GetTenantId() != tenantID {
		s.log.Errorf(ctx, "tenant mismatch for user [%d]: credential tenant [%d] vs user tenant [%d]",
			matchedUserID, tenantID, user.GetTenantId())
		return nil, authenticationV1.ErrorBadRequest("invalid tenant")
	}

	// ===== 登录策略闸门（用户定向部分）：密码已通过、userId 已知， =====
	// ===== 检查 target_id 约束到该用户的策略条目。
	if s.loginPolicyRepo != nil {
		if blocked, reason := s.checkLoginPolicies(ctx, tenantID, user.GetId(), clientIP, req.GetDeviceId()); blocked {
			s.log.Warnf(ctx, "login blocked by user-targeted policy: uid=%d ip=%s reason=%s", user.GetId(), clientIP, reason)
			return nil, authenticationV1.ErrorForbidden("login blocked by security policy")
		}
	}

	tokenPayload := &authenticationV1.UserTokenPayload{
		UserId:   user.GetId(),
		TenantId: user.TenantId,
		Username: user.Username,
		ClientId: req.ClientId,
		DeviceId: req.DeviceId,
	}

	// 解析用户权限信息
	err = s.resolveUserAuthority(ctx, user, tokenPayload)
	if err != nil {
		s.log.Errorf(ctx, "resolve user [%d] authority failed [%s]", user.GetId(), err.Error())
		return nil, err
	}

	// ===== MFA 闸门：若该用户绑定了 ENABLED 的 TOTP 因子，则不签发 token， =====
	// ===== 改为签发 operation_id，要求前端走二次验证（MfaService.VerifyMFAChallenge）。
	// 注意：此处不清零限流计数——认证尚未完成；真正清零在 VerifyMFAChallenge 通过后。
	if s.mfaFactorRepo != nil {
		needMfa, merr := s.mfaFactorRepo.HasEnabledTotp(ctx, user.GetTenantId(), user.GetId())
		if merr != nil {
			// fail-closed：MFA 状态查询失败时拒绝登录，避免已绑定用户在 DB 故障时
			// 被降级为单因子放行（与上方凭证校验出错即拒登的行为一致）。
			s.log.Errorf(ctx, "check mfa factor failed for user [%d]: %s", user.GetId(), merr.Error())
			return nil, authenticationV1.ErrorInternalServerError("mfa check failed")
		}
		if needMfa && s.mfaChallengeCache != nil {
			opId, cerr := s.mfaChallengeCache.SetLoginChallenge(ctx, tokenPayload, req.GetClientType())
			if cerr != nil {
				s.log.Errorf(ctx, "set mfa login challenge failed for user [%d]: %s", user.GetId(), cerr.Error())
				return nil, authenticationV1.ErrorInternalServerError("mfa challenge failed")
			}
			return &authenticationV1.LoginResponse{
				TokenType:      authenticationV1.TokenType_bearer,
				AccessToken:    "",
				MfaOperationId: trans.Ptr(opId),
			}, nil
		}
	}

	// 生成令牌
	accessToken, refreshToken, err := s.authenticator.CreateUserToken(ctx, req.GetClientType(), tokenPayload)
	if err != nil {
		return nil, err
	}

	// 记录会话元数据（在线会话列表展示用）；失败不阻断登录
	recordSessionMeta(ctx, s.log, s.authenticator, req.GetClientType(), tokenPayload)

	// 记录最后登录时间与 IP（用户列表/个人中心展示用）；失败不阻断登录
	recordUserLastLogin(ctx, s.log, s.userRepo, user.GetId(), clientIP)

	// H5：登录成功后清零失败计数
	if s.rateLimiter != nil {
		s.rateLimiter.Reset(ctx, clientIP, username)
	}

	// refresh token 通过 HttpOnly Cookie 下发，不再放入响应体
	refreshExpiresIn := int64(s.authenticator.GetRefreshTokenExpires(req.GetClientType()).Seconds())
	setRefreshCookies(ctx, refreshToken, refreshExpiresIn)

	return &authenticationV1.LoginResponse{
		TokenType:   authenticationV1.TokenType_bearer,
		AccessToken: accessToken,
		ExpiresIn:   int64(s.authenticator.GetAccessTokenExpires(req.GetClientType()).Seconds()),
	}, nil
}

// recordUserLastLogin 记录用户最后登录时间与 IP。
// 仅用于展示（用户列表"最后登录"列、个人中心），更新失败不阻断登录流程。
// 密码登录与 MFA 挑战通过两条成功路径都调用。
func recordUserLastLogin(ctx context.Context, log *bLogger.Helper, userRepo data.UserRepo, userID int64, clientIP string) {
	if userID == 0 || userRepo == nil {
		return
	}
	mask, err := fieldmaskpb.New(&identityV1.User{}, "last_login_at", "last_login_ip")
	if err != nil {
		log.Errorf(ctx, "build last-login fieldmask failed: %s", err.Error())
		return
	}
	uerr := userRepo.Update(ctx, &identityV1.UpdateUserRequest{
		Id: userID,
		Data: &identityV1.User{
			LastLoginAt: timeutil.TimeToTimestamppb(trans.Ptr(time.Now())),
			LastLoginIp: trans.Ptr(clientIP),
		},
		UpdateMask: mask,
	})
	if uerr != nil {
		log.Errorf(ctx, "record last login for user [%d] failed: %s", userID, uerr.Error())
	}
}

// fillAdminFlags 按角色码填充 token 的平台/租户管理员标志。
// 该标志此前从未被赋值（全仓库仅消费无生产），导致下游
// GetIsPlatformAdmin 判定（MFA 重置、用户管理越权校验等）形同虚设。
func fillAdminFlags(tokenPayload *authenticationV1.UserTokenPayload, roleCodes []string) {
	for _, rc := range roleCodes {
		if rc == constants.PlatformAdminRoleCode && tokenPayload.GetTenantId() == 0 {
			tokenPayload.IsPlatformAdmin = trans.Ptr(true)
		}
		if rc == constants.TenantAdminRoleCode {
			tokenPayload.IsTenantAdmin = trans.Ptr(true)
		}
	}
}

// verifyLoginCaptcha 渐进式校验登录请求携带的验证码。
// 验证码 id/value 通过 HTTP Header（X-Captcha-Id / X-Captcha-Value）传递。
// 仅当同一 ip+用户名的登录失败计数达到 captchaRequiredThreshold 时强制——
// 计数由登录失败自增维护、登录成功 Reset，未达阈值时不校验也不消费验证码。
// captchaClient.Verify 已是 verify-and-delete 单次有效语义。
// 注意：refresh_token / client_credentials 等非密码授权不走此校验（仅 doGrantTypePassword 调用）。
func (s *AuthenticationService) verifyLoginCaptcha(ctx context.Context, clientIP, username string) error {
	if !CaptchaEnabled {
		// 验证码开关关闭，跳过校验
		return nil
	}
	if s.captchaClient == nil {
		// captcha 未配置时 fail-open（仅记录告警），避免影响登录基本功能
		return nil
	}
	// 渐进式闸门：失败计数读的是限流器的只读快照；Redis 不可用时返回 0，
	// 与限流闸门的 fail-open 语义一致（限流是防御增强，不应故障时堵死登录）。
	if s.rateLimiter == nil || s.rateLimiter.FailureAttempts(ctx, clientIP, username) < captchaRequiredThreshold {
		return nil
	}
	header := netutil.HeaderFromContext(ctx)
	if header == nil {
		return adminV1.ErrorCaptchaRequired("captcha required")
	}
	captchaID := strings.TrimSpace(header.Get(headerCaptchaID))
	captchaValue := strings.TrimSpace(header.Get(headerCaptchaValue))
	if captchaID == "" || captchaValue == "" {
		return adminV1.ErrorCaptchaRequired("captcha required")
	}
	ok, err := s.captchaClient.Verify(ctx, captchaID, captchaValue)
	if err != nil {
		s.log.Errorf(ctx, "verify captcha failed: %s", err.Error())
		// P3 加固：校验异常也销毁该验证码（图穷匕见——不可信状态下让单码
		// 不再可用，缩小在线试猜窗口）。
		_ = s.captchaClient.Delete(ctx, captchaID)
		return adminV1.ErrorCaptchaInvalid("invalid captcha")
	}
	if !ok {
		// P3 加固：校验失败（含不匹配/过期不存在）销毁验证码——失败后单码
		// 仍可用会在 10 分钟 TTL 内形成在线试猜窗口。
		_ = s.captchaClient.Delete(ctx, captchaID)
		return adminV1.ErrorCaptchaInvalid("invalid captcha")
	}
	return nil
}

// doGrantTypeRefreshToken 处理授权类型 - 刷新令牌
func (s *AuthenticationService) doGrantTypeRefreshToken(ctx context.Context, req *authenticationV1.LoginRequest, refreshToken string) (*authenticationV1.LoginResponse, error) {
	// refresh token 为自描述 JWT，VerifyRefreshToken 验签并原子轮换旧令牌，返回 uid/jti。
	// 不再依赖 access token 提供的身份信息。旧 jti 用于继承会话元数据的登录时间。
	// grace=true 表示 RT 处于宽限窗口（刚被并发刷新对撞方轮换掉），本次兑换
	// 一个独立新会话，不做旧会话元数据继承。
	userId, oldJti, grace, err := s.authenticator.VerifyRefreshToken(ctx, req.GetClientType(), refreshToken)
	if err != nil {
		s.log.Errorf(ctx, "verify refresh token failed: [%s]", err)
		return nil, authenticationV1.ErrorIncorrectRefreshToken("invalid refresh token")
	}

	// 本端点在鉴权白名单内（refresh token 独立鉴权），ctx 无 auth 中间件注入的
	// ViewerContext，而下方 userRepo.Get 等查询走 ent privacy（缺 viewer 直接 500
	// "missing ViewerContext"）。uid 来自已验签的自描述 JWT 且按主键精确查询，
	// 注入系统级 viewer 查询不会越权。
	ctx = viewer.WithSystemContext(ctx)

	// 获取用户信息
	user, err := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: userId,
		},
	})
	if err != nil {
		return nil, err
	}

	tokenPayload := &authenticationV1.UserTokenPayload{
		UserId:   user.GetId(),
		TenantId: user.TenantId,
		Username: user.Username,
		ClientId: req.ClientId,
		DeviceId: req.DeviceId,
	}

	// 解析用户权限信息
	err = s.resolveUserAuthority(ctx, user, tokenPayload)
	if err != nil {
		s.log.Errorf(ctx, "resolve user [%d] authority failed [%s]", user.GetId(), err.Error())
		return nil, err
	}

	// 生成令牌
	accessToken, newRefreshToken, err := s.authenticator.CreateUserToken(ctx, req.GetClientType(), tokenPayload)
	if err != nil {
		return nil, err
	}

	// 记录代际链：新 jti 由旧 jti 轮换而来。踢下线沿链回溯删除整条世系的
	// AT（轮换已不再删除旧 AT，见 VerifyAndRevokeTokenPair）。失败仅降级，
	// 不阻断刷新。
	if lerr := s.authenticator.AddTokenLineage(ctx, req.GetClientType(), tokenPayload.GetUserId(), tokenPayload.GetJti(), oldJti); lerr != nil {
		s.log.Errorf(ctx, "record token lineage failed for user [%d]: %v", userId, lerr)
	}

	// 记录新令牌对的会话元数据：刷新轮换是同一客户端续期而非重新登录，
	// 登录时间继承旧会话（旧元数据已随旧令牌对在 Lua 脚本中原子删除）；
	// 宽限兑换出的独立新会话无可继承，登录时间取当下。
	var loginAt int64
	if !grace {
		oldMeta, gerr := s.authenticator.GetSessionMeta(ctx, req.GetClientType(), userId, oldJti)
		if gerr != nil {
			s.log.Errorf(ctx, "get old session meta failed for user [%d]: %v", userId, gerr)
		}
		if oldMeta != nil {
			loginAt = oldMeta.LoginAt
		}
	}
	recordSessionMetaAt(ctx, s.log, s.authenticator, req.GetClientType(), tokenPayload, loginAt)

	// refresh token 通过 HttpOnly Cookie 下发，不再放入响应体
	refreshExpiresIn := int64(s.authenticator.GetRefreshTokenExpires(req.GetClientType()).Seconds())
	setRefreshCookies(ctx, newRefreshToken, refreshExpiresIn)

	return &authenticationV1.LoginResponse{
		TokenType:   authenticationV1.TokenType_bearer,
		AccessToken: accessToken,
		ExpiresIn:   int64(s.authenticator.GetAccessTokenExpires(req.GetClientType()).Seconds()),
	}, nil
}

// doGrantTypeClientCredentials 处理授权类型 - 客户端凭据
func (s *AuthenticationService) doGrantTypeClientCredentials(_ context.Context, _ *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	return nil, authenticationV1.ErrorInvalidGrantType("invalid grant type")
}

// Logout 登出
func (s *AuthenticationService) Logout(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	if err = s.authenticator.RevokeUserToken(ctx, s.clientType, operator.GetUserId()); err != nil {
		return nil, err
	}

	// 清除 refresh token 相关 cookie
	clearRefreshCookies(ctx)

	return &emptypb.Empty{}, nil
}

// RefreshToken 刷新令牌
// refresh token 现以 HttpOnly Cookie 传输，本接口已加入白名单（无需 access token）。
// refresh token 为自描述 JWT，VerifyRefreshToken 从中解析 uid/jti 完成独立鉴权。
func (s *AuthenticationService) RefreshToken(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error) {
	// 校验授权类型
	if req.GetGrantType() != authenticationV1.GrantType_refresh_token {
		return nil, authenticationV1.ErrorInvalidGrantType("invalid grant type")
	}

	// refresh token 从 HttpOnly Cookie 读取，不再从请求体获取
	refreshToken := netutil.CookieFromContext(ctx, refreshTokenCookieName)
	if refreshToken == "" {
		return nil, authenticationV1.ErrorIncorrectRefreshToken("refresh token cookie is missing")
	}

	// admin 客户端类型固定
	req.ClientType = trans.Ptr(authenticationV1.ClientType_admin)

	return s.doGrantTypeRefreshToken(ctx, req, refreshToken)
}

// ValidateToken 验证令牌
func (s *AuthenticationService) ValidateToken(ctx context.Context, req *authenticationV1.ValidateTokenRequest) (*authenticationV1.ValidateTokenResponse, error) {
	return s.authenticator.Authenticate(ctx, req)
}

// 注册流程已整体移除：管理底座的账号一律由管理员在用户管理创建，
// 不提供自主注册（原 RegisterUser 的"先建用户后验密码"还会留下半注册孤儿）。

func (s *AuthenticationService) WhoAmI(ctx context.Context, _ *emptypb.Empty) (*authenticationV1.WhoAmIResponse, error) {
	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	return &authenticationV1.WhoAmIResponse{
		UserId:   operator.GetUserId(),
		Username: operator.GetUsername(),
	}, nil
}

func (s *AuthenticationService) GenerateCaptcha(ctx context.Context, _ *emptypb.Empty) (*authenticationV1.GenerateCaptchaResponse, error) {
	captchaId, captchaImage, answer, err := s.captchaClient.Generate()
	if err != nil {
		s.log.Errorf(ctx, "generate captcha failed: %s", err.Error())
		return nil, authenticationV1.ErrorInternalServerError("generate captcha failed")
	}

	// Generate() 只生成验证码但不落盘，必须手动 Save 到 Redis，否则 Verify 时查不到。
	if err = s.captchaClient.Save(ctx, captchaId, answer); err != nil {
		s.log.Errorf(ctx, "save captcha failed: %s", err.Error())
		return nil, authenticationV1.ErrorInternalServerError("save captcha failed")
	}

	return &authenticationV1.GenerateCaptchaResponse{
		CaptchaId:   captchaId,
		ImageBase64: captchaImage,
	}, nil
}

func (s *AuthenticationService) VerifyCaptcha(ctx context.Context, req *authenticationV1.VerifyCaptchaRequest) (*authenticationV1.VerifyCaptchaResponse, error) {
	ok, err := s.captchaClient.Verify(ctx, req.GetCaptchaId(), req.GetUserInput())
	if err != nil {
		s.log.Errorf(ctx, "verify captcha failed: %s", err.Error())
		return nil, authenticationV1.ErrorInternalServerError("verify captcha failed")
	}

	return &authenticationV1.VerifyCaptchaResponse{
		Valid: ok,
	}, nil
}
