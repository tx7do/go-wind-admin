<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { computed, h, ref, watch } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { LucideFilePenLine, LucidePlus, LucideTrash2 } from '@vben/icons';

import { Button, notification, Select, Tag, Tooltip } from 'ant-design-vue';
import dayjs from 'dayjs';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import TableExportButton from '#/components/TableExportButton.vue';
import {
  type identityservicev1_PlanQuota as PlanQuota,
  planQuotaTypeList,
  planQuotaTypeToName,
  planVersionToColor,
  planVersionToName,
  useDeletePlanQuota,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import { usePlanViewStore } from '#/views/app/tenant/plan/plan-view.state';

import PlanQuotaDrawer from './plan-quota-drawer.vue';

const { mutateAsync: deletePlanQuota } = useDeletePlanQuota();
const planViewStore = usePlanViewStore();
const quotaTypeFilter = ref<string | undefined>(undefined);

function handleQuotaTypeChange() {
  gridApi.reload();
}

/** 将字节配额格式化为易读单位（保留原始字节 Tooltip） */
function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return String(bytes);
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(units.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  const val = bytes / Math.pow(1024, i);
  return `${val % 1 === 0 ? val : val.toFixed(1)} ${units[i]}`;
}

function formatQuotaValue(row: PlanQuota): string {
  const num = Number(row.quotaValue ?? 0);
  return row.quotaType === 'STORAGE' ? formatBytes(num) : num.toLocaleString();
}

const tableTitle = computed(() => {
  const current = planViewStore.currentPlan;
  if (!current) {
    return $t('page.plan.planQuotaList');
  }
  return current.version
    ? `${current.name} (${planVersionToName(current.version)})`
    : (current.name ?? $t('page.plan.planQuotaList'));
});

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
          {
            ...(formValues ?? {}),
            ...(quotaTypeFilter.value ? { quotaType: quotaTypeFilter.value } : {}),
          },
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
      align: 'right',
      minWidth: 140,
      slots: { default: 'quotaValue' },
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      width: 168,
      slots: { default: 'createdAt' },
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
  <Grid :table-title="tableTitle">
    <template #table-title>
      <div
        v-if="planViewStore.currentPlan"
        class="mr-2 flex items-center gap-2 text-[15px] font-medium"
      >
        <span>{{ planViewStore.currentPlan.name }}</span>
        <Tag
          v-if="planViewStore.currentPlan.version"
          :color="planVersionToColor(planViewStore.currentPlan.version)"
          class="m-0"
        >
          {{ planVersionToName(planViewStore.currentPlan.version) }}
        </Tag>
      </div>
      <div v-else class="mr-2 text-[15px] font-medium">
        {{ $t('page.plan.planQuotaList') }}
      </div>
    </template>
    <template #toolbar-tools>
      <Select
        v-model:value="quotaTypeFilter"
        allow-clear
        :options="planQuotaTypeList"
        :placeholder="$t('page.plan.quotaType')"
        class="mr-2 w-[140px]"
        @change="handleQuotaTypeChange"
      />
      <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="export" />
      <Button type="primary" class="mr-2 whitespace-nowrap" @click="handleCreate">
        <template #icon>
          <LucidePlus />
        </template>
        {{ $t('ui.button.add') }}
      </Button>
    </template>
    <template #quotaType="{ row }">
      {{ planQuotaTypeToName(row.quotaType) }}
    </template>
    <template #quotaValue="{ row }">
      <Tooltip
        v-if="row.quotaType === 'STORAGE'"
        :title="`${Number(row.quotaValue ?? 0).toLocaleString()} B`"
      >
        <span class="cursor-help font-mono text-xs font-medium tabular-nums">
          {{ formatQuotaValue(row) }}
        </span>
      </Tooltip>
      <span v-else class="font-mono text-xs font-medium tabular-nums">
        {{ formatQuotaValue(row) }}
      </span>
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
</template>
