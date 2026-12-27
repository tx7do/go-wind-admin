<template>
  <ElDialog
    :model-value="visible"
    :title="t('pages.ai_knowledge.docsTitle', { name: base?.name || '' })"
    width="720px"
    destroy-on-close
    :close-on-click-modal="false"
    @update:model-value="(v: boolean) => emit('update:visible', v)"
    @closed="resetForm"
  >
    <!-- 上传区：冷海蓝卡片，清晰间距 -->
    <div class="mb-4 flex flex-col gap-2.5 rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
      <ElInput
        v-model="docName"
        :placeholder="t('pages.ai_knowledge.docNamePlaceholder')"
        clearable
        maxlength="100"
      />
      <ElInput
        v-model="docContent"
        type="textarea"
        :autosize="{ minRows: 4, maxRows: 8 }"
        resize="none"
        :placeholder="t('pages.ai_knowledge.docContentPlaceholder')"
        maxlength="50000"
        show-word-limit
      />
      <div class="mt-1 flex flex-wrap items-center gap-2">
        <ElButton
          type="primary"
          :loading="uploading"
          :disabled="!docName.trim() || !docContent.trim()"
          @click="handleUpload"
        >
          <Icon icon="lucide:upload" class="mr-1" />
          {{ t("pages.ai_knowledge.upload") }}
        </ElButton>
      </div>
    </div>

    <!-- 文档列表卡片 -->
    <div class="overflow-hidden rounded-lg border border-slate-200 dark:border-[#243247]">
      <div class="flex items-center justify-between border-b border-slate-200 bg-slate-50/70 px-3.5 py-2 text-xs font-medium text-slate-600 dark:border-[#243247] dark:bg-[#0f172a]/70 dark:text-slate-300">
        <span>{{ t("pages.ai_knowledge.docs") }}</span>
        <span class="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] tabular-nums text-slate-500 dark:text-slate-400">
          {{ docs.length }}
        </span>
      </div>
      <ElTable
        class="docs-table"
        :data="docs"
        size="small"
        max-height="280"
        v-loading="loading"
        :empty-text="t('pages.ai_knowledge.noDocs')"
      >
        <ElTableColumn prop="name" :label="t('pages.ai_knowledge.docName')" show-overflow-tooltip />
        <ElTableColumn prop="status" :label="t('pages.ai_knowledge.docStatus')" width="96">
          <template #default="{ row }">
            <ElTag :type="getStatusTagType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn
          prop="chunkCount"
          :label="t('pages.ai_knowledge.docChunks')"
          width="84"
          align="right"
        >
          <template #default="{ row }">
            <span class="font-mono text-xs tabular-nums">{{ row.chunkCount ?? 0 }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="t('pages.ai_knowledge.action')" width="72" align="center">
          <template #default="{ row }">
            <ElPopconfirm
              :title="t('pages.ai_knowledge.deleteDocConfirm')"
              @confirm="handleDelete(row)"
            >
              <!-- EP 2.14 起 Popconfirm 触发器是具名 #reference 插槽，默认插槽被无视（按钮静默消失） -->
              <template #reference>
                <ElButton type="danger" text size="small">
                  <Icon icon="lucide:trash-2" />
                </ElButton>
              </template>
            </ElPopconfirm>
          </template>
        </ElTableColumn>
      </ElTable>
    </div>
  </ElDialog>
</template>

<script lang="ts" setup>
import { ref, watch } from "vue";
import {
  ElButton,
  ElDialog,
  ElInput,
  ElMessage,
  ElPopconfirm,
  ElTable,
  ElTableColumn,
  ElTag,
} from "element-plus";
import { Icon } from "@iconify/vue";
import { useI18n } from "@go-wind/admin-element";
import type { aiservicev1_AiDoc as AiDoc, aiservicev1_AiKnowledgeBase as AiKnowledgeBase } from "@/api/generated/admin/service/v1";
import { deleteAiDoc, fetchListAiDocs, uploadAiDoc } from "@/api/composables";

const props = defineProps<{ visible: boolean; base?: AiKnowledgeBase }>();
const emit = defineEmits<{ "update:visible": [value: boolean] }>();
const { t } = useI18n();

const docs = ref<AiDoc[]>([]);
const loading = ref(false);
const uploading = ref(false);
const docName = ref("");
const docContent = ref("");

function getStatusTagType(status?: string): "success" | "primary" | "danger" {
  const s = status || "FAILED";
  if (s === "READY") return "success";
  if (s === "PENDING" || s === "INDEXING") return "primary";
  return "danger";
}

function getStatusLabel(status?: string): string {
  const s = status || "FAILED";
  const key = `pages.ai_knowledge.docStatusMap.${s}`;
  const translated = t(key);
  return translated === key ? s : translated;
}

function loadDocs() {
  if (!props.base?.id) return;
  loading.value = true;
  fetchListAiDocs(props.base.id)
    .then((res) => {
      docs.value = (res.items || []) as AiDoc[];
    })
    .catch((error: any) => {
      console.error("fetch ai docs failed:", error);
      ElMessage.error(t("pages.ai_knowledge.fetchFailed"));
    })
    .finally(() => {
      loading.value = false;
    });
}

function resetForm() {
  docName.value = "";
  docContent.value = "";
}

watch(
  () => props.visible,
  (v) => {
    if (v) loadDocs();
  },
);

async function handleUpload() {
  if (!props.base?.id || !docName.value.trim() || !docContent.value.trim()) return;
  uploading.value = true;
  try {
    const res = await uploadAiDoc(props.base.id, docName.value.trim(), docContent.value);
    ElMessage.success(t("pages.ai_knowledge.uploadSuccess", { chunks: res.chunkCount ?? 0 }));
    resetForm();
    loadDocs();
  } catch (error: any) {
    console.error("upload ai doc failed:", error);
    ElMessage.error(error?.message || t("pages.ai_knowledge.uploadFailed"));
  } finally {
    uploading.value = false;
  }
}

async function handleDelete(row: AiDoc) {
  if (!props.base?.id) return;
  try {
    await deleteAiDoc(props.base.id, row.id!);
    ElMessage.success(t("pages.ai_knowledge.deleteSuccess"));
    loadDocs();
  } catch (error: any) {
    console.error("delete ai doc failed:", error);
    ElMessage.error(error?.message || t("pages.ai_knowledge.fetchFailed"));
  }
}
</script>

<style>
html.dark .docs-table {
  --el-table-bg-color: #0d1424;
  --el-table-tr-bg-color: #0d1424;
  --el-table-header-bg-color: #10192b;
  --el-table-row-hover-bg-color: #142038;
  --el-table-border-color: #202c40;
  --el-table-header-text-color: #94a3b8;
  --el-table-text-color: #e2e8f0;
  --el-table-expanded-cell-bg-color: #0d1424;
}
html.dark .docs-table .el-table__inner-wrapper::before {
  background-color: #202c40;
}
</style>
