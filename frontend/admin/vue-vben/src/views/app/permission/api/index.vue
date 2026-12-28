<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFilePenLine, LucidePlus, LucideTrash2 } from '@vben/icons';

import {
  Button,
  notification,
  Popconfirm,
  Tag,
  TypographyText,
} from 'ant-design-vue';
import dayjs from 'dayjs';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  fetchListApis,
  httpMethodTagColor,
  methodList,
  PaginationQuery,
  useDeleteApi,
  useSyncApisApi,
} from '#/api';
import { type permissionservicev1_Api as Api } from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import ApiDrawer from './api-drawer.vue';

const { mutateAsync: deleteApi } = useDeleteApi();
const { mutateAsync: syncApis } = useSyncApisApi();

const formOptions: VbenFormProps = {
  // 默认展开
  // 控制表单是否显示折叠按钮
  showCollapseButton: false,
  // 按下回车时是否提交表单
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'description',
      label: $t('ui.table.description'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'method',
      label: $t('page.api.method'),
      componentProps: {
        options: methodList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'module',
      label: $t('page.api.module'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'path',
      label: $t('page.api.path'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<Api> = {
  toolbarConfig: {
    custom: true,
    export: true,
    // import: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },
  stripe: true,

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {

        return await fetchListApis(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
            orderBy: ['path'],
          }),
        );
      },
    },
  },

  columns: [
    {
      title: $t('ui.table.description'),
      field: 'description',
      align: 'left',
      showOverflow: true,
      slots: { default: 'description' },
    },
    {
      title: $t('page.api.path'),
      field: 'path',
      align: 'left',
      minWidth: 300,
      showOverflow: true,
      slots: { default: 'path' },
    },
    {
      title: $t('page.api.method'),
      field: 'method',
      slots: { default: 'apiMethod' },
      width: 96,
    },
    {
      title: $t('page.api.module'),
      field: 'module',
      align: 'left',
      slots: { default: 'module' },
    },
    {
      title: $t('page.api.moduleDescription'),
      field: 'moduleDescription',
      align: 'left',
      showOverflow: true,
      slots: { default: 'moduleDescription' },
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      slots: { default: 'createdAt' },
      width: 168,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 140,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListApis(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // 连接抽离的组件
  connectedComponent: ApiDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // 关闭时，重载表格数据
      gridApi.reload();
    }
  },
});

/* 打开模态窗口 */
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
    await deleteApi({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('Failed to delete api:', error);
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

async function handleSync() {

  try {
    await syncApis();

    notification.success({
      message: $t('ui.notification.sync_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('Failed to sync apis:', error);
    notification.error({
      message: $t('ui.notification.sync_failed'),
    });
  }
}

function formatDateTime(value?: string) {
  if (!value) return '';
  return dayjs(value).format('YYYY-MM-DD HH:mm:ss');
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
          moduleName: $t('page.api.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.permission.api')">
      <template #toolbar-tools>
        <Popconfirm
          :cancel-text="$t('ui.button.cancel')"
          :ok-text="$t('ui.button.ok')"
          :title="
            $t('ui.text.do_you_want_sync_permissions', {
              moduleName: $t('page.api.moduleName'),
            })
          "
          @confirm="() => handleSync()"
        >
          <Button class="gowind-btn-warning-outline mr-2">
            {{ $t('page.api.button.sync') }}
          </Button>
        </Popconfirm>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="apis" />
        <Button type="primary" class="mr-2 whitespace-nowrap" @click="handleCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </Button>
      </template>
      <template #description="{ row }">
        <span v-if="row.description">{{ row.description }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #path="{ row }">
        <TypographyText
          v-if="row.path"
          :copyable="{ text: row.path }"
          class="!mb-0 inline-flex items-center rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
        >
          {{ row.path }}
        </TypographyText>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #apiMethod="{ row }">
        <Tag
          v-if="row.method"
          :color="httpMethodTagColor(row.method)"
          class="!m-0 font-mono text-[11px]"
        >
          {{ row.method }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #module="{ row }">
        <span
          v-if="row.module"
          class="font-mono text-xs text-slate-500 dark:text-slate-400"
        >
          {{ row.module }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #moduleDescription="{ row }">
        <span v-if="row.moduleDescription">{{ row.moduleDescription }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #createdAt="{ row }">
        <span v-if="row.createdAt" class="font-mono text-xs tabular-nums">
          {{ formatDateTime(row.createdAt) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>
