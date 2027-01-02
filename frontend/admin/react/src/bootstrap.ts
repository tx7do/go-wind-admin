import {
  configureAdminRuntime,
  configureQueryClient,
  connectSSEServer,
  coreLocaleLoaders,
  coreResources,
  initI18n,
  setAuthGateway,
  startRefreshTimer,
  RequestClient,
  type HttpResponse,
  useAuthStore,
  usePreferencesStore,
} from '@go-wind/admin-react';
import i18n from 'i18next';
import {zhCN, allNamespaces, supportedLocales, ensureLocaleResources, type SupportedLocale} from '@/locales';
import {
  loginMutation,
  logoutMutation,
  refreshTokenMutation,
  verifyMfaMutation,
} from '@/api/hooks/auth';
import { apiClient } from '@/api/client';
import { fetchUserProfile } from '@/api/hooks/user-profile';
import { encryptPasswordEnvelope } from '@/utils';
import { useTenantImpersonateStore } from '@/stores/tenant-impersonate';

/**
 * 应用启动初始化
 */
export async function bootstrap() {
  // 运行时开关注入（包内不读 import.meta.env——lib 构建会把它静态替换成包构建时的值）
  // apiBaseUrl：serverExportFile 拼服务端全量导出地址用（与 RequestClient.init 同源）
  configureAdminRuntime({ isDev: import.meta.env.DEV, apiBaseUrl: import.meta.env.VITE_API_URL });
  configureQueryClient({ isDev: import.meta.env.DEV });

  // 认证数据面注入：机制（token 内存态/刷新调度/MFA 挑战/登出清理）在包内，
  // 后端调用与口令加密（密钥属宿主 env）全部由宿主实现 AuthGateway
  setAuthGateway({
    login: (params) => loginMutation.execute(params as Parameters<typeof loginMutation.execute>[0]),
    verifyMfa: (params) => verifyMfaMutation.execute(params),
    ssoLogin: (params) => apiClient.authenticationService.SsoLogin(params),
    logout: () => logoutMutation.execute({}),
    refresh: () => refreshTokenMutation.execute(undefined),
    fetchProfile: async () => (await fetchUserProfile()) as unknown as Parameters<
      ReturnType<typeof useAuthStore.getState>['setUserInfo']
    >[0],
    encryptPassword: (plain) => encryptPasswordEnvelope(plain),
  });

  await _initI18n();

  // 全局错误观测：未处理的 promise 拒绝/运行时异常若无人接管会静默丢失，
  // 统一加 [GlobalError] 前缀落 console，保证浏览器端排查有迹可循。
  window.addEventListener('unhandledrejection', (event) => {
    console.error('[GlobalError] unhandled rejection:', event.reason);
  });
  window.addEventListener('error', (event) => {
    console.error('[GlobalError] uncaught error:', event.error ?? event.message);
  });

  // 可放全局初始化逻辑
  console.log('✅ 应用启动初始化完成');
}

/**
 * 从 refresh_exp cookie 读取 refresh token 的过期时间戳（Unix 秒）。
 * 返回毫秒级时间戳或 null（cookie 不存在/已过期）。
 */
function getRefreshExpireAt(): number | null {
  const match = document.cookie
    .split('; ')
    .find((row) => row.startsWith('refresh_exp='));
  if (!match) return null;
  const parts = match.split('=');
  if (parts.length < 2) return null;
  const val = parseInt(parts[1], 10);
  if (!Number.isFinite(val) || val <= 0) return null;
  return val * 1000;
}

async function _initI18n() {
  // 从 preferences 获取初始语言
  const initialLocale = usePreferencesStore.getState().preferences.app.locale;

  // i18n 资源 = 包内置框架命名空间（common/auth/editor/preferences）+ 宿主命名空间，
  // 同名时宿主覆盖包内置（routes 是宿主业务路由标题，必须宿主侧提供）。
  // 语言包懒加载：启动只注册回退语 zh-CN + 初始语言，其余语言切换时经
  // ensureLocaleBundle 动态加载注册——全量预载会把 14 语 × ~70 个命名空间 JSON
  // 全部打进启动图（~980 请求/次刷新，2027-01 实测）。
  const coreByLocale = coreResources as unknown as Record<
    string,
    Record<string, Record<string, unknown>> | undefined
  >;
  const mergedResources: Record<string, Record<string, Record<string, unknown>>> = {
    'zh-CN': {
      ...coreByLocale['en-US'],
      ...coreByLocale['zh-CN'],
      ...zhCN,
    } as Record<string, Record<string, unknown>>,
  };
  if (initialLocale && initialLocale !== 'zh-CN') {
    // preferences.app.locale 的类型面是包内两语联合，运行时实际承载 14 语值
    // （语言种子/宿主 localeOptions 口径），以运行时值为准；
    // 包内置框架命名空间（除 zh-CN / en-US 外）需经 coreLocaleLoaders 懒加载。
    const coreLoader = coreLocaleLoaders[initialLocale];
    const [bundle, loadedCore] = await Promise.all([
      ensureLocaleResources(initialLocale as SupportedLocale),
      coreLoader
        ? coreLoader().then((res) => res as Record<string, Record<string, unknown>>)
        : Promise.resolve(undefined),
    ]);
    mergedResources[initialLocale] = {
      ...coreByLocale['en-US'],
      ...(loadedCore ?? coreByLocale[initialLocale]),
      ...bundle,
    };
  }

  // 初始化 i18n（传入初始语言与合并资源）
  await initI18n(initialLocale, {
    resources: mergedResources,
    namespaces: allNamespaces,
    supportedLngs: supportedLocales,
    missingKeyWarn: import.meta.env.DEV,
  });

  // 注入 RequestClient 回调（业务层 → 基础设施层）
  // 必须在 initStores 之后，因为 getToken 依赖 accessStore
  RequestClient.init(import.meta.env.VITE_API_URL, {
    getToken: () => useAuthStore.getState().accessToken,
    getLocale: () => i18n.language,
    refreshToken: async () => useAuthStore.getState().refreshToken(),
    onReAuthenticate: async () => {
      // 会话失效即退出代租户态（下一会话默认回平台全域视图）
      useTenantImpersonateStore.getState().clearTenant();
      useAuthStore.getState().forceLogout();
    },
    onError: (msg) => console.error('[RequestClient]', msg),
    getErrorMsg: getErrorMsg,
  });

  // 代租户操作（issue #13）：平台管理员在头部选择生效租户后，所有管理
  // 请求携带 X-Tenant-Id——后端把数据面与租户闸门切到该租户，token 未动。
  // 空选 = 平台全域视图（不携带头）。
  RequestClient.getInstance().addRequestInterceptor({
    fulfilled: (config) => {
      const tenantId = useTenantImpersonateStore.getState().tenantId;
      if (tenantId) {
        config.headers['X-Tenant-Id'] = tenantId;
      }
      return config as never;
    },
  });

  // 登出/会话失效（access token 被清空）即退出代租户态：否则同一浏览器里下一个
  // 平台账号登录会静默继承上一个管理员的租户选择。只在"已登录 → 未登录"时清，
  // 避免启动期 accessToken 尚为 null 或刷新令牌时误清。
  useAuthStore.subscribe((state, prevState) => {
    if (prevState.accessToken && !state.accessToken) {
      useTenantImpersonateStore.getState().clearTenant();
    }
  });

  // SSE 基础地址由宿主从自身 env 解析后传入（包内零 env 直读），
  // 后续 token 刷新的重连会复用该地址
  const sseBaseUrl = import.meta.env.VITE_SSE_URL ?? '/api/sse';

  // 页面刷新后的会话恢复：
  // access token 仅存内存，刷新页面后丢失。refresh token 现以 HttpOnly Cookie 传输，
  // 刷新后仍在。若检测到有效的 refresh_exp cookie，静默调 /refresh-token 换回新 access token，
  // 使用户无感知地恢复会话，无需重新登录。
  const { accessToken } = useAuthStore.getState();
  if (accessToken) {
    // 内存中仍有 access token（如 SPA 内导航），仅需恢复定时器
    startRefreshTimer();
  } else {
    // 内存无 access token（页面刷新），尝试静默恢复
    const refreshExpireAt = getRefreshExpireAt();
    const now = Date.now();
    if (refreshExpireAt && refreshExpireAt > now) {
      try {
        // refresh token cookie 由浏览器自动携带，无需前端传参
        const newToken = await useAuthStore.getState().refreshToken();
        if (newToken) {
          // 恢复用户信息（刷新页面后内存丢失）。profile 拉取失败不能记录后继续——
          // AuthGuard 只查 token，放行半残会话（有 token 无 userInfo）会让所有依赖
          // userInfo.id 的页面把字面量 "undefined" 当用户 ID 发出去（后端解析 500），
          // 而补拉要等下一个刷新定时器 tick（最长约 90 分钟）。短暂重试消化后端
          // 重启窗口期，仍失败则强制登出收敛到干净的重登录。
          type Profile = Parameters<
            ReturnType<typeof useAuthStore.getState>['setUserInfo']
          >[0];
          let profile: Profile | null = null;
          let lastError: unknown = null;
          for (let attempt = 1; attempt <= 3 && !profile; attempt += 1) {
            try {
              profile = (await fetchUserProfile()) as unknown as Profile;
            } catch (e) {
              lastError = e;
              console.error(
                `[Bootstrap] silent restore: fetch user profile failed (attempt ${attempt}/3):`,
                e,
              );
            }
            if (!profile && attempt < 3) {
              await new Promise((resolve) => setTimeout(resolve, 400));
            }
          }
          if (profile) {
            useAuthStore.getState().setUserInfo(profile);
            // 恢复 SSE 连接与刷新定时器
            connectSSEServer(sseBaseUrl);
            startRefreshTimer();
            console.log('[Bootstrap] session silently restored via refresh cookie');
          } else {
            console.error(
              '[Bootstrap] silent restore: user profile unavailable after retries, forcing logout:',
              lastError,
            );
            useAuthStore.getState().forceLogout();
          }
        }
      } catch (e) {
        // 必须带出真实错误：固定话术会把 refresh 端点 500/网络错等真因
        // 掩盖成"cookie 无效"（认证链路排查教训，三端同款问题一并清理）
        console.error('[Bootstrap] silent restore failed (refresh cookie 可能无效或过期):', e);
      }
    }
  }
}

/**
 * 请求是否发往登录接口本身（/admin/v1/login）。
 *
 * 登录话术（凭据三族统一口径）只属于这个端点：全局 errors 表是资源语义
 * （USER_NOT_FOUND = 用户不存在），不能让任意接口的 USER_NOT_FOUND 都被
 * 改写成"用户名或密码错误"。axios 错误的 response.config.url 即生成客户端
 * 传入的 path（baseURL 在请求期才拼接），相等比较即可；/admin/v1/login-policy
 * 等前缀撞车由完整路径等值排除。
 */
function isLoginRequest(error: unknown) {
  const url =
    error && typeof error === 'object' && 'response' in error
      ? (error as { response?: { config?: { url?: string } } }).response?.config?.url
      : undefined;
  return url === '/admin/v1/login' || (url ?? '').startsWith('/admin/v1/login?');
}

/**
 * issue #31：业务拒绝详情回显。后端把业务细节（typeCode is required /
 * tenant already exists）写在 message 里，通用 reason 的 i18n 文案（请求参数
 * 错误/请求冲突）不携带这些语义，用户看不到"错在哪、怎么办"。规则：
 * - 仅 4xx：5xx 的 message 可能携带底层错误串（DB/内部异常文本），不外泄；
 * - 凭据/验证码/令牌族豁免：i18n 文案已是完整语义，拼接英文 message 只会
 *   双语重复（登录面的凭据文案另有承接：react 宿主 login 命名空间 / vben
 *   登录面 message 直显）；
 * - detail 与主文案相同则不重复拼接。
 */
const DETAIL_SUPPRESSED_REASONS = new Set([
  'INVALID_PASSWORD',
  'USER_NOT_FOUND',
  'INVALID_TENANT',
  'USER_FREEZE',
  'CAPTCHA_INVALID',
  'CAPTCHA_REQUIRED',
  'INVALID_GRANT_TYPE',
  'UNAUTHORIZED',
  'INVALID_TOKEN',
  'TOKEN_EXPIRED',
  'TOKEN_NOT_EXIST',
  'INCORRECT_ACCESS_TOKEN',
  'INCORRECT_REFRESH_TOKEN',
  'ACCESS_TOKEN_NOT_FOUND',
  'REFRESH_TOKEN_NOT_FOUND',
]);

function businessDetail(resData: HttpResponse | undefined, reason?: string): string {
  if (!resData) return '';
  const status = Number(resData.code) || 0;
  if (status < 400 || status >= 500) return '';
  if (reason && DETAIL_SUPPRESSED_REASONS.has(reason)) return '';
  return (resData.message ?? '').trim();
}

function withBusinessDetail(
  base: string,
  resData: HttpResponse | undefined,
  reason?: string,
): string {
  const detail = businessDetail(resData, reason);
  if (!detail || detail === base) return base;
  return `${base}: ${detail}`;
}

/**
 * 获取错误提示文本。
 *
 * 错误提示统一基于后端返回的 reason 字段经 i18n 翻译得到，
 * 后端 message 字段作为 4xx 业务详情补充展示（issue #31）。
 * - 网络错误 / 超时：走对应的 i18n 文案
 * - reason 命中 i18n 映射：返回翻译文案（宿主 errors 命名空间优先，见函数内注释）
 * - 其余（无 reason 或无对应翻译）：返回通用兜底文案
 */
export function getErrorMsg(error: unknown) {
  const i18nPrefix = 'request.';

  // 网络错误
  const errStr = String(error ?? '');
  if (errStr.includes('Network Error')) {
    return i18n.t(i18nPrefix + 'error.networkError', { ns: 'common' });
  }

  // 超时
  if (
    error &&
    typeof error === 'object' &&
    'message' in error &&
    String(error.message).includes('timeout')
  ) {
    return i18n.t(i18nPrefix + 'error.timeout', { ns: 'common' });
  }

  // 获取后端返回数据
  const resData =
    error &&
    typeof error === 'object' &&
    'response' in error &&
    error.response &&
    typeof error.response === 'object' &&
    'data' in error.response
      ? (error.response.data as HttpResponse)
      : undefined;

  // 仅基于 reason 查询 i18n；不再回退到后端 message
  if (resData) {
    const { reason } = resData;
    if (reason) {
      // 登录面的凭据/验证码 reason 由宿主 login 命名空间承接（issue #1）：
      // 凭据三族（密码/用户名/租户）统一口径，验证码各自成键。
      // 仅登录请求生效（isLoginRequest）；后端在登录口已把 USER_NOT_FOUND /
      // 账号冻结归一成 INVALID_PASSWORD（防用户名枚举），这里映射 USER_NOT_FOUND
      // 只是兜着归一之外的直返路径。
      if (isLoginRequest(error)) {
        const loginReasonKeys: Record<string, string> = {
          INVALID_PASSWORD: 'credentialMismatch',
          USER_NOT_FOUND: 'credentialMismatch',
          INVALID_TENANT: 'credentialMismatch',
          CAPTCHA_INVALID: 'captchaInvalid',
          CAPTCHA_REQUIRED: 'captchaRequiredReason',
        };
        const loginKey = loginReasonKeys[reason];
        if (loginKey) {
          return i18n.t(loginKey, { ns: 'login' });
        }
      }
      // reason → 文案的权威表在宿主 errors 命名空间（全量覆盖 proto 的错误枚举，
      // 与 ele/vben 的表逐条一致，由 scripts/check-error-reasons.mjs 对照 proto
      // 校验、--write 补齐）；包内 common 表只作兜底，不随 proto 更新。
      const reasonKey = `reason.${reason}`;
      // 使用 i18n.exists() 时需要指定命名空间
      if (i18n.exists(reasonKey, { ns: 'errors' })) {
        return withBusinessDetail(i18n.t(reasonKey, { ns: 'errors' }), resData, reason);
      }
      const key = i18nPrefix + reasonKey;
      if (i18n.exists(key, { ns: 'common' })) {
        return withBusinessDetail(i18n.t(key, { ns: 'common' }), resData, reason);
      }
      // reason 未入表：4xx 业务详情直接外显（issue #31）
      const detail = businessDetail(resData, reason);
      if (detail) return detail;
    }
  }

  // 兜底
  return i18n.t(i18nPrefix + 'error.unknownError', { ns: 'common' });
}
