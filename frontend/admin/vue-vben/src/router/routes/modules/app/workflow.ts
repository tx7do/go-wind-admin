import type { RouteRecordRaw } from 'vue-router';

import { BasicLayout } from '#/layouts';
import { $t } from '#/locales';

const routes: RouteRecordRaw[] = [
  {
    name: 'Workflow',
    path: '/workflow',
    component: BasicLayout,
    meta: {
      icon: 'lucide:workflow',
      order: 30,
      title: $t('page.workflow.title'),
      authority: ['sys:platform_admin', 'sys:tenant_manager'],
    },
    children: [
      {
        name: 'WorkflowApprovalCenter',
        path: '/workflow/approval-center',
        component: () => import('#/views/app/workflow/approval-center.vue'),
        meta: {
          order: 1,
          icon: 'lucide:check-check',
          title: $t('page.workflow.approvalCenter'),
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
      {
        name: 'WorkflowDesigner',
        path: '/workflow/designer',
        component: () => import('#/views/app/workflow/designer.vue'),
        meta: {
          activePath: '/workflow/approval-center',
          hideInMenu: true,
          icon: 'lucide:pencil-ruler',
          title: $t('page.workflow.designerTitle'),
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
      {
        name: 'WorkflowLeaveDemo',
        path: '/workflow/leave-demo',
        component: () => import('#/views/app/workflow/leave-demo.vue'),
        meta: {
          order: 2,
          icon: 'lucide:plane',
          title: $t('page.workflow.leaveDemo'),
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
      },
    ],
  },
];

export default routes;
