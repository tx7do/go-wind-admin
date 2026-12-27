import type { RouteRecordRaw } from 'vue-router';

import { BasicLayout } from '#/layouts';
import { $t } from '#/locales';

const permission: RouteRecordRaw[] = [
  {
    path: '/permission',
    name: 'PermissionManagement',
    component: BasicLayout,
    redirect: '/permission/roles',
    meta: {
      order: 70,
      icon: 'lucide:shield-check',
      title: $t('menu.permission.moduleName'),
      keepAlive: true,
      authority: ['sys:platform_admin', 'sys:tenant_manager'],
    },
    children: [
      {
        path: 'roles',
        name: 'RoleManagement',
        meta: {
          order: 1,
          icon: 'lucide:shield-user',
          title: $t('menu.permission.role'),
          authority: ['sys:platform_admin', 'sys:tenant_manager'],
        },
        component: () => import('#/views/app/permission/role/index.vue'),
      },

      {
        path: 'menus',
        name: 'MenuManagement',
        meta: {
          order: 2,
          icon: 'lucide:square-menu',
          title: $t('menu.permission.menu'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/permission/menu/index.vue'),
      },

      {
        path: 'apis',
        name: 'APIManagement',
        meta: {
          order: 3,
          icon: 'lucide:route',
          title: $t('menu.permission.api'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/permission/api/index.vue'),
      },

      {
        path: 'codes',
        name: 'PermissionPointManagement',
        meta: {
          order: 4,
          icon: 'lucide:key',
          title: $t('menu.permission.permission'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/permission/permission/index.vue'),
      },
    ],
  },
];

export default permission;
