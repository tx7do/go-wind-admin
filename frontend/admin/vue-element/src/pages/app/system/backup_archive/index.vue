<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { ElMessage, ElMessageBox } from 'element-plus';
import type { FormInstance, FormRules } from 'element-plus';

import ProPage from '@/components/Pro/ProPage/index.vue';
import type { ProPageConfig } from '@/components/Pro/ProPage/types';
import type {
  taskservicev1_BackupArchiveSummary,
  taskservicev1_VerifyBackupArchiveResponse,
} from '@/api/generated/admin/service/v1';
import {
  downloadBackupArchive,
  fetchBackupArchives,
  useDeleteBackupArchive,
  useTriggerBackupArchive,
  useVerifyBackupArchive,
} from '@/api/composables/backup-archive';
import { formatDateTime } from '@/utils';

const { t } = useI18n();

const pageRef = ref();
const summary = ref<taskservicev1_BackupArchiveSummary | undefined>(undefined);

const triggerVisible = ref(false);
const triggerFormRef = ref<FormInstance>();
const triggerForm = ref({ name: '' });
const triggerRules = computed<FormRules>(() => ({
  name: [
    {
      pattern: /^[A-Za-z0-9_-]{1,48}$/,
      message: t('pages.backup_archive.triggerModal.namePatternError'),
      trigger: 'blur',
    },
  ],
}));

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

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: 'input',
        label: t('pages.backup_archive.search.keyword'),
        field: 'keyword',
        attrs: { placeholder: t('pages.backup_archive.search.placeholder'), clearable: true },
      },
    ],
  },
  table: {
    listAction: async (query: any) => {
      const { page = 1, pageSize = 15, keyword = '' } = query ?? {};
      const res = await fetchBackupArchives(String(keyword ?? ''));
      summary.value = res.summary;
      const allItems = res.items ?? [];
      const start = (Number(page) - 1) * Number(pageSize);
      return {
        items: allItems.slice(start, start + Number(pageSize)),
        total: allItems.length,
      };
    },
    toolbar: [],
    toolbarRight: [],
    defaultToolbar: ['refresh', 'zoom', 'filter'],
    tableAttrs: { border: true, stripe: true },
    columns: [
      {
        prop: 'fileName',
        label: t('pages.backup_archive.table.fileName'),
        minWidth: 260,
        slotName: 'fileName',
      },
      {
        prop: 'size',
        label: t('pages.backup_archive.table.size'),
        width: 110,
        align: 'right',
        slotName: 'size',
      },
      {
        prop: 'lastModified',
        label: t('pages.backup_archive.table.lastModified'),
        width: 175,
        cellType: 'date',
        dateFormat: 'YYYY/MM/DD HH:mm:ss',
      },
      {
        prop: 'contentType',
        label: t('pages.backup_archive.table.format'),
        width: 145,
        slotName: 'contentType',
      },
      {
        prop: 'etag',
        label: t('pages.backup_archive.table.etag'),
        width: 140,
        slotName: 'etag',
      },
      {
        prop: 'action',
        label: t('pages.backup_archive.table.actions'),
        fixed: 'right',
        width: 220,
        cellType: 'tool',
        buttons: [
          { name: 'verify', label: t('pages.backup_archive.table.verify'), icon: 'lucide:shield-check' },
          { name: 'download', label: t('pages.backup_archive.table.download'), icon: 'lucide:download' },
          {
            name: 'remove',
            label: t('pages.backup_archive.table.delete'),
            icon: 'lucide:trash-2',
            attrs: { type: 'danger' },
            visible: (row: any) => !row.isLatest,
          },
        ],
      },
    ],
  },
}));

async function handleOperate(data: { name: string; row: any }) {
  const key = data.row?.key;
  if (!key) return;
  if (data.name === 'verify') {
    await handleVerify(key);
  } else if (data.name === 'download') {
    await handleDownload(key);
  } else if (data.name === 'remove') {
    await handleDelete(key);
  }
}

async function handleVerify(key: string) {
  try {
    const res = await verifyMutation.mutateAsync(key);
    verifyResult.value = res;
    verifyVisible.value = true;
  } catch (err) {
    console.error('verify backup archive failed:', err);
    ElMessage.error(t('pages.backup_archive.messages.verifyFailed'));
  }
}

async function handleDownload(key: string) {
  try {
    await downloadBackupArchive(key);
    ElMessage.success(t('pages.backup_archive.messages.downloadStarted'));
  } catch (err) {
    console.error('download backup archive failed:', err);
    ElMessage.error(t('pages.backup_archive.messages.downloadFailed'));
  }
}

async function handleDelete(key: string) {
  try {
    await ElMessageBox.confirm(
      `${t('pages.backup_archive.table.deleteConfirmTitle')} (${key})`,
      t('pages.backup_archive.table.deleteConfirmOk'),
      {
        type: 'warning',
        confirmButtonText: t('pages.backup_archive.table.deleteConfirmOk'),
        cancelButtonText: t('pages.backup_archive.table.cancel'),
        confirmButtonClass: 'el-button--danger',
      },
    );
  } catch {
    return;
  }
  try {
    await deleteMutation.mutateAsync(key);
    ElMessage.success(t('pages.backup_archive.messages.deleteSuccess'));
    pageRef.value?.refresh();
  } catch (err) {
    console.error('delete backup archive failed:', err);
    ElMessage.error(t('pages.backup_archive.messages.deleteFailed'));
  }
}

async function handleTrigger() {
  const form = triggerFormRef.value;
  if (form && triggerForm.value.name.trim()) {
    const valid = await form.validate().catch(() => false);
    if (!valid) return;
  }
  try {
    const res = await triggerMutation.mutateAsync(triggerForm.value.name);
    ElMessage.success(t('pages.backup_archive.messages.triggerSuccess', { objectKey: res.objectKey }));
    triggerVisible.value = false;
    triggerForm.value.name = '';
    pageRef.value?.refresh();
  } catch (err) {
    console.error('trigger backup archive failed:', err);
    ElMessage.error(t('pages.backup_archive.messages.triggerFailed'));
  }
}
</script>

<template>
  <div class="app-container h-full flex flex-1 flex-col gap-3">
    <el-alert type="info" :closable="false" show-icon>
      <template #title>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="text-xs font-medium">
            {{ t('pages.backup_archive.alert.titlePrefix') }}
            <code class="rounded bg-blue-500/15 px-1.5 py-0.5 font-mono text-[11px]">
              {{ summary?.bucket || 'backups/admin/' }}
            </code>
            {{ t('pages.backup_archive.alert.titleSuffix') }}
          </span>
          <el-button type="primary" size="small" @click="triggerVisible = true">
            {{ t('pages.backup_archive.search.triggerNow') }}
          </el-button>
        </div>
      </template>
      <div class="mt-1 text-xs leading-relaxed opacity-80">
        {{ t('pages.backup_archive.alert.coveredTables') }}{{ (summary?.coveredTables ?? []).join('、') || '-' }}.
        {{ t('pages.backup_archive.alert.description') }}
        <code class="rounded bg-slate-500/15 px-1 py-0.5 font-mono text-[11px]">pg_backup.sh</code>{{ t('pages.backup_archive.alert.noRestore') }}
      </div>
    </el-alert>

    <el-alert
      v-if="summary && !summary.storageConfigured"
      type="warning"
      :closable="false"
      show-icon
      :title="t('pages.backup_archive.storageNotReady.title')"
      :description="t('pages.backup_archive.storageNotReady.description')"
    />

    <el-row :gutter="12">
      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs opacity-70">{{ t('pages.backup_archive.stats.totalCount') }}</div>
          <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
            {{ summary?.totalCount ?? 0 }}
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs opacity-70">{{ t('pages.backup_archive.stats.totalSize') }}</div>
          <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
            {{ formatBytes(summary?.totalSize) }}
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs opacity-70">{{ t('pages.backup_archive.stats.latestBackupAt') }}</div>
          <div class="mt-1 text-[18px] font-semibold leading-7 tabular-nums">
            {{ summary?.latestBackupAt ? formatDateTime(summary.latestBackupAt) : t('pages.backup_archive.stats.noBackup') }}
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs opacity-70">{{ t('pages.backup_archive.stats.retentionPolicy') }}</div>
          <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
            {{ summary?.retentionEnabled ? t('pages.backup_archive.stats.retentionDays', { days: summary.retentionDays }) : t('pages.backup_archive.stats.disabled') }}
          </div>
        </el-card>
      </el-col>
    </el-row>

    <div class="min-h-0 flex-1">
      <ProPage ref="pageRef" :config="pageConfig" @operate="handleOperate">
        <template #fileName="scope: any">
          <div class="flex items-center gap-2">
            <el-tooltip :content="scope.row.key" placement="top">
              <span class="font-mono text-[13px]">{{ scope.row.fileName }}</span>
            </el-tooltip>
            <el-tag v-if="scope.row.isLatest" type="success" size="small" effect="light">
              {{ t('pages.backup_archive.table.latestProtected') }}
            </el-tag>
          </div>
        </template>

        <template #size="scope: any">
          <span class="font-mono text-xs tabular-nums">{{ formatBytes(scope.row.size) }}</span>
        </template>

        <template #contentType="scope: any">
          <el-tag type="primary" size="small" effect="light" class="font-mono">
            {{ scope.row.contentType || 'application/gzip' }}
          </el-tag>
        </template>

        <template #etag="scope: any">
          <el-tooltip v-if="scope.row.etag" :content="scope.row.etag" placement="top">
            <span class="font-mono text-xs opacity-70">{{ scope.row.etag.slice(0, 12) }}</span>
          </el-tooltip>
          <span v-else>-</span>
        </template>
      </ProPage>
    </div>

    <el-dialog v-model="triggerVisible" :title="t('pages.backup_archive.triggerModal.title')" width="460px">
      <el-form ref="triggerFormRef" :model="triggerForm" :rules="triggerRules" label-position="top">
        <el-form-item :label="t('pages.backup_archive.triggerModal.nameLabel')" prop="name">
          <el-input
            v-model="triggerForm.name"
            :placeholder="t('pages.backup_archive.triggerModal.namePlaceholder')"
            maxlength="48"
            clearable
          />
          <div class="mt-1 text-xs opacity-60">
            {{ t('pages.backup_archive.triggerModal.nameExtra') }}
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="triggerVisible = false">{{ t('pages.backup_archive.triggerModal.cancelText') }}</el-button>
        <el-button
          type="primary"
          :loading="triggerMutation.isPending.value"
          @click="handleTrigger"
        >
          {{ t('pages.backup_archive.triggerModal.okText') }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="verifyVisible" :title="t('pages.backup_archive.verifyModal.title')" width="680px">
      <div v-if="verifyResult" class="flex flex-col gap-4">
        <el-alert
          :type="verifyResult.valid ? 'success' : 'error'"
          :closable="false"
          show-icon
          :title="verifyResult.valid ? t('pages.backup_archive.verifyModal.validMessage') : t('pages.backup_archive.verifyModal.invalidMessage')"
          :description="verifyResult.errorMessage || undefined"
        />

        <el-descriptions :column="2" border size="small">
          <el-descriptions-item :label="t('pages.backup_archive.verifyModal.objectKey')" :span="2">
            <code class="font-mono text-xs">{{ verifyResult.key }}</code>
          </el-descriptions-item>
          <el-descriptions-item :label="t('pages.backup_archive.verifyModal.backupName')">
            {{ verifyResult.backupName || '-' }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('pages.backup_archive.verifyModal.exportedAt')">
            {{ verifyResult.exportedAt ? formatDateTime(verifyResult.exportedAt) : '-' }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('pages.backup_archive.verifyModal.compressedSize')">
            {{ formatBytes(verifyResult.compressedSize) }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('pages.backup_archive.verifyModal.rawSize')">
            {{ formatBytes(verifyResult.rawSize) }}
          </el-descriptions-item>
          <el-descriptions-item :label="t('pages.backup_archive.verifyModal.sha256')" :span="2">
            <span class="break-all font-mono text-xs">{{ verifyResult.sha256 || '-' }}</span>
          </el-descriptions-item>
        </el-descriptions>

        <el-table
          v-if="verifyResult.tables && verifyResult.tables.length > 0"
          :data="verifyResult.tables"
          size="small"
          border
        >
          <el-table-column :label="t('pages.backup_archive.verifyModal.tableName')" prop="name">
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ row.name }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('pages.backup_archive.verifyModal.rowCount')" prop="rowCount" align="right">
            <template #default="{ row }">
              <span class="font-mono text-xs tabular-nums">{{ row.rowCount }}</span>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <template #footer>
        <el-button type="primary" @click="verifyVisible = false">{{ t('pages.backup_archive.verifyModal.close') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>
