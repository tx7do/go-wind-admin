<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <!-- 参数键名 -->
      <template #key="scope: any">
        <div v-if="scope.row.key" class="flex items-center gap-1 min-w-0">
          <ElTooltip :content="scope.row.key" placement="top" :show-after="300">
            <span class="font-mono text-xs truncate">{{ scope.row.key }}</span>
          </ElTooltip>
          <ElButton
            link
            type="primary"
            class="shrink-0 !p-0.5 !h-auto"
            @click.stop="handleCopyKey(scope.row.key)"
          >
            <ElIcon :size="13"><CopyDocument /></ElIcon>
          </ElButton>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 参数键值 -->
      <template #value="scope: any">
        <ElTooltip
          v-if="scope.row.value !== undefined && scope.row.value !== ''"
          :content="String(scope.row.value)"
          placement="top"
          :show-after="300"
        >
          <span class="font-mono text-xs truncate block">{{ scope.row.value }}</span>
        </ElTooltip>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 值类型 -->
      <template #valueType="scope: any">
        <ElTag size="small" round :type="configValueTypeToType(scope.row.valueType)">
          {{ configValueTypeToName(scope.row.valueType) }}
        </ElTag>
      </template>

      <!-- 内置参数 -->
      <template #isBuiltIn="scope: any">
        <ElTag size="small" effect="plain" round :type="scope.row.isBuiltIn ? 'warning' : 'info'">
          {{ scope.row.isBuiltIn ? $t("pages.config.builtInTag") : $t("pages.config.customTag") }}
        </ElTag>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <ConfigDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElButton, ElIcon, ElMessage, ElTag, ElTooltip } from "element-plus";
import { CopyDocument, Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import ConfigDrawer from "./config-drawer.vue";

import {
  configValueTypeList,
  configValueTypeToType,
  configValueTypeToName,
  fetchListConfigs,
  useDeleteConfig,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deleteConfig } = useDeleteConfig();

const pageRef = ref();
const drawerRef = ref();

async function handleCopyKey(value: string) {
  if (!value) return;
  try {
    await navigator.clipboard.writeText(value);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("[ConfigManagement] 复制参数键名失败:", error);
  }
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.config.name"),
        field: "name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.config.key"),
        field: "key",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.config.valueType"),
        field: "valueType",
        options: configValueTypeList.value,
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.config.isBuiltIn"),
        field: "isBuiltIn",
        options: [
          { label: $t("pages.config.builtInTag"), value: true },
          { label: $t("pages.config.customTag"), value: false },
        ],
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListConfigs(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteConfig({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: "common.button.add",
        attrs: { type: "primary", icon: Plus },
      },
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    emptyActionText: "common.button.add",
    columns: [
      {
        prop: "name",
        label: $t("pages.config.name"),
        minWidth: 260,
        showOverflowTooltip: true,
      },
      {
        prop: "key",
        label: $t("pages.config.key"),
        minWidth: 230,
        slotName: "key",
      },
      {
        prop: "value",
        label: $t("pages.config.value"),
        minWidth: 180,
        slotName: "value",
      },
      {
        prop: "valueType",
        label: $t("pages.config.valueType"),
        minWidth: 100,
        slotName: "valueType",
      },
      {
        prop: "isBuiltIn",
        label: $t("pages.config.isBuiltIn"),
        minWidth: 100,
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

function handleAdd() {
  drawerRef.value?.open({ create: true });
}

function handleEdit(row: any) {
  drawerRef.value?.open({ create: false, row });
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
