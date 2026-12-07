<template>
  <Grid>
    <template #action="{ row }">
      <TableActions :row="row" :actions="buildActions(row)" />
    </template>
  </Grid>
</template>

<script lang="ts" setup>
/**
 * 我的任务 pane（待办/已办/我的申请三态共用）：useVbenVxeGrid 标准列表
 * （vben 端定式，height auto 撑满 Page 内容区），数据走 GetMyTasks 分页。
 * reload 经 defineExpose load() 供父级审批完成后刷新当前 tab。
 *
 * 操作列：TableActions icon+text 定式——审批（LucideNotebookPen，仅
 * PENDING+taskId）/详情（LucideEye，有 instanceId 即可，双视图详情）。
 */
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { LucideEye, LucideNotebookPen } from '@vben/icons';

import dayjs from 'dayjs';

import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { apiClient } from '#/api/client';
import { $t } from '#/locales';

const props = defineProps<{ listType: 'PENDING' | 'DONE' | 'SUBMITTED' }>();
const emit = defineEmits<{ audit: [taskId: number]; detail: [taskId: number | undefined, instanceId: number] }>();

function buildActions(row: any): TableAction[] {
  return [
    ...(props.listType === 'PENDING' && row.taskId
      ? [
          {
            key: 'audit',
            label: $t('page.workflow.audit'),
            icon: h(LucideNotebookPen),
            onClick: () => emit('audit', Number(row.taskId)),
          },
        ]
      : []),
    ...(row.instanceId
      ? [
          {
            key: 'detail',
            label: $t('page.workflow.detailTitle'),
            icon: h(LucideEye),
            // 有 taskId（待办行）走待办人视图；否则按实例查发起进展
            onClick: () =>
              emit('detail', row.taskId ? Number(row.taskId) : undefined, Number(row.instanceId)),
          },
        ]
      : []),
  ];
}

const gridOptions: VxeGridProps = {
  toolbarConfig: { refresh: true },
  height: 'auto',
  pagerConfig: {},
  rowConfig: { isHover: true, keyField: 'instanceId' },
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }) => {
        const res = await apiClient.workflowService.GetMyTasks({
          listType: props.listType,
          page: page.currentPage || 1,
          pageSize: page.pageSize || 20,
        });
        return { items: res.items ?? [], total: Number(res.total ?? 0) };
      },
    },
  },
  columns: [
    { title: $t('page.workflow.colInstanceId'), field: 'instanceId', minWidth: 100 },
    { title: $t('page.workflow.colTaskId'), field: 'taskId', minWidth: 100 },
    {
      title: $t('page.workflow.colStatus'),
      field: 'statusLabel',
      minWidth: 140,
      formatter: ({ row }) => row.auditAction ?? row.statusLabel ?? '—',
    },
    {
      title: $t('page.workflow.colTime'),
      field: 'createdAt',
      minWidth: 160,
      formatter: ({ cellValue }) => (cellValue ? dayjs(String(cellValue)).format('YYYY-MM-DD HH:mm:ss') : '—'),
    },
    {
      title: $t('page.workflow.colAction'),
      field: 'action',
      fixed: 'right',
      width: 150,
      slots: { default: 'action' },
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions });

// 保持父级 reloadActive 的 load() 契约
defineExpose({ load: () => gridApi.reload() });
</script>
