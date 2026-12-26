import { Navigate } from 'react-router-dom';

import { type AppRouteObject } from '@go-wind/admin-react';
import { AuthGuard } from '@/router/guards';
import MainLayout from '@/layouts/MainLayout';

/**
 * 静态基础路由配置
 * 用函数组件延迟读取 MainLayout：MainLayout -> @/router -> static.tsx 存在循环依赖，
 * 模块顶层直接执行 <MainLayout /> 会在热更新或特定加载顺序下触发 TDZ。
 */
const ProtectedMainLayout = () => (
  <AuthGuard>
    <MainLayout />
  </AuthGuard>
);

export const staticRoutes: AppRouteObject[] = [
  // 主布局容器（所有需要登录的页面都在这里）
  // 直接使用 '/' 作为路径，业务路由会作为其子路由
  {
    path: '/',
    element: <ProtectedMainLayout />,
    meta: {
      hideInMenu: true,
      hideInTab: true,
    },
    children: [
      // 根路径重定向到分析页（登录落地页，与 ele/vben 的 DEFAULT_HOME_PATH=/analytics 对齐）
      {
        path: '/',
        index: true,
        element: <Navigate to="/dashboard/analytics" replace />,
        meta: { title: 'routes:home', hideInMenu: true, hideInTab: true },
      },
    ],
  },
];
