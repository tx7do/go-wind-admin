<template>
  <ElTable v-loading="loading" :data="rows" stripe>
    <ElTableColumn :label="$t('pages.workflow.colCode')" prop="code" min-width="160" />
    <ElTableColumn :label="$t('pages.workflow.colVersion')" width="90">
      <template #default="{ row }">{{ row.version ?? "—" }}</template>
    </ElTableColumn>
    <ElTableColumn :label="$t('pages.workflow.colStatusDef')" width="110">
      <template #default="{ row }">
        <ElTag v-if="row.definitionStatus === 'ENABLED'" type="success">{{ $t("pages.workflow.defEnabled") }}</ElTag>
        <ElTag v-else-if="row.definitionStatus === 'DISABLED'" type="danger">{{ $t("pages.workflow.defDisabled") }}</ElTag>
        <ElTag v-else>{{ $t("pages.workflow.defDraft") }}</ElTag>
      </template>
    </ElTableColumn>
    <ElTableColumn :label="$t('pages.workflow.colRemark')" prop="remark" min-width="220" />
    <ElTableColumn :label="$t('pages.workflow.colCreatedAt')" width="170">
      <template #default="{ row }">{{ formatWorkflowTime(row.createdAt) }}</template>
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
 * 流程定义列表 pane：ListWorkflowDefinition 分页（管理页/启停切换留给 M3
 * 设计器接入时补——当前 tab 只读展示）。
 */
import { onMounted, ref } from "vue";
import { ElPagination, ElTable, ElTableColumn, ElTag } from "element-plus";
import dayjs from "dayjs";
import { apiClient } from "@/api/client";
import type { workflowservicev1_WorkflowDefinition as WorkflowDefinition } from "@/api/generated/admin/service/v1";

const formatWorkflowTime = (value?: string | null) =>
  value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "—";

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
    console.error("list workflow definitions failed", err);
    rows.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>
