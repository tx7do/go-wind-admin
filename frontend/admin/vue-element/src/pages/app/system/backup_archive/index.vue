<script setup lang="ts">
import { computed, ref } from 'vue';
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

const pageRef = ref();
const summary = ref<taskservicev1_BackupArchiveSummary | undefined>(undefined);

const triggerVisible = ref(false);
const triggerFormRef = ref<FormInstance>();
const triggerForm = ref({ name: '' });
const triggerRules: FormRules = {
  name: [
    {
      pattern: /^[A-Za-z0-9_-]{1,48}$/,
      message: '仅允许字母、数字、短横线、下划线（1-48 字符）',
      trigger: 'blur',
    },
  ],
};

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
        label: '关键词',
        field: 'keyword',
        attrs: { placeholder: '搜索文件名或路径', clearable: true },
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
        label: '文件名',
        minWidth: 260,
        slotName: 'fileName',
      },
      {
        prop: 'size',
        label: '大小',
        width: 110,
        align: 'right',
        slotName: 'size',
      },
      {
        prop: 'lastModified',
        label: '上传时间',
        width: 175,
        cellType: 'date',
        dateFormat: 'YYYY/MM/DD HH:mm:ss',
      },
      {
        prop: 'contentType',
        label: '格式',
        width: 145,
        slotName: 'contentType',
      },
      {
        prop: 'etag',
        label: 'ETag',
        width: 140,
        slotName: 'etag',
      },
      {
        prop: 'action',
        label: '操作',
        fixed: 'right',
        width: 220,
        cellType: 'tool',
        buttons: [
          { name: 'verify', label: '校验', icon: 'lucide:shield-check' },
          { name: 'download', label: '下载', icon: 'lucide:download' },
          {
            name: 'remove',
            label: '删除',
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
    ElMessage.error('校验失败，请检查对象存储状态');
  }
}

async function handleDownload(key: string) {
  try {
    await downloadBackupArchive(key);
    ElMessage.success('备份档案下载已开始');
  } catch (err) {
    console.error('download backup archive failed:', err);
    ElMessage.error('下载失败，请确认权限或稍后重试');
  }
}

async function handleDelete(key: string) {
  try {
    await ElMessageBox.confirm(`确认删除备份档案：${key}？`, '确认删除', {
      type: 'warning',
      confirmButtonText: '确认删除',
      cancelButtonText: '取消',
      confirmButtonClass: 'el-button--danger',
    });
  } catch {
    return;
  }
  try {
    await deleteMutation.mutateAsync(key);
    ElMessage.success('备份档案已删除');
    pageRef.value?.refresh();
  } catch (err) {
    console.error('delete backup archive failed:', err);
    ElMessage.error('删除失败（最新一份备份受保护不可删除）');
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
    ElMessage.success(`备份已完成：${res.objectKey}`);
    triggerVisible.value = false;
    triggerForm.value.name = '';
    pageRef.value?.refresh();
  } catch (err) {
    console.error('trigger backup archive failed:', err);
    ElMessage.error('手动备份失败，请确认数据库与对象存储已就绪');
  }
}
</script>

<template>
  <div class="app-container h-full flex flex-1 flex-col gap-3">
    <el-alert type="info" :closable="false" show-icon>
      <template #title>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="text-xs font-medium">
            平台核心表逻辑备份（仅平台超级管理员 · 已按项目域
            <code class="rounded bg-blue-500/15 px-1.5 py-0.5 font-mono text-[11px]">
              {{ summary?.bucket || 'backups/admin/' }}
            </code>
            隔离）
          </span>
          <el-button type="primary" size="small" @click="triggerVisible = true">
            立即备份
          </el-button>
        </div>
      </template>
      <div class="mt-1 text-xs leading-relaxed opacity-80">
        覆盖核心表：{{ (summary?.coveredTables ?? []).join('、') || '-' }}。
        下载与操作均经后端鉴权并记录审计日志；校验仅返回 SHA-256 与各表行数，不暴露原始业务数据。
        物理库全量备份请使用
        <code class="rounded bg-slate-500/15 px-1 py-0.5 font-mono text-[11px]">pg_backup.sh</code>；
        页面不提供在线恢复入口（仅允许空库 CLI 恢复）。
      </div>
    </el-alert>

    <el-alert
      v-if="summary && !summary.storageConfigured"
      type="warning"
      :closable="false"
      show-icon
      title="对象存储未就绪"
      description="当前服务未配置 MinIO/OSS 客户端，无法列举或生成备份档案。"
    />

    <el-row :gutter="12">
      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs opacity-70">档案总数</div>
          <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
            {{ summary?.totalCount ?? 0 }}
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs opacity-70">总占用空间</div>
          <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
            {{ formatBytes(summary?.totalSize) }}
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs opacity-70">最近备份时间</div>
          <div class="mt-1 text-[18px] font-semibold leading-7 tabular-nums">
            {{ summary?.latestBackupAt ? formatDateTime(summary.latestBackupAt) : '暂无备份' }}
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :lg="6">
        <el-card shadow="never" class="h-full">
          <div class="text-xs opacity-70">自动清理保留策略</div>
          <div class="mt-1 text-[22px] font-semibold leading-7 tabular-nums">
            {{ summary?.retentionEnabled ? `${summary.retentionDays} 天` : '已关闭' }}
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
              最新 · 受保护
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

    <el-dialog v-model="triggerVisible" title="手动立即备份" width="460px">
      <el-form ref="triggerFormRef" :model="triggerForm" :rules="triggerRules" label-position="top">
        <el-form-item label="自定义名称前缀（可选）" prop="name">
          <el-input
            v-model="triggerForm.name"
            placeholder="例如：before-upgrade"
            maxlength="48"
            clearable
          />
          <div class="mt-1 text-xs opacity-60">
            留空默认 manual-YYYYMMDD-HHMMSS；仅允许字母、数字、短横线、下划线，最长 48 字符。
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="triggerVisible = false">取消</el-button>
        <el-button
          type="primary"
          :loading="triggerMutation.isPending.value"
          @click="handleTrigger"
        >
          开始备份
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="verifyVisible" title="备份完整性校验结果" width="680px">
      <div v-if="verifyResult" class="flex flex-col gap-4">
        <el-alert
          :type="verifyResult.valid ? 'success' : 'error'"
          :closable="false"
          show-icon
          :title="verifyResult.valid ? '校验通过：压缩包结构与核心表齐全' : '校验未通过'"
          :description="verifyResult.errorMessage || undefined"
        />

        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="对象键" :span="2">
            <code class="font-mono text-xs">{{ verifyResult.key }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="备份名称">
            {{ verifyResult.backupName || '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="导出时间">
            {{ verifyResult.exportedAt ? formatDateTime(verifyResult.exportedAt) : '-' }}
          </el-descriptions-item>
          <el-descriptions-item label="压缩大小">
            {{ formatBytes(verifyResult.compressedSize) }}
          </el-descriptions-item>
          <el-descriptions-item label="解压后大小">
            {{ formatBytes(verifyResult.rawSize) }}
          </el-descriptions-item>
          <el-descriptions-item label="SHA-256" :span="2">
            <span class="break-all font-mono text-xs">{{ verifyResult.sha256 || '-' }}</span>
          </el-descriptions-item>
        </el-descriptions>

        <el-table
          v-if="verifyResult.tables && verifyResult.tables.length > 0"
          :data="verifyResult.tables"
          size="small"
          border
        >
          <el-table-column label="核心表名" prop="name">
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ row.name }}</span>
            </template>
          </el-table-column>
          <el-table-column label="记录行数" prop="rowCount" align="right">
            <template #default="{ row }">
              <span class="font-mono text-xs tabular-nums">{{ row.rowCount }}</span>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <template #footer>
        <el-button type="primary" @click="verifyVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>
