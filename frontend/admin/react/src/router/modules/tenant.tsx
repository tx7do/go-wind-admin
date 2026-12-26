import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * 租户管理路由配置
 * 包括租户成员管理等页面
 */
export const tenantRoutes: AppRouteObject[] = [
  {
    name: 'tenant',
    path: 'tenant', // 相对路径，会自动拼接到父路由 '/'
    meta: {
      title: 'routes:tenant',
      icon: 'lucide:building-2', // Iconify 格式
      order: 2000,
      authority: ['sys:platform_admin'],
    },
    children: [
      {
        name: 'tenant-members',
        path: 'members', // 相对路径，最终为 /tenant/members
        element: createLazyRoute(() => import('@/pages/app/tenant/tenant')),
        meta: {
          title: 'routes:tenant-members',
          icon: 'lucide:users', // Iconify 格式
          order: 1,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'tenant-plans',
        path: 'plans', // 相对路径，最终为 /tenant/plans
        element: createLazyRoute(() => import('@/pages/app/tenant/plan')),
        meta: {
          title: 'routes:tenant-plans',
          icon: 'lucide:package', // Iconify 格式
          order: 2,
          authority: ['sys:platform_admin'],
        },
      },
    ],
  },
];

export default tenantRoutes;
