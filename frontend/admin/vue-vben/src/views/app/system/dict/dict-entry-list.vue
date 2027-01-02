<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { computed, h, watch } from 'vue';

import { useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFilePenLine, LucideTrash2 } from '@vben/icons';

import { notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import TableAddButton from '#/components/TableAddButton.vue';
import TableExportButton from '#/components/TableExportButton.vue';
import { type dictservicev1_DictEntry as DictEntry } from '#/api';
import { enableBoolToColor, enableBoolToName, useDeleteDictEntry } from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import {
  getEntryLabel,
  useDictViewStore,
} from '#/views/app/system/dict/dict-view.state';

import DictEntryDrawer from './dict-entry-drawer.vue';

const { mutateAsync: deleteDictEntry } = useDeleteDictEntry();
const dictViewStore = useDictViewStore();

const formOptions: VbenFormProps = {
  // 默认展开
  // 控制表单是否显示折叠按钮
  showCollapseButton: false,
  // 按下回车时是否提交表单
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'entry_label',
      label: $t('page.dict.entryLabel'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'entry_value',
      label: $t('page.dict.entryValue'),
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
        allowClear: true,
        options: [
          { value: true, label: $t('enum.enable.true') },
          { value: false, label: $t('enum.enable.false') },
        ],
        placeholder: $t('ui.placeholder.select'),
      },
    },
  ],
};

const gridOptions: VxeGridProps<DictEntry> = {
  stripe: false,
  height: 'auto',

  toolbarConfig: {
    custom: false,
    export: false,
    import: false,
    refresh: true,
    zoom: false,
  },
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
    isCurrent: false,
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await dictViewStore.fetchEntryList(
          dictViewStore.currentTypeId,
          page.currentPage,
          page.pageSize,
          formValues,
        );
      },
    },
  },

  columns: [
    {
      title: $t('page.dict.entryLabel'),
      field: 'entryLabel',
      slots: { default: 'entryLabel' },
      minWidth: 95,
      fixed: 'left',
      align: 'left',
    },
    {
      title: $t('page.dict.entryValue'),
      field: 'entryValue',
      minWidth: 95,
      align: 'left',
      slots: { default: 'entryValue' },
    },
    {
      title: $t('page.dict.numericValue'),
      field: 'numericValue',
      minWidth: 95,
      align: 'right',
      slots: { default: 'numericValue' },
    },
    {
      title: $t('ui.table.sortOrder'),
      field: 'sortOrder',
      minWidth: 95,
      align: 'right',
      slots: { default: 'sortOrder' },
    },
    {
      title: $t('ui.table.status'),
      field: 'isEnabled',
      slots: { default: 'isEnabled' },
      minWidth: 95,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      minWidth: 140,
    },
  ],
};

const tableTitle = computed(() => {
  const current = dictViewStore.currentType;
  if (!current) {
    return $t('page.dict.dictEntryList');
  }
  return current.typeCode ? `${current.typeName} (${current.typeCode})` : current.typeName;
});

const exportFetcher = (page: number, pageSize: number) =>
  dictViewStore.fetchEntryList(dictViewStore.currentTypeId, page, pageSize, {});

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: DictEntryDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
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
    await deleteDictEntry({ ids: [row.id] });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('删除字典条目失败', error);
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

watch(
  () => dictViewStore.currentTypeId,
  () => {
    gridApi.reload();
  },
);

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
          moduleName: $t('page.dict.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Grid :table-title="tableTitle">
    <template #table-title>
      <div
        v-if="dictViewStore.currentType"
        class="mr-2 flex items-center gap-2 text-[15px] font-medium"
      >
        <span>{{ dictViewStore.currentType.typeName }}</span>
        <span
          v-if="dictViewStore.currentType.typeCode"
          class="rounded bg-blue-500/10 px-1.5 py-0.5 font-mono text-xs font-normal text-blue-500 dark:text-blue-400"
        >
          {{ dictViewStore.currentType.typeCode }}
        </span>
      </div>
      <div v-else class="mr-2 text-[15px] font-medium">
        {{ $t('page.dict.dictEntryList') }}
      </div>
    </template>
    <template #toolbar-tools>
          <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="export" />
          <TableAddButton @click="handleCreate" />
    </template>
    <template #entryValue="{ row }">
      <span class="font-mono text-xs">{{ row.entryValue || '-' }}</span>
    </template>
    <template #numericValue="{ row }">
      <span class="font-mono tabular-nums">{{ row.numericValue ?? '-' }}</span>
    </template>
    <template #sortOrder="{ row }">
      <span class="font-mono tabular-nums">{{ row.sortOrder ?? '-' }}</span>
    </template>
    <template #isEnabled="{ row }">
      <a-tag :color="enableBoolToColor(row.isEnabled)">
        {{ enableBoolToName(row.isEnabled) }}
      </a-tag>
    </template>
    <template #entryLabel="{ row }">
      {{ getEntryLabel(row) }}
    </template>
    <template #action="{ row }">
      <TableActions :row="row" :actions="buildRowActions()" />
    </template>
  </Grid>
  <Drawer />
</template>
