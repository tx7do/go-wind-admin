<template>
  <a-spin :spinning="loading">
    <a-table
      :columns="columns"
      :data-source="rows"
      :pagination="{
        current: page,
        pageSize,
        total,
        showSizeChanger: false,
        onChange: (p: number) => ((page = p), load()),
      }"
      row-key="id"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'instanceId'">
          {{ record.instanceId ?? '—' }}
        </template>
        <template v-else-if="column.dataIndex === 'taskId'">
          {{ record.taskId ?? '—' }}
        </template>
        <template v-else-if="column.dataIndex === 'status'">
          {{ record.auditAction ?? record.statusLabel ?? '—' }}
        </template>
        <template v-else-if="column.dataIndex === 'createdAt'">
          {{ formatWorkflowTime(record.createdAt) }}
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <a-button
            v-if="listType === 'PENDING' && record.taskId"
            type="link"
            size="small"
            @click="emit('audit', Number(record.taskId))"
          >
            <template #icon><LucideNotebookPen /></template>
            {{ $t('page.workflow.audit') }}
          </a-button>
          <a-button
            v-if="record.instanceId"
            type="link"
            size="small"
            @click="emit('detail', record.taskId ? Number(record.taskId) : undefined, Number(record.instanceId))"
          >
            <template #icon><LucideEye /></template>
            {{ $t('page.workflow.detailTitle') }}
          </a-button>
        </template>
      </template>
    </a-table>
  </a-spin>
</template>

<script setup lang="ts">
/**
 * 我的任务 pane（待办/已办/我的申请三态共用）：GetMyTasks 分页列表。
 * reload 经 defineExpose 供父级审批完成后刷新当前 tab。
 */
import { computed, onMounted, ref } from 'vue';

import dayjs from 'dayjs';
import { LucideEye, LucideNotebookPen } from '@vben/icons';

import { apiClient } from '#/api/client';
import { $t } from '#/locales';
import type { workflowservicev1_MyTaskItem as MyTaskItem } from '#/api/generated/admin/service/v1';

const props = defineProps<{ listType: 'PENDING' | 'DONE' | 'SUBMITTED' }>();
const emit = defineEmits<{ audit: [taskId: number]; detail: [taskId: number | undefined, instanceId: number] }>();

const formatWorkflowTime = (value?: string | null) =>
  value ? dayjs(String(value)).format('YYYY-MM-DD HH:mm:ss') : '—';

const columns = computed(() => [
  { title: $t('page.workflow.colInstanceId'), dataIndex: 'instanceId', width: 110 },
  { title: $t('page.workflow.colTaskId'), dataIndex: 'taskId', width: 110 },
  { title: $t('page.workflow.colStatus'), dataIndex: 'status', width: 150 },
  { title: $t('page.workflow.colTime'), dataIndex: 'createdAt', width: 170 },
  { title: $t('page.workflow.colAction'), dataIndex: 'action', width: 150 },
]);

const rows = ref<MyTaskItem[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const loading = ref(false);

async function load() {
  loading.value = true;
  try {
    const res = await apiClient.workflowService.GetMyTasks({
      listType: props.listType,
      page: page.value,
      pageSize: pageSize.value,
    });
    rows.value = res.items ?? [];
    total.value = Number(res.total ?? 0);
  } catch (err: any) {
    // 原始错误留在控制台：表格只呈现空态
    console.error('list workflow tasks failed', err);
    rows.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(load);
defineExpose({ load });
</script>
