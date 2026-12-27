import type { RouteRecordRaw } from 'vue-router';

import { BasicLayout } from '#/layouts';
import { $t } from '#/locales';

/**
 * 通知域路由：渠道配置、通知模板、路由规则（事件 → 渠道）、投递台账。
 * 站内信只是本域的一个 INTERNAL 渠道，故与 /internal-message 平级而非挂在其下。
 * 组件目录名与后端菜单种子一致（app/notification/channel/index.vue 等），改目录名要同步那边。
 */
const notification: RouteRecordRaw[] = [
  {
    path: '/notification',
    name: 'NotificationManagement',
    redirect: '/notification/channels',
    component: BasicLayout,
    meta: {
      order: 90,
      icon: 'lucide:bell-ring',
      title: $t('menu.notification.moduleName'),
      keepAlive: true,
      // 目录双角色（渠道租户化后租户管理员也要进通知域），子页各自 authority 把关
      authority: ['sys:platform_admin', 'sys:tenant_manager'],
    },
    children: [
      {
        path: 'channels',
        name: 'NotificationChannelManagement',
        meta: {
          order: 1,
          icon: 'lucide:radio',
          title: $t('menu.notification.channels'),
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
        component: () => import('#/views/app/notification/channel/index.vue'),
      },

      {
        // 通知模板：可复用的标题/正文占位模板，发送方以 template_code 引用
        path: 'templates',
        name: 'NotificationTemplateManagement',
        meta: {
          order: 2,
          icon: 'lucide:layout-template',
          title: $t('menu.notification.templates'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/notification/template/index.vue'),
      },

      {
        // 路由规则（事件 → 渠道 + 同步/异步）：投递时的唯一真相，删一行即停一条路由
        path: 'rules',
        name: 'NotificationRuleManagement',
        meta: {
          order: 3,
          icon: 'lucide:git-branch',
          title: $t('menu.notification.rules'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/notification/rule/index.vue'),
      },

      {
        // 投递台账：每次投递一行，是规则 + 渠道配置跑出来的结果，故排在两者之后
        path: 'deliveries',
        name: 'NotificationDeliveryManagement',
        meta: {
          order: 4,
          icon: 'lucide:send',
          title: $t('menu.notification.deliveries'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/notification/delivery/index.vue'),
      },
    ],
  },
];

export default notification;
