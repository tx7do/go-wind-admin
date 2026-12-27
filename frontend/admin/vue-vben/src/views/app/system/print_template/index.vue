<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, onBeforeUnmount, ref } from 'vue';

import { Page, type VbenFormProps } from '@vben/common-ui';
import { LucideBot, LucideCheck, LucideCopy, LucideFilePenLine, LucidePlus, LucideTrash2 } from '@vben/icons';

import { Button, notification, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  fetchListPrintTemplates,
  PaginationQuery,
  useDeletePrintTemplate,
} from '#/api';
import { type printservicev1_PrintTemplate as PrintTemplate } from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import DesignerDrawer from './designer-drawer.vue';
import AiGenerateDrawer from './ai-generate-drawer.vue';

const { mutateAsync: deleteTemplate } = useDeletePrintTemplate();

const formOptions: VbenFormProps = {
  showCollapseButton: false,
  submitOnEnter: true,
  wrapperClass: 'grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5',
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.printTemplate.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.printTemplate.code'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'resourceKey',
      label: $t('page.printTemplate.resourceKey'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'isEnabled',
      label: $t('page.printTemplate.isEnabled'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        options: [
          { label: $t('page.printTemplate.enabledTag'), value: true },
          { label: $t('page.printTemplate.disabledTag'), value: false },
        ],
      },
    },
    {
      component: 'Select',
      fieldName: 'isBuiltIn',
      label: $t('page.printTemplate.isBuiltIn'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        options: [
          { label: $t('page.printTemplate.builtInTag'), value: true },
          { label: $t('page.printTemplate.customTag'), value: false },
        ],
      },
    },
  ],
};

const gridOptions: VxeGridProps<PrintTemplate> = {
  toolbarConfig: {
    custom: true,
    export: false,
    refresh: true,
    zoom: true,
  },
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },
  height: 'auto',
  stripe: false,

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await fetchListPrintTemplates(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
          }),
        );
      },
    },
  },

  columns: [
    { title: $t('page.printTemplate.name'), field: 'name', minWidth: 190, showOverflow: 'title' },
    {
      title: $t('page.printTemplate.code'),
      field: 'code',
      minWidth: 210,
      slots: { default: 'code' },
    },
    {
      title: $t('page.printTemplate.resourceKey'),
      field: 'resourceKey',
      minWidth: 150,
      slots: { default: 'resourceKey' },
    },
    {
      title: $t('page.printTemplate.paperSize'),
      field: 'paperSize',
      width: 100,
      slots: { default: 'paperSize' },
    },
    {
      title: $t('page.printTemplate.orientation'),
      field: 'orientation',
      width: 100,
      slots: { default: 'orientation' },
    },
    {
      title: $t('page.printTemplate.isEnabled'),
      field: 'isEnabled',
      width: 90,
      slots: { default: 'isEnabled' },
    },
    {
      title: $t('page.printTemplate.isBuiltIn'),
      field: 'isBuiltIn',
      width: 90,
      slots: { default: 'isBuiltIn' },
    },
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
      // 编辑+复制+删除 三钮实测 159px + 单元格开销 21px = 180 贴边，留 10px 余量
      width: 190,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListPrintTemplates(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const designerRef = ref();
const aiDialogRef = ref();

const copiedCode = ref<string | null>(null);
let copyTimer: number | undefined;

async function handleCopyCode(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    copiedCode.value = text;
    if (copyTimer) window.clearTimeout(copyTimer);
    copyTimer = window.setTimeout(() => {
      if (copiedCode.value === text) copiedCode.value = null;
    }, 1500);
  } catch (error) {
    console.error('copy template code failed:', error);
  }
}

onBeforeUnmount(() => {
  if (copyTimer) window.clearTimeout(copyTimer);
});

/* AI 生成成功：伪模板（payload+基础信息）交给设计器 ai 模式预览确认 */
function handleAiGenerated(template: any) {
  designerRef.value?.open({ ai: true, row: template });
}

function handleSuccess() {
  gridApi.reload();
}

/* 创建 */
function handleCreate() {
  designerRef.value?.open({ create: true });
}

/* 编辑 */
function handleEdit(row: any) {
  designerRef.value?.open({ row });
}

/* 复制派生（预填，保存走新建） */
function handleCopy(row: any) {
  designerRef.value?.open({ copy: true, row });
}

/* 删除 */
async function handleDelete(row: any) {
  try {
    await deleteTemplate({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('delete print template failed:', error);
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

/* 操作列描述符：编辑/复制行内、删除 Popconfirm 确认（内置行 hidden 剔除） */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'copy',
      label: $t('common.copy'),
      icon: h(LucideCopy),
      onClick: handleCopy,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      hidden: true, // 占位：具体行在渲染闭包里按 isBuiltIn 计算（见模板内联）
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.printTemplate.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}

/* 每行独立描述符：内置行剔除删除 */
function rowActions(row: PrintTemplate): TableAction[] {
  return buildRowActions()
    .map((a) =>
      a.key === 'delete' ? { ...a, hidden: !!row.isBuiltIn } : a,
    );
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.system.printTemplates')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="print-templates" />
        <Button class="ml-2" @click="aiDialogRef?.open()">
          <template #icon><LucideBot /></template>
          {{ $t('page.printTemplate.aiGenerate') }}
        </Button>
        <Button type="primary" class="ml-2 whitespace-nowrap" @click="handleCreate">
          <template #icon><LucidePlus /></template>
          {{ $t('ui.button.add') }}
        </Button>
      </template>
      <template #code="{ row }">
        <div v-if="row.code" class="flex min-w-0 items-center gap-1.5">
          <span class="truncate font-mono text-xs" :title="row.code">{{ row.code }}</span>
          <button
            type="button"
            class="inline-flex shrink-0 cursor-pointer items-center border-0 bg-transparent p-0 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200"
            @click.stop="handleCopyCode(row.code)"
          >
            <LucideCheck v-if="copiedCode === row.code" class="h-3.5 w-3.5 text-emerald-500" />
            <LucideCopy v-else class="h-3.5 w-3.5" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #resourceKey="{ row }">
        <span
          v-if="row.resourceKey"
          class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs"
        >
          {{ row.resourceKey }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #paperSize="{ row }">
        <span
          v-if="row.paperSize"
          class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs"
        >
          {{ row.paperSize }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #orientation="{ row }">
        {{ row.orientation === 'landscape' ? $t('page.printTemplate.landscape') : $t('page.printTemplate.portrait') }}
      </template>
      <template #isEnabled="{ row }">
        <Tag :color="row.isEnabled ? 'green' : 'default'">
          {{ row.isEnabled ? $t('page.printTemplate.enabledTag') : $t('page.printTemplate.disabledTag') }}
        </Tag>
      </template>
      <template #isBuiltIn="{ row }">
        <Tag :color="row.isBuiltIn ? 'gold' : 'default'">
          {{ row.isBuiltIn ? $t('page.printTemplate.builtInTag') : $t('page.printTemplate.customTag') }}
        </Tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="rowActions(row)" />
      </template>
    </Grid>
    <DesignerDrawer ref="designerRef" @success="handleSuccess" />
    <AiGenerateDrawer ref="aiDialogRef" @generated="handleAiGenerated" />
  </Page>
</template>
