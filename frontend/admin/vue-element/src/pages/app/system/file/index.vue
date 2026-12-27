<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @toolbar="handleToolbar" @operate="handleOperate">
      <!-- 存储名称 -->
      <template #saveFileName="scope: any">
        <div v-if="scope.row.saveFileName" class="flex items-center gap-1.5 min-w-0">
          <ElTooltip :content="scope.row.saveFileName" placement="top" :show-after="300">
            <span class="truncate font-mono text-xs">{{ scope.row.saveFileName }}</span>
          </ElTooltip>
          <ElIcon
            class="shrink-0 cursor-pointer text-[var(--el-color-primary)] opacity-75 hover:opacity-100"
            @click.stop="handleCopy(scope.row.saveFileName)"
          >
            <CopyDocument />
          </ElIcon>
        </div>
        <span v-else>-</span>
      </template>

      <!-- 文件大小 -->
      <template #sizeFormat="scope: any">
        <span class="font-mono tabular-nums">{{ scope.row.sizeFormat || "-" }}</span>
      </template>

      <!-- 存储提供商 -->
      <template #provider="scope: any">
        <ElTag size="small" round :type="ossProviderToType(scope.row.provider)">
          {{ ossProviderLabel(scope.row.provider) }}
        </ElTag>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <FileDrawer ref="drawerRef" @success="handleSuccess" />

    <ProFileSelect ref="fileSelectRef" @select="handleFileSelect" />
  </div>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import { ElIcon, ElMessage, ElTag, ElTooltip } from "element-plus";
import { CopyDocument } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import ProFileSelect from "@/components/Pro/ProFileSelect/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import FileDrawer from "./file-drawer.vue";

import {
  ossProviderList,
  ossProviderToType,
  ossProviderLabel,
  fetchListFiles,
  useDeleteFile,
  useUploadFile,
  useDownloadFile,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deleteFile } = useDeleteFile();
const { mutateAsync: uploadFileAction } = useUploadFile();
const { mutateAsync: downloadFileAction } = useDownloadFile();

const pageRef = ref();
const drawerRef = ref();
const fileSelectRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.file.fileName"),
        field: "fileName",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.file.fileDirectory"),
        field: "fileDirectory",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.file.provider"),
        field: "provider",
        options: ossProviderList.value,
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
      },
      {
        type: "input",
        label: $t("pages.file.saveFileName"),
        field: "saveFileName",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListFiles(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
          orderBy: ["-created_at"],
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteFile({ id: ids as any });
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "upload",
        label: $t("pages.file.button.upload"),
        attrs: { type: "primary", icon: "upload" },
      } as ToolsButton,
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    pagination: false,
    tableAttrs: { border: true, stripe: false },
    columns: [
      { prop: "fileName", label: $t("pages.file.fileName"), minWidth: 160, showOverflowTooltip: true },
      { prop: "saveFileName", label: $t("pages.file.saveFileName"), width: 260, slotName: "saveFileName" },
      { prop: "fileDirectory", label: $t("pages.file.fileDirectory"), minWidth: 150, showOverflowTooltip: true },
      { prop: "sizeFormat", label: $t("pages.file.size"), width: 120, align: "right", slotName: "sizeFormat" },
      {
        prop: "createdAt",
        label: $t("common.table.createdAt"),
        minWidth: 160,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "provider",
        label: $t("pages.file.provider"),
        width: 120,
        slotName: "provider",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 150,
        cellType: "tool",
        buttons: [
          { name: "download", label: $t("common.button.download"), icon: "lucide:download" },
          {
            name: "delete",
            label: $t("common.button.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" },
          },
        ],
      },
    ],
  },
}));

function handleToolbar(name: string) {
  if (name === "upload") {
    fileSelectRef.value?.open();
  }
}

function handleOperate(data: { name: string; row: any }) {
  if (data.name === "download") {
    handleDownloadFile(data.row);
  }
}

function handleSuccess() {
  pageRef.value?.refresh();
}

function handleFileSelect(files: File[]) {
  if (files.length > 0) {
    handleUploadFile(files[0]);
  }
}

async function handleUploadFile(file: File) {
  try {
    await uploadFileAction({
      bucketName: "images",
      fileDirectory: "temp",
      file,
      method: "post",
    });
    ElMessage.success($t("pages.file.notification.upload_success"));
    pageRef.value?.refresh();
  } catch (error) {
    console.error("上传文件失败", error);
    ElMessage.error($t("pages.file.notification.upload_failed"));
  }
}

function handleDownloadFile(row: any) {
  const objectName = row ? `${row.fileDirectory}/${row.saveFileName}` : "";
  downloadFileAction({ bucketName: row.bucketName, objectName, preferPresignedUrl: true });
}

async function handleCopy(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("复制失败", error);
  }
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}
</style>
