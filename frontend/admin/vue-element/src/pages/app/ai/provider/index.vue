<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
    >
      <!-- 部署形态 -->
      <template #modelType="scope: any">
        <ElTag v-if="scope.row.modelType === 'CLOUD'" type="primary" size="small">
          {{ t("pages.ai_provider.modelTypeCloud") }}
        </ElTag>
        <ElTag v-else-if="scope.row.modelType === 'LOCAL'" type="success" size="small">
          {{ t("pages.ai_provider.modelTypeLocal") }}
        </ElTag>
        <span v-else>-</span>
      </template>

      <!-- 模型名称 -->
      <template #modelName="scope: any">
        <span
          v-if="scope.row.modelName"
          class="inline-block max-w-full truncate rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
        >
          {{ scope.row.modelName }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 端点：云端显示 baseUrl，本地显示 host:port -->
      <template #endpoint="scope: any">
        <div v-if="getEndpoint(scope.row)" class="flex min-w-0 items-center gap-1.5">
          <ElTooltip :content="getEndpoint(scope.row)" placement="top">
            <span class="min-w-0 truncate font-mono text-xs text-slate-700 dark:text-slate-200">
              {{ getEndpoint(scope.row) }}
            </span>
          </ElTooltip>
          <ElButton
            link
            type="primary"
            size="small"
            class="shrink-0 !p-0"
            :icon="CopyDocument"
            @click.stop="copyEndpoint(getEndpoint(scope.row))"
          />
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- API Key 状态（密钥永不回显，只显示脱敏 hint） -->
      <template #apiKeyHint="scope: any">
        <span v-if="scope.row.apiKeyHint">{{ scope.row.apiKeyHint }}</span>
        <ElTag v-else size="small">{{ t("pages.ai_provider.notSet") }}</ElTag>
      </template>

      <!-- 启用状态 -->
      <template #isEnabled="scope: any">
        <ElTag v-if="scope.row.isEnabled" type="success" size="small">
          {{ t("pages.ai_provider.enabledOn") }}
        </ElTag>
        <ElTag v-else size="small">{{ t("pages.ai_provider.enabledOff") }}</ElTag>
      </template>

      <!-- 操作列（自定义插槽以支持单行测试连接 loading 与禁用状态） -->
      <template #action="scope: any">
        <div class="flex items-center justify-center gap-1">
          <ElButton
            link
            type="primary"
            size="small"
            :icon="Connection"
            :loading="testingId === scope.row.id"
            :disabled="testingId !== undefined && testingId !== scope.row.id"
            @click.stop="handleTestConnection(scope.row)"
          >
            {{ t("pages.ai_provider.testConnection") }}
          </ElButton>
          <ElButton
            link
            type="primary"
            size="small"
            :icon="EditPen"
            @click.stop="handleEdit(scope.row)"
          >
            {{ t("common.button.edit") }}
          </ElButton>
          <ElPopconfirm
            :title="t('pages.ai_provider.deleteConfirmTitle')"
            @confirm="handleDelete(scope.row)"
          >
            <template #reference>
              <ElButton link type="danger" size="small" :icon="Delete" @click.stop>
                {{ t("common.button.delete") }}
              </ElButton>
            </template>
          </ElPopconfirm>
        </div>
      </template>
    </ProPage>

    <AiProviderDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { computed, markRaw, ref } from "vue";
import { Connection, CopyDocument, Delete, EditPen, Plus } from "@element-plus/icons-vue";
import { ElButton, ElMessage, ElPopconfirm, ElTag, ElTooltip } from "element-plus";
import { useI18n } from "@go-wind/admin-element";
import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import AiProviderDrawer from "./ai-provider-drawer.vue";
import { PaginationQuery } from "@go-wind/admin-core";
import type { aiservicev1_AiProvider as AiProvider } from "@/api/generated/admin/service/v1";
import {
  deleteAiProvider,
  fetchListAiProviders,
  testAiProviderConnection,
} from "@/api/composables";

const { t } = useI18n();

const pageRef = ref();
const drawerRef = ref();
const testingId = ref<string | undefined>(undefined);

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  exportFilename: "ai-providers",

  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: t("pages.ai_provider.name"),
        field: "name",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: t("pages.ai_provider.modelType"),
        field: "modelType",
        attrs: { placeholder: t("common.placeholder.select"), clearable: true },
        options: [
          { label: t("pages.ai_provider.modelTypeCloud"), value: "CLOUD" },
          { label: t("pages.ai_provider.modelTypeLocal"), value: "LOCAL" },
        ],
      },
      {
        type: "input",
        label: t("pages.ai_provider.modelName"),
        field: "modelName",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: t("pages.ai_provider.isEnabled"),
        field: "isEnabled",
        attrs: { placeholder: t("common.placeholder.select"), clearable: true },
        // 布尔值保持 boolean：PaginationQuery 对字符串追加 __contains，布尔走 EQ（bool 列 LIKE 会 500）
        options: [
          { label: t("pages.ai_provider.enabledOn"), value: true },
          { label: t("pages.ai_provider.enabledOff"), value: false },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...rest } = query;
      const result = await fetchListAiProviders(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: Object.keys(rest).length > 0 ? rest : undefined,
        }),
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteAiProvider(ids);
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: "common.button.add",
        attrs: { type: "primary", plain: false, icon: markRaw(Plus) },
      },
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    columns: [
      { type: "index", label: t("common.table.seq"), width: 60 },
      { prop: "name", label: t("pages.ai_provider.name"), minWidth: 140 },
      { prop: "modelType", label: t("pages.ai_provider.modelType"), width: 110, slotName: "modelType" },
      { prop: "modelName", label: t("pages.ai_provider.modelName"), minWidth: 180, slotName: "modelName" },
      { prop: "endpoint", label: t("pages.ai_provider.endpoint"), minWidth: 240, showOverflowTooltip: false, slotName: "endpoint" },
      { prop: "apiKeyHint", label: t("pages.ai_provider.apiKey"), width: 120, slotName: "apiKeyHint" },
      { prop: "timeoutSeconds", label: t("pages.ai_provider.timeoutSeconds"), width: 110 },
      { prop: "isEnabled", label: t("pages.ai_provider.isEnabled"), width: 80, slotName: "isEnabled" },
      { prop: "remark", label: t("pages.ai_provider.remark"), minWidth: 120 },
      {
        prop: "action",
        label: t("common.table.action"),
        fixed: "right",
        width: 230,
        slotName: "action",
      },
    ],
  },
}));

function getEndpoint(row: AiProvider): string {
  if (row.modelType === "CLOUD") return row.baseUrl || "";
  if (row.modelType === "LOCAL") return `${row.localHost || "localhost"}:${row.localPort ?? 11434}`;
  return "";
}

async function copyEndpoint(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success(t("common.message.copySuccess"));
  } catch (error) {
    console.error("copy endpoint failed:", error);
  }
}

function handleAdd() {
  drawerRef.value?.open({ create: true });
}

function handleEdit(row: AiProvider) {
  drawerRef.value?.open({ create: false, row });
}

async function handleDelete(row: AiProvider) {
  if (!row.id) return;
  try {
    await deleteAiProvider(row.id);
    ElMessage.success(t("common.message.deleteSuccess"));
    pageRef.value?.refresh();
  } catch (error) {
    console.error("delete ai provider failed:", error);
    ElMessage.error(error instanceof Error ? error.message : t("common.message.deleteFailed"));
  }
}

async function handleTestConnection(row: AiProvider) {
  if (!row.id || testingId.value !== undefined) return;
  testingId.value = row.id;
  try {
    const res = await testAiProviderConnection(row.id);
    if (res.ok) {
      ElMessage.success(
        t("pages.ai_provider.testConnectionSuccess", {
          model: res.model || "-",
          latencyMs: res.latencyMs ?? 0,
        }),
      );
    } else {
      ElMessage.error(
        t("pages.ai_provider.testConnectionFailed", {
          error: res.errorMessage || "-",
        }),
      );
    }
  } catch (error) {
    console.error("test ai provider connection failed:", error);
    ElMessage.error(
      error instanceof Error
        ? error.message
        : t("pages.ai_provider.testConnectionError"),
    );
  } finally {
    testingId.value = undefined;
  }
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
