import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * 内部消息管理路由配置
 * 包括消息列表、消息分类管理等页面
 */
export const internalMessageRoutes: AppRouteObject[] = [
  {
    name: 'internal-message',
    path: 'internal-message', // 相对路径，会自动拼接到父路由 '/'
    meta: {
      title: 'routes:internal-message',
      icon: 'lucide:mail', // Iconify 格式
      order: 2003,
      keepAlive: true, // 保持组件状态
      authority: ['sys:platform_admin', 'sys:tenant_manager'],
    },
    children: [
      {
        name: 'internal-message-list',
        path: 'messages', // 相对路径，最终为 /internal-message/messages
        element: createLazyRoute(() => import('@/pages/app/internal-message/message')),
        meta: {
          title: 'routes:internal-message-list',
          icon: 'lucide:message-circle-more', // Iconify 格式
          order: 1,
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
      {
        name: 'internal-message-create',
        path: 'messages/create',
        element: createLazyRoute(() => import('@/pages/app/internal-message/message/editor')),
        meta: {
          title: 'routes:internal-message-create',
          hideInMenu: true,
          hideInTab: false,
          activeMenu: '/internal-message/messages',
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
      {
        name: 'internal-message-edit',
        path: 'messages/edit/:id',
        element: createLazyRoute(() => import('@/pages/app/internal-message/message/editor')),
        meta: {
          title: 'routes:internal-message-edit',
          hideInMenu: true,
          hideInTab: false,
          activeMenu: '/internal-message/messages',
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
      {
        name: 'internal-message-categories',
        path: 'categories', // 相对路径，最终为 /internal-message/categories
        element: createLazyRoute(() => import('@/pages/app/internal-message/category')),
        meta: {
          title: 'routes:internal-message-categories',
          icon: 'lucide:calendar-check', // Iconify 格式
          order: 2,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'inbox',
        path: 'inbox', // 相对路径，最终为 /internal-message/inbox
        element: createLazyRoute(() => import('@/pages/app/internal-message/inbox')),
        meta: {
          title: 'routes:inbox',
          hideInMenu: true, // 左侧菜单不可见，由顶部栏通知按钮触发
          hideInTab: false,
        },
      },
    ],
  },
];

export default internalMessageRoutes;
