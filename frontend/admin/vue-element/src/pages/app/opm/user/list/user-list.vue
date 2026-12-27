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
      <!-- 状态 -->
      <template #status="scope: any">
        <ElTag size="small" effect="plain" round :type="userStatusToType(scope.row.status)">
          {{ userStatusToName(scope.row.status) }}
        </ElTag>
      </template>
      <!-- 角色 -->
      <template #roleNames="scope: any">
        <div>
          <ElTag
            v-for="role in scope.row.roleNames"
            :key="role"
            class="mb-1 mr-1"
            :style="{
              backgroundColor: getRandomColor(role),
              color: '#333',
              border: 'none',
            }"
          >
            {{ role }}
          </ElTag>
        </div>
      </template>
      <!-- 组织 -->
      <template #orgUnitNames="scope: any">
        <div>
          <ElTag
            v-for="orgUnit in scope.row.orgUnitNames"
            :key="orgUnit"
            class="mb-1 mr-1"
            :style="{
              backgroundColor: getRandomColor(orgUnit),
              color: '#333',
              border: 'none',
            }"
          >
            {{ orgUnit }}
          </ElTag>
        </div>
      </template>
      <!-- 职位 -->
      <template #positionNames="scope: any">
        <div>
          <ElTag
            v-for="position in scope.row.positionNames"
            :key="position"
            class="mb-1 mr-1"
            :style="{
              backgroundColor: getRandomColor(position),
              color: '#333',
              border: 'none',
            }"
          >
            {{ position }}
          </ElTag>
        </div>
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
import { ElMessageBox, ElNotification, ElTag } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import PrintTemplatePrint from "@/components/PrintTemplatePrint.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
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
import { getRandomColor } from "@go-wind/admin-core";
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
    toolbarRight: ["add"],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true, height: "auto" },
    columns: ([
      // 数据列一律 minWidth（弹性跟随容器），仅选择框/固定冻结列用 width：
      // 原先全固定 width 总和 ~1944px，分栏容器 ~1030px，必然横向滚一大截
      { type: "selection", width: 44, fixed: "left" },
      { prop: "username", label: $t("pages.user.table.username"), width: 120, fixed: "left" },
      { prop: "realname", label: $t("pages.user.table.realname"), minWidth: 90 },
      { prop: "nickname", label: $t("pages.user.table.nickname"), minWidth: 90 },
      { prop: "email", label: $t("pages.user.table.email"), minWidth: 130 },
      { prop: "mobile", label: $t("pages.user.table.mobile"), minWidth: 110 },
      {
        prop: "orgUnitNames",
        label: $t("pages.user.table.orgUnitId"),
        minWidth: 110,
        slotName: "orgUnitNames",
      },
      {
        prop: "positionNames",
        label: $t("pages.user.table.positionId"),
        minWidth: 110,
        slotName: "positionNames",
      },
      {
        prop: "roleNames",
        label: $t("pages.user.table.roleId"),
        minWidth: 90,
        slotName: "roleNames",
      },
      {
        prop: "status",
        label: $t("pages.user.table.status"),
        minWidth: 85,
        slotName: "status",
      },
      {
        prop: "lastLoginAt",
        label: $t("pages.user.table.lastLoginAt"),
        minWidth: 150,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        minWidth: 150,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      { prop: "remark", label: $t("common.table.remark"), minWidth: 120 },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 205,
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
