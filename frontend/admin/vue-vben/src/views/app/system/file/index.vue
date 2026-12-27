<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, ref } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideCheck, LucideCopy, LucideFileDownload, LucideTrash2 } from '@vben/icons';

import { notification, Upload } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { type storageservicev1_File as File } from '#/api';
import {
  fetchListFiles,
  ossProviderColor,
  ossProviderLabel,
  ossProviderList,
  PaginationQuery,
  useDeleteFile,
  useDownloadFile,
  useUploadFile,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import FileDrawer from './file-drawer.vue';

const { mutateAsync: deleteFile } = useDeleteFile();
const { mutateAsync: uploadFile } = useUploadFile();
const { mutateAsync: downloadMinioFile } = useDownloadFile();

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
      fieldName: 'fileName',
      label: $t('page.file.fileName'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'fileDirectory',
      label: $t('page.file.fileDirectory'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'provider',
      label: $t('page.file.provider'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: ossProviderList.value,
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'saveFileName',
      label: $t('page.file.saveFileName'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<File> = {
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

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {

        return await fetchListFiles(
          new PaginationQuery({
            paging: {
              page: page.currentPage,
              pageSize: page.pageSize,
            },
            formValues,
            orderBy: ['-created_at'],
          }),
        );
      },
    },
  },

  columns: [
    {
      title: $t('page.file.fileName'),
      field: 'fileName',
      minWidth: 160,
      showOverflow: true,
    },
    {
      title: $t('page.file.saveFileName'),
      field: 'saveFileName',
      width: 260,
      slots: { default: 'saveFileName' },
    },
    {
      title: $t('page.file.fileDirectory'),
      field: 'fileDirectory',
      minWidth: 150,
      showOverflow: true,
    },
    {
      title: $t('page.file.size'),
      field: 'sizeFormat',
      width: 120,
      align: 'right',
      slots: { default: 'sizeFormat' },
    },
    {
      title: $t('page.file.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 160,
    },
    {
      title: $t('page.file.provider'),
      field: 'provider',
      slots: { default: 'provider' },
      width: 120,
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
  fetchListFiles(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer] = useVbenDrawer({
  // 连接抽离的组件
  connectedComponent: FileDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // 关闭时，重载表格数据
      gridApi.reload();
    }
  },
});

async function handleUploadFile(options: any) {
  const { file, onSuccess, onError } = options;


  try {
    const res = await uploadFile({
      bucketName: 'images',
      fileDirectory: 'temp',
      file,
      method: 'post',
    });

    onSuccess?.(res ?? {}, file);

    await gridApi.reload();

    notification.success({
      message: $t('ui.notification.upload_success'),
    });
  } catch (error) {
    console.error('上传文件失败', error);

    try {
      onError?.(error, file);
    } catch (callbackError) {
      console.warn('[file] upload onError callback failed', callbackError);
    }

    notification.error({
      message: $t('ui.notification.upload_failed'),
    });
  }
}

async function handleDownloadFile(row: any) {
  const objectName = row ? `${row.fileDirectory}/${row.saveFileName}` : '';
  await downloadMinioFile({
    bucketName: row.bucketName,
    objectName,
    preferPresignedUrl: true,
  });
}

/* 删除 */
async function handleDelete(row: any) {

  try {
    await deleteFile({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch (error) {
    console.error('删除文件失败', error);
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

const copiedRowId = ref<string | null>(null);

async function handleCopy(rowId: string | undefined, text: string) {
  try {
    await navigator.clipboard.writeText(text);
    copiedRowId.value = rowId ?? text;
    window.setTimeout(() => {
      if (copiedRowId.value === (rowId ?? text)) {
        copiedRowId.value = null;
      }
    }, 1500);
  } catch (error) {
    console.error('复制失败', error);
  }
}

/* 操作列描述符：下载行内、删除 Popconfirm 确认（≤3 个全行内，定式由 TableActions 统一执行） */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'download',
      label: $t('ui.button.download'),
      icon: h(LucideFileDownload),
      onClick: handleDownloadFile,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.file.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.system.file')">
      <template #toolbar-tools>
        <Upload :multiple="false" :custom-request="handleUploadFile">
          <a-button class="mr-2" type="primary">
            {{ $t('page.file.button.upload') }}
          </a-button>
        </Upload>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="files" />
      </template>
      <template #saveFileName="{ row }">
        <div v-if="row.saveFileName" class="flex min-w-0 items-center gap-1.5">
          <span
            class="truncate font-mono text-xs"
            :title="row.saveFileName"
          >
            {{ row.saveFileName }}
          </span>
          <button
            type="button"
            class="text-primary inline-flex shrink-0 cursor-pointer items-center border-0 bg-transparent p-0 opacity-75 hover:opacity-100"
            @click.stop="handleCopy(String(row.id ?? row.saveFileName), row.saveFileName)"
          >
            <LucideCheck
              v-if="copiedRowId === String(row.id ?? row.saveFileName)"
              class="size-3.5 text-green-500"
            />
            <LucideCopy v-else class="size-3.5" />
          </button>
        </div>
        <span v-else>-</span>
      </template>
      <template #sizeFormat="{ row }">
        <span class="font-mono tabular-nums">{{ row.sizeFormat || '-' }}</span>
      </template>
      <template #provider="{ row }">
        <a-tag :color="ossProviderColor(row.provider)">
          {{ ossProviderLabel(row.provider) }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>
