import { createApp, watchEffect } from 'vue';

import { registerAccessDirective } from '@vben/access';
import { preferences } from '@vben/preferences';
import { initStores, useAccessStore } from '@vben/stores';
import '@vben/styles';
import '@vben/styles/antd';

import lucide from '@iconify/json/json/lucide.json';
import { addCollection } from '@iconify/vue';
import { useTitle } from '@vueuse/core';

import { $t, $te, setupI18n } from '#/locales';
import { setupVueQuery } from '#/plugins/vue-query';
import { type HttpResponse, RequestClient } from '@go-wind/admin-core';

import { initComponentAdapter } from './adapter/component';
import App from './app.vue';
import { registerGlobComp } from './registerGlobComp';
import { router } from './router';
import { useAuthStore } from './stores';

// 菜单 meta.icon 统一使用 lucide:* 图标。@iconify/vue 默认从 api.iconify.design 在线加载，
// 网络不可达时（内网/国内环境常见）未被浏览器缓存的图标会渲染失败——新加的菜单尤其容易中招。
// 这里在启动时离线注册完整 lucide 集合，保证菜单图标不依赖外网（menu-drawer 的图标选择器同理复用）。
addCollection(lucide);

async function bootstrap(namespace: string) {
  // 初始化组件适配器
  await initComponentAdapter();

  const app = createApp(App);

  // 注册全局组件
  registerGlobComp(app);

  // 初始化 Vue Query
  setupVueQuery(app);

  // 国际化 i18n 配置
  await setupI18n(app);

  // 配置 pinia-store
  await initStores(app, { namespace });

  // 全局错误观测：渲染函数/守卫抛出的异常若无人接管会静默吞掉，表现为
  // 视图塌空且零控制台输出。强制落到 console，保证任何异常有迹可循。
  app.config.errorHandler = (err, instance, info) => {
    console.error(
      '[AppErrorHandler]',
      info,
      err,
      (instance as any)?.$options?.name || (instance as any)?.$options?.__name,
    );
  };
  window.addEventListener('unhandledrejection', (event) => {
    console.error('[GlobalError] unhandled rejection:', event.reason);
  });

  // 注入 RequestClient 回调（业务层 → 基础设施层）
  // 必须在 initStores 之后，因为 getToken 依赖 accessStore
  const accessStore = useAccessStore();
  const authStore = useAuthStore();
  RequestClient.init(import.meta.env.VITE_GLOB_API_URL, {
    getToken: () => accessStore.accessToken,
    refreshToken: () => authStore.refreshToken(),
    onReAuthenticate: () => authStore.reauthenticate(),
    onError: (msg) => console.error('[RequestClient]', msg),
    getErrorMsg,
  });

  // 安装权限指令
  registerAccessDirective(app);

  // 页面刷新后的会话恢复：
  // access token 仅存内存，刷新页面后丢失。refresh token 现以 HttpOnly Cookie 传输，
  // 刷新后仍在。若检测到有效的 refresh_exp cookie，静默调 /refresh-token 换回新 access token，
  // 使用户无感知地恢复会话，无需重新登录。
  // 必须在 app.use(router) 之前完成——router 安装即触发首次导航，守卫此刻就要读
  // accessToken；若恢复晚于守卫执行，守卫看到 null token 会先把用户踢去登录页，
  // 恢复成功也为时已晚。
  if (accessStore.accessToken) {
    // 内存中仍有 access token（如 SPA 内导航），仅需恢复定时器
    authStore.startRefreshTimer();
  } else {
    // 内存无 access token（页面刷新），尝试静默恢复
    const refreshExpireAt = getRefreshExpireAt();
    const now = Date.now();
    if (refreshExpireAt && refreshExpireAt > now) {
      try {
        // refresh token cookie 由浏览器自动携带，无需前端传参
        const newToken = await authStore.refreshToken();
        if (newToken) {
          // getUserPermissionCodes 内部会 fetchUserInfo + fetchAccessCodes，
          // 并启动定时器 + 连接 SSE。返回权限码供路由守卫使用。
          await authStore.getUserPermissionCodes();
        }
      } catch (e) {
        // 必须带出真实错误：固定话术会把 refresh 端点 500/网络错等真因
        // 掩盖成"cookie 无效"（vue-element 同位置的四层回归排查教训）
        console.warn('[Bootstrap] 静默恢复失败（refresh cookie 可能无效或过期）:', e);
      }
    }
  }

  // 配置路由及路由守卫（首个导航从这里开始，此刻 token 已就绪）
  app.use(router);

  // 动态更新标题
  watchEffect(() => {
    if (preferences.app.dynamicTitle) {
      const routeTitle = router.currentRoute.value.meta?.title;
      const pageTitle =
        (routeTitle ? `${$t(routeTitle)} - ` : '') + preferences.app.name;
      useTitle(pageTitle);
    }
  });

  app.mount('#app');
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
  const raw = parts.length >= 2 ? parts[1] : undefined;
  if (raw === undefined) return null;
  const val = parseInt(raw, 10);
  if (!Number.isFinite(val) || val <= 0) return null;
  return val * 1000;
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
 * - reason 命中 i18n 映射：返回翻译文案
 * - 其余（无 reason 或无对应翻译）：返回通用兜底文案
 */
function getErrorMsg(error: unknown) {
  const i18nPrefix = 'ui.request.';

  // 网络错误
  const errStr = String(error ?? '');
  if (errStr.includes('Network Error')) {
    return $t(i18nPrefix + 'error.networkError');
  }

  // 超时
  if (
    error &&
    typeof error === 'object' &&
    'message' in error &&
    String(error.message).includes('timeout')
  ) {
    return $t(i18nPrefix + 'error.timeout');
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

  // 基于 reason 查询 i18n；后端 message 作为 4xx 业务详情补充（issue #31）
  if (resData) {
    const { reason } = resData;
    if (reason) {
      const key = i18nPrefix + `reason.${reason}`;
      if ($te(key)) {
        return withBusinessDetail($t(key), resData, reason);
      }
      // reason 未入表：4xx 业务详情直接外显
      const detail = businessDetail(resData, reason);
      if (detail) return detail;
    }
  }

  // 兜底
  return $t(i18nPrefix + 'error.unknownError');
}

export { bootstrap };
