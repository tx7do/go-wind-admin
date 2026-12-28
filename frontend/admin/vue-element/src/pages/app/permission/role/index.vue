<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <!-- 名称 -->
      <template #name="scope: any">
        <span v-if="scope.row.name" class="font-medium">{{ scope.row.name }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 编码（冷海军蓝等宽可复制徽标） -->
      <template #code="scope: any">
        <button
          v-if="scope.row.code"
          type="button"
          class="inline-flex cursor-pointer items-center gap-1 rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 transition-colors hover:border-slate-300 hover:bg-slate-100 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300 dark:hover:border-[#3b4f6e] dark:hover:bg-[#1a263b]"
          :title="$t('common.button.copy')"
          @click.stop="handleCopyCode(scope.row.code)"
        >
          <span>{{ scope.row.code }}</span>
          <ElIcon :size="12" class="text-slate-400 dark:text-slate-500">
            <CopyDocument />
          </ElIcon>
        </button>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 上级角色 -->
      <template #parentName="scope: any">
        <span v-if="scope.row.parentName">{{ scope.row.parentName }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 所属租户 -->
      <template #tenantName="scope: any">
        <span v-if="scope.row.tenantName">{{ scope.row.tenantName }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 状态 -->
      <template #status="scope: any">
        <ElTag
          v-if="scope.row.status"
          size="small"
          effect="plain"
          round
          :type="statusToType(scope.row.status)"
        >
          {{ statusToName(scope.row.status) }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 数据权限范围 -->
      <template #dataScope="scope: any">
        <ElTag
          v-if="hasDataScope(scope.row.dataScope)"
          size="small"
          round
          :type="dataScopeToType(scope.row.dataScope)"
        >
          {{ roleDataScopeToName(scope.row.dataScope) }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 描述 -->
      <template #description="scope: any">
        <span v-if="scope.row.description">{{ scope.row.description }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 创建时间 -->
      <template #createdAt="scope: any">
        <span v-if="scope.row.createdAt" class="font-mono text-xs tabular-nums">
          {{ formatDateTime(scope.row.createdAt) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <RoleDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import dayjs from "dayjs";
import { ElIcon, ElMessage, ElTag } from "element-plus";
import { CopyDocument, Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import type { ProFormField } from "@/components/Pro/ProForm/types";
import RoleDrawer from "./role-drawer.vue";

import {
  statusList,
  statusToType,
  statusToName,
  dataScopeToType,
  roleDataScopeToName,
  fetchListRoles,
  useDeleteRole,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t, useAppUserStore } from "@go-wind/admin-element";

const { mutateAsync: deleteRole } = useDeleteRole();

// 角色值（code）仅平台管理员可见/可搜——其余用户的角色码由系统生成，
// 页面不再展示与维护（issue #14）。
const userStore = useAppUserStore();
const isPlatformAdmin = computed(() =>
  (userStore.userInfo?.roles ?? []).includes("platform:admin"),
);

const pageRef = ref();
const drawerRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.role.name"),
        field: "name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      ...(isPlatformAdmin.value
        ? [
            {
              type: "input",
              label: $t("pages.role.code"),
              field: "code",
              attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
            },
          ] satisfies ProFormField[]
        : []),
      {
        type: "select",
        label: $t("common.table.status"),
        field: "status",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: statusList.value,
      },
      ],
    },

  table: {
    exportFilename: "roles",
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListRoles(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteRole({ id: ids as any });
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
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "name",
        label: $t("pages.role.name"),
        minWidth: 160,
        align: "left",
        slotName: "name",
      },
      ...(isPlatformAdmin.value
        ? [{ prop: "code", label: $t("pages.role.code"), minWidth: 220, slotName: "code" }]
        : []),
      {
        prop: "parentName",
        label: $t("pages.role.parentName"),
        minWidth: 130,
        slotName: "parentName",
      },
      {
        prop: "tenantName",
        label: $t("pages.role.tenantName"),
        minWidth: 140,
        slotName: "tenantName",
      },
      {
        prop: "status",
        label: $t("common.table.status"),
        minWidth: 90,
        slotName: "status",
      },
      {
        prop: "dataScope",
        label: $t("pages.role.dataScope"),
        minWidth: 120,
        slotName: "dataScope",
      },
      {
        prop: "description",
        label: $t("common.table.description"),
        minWidth: 200,
        align: "left",
        showOverflowTooltip: true,
        slotName: "description",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        width: 168,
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

function hasDataScope(value: unknown): boolean {
  return (
    typeof value === "string" &&
    value.length > 0 &&
    value !== "UNSPECIFIED" &&
    value !== "DATA_SCOPE_UNSPECIFIED"
  );
}

function formatDateTime(value: any): string {
  return value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "-";
}

async function handleCopyCode(code: string) {
  try {
    await navigator.clipboard.writeText(code);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("Failed to copy role code:", error);
  }
}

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
