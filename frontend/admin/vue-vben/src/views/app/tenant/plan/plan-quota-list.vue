<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, watch } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { LucideFilePenLine, LucideTrash2 } from '@vben/icons';

import { notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import TableAddButton from '#/components/TableAddButton.vue';
import TableExportButton from '#/components/TableExportButton.vue';
import { type identityservicev1_PlanQuota as PlanQuota } from '#/api';
import { planQuotaTypeToName, useDeletePlanQuota } from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import { usePlanViewStore } from '#/views/app/tenant/plan/plan-view.state';

import PlanQuotaDrawer from './plan-quota-drawer.vue';

const { mutateAsync: deletePlanQuota } = useDeletePlanQuota();
const planViewStore = usePlanViewStore();

const gridOptions: VxeGridProps<PlanQuota> = {
  stripe: true,
  height: 'auto',

  toolbarConfig: {
    custom: false,
    export: true,
    import: true,
    refresh: true,
    zoom: false,
  },
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
    isCurrent: false,
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await planViewStore.fetchPlanQuotaList(
          planViewStore.currentPlanId,
          page.currentPage,
          page.pageSize,
          formValues,
        );
      },
    },
  },

  columns: [
    {
      title: $t('page.plan.quotaType'),
      field: 'quotaType',
      slots: { default: 'quotaType' },
      minWidth: 95,
    },
    {
      title: $t('page.plan.quotaValue'),
      field: 'quotaValue',
      minWidth: 95,
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      minWidth: 95,
      formatter: 'formatDateTime',
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      minWidth: 140,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  planViewStore.fetchPlanQuotaList(planViewStore.currentPlanId, page, pageSize, {});

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: PlanQuotaDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      gridApi.reload();
    }
  },
});

/* 打开模态窗口 */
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
    await deletePlanQuota({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('Failed to delete plan quota:', error);
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

watch(
  () => planViewStore.currentPlanId,
  () => {
    gridApi.reload();
  },
);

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
          moduleName: $t('page.plan.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Grid :table-title="$t('page.plan.planQuotaList')">
    <template #toolbar-tools>
          <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="export" />
          <TableAddButton @click="handleCreate" />
    </template>
    <template #quotaType="{ row }">
      {{ planQuotaTypeToName(row.quotaType) }}
    </template>
    <template #action="{ row }">
      <TableActions :row="row" :actions="buildRowActions()" />
    </template>
  </Grid>
  <Drawer />
</template>
