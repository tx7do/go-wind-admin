<script lang="ts" setup>
import type { auditservicev1_ApiAuditLog } from '#/api';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { formatDateTime } from '@vben/utils';

import { Tag, Typography } from 'ant-design-vue';

import { successToColor, successToNameWithStatusCode } from '#/api';
import { $t } from '#/locales';

const methodColorMap: Record<string, string> = {
  DELETE: 'red',
  GET: 'blue',
  PATCH: 'gold',
  POST: 'green',
  PUT: 'orange',
};

const row = ref<auditservicev1_ApiAuditLog>();

const method = computed(() => (row.value?.httpMethod || '').toUpperCase());
const geoText = computed(() => {
  const parts = [row.value?.geoLocation?.province, row.value?.geoLocation?.city]
    .map((s) => (s || '').trim())
    .filter(Boolean);
  return Array.from(new Set(parts)).join(' ') || '-';
});

function formatMaybeJson(raw?: string): string {
  if (!raw) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    // 非 JSON 原文直接回显
    return raw;
  }
}

const codeFields = computed(() => [
  { label: $t('page.apiAuditLog.logHash'), value: row.value?.logHash || '', pre: false },
  { label: $t('page.apiAuditLog.signature'), value: row.value?.signature || '', pre: false },
  {
    label: $t('page.apiAuditLog.requestBody'),
    value: formatMaybeJson(row.value?.requestBody),
    pre: true,
  },
  {
    label: $t('page.apiAuditLog.requestHeader'),
    value: formatMaybeJson(row.value?.requestHeader),
    pre: true,
  },
  {
    label: $t('page.apiAuditLog.response'),
    value: formatMaybeJson(row.value?.response),
    pre: true,
  },
]);

const [Drawer, drawerApi] = useVbenDrawer({
  footer: false,
  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      row.value = drawerApi.getData<{ row: auditservicev1_ApiAuditLog }>()?.row;
    } else {
      row.value = undefined;
    }
  },
});
</script>

<template>
  <Drawer
    class="w-[740px]"
    :title="$t('ui.modal.view', { moduleName: $t('page.apiAuditLog.moduleName') })"
  >
    <div class="flex flex-col gap-4">
      <!-- 顶部请求摘要条 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex min-w-0 items-center gap-2">
            <Tag
              v-if="method"
              :bordered="false"
              :color="methodColorMap[method] || 'default'"
              class="!m-0 shrink-0 !font-mono !text-xs !font-semibold"
            >
              {{ method }}
            </Tag>
            <span class="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ row?.path || '-' }}
            </span>
          </div>

          <div class="flex items-center gap-2">
            <Tag
              v-if="row?.success !== undefined && row?.success !== null"
              :bordered="false"
              :color="successToColor(row.success)"
              class="!m-0"
            >
              {{ successToNameWithStatusCode(row.success, row?.statusCode ?? 0) }}
            </Tag>
            <span
              v-if="row?.latencyMs != null"
              class="rounded-md border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ row.latencyMs }} ms
            </span>
          </div>
        </div>

        <div
          class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400"
        >
          <span>{{ formatDateTime(row?.createdAt ?? '') || '-' }}</span>
          <span>{{ row?.username || '-' }}</span>
          <span class="font-mono">{{ row?.ipAddress || '-' }}</span>
          <span v-if="geoText !== '-'">{{ geoText }}</span>
        </div>
      </div>

      <!-- 基本信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.apiAuditLog.sectionBasic') }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.username') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ row?.username || '-' }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.userId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.userId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.tenantName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.tenantName || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.statusCode') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.statusCode ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.latencyMs') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.latencyMs ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.geoLocation') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ geoText }}</div>
          </div>
        </div>
        <div class="mt-4">
          <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.apiAuditLog.requestUri') }}
          </div>
          <div
            v-if="row?.requestUri"
            class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
          >
            <Typography.Text
              :copyable="{ text: row.requestUri }"
              class="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
            >
              {{ row.requestUri }}
            </Typography.Text>
          </div>
          <div v-else class="text-sm text-slate-400">-</div>
        </div>
      </div>

      <!-- 接口信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.apiAuditLog.sectionApi') }}
        </div>
        <div class="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.apiModule') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ row?.apiModule || '-' }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.apiDescription') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.apiDescription || '-' }}
            </div>
          </div>
        </div>
        <div class="mt-4 flex flex-col gap-3">
          <div>
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.apiOperation') }}
            </div>
            <div
              v-if="row?.apiOperation"
              class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <Typography.Text
                :copyable="{ text: row.apiOperation }"
                class="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
              >
                {{ row.apiOperation }}
              </Typography.Text>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
          <div>
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.referer') }}
            </div>
            <div
              v-if="row?.referer"
              class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <Typography.Text
                :copyable="{ text: row.referer }"
                class="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
              >
                {{ row.referer }}
              </Typography.Text>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>

      <!-- 设备信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.apiAuditLog.sectionDevice') }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.platform') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.deviceInfo?.platform || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.osName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.deviceInfo?.osName || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.browserName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.deviceInfo?.browserName || '-' }}
            </div>
          </div>
        </div>
        <div class="mt-4">
          <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.apiAuditLog.userAgent') }}
          </div>
          <div
            v-if="row?.deviceInfo?.userAgent"
            class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
          >
            <Typography.Text
              :copyable="{ text: row.deviceInfo.userAgent }"
              class="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
            >
              {{ row.deviceInfo.userAgent }}
            </Typography.Text>
          </div>
          <div v-else class="text-sm text-slate-400">-</div>
        </div>
      </div>

      <!-- 链路追踪与载荷 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.apiAuditLog.sectionOther') }}
        </div>

        <div
          v-if="row?.reason"
          class="mb-4 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300"
        >
          <span class="font-medium">{{ $t('page.apiAuditLog.reason') }}：</span>
          {{ row.reason }}
        </div>

        <div class="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.requestId') }}
            </div>
            <Typography.Text
              v-if="row?.requestId"
              :copyable="{ text: row.requestId }"
              class="!font-mono !text-xs !text-slate-700 dark:!text-slate-200"
            >
              {{ row.requestId }}
            </Typography.Text>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.traceId') }}
            </div>
            <Typography.Text
              v-if="row?.traceId"
              :copyable="{ text: row.traceId }"
              class="!font-mono !text-xs !text-slate-700 dark:!text-slate-200"
            >
              {{ row.traceId }}
            </Typography.Text>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.apiAuditLog.spanId') }}
            </div>
            <Typography.Text
              v-if="row?.spanId"
              :copyable="{ text: row.spanId }"
              class="!font-mono !text-xs !text-slate-700 dark:!text-slate-200"
            >
              {{ row.spanId }}
            </Typography.Text>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>

        <div class="mt-4 flex flex-col gap-3">
          <div v-for="item in codeFields" :key="item.label">
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ item.label }}</span>
              <Typography.Text
                v-if="item.value"
                :copyable="{ text: item.value }"
                class="!m-0 !text-xs !text-slate-400"
              />
            </div>
            <div
              v-if="item.value"
              class="max-h-60 overflow-auto rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <pre
                v-if="item.pre"
                class="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200"
              >{{ item.value }}</pre>
              <span
                v-else
                class="break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200"
              >{{ item.value }}</span>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>
    </div>
  </Drawer>
</template>
