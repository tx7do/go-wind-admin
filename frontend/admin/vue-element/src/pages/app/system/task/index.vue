<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @toolbar="handleToolbar"
      @operate="handleOperate"
    >
      <!-- 是否启用 -->
      <template #enable="scope: any">
        <ElSwitch
          :model-value="scope.row.enable"
          :loading="scope.row.pending"
          @update:model-value="
            (value: string | number | boolean) => handleEnableChanged(scope.row, !!value)
          "
        />
      </template>

      <!-- 任务名称 -->
      <template #name="scope: any">
        {{ scope.row.name || scope.row.typeName || "-" }}
      </template>

      <!-- 任务类型 -->
      <template #type="scope: any">
        <ElTag size="small" round :type="taskTypeToType(scope.row.type)">
          {{ taskTypeToName(scope.row.type) }}
        </ElTag>
      </template>
    </ProPage>

    <!-- 系统级常驻任务监控（只读 asynq Inspector） -->
    <SystemTasksModal ref="sysTasksRef" />

    <!-- 新增/编辑抽屉 -->
    <TaskDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import { ElMessage, ElMessageBox, ElSwitch, ElTag } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import SystemTasksModal from "./system-tasks-modal.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import TaskDrawer from "./task-drawer.vue";

import {
  enableList,
  taskTypeList,
  taskTypeToType,
  taskTypeToName,
  fetchListTasks,
  useDeleteTask,
  useUpdateTask,
  useControlTask,
  useStartAllTasks,
  useStopAllTasks,
  useRestartAllTasks,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deleteTask } = useDeleteTask();
const { mutateAsync: updateTask } = useUpdateTask();
const { mutateAsync: controlTask } = useControlTask();
const { mutateAsync: startAllTask } = useStartAllTasks();
const { mutateAsync: stopAllTask } = useStopAllTasks();
const { mutateAsync: restartAllTask } = useRestartAllTasks();

const pageRef = ref();
const sysTasksRef = ref();
const drawerRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "select",
        label: $t("pages.task.type"),
        field: "type",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
          filterable: true,
        },
        options: taskTypeList.value,
      },
      {
        type: "input",
        label: $t("pages.task.typeName"),
        field: "typeName",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("common.table.status"),
        field: "enable",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
          filterable: true,
        },
        options: enableList.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListTasks(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteTask({ id: ids as any });
    },
    toolbar: [
      {
        name: "sysTasks",
        label: $t("pages.task.sysTasksButton"),
        icon: "lucide:server-cog",
      },
    ],
    toolbarRight: [
      {
        name: "startAll",
        label: $t("pages.task.button.startAll"),
        attrs: { type: "success", plain: true, icon: "CaretRight" },
      } as ToolsButton,
      {
        name: "stopAll",
        label: $t("pages.task.button.stopAll"),
        attrs: { type: "danger", plain: true, icon: "VideoPause" },
      } as ToolsButton,
      {
        name: "restartAll",
        label: $t("pages.task.button.restartAll"),
        attrs: { type: "warning", plain: true, icon: "Refresh" },
      } as ToolsButton,
      "add",
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    pagination: false,
    tableAttrs: { border: true, stripe: false },
    columns: [
      { type: "index", label: $t("common.table.seq"), width: 60 },
      {
        prop: "name",
        label: $t("pages.task.name"),
        minWidth: 160,
        slotName: "name",
      },
      { prop: "typeName", label: $t("pages.task.typeName"), minWidth: 180 },
      {
        prop: "type",
        label: $t("pages.task.type"),
        width: 120,
        slotName: "type",
      },
      { prop: "taskPayload", label: $t("pages.task.taskPayload"), minWidth: 150 },
      { prop: "cronSpec", label: $t("pages.task.cronSpec"), minWidth: 150 },
      {
        prop: "enable",
        label: $t("pages.task.enable"),
        width: 100,
        slotName: "enable",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        minWidth: 160,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      { prop: "remark", label: $t("common.table.remark"), minWidth: 150 },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        // 行内 3 钮（编辑/启动/停止）+ 图标「更多」实测 186px；300 是按全量四钮给的，
        // 第 4 钮收进下拉后列内 dead space 100px+，按钮视觉上偏在一边
        width: 200,
        cellType: "tool",
        buttons: [
          { name: "edit", label: $t("common.button.edit"), icon: "lucide:pen-line" },
          {
            name: "start",
            label: $t("pages.task.button.start"),
            icon: "lucide:play",
            attrs: { type: "success" },
          },
          {
            name: "stop",
            label: $t("pages.task.button.stop"),
            icon: "lucide:square",
            attrs: { type: "danger" },
          },
          {
            name: "restart",
            label: $t("pages.task.button.restart"),
            icon: "lucide:rotate-ccw",
            attrs: { type: "primary" },
          },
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

async function handleToolbar(name: string) {
  if (name === "sysTasks") {
    sysTasksRef.value?.open();
    return;
  }
  const actionMap: Record<string, () => Promise<any>> = {
    startAll: () => startAllTask(),
    stopAll: () => stopAllTask(),
    restartAll: () => restartAllTask(),
  };

  const i18nMap: Record<string, string> = {
    startAll: "pages.task.text.do_you_want_start_all_task",
    stopAll: "pages.task.text.do_you_want_stop_all_task",
    restartAll: "pages.task.text.do_you_want_restart_all_task",
  };

  const action = actionMap[name];
  if (!action) return;

  try {
    await ElMessageBox.confirm(
      $t(i18nMap[name], { moduleName: $t("pages.task.moduleName") }),
      $t("common.title.confirm"),
      {
        confirmButtonText: $t("common.button.confirm"),
        cancelButtonText: $t("common.button.cancel"),
        type: "warning",
      }
    );
    await action();
    ElMessage.success($t("common.notification.operation_success"));
    pageRef.value?.refresh();
  } catch (error) {
    if (error !== "cancel") {
      ElMessage.error($t("common.notification.operation_failed"));
    }
  }
}

async function handleOperate(data: { name: string; row: any }) {
  const { name, row } = data;
  const controlTypeMap: Record<string, string> = {
    start: "Start",
    stop: "Stop",
    restart: "Restart",
  };

  const controlType = controlTypeMap[name];
  if (controlType) {
    const i18nMap: Record<string, string> = {
      start: "pages.task.text.do_you_want_start_task",
      stop: "pages.task.text.do_you_want_stop_task",
      restart: "pages.task.text.do_you_want_restart_task",
    };

    try {
      await ElMessageBox.confirm(
        $t(i18nMap[name], { moduleName: $t("pages.task.moduleName") }),
        $t("common.title.confirm"),
        {
          confirmButtonText: $t("common.button.confirm"),
          cancelButtonText: $t("common.button.cancel"),
          type: "warning",
        }
      );
      await controlTask({ typeName: row.typeName, controlType });
      ElMessage.success($t("common.notification.operation_success"));
      pageRef.value?.refresh();
    } catch (error) {
      if (error !== "cancel") {
        ElMessage.error($t("common.notification.operation_failed"));
      }
    }
  }
}

async function handleEnableChanged(row: any, checked: boolean) {
  row.pending = true;
  // 不乐观赋值 row.enable：Switch 用 :model-value 单向绑定服务器值，
  // 操作结果由 refresh() 从服务器重载决定，避免失败时 UI 与服务器状态脱节。
  try {
    await updateTask({ id: row.id, values: { enable: checked } });
    await controlTask({ typeName: row.typeName, controlType: checked ? "Start" : "Stop" });
    ElMessage.success($t("common.notification.update_status_success"));
  } catch {
    ElMessage.error($t("common.notification.update_status_failed"));
  } finally {
    row.pending = false;
    // 无论成功失败，都从服务器刷新，确保 UI 反映真实状态
    pageRef.value?.refresh();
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
