<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <!-- 目标用户ID -->
      <template #targetId="scope: any">
        <span v-if="scope.row.targetId" class="font-mono text-xs tabular-nums">
          {{ scope.row.targetId }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 策略类型 -->
      <template #type="scope: any">
        <ElTag size="small" round :type="loginPolicyTypeToType(scope.row.type)">
          {{ loginPolicyTypeToName(scope.row.type) }}
        </ElTag>
      </template>

      <!-- 策略方法 -->
      <template #method="scope: any">
        <ElTag size="small" round :type="loginPolicyMethodToType(scope.row.method)">
          {{ loginPolicyMethodToName(scope.row.method) }}
        </ElTag>
      </template>

      <!-- 策略值 -->
      <template #value="scope: any">
        <div v-if="scope.row.value" class="flex min-w-0 items-center gap-1.5">
          <ElTooltip :content="scope.row.value" placement="top" :show-after="300">
            <span class="truncate font-mono text-xs">{{ scope.row.value }}</span>
          </ElTooltip>
          <ElIcon
            class="shrink-0 cursor-pointer text-[var(--el-color-primary)] opacity-75 hover:opacity-100"
            @click.stop="handleCopy(scope.row.value)"
          >
            <CopyDocument />
          </ElIcon>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <LoginPolicyDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import { ElIcon, ElMessage, ElTag, ElTooltip } from "element-plus";
import { CopyDocument } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import LoginPolicyDrawer from "./login-policy-drawer.vue";

import {
  loginPolicyMethodList,
  loginPolicyMethodToType,
  loginPolicyMethodToName,
  loginPolicyTypeList,
  loginPolicyTypeToType,
  loginPolicyTypeToName,
  fetchListLoginPolicies,
  useDeleteLoginPolicy,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deleteLoginPolicy } = useDeleteLoginPolicy();

const pageRef = ref();
const drawerRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "select",
        label: $t("pages.login_policy.type"),
        field: "type",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
          filterable: true,
        },
        options: loginPolicyTypeList.value,
      },
      {
        type: "select",
        label: $t("pages.login_policy.method"),
        field: "method",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
          filterable: true,
        },
        options: loginPolicyMethodList.value,
      },
      {
        type: "input",
        label: $t("pages.login_policy.value"),
        field: "value",
        attrs: {
          placeholder: $t("common.placeholder.input"),
          clearable: true,
        },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListLoginPolicies(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteLoginPolicy({ id: ids as any });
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
        prop: "targetId",
        label: $t("pages.login_policy.targetId"),
        width: 110,
        align: "right",
        slotName: "targetId",
      },
      {
        prop: "type",
        label: $t("pages.login_policy.type"),
        width: 100,
        slotName: "type",
      },
      {
        prop: "method",
        label: $t("pages.login_policy.method"),
        width: 100,
        slotName: "method",
      },
      {
        prop: "value",
        label: $t("pages.login_policy.value"),
        minWidth: 220,
        slotName: "value",
      },
      { prop: "reason", label: $t("pages.login_policy.reason"), minWidth: 150 },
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
  drawerRef.value?.open();
}

function handleEdit(row: any) {
  drawerRef.value?.open(row);
}

function handleSuccess() {
  pageRef.value?.refresh();
}

async function handleCopy(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("复制失败", error);
  }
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
