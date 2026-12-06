import type { RouteRecordRaw } from 'vue-router';

import { BasicLayout } from '#/layouts';
import { $t } from '#/locales';

const routes: RouteRecordRaw[] = [
  {
    name: 'Workflow',
    path: '/workflow',
    component: BasicLayout,
    meta: {
      icon: 'lucide:git-branch',
      order: 3,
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
    ],
  },
];

export default routes;
