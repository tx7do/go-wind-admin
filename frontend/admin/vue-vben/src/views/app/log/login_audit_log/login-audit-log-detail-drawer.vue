<script lang="ts" setup>
import type { auditservicev1_LoginAuditLog } from '#/api';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';

import { Tag, Typography } from 'ant-design-vue';

import {
  getLoginAuditLogActionTypeColor,
  getLoginAuditLogRiskLevelColor,
  getLoginAuditLogStatusColor,
  loginAuditLogActionTypeToName,
  loginAuditLogRiskFactorToName,
  loginAuditLogRiskLevelToName,
  loginAuditLogStatusToName,
} from '#/api';
import { $t } from '#/locales';

const row = ref<auditservicev1_LoginAuditLog>();

const isSuccess = computed(() => row.value?.status === 'SUCCESS');
const geoText = computed(() => {
  const parts = [row.value?.geoLocation?.province, row.value?.geoLocation?.city]
    .map((s) => (s || '').trim())
    .filter(Boolean);
  return Array.from(new Set(parts)).join(' ') || '-';
});

const [Drawer, drawerApi] = useVbenDrawer({
  footer: false,
  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      row.value = drawerApi.getData<{ row: auditservicev1_LoginAuditLog }>()?.row;
    } else {
      row.value = undefined;
    }
  },
});
</script>

<template>
  <Drawer
    class="w-[740px]"
    :title="$t('ui.modal.view', { moduleName: $t('page.loginAuditLog.moduleName') })"
  >
    <div class="flex flex-col gap-4">
      <!-- 顶部状态摘要条 -->
      <div
        class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <span
              class="inline-block size-2.5 shrink-0 rounded-full"
              :class="isSuccess ? 'bg-emerald-500' : 'bg-red-500'"
            />
            <span class="truncate text-base font-semibold text-slate-900 dark:text-slate-100">
              {{ row?.username || '-' }}
            </span>
            <Tag
              v-if="row?.status"
              :bordered="false"
              :color="getLoginAuditLogStatusColor(row.status)"
              class="!m-0"
            >
              {{ loginAuditLogStatusToName(row.status) }}
            </Tag>
            <Tag
              v-if="row?.actionType"
              :bordered="false"
              :color="getLoginAuditLogActionTypeColor(row.actionType)"
              class="!m-0"
            >
              {{ loginAuditLogActionTypeToName(row.actionType) }}
            </Tag>
          </div>
          <div
            class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-500 dark:text-slate-400"
          >
            <span>{{ row?.createdAt || '-' }}</span>
            <span class="font-mono">{{ row?.ipAddress || '-' }}</span>
            <span v-if="geoText !== '-'">{{ geoText }}</span>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <Tag
            v-if="row?.riskLevel"
            :bordered="false"
            :color="getLoginAuditLogRiskLevelColor(row.riskLevel)"
            class="!m-0"
          >
            {{ $t('page.loginAuditLog.riskLevel') }}: {{ loginAuditLogRiskLevelToName(row.riskLevel) }}
          </Tag>
          <span
            class="rounded-md border border-slate-200 bg-white px-2.5 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
          >
            {{ $t('page.loginAuditLog.riskScore') }}: {{ row?.riskScore ?? 0 }}
          </span>
        </div>
      </div>

      <!-- 基本信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.loginAuditLog.sectionBasic') }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.username') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.username || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.userId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.userId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.tenantName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.tenantName || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.loginMethod') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.loginMethod || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.ipAddress') }}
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
              {{ $t('page.loginAuditLog.geoLocation') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ geoText }}
            </div>
          </div>
        </div>
      </div>

      <!-- 设备信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.loginAuditLog.sectionDevice') }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.platform') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.deviceInfo?.platform || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.osName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.deviceInfo?.osName || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.browserName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.deviceInfo?.browserName || '-' }}
            </div>
          </div>
        </div>
        <div class="mt-4">
          <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.loginAuditLog.userAgent') }}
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

      <!-- 安全与链路追踪 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.loginAuditLog.sectionOther') }}
        </div>

        <div
          v-if="row?.failureReason"
          class="mb-4 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300"
        >
          <span class="font-medium">{{ $t('page.loginAuditLog.failureReason') }}：</span>
          {{ row.failureReason }}
        </div>

        <div class="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.mfaStatus') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.mfaStatus || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.sessionId') }}
            </div>
            <Typography.Text
              v-if="row?.sessionId"
              :copyable="{ text: row.sessionId }"
              class="!font-mono !text-xs !text-slate-700 dark:!text-slate-200"
            >
              {{ row.sessionId }}
            </Typography.Text>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.requestId') }}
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
              {{ $t('page.loginAuditLog.traceId') }}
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

        <div class="mt-4">
          <div class="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.loginAuditLog.riskFactors') }}
          </div>
          <div v-if="row?.riskFactors?.length" class="flex flex-wrap gap-1.5">
            <Tag
              v-for="factor in row.riskFactors"
              :key="factor"
              :bordered="false"
              class="!m-0"
            >
              {{ loginAuditLogRiskFactorToName(factor) }}
            </Tag>
          </div>
          <span v-else class="text-sm text-slate-400">-</span>
        </div>

        <div class="mt-4 flex flex-col gap-3">
          <div>
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.loginAuditLog.logHash') }}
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
              {{ $t('page.loginAuditLog.signature') }}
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
