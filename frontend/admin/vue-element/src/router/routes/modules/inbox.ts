import type { RouteRecordRaw } from "vue-router";

import { Layout } from "@/layouts";

/**
 * 收件箱（个人页面）：每个登录用户都能进，不挂 authority。
 *
 * 不放在 /internal-message 下——那是管理菜单（仅 PA/TM），路由过滤按整棵子树生效，
 * 父级受限会连带挡掉普通用户自己的收件箱。URL 与 react/vben 及菜单种子统一为 /inbox。
 */
const inbox: RouteRecordRaw[] = [
  {
    path: "/inbox",
    name: "Inbox",
    component: Layout,
    meta: {
      title: "routes.profile.internalMessage",
      icon: "lucide:message-circle-more",
      hideInMenu: true,
    },
    children: [
      {
        path: "/inbox",
        name: "InboxPage",
        component: () => import("@/pages/app/internal_message/inbox/index.vue"),
        meta: {
          title: "routes.profile.internalMessage",
          icon: "lucide:message-circle-more",
          hideInMenu: true,
        },
      },
    ],
  },
];

export default inbox;
