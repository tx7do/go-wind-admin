import type { RouteRecordRaw } from "vue-router";
import { Layout } from "@/layouts";

const monitor: RouteRecordRaw[] = [
  {
    path: "/monitor",
    name: "MonitorManagement",
    component: Layout,
    redirect: "/monitor/online-sessions",
    meta: {
      order: 110,
      icon: "lucide:activity",
      title: "routes.monitor.moduleName",
      keepAlive: true,
      authority: ["sys:platform_admin"],
    },
    children: [
      {
        path: "online-sessions",
        name: "OnlineSessionManagement",
        meta: {
          order: 1,
          icon: "lucide:monitor",
          title: "routes.system.onlineSessions",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/system/online_session/index.vue"),
      },

      {
        path: "server-monitor",
        name: "ServerMonitor",
        meta: {
          order: 2,
          icon: "lucide:server",
          title: "routes.system.serverMonitor",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/system/server_monitor/index.vue"),
      },

      {
        path: "monitor-alerts",
        name: "MonitorAlertRule",
        meta: {
          order: 3,
          icon: "lucide:bell-plus",
          title: "routes.system.monitorAlerts",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/system/monitor_alert/index.vue"),
      },

      {
        path: "redis-cache-monitor",
        name: "RedisCacheMonitor",
        meta: {
          order: 4,
          icon: "lucide:database",
          title: "routes.log.redisCacheMonitor",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/log/redis_cache_monitor/index.vue"),
      },

      {
        path: "backup-archives",
        name: "BackupArchiveManagement",
        meta: {
          order: 5,
          icon: "lucide:database-backup",
          title: "routes.monitor.backupArchives",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/system/backup_archive/index.vue"),
      },
    ],
  },
];

export default monitor;
