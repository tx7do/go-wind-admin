<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';
import { useRouter } from 'vue-router';

import { Page, type VbenFormProps } from '@vben/common-ui';
import { LucideFilePenLine, LucidePlus, LucideTrash2 } from '@vben/icons';

import { Button, notification, Tag } from 'ant-design-vue';
import dayjs from 'dayjs';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { type internal_messageservicev1_InternalMessage as InternalMessage } from '#/api';
import {
  fetchListInternalMessages,
  internalMessageStatusColor,
  internalMessageStatusLabel,
  internalMessageStatusList,
  internalMessageTypeColor,
  internalMessageTypeLabel,
  internalMessageTypeList,
  PaginationQuery,
  useDeleteInternalMessage,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

const router = useRouter();
const { mutateAsync: deleteInternalMessage } = useDeleteInternalMessage();

const formOptions: VbenFormProps = {
  // 默认展开
  // 控制表单是否显示折叠按钮
  showCollapseButton: false,
  // 按下回车时是否提交表单
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'title',
      label: $t('page.internalMessage.title'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.internalMessage.status'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: internalMessageStatusList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.internalMessage.type'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: internalMessageTypeList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        showSearch: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<InternalMessage> = {
  toolbarConfig: {
    custom: true,
    export: true,
    // import: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  exportConfig: {},
  pagerConfig: {
    enabled: false,
  },
  rowConfig: {
    isHover: true,
  },
  stripe: true,

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {

        return await fetchListInternalMessages(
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
      title: $t('page.internalMessage.title'),
      field: 'title',
      minWidth: 240,
      align: 'left',
      slots: { default: 'title' },
    },
    {
      title: $t('page.internalMessage.categoryName'),
      field: 'categoryName',
      width: 140,
      slots: { default: 'categoryName' },
    },
    {
      title: $t('page.internalMessage.status'),
      field: 'status',
      width: 110,
      slots: { default: 'status' },
    },
    {
      title: $t('page.internalMessage.type'),
      field: 'type',
      width: 110,
      slots: { default: 'type' },
    },
    {
      title: $t('page.internalMessage.senderName'),
      field: 'senderName',
      width: 130,
      slots: { default: 'senderName' },
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      width: 168,
      slots: { default: 'createdAt' },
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
  fetchListInternalMessages(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

/* 创建 */
function handleCreate() {
  void router.push('/internal-message/messages/create');
}

/* 编辑 */
function handleEdit(row: any) {
  void router.push(`/internal-message/messages/edit/${row.id}`);
}

/* 删除 */
async function handleDelete(row: any) {

  try {
    await deleteInternalMessage({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('Failed to delete internal message:', error);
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
          moduleName: $t('page.internalMessage.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.internalMessage.internalMessage')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="im-messages" />
        <Button type="primary" class="mr-2 whitespace-nowrap" @click="handleCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </Button>
      </template>
      <template #title="{ row }">
        <button
          v-if="row.title"
          type="button"
          class="cursor-pointer border-0 bg-transparent p-0 text-left font-medium text-blue-600 transition-colors hover:underline dark:text-blue-400"
          @click="handleEdit(row)"
        >
          {{ row.title }}
        </button>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #categoryName="{ row }">
        <Tag v-if="row.categoryName" class="!m-0">
          {{ row.categoryName }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #status="{ row }">
        <Tag v-if="row.status" :color="internalMessageStatusColor(row.status)">
          {{ internalMessageStatusLabel(row.status) }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #type="{ row }">
        <Tag v-if="row.type" :color="internalMessageTypeColor(row.type)">
          {{ internalMessageTypeLabel(row.type) }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #senderName="{ row }">
        <span v-if="row.senderName" class="font-mono text-xs">
          {{ row.senderName }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #createdAt="{ row }">
        <span v-if="row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(row.createdAt).format('YYYY-MM-DD HH:mm:ss') }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
  </Page>
</template>
