<template>
  <div class="h-full flex flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @operate="handleOperate" />
  </div>
</template>

<script setup lang="ts">
/**
 * 我的任务 pane（待办/已办/我的申请三态共用）：ProPage 标准列表（ele 端定式，
 * vxe 引擎），数据走 GetMyTasks 分页。reload 经 defineExpose 供父级审批完成
 * 后刷新当前 tab。
 *
 * 操作列：cellType:"tool"（icon+text 定式）——审批（clipboard-check，仅
 * PENDING+taskId）/详情（eye，有 instanceId 即可，双视图详情）。
 */
import { computed, ref } from "vue";

import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

import { apiClient } from "@/api/client";
import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";

const props = defineProps<{ listType: "PENDING" | "DONE" | "SUBMITTED" }>();
const emit = defineEmits<{ audit: [taskId: number]; detail: [taskId: number | undefined, instanceId: number] }>();

const pageRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  rowKey: "instanceId",
  table: {
    tableAttrs: { border: true, stripe: false },
    columns: [
      { prop: "instanceId", label: $t("pages.workflow.colInstanceId"), minWidth: 100, align: "left", headerAlign: "left" },
      { prop: "taskId", label: $t("pages.workflow.colTaskId"), minWidth: 100, align: "left", headerAlign: "left" },
      {
        prop: "statusLabel",
        label: $t("pages.workflow.colStatus"),
        minWidth: 140,
        align: "left",
        headerAlign: "left",
        formatter: (row: any) => row.auditAction ?? row.statusLabel ?? "—",
      },
      {
        prop: "createdAt",
        label: $t("pages.workflow.colTime"),
        minWidth: 160,
        align: "left",
        headerAlign: "left",
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "action",
        label: $t("pages.workflow.colAction"),
        fixed: "right",
        width: 150,
        cellType: "tool",
        buttons: [
          {
            name: "audit",
            label: $t("pages.workflow.audit"),
            icon: "lucide:clipboard-check",
            visible: (row: any) => props.listType === "PENDING" && !!row.taskId,
          },
          {
            name: "detail",
            label: $t("pages.workflow.detailTitle"),
            icon: "lucide:eye",
            visible: (row: any) => !!row.instanceId,
          },
        ],
      },
    ],
    listAction: async (query: any) => {
      const res = await apiClient.workflowService.GetMyTasks({
        listType: props.listType,
        page: query.page || 1,
        pageSize: query.pageSize || 20,
      });
      return { items: res.items ?? [], total: Number(res.total ?? 0) };
    },
    pagination: true,
    defaultToolbar: ["refresh"],
  },
}));

function handleOperate(data: { name: string; row: any }) {
  if (data.name === "audit" && data.row.taskId) {
    emit("audit", Number(data.row.taskId));
  }
  if (data.name === "detail" && data.row.instanceId) {
    // 有 taskId（待办行）走待办人视图；否则按实例查发起进展
    emit("detail", data.row.taskId ? Number(data.row.taskId) : undefined, Number(data.row.instanceId));
  }
}

defineExpose({ refresh: () => pageRef.value?.refresh() });
</script>
