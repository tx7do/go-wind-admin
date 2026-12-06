import type { RouteRecordRaw } from "vue-router";

import { Layout } from "@/layouts";

/**
 * 通知域路由：渠道配置、路由规则（事件 → 渠道）、投递台账。
 * 站内信只是本域的一个 INTERNAL 渠道，故这三页与 /internal-message 平级而非挂在其下。
 */
const notification: RouteRecordRaw[] = [
  {
    path: "/notification",
    name: "NotificationManagement",
    redirect: "/notification/channels",
    component: Layout,
    meta: {
      order: 2006,
      icon: "lucide:bell-ring",
      title: "routes.notification.moduleName",
      keepAlive: true,
      // 目录双角色（渠道租户化后租户管理员也要进通知域），子页各自 authority 把关
      authority: ["sys:platform_admin", "sys:tenant_manager"],
    },
    children: [
      {
        path: "channels",
        name: "NotificationChannelManagement",
        meta: {
          order: 1,
          icon: "lucide:mail",
          title: "routes.notification.channels",
          // 渠道租户化：租户管理员自配 WEBHOOK/EXT 渠道，双角色（各自只见自己的行）
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
        component: () => import("@/pages/app/notification/channel/index.vue"),
      },

      {
        // 路由规则（事件 → 渠道 + 同步/异步）：投递时的唯一真相，删一行即停一条路由
        path: "rules",
        name: "NotificationRuleManagement",
        meta: {
          order: 2,
          icon: "lucide:git-branch",
          title: "routes.notification.rules",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/notification/rule/index.vue"),
      },

      {
        // 投递台账：每次投递一行，是规则 + 渠道配置跑出来的结果，故排在两者之后
        path: "deliveries",
        name: "NotificationDeliveryManagement",
        meta: {
          order: 3,
          icon: "lucide:send",
          title: "routes.notification.deliveries",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/notification/delivery/index.vue"),
      },

      {
        // 通知模板：可复用的标题/正文占位模板，发送方以 template_code 引用
        path: "templates",
        name: "NotificationTemplateManagement",
        meta: {
          order: 4,
          icon: "lucide:layout-template",
          title: "routes.notification.templates",
          authority: ["sys:platform_admin"],
        },
        component: () => import("@/pages/app/notification/template/index.vue"),
      },

      {
        // 通知订阅：租户级自服数据（事件 → 补充收件名单），租户管理员也可见，
        // 与渠道/规则的平台专属口径不同——不设 authority
        path: "subscriptions",
        name: "NotificationSubscriptionManagement",
        meta: {
          order: 5,
          icon: "lucide:bell-plus",
          title: "routes.notification.subscriptions",
        },
        component: () => import("@/pages/app/notification/subscription/index.vue"),
      },
    ],
  },
];

export default notification;
