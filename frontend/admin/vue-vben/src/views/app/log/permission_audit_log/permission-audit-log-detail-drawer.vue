<script lang="ts" setup>
import type { auditservicev1_PermissionAuditLog } from '#/api';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { formatDateTime } from '@vben/utils';

import { Tag, Typography } from 'ant-design-vue';

import {
  permissionAuditLogActionToColor,
  permissionAuditLogActionToName,
} from '#/api';
import { $t } from '#/locales';

const row = ref<auditservicev1_PermissionAuditLog>();

const isErrorReason = computed(() =>
  /failed|error|unauthorized|forbidden|denied/i.test(row.value?.reason || ''),
);

function formatMaybeJson(raw?: string): string {
  if (!raw) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    // 非 JSON 原文直接回显
    return raw;
  }
}

const changeFields = computed(() => [
  {
    label: $t('page.permissionAuditLog.oldValue'),
    value: formatMaybeJson(row.value?.oldValue),
  },
  {
    label: $t('page.permissionAuditLog.newValue'),
    value: formatMaybeJson(row.value?.newValue),
  },
]);

const cryptoFields = computed(() => [
  { label: $t('page.permissionAuditLog.requestId'), value: row.value?.requestId || '' },
  { label: $t('page.permissionAuditLog.logHash'), value: row.value?.logHash || '' },
  { label: $t('page.permissionAuditLog.signature'), value: row.value?.signature || '' },
]);

const [Drawer, drawerApi] = useVbenDrawer({
  footer: false,
  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      row.value =
        drawerApi.getData<{ row: auditservicev1_PermissionAuditLog }>()?.row;
    } else {
      row.value = undefined;
    }
  },
});
</script>

<template>
  <Drawer
    class="w-[740px]"
    :title="$t('ui.modal.view', { moduleName: $t('page.permissionAuditLog.moduleName') })"
  >
    <div class="flex flex-col gap-4">
      <!-- 顶部摘要条 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex flex-wrap items-center gap-2">
          <Tag
            v-if="row?.action"
            :bordered="false"
            :color="permissionAuditLogActionToColor(row.action)"
            class="!m-0"
          >
            {{ permissionAuditLogActionToName(row.action) }}
          </Tag>
          <span class="truncate text-base font-semibold text-slate-900 dark:text-slate-100">
            {{ row?.targetName || row?.targetType || '-' }}
          </span>
          <span
            v-if="row?.targetType"
            class="rounded-md border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-300"
          >
            {{ row.targetType }}{{ row.targetId != null ? ` #${row.targetId}` : '' }}
          </span>
        </div>

        <div
          class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400"
        >
          <span>{{ formatDateTime(row?.createdAt ?? '') || '-' }}</span>
          <span>{{ row?.operatorName || '-' }}</span>
          <span class="font-mono">{{ row?.ipAddress || '-' }}</span>
          <span class="font-mono">
            {{ $t('page.permissionAuditLog.tenantId') }}: {{ row?.tenantId ?? '-' }}
          </span>
        </div>
      </div>

      <!-- 基本信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.permissionAuditLog.sectionBasic') }}
        </div>

        <div
          v-if="row?.reason"
          class="mb-4 rounded-md border px-3 py-2 text-xs"
          :class="
            isErrorReason
              ? 'border-red-200 bg-red-50 text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300'
              : 'border-amber-200 bg-amber-50 text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-300'
          "
        >
          <span class="font-medium">{{ $t('page.permissionAuditLog.reason') }}：</span>
          <span class="font-mono">{{ row.reason }}</span>
        </div>

        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.permissionAuditLog.targetType') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.targetType || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.permissionAuditLog.targetName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.targetName || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.permissionAuditLog.targetId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.targetId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.permissionAuditLog.operatorName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.operatorName || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.permissionAuditLog.operatorId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.operatorId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.permissionAuditLog.tenantId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.tenantId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.permissionAuditLog.ipAddress') }}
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
        </div>
      </div>

      <!-- 变更信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.permissionAuditLog.oldValue') }}
        </div>
        <div class="flex flex-col gap-3">
          <div v-for="item in changeFields" :key="item.label">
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

      <!-- 防篡改与链路追踪 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.permissionAuditLog.sectionOther') }}
        </div>
        <div class="flex flex-col gap-3">
          <div v-for="item in cryptoFields" :key="item.label">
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
              class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <span class="break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200">
                {{ item.value }}
              </span>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>
    </div>
  </Drawer>
</template>
