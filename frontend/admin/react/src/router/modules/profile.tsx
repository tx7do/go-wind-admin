import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * 个人资料（个人页面）路由：每个登录用户都能进，不挂 authority。
 *
 * 不放在 /opm 下——那是管理菜单（仅 PA/TM），路由过滤按整棵子树生效，父级受限会
 * 连带挡掉普通用户自己的资料页。URL 与 ele/vben 及菜单种子统一为 /profile。
 */
export const profileRoutes: AppRouteObject[] = [
  {
    name: 'user-profile',
    path: 'profile', // 相对路径，最终为 /profile
    element: createLazyRoute(() => import('@/pages/app/opm/user/profile')),
    meta: {
      title: 'routes:user-profile',
      icon: 'lucide:user-pen', // Iconify 格式
      hideInMenu: true, // 左侧菜单不可见，由顶部栏下拉菜单触发
      hideInTab: false,
    },
  },
];

export default profileRoutes;
