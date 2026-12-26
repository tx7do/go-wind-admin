import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * 工作流：审批中心（go-wind-flow 引擎集成）。order=3 紧跟 BI 之后。
 * 页面不在后端种子菜单里，与 BI 同口径靠前端路由自带 meta 出菜单项。
 */
export const workflowRoutes: AppRouteObject[] = [
  {
    name: 'workflow',
    path: 'workflow',
    meta: {
      title: 'routes:workflow',
      icon: 'lucide:git-branch',
      order: 3,
      authority: ['sys:platform_admin', 'sys:tenant_manager'],
    },
    children: [
      {
        name: 'workflow-approval-center',
        path: 'approval-center', // /workflow/approval-center
        element: createLazyRoute(() => import('@/pages/app/workflow/approval-center')),
        meta: {
          title: 'routes:workflow-approval-center',
          icon: 'lucide:check-check',
          order: 1,
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
      {
        name: 'workflow-leave-demo',
        path: 'leave-demo', // /workflow/leave-demo
        element: createLazyRoute(() => import('@/pages/app/workflow/leave-demo')),
        meta: {
          title: 'routes:workflow-leave-demo',
          icon: 'lucide:plane',
          order: 2,
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
    ],
  },
];

export default workflowRoutes;
