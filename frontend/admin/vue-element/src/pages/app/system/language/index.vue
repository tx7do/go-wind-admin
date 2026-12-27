<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <!-- 语言代码 -->
      <template #languageCode="scope: any">
        <span
          v-if="scope.row.languageCode"
          class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs"
        >
          {{ scope.row.languageCode }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 是否启用 -->
      <template #isEnabled="scope: any">
        <ElTag size="small" :type="scope.row.isEnabled ? 'success' : 'info'" effect="plain">
          {{ enableBoolToName(scope.row.isEnabled) }}
        </ElTag>
      </template>

      <!-- 是否默认 -->
      <template #isDefault="scope: any">
        <ElTag v-if="scope.row.isDefault" size="small" type="primary" effect="plain">
          {{ enableBoolToName(scope.row.isDefault) }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 排序 -->
      <template #sortOrder="scope: any">
        <span class="font-mono tabular-nums">{{ scope.row.sortOrder ?? "-" }}</span>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <LanguageDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import { ElTag } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import LanguageDrawer from "./language-drawer.vue";

import { enableBoolToName, fetchListLanguages, useDeleteLanguage,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deleteLanguage } = useDeleteLanguage();

const pageRef = ref();
const drawerRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.language.nativeName"),
        field: "nativeName",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.language.languageName"),
        field: "languageName",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.language.languageCode"),
        field: "languageCode",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.language.isEnabled"),
        field: "isEnabled",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: [
          { label: $t("common.status.enabled"), value: true },
          { label: $t("common.status.disabled"), value: false },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListLanguages(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
          orderBy: ["sortOrder"],
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteLanguage({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: "common.button.add",
        icon: "plus",
        attrs: { type: "primary" },
      },
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "nativeName",
        label: $t("pages.language.nativeName"),
        minWidth: 140,
        fixed: "left",
        align: "left",
      },
      {
        prop: "languageName",
        label: $t("pages.language.languageName"),
        minWidth: 150,
        align: "left",
      },
      {
        prop: "languageCode",
        label: $t("pages.language.languageCode"),
        minWidth: 140,
        slotName: "languageCode",
      },
      {
        prop: "isEnabled",
        label: $t("pages.language.isEnabled"),
        width: 100,
        slotName: "isEnabled",
      },
      {
        prop: "isDefault",
        label: $t("pages.language.isDefault"),
        width: 100,
        slotName: "isDefault",
      },
      {
        prop: "sortOrder",
        label: $t("common.table.sortOrder"),
        width: 90,
        align: "right",
        slotName: "sortOrder",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        minWidth: 180,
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
