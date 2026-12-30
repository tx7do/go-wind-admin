<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, onBeforeUnmount, ref } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import {
  LucideCheck,
  LucideCopy,
  LucideFilePenLine,
  LucidePlus,
  LucideRefreshCw,
  LucideTrash2,
} from '@vben/icons';

import { Alert, Button, Modal, notification, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  fetchListAccessKeys,
  PaginationQuery,
  useDeleteAccessKey,
  useResetAccessKeySecret,
} from '#/api';
import { type access_keyservicev1_AccessKey as AccessKey } from '#/api';
import TableExportButton from '#/components/TableExportButton.vue';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';

import AccessKeyDrawer from './access-key-drawer.vue';

const { mutateAsync: deleteAccessKey } = useDeleteAccessKey();

const copiedKey = ref<null | string>(null);
let copiedTimer: null | ReturnType<typeof setTimeout> = null;

async function handleCopyKey(key: string) {
  try {
    await navigator.clipboard.writeText(key);
    copiedKey.value = key;
    if (copiedTimer) {
      clearTimeout(copiedTimer);
    }
    copiedTimer = setTimeout(() => {
      copiedKey.value = null;
      copiedTimer = null;
    }, 1500);
  } catch (error) {
    console.error('copy access key failed:', error);
  }
}

onBeforeUnmount(() => {
  if (copiedTimer) {
    clearTimeout(copiedTimer);
  }
});

const resetMutation = useResetAccessKeySecret();
const resetSecretVisible = ref(false);
const resetSecretValue = ref('');
const resetSecretFor = ref<AccessKey | null>(null);
const resettingId = ref('');

async function copyResetSecret() {
  try {
    await navigator.clipboard.writeText(resetSecretValue.value);
    notification.success({ message: $t('page.accessKey.secretCopied') });
  } catch (err: unknown) {
    console.error('copy secret failed:', err);
  }
}

function closeResetSecretModal() {
  resetSecretVisible.value = false;
  resetSecretValue.value = '';
  resetSecretFor.value = null;
}

function formatDateTime(value: unknown): string {
  if (!value) return '-';
  return String(value).replace('T', ' ').slice(0, 19);
}

function isExpired(value: unknown): boolean {
  if (!value) return false;
  const ts = new Date(String(value)).getTime();
  return Number.isFinite(ts) && ts < Date.now();
}

const formOptions: VbenFormProps = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.accessKey.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'accessKey',
      label: $t('page.accessKey.accessKeyLabel'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.accessKey.status'),
      componentProps: {
        allowClear: true,
        options: [
          { label: $t('enum.status.ON'), value: 'ON' },
          { label: $t('enum.status.OFF'), value: 'OFF' },
        ],
        placeholder: $t('ui.placeholder.select'),
      },
    },
  ],
};

const gridOptions: VxeGridProps = {
  height: 'auto',
  columns: [
    { title: $t('page.accessKey.name'), field: 'name', minWidth: 160 },
    {
      title: $t('page.accessKey.accessKeyLabel'),
      field: 'accessKey',
      minWidth: 240,
      slots: { default: 'accessKey' },
    },
    {
      title: $t('page.accessKey.status'),
      field: 'status',
      slots: { default: 'status' },
      width: 95,
    },
    {
      title: $t('page.accessKey.expiresAt'),
      field: 'expiresAt',
      slots: { default: 'expiresAt' },
      width: 210,
    },
    {
      title: $t('page.accessKey.lastUsedAt'),
      field: 'lastUsedAt',
      formatter: 'formatDateTime',
      width: 160,
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 160,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 256,
    },
  ],
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await fetchListAccessKeys(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
          }),
        );
      },
    },
  },
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: AccessKeyDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      gridApi.reload();
    }
  },
});

function openDrawer(create: boolean, row?: any) {
  drawerApi.setData({ create, row });
  drawerApi.open();
}

function handleCreate() {
  openDrawer(true);
}

function handleEdit(row: any) {
  openDrawer(false, row);
}

function handleResetSecret(row: AccessKey) {
  if (!row.id) return;
  resettingId.value = row.id;
  resetMutation.mutate(
    { id: row.id },
    {
      onSuccess: (resp) => {
        notification.success({ message: $t('page.accessKey.resetSuccess') });
        resetSecretFor.value = row;
        resetSecretValue.value = resp.secret ?? '';
        resetSecretVisible.value = true;
        gridApi.reload();
      },
      onError: (error) => {
        console.error('reset access key secret failed:', error);
        notification.error({ message: $t('page.accessKey.resetFailed') });
      },
    },
  );
}

function handleDelete(row: AccessKey) {
  if (!row.id) return;
  deleteAccessKey({ id: row.id }).then(
    () => {
      notification.success({
        message: $t('ui.notification.delete_success'),
      });
      gridApi.reload();
    },
    (error) => {
      console.error('delete access key failed:', error);
      notification.error({
        message: $t('ui.notification.delete_failed'),
      });
    },
  );
}

/* 操作列描述符：编辑/重置密钥/删除三钮全行内，两个确认都走 Popconfirm */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'reset-secret',
      label: $t('page.accessKey.resetSecret'),
      icon: h(LucideRefreshCw),
      confirm: { title: $t('page.accessKey.resetConfirm') },
      onClick: handleResetSecret,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('page.accessKey.deleteConfirm', {
          moduleName: $t('page.accessKey.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}

const exportFetcher = (page: number, pageSize: number) =>
  fetchListAccessKeys(new PaginationQuery({ paging: { page, pageSize } }));
void exportFetcher;
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('page.accessKey.moduleName')">
      <template #toolbar-tools>
        <TableExportButton
          class="mr-2"
          :fetcher="exportFetcher"
          :columns="gridOptions.columns"
          filename="access-keys"
        />
        <Button type="primary" class="mr-2 whitespace-nowrap" @click="handleCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </Button>
      </template>
      <template #accessKey="{ row }">
        <div v-if="row.accessKey" class="flex min-w-0 items-center gap-1">
          <span class="truncate font-mono text-xs" :title="row.accessKey">
            {{ row.accessKey }}
          </span>
          <button
            type="button"
            class="inline-flex shrink-0 cursor-pointer items-center rounded p-0.5 text-slate-400 transition-colors hover:bg-slate-200/70 hover:text-slate-700 dark:hover:bg-slate-700/70 dark:hover:text-slate-200"
            :aria-label="row.accessKey"
            @click.stop="handleCopyKey(row.accessKey)"
          >
            <LucideCheck
              v-if="copiedKey === row.accessKey"
              class="h-3.5 w-3.5 text-emerald-500"
            />
            <LucideCopy v-else class="h-3.5 w-3.5" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #status="{ row }">
        <Tag :color="row.status === 'ON' ? 'success' : 'default'">
          {{
            row.status === 'ON'
              ? $t('page.accessKey.statusOn')
              : $t('page.accessKey.statusOff')
          }}
        </Tag>
      </template>
      <template #expiresAt="{ row }">
        <span
          v-if="row.expiresAt"
          class="inline-flex items-center gap-1.5 font-mono text-xs tabular-nums"
        >
          <span :class="isExpired(row.expiresAt) ? 'text-red-500 dark:text-red-400' : undefined">
            {{ formatDateTime(row.expiresAt) }}
          </span>
          <Tag
            v-if="isExpired(row.expiresAt)"
            color="error"
            class="!m-0 text-[11px] leading-4"
          >
            {{ $t('page.accessKey.expired') }}
          </Tag>
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />

    <Modal
      :open="resetSecretVisible"
      :title="$t('page.accessKey.secretDialogTitle')"
      :mask-closable="false"
      width="660px"
      @cancel="closeResetSecretModal"
    >
      <template #footer>
        <Button type="primary" @click="closeResetSecretModal">
          {{ $t('common.confirm') }}
        </Button>
      </template>
      <div class="space-y-3">
        <Alert
          type="warning"
          show-icon
          :message="$t('page.accessKey.secretDialogHint')"
        />
        <div
          class="flex items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50 px-3.5 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
        >
          <code
            class="min-w-0 flex-1 select-all overflow-x-auto whitespace-nowrap font-mono text-xs text-slate-800 dark:text-slate-100"
          >
            {{ resetSecretValue }}
          </code>
          <Button size="small" class="shrink-0" @click="copyResetSecret">
            <template #icon>
              <LucideCopy class="h-3.5 w-3.5" />
            </template>
            {{ $t('page.accessKey.copy') }}
          </Button>
        </div>
        <div
          v-if="resetSecretFor?.accessKey"
          class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400"
        >
          <span>{{ $t('page.accessKey.resetSecretFor') }}:</span>
          <Tag class="!m-0 font-mono text-xs">{{ resetSecretFor.accessKey }}</Tag>
        </div>
      </div>
    </Modal>
  </Page>
</template>
