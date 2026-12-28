<script lang="ts" setup>
import type { VxeGridListeners, VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFilePenLine, LucidePlus, LucideTrash2 } from '@vben/icons';

import { Button, notification, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import TableExportButton from '#/components/TableExportButton.vue';
import {
  type identityservicev1_Plan as Plan,
  planExpiryPolicyList,
  planExpiryPolicyToColor,
  planExpiryPolicyToName,
  planVersionList,
  planVersionToColor,
  planVersionToName,
  useDeletePlan,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import { usePlanViewStore } from '#/views/app/tenant/plan/plan-view.state';

import PlanDrawer from './plan-drawer.vue';

const { mutateAsync: deletePlan } = useDeletePlan();
const planViewStore = usePlanViewStore();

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
      label: $t('page.plan.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'version',
      label: $t('page.plan.version'),
      componentProps: {
        allowClear: true,
        options: planVersionList,
        placeholder: $t('ui.placeholder.select'),
      },
    },
    {
      component: 'Select',
      fieldName: 'expiryPolicy',
      label: $t('page.plan.expiryPolicy'),
      componentProps: {
        allowClear: true,
        options: planExpiryPolicyList,
        placeholder: $t('ui.placeholder.select'),
      },
    },
  ],
};

const gridOptions: VxeGridProps<Plan> = {
  height: 'auto',
  stripe: true,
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
    isCurrent: true,
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await planViewStore.fetchPlanList(
          page.currentPage,
          page.pageSize,
          formValues,
        );
      },
    },
  },

  // 左栏分栏主表：内容列不设宽度（均分贴合容器防横向溢出），仅操作列定宽
  columns: [
    {
      title: $t('page.plan.name'),
      field: 'name',
      align: 'left',
    },
    {
      title: $t('page.plan.version'),
      field: 'version',
      slots: { default: 'version' },
    },
    {
      title: $t('page.plan.expiryPolicy'),
      field: 'expiryPolicy',
      slots: { default: 'expiryPolicy' },
    },
    {
      title: $t('page.plan.dataRetentionDays'),
      field: 'dataRetentionDays',
      align: 'right',
      slots: { default: 'dataRetentionDays' },
    },
    {
      title: $t('ui.table.description'),
      field: 'description',
      visible: false,
    },
    {
      title: $t('ui.table.remark'),
      field: 'remark',
      visible: false,
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      visible: false,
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

const gridEvents: VxeGridListeners<Plan> = {
  cellClick: ({ row }) => {
    const planId =
      row.id !== undefined && row.id !== null && String(row.id) !== ''
        ? String(row.id)
        : null;
    planViewStore.setCurrentPlanId(planId, row);
  },
};

const exportFetcher = (page: number, pageSize: number) =>
  planViewStore.fetchPlanList(page, pageSize, {});

const [Grid, gridApi] = useVbenVxeGrid({
  gridOptions,
  formOptions,
  gridEvents,
});

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: PlanDrawer,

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
    await deletePlan({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('Failed to delete plan:', error);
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
          moduleName: $t('page.plan.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Grid :table-title="$t('page.plan.planList')">
    <template #toolbar-tools>
      <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="export" />
      <Button type="primary" class="mr-2 whitespace-nowrap" @click="handleCreate">
        <template #icon>
          <LucidePlus />
        </template>
        {{ $t('ui.button.add') }}
      </Button>
    </template>
    <template #version="{ row }">
      <Tag :color="planVersionToColor(row.version)" class="m-0">
        {{ planVersionToName(row.version) }}
      </Tag>
    </template>
    <template #expiryPolicy="{ row }">
      <Tag :color="planExpiryPolicyToColor(row.expiryPolicy)" class="m-0">
        {{ planExpiryPolicyToName(row.expiryPolicy) }}
      </Tag>
    </template>
    <template #dataRetentionDays="{ row }">
      <span class="font-mono text-xs tabular-nums">{{ row.dataRetentionDays ?? 0 }}</span>
    </template>
    <template #action="{ row }">
      <TableActions :row="row" :actions="buildRowActions()" />
    </template>
  </Grid>
  <Drawer />
</template>
