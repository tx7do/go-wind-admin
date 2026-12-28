<template>
  <!-- 结构镜像 /opm/users：分栏直接铺满内容区，右栏自带 20px 内缩（.app-container），
       与左栏 OrgList 的 20px 对称。原先外层再包一层 20px 的 .app-container，右卡被顶到
       pane 边缘、左卡叠加两次 20px——两卡顶部/左侧错位 20px，四边全不齐（2026-12-05 实测）。
       外层只包无样式的 h-full：保持单根（多根会被路由 <Transition> 警告且无法动画）。 -->
  <div class="h-full">
  <ProSplitter :left-size="25" :left-min-size="20" :left-max-size="40" :right-size="75">
      <template #left>
        <OrgList
          v-model:selected-keys="selectedOrgKeys"
          @org-select="handleOrgSelect"
          @tenant-select="handleTenantSelect"
        />
      </template>
      <template #right>
        <div class="app-container h-full flex flex-1 flex-col">
        <ProPage
          ref="pageRef"
          :config="pageConfig"
          @add="handleAdd"
          @edit="handleEdit"
          @toolbar="handleToolbar"
        >
          <!-- 名称 -->
          <template #name="scope: any">
            <span class="font-medium">{{ scope.row.name || "-" }}</span>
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

          <!-- 类型 -->
          <template #type="scope: any">
            <ElTag
              v-if="scope.row.type"
              size="small"
              round
              :type="orgUnitTypeToType(scope.row.type)"
            >
              {{ orgUnitTypeToName(scope.row.type) }}
            </ElTag>
            <span v-else class="text-slate-400">-</span>
          </template>

          <!-- 描述 -->
          <template #description="scope: any">
            <span v-if="scope.row.description">{{ scope.row.description }}</span>
            <span v-else class="text-slate-400">-</span>
          </template>

          <!-- 负责人 -->
          <template #leaderName="scope: any">
            <span v-if="scope.row.leaderName" class="font-mono text-xs">
              {{ scope.row.leaderName }}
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
              :type="orgUnitStatusToType(scope.row.status)"
            >
              {{ orgUnitStatusToName(scope.row.status) }}
            </ElTag>
            <span v-else class="text-slate-400">-</span>
          </template>

          <!-- 排序 -->
          <template #sortOrder="scope: any">
            <span class="font-mono text-xs tabular-nums">{{ scope.row.sortOrder ?? 0 }}</span>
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
        </div>
      </template>
    </ProSplitter>

    <!-- 新增/编辑抽屉 -->
    <OrgDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import dayjs from "dayjs";
import { ElIcon, ElMessage, ElTag } from "element-plus";
import { CopyDocument, Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import ProSplitter from "@/components/Pro/ProSplitter/index.vue";
import OrgDrawer from "./org-drawer.vue";
import OrgList from "../user/list/org-list.vue";

import {
  orgUnitStatusToType,
  orgUnitStatusToName,
  orgUnitTypeListForQuery,
  orgUnitTypeToType,
  orgUnitTypeToName,
  fetchListOrgUnits,
  useDeleteOrgUnit,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deleteOrgUnit } = useDeleteOrgUnit();

const pageRef = ref();
const drawerRef = ref();

// 左树选中（issue #5）：键与树同构 `${parentId}-${id}`；右表按 parentId
// 精确过滤（_id 后缀键不加 __contains，走 exact）。
const selectedTenantId = ref<string | undefined>(undefined);
const selectedOrgKeys = ref<(number | string)[]>([]);
const selectedOrgNode = ref<any | null>(null);
function handleTenantSelect(tenantId: string | undefined) {
  selectedTenantId.value = tenantId;
  selectedOrgNode.value = null;
  selectedOrgKeys.value = [];
  pageRef.value?.refresh?.();
}
function handleOrgSelect(node: any) {
  selectedOrgNode.value = node ?? null;
  pageRef.value?.refresh?.();
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.org_unit.name"),
        field: "name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.org_unit.code"),
        field: "code",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("common.table.status"),
        field: "status",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: [
          { value: "ON", label: $t("enum.status.ON") },
          { value: "OFF", label: $t("enum.status.OFF") },
        ],
      },
      {
        type: "select",
        label: $t("pages.org_unit.type"),
        field: "type",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: orgUnitTypeListForQuery.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      if (selectedTenantId.value) {
        queryParams.tenant_id = selectedTenantId.value;
      }
      // 左树选中注入 parentId（_id 后缀键走精确匹配）
      if (selectedOrgNode.value?.id) {
        queryParams.parentId = String(selectedOrgNode.value.id);
      }
      const result = await fetchListOrgUnits(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 100 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteOrgUnit({ id: ids as any });
    },
    toolbar: [
      {
        name: "expandAll",
        label: $t("common.tree.expand_all"),
        attrs: { icon: "SortDown" },
      } as ToolsButton,
      {
        name: "collapseAll",
        label: $t("common.tree.collapse_all"),
        attrs: { icon: "SortUp" },
      } as ToolsButton,
    ],
    toolbarRight: [
      {
        name: "add",
        label: $t("common.button.add"),
        attrs: { type: "primary", plain: false, icon: Plus },
      } as ToolsButton,
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: {
      border: true,
      stripe: false,
      "tree-config": {
        expandAll: true,
        rowField: "id",
        childrenField: "children",
      },
    },
    columns: [
      /* minWidth 总和压到 ~1150：支持横向平滑滚动，各列宽度与 React 对齐 */
      {
        prop: "name",
        label: $t("pages.org_unit.name"),
        minWidth: 180,
        align: "left",
        treeNode: true,
        slotName: "name",
      },
      { prop: "code", label: $t("pages.org_unit.code"), minWidth: 150, slotName: "code" },
      {
        prop: "type",
        label: $t("pages.org_unit.type"),
        minWidth: 90,
        slotName: "type",
      },
      {
        prop: "description",
        label: $t("pages.org_unit.description"),
        minWidth: 180,
        align: "left",
        showOverflowTooltip: true,
        slotName: "description",
      },
      {
        prop: "leaderName",
        label: $t("pages.org_unit.leaderName"),
        minWidth: 100,
        slotName: "leaderName",
      },
      {
        prop: "status",
        label: $t("common.table.status"),
        minWidth: 90,
        slotName: "status",
      },
      {
        prop: "sortOrder",
        label: $t("common.table.sortOrder"),
        width: 72,
        align: "right",
        slotName: "sortOrder",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        width: 168,
        slotName: "createdAt",
      },
      {
        prop: "remark",
        label: $t("common.table.remark"),
        minWidth: 140,
        align: "left",
        showOverflowTooltip: true,
        slotName: "remark",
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

function formatDateTime(value: any): string {
  return value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "-";
}

async function handleCopyCode(code: string) {
  try {
    await navigator.clipboard.writeText(code);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("Failed to copy org unit code:", error);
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

function handleToolbar(name: string) {
  const vxeTable = pageRef.value?.tableRef?.tableRef;
  if (!vxeTable) return;
  if (name === "expandAll") {
    vxeTable.setAllTreeExpand(true);
  } else if (name === "collapseAll") {
    vxeTable.clearTreeExpand();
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
