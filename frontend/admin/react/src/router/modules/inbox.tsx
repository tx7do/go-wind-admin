import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * 收件箱（个人页面）路由：每个登录用户都能进，不挂 authority。
 *
 * 不放在 /internal-message 下——那是管理菜单（仅 PA/TM），路由过滤按整棵子树生效，
 * 父级受限会连带挡掉普通用户自己的收件箱。URL 与 ele/vben 及菜单种子统一为 /inbox。
 */
export const inboxRoutes: AppRouteObject[] = [
  {
    name: 'inbox',
    path: 'inbox', // 相对路径，最终为 /inbox
    element: createLazyRoute(() => import('@/pages/app/internal-message/inbox')),
    meta: {
      title: 'routes:inbox',
      icon: 'lucide:message-circle-more', // Iconify 格式
      hideInMenu: true, // 左侧菜单不可见，由顶部栏通知按钮触发
      hideInTab: false,
    },
  },
];

export default inboxRoutes;
