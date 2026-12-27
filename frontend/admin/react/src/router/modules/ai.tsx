import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * AI 路由配置：对话助手 + 模型提供商管理
 * 子项按 order 升序排列（与 vue-vben/vue-element 保持一致，避免仅按声明序渲染时漂移）
 */
export const aiRoutes: AppRouteObject[] = [
  {
    name: 'ai',
    path: 'ai',
    meta: {
      title: 'routes:ai',
      icon: 'lucide:sparkles',
      order: 40,
      keepAlive: true,
    },
    children: [
      {
        name: 'ai-chat',
        path: 'chat',
        element: createLazyRoute(() => import('@/pages/app/ai/chat')),
        meta: {
          title: 'routes:ai',
          icon: 'lucide:message-circle',
          order: 1,
        },
      },
      {
        name: 'ai-query',
        path: 'query',
        element: createLazyRoute(() => import('@/pages/app/ai/query')),
        meta: {
          title: 'routes:ai-query',
          icon: 'lucide:search-code',
          order: 2,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'ai-agents',
        path: 'agents',
        element: createLazyRoute(() => import('@/pages/app/ai/agent')),
        meta: {
          title: 'routes:ai-agents',
          icon: 'lucide:bot',
          order: 3,
        },
      },
      {
        name: 'ai-knowledge',
        path: 'knowledge',
        element: createLazyRoute(() => import('@/pages/app/ai/knowledge')),
        meta: {
          title: 'routes:ai-knowledge',
          icon: 'lucide:book-open',
          order: 4,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'ai-usage',
        path: 'usage',
        element: createLazyRoute(() => import('@/pages/app/ai/usage')),
        meta: {
          title: 'routes:ai-usage',
          icon: 'lucide:bar-chart-3',
          order: 5,
        },
      },
      {
        name: 'ai-providers',
        path: 'providers',
        element: createLazyRoute(() => import('@/pages/app/ai/provider')),
        meta: {
          title: 'routes:ai-providers',
          icon: 'lucide:cpu',
          order: 6,
          authority: ['sys:platform_admin'],
        },
      },
    ],
  },
];
export default aiRoutes;
