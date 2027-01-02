<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @row-click="handleRowClick"
    >
      <!-- 左侧标题 -->
      <template #toolbar-left>
        <span class="text-sm font-medium">{{ $t("pages.dict.dictTypeList") }}</span>
      </template>
      <!-- 类型编码 -->
      <template #typeCode="scope: any">
        <span class="font-mono text-xs">{{ scope.row.typeCode || "-" }}</span>
      </template>
      <!-- 启用状态 -->
      <template #isEnabled="scope: any">
        <ElTag size="small" :type="scope.row.isEnabled ? 'success' : 'info'" effect="plain">
          {{ enableBoolToName(scope.row.isEnabled) }}
        </ElTag>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <DictTypeDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import { ElTag } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import DictTypeDrawer from "./dict-type-drawer.vue";

import {
  enableBoolToName,
  useDeleteDictType,
} from "@/api/composables";
import { $t } from "@go-wind/admin-element";
import { useDictViewStore } from "@/pages/app/system/dict/dict-view.state";

const { mutateAsync: deleteDictType } = useDeleteDictType();
const dictViewStore = useDictViewStore();

const pageRef = ref();
const drawerRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.dict.typeName"),
        field: "type_name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.dict.typeCode"),
        field: "type_code",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("common.table.status"),
        field: "isEnabled",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: [
          { value: true, label: $t("enum.enable.true") },
          { value: false, label: $t("enum.enable.false") },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await dictViewStore.fetchTypeList(page || 1, pageSize || 10, queryParams);
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteDictType({ ids: [ids] as any });
    },
    toolbar: [],
    toolbarRight: ["add"],
    defaultToolbar: ["refresh"],
    tableAttrs: {
      border: true,
      stripe: false,
      "show-overflow": "title",
      "show-header-overflow": "title",
      "row-class-name": ({ row }: any) =>
        row?.id && String(row.id) === String(dictViewStore.currentTypeId)
          ? "is-selected-dict-row"
          : "",
    },
    // 左栏分栏主表：内容列不设宽度（均分贴合容器防横向溢出），仅操作列定宽
    columns: [
      {
        prop: "typeName",
        label: $t("pages.dict.typeName"),
        align: "left",
      },
      {
        prop: "typeCode",
        label: $t("pages.dict.typeCode"),
        align: "left",
        slotName: "typeCode",
      },
      {
        prop: "isEnabled",
        label: $t("common.table.status"),
        slotName: "isEnabled",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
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

// 行点击联动 - 切换字典类型时刷新字典项列表
function handleRowClick(row: any) {
  if (row?.id) {
    dictViewStore.setCurrentTypeId(row.id, row);
  }
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;

  :deep(.vxe-body--row.is-selected-dict-row) {
    background-color: color-mix(
      in srgb,
      var(--el-color-primary) 12%,
      var(--el-bg-color)
    ) !important;

    > td:first-child {
      box-shadow: inset 3px 0 0 var(--el-color-primary);
    }
  }
}
</style>
