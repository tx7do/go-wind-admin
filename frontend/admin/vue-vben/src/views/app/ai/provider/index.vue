<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import {
  LucideCheck,
  LucideCopy,
  LucideFilePenLine,
  LucidePlus,
  LucideTrash2,
  LucideZap,
} from '@vben/icons';
import { $t } from '@vben/locales';

import { Button, message, Tag, Tooltip } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  PaginationQuery,
  deleteAiProvider,
  fetchListAiProviders,
  testAiProviderConnection,
} from '#/api';
import type { aiservicev1_AiProvider as AiProvider } from '#/api/generated/admin/service/v1';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import AiProviderDrawer from './ai-provider-drawer.vue';

const copiedId = ref<string | number | null>(null);
let copiedTimer: ReturnType<typeof setTimeout> | null = null;

async function copyEndpoint(row: AiProvider) {
  const text = endpointText(row);
  if (!text || text === '-') return;
  try {
    await navigator.clipboard.writeText(text);
    copiedId.value = row.id ?? null;
    if (copiedTimer) clearTimeout(copiedTimer);
    copiedTimer = setTimeout(() => {
      copiedId.value = null;
    }, 1500);
  } catch (error) {
    console.error('copy endpoint failed:', error);
    message.error(error instanceof Error ? error.message : $t('page.aiProvider.copyFailed'));
  }
}

const formOptions = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.aiProvider.name'),
      componentProps: { allowClear: true },
    },
    {
      component: 'Select',
      fieldName: 'modelType',
      label: $t('page.aiProvider.modelType'),
      componentProps: {
        options: [
          { label: $t('page.aiProvider.modelTypeCloud'), value: 'CLOUD' },
          { label: $t('page.aiProvider.modelTypeLocal'), value: 'LOCAL' },
        ],
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'modelName',
      label: $t('page.aiProvider.modelName'),
      componentProps: { placeholder: $t('ui.placeholder.input'), allowClear: true },
    },
    {
      component: 'Select',
      fieldName: 'isEnabled',
      label: $t('page.aiProvider.isEnabled'),
      componentProps: {
        // 布尔值保持 boolean：PaginationQuery 对字符串追加 __contains，布尔走 EQ（bool 列 LIKE 会 500）
        options: [
          { label: $t('page.aiProvider.enabledOn'), value: true },
          { label: $t('page.aiProvider.enabledOff'), value: false },
        ],
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<AiProvider> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: { isHover: true, keyField: 'id' },
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await fetchListAiProviders(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
          }),
        );
      },
    },
  },
  columns: [
    {
      title: $t('page.aiProvider.name'),
      field: 'name',
      minWidth: 160,
      slots: { default: 'name' },
    },
    {
      title: $t('page.aiProvider.modelType'),
      field: 'modelType',
      width: 110,
      slots: { default: 'modelType' },
    },
    {
      title: $t('page.aiProvider.modelName'),
      field: 'modelName',
      minWidth: 180,
      slots: { default: 'modelName' },
    },
    {
      title: $t('page.aiProvider.endpoint'),
      field: 'endpoint',
      minWidth: 240,
      slots: { default: 'endpoint' },
    },
    {
      title: $t('page.aiProvider.apiKey'),
      field: 'apiKeyHint',
      width: 130,
      slots: { default: 'apiKeyHint' },
    },
    {
      title: $t('page.aiProvider.timeoutSeconds'),
      field: 'timeoutSeconds',
      width: 120,
      slots: { default: 'timeoutSeconds' },
    },
    {
      title: $t('page.aiProvider.isEnabled'),
      field: 'isEnabled',
      width: 90,
      slots: { default: 'isEnabled' },
    },
    {
      title: $t('page.aiProvider.remark'),
      field: 'remark',
      minWidth: 140,
      showOverflow: 'tooltip',
      slots: { default: 'remark' },
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 230,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListAiProviders(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

// connectedComponent 模式：抽屉关闭即刷新列表（vben 惯例，不用 invalidateQueries）
const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: AiProviderDrawer,
  onOpenChange(isOpen) {
    if (!isOpen) gridApi.reload();
  },
});

function handleAdd() {
  drawerApi.setData({ create: true });
  drawerApi.open();
}

function handleEdit(row: AiProvider) {
  drawerApi.setData({ create: false, row });
  drawerApi.open();
}

async function handleDelete(row: AiProvider) {
  try {
    await deleteAiProvider(row.id!);
    await gridApi.reload();
  } catch (error) {
    console.error('delete ai provider failed:', error);
    message.error(error instanceof Error ? error.message : $t('page.aiProvider.deleteFailed'));
  }
}

const testingId = ref<string | undefined>(undefined);

async function handleTestConnection(row: AiProvider) {
  if (!row.id || testingId.value !== undefined) return;
  testingId.value = row.id;
  try {
    const res = await testAiProviderConnection(row.id);
    if (res.ok) {
      message.success(
        $t('page.aiProvider.testConnectionSuccess', {
          model: res.model || '-',
          latencyMs: res.latencyMs ?? 0,
        }),
      );
    } else {
      message.error(
        $t('page.aiProvider.testConnectionFailed', {
          error: res.errorMessage || '-',
        }),
      );
    }
  } catch (error) {
    console.error('test ai provider connection failed:', error);
    message.error(
      error instanceof Error
        ? error.message
        : $t('page.aiProvider.testConnectionError'),
    );
  } finally {
    testingId.value = undefined;
  }
}

function buildRowActions(row: AiProvider): TableAction[] {
  return [
    {
      key: 'test',
      label: $t('page.aiProvider.testConnection'),
      icon: h(LucideZap),
      loading: testingId.value === row.id,
      disabled: testingId.value !== undefined && testingId.value !== row.id,
      onClick: handleTestConnection,
    },
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.aiProvider.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}

function modelTypeLabel(type?: string): string {
  if (type === 'CLOUD') return $t('page.aiProvider.modelTypeCloud');
  if (type === 'LOCAL') return $t('page.aiProvider.modelTypeLocal');
  return type || '-';
}

function modelTypeColor(type?: string): string {
  if (type === 'CLOUD') return 'blue';
  if (type === 'LOCAL') return 'green';
  return 'default';
}

function endpointText(row: AiProvider): string {
  if (row.modelType === 'CLOUD') return row.baseUrl || '';
  if (row.modelType === 'LOCAL') {
    return `${row.localHost || 'localhost'}:${row.localPort ?? 11434}`;
  }
  return '';
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('page.aiProvider.moduleName')">
      <template #toolbar-tools>
        <TableExportButton
          :fetcher="exportFetcher"
          :columns="gridOptions.columns"
          filename="ai-providers"
        />
        <Tooltip :title="$t('page.aiProvider.isDefaultTooltip')">
          <Button type="primary" class="mr-2 whitespace-nowrap" @click="handleAdd">
            <template #icon>
              <LucidePlus />
            </template>
            {{ $t('ui.button.add') }}
          </Button>
        </Tooltip>
      </template>
      <template #name="{ row }">
        <span class="inline-flex items-center gap-1.5">
          <span>{{ row.name }}</span>
          <Tag v-if="row.isDefault" color="blue" class="m-0">
            {{ $t('page.aiProvider.isDefault') }}
          </Tag>
        </span>
      </template>
      <template #modelType="{ row }">
        <Tag v-if="row.modelType" :color="modelTypeColor(row.modelType)" class="m-0">
          {{ modelTypeLabel(row.modelType) }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #modelName="{ row }">
        <span
          v-if="row.modelName"
          class="inline-block max-w-full truncate rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
        >
          {{ row.modelName }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #endpoint="{ row }">
        <div v-if="endpointText(row)" class="inline-flex max-w-full min-w-0 items-center gap-1.5">
          <Tooltip :title="endpointText(row)">
            <span class="min-w-0 truncate font-mono text-xs">
              {{ endpointText(row) }}
            </span>
          </Tooltip>
          <button
            type="button"
            class="shrink-0 rounded border-0 bg-transparent p-0.5 text-slate-400 transition-colors hover:bg-slate-500/10 hover:text-slate-700 dark:hover:text-slate-200"
            @click.stop="copyEndpoint(row)"
          >
            <LucideCheck v-if="copiedId === row.id" class="size-3.5 text-emerald-500" />
            <LucideCopy v-else class="size-3.5" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #apiKeyHint="{ row }">
        <span
          v-if="row.apiKeyHint"
          class="inline-block rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-[11px] text-slate-600 dark:text-slate-300"
        >
          {{ row.apiKeyHint }}
        </span>
        <Tag v-else class="m-0">{{ $t('page.aiProvider.notSet') }}</Tag>
      </template>
      <template #timeoutSeconds="{ row }">
        <span v-if="row.timeoutSeconds != null" class="font-mono text-xs tabular-nums">
          {{ row.timeoutSeconds }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #isEnabled="{ row }">
        <Tag v-if="row.isEnabled" color="success" class="m-0">
          {{ $t('page.aiProvider.enabledOn') }}
        </Tag>
        <Tag v-else class="m-0">{{ $t('page.aiProvider.enabledOff') }}</Tag>
      </template>
      <template #remark="{ row }">
        <span v-if="row.remark">{{ row.remark }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions(row)" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>
