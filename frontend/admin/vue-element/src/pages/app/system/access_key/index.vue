<template>
  <div class="app-container h-full flex flex-1 flex-col">
  <ProPage ref="pageRef" :config="pageConfig" @add="handleAdd" @edit="handleEdit">
    <!-- Access Key -->
    <template #accessKey="scope: any">
      <div v-if="scope.row.accessKey" class="inline-flex max-w-full min-w-0 items-center justify-center gap-1.5">
        <ElTooltip :content="scope.row.accessKey" placement="top" :show-after="300">
          <span class="min-w-0 truncate font-mono text-xs">{{ scope.row.accessKey }}</span>
        </ElTooltip>
        <ElButton
          link
          type="primary"
          :icon="CopyDocument"
          class="shrink-0 !p-0"
          @click.stop="copyText(scope.row.accessKey)"
        />
      </div>
      <span v-else class="text-slate-400">-</span>
    </template>

    <!-- 状态 -->
    <template #status="scope: any">
      <ElTag size="small" :type="scope.row.status === 'ON' ? 'success' : 'info'">
        {{ scope.row.status === "ON" ? t("pages.access_key.statusMap.ON") : t("pages.access_key.statusMap.OFF") }}
      </ElTag>
    </template>

    <!-- 过期时间 -->
    <template #expiresAt="scope: any">
      <span v-if="!scope.row.expiresAt" class="text-slate-400">-</span>
      <span v-else class="inline-flex items-center gap-1.5 font-mono text-xs tabular-nums">
        <span :class="isExpired(scope.row.expiresAt) ? 'text-red-500 dark:text-red-400' : undefined">
          {{ formatDateTime(scope.row.expiresAt) }}
        </span>
        <ElTag
          v-if="isExpired(scope.row.expiresAt)"
          type="danger"
          size="small"
          class="!m-0 text-[11px] leading-4"
        >
          {{ $t("pages.access_key.expired") }}
        </ElTag>
      </span>
    </template>

    <!-- 操作列（Popconfirm 内联确认，与 React / vben 保持一致） -->
    <template #action="scope: any">
      <div class="inline-flex items-center gap-2">
        <ElButton
          link
          type="primary"
          size="small"
          :icon="Edit"
          @click="handleEdit(scope.row)"
        >
          {{ t("common.button.edit") }}
        </ElButton>
        <ElPopconfirm
          :title="t('pages.access_key.resetConfirm')"
          :confirm-button-text="t('common.button.confirm')"
          :cancel-button-text="t('common.button.cancel')"
          width="280"
          @confirm="handleReset(scope.row)"
        >
          <template #reference>
            <ElButton link type="primary" size="small" :icon="Key">
              {{ t("pages.access_key.resetSecret") }}
            </ElButton>
          </template>
        </ElPopconfirm>
        <ElPopconfirm
          :title="t('pages.curd.message.confirmDelete')"
          :confirm-button-text="t('common.button.confirm')"
          :cancel-button-text="t('common.button.cancel')"
          @confirm="handleDelete(scope.row)"
        >
          <template #reference>
            <ElButton link type="danger" size="small" :icon="Delete">
              {{ t("common.button.delete") }}
            </ElButton>
          </template>
        </ElPopconfirm>
      </div>
    </template>
  </ProPage>

  <!-- 创建/编辑抽屉 -->
  <AccessKeyDrawer ref="drawerRef" @success="handleSuccess" />

  <!-- 重置后的新密钥（一次性展示） -->
  <ElDialog
    v-model="secretVisible"
    :title="t('pages.access_key.secretDialogTitle')"
    width="660px"
    align-center
    :close-on-click-modal="false"
    @closed="handleSecretClosed"
  >
    <div class="space-y-3">
      <ElAlert
        type="warning"
        show-icon
        :closable="false"
        :title="t('pages.access_key.secretDialogHint')"
      />
      <div
        class="flex items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50 px-3.5 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
      >
        <code
          class="min-w-0 flex-1 select-all overflow-x-auto whitespace-nowrap font-mono text-xs text-slate-800 dark:text-slate-100"
        >
          {{ createdSecret }}
        </code>
        <ElButton size="small" :icon="CopyDocument" @click="copySecret">{{ $t("pages.access_key.copy") }}</ElButton>
      </div>
      <div class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
        <span>{{ t("pages.access_key.resetSecretFor") }}:</span>
        <ElTag size="small" type="info" class="!m-0 font-mono text-xs">
          {{ resetSecretFor?.accessKey }}
        </ElTag>
      </div>
    </div>
    <template #footer>
      <ElButton type="primary" @click="secretVisible = false">
        {{ t("common.button.confirm") }}
      </ElButton>
    </template>
  </ElDialog>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, markRaw } from "vue";
import {
  ElTag,
  ElDialog,
  ElAlert,
  ElButton,
  ElTooltip,
  ElMessage,
  ElPopconfirm,
} from "element-plus";
import { CopyDocument, Delete, Edit, Key, Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import AccessKeyDrawer from "./access-key-drawer.vue";
import { useI18n } from "@go-wind/admin-element";
import {
  deleteAccessKey,
  fetchListAccessKeys,
  resetAccessKeySecret,
  statusList,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";

const { t } = useI18n();

const pageRef = ref();
const drawerRef = ref();
const createdSecret = ref("");
const resetSecretFor = ref<any>(null);
const secretVisible = ref(false);

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: t("pages.access_key.name"),
        field: "name",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: t("pages.access_key.accessKey"),
        field: "accessKey",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: t("pages.access_key.status"),
        field: "status",
        attrs: { placeholder: t("common.placeholder.select"), clearable: true },
        options: statusList.value,
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListAccessKeys(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        }),
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteAccessKey(ids);
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: "common.button.add",
        attrs: { type: "primary", icon: markRaw(Plus) },
      },
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    emptyActionText: "common.button.add",
    columns: [
      { prop: "name", label: t("pages.access_key.name"), minWidth: 160 },
      {
        prop: "accessKey",
        label: t("pages.access_key.accessKey"),
        minWidth: 240,
        slotName: "accessKey",
      },
      {
        prop: "status",
        label: t("pages.access_key.status"),
        minWidth: 90,
        slotName: "status",
      },
      {
        prop: "expiresAt",
        label: t("pages.access_key.expiresAt"),
        width: 210,
        slotName: "expiresAt",
      },
      {
        prop: "lastUsedAt",
        label: t("pages.access_key.lastUsedAt"),
        minWidth: 160,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "createdAt",
        label: t("common.table.createdAt"),
        minWidth: 160,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "action",
        label: t("common.table.action"),
        fixed: "right",
        width: 220,
        slotName: "action",
      },
    ],
  },
}));

function formatDateTime(val: string): string {
  return String(val).replace("T", " ").slice(0, 19);
}

function isExpired(val: string): boolean {
  const ts = new Date(val).getTime();
  return Number.isFinite(ts) && ts < Date.now();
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

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success(t("common.notification.copy_success"));
  } catch (err: unknown) {
    console.error("copy failed:", err);
  }
}

async function copySecret() {
  try {
    await navigator.clipboard.writeText(createdSecret.value);
    ElMessage.success(t("common.notification.copy_success"));
  } catch (err: unknown) {
    console.error("copy secret failed:", err);
  }
}

function handleSecretClosed() {
  createdSecret.value = "";
  resetSecretFor.value = null;
  handleSuccess();
}

async function handleReset(row: any) {
  try {
    const resp = await resetAccessKeySecret(row.id);
    resetSecretFor.value = row;
    createdSecret.value = resp.secret ?? "";
    secretVisible.value = true;
    ElMessage.success(t("pages.access_key.resetSuccess"));
  } catch (err: any) {
    console.error("reset secret failed:", err);
    ElMessage.error(err?.message || t("pages.access_key.resetFailed"));
  }
}

async function handleDelete(row: any) {
  try {
    await deleteAccessKey(row.id);
    ElMessage.success(t("common.notification.delete_success"));
    handleSuccess();
  } catch (err: any) {
    console.error("delete access key failed:", err);
    ElMessage.error(err?.message || t("common.notification.delete_failed"));
  }
}
</script>

<style lang="scss" scoped>
:deep(.el-tag) {
  text-transform: none;
}
</style>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}
</style>
