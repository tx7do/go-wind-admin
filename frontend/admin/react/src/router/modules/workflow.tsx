import type { AppRouteObject } from '@go-wind/admin-react';
import { createLazyRoute } from '@go-wind/admin-react';

/**
 * 工作流：审批中心（go-wind-flow 引擎集成）。order=3 紧跟 BI 之后。
 * 后端种子菜单（DefaultMenus 的 /workflow 一棵）与本文件同为 route_authority.go 契约的镜像，
 * 改权限先改契约再跑 scripts/check-route-authority.mjs --write。
 */
export const workflowRoutes: AppRouteObject[] = [
  {
    name: 'workflow',
    path: 'workflow',
    meta: {
      title: 'routes:workflow',
      icon: 'lucide:workflow',
      order: 30,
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
        name: 'workflow-designer',
        path: 'designer', // /workflow/designer?id=<id>
        element: createLazyRoute(() => import('@/components/workflow/designer-page')),
        meta: {
          title: 'workflow:designerTitle',
          icon: 'lucide:pencil-ruler',
          hideInMenu: true,
          activeMenu: '/workflow/approval-center',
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
