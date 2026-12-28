<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @row-click="handleRowClick"
    >
      <!-- 套餐版本 -->
      <template #version="scope: any">
        <ElTag
          v-if="scope.row.version"
          size="small"
          round
          :type="planVersionToType(scope.row.version)"
        >
          {{ planVersionToName(scope.row.version) }}
        </ElTag>
        <span v-else class="text-slate-400 dark:text-slate-500">-</span>
      </template>

      <!-- 到期处置策略 -->
      <template #expiryPolicy="scope: any">
        <ElTag
          v-if="scope.row.expiryPolicy"
          size="small"
          round
          :type="planExpiryPolicyToType(scope.row.expiryPolicy)"
        >
          {{ planExpiryPolicyToName(scope.row.expiryPolicy) }}
        </ElTag>
        <span v-else class="text-slate-400 dark:text-slate-500">-</span>
      </template>

      <!-- 数据保留天数 -->
      <template #dataRetentionDays="scope: any">
        <span class="font-mono text-xs tabular-nums">
          {{ scope.row.dataRetentionDays ?? 0 }}
        </span>
      </template>
    </ProPage>

    <!-- 弹窗组件自动连接 -->
    <ConnectedDrawer />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElTag } from "element-plus";
import { Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import { useProModal } from "@/components/Pro";
import PlanDrawer from "./plan-drawer.vue";

import {
  planExpiryPolicyList,
  planExpiryPolicyToType,
  planExpiryPolicyToName,
  planVersionList,
  planVersionToType,
  planVersionToName,
  useDeletePlan,
} from "@/api/composables";
import { $t } from "@go-wind/admin-element";
import { usePlanViewStore } from "@/pages/app/tenant/plan/plan-view.state";

const emit = defineEmits<{
  select: [plan: any];
}>();

const { mutateAsync: deletePlan } = useDeletePlan();
const planViewStore = usePlanViewStore();

const pageRef = ref();

// useProModal 连接 PlanDrawer 组件
const [ConnectedDrawer, modalApi] = useProModal({
  connectedComponent: PlanDrawer,
  onOpenChange(isOpen) {
    if (!isOpen) pageRef.value?.refresh();
  },
});

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.plan.name"),
        field: "name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.plan.version"),
        field: "version",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: planVersionList.value,
      },
      {
        type: "select",
        label: $t("pages.plan.expiryPolicy"),
        field: "expiryPolicy",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: planExpiryPolicyList.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await planViewStore.fetchPlanList(page || 1, pageSize || 10, queryParams);
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deletePlan({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: "common.button.add",
        attrs: { type: "primary", plain: false, icon: Plus },
      },
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: {
      border: true,
      stripe: true,
      height: "auto",
      "show-overflow": "title",
      "show-header-overflow": "title",
      "row-class-name": ({ row }: any) =>
        row?.id && String(row.id) === String(planViewStore.currentPlanId)
          ? "is-selected-plan-row"
          : "",
    },
    // 精简主视图列，避免半屏截断；次要列（description/remark/createdAt）已移除
    columns: [
      {
        prop: "name",
        label: $t("pages.plan.name"),
        align: "left",
      },
      {
        prop: "version",
        label: $t("pages.plan.version"),
        slotName: "version",
      },
      {
        prop: "expiryPolicy",
        label: $t("pages.plan.expiryPolicy"),
        slotName: "expiryPolicy",
      },
      {
        prop: "dataRetentionDays",
        label: $t("pages.plan.dataRetentionDays"),
        align: "right",
        slotName: "dataRetentionDays",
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
  modalApi.open({ create: true });
}

function handleEdit(row: any) {
  modalApi.open({ create: false, row });
}

// 行点击联动 - 切换套餐时通知父组件并刷新套餐配额列表
function handleRowClick(row: any) {
  if (row?.id) {
    planViewStore.setCurrentPlanId(row.id);
    emit("select", row);
  }
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;

  :deep(.vxe-body--row.is-selected-plan-row) {
    background-color: color-mix(
      in srgb,
      var(--el-color-primary) 12%,
      var(--el-bg-color)
    ) !important;

    > td:first-child {
      box-shadow: inset 3px 0 0 var(--el-color-primary);
    }
  }
}
</style>
