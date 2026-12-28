<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @operate="handleOperate"
      @toolbar="handleToolbarEvent"
    >
      <!-- 用户名 -->
      <template #username="scope: any">
        <button
          v-if="scope.row.username"
          type="button"
          class="cursor-pointer border-0 bg-transparent p-0 font-mono text-xs font-medium text-blue-600 transition-colors hover:underline dark:text-blue-400"
          @click="router.push(`/opm/users/detail/${scope.row.id}`)"
        >
          {{ scope.row.username }}
        </button>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 姓名 -->
      <template #realname="scope: any">
        <span v-if="scope.row.realname">{{ scope.row.realname }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 昵称 -->
      <template #nickname="scope: any">
        <span v-if="scope.row.nickname">{{ scope.row.nickname }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 邮箱 -->
      <template #email="scope: any">
        <span v-if="scope.row.email" class="font-mono text-xs">
          {{ scope.row.email }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 手机号 -->
      <template #mobile="scope: any">
        <span v-if="scope.row.mobile" class="font-mono text-xs tabular-nums">
          {{ scope.row.mobile }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 状态 -->
      <template #status="scope: any">
        <ElTag
          v-if="scope.row.status"
          size="small"
          effect="plain"
          round
          :type="userStatusToType(scope.row.status)"
        >
          {{ userStatusToName(scope.row.status) }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 角色 -->
      <template #roleNames="scope: any">
        <div v-if="scope.row.roleNames && scope.row.roleNames.length > 0" class="flex flex-wrap gap-1">
          <ElTag
            v-for="role in scope.row.roleNames"
            :key="role"
            size="small"
            type="warning"
            effect="light"
            class="!m-0"
          >
            {{ role }}
          </ElTag>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 组织 -->
      <template #orgUnitNames="scope: any">
        <div
          v-if="scope.row.orgUnitNames && scope.row.orgUnitNames.length > 0"
          class="flex flex-wrap gap-1"
        >
          <ElTag
            v-for="orgUnit in scope.row.orgUnitNames"
            :key="orgUnit"
            size="small"
            type="info"
            effect="light"
            class="!m-0"
          >
            {{ orgUnit }}
          </ElTag>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 职位 -->
      <template #positionNames="scope: any">
        <div
          v-if="scope.row.positionNames && scope.row.positionNames.length > 0"
          class="flex flex-wrap gap-1"
        >
          <ElTag
            v-for="position in scope.row.positionNames"
            :key="position"
            size="small"
            type="primary"
            effect="light"
            class="!m-0"
          >
            {{ position }}
          </ElTag>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 最近登录时间 -->
      <template #lastLoginAt="scope: any">
        <span v-if="scope.row.lastLoginAt" class="font-mono text-xs tabular-nums">
          {{ formatDateTime(scope.row.lastLoginAt) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 创建时间 -->
      <template #createdAt="scope: any">
        <span v-if="scope.row.createdAt" class="font-mono text-xs tabular-nums">
          {{ formatDateTime(scope.row.createdAt) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <!-- 备注 -->
      <template #remark="scope: any">
        <span v-if="scope.row.remark">{{ scope.row.remark }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
    </ProPage>

    <!-- 行打印定式：模板按 resourceKey 匹配，无绑定回退通用模板 -->
    <PrintTemplatePrint ref="printRef" />

    <!-- 新增/编辑抽屉 -->
    <UserDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from "vue";
import dayjs from "dayjs";
import { ElMessage, ElMessageBox, ElNotification, ElTag } from "element-plus";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import PrintTemplatePrint from "@/components/PrintTemplatePrint.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import type { ProFormField } from "@/components/Pro/ProForm/types";
import type { ProTableColumn } from "@/components/Pro/ProTable/types";
import UserDrawer from "./user-drawer.vue";

import {
  disableMfa,
  fetchListPositions,
  fetchListRoles,
  userStatusList,
  userStatusToType,
  userStatusToName,
  useDeleteUser,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";
import { parseResourceHiddenFields } from "@go-wind/admin-element";
import { router } from "@/router";
import { useUserViewStore } from "./user-view.state";
import { useAccessStore, useAppUserStore } from '@go-wind/admin-element';

const { mutateAsync: deleteUser } = useDeleteUser();
const userViewStore = useUserViewStore();

const pageRef = ref();
const printRef = ref();
const drawerRef = ref();
const roleOptions = ref<{ label: string; value: string }[]>([]);
const positionOptions = ref<{ label: string; value: string }[]>([]);

async function loadFilterOptions(tenantId?: string | number) {
  const isTenant = tenantId != null && String(tenantId) !== "" && String(tenantId) !== "0";
  try {
    const res = await fetchListRoles(
      new PaginationQuery({
        paging: { page: 1, pageSize: 200 },
        formValues: isTenant
          ? { status: "ON", type: "TENANT", tenant_id: tenantId }
          : { status: "ON", type: "SYSTEM" },
      })
    );
    roleOptions.value = (res.items || []).map((item: any) => ({
      label: item.name || item.code || String(item.id),
      value: String(item.id),
    }));
  } catch (err) {
    console.error("Failed to load role options for user search:", err);
    roleOptions.value = [];
  }

  try {
    const res = await fetchListPositions(
      new PaginationQuery({
        paging: { page: 1, pageSize: 200 },
        formValues: isTenant ? { status: "ON", tenant_id: tenantId } : { status: "ON" },
      })
    );
    positionOptions.value = (res.items || []).map((item: any) => ({
      label: item.name || item.code || String(item.id),
      value: String(item.id),
    }));
  } catch (err) {
    console.error("Failed to load position options for user search:", err);
    positionOptions.value = [];
  }
}

watch(
  () => userViewStore.currentTenantId,
  (tenantId) => {
    loadFilterOptions(tenantId);
  },
  { immediate: true }
);

// 监听组织和租户变化，重新加载数据
watch(
  () => [userViewStore.currentOrgUnitId, userViewStore.currentTenantId],
  () => {
    pageRef.value?.refresh();
  }
);

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: ([
      {
        type: "input",
        label: $t("pages.user.form.username"),
        field: "username",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.user.form.realname"),
        field: "realname",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.user.form.nickname"),
        field: "nickname",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.user.form.email"),
        field: "email",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.user.form.mobile"),
        field: "mobile",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.user.table.roleId"),
        field: "role_id",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true, filterable: true },
        options: roleOptions.value,
      },
      {
        type: "select",
        label: $t("pages.user.table.positionId"),
        field: "position_id",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true, filterable: true },
        options: positionOptions.value,
      },
      {
        type: "select",
        label: $t("pages.user.form.status"),
        field: "status",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: userStatusList.value,
      },
    ] satisfies ProFormField[]).filter(
      (f) => !userHiddenFields.value.has(f.field as string)
    ),
  },

  table: {
    exportFilename: "users",
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await userViewStore.fetchUserList(page || 1, pageSize || 10, queryParams);
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteUser(ids as any);
    },
    toolbar: [
      {
        name: "printBatch",
        label: $t("pages.printTemplate.batchPrint"),
        icon: "lucide:printer",
      },
    ],
    toolbarRight: [
      {
        name: "add",
        label: $t("common.button.add"),
        attrs: { type: "primary", plain: false, icon: Plus },
      } as ToolsButton,
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true, height: "auto" },
    columns: ([
      // 数据列一律 minWidth（弹性跟随容器），仅选择框/固定冻结列用 width：
      // 原先全固定 width 总和 ~1944px，分栏容器 ~1030px，必然横向滚一大截
      { type: "selection", width: 44, fixed: "left" },
      {
        prop: "username",
        label: $t("pages.user.table.username"),
        minWidth: 150,
        fixed: "left",
        showOverflowTooltip: true,
        slotName: "username",
      },
      {
        prop: "realname",
        label: $t("pages.user.table.realname"),
        minWidth: 110,
        showOverflowTooltip: true,
        slotName: "realname",
      },
      {
        prop: "nickname",
        label: $t("pages.user.table.nickname"),
        minWidth: 120,
        showOverflowTooltip: true,
        slotName: "nickname",
      },
      {
        prop: "email",
        label: $t("pages.user.table.email"),
        minWidth: 190,
        showOverflowTooltip: true,
        slotName: "email",
      },
      {
        prop: "mobile",
        label: $t("pages.user.table.mobile"),
        minWidth: 130,
        slotName: "mobile",
      },
      {
        prop: "orgUnitNames",
        label: $t("pages.user.table.orgUnitId"),
        minWidth: 130,
        slotName: "orgUnitNames",
      },
      {
        prop: "positionNames",
        label: $t("pages.user.table.positionId"),
        minWidth: 130,
        slotName: "positionNames",
      },
      {
        prop: "roleNames",
        label: $t("pages.user.table.roleId"),
        minWidth: 120,
        slotName: "roleNames",
      },
      {
        prop: "status",
        label: $t("pages.user.table.status"),
        minWidth: 90,
        slotName: "status",
      },
      {
        prop: "lastLoginAt",
        label: $t("pages.user.table.lastLoginAt"),
        minWidth: 168,
        slotName: "lastLoginAt",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        minWidth: 168,
        slotName: "createdAt",
      },
      {
        prop: "remark",
        label: $t("common.table.remark"),
        minWidth: 180,
        showOverflowTooltip: true,
        slotName: "remark",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 260,
        cellType: "tool",
        buttons: [
          { name: "detail", label: $t("common.button.detail"), icon: "lucide:eye" },
          { name: "print", label: $t("pages.printTemplate.print"), icon: "lucide:printer" },
          { name: "edit", label: $t("common.button.edit"), icon: "lucide:pen-line" },
          ...(isPlatformSide.value
            ? [{ name: "resetMfa", label: $t("pages.user.resetMfa"), icon: "lucide:shield-off" }]
            : []),
          {
            name: "delete",
            label: $t("common.button.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" },
          },
        ],
      },
    ] satisfies ProTableColumn<any>[]).filter(
      (col) => !userHiddenFields.value.has(col.prop as string)
    ),
  },
}));

// 仅平台侧操作者（tenantId=0）显示救援重置；非平台用户由后端 403 兜底
const isPlatformSide = computed(() => Number(useAppUserStore().userInfo?.tenantId ?? 0) === 0);

// 字段权限：当前用户在 User 资源上被隐藏的字段，命中的列整列不渲染
const accessStore = useAccessStore();
const userHiddenFields = computed(() =>
  parseResourceHiddenFields(accessStore.hiddenFields, "User")
);

function formatDateTime(value: any): string {
  return value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "-";
}

function handleAdd() {
  drawerRef.value?.open({ create: true });
}

function handleEdit(row: any) {
  drawerRef.value?.open({ create: false, row });
}

/** ProPage 工具栏自定义钮（ToolsButton.name）走 toolbar 事件透传 */
function handleToolbarEvent(name: string) {
  if (name === "printBatch") {
    handleOperate({ name: "printBatch", row: null });
  }
}

function handleOperate(data: { name: string; row: any }) {
  if (data.name === "detail") {
    router.push(`/opm/users/detail/${data.row.id}`);
  } else if (data.name === "print") {
    printRef.value?.print("system/user", data.row);
  } else if (data.name === "printBatch") {
    const records: any[] = (pageRef.value?.tableRef?.getCheckboxRecords?.() || []) as any[];
    if (records.length === 0) {
      ElMessage.warning($t("pages.printTemplate.noSelection"));
      return;
    }
    printRef.value?.print("system/user", records);
  } else if (data.name === "resetMfa") {
    handleResetMfa(data.row);
  }
}

// 管理端救援重置：清空目标用户 TOTP 因子（认证器丢失解锁用，仅平台管理员生效）
async function handleResetMfa(row: any) {
  try {
    await ElMessageBox.confirm(
      $t("pages.user.resetMfaConfirmDesc"),
      $t("pages.user.resetMfaConfirmTitle"),
      {
        confirmButtonText: $t("pages.user.resetMfa"),
        cancelButtonText: $t("core.login.mfaCancel"),
        type: "warning",
      }
    );
  } catch {
    // 用户取消确认框，非错误
    return;
  }
  try {
    await disableMfa({ userId: row.id, method: "TOTP" } as any);
    ElNotification.success($t("pages.user.resetMfaSuccess"));
  } catch (err: any) {
    ElNotification.error(err?.message || $t("pages.user.resetMfaFailed"));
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
