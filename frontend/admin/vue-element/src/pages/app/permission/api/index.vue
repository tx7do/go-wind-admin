<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @toolbar="handleToolbar"
    >
      <!-- 描述 -->
      <template #description="scope: any">
        <span v-if="scope.row.description">{{ scope.row.description }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 接口路径（冷海军蓝等宽可复制徽标） -->
      <template #path="scope: any">
        <button
          v-if="scope.row.path"
          type="button"
          class="inline-flex max-w-full cursor-pointer items-center gap-1 rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 transition-colors hover:border-slate-300 hover:bg-slate-100 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300 dark:hover:border-[#3b4f6e] dark:hover:bg-[#1a263b]"
          :title="$t('common.button.copy')"
          @click.stop="handleCopyPath(scope.row.path)"
        >
          <span class="truncate">{{ scope.row.path }}</span>
          <ElIcon :size="12" class="flex-shrink-0 text-slate-400 dark:text-slate-500">
            <CopyDocument />
          </ElIcon>
        </button>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 请求方法 -->
      <template #method="scope: any">
        <ElTag
          v-if="scope.row.method"
          size="small"
          :type="httpMethodTagTypeMap[scope.row.method] || 'info'"
          class="font-mono text-[11px]"
        >
          {{ scope.row.method }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 模块 -->
      <template #module="scope: any">
        <span
          v-if="scope.row.module"
          class="font-mono text-xs text-slate-500 dark:text-slate-400"
        >
          {{ scope.row.module }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 模块描述 -->
      <template #moduleDescription="scope: any">
        <span v-if="scope.row.moduleDescription">{{ scope.row.moduleDescription }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 创建时间 -->
      <template #createdAt="scope: any">
        <span v-if="scope.row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(scope.row.createdAt).format("YYYY-MM-DD HH:mm:ss") }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <ApiDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import { ElIcon, ElMessage, ElMessageBox, ElTag } from "element-plus";
import { CopyDocument, Plus } from "@element-plus/icons-vue";
import dayjs from "dayjs";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import ApiDrawer from "./api-drawer.vue";

import {
  methodList,
  httpMethodTagTypeMap,
  fetchListApis,
  useDeleteApi,
  useSyncApisApi,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deleteApi } = useDeleteApi();
const { mutateAsync: syncApis } = useSyncApisApi();

const pageRef = ref();
const drawerRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("common.table.description"),
        field: "description",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.api.method"),
        field: "method",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
          filterable: true,
        },
        options: methodList,
      },
      {
        type: "input",
        label: $t("pages.api.module"),
        field: "module",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.api.path"),
        field: "path",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListApis(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
          orderBy: ["path"],
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteApi({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "sync",
        label: $t("pages.api.button.sync"),
        attrs: { type: "warning", plain: true, icon: "refresh" },
      } as ToolsButton,
      {
        name: "add",
        label: $t("common.button.add"),
        attrs: { type: "primary", plain: false, icon: Plus },
      } as ToolsButton,
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "description",
        label: $t("common.table.description"),
        minWidth: 150,
        showOverflowTooltip: true,
        slotName: "description",
      },
      {
        prop: "path",
        label: $t("pages.api.path"),
        minWidth: 300,
        showOverflowTooltip: true,
        slotName: "path",
      },
      {
        prop: "method",
        label: $t("pages.api.method"),
        width: 100,
        slotName: "method",
      },
      {
        prop: "module",
        label: $t("pages.api.module"),
        minWidth: 120,
        showOverflowTooltip: true,
        slotName: "module",
      },
      {
        prop: "moduleDescription",
        label: $t("pages.api.moduleDescription"),
        minWidth: 150,
        showOverflowTooltip: true,
        slotName: "moduleDescription",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        minWidth: 168,
        slotName: "createdAt",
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

async function handleCopyPath(path: string) {
  try {
    await navigator.clipboard.writeText(path);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("Failed to copy API path:", error);
  }
}

function handleAdd() {
  drawerRef.value?.open();
}

function handleEdit(row: any) {
  drawerRef.value?.open({ create: false, row });
}

function handleToolbar(name: string) {
  if (name === "sync") {
    ElMessageBox.confirm(
      $t("common.confirm.do_you_want_sync", { moduleName: $t("pages.api.moduleName") }),
      $t("common.title.confirm"),
      {
        confirmButtonText: $t("common.button.confirm"),
        cancelButtonText: $t("common.button.cancel"),
        type: "warning",
      }
    ).then(async () => {
      try {
        await syncApis();
        ElMessage.success($t("pages.api.notification.sync_success"));
        pageRef.value?.refresh();
      } catch (error) {
        console.error("同步接口失败", error);
        ElMessage.error($t("pages.api.notification.sync_failed"));
      }
    });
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
