import type { Router } from 'vue-router';

import { DEFAULT_HOME_PATH, LOGIN_PATH } from '@vben/constants';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';
import { startProgress, stopProgress } from '@vben/utils';

import { accessRoutes, coreRouteNames } from '#/router/routes';
import { useAuthStore, useDictStore } from '#/stores';

import { generateAccess } from './access';

/**
 * P2 修复：redirect 同源校验（对齐 react 端 GuestGuard 口径）。
 * redirect 直接来自 URL query，未校验时攻击者可构造 ?redirect=//evil.com
 * 诱导登录后跳转外站（开放重定向）。必须是站内相对路径（以 / 开头且不以
 * // 开头），否则回退默认首页。
 */
function safeRedirectPath(raw: string | undefined | null, fallback: string): string {
  let decoded = '';
  try {
    decoded = raw ? decodeURIComponent(raw) : '';
  } catch {
    // 非法 percent-encoding 按空路径回退默认首页
    decoded = '';
  }
  return decoded.startsWith('/') && !decoded.startsWith('//') ? decoded : fallback;
}

/**
 * 通用守卫配置
 * @param router
 */
function setupCommonGuard(router: Router) {
  // 记录已经加载的页面
  const loadedPaths = new Set<string>();

  router.beforeEach((to) => {
    to.meta.loaded = loadedPaths.has(to.path);

    // 页面加载进度条
    if (!to.meta.loaded && preferences.transition.progress) {
      startProgress();
    }
    return true;
  });

  router.afterEach((to) => {
    // 记录页面是否加载,如果已经加载，后续的页面切换动画等效果不在重复执行

    loadedPaths.add(to.path);

    // 关闭页面加载进度条
    if (preferences.transition.progress) {
      stopProgress();
    }
  });
}

/**
 * 权限访问守卫配置
 * @param router
 */
function setupAccessGuard(router: Router) {
  router.beforeEach(async (to, from) => {
    const accessStore = useAccessStore();
    const userStore = useUserStore();
    const authStore = useAuthStore();
    const dictStore = useDictStore();

    // MFA 待验证态收敛：mfaOperationId 非空表示密码已通过但需二次验证。
    // 此时用户无有效 token，唯一允许的目标是 MfaChallenge；其余一律强制跳过去。
    if (accessStore.mfaOperationId && to.name !== 'MfaChallenge') {
      return { name: 'MfaChallenge', replace: true } as any;
    }

    // 基本路由，这些路由不需要进入权限拦截
    if (coreRouteNames.includes(to.name as string)) {
      if (to.path === LOGIN_PATH && accessStore.accessToken) {
        return safeRedirectPath(
          to.query?.redirect as string | undefined,
          userStore.userInfo?.homePath || DEFAULT_HOME_PATH,
        );
      }
      return true;
    }

    // accessToken 检查
    if (!accessStore.accessToken) {
      // 明确声明忽略权限访问权限，则可以访问
      if (to.meta.ignoreAccess) {
        return true;
      }

      // 没有访问权限，跳转登录页面
      if (to.fullPath !== LOGIN_PATH) {
        return {
          path: LOGIN_PATH,
          // 如不需要，直接删除 query
          query:
            to.fullPath === DEFAULT_HOME_PATH
              ? {}
              : { redirect: encodeURIComponent(to.fullPath) },
          // 携带当前跳转的页面，登录后重新跳转该页面
          replace: true,
        };
      }
      return to;
    }

    // 是否已经生成过动态路由
    if (accessStore.isAccessChecked) {
      return true;
    }

    // 生成路由表
    // 当前登录用户拥有的角色标识列表

    const userPermissionCodes = await authStore.getUserPermissionCodes();
    if (!userPermissionCodes) {
      return false;
    }

    // 预先加载字典数据，部分页面可能会用到字典数据，如果没有预先加载，可能会导致页面闪烁。
    // 失败不阻断导航：页面退化为未翻译字典码（warn 带出原始错误便于排查）
    try {
      await dictStore.fetchAllDictEntries();
    } catch (error) {
      console.warn('[Guard] 字典预加载失败，页面将以未翻译字典码降级渲染:', error);
    }

    // 生成菜单和路由
    const { accessibleMenus, accessibleRoutes } = await generateAccess({
      roles: userPermissionCodes,
      router,
      // 则会在菜单中显示，但是访问会被重定向到403
      routes: accessRoutes,
    });

    // 保存菜单信息和路由信息
    accessStore.setAccessMenus(accessibleMenus);
    accessStore.setAccessRoutes(accessibleRoutes);
    accessStore.setIsAccessChecked(true);

    const redirectPath = (from.query.redirect ??
      (to.path === DEFAULT_HOME_PATH
        ? userStore.userInfo?.homePath || DEFAULT_HOME_PATH
        : to.fullPath)) as string;

    return {
      ...router.resolve(safeRedirectPath(redirectPath, DEFAULT_HOME_PATH)),
      replace: true,
    };
  });
}

/**
 * 项目守卫配置
 * @param router
 */
function createRouterGuard(router: Router) {
  /** 通用 */
  setupCommonGuard(router);
  /** 权限访问 */
  setupAccessGuard(router);
}

export { createRouterGuard };
