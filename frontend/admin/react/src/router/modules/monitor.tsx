import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * 运维监控路由配置
 * 从原系统管理与日志审计中拆出：在线用户、服务监控、监控告警、Redis 缓存监控
 */
export const monitorRoutes: AppRouteObject[] = [
  {
    name: 'monitor',
    path: 'monitor',
    meta: {
      title: 'routes:monitor',
      icon: 'lucide:activity',
      order: 110,
      keepAlive: true,
      authority: ['sys:platform_admin'],
    },
    children: [
      {
        name: 'online-sessions',
        path: 'online-sessions', // /monitor/online-sessions
        element: createLazyRoute(() => import('@/pages/app/system/online-session')),
        meta: {
          title: 'routes:online-sessions',
          icon: 'lucide:monitor',
          order: 1,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'server-monitor',
        path: 'server-monitor', // /monitor/server-monitor
        element: createLazyRoute(() => import('@/pages/app/system/server-monitor')),
        meta: {
          title: 'routes:server-monitor',
          icon: 'lucide:server',
          order: 2,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'monitor-alerts',
        path: 'monitor-alerts', // /monitor/monitor-alerts
        element: createLazyRoute(() => import('@/pages/app/system/monitor-alert')),
        meta: {
          title: 'routes:monitor-alerts',
          icon: 'lucide:bell-plus',
          order: 3,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'redis-cache-monitor',
        path: 'redis-cache-monitor', // /monitor/redis-cache-monitor
        element: createLazyRoute(() => import('@/pages/app/log/redis-cache-monitor')),
        meta: {
          title: 'routes:redis-cache-monitor',
          icon: 'lucide:database',
          order: 4,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'backup-archives',
        path: 'backup-archives', // /monitor/backup-archives
        element: createLazyRoute(() => import('@/pages/app/system/backup-archive')),
        meta: {
          title: 'routes:backupArchives',
          icon: 'lucide:database-backup',
          order: 5,
          authority: ['sys:platform_admin'],
        },
      },
    ],
  },
];

export default monitorRoutes;
