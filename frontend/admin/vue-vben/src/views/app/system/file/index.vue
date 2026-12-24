<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFileDownload, LucideTrash2 } from '@vben/icons';

import { notification, Upload } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { type storageservicev1_File as File } from '#/api';
import {
  fetchListFiles,
  ossProviderColor,
  ossProviderLabel,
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
  schema: [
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
    { title: $t('ui.table.seq'), field: 'id', width: 50 },
    { title: $t('page.file.fileName'), field: 'fileName' },
    { title: $t('page.file.saveFileName'), field: 'saveFileName' },
    { title: $t('page.file.fileDirectory'), field: 'fileDirectory' },
    {
      title: $t('page.file.size'),
      field: 'sizeFormat',
    },
    {
      title: $t('page.file.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 140,
    },
    {
      title: $t('page.file.provider'),
      field: 'provider',
      fixed: 'right',
      slots: { default: 'provider' },
      width: 90,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 135,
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
  } catch {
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
