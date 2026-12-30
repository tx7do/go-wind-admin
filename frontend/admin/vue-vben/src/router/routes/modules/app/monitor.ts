import type { RouteRecordRaw } from 'vue-router';

import { BasicLayout } from '#/layouts';
import { $t } from '#/locales';

const monitor: RouteRecordRaw[] = [
  {
    path: '/monitor',
    name: 'MonitorManagement',
    component: BasicLayout,
    redirect: '/monitor/online-sessions',
    meta: {
      order: 110,
      icon: 'lucide:activity',
      title: $t('menu.monitor.moduleName'),
      keepAlive: true,
      authority: ['sys:platform_admin'],
    },
    children: [
      {
        path: 'online-sessions',
        name: 'OnlineSessionManagement',
        meta: {
          order: 1,
          icon: 'lucide:monitor',
          title: $t('menu.system.onlineSessions'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/system/online_session/index.vue'),
      },

      {
        path: 'server-monitor',
        name: 'ServerMonitor',
        meta: {
          order: 2,
          icon: 'lucide:server',
          title: $t('menu.system.serverMonitor'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/system/server_monitor/index.vue'),
      },

      {
        path: 'monitor-alerts',
        name: 'MonitorAlertRule',
        meta: {
          order: 3,
          icon: 'lucide:bell-plus',
          title: $t('menu.system.monitorAlerts'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/system/monitor_alert/index.vue'),
      },

      {
        path: 'redis-cache-monitor',
        name: 'RedisCacheMonitor',
        meta: {
          order: 4,
          icon: 'lucide:database',
          title: $t('menu.log.redisCacheMonitor'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/log/redis_cache_monitor/index.vue'),
      },

      {
        path: 'backup-archives',
        name: 'BackupArchiveManagement',
        meta: {
          order: 5,
          icon: 'lucide:database-backup',
          title: $t('menu.monitor.backupArchives'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/system/backup_archive/index.vue'),
      },
    ],
  },
];

export default monitor;
