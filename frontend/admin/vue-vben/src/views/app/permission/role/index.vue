<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { computed, h } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFilePenLine, LucidePlus, LucideTrash2 } from '@vben/icons';

import { Button, notification, Tag, TypographyText } from 'ant-design-vue';
import dayjs from 'dayjs';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { useUserStore } from '@vben/stores';
import {
  dataScopeToColor,
  fetchListRoles,
  PaginationQuery,
  roleDataScopeToName,
  statusList,
  statusToColor,
  statusToName,
  useDeleteRole,
} from '#/api';
import { type permissionservicev1_Role as Role } from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import RoleDrawer from './role-drawer.vue';

const { mutateAsync: deleteRole } = useDeleteRole();

// 角色值（code）仅平台管理员可见/可搜——其余用户的角色码由系统生成，
// 页面不再展示与维护（issue #14）。
const userStore = useUserStore();
const isPlatformAdmin = computed(() =>
  (userStore.userInfo?.roles ?? []).includes('platform:admin'),
);

const formOptions: VbenFormProps = {
  // 默认展开
  // 控制表单是否显示折叠按钮
  showCollapseButton: false,
  // 按下回车时是否提交表单
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.role.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    ...(isPlatformAdmin.value
      ? [
          {
            component: 'Input',
            fieldName: 'code',
            label: $t('page.role.code'),
            componentProps: {
              placeholder: $t('ui.placeholder.input'),
              allowClear: true,
            },
          },
        ]
      : []),
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('ui.table.status'),
      componentProps: {
        options: statusList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<Role> = {
  height: 'auto',
  stripe: false,
  toolbarConfig: {
    custom: true,
    export: true,
    import: false,
    refresh: true,
    zoom: true,
  },
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {

        return await fetchListRoles(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
          }),
        );
      },
    },
  },

  columns: [
    {
      title: $t('page.role.name'),
      field: 'name',
      slots: { default: 'name' },
      minWidth: 170,
    },
    ...(isPlatformAdmin.value
      ? [
          {
            title: $t('page.role.code'),
            field: 'code',
            slots: { default: 'code' },
            minWidth: 220,
          },
        ]
      : []),
    {
      title: $t('page.role.parentName'),
      field: 'parentName',
      slots: { default: 'parentName' },
      minWidth: 130,
    },
    {
      title: $t('page.role.tenantName'),
      field: 'tenantName',
      slots: { default: 'tenantName' },
      minWidth: 150,
    },
    {
      title: $t('ui.table.status'),
      field: 'status',
      slots: { default: 'status' },
      width: 95,
    },
    {
      title: $t('page.role.dataScope'),
      field: 'dataScope',
      slots: { default: 'dataScope' },
      width: 120,
    },
    {
      title: $t('ui.table.description'),
      field: 'description',
      slots: { default: 'description' },
      minWidth: 220,
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      slots: { default: 'createdAt' },
      width: 168,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 140,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListRoles(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // 连接抽离的组件
  connectedComponent: RoleDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // 关闭时，重载表格数据
      gridApi.reload();
    }
  },
});

function openDrawer(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });
  drawerApi.open();
}

/* 创建 */
function handleCreate() {

  openDrawer(true);
}

/* 编辑 */
function handleEdit(row: any) {
  openDrawer(false, row);
}

/* 删除 */
async function handleDelete(row: any) {

  try {
    await deleteRole({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('Failed to delete role:', error);
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

/* 操作列描述符：编辑行内、删除 Popconfirm 确认（≤3 个全行内，定式由 TableActions 统一执行） */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.role.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.permission.role')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="roles" />
        <Button type="primary" class="mr-2 whitespace-nowrap" @click="handleCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </Button>
      </template>
      <template #name="{ row }">
        <span v-if="row.name" class="font-medium">{{ row.name }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #code="{ row }">
        <TypographyText
          v-if="row.code"
          :copyable="{ text: row.code }"
          class="!mb-0 inline-flex items-center rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
        >
          {{ row.code }}
        </TypographyText>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #parentName="{ row }">
        <span v-if="row.parentName">{{ row.parentName }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #tenantName="{ row }">
        <span v-if="row.tenantName">{{ row.tenantName }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #status="{ row }">
        <Tag v-if="row.status" :color="statusToColor(row.status)">
          {{ statusToName(row.status) }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #dataScope="{ row }">
        <span
          v-if="
            !row.dataScope ||
            row.dataScope === 'UNSPECIFIED' ||
            row.dataScope === 'DATA_SCOPE_UNSPECIFIED'
          "
          class="text-slate-400"
        >-</span>
        <Tag v-else :color="dataScopeToColor(row.dataScope)">
          {{ roleDataScopeToName(row.dataScope) }}
        </Tag>
      </template>
      <template #description="{ row }">
        <span v-if="row.description">{{ row.description }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #createdAt="{ row }">
        <span v-if="row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(row.createdAt).format('YYYY-MM-DD HH:mm:ss') }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>
