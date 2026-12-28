<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFilePenLine, LucidePlus, LucideTrash2 } from '@vben/icons';

import { Button, notification, Tag, TypographyText } from 'ant-design-vue';
import dayjs from 'dayjs';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { type internal_messageservicev1_InternalMessageCategory as InternalMessageCategory } from '#/api';
import {
  enableBoolList,
  enableBoolToColor,
  enableBoolToName,
  fetchListMessageCategories,
  PaginationQuery,
  useDeleteMessageCategory,
} from '#/api';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';
import { $t } from '#/locales';

import InternalMessageCategoryDrawer from './internal-message-category-drawer.vue';

const { mutateAsync: deleteMessageCategory } = useDeleteMessageCategory();

const formOptions: VbenFormProps = {
  // 默认展开
  // 控制表单是否显示折叠按钮
  showCollapseButton: false,
  // 按下回车时是否提交表单
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.internalMessageCategory.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.internalMessageCategory.code'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'isEnabled',
      label: $t('ui.table.status'),
      componentProps: {
        options: enableBoolList,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<InternalMessageCategory> = {
  toolbarConfig: {
    custom: true,
    export: true,
    // import: true,
    refresh: true,
    zoom: true,
  },
  exportConfig: {},
  pagerConfig: {
    enabled: false,
  },
  rowConfig: {
    isHover: true,
  },
  height: 'auto',

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await fetchListMessageCategories(
          new PaginationQuery({
            paging: {
              page: page.currentPage,
              pageSize: page.pageSize,
            },
            formValues,
          }),
        );
      },
    },
  },

  columns: [
    {
      title: $t('page.internalMessageCategory.name'),
      field: 'name',
      minWidth: 180,
      slots: { default: 'name' },
    },
    {
      title: $t('page.internalMessageCategory.code'),
      field: 'code',
      minWidth: 220,
      slots: { default: 'code' },
    },
    {
      title: $t('ui.table.sortOrder'),
      field: 'sortOrder',
      width: 72,
      align: 'right',
      slots: { default: 'sortOrder' },
    },
    {
      title: $t('ui.table.status'),
      field: 'isEnabled',
      slots: { default: 'isEnabled' },
      width: 90,
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      width: 168,
      slots: { default: 'createdAt' },
    },
    {
      title: $t('ui.table.remark'),
      field: 'remark',
      minWidth: 120,
      showOverflow: true,
      slots: { default: 'remark' },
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
  fetchListMessageCategories(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // 连接抽离的组件
  connectedComponent: InternalMessageCategoryDrawer,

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
    await deleteMessageCategory({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('Failed to delete internal message category:', error);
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
          moduleName: $t('page.internalMessageCategory.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.internalMessage.internalMessageCategory')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="im-categories" />
        <Button type="primary" class="whitespace-nowrap" @click="handleCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </Button>
      </template>
      <template #name="{ row }">
        <span v-if="row.name" class="font-medium">{{ row.name }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #code="{ row }">
        <TypographyText
          v-if="row.code"
          :copyable="{ text: row.code }"
          class="!mb-0 inline-flex items-center rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
        >
          {{ row.code }}
        </TypographyText>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #sortOrder="{ row }">
        <span class="font-mono text-xs tabular-nums">{{ row.sortOrder ?? 0 }}</span>
      </template>
      <template #isEnabled="{ row }">
        <Tag
          v-if="row.isEnabled !== undefined && row.isEnabled !== null"
          :color="enableBoolToColor(row.isEnabled)"
        >
          {{ enableBoolToName(row.isEnabled) }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #createdAt="{ row }">
        <span v-if="row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(row.createdAt).format('YYYY-MM-DD HH:mm:ss') }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #remark="{ row }">
        <span v-if="row.remark">{{ row.remark }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>
