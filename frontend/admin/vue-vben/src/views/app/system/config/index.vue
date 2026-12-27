<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { computed, h, onBeforeUnmount, ref } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import {
  LucideCheck,
  LucideCopy,
  LucideFilePenLine,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';

import { Button, notification, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  configValueTypeList,
  configValueTypeToColor,
  configValueTypeToName,
  fetchListConfigs,
  PaginationQuery,
  useDeleteConfig,
} from '#/api';
import { type configservicev1_Config as SysConfig } from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import ConfigDrawer from './config-drawer.vue';

const { mutateAsync: deleteConfig } = useDeleteConfig();

const copiedKey = ref<string | null>(null);
let copiedTimer: ReturnType<typeof setTimeout> | null = null;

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
    console.error('copy config key failed:', error);
  }
}

onBeforeUnmount(() => {
  if (copiedTimer) {
    clearTimeout(copiedTimer);
  }
});

const builtInOptions = computed(() => [
  { label: $t('page.config.builtInTag'), value: true },
  { label: $t('page.config.customTag'), value: false },
]);

const formOptions: VbenFormProps = {
  // 默认展开
  // 控制表单是否显示折叠按钮
  showCollapseButton: false,
  // 按下回车时是否提交表单
  submitOnEnter: true,
  wrapperClass: 'grid-cols-1 md:grid-cols-2 lg:grid-cols-4',
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.config.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'key',
      label: $t('page.config.key'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'valueType',
      label: $t('page.config.valueType'),
      componentProps: {
        options: configValueTypeList,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'isBuiltIn',
      label: $t('page.config.isBuiltIn'),
      componentProps: {
        options: builtInOptions,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<SysConfig> = {
  toolbarConfig: {
    custom: true,
    export: true,
    refresh: true,
    zoom: true,
  },
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },
  height: 'auto',
  stripe: true,

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await fetchListConfigs(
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
      title: $t('page.config.name'),
      field: 'name',
      minWidth: 260,
      showOverflow: true,
    },
    {
      title: $t('page.config.key'),
      field: 'key',
      minWidth: 230,
      slots: { default: 'key' },
    },
    {
      title: $t('page.config.value'),
      field: 'value',
      minWidth: 180,
      showOverflow: 'title',
      slots: { default: 'value' },
    },
    {
      title: $t('page.config.valueType'),
      field: 'valueType',
      slots: { default: 'valueType' },
      width: 100,
    },
    {
      title: $t('page.config.isBuiltIn'),
      field: 'isBuiltIn',
      slots: { default: 'isBuiltIn' },
      width: 100,
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 180,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 150,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListConfigs(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // 连接抽离的组件
  connectedComponent: ConfigDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // 关闭时，重载表格数据
      gridApi.reload();
    }
  },
});

function openDrawer(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });
  drawerApi.open();
}

/* 创建 */
function handleCreate() {
  openDrawer(true);
}

/* 编辑 */
function handleEdit(row: any) {
  openDrawer(false, row);
}

/* 删除 */
async function handleDelete(row: any) {
  try {
    await deleteConfig({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('delete config failed:', error);
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

/* 操作列描述符：编辑行内、删除 Popconfirm 确认（≤3 个全行内，定式由 TableActions 统一执行） */
function buildRowActions(): TableAction[] {
  return [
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
          moduleName: $t('page.config.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.system.config')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="configs" />
        <Button type="primary" class="mr-2 whitespace-nowrap" @click="handleCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </Button>
      </template>
      <template #key="{ row }">
        <div v-if="row.key" class="flex min-w-0 items-center gap-1">
          <span class="truncate font-mono text-xs" :title="row.key">
            {{ row.key }}
          </span>
          <button
            type="button"
            class="inline-flex shrink-0 cursor-pointer items-center rounded p-0.5 text-slate-400 transition-colors hover:bg-slate-200/70 hover:text-slate-700 dark:hover:bg-slate-700/70 dark:hover:text-slate-200"
            :aria-label="row.key"
            @click.stop="handleCopyKey(row.key)"
          >
            <LucideCheck v-if="copiedKey === row.key" class="h-3.5 w-3.5 text-emerald-500" />
            <LucideCopy v-else class="h-3.5 w-3.5" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #value="{ row }">
        <span
          v-if="row.value !== undefined && row.value !== null && row.value !== ''"
          class="font-mono text-xs"
        >
          {{ row.value }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #valueType="{ row }">
        <Tag :color="configValueTypeToColor(row.valueType)">
          {{ configValueTypeToName(row.valueType) }}
        </Tag>
      </template>
      <template #isBuiltIn="{ row }">
        <Tag :color="row.isBuiltIn ? 'gold' : 'default'">
          {{ row.isBuiltIn ? $t('page.config.builtInTag') : $t('page.config.customTag') }}
        </Tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>
