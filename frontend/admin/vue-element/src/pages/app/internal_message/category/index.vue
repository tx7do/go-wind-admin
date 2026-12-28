<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <!-- 分类名称 -->
      <template #name="scope: any">
        <span v-if="scope.row.name" class="font-medium">{{ scope.row.name }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 分类编码（冷海军蓝等宽可复制徽标） -->
      <template #code="scope: any">
        <button
          v-if="scope.row.code"
          type="button"
          class="inline-flex max-w-full cursor-pointer items-center gap-1 rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 transition-colors hover:border-slate-300 hover:bg-slate-100 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300 dark:hover:border-[#3b4f6e] dark:hover:bg-[#1a263b]"
          :title="$t('common.button.copy')"
          @click.stop="handleCopyCode(scope.row.code)"
        >
          <span class="truncate">{{ scope.row.code }}</span>
          <ElIcon :size="12" class="flex-shrink-0 text-slate-400 dark:text-slate-500">
            <CopyDocument />
          </ElIcon>
        </button>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 排序 -->
      <template #sortOrder="scope: any">
        <span class="font-mono text-xs tabular-nums">{{ scope.row.sortOrder ?? 0 }}</span>
      </template>

      <!-- 状态 -->
      <template #isEnabled="scope: any">
        <ElTag
          v-if="scope.row.isEnabled !== undefined && scope.row.isEnabled !== null"
          size="small"
          :type="scope.row.isEnabled ? 'success' : 'info'"
          effect="plain"
        >
          {{ enableBoolToName(scope.row.isEnabled) }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 创建时间 -->
      <template #createdAt="scope: any">
        <span v-if="scope.row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(scope.row.createdAt).format("YYYY-MM-DD HH:mm:ss") }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 备注 -->
      <template #remark="scope: any">
        <span v-if="scope.row.remark">{{ scope.row.remark }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
    </ProPage>

    <!-- 抽屉 -->
    <InternalMessageCategoryDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElIcon, ElMessage, ElTag } from "element-plus";
import { CopyDocument, Plus } from "@element-plus/icons-vue";
import dayjs from "dayjs";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";

import {
  enableBoolList,
  enableBoolToName,
  fetchListMessageCategories,
  useDeleteMessageCategory,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

import InternalMessageCategoryDrawer from "./internal-message-category-drawer.vue";

const { mutateAsync: deleteMessageCategory } = useDeleteMessageCategory();

const pageRef = ref();
const drawerRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.internal_message_category.name"),
        field: "name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.internal_message_category.code"),
        field: "code",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("common.table.status"),
        field: "isEnabled",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: enableBoolList.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListMessageCategories(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteMessageCategory({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: $t("common.button.add"),
        attrs: { type: "primary", plain: false, icon: Plus },
      } as ToolsButton,
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    pagination: false,
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "name",
        label: $t("pages.internal_message_category.name"),
        minWidth: 150,
        showOverflowTooltip: true,
        slotName: "name",
      },
      {
        prop: "code",
        label: $t("pages.internal_message_category.code"),
        minWidth: 220,
        showOverflowTooltip: true,
        slotName: "code",
      },
      {
        prop: "sortOrder",
        label: $t("common.table.sortOrder"),
        width: 72,
        align: "right",
        slotName: "sortOrder",
      },
      {
        prop: "isEnabled",
        label: $t("common.table.status"),
        width: 95,
        slotName: "isEnabled",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        width: 168,
        slotName: "createdAt",
      },
      {
        prop: "remark",
        label: $t("common.table.remark"),
        minWidth: 150,
        showOverflowTooltip: true,
        slotName: "remark",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 150,
        cellType: "tool",
        buttons: [
          { name: "edit", label: $t("common.button.edit"), icon: "lucide:pen-line" },
          {
            name: "delete",
            label: $t("common.button.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" },
          },
        ],
      },
    ],
  },
}));

async function handleCopyCode(code: string) {
  try {
    await navigator.clipboard.writeText(code);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("Failed to copy category code:", error);
  }
}

function handleAdd() {
  drawerRef.value?.open();
}

function handleEdit(row: any) {
  drawerRef.value?.open(row);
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
