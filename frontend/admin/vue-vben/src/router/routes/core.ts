import type { RouteRecordRaw } from 'vue-router';

import { DEFAULT_HOME_PATH, LOGIN_PATH } from '@vben/constants';

import { AuthPageLayout } from '#/layouts';
import { $t } from '#/locales';
import Login from '#/views/_core/authentication/login.vue';

/** 全局404页面 */
const fallbackNotFoundRoute: RouteRecordRaw = {
  component: () => import('#/views/_core/fallback/not-found.vue'),
  meta: {
    hideInBreadcrumb: true,
    hideInMenu: true,
    hideInTab: true,
    title: '404',
  },
  name: 'FallbackNotFound',
  path: '/:path(.*)*',
};

/** 全局网络异常页 */
const fallbackOfflineRoute: RouteRecordRaw = {
  component: () => import('#/views/_core/fallback/offline.vue'),
  meta: {
    hideInBreadcrumb: true,
    hideInMenu: true,
    hideInTab: true,
    title: 'offline',
  },
  name: 'FallbackOffline',
  path: '/offline',
};

/** 全局 500 页（对齐 react 基准的错误页族；401 不设专页——vben 的未授权
    语义由 forbidden(403) 承担，包内 Fallback 亦无 401 形态，同上游惯例） */
const fallbackServerErrorRoute: RouteRecordRaw = {
  component: () => import('#/views/_core/fallback/server-error.vue'),
  meta: {
    hideInBreadcrumb: true,
    hideInMenu: true,
    hideInTab: true,
    title: '500',
  },
  name: 'FallbackServerError',
  path: '/500',
};

/** coming-soon 占位页 */
const fallbackComingSoonRoute: RouteRecordRaw = {
  component: () => import('#/views/_core/fallback/coming-soon.vue'),
  meta: {
    hideInBreadcrumb: true,
    hideInMenu: true,
    hideInTab: true,
    title: 'coming-soon',
  },
  name: 'FallbackComingSoon',
  path: '/coming-soon',
};

/** 基本路由，这些路由是必须存在的 */
const coreRoutes: RouteRecordRaw[] = [
  {
    meta: {
      title: 'Root',
    },
    name: 'Root',
    path: '/',
    redirect: DEFAULT_HOME_PATH,
  },
  {
    component: AuthPageLayout,
    meta: {
      hideInTab: true,
      title: 'Authentication',
    },
    name: 'Authentication',
    path: '/auth',
    redirect: LOGIN_PATH,
    children: [
      {
        name: 'Login',
        path: 'login',
        component: Login,
        meta: {
          title: $t('page.auth.login'),
        },
      },
      {
        name: 'SsoCallback',
        path: 'sso/callback',
        component: () =>
          import('#/views/_core/authentication/sso-callback.vue'),
        meta: {
          title: $t('page.sso.title'),
          hideInMenu: true,
          hideInTab: true,
        },
      },
      {
        name: 'MfaChallenge',
        path: 'mfa-challenge',
        component: () =>
          import('#/views/_core/authentication/mfa-challenge.vue'),
        meta: {
          title: $t('page.auth.mfaChallenge'),
          hideInMenu: true,
          hideInTab: true,
        },
      },
      {
        name: 'ForgetPassword',
        path: 'forgot-password',
        component: () =>
          import('#/views/_core/authentication/forget-password.vue'),
        meta: {
          title: $t('page.auth.forgetPassword'),
          hideInMenu: true,
          hideInTab: true,
        },
      },
    ],
  },
  fallbackOfflineRoute,
  fallbackServerErrorRoute,
  fallbackComingSoonRoute,
];

export { coreRoutes, fallbackNotFoundRoute };
