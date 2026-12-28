<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
      <!-- 消息标题 -->
      <template #title="scope: any">
        <button
          v-if="scope.row.title"
          type="button"
          class="cursor-pointer border-0 bg-transparent p-0 text-left font-medium text-blue-600 transition-colors hover:underline dark:text-blue-400"
          @click="handleEdit(scope.row)"
        >
          {{ scope.row.title }}
        </button>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 分类 -->
      <template #categoryName="scope: any">
        <ElTag v-if="scope.row.categoryName" size="small">
          {{ scope.row.categoryName }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 状态 -->
      <template #status="scope: any">
        <ElTag
          v-if="scope.row.status"
          size="small"
          round
          :type="internalMessageStatusToType(scope.row.status)"
        >
          {{ internalMessageStatusLabel(scope.row.status) }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 类型 -->
      <template #type="scope: any">
        <ElTag
          v-if="scope.row.type"
          size="small"
          round
          :type="internalMessageTypeToType(scope.row.type)"
        >
          {{ internalMessageTypeLabel(scope.row.type) }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 发送人 -->
      <template #senderName="scope: any">
        <span v-if="scope.row.senderName" class="font-mono text-xs">
          {{ scope.row.senderName }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 创建时间 -->
      <template #createdAt="scope: any">
        <span v-if="scope.row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(scope.row.createdAt).format("YYYY-MM-DD HH:mm:ss") }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
    </ProPage>
  </div>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import { useRouter } from "vue-router";
import { ElTag } from "element-plus";
import { Plus } from "@element-plus/icons-vue";
import dayjs from "dayjs";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";

import {
  internalMessageStatusToType,
  internalMessageStatusLabel,
  internalMessageStatusList,
  internalMessageTypeToType,
  internalMessageTypeLabel,
  internalMessageTypeList,
  fetchListInternalMessages,
  fetchListMessageCategories,
  useDeleteInternalMessage,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const router = useRouter();
const { mutateAsync: deleteMessage } = useDeleteInternalMessage();

const pageRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.internal_message.title"),
        field: "title",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.internal_message.status"),
        field: "status",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
          filterable: true,
        },
        options: internalMessageStatusList.value,
      },
      {
        type: "select",
        label: $t("pages.internal_message.type"),
        field: "type",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
          filterable: true,
        },
        options: internalMessageTypeList.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListInternalMessages(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteMessage({ id: ids as any });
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
    pagination: false,
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "title",
        label: $t("pages.internal_message.title"),
        minWidth: 240,
        align: "left",
        slotName: "title",
      },
      {
        prop: "categoryName",
        label: $t("pages.internal_message.categoryName"),
        width: 140,
        slotName: "categoryName",
      },
      {
        prop: "status",
        label: $t("pages.internal_message.status"),
        width: 110,
        slotName: "status",
      },
      {
        prop: "type",
        label: $t("pages.internal_message.type"),
        width: 110,
        slotName: "type",
      },
      {
        prop: "senderName",
        label: $t("pages.internal_message.senderName"),
        width: 130,
        slotName: "senderName",
      },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        width: 168,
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
  router.push("/internal-message/messages/create");
}

function handleEdit(row: any) {
  router.push(`/internal-message/messages/edit/${row.id}`);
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
