<template>
  <div class="app-container h-full flex flex-1 flex-col">
  <ProPage
    ref="pageRef"
    :config="pageConfig"
    @add="handleAdd"
    @edit="handleEdit"
    @operate="handleOperate"
  >
    <!-- 描述 -->
    <template #description="scope: any">
      <span v-if="scope.row.description">{{ scope.row.description }}</span>
      <span v-else class="text-slate-400">-</span>
    </template>

    <!-- 启用状态 -->
    <template #enabled="scope: any">
      <ElTag v-if="scope.row.enabled" type="success" size="small">
        {{ t("pages.ai_agent.enabledOn") }}
      </ElTag>
      <ElTag v-else size="small">{{ t("pages.ai_agent.enabledOff") }}</ElTag>
    </template>

    <!-- 更新时间 -->
    <template #updatedAt="scope: any">
      <span v-if="scope.row.updatedAt" class="font-mono text-xs tabular-nums">
        {{ dayjs(scope.row.updatedAt).format("YYYY-MM-DD HH:mm:ss") }}
      </span>
      <span v-else class="text-slate-400">-</span>
    </template>
  </ProPage>

  <!-- 创建/编辑抽屉 -->
  <AiAgentDrawer ref="drawerRef" @success="handleSuccess" />

  <!-- 画布编辑器（vue-flow 版，与 react 基准同构） -->
  <AiAgentCanvas ref="canvasRef" @success="handleSuccess" />

  <!-- 试运行抽屉 -->
  <AiAgentRunDrawer ref="runRef" @success="handleSuccess" />

  <!-- 运行台账抽屉 -->
  <AiAgentRunsDrawer ref="runsRef" />

  <!-- 版本历史抽屉 -->
  <AiAgentRevisionsDrawer ref="revisionsRef" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElTag } from "element-plus";
import { Plus } from "@element-plus/icons-vue";
import dayjs from "dayjs";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import AiAgentDrawer from "./ai-agent-drawer.vue";
import AiAgentCanvas from "./ai-agent-canvas.vue";
import AiAgentRunDrawer from "./ai-agent-run-drawer.vue";
import AiAgentRunsDrawer from "./ai-agent-runs-drawer.vue";
import AiAgentRevisionsDrawer from "./ai-agent-revisions-drawer.vue";
import { useI18n } from "@go-wind/admin-element";
import { PaginationQuery } from "@go-wind/admin-core";
import { deleteAiAgentApp, fetchListAiAgentApps } from "@/api/composables";

const { t } = useI18n();

const pageRef = ref();
const drawerRef = ref();
const canvasRef = ref();
const runRef = ref();
const runsRef = ref();
const revisionsRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  exportFilename: "ai-agent-apps",

  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: t("pages.ai_agent.name"),
        field: "name",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: t("pages.ai_agent.description"),
        field: "description",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: t("pages.ai_agent.enabled"),
        field: "enabled",
        attrs: { placeholder: t("common.placeholder.select"), clearable: true },
        options: [
          { label: t("pages.ai_agent.enabledOn"), value: true },
          { label: t("pages.ai_agent.enabledOff"), value: false },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...rest } = query;
      const result = await fetchListAiAgentApps(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: Object.keys(rest).length > 0 ? rest : undefined,
        }),
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteAiAgentApp(ids);
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: "common.button.add",
        attrs: { type: "primary", plain: false, icon: Plus },
      },
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    emptyActionText: "common.button.add",
    columns: [
      { type: "index", label: t("common.table.seq"), width: 60 },
      { prop: "name", label: t("pages.ai_agent.name"), minWidth: 160 },
      { prop: "description", label: t("pages.ai_agent.description"), minWidth: 200, slotName: "description" },
      { prop: "enabled", label: t("pages.ai_agent.enabled"), width: 90, slotName: "enabled" },
      { prop: "updatedAt", label: t("pages.ai_agent.updatedAt"), width: 170, slotName: "updatedAt" },
      {
        prop: "action",
        label: t("common.table.action"),
        fixed: "right",
        width: 280,
        cellType: "tool",
        buttons: [
          { name: "canvas", label: t("pages.ai_agent.openCanvas"), icon: "lucide:network" },
          { name: "edit", label: t("pages.ai_agent.shortEdit"), icon: "lucide:pen-line" },
          { name: "run", label: t("pages.ai_agent.testRun"), icon: "lucide:play" },
          { name: "runs", label: t("pages.ai_agent.runsTitle"), icon: "lucide:history" },
          { name: "revisions", label: t("pages.ai_agent.openRevisions"), icon: "lucide:undo-2" },
          {
            name: "delete",
            label: t("common.button.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" },
          },
        ],
      },
    ],
  },
}));

function handleAdd() {
  drawerRef.value?.open({ create: true });
}

function handleEdit(row: any) {
  drawerRef.value?.open({ create: false, row });
}

function handleOperate(data: { name: string; row: any }) {
  if (data.name === "canvas") canvasRef.value?.open(data.row);
  if (data.name === "run") runRef.value?.open(data.row);
  if (data.name === "runs") runsRef.value?.open(data.row);
  if (data.name === "revisions") revisionsRef.value?.open(data.row);
}

function handleSuccess() {
  pageRef.value?.refresh();
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}
</style>
