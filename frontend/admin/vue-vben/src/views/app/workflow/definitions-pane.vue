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
        <template v-if="column.dataIndex === 'version'">
          {{ record.version ?? '—' }}
        </template>
        <template v-else-if="column.dataIndex === 'definitionStatus'">
          <a-tag v-if="record.definitionStatus === 'ENABLED'" color="green">
            {{ $t('page.workflow.defEnabled') }}
          </a-tag>
          <a-tag v-else-if="record.definitionStatus === 'DISABLED'" color="red">
            {{ $t('page.workflow.defDisabled') }}
          </a-tag>
          <a-tag v-else>{{ $t('page.workflow.defDraft') }}</a-tag>
        </template>
        <template v-else-if="column.dataIndex === 'createdAt'">
          {{ formatWorkflowTime(record.createdAt) }}
        </template>
      </template>
    </a-table>
  </a-spin>
</template>

<script setup lang="ts">
/**
 * 流程定义列表 pane：ListWorkflowDefinition 分页（只读展示；管理/启停
 * 留给 M3 设计器接入）。
 */
import { computed, onMounted, ref } from 'vue';

import dayjs from 'dayjs';

import { apiClient } from '#/api/client';
import { $t } from '#/locales';
import type { workflowservicev1_WorkflowDefinition as WorkflowDefinition } from '#/api/generated/admin/service/v1';

const formatWorkflowTime = (value?: string | null) =>
  value ? dayjs(String(value)).format('YYYY-MM-DD HH:mm:ss') : '—';

const columns = computed(() => [
  { title: $t('page.workflow.colCode'), dataIndex: 'code', width: 170 },
  { title: $t('page.workflow.colVersion'), dataIndex: 'version', width: 90 },
  { title: $t('page.workflow.colStatusDef'), dataIndex: 'definitionStatus', width: 110 },
  { title: $t('page.workflow.colRemark'), dataIndex: 'remark' },
  { title: $t('page.workflow.colCreatedAt'), dataIndex: 'createdAt', width: 170 },
]);

const rows = ref<WorkflowDefinition[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const loading = ref(false);

async function load() {
  loading.value = true;
  try {
    const res = await apiClient.workflowService.ListWorkflowDefinition({
      page: page.value,
      pageSize: pageSize.value,
      sorting: [],
    });
    rows.value = res.items ?? [];
    total.value = Number(res.total ?? 0);
  } catch (err: any) {
    console.error('list workflow definitions failed', err);
    rows.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>
