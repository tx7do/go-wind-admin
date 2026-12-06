import type { RouteRecordRaw } from "vue-router";

import { DEFAULT_HOME_PATH, LOGIN_PATH } from "@/constants";

import Login from "@/pages/core/login/index.vue";

/** 全局网络异常页 */
const errorRoute: RouteRecordRaw = {
  component: () => import("@/pages/core/error/offline.vue"),
  meta: {
    hideInBreadcrumb: true,
    hideInMenu: true,
    hideInTab: true,
    title: "offline",
    ignoreAccess: true,
  },
  name: "FallbackOffline",
  path: "/offline",
};

/** 全局 401 页（对齐 react 基准的错误页族：/401 /500 /coming-soon） */
const fallbackUnauthorizedRoute: RouteRecordRaw = {
  component: () => import("@/pages/core/error/401.vue"),
  meta: {
    hideInBreadcrumb: true,
    hideInMenu: true,
    hideInTab: true,
    title: "401",
    ignoreAccess: true,
  },
  name: "FallbackUnauthorized",
  path: "/401",
};

/** 全局 500 页 */
const fallbackServerErrorRoute: RouteRecordRaw = {
  component: () => import("@/pages/core/error/500.vue"),
  meta: {
    hideInBreadcrumb: true,
    hideInMenu: true,
    hideInTab: true,
    title: "500",
    ignoreAccess: true,
  },
  name: "FallbackServerError",
  path: "/500",
};

/** coming-soon 占位页 */
const fallbackComingSoonRoute: RouteRecordRaw = {
  component: () => import("@/pages/core/error/coming-soon.vue"),
  meta: {
    hideInBreadcrumb: true,
    hideInMenu: true,
    hideInTab: true,
    title: "coming-soon",
    ignoreAccess: true,
  },
  name: "FallbackComingSoon",
  path: "/coming-soon",
};

/** 全局404页面 */
const fallbackNotFoundRoute: RouteRecordRaw = {
  component: () => import("@/pages/core/error/404.vue"),
  meta: {
    hideInBreadcrumb: true,
    hideInMenu: true,
    hideInTab: true,
    title: "404",
  },
  name: "FallbackNotFound",
  path: "/:path(.*)*",
};

/** 基本路由，这些路由是必须存在的 */
const coreRoutes: RouteRecordRaw[] = [
  {
    meta: {
      title: "Root",
    },
    name: "Root",
    path: "/",
    redirect: DEFAULT_HOME_PATH,
  },
  {
    // 认证组不带 Layout（无 component 的父级直接把子路由渲染到根出口）：
    // 登录/SSO 回调/MFA 都必须是无侧栏顶栏的独立全屏页——此前挂主后台 Layout，
    // 未认证用户会看到整套已登录壳（对齐 react 的 UserLayout / vben 的认证壳）。
    meta: {
      hideInTab: true,
      title: "Authentication",
    },
    name: "Authentication",
    path: "/auth",
    redirect: LOGIN_PATH,
    children: [
      {
        // 不能也叫 "Login"：与根级 /login（LOGIN_PATH）同名时 vue-router 按名去重
        // 会把先注册的本记录连同路径 /auth/login 一起删掉，/auth/login 变 404（既有 bug，
        // 2026-12-04 实测原代码即如此）。对外守卫/guard 只认 /login，故仅改子路由名。
        name: "AuthLogin",
        path: "login",
        component: Login,
        meta: {
          title: "pages.auth.login",
        },
      },
      {
        name: "SsoCallback",
        path: "sso/callback",
        component: () => import("@/pages/core/login/sso-callback.vue"),
        meta: {
          title: "core.sso.title",
          hideInBreadcrumb: true,
          hideInMenu: true,
          hideInTab: true,
        },
      },
      {
        name: "MfaChallenge",
        path: "mfa-challenge",
        component: () => import("@/pages/core/login/mfa-challenge.vue"),
        meta: {
          title: "pages.auth.mfaChallenge",
          hideInBreadcrumb: true,
          hideInMenu: true,
          hideInTab: true,
        },
      },
      {
        name: "ForgotPassword",
        path: "forgot-password",
        component: () => import("@/pages/core/login/forgot-password.vue"),
        meta: {
          title: "pages.auth.forgotPassword",
          hideInBreadcrumb: true,
          hideInMenu: true,
          hideInTab: true,
        },
      },
    ],
  },
  {
    name: "Login",
    path: LOGIN_PATH,
    component: Login,
    meta: {
      title: "pages.auth.login",
      ignoreAccess: true,
    },
  },
];

export {
  coreRoutes,
  errorRoute,
  fallbackComingSoonRoute,
  fallbackNotFoundRoute,
  fallbackServerErrorRoute,
  fallbackUnauthorizedRoute,
};
