<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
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
        <ElTag v-if="scope.row.type" size="small" round :type="positionTypeToType(scope.row.type)">
          {{ positionTypeToName(scope.row.type) }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 描述 -->
      <template #description="scope: any">
        <span v-if="scope.row.description">{{ scope.row.description }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 所属组织 -->
      <template #orgUnitName="scope: any">
        <span v-if="scope.row.orgUnitName">{{ scope.row.orgUnitName }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 编制人数 -->
      <template #headcount="scope: any">
        <span class="font-mono text-xs tabular-nums">{{ scope.row.headcount ?? 0 }}</span>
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

    <!-- 新增/编辑抽屉 -->
    <PositionDrawer ref="drawerRef" @success="handleSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import dayjs from "dayjs";
import { ElIcon, ElMessage, ElTag } from "element-plus";
import { CopyDocument, Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import PositionDrawer from "./position-drawer.vue";

import {
  positionTypeList,
  positionTypeToType,
  positionTypeToName,
  statusList,
  statusToType,
  statusToName,
  fetchListOrgUnits,
  fetchListPositions,
  useCreatePosition,
  useDeletePosition,
  createImportsAction,
  generateImportTemplate,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deletePosition } = useDeletePosition();
const { mutateAsync: createPosition } = useCreatePosition();

const pageRef = ref();
const drawerRef = ref();

const pageConfig = computed<ProPageConfig>(() => {
  // Excel 导入字段清单：与抽屉表单一致；orgUnit 以"组织名称"列承载，
  // 导入期解析为 orgUnitId（见下方 createRow 包装）。
  const orgUnitList = ref<any[]>([]);
  const importFields = [
    { label: $t("pages.position.name"), prop: "name" },
    { label: $t("pages.position.code"), prop: "code" },
    { label: $t("pages.position.type"), prop: "type" },
    { label: $t("common.table.status"), prop: "status" },
    { label: $t("pages.position.headcount"), prop: "headcount" },
    { label: $t("common.table.sortOrder"), prop: "sortOrder" },
    { label: $t("pages.position.description"), prop: "description" },
    { label: $t("pages.position.orgUnit"), prop: "__orgUnitName" },
    { label: $t("common.table.remark"), prop: "remark" },
  ];
  return {
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.position.name"),
        field: "name",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.position.code"),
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
      {
        type: "select",
        label: $t("pages.position.type"),
        field: "type",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: positionTypeList.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListPositions(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deletePosition({ id: ids as any });
    },
    importsAction: createImportsAction(importFields, async (values) => {
      // 解析组织名称 → orgUnitId：按名称过滤拉取后精确匹配，未命中视为行级错误
      const orgName = values.__orgUnitName;
      delete values.__orgUnitName;
      if (orgName && String(orgName).trim() !== "") {
        if (orgUnitList.value.length === 0) {
          const result = await fetchListOrgUnits(
            new PaginationQuery({
              paging: { page: 1, pageSize: 500 },
              formValues: { status: "ON" },
            }),
          );
          orgUnitList.value = result.items || [];
        }
        const hit = orgUnitList.value.find(
          (u: any) => u.name === String(orgName).trim(),
        );
        if (!hit) {
          throw new Error(`${$t("pages.position.orgUnit")}: ${orgName}`);
        }
        values.orgUnitId = hit.id;
      }
      return createPosition(values);
    }),
    importTemplate: () => generateImportTemplate(importFields),
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: $t("common.button.add"),
        attrs: { type: "primary", plain: false, icon: Plus },
      } as ToolsButton,
    ],
    defaultToolbar: ["exports", "imports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    emptyActionText: "common.button.add",
    columns: [
      {
        prop: "name",
        label: $t("pages.position.name"),
        minWidth: 160,
        align: "left",
        slotName: "name",
      },
      { prop: "code", label: $t("pages.position.code"), minWidth: 180, slotName: "code" },
      {
        prop: "type",
        label: $t("pages.position.type"),
        minWidth: 95,
        slotName: "type",
      },
      {
        prop: "description",
        label: $t("pages.position.description"),
        minWidth: 200,
        align: "left",
        showOverflowTooltip: true,
        slotName: "description",
      },
      {
        prop: "orgUnitName",
        label: $t("pages.position.orgUnitName"),
        minWidth: 130,
        slotName: "orgUnitName",
      },
      {
        prop: "headcount",
        label: $t("pages.position.headcount"),
        width: 84,
        align: "right",
        slotName: "headcount",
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
        minWidth: 150,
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
  };
});

function formatDateTime(value: any): string {
  return value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "-";
}

async function handleCopyCode(code: string) {
  try {
    await navigator.clipboard.writeText(code);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("Failed to copy position code:", error);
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
