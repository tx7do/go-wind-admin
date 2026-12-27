<script lang="ts" setup>
import type { auditservicev1_OperationAuditLog } from '#/api';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { formatDateTime } from '@vben/utils';

import { Tag, Typography } from 'ant-design-vue';

import {
  operationAuditLogActionToColor,
  operationAuditLogActionToName,
  successToColor,
} from '#/api';
import { $t } from '#/locales';

const row = ref<auditservicev1_OperationAuditLog>();

const geoText = computed(() => {
  const parts = [row.value?.geoLocation?.province, row.value?.geoLocation?.city]
    .map((s) => (s || '').trim())
    .filter(Boolean);
  return Array.from(new Set(parts)).join(' ') || '-';
});

const sensitiveText = computed(() => {
  const s = row.value?.sensitiveLevel;
  if (!s || s === 'SENSITIVE_LEVEL_UNSPECIFIED') return '-';
  return s;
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

const dataFields = computed(() => [
  {
    label: $t('page.operationAuditLog.beforeData'),
    value: formatMaybeJson(row.value?.beforeData),
  },
  {
    label: $t('page.operationAuditLog.afterData'),
    value: formatMaybeJson(row.value?.afterData),
  },
]);

const [Drawer, drawerApi] = useVbenDrawer({
  footer: false,
  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      row.value = drawerApi.getData<{ row: auditservicev1_OperationAuditLog }>()?.row;
    } else {
      row.value = undefined;
    }
  },
});
</script>

<template>
  <Drawer
    class="w-[740px]"
    :title="$t('ui.modal.view', { moduleName: $t('page.operationAuditLog.moduleName') })"
  >
    <div class="flex flex-col gap-4">
      <!-- 顶部操作摘要条 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex min-w-0 flex-wrap items-center gap-2">
            <Tag
              v-if="row?.action"
              :bordered="false"
              :color="operationAuditLogActionToColor(row.action)"
              class="!m-0"
            >
              {{ operationAuditLogActionToName(row.action) }}
            </Tag>
            <span class="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ row?.resourceType || '-' }}{{ row?.resourceId ? ` #${row.resourceId}` : '' }}
            </span>
          </div>

          <div class="flex items-center gap-2">
            <Tag
              v-if="row?.success !== undefined && row?.success !== null"
              :bordered="false"
              :color="successToColor(row.success)"
              class="!m-0"
            >
              {{
                row.success
                  ? $t('enum.successStatus.success')
                  : $t('enum.successStatus.failed')
              }}
            </Tag>
            <span
              v-if="sensitiveText !== '-'"
              class="rounded-md border border-slate-200 bg-white px-2 py-0.5 text-xs text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ $t('page.operationAuditLog.sensitiveLevel') }}: {{ sensitiveText }}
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
          {{ $t('page.operationAuditLog.sectionBasic') }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.resourceType') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.resourceType || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.resourceId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.resourceId || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.sensitiveLevel') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ sensitiveText }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.username') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ row?.username || '-' }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.userId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.userId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.tenantName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.tenantName || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.ipAddress') }}
            </div>
            <Typography.Text
              v-if="row?.ipAddress"
              :copyable="{ text: row.ipAddress }"
              class="!font-mono !text-sm !text-slate-800 dark:!text-slate-100"
            >
              {{ row.ipAddress }}
            </Typography.Text>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.geoLocation') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ geoText }}</div>
          </div>
        </div>
      </div>

      <!-- 数据变更 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.operationAuditLog.beforeData') }}
        </div>

        <div
          v-if="row?.failureReason"
          class="mb-4 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300"
        >
          <span class="font-medium">{{ $t('page.operationAuditLog.failureReason') }}：</span>
          {{ row.failureReason }}
        </div>

        <div class="flex flex-col gap-3">
          <div v-for="item in dataFields" :key="item.label">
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
                class="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200"
              >{{ item.value }}</pre>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>

      <!-- 链路追踪与签名 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.operationAuditLog.sectionOther') }}
        </div>
        <div class="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.requestId') }}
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
              {{ $t('page.operationAuditLog.traceId') }}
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
        </div>
        <div class="mt-4 flex flex-col gap-3">
          <div>
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.logHash') }}
            </div>
            <div
              v-if="row?.logHash"
              class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <Typography.Text
                :copyable="{ text: row.logHash }"
                class="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
              >
                {{ row.logHash }}
              </Typography.Text>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
          <div>
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.operationAuditLog.signature') }}
            </div>
            <div
              v-if="row?.signature"
              class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <Typography.Text
                :copyable="{ text: row.signature }"
                class="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
              >
                {{ row.signature }}
              </Typography.Text>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>
    </div>
  </Drawer>
</template>
