<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <!-- 平台全域视图（tid=0）看不到租户数据：给可见解释而不是静默空表 -->
    <ElAlert
      v-if="platformScope"
      type="warning"
      :title="$t('pages.workflow.platformScopeHint')"
      show-icon
      :closable="false"
      class="mb-2"
    />
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @operate="handleOperate">
      <!-- 状态 -->
      <template #status="scope: any">
        <ElTag size="small" :type="statusTagType[scope.row.status as LeaveStatus] ?? 'info'">
          {{ t(`pages.leave_demo.status.${scope.row.status}`) }}
        </ElTag>
      </template>
    </ProPage>

    <LeaveDemoDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { ElAlert, ElTag, ElMessage, ElMessageBox } from "element-plus";
import dayjs from "dayjs";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import LeaveDemoDrawer from "./leave-demo-drawer.vue";
import { useAppUserStore, useI18n } from "@go-wind/admin-element";
import { getImpersonatedTenant } from "@/utils/tenant-impersonate";
import {
  deleteLeaveRequest,
  fetchListLeaveRequests,
  withdrawLeave,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import type { demoservicev1_LeaveStatus as LeaveStatus } from "@/api/generated/admin/service/v1";

/**
 * 请假 demo（M4 工作流示例业务）。
 * 前端只做三件事：提交申请（days 服务端算）、撤回（PENDING）、看状态流转；
 * 审批动作全部在审批中心（待办）里发生。后端接线见
 * service/leave_request_service.go；自举的 leave-demo 定义可在设计器改造。
 */
const { t } = useI18n();

const pageRef = ref();
const drawerRef = ref();

const statusTagType: Record<string, "success" | "danger" | "warning" | "info" | "primary"> = {
  PENDING: "primary",
  APPROVED: "success",
  REJECTED: "danger", // EP 语义色：antd 的 error 在 ElTag 上叫 danger
  WITHDRAWN: "info",
};

const LEAVE_TYPES = ["PERSONAL", "ANNUAL", "SICK", "COMPENSATORY"] as const;

// 平台全域视图（无代租户 且 用户自身不属于任何租户）：请假是租户业务，
// 后端对 tid=0 的读写明确拒绝——前端不发请求、收起申请入口并给指引。
const platformScope =
  getImpersonatedTenant() === null && !useAppUserStore().isTenantUser();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: t("pages.leave_demo.applicant"),
        field: "applicantName",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: t("pages.leave_demo.leaveTypeLabel"),
        field: "leaveType",
        attrs: {
          placeholder: t("common.placeholder.select"),
          clearable: true,
          options: LEAVE_TYPES.map((v) => ({
            label: t(`pages.leave_demo.leaveType.${v}`),
            value: v,
          })),
        },
      },
      {
        type: "select",
        label: t("pages.leave_demo.statusLabel"),
        field: "status",
        attrs: {
          placeholder: t("common.placeholder.select"),
          clearable: true,
          options: (Object.keys(statusTagType) as LeaveStatus[]).map((v) => ({
            label: t(`pages.leave_demo.status.${v}`),
            value: v,
          })),
        },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      if (platformScope) return { items: [], total: 0 };
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListLeaveRequests(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        }),
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [],
    toolbarRight: platformScope ? [] : ["add"],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    emptyActionText: "common.button.add",
    columns: [
      { prop: "applicantName", label: t("pages.leave_demo.applicant"), minWidth: 110 },
      {
        prop: "leaveType",
        label: t("pages.leave_demo.leaveTypeLabel"),
        minWidth: 100,
        formatter: (row: any) =>
          row.leaveType ? t(`pages.leave_demo.leaveType.${row.leaveType}`) : "-",
      },
      {
        prop: "startDate",
        label: t("pages.leave_demo.dateRange"),
        minWidth: 200,
        formatter: (row: any) =>
          row.startDate && row.endDate
            ? `${dayjs(row.startDate).format("YYYY-MM-DD")} ~ ${dayjs(row.endDate).format("YYYY-MM-DD")}`
            : "-",
      },
      { prop: "days", label: t("pages.leave_demo.days"), minWidth: 80 },
      { prop: "reason", label: t("pages.leave_demo.reason"), minWidth: 160, showOverflowTooltip: true },
      {
        prop: "status",
        label: t("pages.leave_demo.statusLabel"),
        minWidth: 100,
        slotName: "status",
      },
      { prop: "instanceId", label: t("pages.leave_demo.instanceId"), minWidth: 110 },
      {
        prop: "createdAt",
        label: t("pages.leave_demo.createdAt"),
        minWidth: 160,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "action",
        label: t("common.table.action"),
        fixed: "right",
        width: 190,
        cellType: "tool",
        buttons: [
          {
            name: "withdraw",
            label: t("pages.leave_demo.withdraw"),
            icon: "lucide:undo-2",
            visible: (row: any) => row.status === "PENDING",
          },
          {
            name: "delete",
            label: t("common.button.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" },
            visible: (row: any) => row.status !== "APPROVED",
          },
        ],
      },
    ],
  },
}));

function handleAdd() {
  drawerRef.value?.open();
}

function handleSuccess() {
  pageRef.value?.refresh();
}

async function handleOperate(data: { name: string; row: any }) {
  if (data.name === "withdraw") {
    try {
      await ElMessageBox.confirm(t("pages.leave_demo.withdrawConfirmTitle"), t("pages.leave_demo.withdraw"), {
        type: "warning",
      });
    } catch {
      return; // 用户取消：不是错误
    }
    try {
      await withdrawLeave(data.row.id);
      ElMessage.success(t("pages.leave_demo.withdrawSuccess"));
      pageRef.value?.refresh();
    } catch (err: any) {
      console.error("withdraw leave failed:", err);
      ElMessage.error(err?.message || t("pages.leave_demo.withdrawFailed"));
    }
    return;
  }

  if (data.name === "delete") {
    try {
      await ElMessageBox.confirm(t("pages.leave_demo.deleteConfirmTitle"), t("common.button.delete"), {
        type: "warning",
      });
    } catch {
      // 用户取消：不是错误
      return;
    }
    try {
      await deleteLeaveRequest(data.row.id);
      ElMessage.success(t("pages.leave_demo.deleteSuccess"));
      pageRef.value?.refresh();
    } catch (err: any) {
      console.error("delete leave failed:", err);
      ElMessage.error(err?.message || t("pages.leave_demo.deleteFailed"));
    }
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
