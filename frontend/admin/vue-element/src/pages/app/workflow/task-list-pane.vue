<template>
  <ElTable v-loading="loading" :data="rows" stripe>
    <ElTableColumn :label="$t('pages.workflow.colInstanceId')" width="110">
      <template #default="{ row }">{{ row.instanceId ?? "—" }}</template>
    </ElTableColumn>
    <ElTableColumn :label="$t('pages.workflow.colTaskId')" width="110">
      <template #default="{ row }">{{ row.taskId ?? "—" }}</template>
    </ElTableColumn>
    <ElTableColumn :label="$t('pages.workflow.colStatus')" width="150">
      <template #default="{ row }">{{ row.auditAction ?? row.statusLabel ?? "—" }}</template>
    </ElTableColumn>
    <ElTableColumn :label="$t('pages.workflow.colTime')" width="170">
      <template #default="{ row }">{{ formatWorkflowTime(row.createdAt) }}</template>
    </ElTableColumn>
    <ElTableColumn :label="$t('pages.workflow.colAction')" width="150">
      <template #default="{ row }">
        <ElButton
          v-if="listType === 'PENDING' && row.taskId"
          link
          type="primary"
          :icon="DocumentChecked"
          @click="emit('audit', Number(row.taskId))"
        >
          {{ $t("pages.workflow.audit") }}
        </ElButton>
        <ElButton
          v-if="row.instanceId"
          link
          type="primary"
          :icon="View"
          @click="emit('detail', row.taskId ? Number(row.taskId) : undefined, Number(row.instanceId))"
        >
          {{ $t("pages.workflow.detailTitle") }}
        </ElButton>
      </template>
    </ElTableColumn>
  </ElTable>
  <ElPagination
    v-model:current-page="page"
    v-model:page-size="pageSize"
    :total="total"
    layout="total, prev, pager, next"
    @current-change="load"
  />
</template>

<script setup lang="ts">
/**
 * 我的任务 pane（待办/已办/我的申请三态共用）：GetMyTasks 分页列表。
 * reload 经 defineExpose 供父级审批完成后刷新当前 tab。
 */
import { onMounted, ref } from "vue";
import { ElButton, ElPagination, ElTable, ElTableColumn } from "element-plus";
import { DocumentChecked, View } from "@element-plus/icons-vue";
import dayjs from "dayjs";
import { apiClient } from "@/api/client";
import type { workflowservicev1_MyTaskItem } from "@/api/generated/admin/service/v1";

const props = defineProps<{ listType: "PENDING" | "DONE" | "SUBMITTED" }>();
const emit = defineEmits<{ audit: [taskId: number]; detail: [taskId: number | undefined, instanceId: number] }>();

const formatWorkflowTime = (value?: string | null) =>
  value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "—";

const rows = ref<workflowservicev1_MyTaskItem[]>([]);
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
    console.error("list workflow tasks failed", err);
    rows.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(load);
defineExpose({ load });
</script>
