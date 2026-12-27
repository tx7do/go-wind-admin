<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { computed, onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { dateUtil } from '@vben/utils';
import { message, Progress } from 'ant-design-vue';
import { Activity, Gauge, Zap } from 'lucide-vue-next';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { apiClient, PaginationQuery, serverExportFile } from '#/api';
import { downloadTableFile } from '#/utils/csv';

// 当前搜索条件（服务端导出透传用，与 Grid proxy 查询同源——"导出的就是当前搜索看到的"）
const latestFormValuesRef = ref<Record<string, unknown>>({});

const monthTokens = ref(0);
const monthCalls = ref(0);
const quotaConfigured = ref(false);
const quotaLimit = ref(0);

const quotaPct = computed(() =>
  quotaConfigured.value && quotaLimit.value > 0
    ? Math.min(100, Math.round(((monthTokens.value ?? 0) * 100) / (quotaLimit.value || 1)))
    : 0,
);

async function loadSummary() {
  try {
    const resp = await apiClient.aiUsageLogService.GetUsageSummary({});
    monthTokens.value = resp.monthTokens ?? 0;
    monthCalls.value = resp.monthCalls ?? 0;
    quotaConfigured.value = resp.quotaConfigured ?? false;
    quotaLimit.value = Number(resp.quotaLimit ?? 0);
  } catch (error) {
    console.error('load usage summary failed:', error);
  }
}

/** 流水列表 fetcher：List + 分页参数（Grid proxy 复用） */
async function fetchListAiUsageLogs(query: PaginationQuery) {
  return apiClient.aiUsageLogService.List(query.toRawParams());
}

// 服务端全量导出：当前搜索条件经 PaginationQuery 同源序列化透传，
// 导出的即当前搜索看到的；行范围由后端 viewer 语义决定（租户=本租户）。
async function handleServerExport() {
  try {
    await serverExportFile(
      'admin/v1/ai/usage-logs:export',
      new PaginationQuery({ formValues: latestFormValuesRef.value }),
    );
    message.success($t('page.auditExport.serverSuccess'));
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error('[export] server-side export failed', error);
    message.error(error?.message || $t('page.auditExport.serverFailed'));
  }
}

const exporting = ref(false);

// 导出全部（CSV/Excel 客户端聚合，上限 1 万行）：与服务端导出同口径透传当前搜索条件
async function handleExportAll(info: { key: string | number }) {
  const format = String(info.key);
  if (format === 'server-xlsx') {
    await handleServerExport();
    return;
  }
  if (format !== 'csv' && format !== 'xlsx') return;
  exporting.value = true;
  try {
    const pageSize = 1000;
    const maxRows = 10000;
    const rows: any[] = [];
    for (let p = 1; rows.length < maxRows; p++) {
      const resp = await fetchListAiUsageLogs(
        new PaginationQuery({
          paging: { page: p, pageSize },
          formValues:
            latestFormValuesRef.value &&
            Object.keys(latestFormValuesRef.value).length > 0
              ? { ...latestFormValuesRef.value }
              : undefined,
        }),
      );
      const items = (resp.items ?? []) as any[];
      rows.push(...items);
      if (items.length < pageSize) break;
    }
    const gridColumns = (gridOptions.columns ?? []) as any[];
    const cols = gridColumns
      .filter((c) => c.field)
      .map((c) => ({ title: c.title as string, key: c.field as string }));
    const sliced = rows.slice(0, maxRows);
    await downloadTableFile(format, `ai-usage-logs-${Date.now()}`, cols, sliced);
    message.success($t('ui.export.success', { count: sliced.length }));
  } catch (error: any) {
    // 原始错误必须留在控制台：翻译文案不含原因
    console.error('[export] client-side export failed', error);
    message.error(error?.message || $t('ui.export.failed'));
  } finally {
    exporting.value = false;
  }
}

const formOptions = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'modelName',
      label: $t('page.aiUsage.model'),
      componentProps: { allowClear: true },
    },
  ],
};

const gridOptions: VxeGridProps<Record<string, any>> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: { isHover: true, keyField: 'id' },
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        latestFormValuesRef.value =
          formValues && Object.keys(formValues).length > 0 ? { ...formValues } : {};
        return await fetchListAiUsageLogs(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            // formValues 字符串值由 PaginationQuery 统一转 __contains（搜索铁律）
            formValues:
              formValues && Object.keys(formValues).length > 0
                ? { ...formValues }
                : undefined,
          }),
        );
      },
    },
  },
  columns: [
    {
      title: $t('page.aiUsage.model'),
      field: 'modelName',
      minWidth: 220,
      showOverflow: 'tooltip',
      slots: { default: 'modelName' },
    },
    {
      title: $t('page.aiUsage.promptTokens'),
      field: 'promptTokens',
      width: 130,
      align: 'right',
      slots: { default: 'promptTokens' },
    },
    {
      title: $t('page.aiUsage.completionTokens'),
      field: 'completionTokens',
      width: 140,
      align: 'right',
      slots: { default: 'completionTokens' },
    },
    {
      title: $t('page.aiUsage.totalTokens'),
      field: 'totalTokens',
      width: 120,
      align: 'right',
      slots: { default: 'totalTokens' },
    },
    {
      title: $t('page.aiUsage.duration'),
      field: 'durationMs',
      width: 110,
      align: 'right',
      slots: { default: 'durationMs' },
    },
    {
      title: $t('page.aiUsage.time'),
      field: 'createdAt',
      width: 180,
      slots: { default: 'createdAt' },
    },
  ],
};

const [Grid] = useVbenVxeGrid({ gridOptions, formOptions });

onMounted(() => {
  loadSummary();
});
</script>

<template>
  <Page auto-content-height>
    <div class="flex h-full flex-col gap-4">
      <!-- 汇总卡：统一冷海蓝质感 + 图标徽章 -->
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <div
          class="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:border-[#243247] dark:bg-[#0f172a]/70 dark:shadow-none"
        >
          <div>
            <div class="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.aiUsage.monthTokens') }}
            </div>
            <div
              class="font-mono text-2xl font-semibold tabular-nums text-[color:var(--metric-blue)]"
            >
              {{ (monthTokens ?? 0).toLocaleString() }}
            </div>
          </div>
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-blue-500/20 bg-blue-500/10 text-blue-500 dark:text-blue-400"
          >
            <Zap class="h-5 w-5" />
          </div>
        </div>

        <div
          class="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:border-[#243247] dark:bg-[#0f172a]/70 dark:shadow-none"
        >
          <div>
            <div class="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.aiUsage.monthCalls') }}
            </div>
            <div
              class="font-mono text-2xl font-semibold tabular-nums text-[color:var(--metric-cyan)]"
            >
              {{ (monthCalls ?? 0).toLocaleString() }}
            </div>
          </div>
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-cyan-500/20 bg-cyan-500/10 text-cyan-500 dark:text-cyan-400"
          >
            <Activity class="h-5 w-5" />
          </div>
        </div>

        <div
          class="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:border-[#243247] dark:bg-[#0f172a]/70 dark:shadow-none"
        >
          <div class="min-w-0 flex-1 pr-3">
            <div class="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.aiUsage.quota') }}
            </div>
            <template v-if="quotaConfigured">
              <Progress
                :percent="quotaPct"
                size="small"
                :status="quotaPct > 80 ? 'exception' : 'normal'"
              />
              <div
                class="mt-1 font-mono text-xs tabular-nums text-slate-500 dark:text-slate-400"
              >
                {{ (monthTokens ?? 0).toLocaleString() }} /
                {{ (quotaLimit ?? 0).toLocaleString() }}
              </div>
            </template>
            <div
              v-else
              class="font-mono text-2xl font-semibold text-slate-400 dark:text-slate-300"
            >
              ∞
            </div>
          </div>
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-slate-400/20 bg-slate-500/10 text-slate-500 dark:text-slate-400"
          >
            <Gauge class="h-5 w-5" />
          </div>
        </div>
      </div>

      <!-- 流水列表：vxe Grid 统一搜索/服务端分页约定（与其余管理页一致） -->
      <div class="min-h-0 flex-1">
        <Grid>
          <template #toolbar-tools>
            <a-dropdown class="mr-2">
              <a-button :loading="exporting">{{ $t('ui.button.exportAll') }}</a-button>
              <template #overlay>
                <a-menu @click="handleExportAll">
                  <a-menu-item key="csv">{{ $t('ui.button.exportFormatCsv') }}</a-menu-item>
                  <a-menu-item key="xlsx">{{ $t('ui.button.exportFormatXlsx') }}</a-menu-item>
                  <a-menu-divider />
                  <a-menu-item key="server-xlsx">{{
                    $t('page.auditExport.serverFull')
                  }}</a-menu-item>
                </a-menu>
              </template>
            </a-dropdown>
          </template>

          <template #modelName="{ row }">
            <span
              v-if="row.modelName"
              class="inline-block max-w-full truncate rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
            >
              {{ row.modelName }}
            </span>
            <span v-else class="text-slate-400">-</span>
          </template>

          <template #promptTokens="{ row }">
            <span class="font-mono text-xs tabular-nums">
              {{ Number(row.promptTokens ?? 0).toLocaleString() }}
            </span>
          </template>

          <template #completionTokens="{ row }">
            <span class="font-mono text-xs tabular-nums">
              {{ Number(row.completionTokens ?? 0).toLocaleString() }}
            </span>
          </template>

          <template #totalTokens="{ row }">
            <span
              class="font-mono text-xs font-semibold tabular-nums text-slate-800 dark:text-slate-100"
            >
              {{ Number(row.totalTokens ?? 0).toLocaleString() }}
            </span>
          </template>

          <template #durationMs="{ row }">
            <span v-if="row.durationMs == null" class="text-slate-400">-</span>
            <span
              v-else
              class="font-mono text-xs tabular-nums"
              :class="row.durationMs >= 1500 ? 'text-amber-600 dark:text-amber-400' : ''"
            >
              {{ Number(row.durationMs).toLocaleString() }} ms
            </span>
          </template>

          <template #createdAt="{ row }">
            <span v-if="row.createdAt" class="font-mono text-xs tabular-nums">
              {{ dateUtil(row.createdAt).format('YYYY-MM-DD HH:mm:ss') }}
            </span>
            <span v-else class="text-slate-400">-</span>
          </template>
        </Grid>
      </div>
    </div>
  </Page>
</template>
