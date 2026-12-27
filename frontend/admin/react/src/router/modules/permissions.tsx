import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * 权限管理路由配置
 * 包括角色管理、菜单管理、API管理、权限点管理等页面
 */
export const permissionRoutes: AppRouteObject[] = [
  {
    name: 'permission',
    path: 'permission', // 相对路径，会自动拼接到父路由 '/'
    meta: {
      title: 'routes:permission',
      icon: 'lucide:shield-check', // Iconify 格式
      order: 70,
      keepAlive: true, // 保持组件状态
      authority: ['sys:platform_admin', 'sys:tenant_manager'],
    },
    children: [
      {
        name: 'roles',
        path: 'roles', // 相对路径，最终为 /permission/roles
        element: createLazyRoute(() => import('@/pages/app/permission/role')),
        meta: {
          title: 'routes:roles',
          icon: 'lucide:shield-user', // Iconify 格式
          order: 1,
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
      {
        name: 'menus',
        path: 'menus', // 相对路径，最终为 /permission/menus
        element: createLazyRoute(() => import('@/pages/app/permission/menu')),
        meta: {
          title: 'routes:menus',
          icon: 'lucide:square-menu', // Iconify 格式
          order: 2,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'apis',
        path: 'apis', // 相对路径，最终为 /permission/apis
        element: createLazyRoute(() => import('@/pages/app/permission/api')),
        meta: {
          title: 'routes:apis',
          icon: 'lucide:route', // Iconify 格式
          order: 3,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'permission-codes',
        path: 'codes', // 相对路径，最终为 /permission/codes
        element: createLazyRoute(() => import('@/pages/app/permission/permission')),
        meta: {
          title: 'routes:permission-codes',
          icon: 'lucide:key', // Iconify 格式
          order: 4,
          authority: ['sys:platform_admin'],
        },
      },
    ],
  },
];

export default permissionRoutes;
