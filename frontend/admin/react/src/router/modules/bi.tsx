import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * BI 分析：仪表盘（渲染态）。order=2 紧跟概览之后，与 ele/vben 两端同序。
 * BI 页面刻意不进后端种子菜单：Module 枚举（identity Module）没有 BI 档，进了种子就是
 * 归不进套餐白名单的菜单（后端 TestDefaultMenusModuleBackfillInvariant 会拦）；补档要动
 * proto/ent 枚举/接口模块映射，属需产品确认的契约变更。前端路由模式下菜单由这里的 meta 出。
 */
export const biRoutes: AppRouteObject[] = [
  {
    name: 'bi',
    path: 'bi',
    meta: {
      title: 'routes:bi',
      icon: 'lucide:bar-chart-3',
      order: 2,
      authority: ['sys:platform_admin', 'sys:tenant_manager'],
    },
    children: [
      {
        name: 'bi-dashboard',
        path: 'dashboard', // /bi/dashboard
        element: createLazyRoute(() => import('@/pages/app/bi-dashboard')),
        meta: {
          title: 'routes:bi-dashboard',
          icon: 'lucide:bar-chart-big',
          order: 1,
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
      {
        name: 'bi-designer',
        path: 'designer', // /bi/designer
        element: createLazyRoute(() => import('@/pages/app/bi-designer')),
        meta: {
          title: 'routes:bi-designer',
          icon: 'lucide:pencil-ruler',
          order: 2,
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
      {
        name: 'bi-manage',
        path: 'manage', // /bi/manage
        element: createLazyRoute(() => import('@/pages/app/bi-dashboard/manage')),
        meta: {
          title: 'routes:bi-manage',
          icon: 'lucide:layout-dashboard',
          order: 3,
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
    ],
  },
];

export default biRoutes;
