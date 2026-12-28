<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <!-- 右侧标题（当前选中套餐名称 + 版本标签 + 紧凑配额类型筛选） -->
      <template #toolbar-left>
        <div class="flex flex-wrap items-center gap-3">
          <div v-if="props.plan" class="flex items-center gap-2">
            <span class="text-sm font-medium">{{ props.plan.name }}</span>
            <ElTag
              v-if="props.plan.version"
              size="small"
              round
              :type="planVersionToType(props.plan.version)"
            >
              {{ planVersionToName(props.plan.version) }}
            </ElTag>
          </div>
          <span v-else class="text-sm font-medium">{{ $t("pages.plan.quotaName") }}</span>
          <ElSelect
            v-model="quotaTypeFilter"
            clearable
            size="small"
            :placeholder="$t('pages.plan.quotaType')"
            class="!w-[140px]"
            @change="handleQuotaTypeChange"
          >
            <ElOption
              v-for="item in planQuotaTypeList"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </ElSelect>
        </div>
      </template>

      <!-- 配额类型 -->
      <template #quotaType="scope: any">
        <ElTag
          v-if="scope.row.quotaType"
          size="small"
          round
          :type="planQuotaTypeToType(scope.row.quotaType)"
        >
          {{ planQuotaTypeToName(scope.row.quotaType) }}
        </ElTag>
        <span v-else class="text-slate-400 dark:text-slate-500">-</span>
      </template>

      <!-- 配额值 -->
      <template #quotaValue="scope: any">
        <ElTooltip
          v-if="scope.row.quotaType === 'STORAGE'"
          :content="`${Number(scope.row.quotaValue ?? 0).toLocaleString()} B`"
          placement="top"
        >
          <span class="cursor-help font-mono text-xs font-medium tabular-nums">
            {{ formatBytes(Number(scope.row.quotaValue ?? 0)) }}
          </span>
        </ElTooltip>
        <span v-else class="font-mono text-xs font-medium tabular-nums">
          {{ Number(scope.row.quotaValue ?? 0).toLocaleString() }}
        </span>
      </template>

      <!-- 创建时间 -->
      <template #createdAt="scope: any">
        <span v-if="scope.row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(scope.row.createdAt).format("YYYY-MM-DD HH:mm:ss") }}
        </span>
        <span v-else class="text-slate-400 dark:text-slate-500">-</span>
      </template>
    </ProPage>

    <!-- 弹窗组件自动连接 -->
    <ConnectedDrawer />
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, watch } from "vue";
import { ElOption, ElSelect, ElTag, ElTooltip } from "element-plus";
import { Plus } from "@element-plus/icons-vue";
import dayjs from "dayjs";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import { useProModal } from "@/components/Pro";
import PlanQuotaDrawer from "./plan-quota-drawer.vue";

import {
  planQuotaTypeList,
  planQuotaTypeToType,
  planQuotaTypeToName,
  planVersionToType,
  planVersionToName,
  useDeletePlanQuota,
} from "@/api/composables";
import { $t } from "@go-wind/admin-element";
import { usePlanViewStore } from "@/pages/app/tenant/plan/plan-view.state";

const props = defineProps<{
  plan?: any | null;
}>();

const quotaTypeFilter = ref<string | undefined>(undefined);

function handleQuotaTypeChange() {
  pageRef.value?.refresh();
}

/** 将字节配额格式化为易读单位（保留原始字节 Tooltip） */
function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return String(bytes);
  if (bytes === 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  const i = Math.min(units.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  const val = bytes / Math.pow(1024, i);
  return `${val % 1 === 0 ? val : val.toFixed(1)} ${units[i]}`;
}

const { mutateAsync: deletePlanQuota } = useDeletePlanQuota();
const planViewStore = usePlanViewStore();

const pageRef = ref();

// useProModal 连接 PlanQuotaDrawer 组件
const [ConnectedDrawer, modalApi] = useProModal({
  connectedComponent: PlanQuotaDrawer,
  onOpenChange(isOpen) {
    if (!isOpen) pageRef.value?.refresh();
  },
});

// 监听套餐切换,自动刷新套餐配额列表
watch(
  () => planViewStore.needReloadQuotaList,
  (needReload) => {
    if (needReload && pageRef.value) {
      pageRef.value.refresh();
      planViewStore.needReloadQuotaList = false;
    }
  }
);

// 初始化时加载一次
onMounted(() => {
  if (planViewStore.currentPlanId) {
    planViewStore.needReloadQuotaList = true;
  }
});

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await planViewStore.fetchPlanQuotaList(
        planViewStore.currentPlanId,
        page || 1,
        pageSize || 10,
        {
          ...queryParams,
          ...(quotaTypeFilter.value ? { quotaType: quotaTypeFilter.value } : {}),
        }
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deletePlanQuota({ id: ids as any });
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
    tableAttrs: { border: true, stripe: true, height: "auto" },
    columns: [
      {
        prop: "quotaType",
        label: $t("pages.plan.quotaType"),
        width: 120,
        slotName: "quotaType",
      },
      {
        prop: "quotaValue",
        label: $t("pages.plan.quotaValue"),
        width: 140,
        align: "right",
        slotName: "quotaValue",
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

function handleAdd() {
  modalApi.open({ create: true });
}

function handleEdit(row: any) {
  modalApi.open({ create: false, row });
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
