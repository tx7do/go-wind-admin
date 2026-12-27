import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * 日志审计管理路由配置
 * 包括登录日志、操作日志、API日志、数据日志、权限日志、策略评估日志
 * 注：Redis 缓存监控已拆出至运维监控 (/monitor)
 */
export const logRoutes: AppRouteObject[] = [
  {
    name: 'log',
    path: 'log', // 相对路径，会自动拼接到父路由 '/'
    meta: {
      title: 'routes:log',
      icon: 'lucide:scroll-text', // Iconify 格式
      order: 120,
      keepAlive: true, // 保持组件状态
      authority: ['sys:platform_admin'],
    },
    children: [
      {
        name: 'login-audit-log',
        path: 'login-audit-logs', // 相对路径，最终为 /log/login-audit-logs
        element: createLazyRoute(() => import('@/pages/app/log/login-audit-log')),
        meta: {
          title: 'routes:login-audit-log',
          icon: 'lucide:user-lock',
          order: 1,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'operation-audit-log',
        path: 'operation-audit-logs', // 相对路径，最终为 /log/operation-audit-logs
        element: createLazyRoute(() => import('@/pages/app/log/operation-audit-log')),
        meta: {
          title: 'routes:operation-audit-log',
          icon: 'lucide:file-pen-line', // Iconify 格式
          order: 2,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'api-audit-log',
        path: 'api-audit-logs', // 相对路径，最终为 /log/api-audit-logs
        element: createLazyRoute(() => import('@/pages/app/log/api-audit-log')),
        meta: {
          title: 'routes:api-audit-log',
          icon: 'lucide:file-clock',
          order: 3,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'data-access-audit-log',
        path: 'data-access-audit-logs', // 相对路径，最终为 /log/data-access-audit-logs
        element: createLazyRoute(() => import('@/pages/app/log/data-access-audit-log')),
        meta: {
          title: 'routes:data-access-audit-log',
          icon: 'lucide:database-zap',
          order: 4,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'permission-audit-log',
        path: 'permission-audit-logs', // 相对路径，最终为 /log/permission-audit-logs
        element: createLazyRoute(() => import('@/pages/app/log/permission-audit-log')),
        meta: {
          title: 'routes:permission-audit-log',
          icon: 'lucide:shield-alert',
          order: 5,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'policy-evaluation-log',
        path: 'policy-evaluation-logs', // 相对路径，最终为 /log/policy-evaluation-logs
        element: createLazyRoute(() => import('@/pages/app/log/policy-evaluation-log')),
        meta: {
          title: 'routes:policy-evaluation-log',
          icon: 'lucide:gavel',
          order: 6,
          authority: ['sys:platform_admin'],
        },
      },
    ],
  },
];

export default logRoutes;
