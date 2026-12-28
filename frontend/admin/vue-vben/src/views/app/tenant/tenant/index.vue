<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, onBeforeUnmount, ref } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import {
  createIconifyIcon,
  LucideCheck,
  LucideCopy,
  LucideFilePenLine,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';
// 包内 iconify 集未导出 ArchiveRestore —— 宿主自建（同 createIconifyIcon 工厂）

const LucideArchiveRestore = createIconifyIcon('lucide:archive-restore');

import {
  Button,
  notification,
  RadioButton,
  RadioGroup,
  Tag,
} from 'ant-design-vue';
import dayjs from 'dayjs';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { type identityservicev1_Tenant as Tenant } from '#/api';
import {
  fetchListTenants,
  fetchTrashTenants,
  PaginationQuery,
  tenantAuditStatusList,
  tenantAuditStatusToColor,
  tenantAuditStatusToName,
  tenantStatusList,
  tenantStatusToColor,
  tenantStatusToName,
  tenantTypeList,
  tenantTypeToColor,
  tenantTypeToName,
  useDeleteTenant,
  usePurgeTenant,
  useRestoreTenant,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import TenantDrawer from './tenant-drawer.vue';

const { mutateAsync: deleteTenant } = useDeleteTenant();
const { mutateAsync: restoreTenant } = useRestoreTenant();
const { mutateAsync: purgeTenant } = usePurgeTenant();

// 回收站二态（issue #3）：active=在营名录 / trash=已删除（停车）租户
const viewMode = ref<'active' | 'trash'>('active');

const copiedCode = ref<string | null>(null);
let copyTimer: ReturnType<typeof setTimeout> | undefined;

async function handleCopyCode(code: string) {
  try {
    await navigator.clipboard.writeText(code);
    copiedCode.value = code;
    if (copyTimer) clearTimeout(copyTimer);
    copyTimer = setTimeout(() => {
      if (copiedCode.value === code) {
        copiedCode.value = null;
      }
    }, 1500);
  } catch (error) {
    console.error('Failed to copy tenant code:', error);
  }
}

onBeforeUnmount(() => {
  if (copyTimer) clearTimeout(copyTimer);
});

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
      label: $t('page.tenant.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.tenant.code'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.tenant.type'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: tenantTypeList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'auditStatus',
      label: $t('page.tenant.auditStatus'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: tenantAuditStatusList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('ui.table.status'),
      componentProps: {
        options: tenantStatusList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<Tenant> = {
  height: 'auto',
  stripe: false,
  toolbarConfig: {
    custom: true,
    export: true,
    import: false,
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

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const fetcher =
          viewMode.value === 'trash' ? fetchTrashTenants : fetchListTenants;
        return await fetcher(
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
    { title: $t('page.tenant.name'), field: 'name', width: 190 },
    {
      title: $t('page.tenant.code'),
      field: 'code',
      width: 180,
      slots: { default: 'code' },
    },
    {
      title: $t('page.tenant.adminUserName'),
      field: 'adminUserName',
      width: 150,
      slots: { default: 'admin-user-name' },
    },
    {
      title: $t('page.tenant.type'),
      field: 'type',
      slots: { default: 'type' },
      width: 95,
    },
    {
      title: $t('page.tenant.auditStatus'),
      field: 'auditStatus',
      slots: { default: 'audit-status' },
      width: 95,
    },
    {
      title: $t('ui.table.status'),
      field: 'status',
      slots: { default: 'status' },
      width: 95,
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      slots: { default: 'created-at' },
      width: 170,
    },
    {
      title: $t('page.tenant.memberCount'),
      field: 'memberCount',
      width: 96,
      align: 'right',
      slots: { default: 'member-count' },
    },
    {
      title: $t('ui.table.remark'),
      field: 'remark',
      slots: { default: 'remark' },
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 160,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListTenants(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // 连接抽离的组件
  connectedComponent: TenantDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // 关闭时，重载表格数据
      gridApi.reload();
    }
  },
});

/* 打开模态窗口 */
function openModal(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });

  drawerApi.open();
}

/* 创建 */
function handleCreate() {

  openModal(true);
}

/* 编辑 */
function handleEdit(row: any) {
  openModal(false, row);
}

/* 删除 */
async function handleDelete(row: any) {

  try {
    await deleteTenant({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('Failed to delete tenant:', error);
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

/* 回收站：恢复停车租户（code/name 已被在营租户占用时后端报错） */
async function handleRestore(row: any) {
  try {
    await restoreTenant({ id: row.id });
    notification.success({ message: $t('page.tenant.restoreSuccess') });
    await gridApi.reload();
  } catch (error: any) {
    console.error('Failed to restore tenant:', error);
    notification.error({
      message: error?.message || $t('ui.notification.delete_failed'),
    });
  }
}

/* 回收站：彻底删除（不可逆） */
async function handlePurge(row: any) {
  try {
    await purgeTenant({ id: row.id });
    notification.success({ message: $t('page.tenant.purgeSuccess') });
    await gridApi.reload();
  } catch (error: any) {
    console.error('Failed to purge tenant:', error);
    notification.error({
      message: error?.message || $t('ui.notification.delete_failed'),
    });
  }
}

/* 回收站模式切换：重查（视图切换由 query 分叉承担） */
function handleViewModeChange(mode: 'active' | 'trash') {
  viewMode.value = mode;
  gridApi.reload();
}

/* 操作列描述符：在营=编辑/删除，回收站=恢复/彻底删除（≤3 个全行内，定式由 TableActions 统一执行） */
function buildRowActions(): TableAction[] {
  if (viewMode.value === 'trash') {
    return [
      {
        key: 'restore',
        label: $t('page.tenant.restore'),
        icon: h(LucideArchiveRestore),
        success: true,
        confirm: {
          title: $t('page.tenant.restoreConfirm', {
            moduleName: $t('page.tenant.moduleName'),
          }),
        },
        onClick: handleRestore,
      },
      {
        key: 'purge',
        label: $t('page.tenant.purge'),
        icon: h(LucideTrash2),
        danger: true,
        confirm: {
          title: $t('page.tenant.purgeConfirmTitle'),
          description: $t('page.tenant.purgeConfirmDesc'),
        },
        onClick: handlePurge,
      },
    ];
  }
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
          moduleName: $t('page.tenant.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid
      :table-title="
        viewMode === 'trash'
          ? $t('page.tenant.trash')
          : $t('menu.tenant.member')
      "
    >
      <template #toolbar-tools>
        <RadioGroup
          size="small"
          :value="viewMode"
          class="mr-2"
          @change="(e: any) => handleViewModeChange(e.target.value)"
        >
          <RadioButton value="active">
            {{ $t('page.tenant.activeTenants') }}
          </RadioButton>
          <RadioButton value="trash">
            {{ $t('page.tenant.trash') }}
          </RadioButton>
        </RadioGroup>
        <TableExportButton
          v-if="viewMode === 'active'"
          :fetcher="exportFetcher"
          :columns="gridOptions.columns"
          filename="tenants"
        />
        <Button
          v-if="viewMode === 'active'"
          type="primary"
          class="mr-2 whitespace-nowrap"
          @click="handleCreate"
        >
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </Button>
      </template>

      <template #code="{ row }">
        <div
          v-if="row.code"
          class="inline-flex max-w-[155px] items-center gap-1 rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
        >
          <span class="truncate">{{ row.code }}</span>
          <button
            type="button"
            class="shrink-0 text-slate-400 transition-colors hover:text-slate-700 dark:hover:text-slate-100"
            @click.stop="handleCopyCode(row.code)"
          >
            <LucideCheck
              v-if="copiedCode === row.code"
              class="h-3 w-3 text-emerald-500"
            />
            <LucideCopy v-else class="h-3 w-3" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #admin-user-name="{ row }">
        <span v-if="row.adminUserName" class="font-mono text-xs">
          {{ row.adminUserName }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #status="{ row }">
        <Tag :color="tenantStatusToColor(row.status)">
          {{ tenantStatusToName(row.status) }}
        </Tag>
      </template>
      <template #type="{ row }">
        <Tag :color="tenantTypeToColor(row.type)">
          {{ tenantTypeToName(row.type) }}
        </Tag>
      </template>
      <template #audit-status="{ row }">
        <Tag
          v-if="row.auditStatus"
          :color="tenantAuditStatusToColor(row.auditStatus)"
          class="m-0"
        >
          {{ tenantAuditStatusToName(row.auditStatus) || row.auditStatus }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #created-at="{ row }">
        <span v-if="row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(row.createdAt).format('YYYY-MM-DD HH:mm:ss') }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #member-count="{ row }">
        <span class="font-mono text-xs tabular-nums">
          {{ row.memberCount ?? 0 }}
        </span>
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
