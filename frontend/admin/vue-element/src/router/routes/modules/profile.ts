import type { RouteRecordRaw } from "vue-router";

import { Layout } from "@/layouts";

/**
 * 个人资料（个人页面）：每个登录用户都能进，不挂 authority。
 *
 * 不放在 /opm 下——那是管理菜单（仅 PA/TM），路由过滤按整棵子树生效，父级受限会
 * 连带挡掉普通用户自己的资料页。URL 与 react/vben 及菜单种子统一为 /profile。
 * 路由名保持 UserProfile：layouts/components/UserDropdown.vue 按名字跳转。
 */
const profile: RouteRecordRaw[] = [
  {
    path: "/profile",
    name: "Profile",
    component: Layout,
    meta: {
      title: "routes.profile.settings",
      icon: "lucide:user-pen",
      hideInMenu: true,
    },
    children: [
      {
        path: "/profile",
        name: "UserProfile",
        component: () => import("@/pages/app/opm/user/profile/index.vue"),
        meta: {
          title: "routes.profile.settings",
          icon: "lucide:user-pen",
          hideInMenu: true,
        },
      },
    ],
  },
];

export default profile;
