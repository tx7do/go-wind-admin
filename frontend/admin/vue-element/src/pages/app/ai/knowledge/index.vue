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

      <!-- Embedding 模型：冷海蓝等宽胶囊 -->
      <template #embeddingModel="scope: any">
        <span
          v-if="scope.row.embeddingModel"
          class="inline-block max-w-full truncate rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
        >
          {{ scope.row.embeddingModel }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 文档数：右对齐等宽可点击蓝色标签 -->
      <template #docCount="scope: any">
        <ElTag
          size="small"
          type="primary"
          class="cursor-pointer font-mono tabular-nums"
          @click="openDocs(scope.row)"
        >
          {{ scope.row.docCount ?? 0 }}
        </ElTag>
      </template>
    </ProPage>

    <AiKnowledgeDrawer ref="drawerRef" @success="handleSuccess" />
    <DocsModal v-model:visible="docsVisible" :base="docsTarget" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElTag } from "element-plus";
import { Plus } from "@element-plus/icons-vue";
import { useI18n } from "@go-wind/admin-element";
import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import AiKnowledgeDrawer from "./ai-knowledge-drawer.vue";
import DocsModal from "./docs-modal.vue";
import { PaginationQuery } from "@go-wind/admin-core";
import type { aiservicev1_AiKnowledgeBase as AiKnowledgeBase } from "@/api/generated/admin/service/v1";
import { deleteAiKnowledgeBase, fetchListAiKnowledgeBases } from "@/api/composables";

const { t } = useI18n();

const pageRef = ref();
const drawerRef = ref();
const docsVisible = ref(false);
const docsTarget = ref<AiKnowledgeBase>();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  exportFilename: "ai-knowledge-bases",

  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: t("pages.ai_knowledge.name"),
        field: "name",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: t("pages.ai_knowledge.description"),
        field: "description",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: t("pages.ai_knowledge.embeddingModel"),
        field: "embeddingModel",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...rest } = query;
      const result = await fetchListAiKnowledgeBases(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: Object.keys(rest).length > 0 ? rest : undefined,
        }),
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteAiKnowledgeBase(ids);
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
    columns: [
      { type: "index", label: t("common.table.seq"), width: 60 },
      { prop: "name", label: t("pages.ai_knowledge.name"), minWidth: 160 },
      { prop: "description", label: t("pages.ai_knowledge.description"), minWidth: 180, slotName: "description" },
      { prop: "embeddingModel", label: t("pages.ai_knowledge.embeddingModel"), minWidth: 200, slotName: "embeddingModel" },
      { prop: "docCount", label: t("pages.ai_knowledge.docCount"), width: 96, align: "right", slotName: "docCount" },
      {
        prop: "action",
        label: t("pages.ai_knowledge.action"),
        fixed: "right",
        width: 170,
        cellType: "tool",
        buttons: [
          { name: "docs", label: t("pages.ai_knowledge.docs"), icon: "lucide:file-text" },
          { name: "edit", label: t("common.button.edit"), icon: "lucide:pen-line" },
          { name: "delete", label: t("common.button.delete"), icon: "lucide:trash-2", attrs: { type: "danger" } },
        ],
      },
    ],
  },
}));

function handleAdd() {
  drawerRef.value?.open({ create: true });
}

function handleEdit(row: AiKnowledgeBase) {
  drawerRef.value?.open({ create: false, row });
}

function handleSuccess() {
  pageRef.value?.refresh();
}

function openDocs(row: AiKnowledgeBase) {
  docsTarget.value = row;
  docsVisible.value = true;
}

// 「文档」按钮走 @operate（非 edit/delete 内置名）
function handleOperate(data: { name: string; row: AiKnowledgeBase }) {
  if (data.name !== "docs") return;
  openDocs(data.row);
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
