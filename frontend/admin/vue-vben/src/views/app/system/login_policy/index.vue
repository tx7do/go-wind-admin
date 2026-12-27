<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, ref } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import {
  LucideCheck,
  LucideCopy,
  LucideFilePenLine,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';

import { notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { type authenticationservicev1_LoginPolicy as LoginPolicy } from '#/api';
import {
  fetchListLoginPolicies,
  loginPolicyMethodList,
  loginPolicyMethodToColor,
  loginPolicyMethodToName,
  loginPolicyTypeList,
  loginPolicyTypeToColor,
  loginPolicyTypeToName,
  PaginationQuery,
  useDeleteLoginPolicy,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import LoginPolicyDrawer from './login-policy-drawer.vue';

const { mutateAsync: deleteLoginPolicy } = useDeleteLoginPolicy();
const copiedRowId = ref<null | string>(null);

const formOptions: VbenFormProps = {
  // 默认展开
  // 控制表单是否显示折叠按钮
  showCollapseButton: false,
  // 按下回车时是否提交表单
  submitOnEnter: true,
  wrapperClass: 'grid-cols-1 md:grid-cols-3',
  schema: [
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.loginPolicy.type'),
      componentProps: {
        options: loginPolicyTypeList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'method',
      label: $t('page.loginPolicy.method'),
      componentProps: {
        options: loginPolicyMethodList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'value',
      label: $t('page.loginPolicy.value'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<LoginPolicy> = {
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

        return await fetchListLoginPolicies(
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
      title: $t('page.loginPolicy.targetId'),
      field: 'targetId',
      slots: { default: 'targetId' },
      width: 110,
    },
    {
      title: $t('page.loginPolicy.type'),
      field: 'type',
      slots: { default: 'type' },
      width: 100,
    },
    {
      title: $t('page.loginPolicy.method'),
      field: 'method',
      slots: { default: 'method' },
      width: 120,
    },
    {
      title: $t('page.loginPolicy.value'),
      field: 'value',
      slots: { default: 'value' },
      width: 220,
    },
    { title: $t('page.loginPolicy.reason'), field: 'reason' },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 140,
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
  fetchListLoginPolicies(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // 连接抽离的组件
  connectedComponent: LoginPolicyDrawer,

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
    await deleteLoginPolicy({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('Failed to delete login policy:', error);
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

/* 复制限制值 */
async function handleCopy(rowId: string, text: string) {
  try {
    await navigator.clipboard.writeText(text);
    copiedRowId.value = rowId;
    window.setTimeout(() => {
      if (copiedRowId.value === rowId) {
        copiedRowId.value = null;
      }
    }, 1500);
  } catch (error) {
    console.error('Failed to copy login policy value:', error);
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
          moduleName: $t('page.loginPolicy.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.system.loginPolicy')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="login-policies" />
        <a-button type="primary" class="mr-2 whitespace-nowrap" @click="handleCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </a-button>
      </template>
      <template #targetId="{ row }">
        <span
          v-if="row.targetId && Number(row.targetId) !== 0"
          class="font-mono text-xs tabular-nums"
        >
          {{ row.targetId }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #type="{ row }">
        <a-tag :color="loginPolicyTypeToColor(row.type)">
          {{ loginPolicyTypeToName(row.type) }}
        </a-tag>
      </template>
      <template #method="{ row }">
        <a-tag :color="loginPolicyMethodToColor(row.method)">
          {{ loginPolicyMethodToName(row.method) }}
        </a-tag>
      </template>
      <template #value="{ row }">
        <div v-if="row.value" class="flex min-w-0 items-center gap-1.5">
          <span class="truncate font-mono text-xs" :title="row.value">
            {{ row.value }}
          </span>
          <button
            type="button"
            class="text-primary inline-flex shrink-0 cursor-pointer items-center border-0 bg-transparent p-0 opacity-75 hover:opacity-100"
            @click.stop="handleCopy(String(row.id ?? row.value), row.value)"
          >
            <LucideCheck
              v-if="copiedRowId === String(row.id ?? row.value)"
              class="size-3.5 text-green-500"
            />
            <LucideCopy v-else class="size-3.5" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>
