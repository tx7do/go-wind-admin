<script setup lang="ts">
import type { VxeGridProps } from '#/adapter/vxe-table';
import type {
  taskservicev1_BackupArchiveItem,
  taskservicev1_BackupArchiveSummary,
  taskservicev1_VerifyBackupArchiveResponse,
} from '#/api/generated/admin/service/v1';

import { computed, ref } from 'vue';

import { Page, type VbenFormProps } from '@vben/common-ui';
import { LucidePlus } from '@vben/icons';
import { $t } from '@vben/locales';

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
      label: $t('page.backupArchive.search.keyword'),
      componentProps: {
        placeholder: $t('page.backupArchive.search.placeholder'),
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
      title: $t('page.backupArchive.table.fileName'),
      field: 'fileName',
      minWidth: 260,
      slots: { default: 'fileName' },
    },
    {
      title: $t('page.backupArchive.table.size'),
      field: 'size',
      width: 110,
      align: 'right',
      slots: { default: 'size' },
    },
    {
      title: $t('page.backupArchive.table.lastModified'),
      field: 'lastModified',
      width: 175,
      formatter: 'formatDateTime',
    },
    {
      title: $t('page.backupArchive.table.format'),
      field: 'contentType',
      width: 145,
      slots: { default: 'contentType' },
    },
    {
      title: $t('page.backupArchive.table.etag'),
      field: 'etag',
      width: 140,
      slots: { default: 'etag' },
    },
    {
      title: $t('page.backupArchive.table.actions'),
      field: 'action',
      width: 220,
      fixed: 'right',
      slots: { default: 'action' },
    },
  ],
};

const verifyTableColumns = computed(() => [
  { title: $t('page.backupArchive.verifyModal.tableName'), dataIndex: 'name', key: 'name' },
  {
    title: $t('page.backupArchive.verifyModal.rowCount'),
    dataIndex: 'rowCount',
    key: 'rowCount',
    align: 'right' as const,
  },
]);

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

async function handleVerify(key: string) {
  verifyingKey.value = key;
  try {
    const res = await verifyMutation.mutateAsync(key);
    verifyResult.value = res;
    verifyVisible.value = true;
  } catch (err) {
    console.error('verify backup archive failed:', err);
    message.error($t('page.backupArchive.messages.verifyFailed'));
  } finally {
    verifyingKey.value = null;
  }
}

async function handleDownload(key: string) {
  downloadingKey.value = key;
  try {
    await downloadBackupArchive(key);
    message.success($t('page.backupArchive.messages.downloadStarted'));
  } catch (err) {
    console.error('download backup archive failed:', err);
    message.error($t('page.backupArchive.messages.downloadFailed'));
  } finally {
    downloadingKey.value = null;
  }
}

function handleDeleteConfirm(key: string) {
  Modal.confirm({
    title: $t('page.backupArchive.table.deleteConfirmTitle'),
    content: key,
    okText: $t('page.backupArchive.table.deleteConfirmOk'),
    cancelText: $t('page.backupArchive.table.cancel'),
    okButtonProps: { danger: true },
    onOk: () => handleDelete(key),
  });
}

async function handleDelete(key: string) {
  deletingKey.value = key;
  try {
    await deleteMutation.mutateAsync(key);
    message.success($t('page.backupArchive.messages.deleteSuccess'));
    await gridApi.query();
  } catch (err) {
    console.error('delete backup archive failed:', err);
    message.error($t('page.backupArchive.messages.deleteFailed'));
  } finally {
    deletingKey.value = null;
  }
}

async function handleTrigger() {
  const name = triggerForm.value.name.trim();
  if (name && !/^[A-Za-z0-9_-]{1,48}$/.test(name)) {
    message.warning($t('page.backupArchive.triggerModal.namePatternError'));
    return;
  }
  try {
    const res = await triggerMutation.mutateAsync(name);
    message.success($t('page.backupArchive.messages.triggerSuccess', { objectKey: res.objectKey }));
    triggerVisible.value = false;
    triggerForm.value.name = '';
    await gridApi.query();
  } catch (err) {
    console.error('trigger backup archive failed:', err);
    message.error($t('page.backupArchive.messages.triggerFailed'));
  }
}
</script>

<template>
  <Page auto-content-height>
    <div class="flex h-full flex-col gap-3">
      <Alert type="info" show-icon>
        <template #message>
          <span class="text-xs font-medium">
            {{ $t('page.backupArchive.alert.titlePrefix') }}
            <code class="rounded bg-blue-500/15 px-1.5 py-0.5 font-mono text-[11px]">
              {{ summary?.bucket || 'backups/admin/' }}
            </code>
            {{ $t('page.backupArchive.alert.titleSuffix') }}
          </span>
        </template>
        <template #description>
          <div class="mt-1 text-xs leading-relaxed opacity-80">
            {{ $t('page.backupArchive.alert.coveredTables') }}{{ (summary?.coveredTables ?? []).join('、') || '-' }}.
            {{ $t('page.backupArchive.alert.description') }}
            <code class="rounded bg-slate-500/15 px-1 py-0.5 font-mono text-[11px]">pg_backup.sh</code>{{ $t('page.backupArchive.alert.noRestore') }}
          </div>
        </template>
      </Alert>

      <Alert
        v-if="summary && !summary.storageConfigured"
        type="warning"
        show-icon
        :message="$t('page.backupArchive.storageNotReady.title')"
        :description="$t('page.backupArchive.storageNotReady.description')"
      />

      <Row :gutter="[12, 12]">
        <Col :xs="24" :sm="12" :lg="6">
          <Card size="small" class="h-full">
            <div class="text-xs opacity-70">{{ $t('page.backupArchive.stats.totalCount') }}</div>
            <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
              {{ summary?.totalCount ?? 0 }}
            </div>
          </Card>
        </Col>
        <Col :xs="24" :sm="12" :lg="6">
          <Card size="small" class="h-full">
            <div class="text-xs opacity-70">{{ $t('page.backupArchive.stats.totalSize') }}</div>
            <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
              {{ formatBytes(summary?.totalSize) }}
            </div>
          </Card>
        </Col>
        <Col :xs="24" :sm="12" :lg="6">
          <Card size="small" class="h-full">
            <div class="text-xs opacity-70">{{ $t('page.backupArchive.stats.latestBackupAt') }}</div>
            <div class="mt-1 text-[18px] font-semibold leading-7 tabular-nums">
              {{ summary?.latestBackupAt ? formatDateTime(summary.latestBackupAt) : $t('page.backupArchive.stats.noBackup') }}
            </div>
          </Card>
        </Col>
        <Col :xs="24" :sm="12" :lg="6">
          <Card size="small" class="h-full">
            <div class="text-xs opacity-70">{{ $t('page.backupArchive.stats.retentionPolicy') }}</div>
            <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
              {{ summary?.retentionEnabled ? $t('page.backupArchive.stats.retentionDays', { days: summary.retentionDays }) : $t('page.backupArchive.stats.disabled') }}
            </div>
          </Card>
        </Col>
      </Row>

      <div class="min-h-0 flex-1">
        <Grid :table-title="$t('page.backupArchive.title')">
          <template #toolbar-tools>
            <Button type="primary" @click="triggerVisible = true">
              <template #icon>
                <LucidePlus class="size-4" />
              </template>
              {{ $t('page.backupArchive.search.triggerNow') }}
            </Button>
          </template>

          <template #fileName="{ row }">
            <Space :size="8">
              <Tooltip :title="row.key">
                <span class="font-mono text-[13px]">{{ row.fileName }}</span>
              </Tooltip>
              <Tag v-if="row.isLatest" color="success" class="!m-0 text-[11px]">
                {{ $t('page.backupArchive.table.latestProtected') }}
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
                {{ $t('page.backupArchive.table.verify') }}
              </Button>
              <Button
                type="text"
                size="small"
                :loading="downloadingKey === row.key"
                @click="handleDownload(row.key)"
              >
                {{ $t('page.backupArchive.table.download') }}
              </Button>
              <Tooltip
                v-if="row.isLatest"
                :title="$t('page.backupArchive.table.protectedTip')"
              >
                <Button type="text" size="small" danger disabled>{{ $t('page.backupArchive.table.delete') }}</Button>
              </Tooltip>
              <Button
                v-else
                type="text"
                size="small"
                danger
                :loading="deletingKey === row.key"
                @click="handleDeleteConfirm(row.key)"
              >
                {{ $t('page.backupArchive.table.delete') }}
              </Button>
            </Space>
          </template>
        </Grid>
      </div>
    </div>

    <Modal
      v-model:open="triggerVisible"
      :title="$t('page.backupArchive.triggerModal.title')"
      :ok-text="$t('page.backupArchive.triggerModal.okText')"
      :cancel-text="$t('page.backupArchive.triggerModal.cancelText')"
      :confirm-loading="triggerMutation.isPending.value"
      @ok="handleTrigger"
    >
      <Form :model="triggerForm" layout="vertical">
        <FormItem
          :label="$t('page.backupArchive.triggerModal.nameLabel')"
          name="name"
          :extra="$t('page.backupArchive.triggerModal.nameExtra')"
        >
          <Input
            v-model:value="triggerForm.name"
            :placeholder="$t('page.backupArchive.triggerModal.namePlaceholder')"
            :maxlength="48"
            allow-clear
          />
        </FormItem>
      </Form>
    </Modal>

    <Modal v-model:open="verifyVisible" :title="$t('page.backupArchive.verifyModal.title')" :width="680">
      <div v-if="verifyResult" class="flex flex-col gap-4">
        <Alert
          :type="verifyResult.valid ? 'success' : 'error'"
          show-icon
          :message="verifyResult.valid ? $t('page.backupArchive.verifyModal.validMessage') : $t('page.backupArchive.verifyModal.invalidMessage')"
          :description="verifyResult.errorMessage || undefined"
        />

        <Descriptions bordered size="small" :column="2">
          <DescriptionsItem :label="$t('page.backupArchive.verifyModal.objectKey')" :span="2">
            <code class="font-mono text-xs">{{ verifyResult.key }}</code>
          </DescriptionsItem>
          <DescriptionsItem :label="$t('page.backupArchive.verifyModal.backupName')">
            {{ verifyResult.backupName || '-' }}
          </DescriptionsItem>
          <DescriptionsItem :label="$t('page.backupArchive.verifyModal.exportedAt')">
            {{ formatDateTime(verifyResult.exportedAt) }}
          </DescriptionsItem>
          <DescriptionsItem :label="$t('page.backupArchive.verifyModal.compressedSize')">
            {{ formatBytes(verifyResult.compressedSize) }}
          </DescriptionsItem>
          <DescriptionsItem :label="$t('page.backupArchive.verifyModal.rawSize')">
            {{ formatBytes(verifyResult.rawSize) }}
          </DescriptionsItem>
          <DescriptionsItem :label="$t('page.backupArchive.verifyModal.sha256')" :span="2">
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
        <Button type="primary" @click="verifyVisible = false">{{ $t('page.backupArchive.verifyModal.close') }}</Button>
      </template>
    </Modal>
  </Page>
</template>
