<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <!-- 右侧标题（当前选中字典类型） -->
      <template #toolbar-left>
        <div v-if="dictViewStore.currentType" class="flex items-center gap-2">
          <span class="text-sm font-medium">{{ dictViewStore.currentType.typeName }}</span>
          <span
            v-if="dictViewStore.currentType.typeCode"
            class="rounded bg-[var(--el-color-primary-light-9)] px-1.5 py-0.5 font-mono text-xs text-[var(--el-color-primary)]"
          >
            {{ dictViewStore.currentType.typeCode }}
          </span>
        </div>
        <span v-else class="text-sm font-medium">{{ $t("pages.dict.dictEntryList") }}</span>
      </template>
      <!-- 条目值 -->
      <template #entryValue="scope: any">
        <span class="font-mono text-xs">{{ scope.row.entryValue || "-" }}</span>
      </template>
      <!-- 数值 -->
      <template #numericValue="scope: any">
        <span class="font-mono tabular-nums">{{ scope.row.numericValue ?? "-" }}</span>
      </template>
      <!-- 排序 -->
      <template #sortOrder="scope: any">
        <span class="font-mono tabular-nums">{{ scope.row.sortOrder ?? "-" }}</span>
      </template>
      <!-- 启用状态 -->
      <template #isEnabled="scope: any">
        <ElTag size="small" :type="scope.row.isEnabled ? 'success' : 'info'" effect="plain">
          {{ enableBoolToName(scope.row.isEnabled) }}
        </ElTag>
      </template>
      <!-- 标签（多语言） -->
      <template #entryLabel="scope: any">
        {{ getEntryLabel(scope.row) }}
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <DictEntryDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, watch, onMounted } from "vue";
import { ElTag } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import DictEntryDrawer from "./dict-entry-drawer.vue";

import {
  enableBoolToName,
  useDeleteDictEntry,
} from "@/api/composables";
import { $t } from "@go-wind/admin-element";
import { getEntryLabel, useDictViewStore } from "@/pages/app/system/dict/dict-view.state";

const { mutateAsync: deleteDictEntry } = useDeleteDictEntry();
const dictViewStore = useDictViewStore();

const pageRef = ref();
const drawerRef = ref();

// 监听字典类型切换,自动刷新字典项列表
watch(
  () => dictViewStore.needReloadEntryList,
  (needReload) => {
    if (needReload && pageRef.value) {
      pageRef.value.refresh();
      dictViewStore.needReloadEntryList = false;
    }
  }
);

// 初始化时加载一次
onMounted(() => {
  if (dictViewStore.currentTypeId) {
    dictViewStore.needReloadEntryList = true;
  }
});

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.dict.entryLabel"),
        field: "entry_label",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.dict.entryValue"),
        field: "entry_value",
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
      const result = await dictViewStore.fetchEntryList(
        dictViewStore.currentTypeId,
        page || 1,
        pageSize || 10,
        queryParams
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteDictEntry({ ids: [ids] as any });
    },
    toolbar: [],
    toolbarRight: ["add"],
    defaultToolbar: ["refresh"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "entryLabel",
        label: $t("pages.dict.entryLabel"),
        minWidth: 95,
        slotName: "entryLabel",
        align: "left",
      },
      {
        prop: "entryValue",
        label: $t("pages.dict.entryValue"),
        minWidth: 95,
        slotName: "entryValue",
        align: "left",
      },
      {
        prop: "numericValue",
        label: $t("pages.dict.numericValue"),
        minWidth: 95,
        slotName: "numericValue",
        align: "right",
      },
      {
        prop: "sortOrder",
        label: $t("common.table.sortOrder"),
        width: 95,
        slotName: "sortOrder",
        align: "right",
      },
      {
        prop: "isEnabled",
        label: $t("common.table.status"),
        width: 95,
        slotName: "isEnabled",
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
