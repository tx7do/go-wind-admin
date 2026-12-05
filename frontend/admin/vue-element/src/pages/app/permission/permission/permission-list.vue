<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @toolbar="handleToolbar"
    >
      <!-- 状态 -->
      <template #status="scope: any">
        <ElTag size="small" effect="plain" round :type="statusToType(scope.row.status)">
          {{ statusToName(scope.row.status) }}
        </ElTag>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <PermissionDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, watch, onMounted } from "vue";
import { ElTag, ElMessage, ElMessageBox } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import PermissionDrawer from "./permission-drawer.vue";

import {
  statusList,
  statusToType,
  statusToName,
  useDeletePermission,
  useSyncPermissions,
} from "@/api/composables";
import { $t } from "@go-wind/admin-element";
import { usePermissionViewStore } from "@/pages/app/permission/permission/permission-view.state";

const { mutateAsync: deletePermission } = useDeletePermission();
const { mutateAsync: syncPermissions, isPending: isSyncing } = useSyncPermissions();
const permissionViewStore = usePermissionViewStore();

const pageRef = ref();
const drawerRef = ref();

// 监听分组切换,自动刷新权限列表
watch(
  () => permissionViewStore.needReloadPermissionList,
  (needReload) => {
    if (needReload && pageRef.value) {
      pageRef.value.refresh();
      permissionViewStore.needReloadPermissionList = false;
    }
  }
);

// 初始化时加载一次
onMounted(() => {
  if (permissionViewStore.currentGroupId) {
    permissionViewStore.needReloadPermissionList = true;
  }
});

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    fields: [
      {
        type: "input",
        label: $t("pages.permission.name"),
        field: "name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.permission.code"),
        field: "code",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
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
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await permissionViewStore.fetchPermissionList(
        permissionViewStore.currentGroupId,
        page || 1,
        pageSize || 10,
        queryParams
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deletePermission({ id: ids as any });
    },
    toolbar: [
      {
        name: "syncPermissions",
        label: $t("pages.permission.syncPermissions"),
        attrs: { type: "warning", plain: true, icon: "Refresh", loading: isSyncing.value },
      } as ToolsButton,
    ],
    toolbarRight: ["add"],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true, height: "auto" },
    columns: [
      {
        prop: "name",
        label: $t("pages.permission.name"),
        minWidth: 120,
        align: "left",
      },
      {
        prop: "code",
        label: $t("pages.permission.code"),
        minWidth: 120,
        align: "left",
      },
      {
        prop: "groupName",
        label: $t("pages.permission.groupName"),
        minWidth: 120,
      },
      {
        prop: "status",
        label: $t("common.table.status"),
        width: 90,
        slotName: "status",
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
  // 新建权限点默认归属左侧当前选中的分组（issue #20）
  drawerRef.value?.open({
    create: true,
    row: { groupId: permissionViewStore.currentGroupId ?? undefined },
  });
}

function handleEdit(row: any) {
  drawerRef.value?.open({ create: false, row });
}

/* 同步权限点：按菜单树重建业务权限分组与权限点 */
async function handleSyncPermissions() {
  try {
    await ElMessageBox.confirm(
      $t("common.message.confirmSyncPermissions", {
        moduleName: $t("pages.permission.moduleName"),
      }),
      $t("pages.permission.syncPermissions"),
      {
        type: "warning",
        confirmButtonText: $t("common.button.confirm"),
        cancelButtonText: $t("common.button.cancel"),
      }
    );
  } catch {
    return; // 用户取消确认框，非错误
  }

  try {
    await syncPermissions();
    ElMessage.success($t("common.notification.syncSuccess"));
    permissionViewStore.reloadGroupList();
  } catch (error) {
    console.error("sync permissions failed:", error);
    ElMessage.error($t("common.notification.syncFailed"));
  }
}

async function handleToolbar(name: string) {
  if (name === "syncPermissions") {
    await handleSyncPermissions();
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
  // ProSplitter 面板内必须允许收缩（同 permission-group-list）
  flex-shrink: 1;
}
</style>
