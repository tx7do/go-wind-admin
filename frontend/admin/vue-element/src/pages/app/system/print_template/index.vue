<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @operate="handleOperate"
      @toolbar="handleToolbar"
    >
      <!-- 模板编码 -->
      <template #code="scope: any">
        <div v-if="scope.row.code" class="inline-flex max-w-full min-w-0 items-center justify-center gap-1.5">
          <ElTooltip :content="scope.row.code" placement="top" :show-after="300">
            <span class="min-w-0 truncate font-mono text-xs">{{ scope.row.code }}</span>
          </ElTooltip>
          <ElIcon
            class="shrink-0 cursor-pointer text-[var(--el-color-primary)] opacity-75 hover:opacity-100"
            @click.stop="handleCopyCode(scope.row.code)"
          >
            <CopyDocument />
          </ElIcon>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 绑定资源 -->
      <template #resourceKey="scope: any">
        <span
          v-if="scope.row.resourceKey"
          class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs"
        >
          {{ scope.row.resourceKey }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 纸张尺寸 -->
      <template #paperSize="scope: any">
        <span
          v-if="scope.row.paperSize"
          class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs"
        >
          {{ scope.row.paperSize }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 纸张方向 -->
      <template #orientation="scope: any">
        {{ scope.row.orientation === "landscape" ? $t("pages.printTemplate.landscape") : $t("pages.printTemplate.portrait") }}
      </template>

      <!-- 启用状态 -->
      <template #isEnabled="scope: any">
        <ElTag size="small" round :type="scope.row.isEnabled ? 'success' : 'info'">
          {{ scope.row.isEnabled ? $t("pages.printTemplate.enabledTag") : $t("pages.printTemplate.disabledTag") }}
        </ElTag>
      </template>

      <!-- 内置标记 -->
      <template #isBuiltIn="scope: any">
        <ElTag size="small" effect="plain" round :type="scope.row.isBuiltIn ? 'warning' : 'info'">
          {{ scope.row.isBuiltIn ? $t("pages.printTemplate.builtInTag") : $t("pages.printTemplate.customTag") }}
        </ElTag>
      </template>

      <!-- 操作列（统一 icon + text + Popconfirm） -->
      <template #action="scope: any">
        <div class="inline-flex items-center gap-2">
          <ElButton link type="primary" size="small" :icon="Edit" @click="handleEdit(scope.row)">
            {{ $t("common.button.edit") }}
          </ElButton>
          <ElButton link type="primary" size="small" :icon="CopyDocument" @click="handleCopy(scope.row)">
            {{ $t("common.button.copy") }}
          </ElButton>
          <ElPopconfirm
            v-if="!scope.row.isBuiltIn"
            :title="$t('pages.curd.message.confirmDelete')"
            :confirm-button-text="$t('common.button.confirm')"
            :cancel-button-text="$t('common.button.cancel')"
            @confirm="handleDelete(scope.row)"
          >
            <template #reference>
              <ElButton link type="danger" size="small" :icon="Delete">
                {{ $t("common.button.delete") }}
              </ElButton>
            </template>
          </ElPopconfirm>
        </div>
      </template>
    </ProPage>

    <!-- 设计器对话框（create/edit/copy/ai 四态） -->
    <DesignerDialog ref="designerRef" @success="handleSuccess" />

    <!-- AI 一句话生成（M4-1）：产物确认交给设计器（ai 模式），保存走 Create -->
    <AiGenerateDialog ref="aiDialogRef" @generated="handleAiGenerated" />
  </div>
</template>

<script lang="ts" setup>
import { computed, markRaw, ref } from "vue";
import { ElButton, ElIcon, ElMessage, ElPopconfirm, ElTag, ElTooltip } from "element-plus";
import { CopyDocument, Delete, Edit, Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import DesignerDialog from "./designer-dialog.vue";
import AiGenerateDialog from "./ai-generate-dialog.vue";

import {
  fetchListPrintTemplates,
  useDeletePrintTemplate,
} from "@/api/composables/print_template";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deleteTemplate } = useDeletePrintTemplate();

const pageRef = ref();
const designerRef = ref();
const aiDialogRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.printTemplate.name"),
        field: "name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.printTemplate.code"),
        field: "code",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.printTemplate.resourceKey"),
        field: "resourceKey",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.printTemplate.isEnabled"),
        field: "isEnabled",
        options: [
          { label: $t("pages.printTemplate.enabledTag"), value: true },
          { label: $t("pages.printTemplate.disabledTag"), value: false },
        ],
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.printTemplate.isBuiltIn"),
        field: "isBuiltIn",
        options: [
          { label: $t("pages.printTemplate.builtInTag"), value: true },
          { label: $t("pages.printTemplate.customTag"), value: false },
        ],
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListPrintTemplates(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteTemplate({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "ai-generate",
        label: $t("pages.printTemplate.aiGenerate"),
        icon: "lucide:bot",
      },
      {
        name: "add",
        label: "common.button.add",
        attrs: { type: "primary", icon: markRaw(Plus) },
      },
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: false },
    emptyActionText: "common.button.add",
    columns: [
      { prop: "name", label: $t("pages.printTemplate.name"), minWidth: 190, showOverflow: "title" },
      { prop: "code", label: $t("pages.printTemplate.code"), minWidth: 210, slotName: "code" },
      { prop: "resourceKey", label: $t("pages.printTemplate.resourceKey"), minWidth: 150, slotName: "resourceKey" },
      { prop: "paperSize", label: $t("pages.printTemplate.paperSize"), width: 100, slotName: "paperSize" },
      {
        prop: "orientation",
        label: $t("pages.printTemplate.orientation"),
        width: 100,
        slotName: "orientation",
      },
      {
        prop: "isEnabled",
        label: $t("pages.printTemplate.isEnabled"),
        width: 90,
        slotName: "isEnabled",
      },
      {
        prop: "isBuiltIn",
        label: $t("pages.printTemplate.isBuiltIn"),
        width: 90,
        slotName: "isBuiltIn",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        minWidth: 160,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 220,
        slotName: "action",
      },
    ],
  },
}));

function handleAdd() {
  designerRef.value?.open({ create: true });
}

function handleEdit(row: any) {
  designerRef.value?.open({ row });
}

function handleCopy(row: any) {
  designerRef.value?.open({ copy: true, row });
}

async function handleDelete(row: any) {
  try {
    await deleteTemplate({ id: row.id });
    ElMessage.success($t("common.notification.delete_success"));
    handleSuccess();
  } catch (error: any) {
    console.error("delete print template failed:", error);
    ElMessage.error(error?.message || $t("common.notification.delete_failed"));
  }
}

/** ProPage 对未登记的 tool 按钮名走 operate 透传——copy 在此接设计器（复制派生走新建） */
function handleOperate(data: { name: string; row: any }) {
  if (data.name === "copy") {
    designerRef.value?.open({ copy: true, row: data.row });
  }
  if (data.name === "ai-generate") {
    aiDialogRef.value?.open();
  }
}

/** ProPage 工具栏自定义按钮走 toolbar 透传（operate 是行内按钮的通道） */
function handleToolbar(name: string) {
  if (name === "ai-generate") {
    aiDialogRef.value?.open();
  }
}

/** AI 生成成功：伪模板（payload+基础信息）交给设计器 ai 模式预览确认 */
function handleAiGenerated(template: any) {
  designerRef.value?.open({ ai: true, row: template });
}

function handleSuccess() {
  pageRef.value?.refresh();
}

async function handleCopyCode(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("复制失败", error);
  }
}
</script>
