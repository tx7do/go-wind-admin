<script setup lang="ts">
import type { VxeGridProps } from '#/adapter/vxe-table';
import type {
  taskservicev1_BackupArchiveItem,
  taskservicev1_BackupArchiveSummary,
  taskservicev1_VerifyBackupArchiveResponse,
} from '#/api/generated/admin/service/v1';

import { ref } from 'vue';

import { Page, type VbenFormProps } from '@vben/common-ui';
import { LucidePlus } from '@vben/icons';

import {
  Alert,
  Button,
  Card,
  Col,
  Descriptions,
  DescriptionsItem,
  Form,
  FormItem,
  Input,
  Modal,
  Row,
  Space,
  Table,
  Tag,
  Tooltip,
  message,
} from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  downloadBackupArchive,
  fetchBackupArchives,
  useDeleteBackupArchive,
  useTriggerBackupArchive,
  useVerifyBackupArchive,
} from '#/api/composables/backup-archive';

const summary = ref<taskservicev1_BackupArchiveSummary | undefined>(undefined);
const downloadingKey = ref<string | null>(null);
const verifyingKey = ref<string | null>(null);
const deletingKey = ref<string | null>(null);

const triggerVisible = ref(false);
const triggerForm = ref({ name: '' });

const verifyVisible = ref(false);
const verifyResult = ref<taskservicev1_VerifyBackupArchiveResponse | null>(null);

const verifyMutation = useVerifyBackupArchive();
const triggerMutation = useTriggerBackupArchive();
const deleteMutation = useDeleteBackupArchive();

function formatBytes(bytes?: number | string): string {
  const num = typeof bytes === 'string' ? Number(bytes) : bytes;
  if (!num || !Number.isFinite(num) || num <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let idx = 0;
  let value = num;
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024;
    idx += 1;
  }
  return `${value >= 10 || idx === 0 ? value.toFixed(1) : value.toFixed(2)} ${units[idx]}`;
}

function formatDateTime(value?: string | null): string {
  if (!value) return '-';
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return value;
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

const formOptions: VbenFormProps = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'keyword',
      label: '关键词',
      componentProps: {
        placeholder: '搜索文件名或路径',
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<taskservicev1_BackupArchiveItem> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  pagerConfig: {
    pageSize: 15,
    pageSizes: [15, 30, 50, 100],
  },
  rowConfig: {
    isHover: true,
    keyField: 'key',
  },
  height: 'auto',
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const keyword = (formValues?.keyword ?? '').toString().trim();
        const res = await fetchBackupArchives(keyword);
        summary.value = res.summary;
        const allItems = res.items ?? [];
        const start = (page.currentPage - 1) * page.pageSize;
        return {
          items: allItems.slice(start, start + page.pageSize),
          total: allItems.length,
        };
      },
    },
  },
  columns: [
    {
      title: '文件名',
      field: 'fileName',
      minWidth: 260,
      slots: { default: 'fileName' },
    },
    {
      title: '大小',
      field: 'size',
      width: 110,
      align: 'right',
      slots: { default: 'size' },
    },
    {
      title: '上传时间',
      field: 'lastModified',
      width: 175,
      formatter: 'formatDateTime',
    },
    {
      title: '格式',
      field: 'contentType',
      width: 145,
      slots: { default: 'contentType' },
    },
    {
      title: 'ETag',
      field: 'etag',
      width: 140,
      slots: { default: 'etag' },
    },
    {
      title: '操作',
      field: 'action',
      width: 220,
      fixed: 'right',
      slots: { default: 'action' },
    },
  ],
};

const verifyTableColumns = [
  { title: '核心表名', dataIndex: 'name', key: 'name' },
  { title: '记录行数', dataIndex: 'rowCount', key: 'rowCount', align: 'right' as const },
];

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

async function handleVerify(key: string) {
  verifyingKey.value = key;
  try {
    const res = await verifyMutation.mutateAsync(key);
    verifyResult.value = res;
    verifyVisible.value = true;
  } catch (err) {
    console.error('verify backup archive failed:', err);
    message.error('校验失败，请检查对象存储状态');
  } finally {
    verifyingKey.value = null;
  }
}

async function handleDownload(key: string) {
  downloadingKey.value = key;
  try {
    await downloadBackupArchive(key);
    message.success('备份档案下载已开始');
  } catch (err) {
    console.error('download backup archive failed:', err);
    message.error('下载失败，请确认权限或稍后重试');
  } finally {
    downloadingKey.value = null;
  }
}

function handleDeleteConfirm(key: string) {
  Modal.confirm({
    title: '确认删除该备份档案？',
    content: key,
    okText: '确认删除',
    cancelText: '取消',
    okButtonProps: { danger: true },
    onOk: () => handleDelete(key),
  });
}

async function handleDelete(key: string) {
  deletingKey.value = key;
  try {
    await deleteMutation.mutateAsync(key);
    message.success('备份档案已删除');
    await gridApi.query();
  } catch (err) {
    console.error('delete backup archive failed:', err);
    message.error('删除失败（最新一份备份受保护不可删除）');
  } finally {
    deletingKey.value = null;
  }
}

async function handleTrigger() {
  const name = triggerForm.value.name.trim();
  if (name && !/^[A-Za-z0-9_-]{1,48}$/.test(name)) {
    message.warning('仅允许字母、数字、短横线、下划线（1-48 字符）');
    return;
  }
  try {
    const res = await triggerMutation.mutateAsync(name);
    message.success(`备份已完成：${res.objectKey}`);
    triggerVisible.value = false;
    triggerForm.value.name = '';
    await gridApi.query();
  } catch (err) {
    console.error('trigger backup archive failed:', err);
    message.error('手动备份失败，请确认数据库与对象存储已就绪');
  }
}
</script>

<template>
  <Page auto-content-height>
    <div class="flex h-full flex-col gap-3">
      <Alert type="info" show-icon>
        <template #message>
          <span class="text-xs font-medium">
            平台核心表逻辑备份（仅平台超级管理员 · 已按项目域
            <code class="rounded bg-blue-500/15 px-1.5 py-0.5 font-mono text-[11px]">
              {{ summary?.bucket || 'backups/admin/' }}
            </code>
            隔离）
          </span>
        </template>
        <template #description>
          <div class="mt-1 text-xs leading-relaxed opacity-80">
            覆盖核心表：{{ (summary?.coveredTables ?? []).join('、') || '-' }}。
            下载与操作均经后端鉴权并记录审计日志；校验仅返回 SHA-256 与各表行数，不暴露原始业务数据。
            物理库全量备份请使用
            <code class="rounded bg-slate-500/15 px-1 py-0.5 font-mono text-[11px]">pg_backup.sh</code>；
            页面不提供在线恢复入口（仅允许空库 CLI 恢复）。
          </div>
        </template>
      </Alert>

      <Alert
        v-if="summary && !summary.storageConfigured"
        type="warning"
        show-icon
        message="对象存储未就绪"
        description="当前服务未配置 MinIO/OSS 客户端，无法列举或生成备份档案。"
      />

      <Row :gutter="[12, 12]">
        <Col :xs="24" :sm="12" :lg="6">
          <Card size="small" class="h-full">
            <div class="text-xs opacity-70">档案总数</div>
            <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
              {{ summary?.totalCount ?? 0 }}
            </div>
          </Card>
        </Col>
        <Col :xs="24" :sm="12" :lg="6">
          <Card size="small" class="h-full">
            <div class="text-xs opacity-70">总占用空间</div>
            <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
              {{ formatBytes(summary?.totalSize) }}
            </div>
          </Card>
        </Col>
        <Col :xs="24" :sm="12" :lg="6">
          <Card size="small" class="h-full">
            <div class="text-xs opacity-70">最近备份时间</div>
            <div class="mt-1 text-[18px] font-semibold leading-7 tabular-nums">
              {{ summary?.latestBackupAt ? formatDateTime(summary.latestBackupAt) : '暂无备份' }}
            </div>
          </Card>
        </Col>
        <Col :xs="24" :sm="12" :lg="6">
          <Card size="small" class="h-full">
            <div class="text-xs opacity-70">自动清理保留策略</div>
            <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
              {{ summary?.retentionEnabled ? `${summary.retentionDays} 天` : '已关闭' }}
            </div>
          </Card>
        </Col>
      </Row>

      <div class="min-h-0 flex-1">
        <Grid table-title="备份档案">
          <template #toolbar-tools>
            <Button type="primary" @click="triggerVisible = true">
              <template #icon>
                <LucidePlus class="size-4" />
              </template>
              立即备份
            </Button>
          </template>

          <template #fileName="{ row }">
            <Space :size="8">
              <Tooltip :title="row.key">
                <span class="font-mono text-[13px]">{{ row.fileName }}</span>
              </Tooltip>
              <Tag v-if="row.isLatest" color="success" class="!m-0 text-[11px]">
                最新 · 受保护
              </Tag>
            </Space>
          </template>

          <template #size="{ row }">
            <span class="font-mono text-xs tabular-nums">{{ formatBytes(row.size) }}</span>
          </template>

          <template #contentType="{ row }">
            <Tag color="blue" class="!m-0 font-mono text-[11px]">
              {{ row.contentType || 'application/gzip' }}
            </Tag>
          </template>

          <template #etag="{ row }">
            <Tooltip v-if="row.etag" :title="row.etag">
              <span class="font-mono text-xs opacity-70">{{ row.etag.slice(0, 12) }}</span>
            </Tooltip>
            <span v-else>-</span>
          </template>

          <template #action="{ row }">
            <Space :size="2">
              <Button
                type="text"
                size="small"
                :loading="verifyingKey === row.key"
                @click="handleVerify(row.key)"
              >
                校验
              </Button>
              <Button
                type="text"
                size="small"
                :loading="downloadingKey === row.key"
                @click="handleDownload(row.key)"
              >
                下载
              </Button>
              <Tooltip
                v-if="row.isLatest"
                title="等保防误清空策略：最新一份备份受保护，不可删除"
              >
                <Button type="text" size="small" danger disabled>删除</Button>
              </Tooltip>
              <Button
                v-else
                type="text"
                size="small"
                danger
                :loading="deletingKey === row.key"
                @click="handleDeleteConfirm(row.key)"
              >
                删除
              </Button>
            </Space>
          </template>
        </Grid>
      </div>
    </div>

    <Modal
      v-model:open="triggerVisible"
      title="手动立即备份"
      ok-text="开始备份"
      cancel-text="取消"
      :confirm-loading="triggerMutation.isPending.value"
      @ok="handleTrigger"
    >
      <Form :model="triggerForm" layout="vertical">
        <FormItem
          label="自定义名称前缀（可选）"
          name="name"
          extra="留空默认 manual-YYYYMMDD-HHMMSS；仅允许字母、数字、短横线、下划线，最长 48 字符。"
        >
          <Input
            v-model:value="triggerForm.name"
            placeholder="例如：before-upgrade"
            :maxlength="48"
            allow-clear
          />
        </FormItem>
      </Form>
    </Modal>

    <Modal v-model:open="verifyVisible" title="备份完整性校验结果" :width="680">
      <div v-if="verifyResult" class="flex flex-col gap-4">
        <Alert
          :type="verifyResult.valid ? 'success' : 'error'"
          show-icon
          :message="verifyResult.valid ? '校验通过：压缩包结构与核心表齐全' : '校验未通过'"
          :description="verifyResult.errorMessage || undefined"
        />

        <Descriptions bordered size="small" :column="2">
          <DescriptionsItem label="对象键" :span="2">
            <code class="font-mono text-xs">{{ verifyResult.key }}</code>
          </DescriptionsItem>
          <DescriptionsItem label="备份名称">
            {{ verifyResult.backupName || '-' }}
          </DescriptionsItem>
          <DescriptionsItem label="导出时间">
            {{ formatDateTime(verifyResult.exportedAt) }}
          </DescriptionsItem>
          <DescriptionsItem label="压缩大小">
            {{ formatBytes(verifyResult.compressedSize) }}
          </DescriptionsItem>
          <DescriptionsItem label="解压后大小">
            {{ formatBytes(verifyResult.rawSize) }}
          </DescriptionsItem>
          <DescriptionsItem label="SHA-256" :span="2">
            <span class="break-all font-mono text-xs">{{ verifyResult.sha256 || '-' }}</span>
          </DescriptionsItem>
        </Descriptions>

        <Table
          v-if="verifyResult.tables && verifyResult.tables.length > 0"
          size="small"
          row-key="name"
          :pagination="false"
          :columns="verifyTableColumns"
          :data-source="verifyResult.tables"
        />
      </div>
      <template #footer>
        <Button type="primary" @click="verifyVisible = false">关闭</Button>
      </template>
    </Modal>
  </Page>
</template>
