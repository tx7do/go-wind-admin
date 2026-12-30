<script lang="ts" setup>
import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';
import {
  createIconifyIcon,
  LucideCheck,
  LucideCopy,
  LucideRefreshCw,
} from '@vben/icons';
import { $t } from '@vben/locales';
import { formatDateTime } from '@vben/utils';

import { Button, Empty, Progress, Skeleton, Tag } from 'ant-design-vue';

import { useServerMonitorInfo } from '#/api';
import type {
  server_monitorservicev1_ServerMonitorInfo as ServerMonitorInfo,
} from '#/api/generated/admin/service/v1';

const LucideDatabase = createIconifyIcon('lucide:database');
const LucideZap = createIconifyIcon('lucide:zap');
const LucideClock = createIconifyIcon('lucide:clock');
const LucideServer = createIconifyIcon('lucide:server');

const { data, isLoading, isFetching, refetch } = useServerMonitorInfo();

const info = computed(() => (data.value ?? undefined) as ServerMonitorInfo | undefined);
const go = computed(() => info.value?.go);
const db = computed(() => info.value?.database);
const host = computed(() => info.value?.host);

const memAlloc = computed(() => Number(go.value?.memAllocBytes ?? 0));
const memSys = computed(() => Number(go.value?.memSysBytes ?? 0));
const memPercent = computed(() =>
  memSys.value > 0 ? Math.min(100, Math.round((memAlloc.value / memSys.value) * 100)) : 0,
);

const maxOpen = computed(() => Number(db.value?.maxOpenConnections ?? 0));
const openConn = computed(() => Number(db.value?.openConnections ?? 0));
const dbPercent = computed(() =>
  maxOpen.value > 0 ? Math.min(100, Math.round((openConn.value / maxOpen.value) * 100)) : 0,
);

function fmtBytes(bytes?: number | string): string {
  const n = Number(bytes ?? 0);
  if (!Number.isFinite(n)) return '-';
  if (n >= 1024 ** 3) return `${(n / 1024 ** 3).toFixed(2)} GB`;
  if (n >= 1024 ** 2) return `${(n / 1024 ** 2).toFixed(2)} MB`;
  if (n >= 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${n} B`;
}

function fmtUptime(seconds?: number | string): string {
  const s = Number(seconds ?? 0);
  if (!Number.isFinite(s)) return '-';
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d}d ${h}h ${m}m`;
  if (h > 0) return `${h}h ${m}m`;
  return `${m}m ${Math.floor(s % 60)}s`;
}

const copiedHost = ref(false);

async function handleCopyHost(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    copiedHost.value = true;
    window.setTimeout(() => {
      copiedHost.value = false;
    }, 1500);
  } catch (error) {
    console.error('复制失败', error);
  }
}
</script>

<template>
  <Page auto-content-height :title="$t('page.serverMonitor.moduleName')">
    <!-- 骨架屏 -->
    <template v-if="isLoading">
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <div
          v-for="i in 4"
          :key="i"
          class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <Skeleton active :paragraph="{ rows: 1 }" />
        </div>
      </div>
      <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-3">
        <div
          v-for="i in 3"
          :key="i"
          class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <Skeleton active :paragraph="{ rows: 4 }" />
        </div>
      </div>
    </template>

    <div v-else class="space-y-4">
      <!-- 顶部 4-KPI 概览条 -->
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <!-- 数据库状态 -->
        <div class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t('page.serverMonitor.database') }}</span>
            <LucideDatabase class="size-3.5 opacity-70" />
          </div>
          <div class="mt-2 flex items-center gap-2">
            <template v-if="db?.pingOk === true">
              <span class="inline-block size-2.5 rounded-full bg-emerald-500" />
              <span class="text-xl font-semibold text-emerald-500">{{ $t('page.serverMonitor.pingOk') }}</span>
            </template>
            <template v-else-if="db?.pingOk === false">
              <span class="inline-block size-2.5 rounded-full bg-red-500" />
              <span class="text-xl font-semibold text-red-500">{{ $t('page.serverMonitor.pingFail') }}</span>
            </template>
            <span v-else class="text-xl font-semibold text-slate-400">-</span>
          </div>
          <div class="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
            {{ db ? `${openConn} / ${maxOpen || '∞'} (${db.driver || '-'})` : '-' }}
          </div>
        </div>

        <!-- 堆内存分配 -->
        <div class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t('page.serverMonitor.memAlloc') }}</span>
            <LucideServer class="size-3.5 opacity-70" />
          </div>
          <div class="mt-2 font-mono text-xl font-semibold tabular-nums text-slate-900 dark:text-slate-50">
            {{ go ? fmtBytes(memAlloc) : '-' }}
          </div>
          <div class="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
            {{ go ? `${$t('page.serverMonitor.memSys')} ${fmtBytes(memSys)}` : '-' }}
          </div>
        </div>

        <!-- Goroutine 数 -->
        <div class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t('page.serverMonitor.numGoroutine') }}</span>
            <LucideZap class="size-3.5 opacity-70" />
          </div>
          <div class="mt-2 font-mono text-xl font-semibold tabular-nums text-slate-900 dark:text-slate-50">
            {{ go ? (go.numGoroutine ?? '-') : '-' }}
          </div>
          <div class="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
            {{ go ? `${$t('page.serverMonitor.gcCycles')} ${go.gcCycles ?? 0}` : '-' }}
          </div>
        </div>

        <!-- 运行时长 -->
        <div class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t('page.serverMonitor.uptime') }}</span>
            <LucideClock class="size-3.5 opacity-70" />
          </div>
          <div class="mt-2 font-mono text-xl font-semibold tabular-nums text-slate-900 dark:text-slate-50">
            {{ go ? fmtUptime(go.uptimeSeconds) : '-' }}
          </div>
          <div class="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
            {{ go?.version || '-' }}
          </div>
        </div>
      </div>

      <!-- 刷新控制条 -->
      <div class="flex items-center justify-between rounded-lg border border-slate-200 bg-white px-4 py-2 dark:border-[#263349] dark:bg-[#111827]">
        <div class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
          <span class="inline-block size-2 animate-pulse rounded-full bg-emerald-500" />
          <span>
            {{ $t('page.serverMonitor.disclaimer') }}
            <span v-if="info?.collectedAt" class="font-mono">({{ formatDateTime(info.collectedAt) }})</span>
          </span>
        </div>
        <Button size="small" :loading="isFetching" @click="() => refetch()">
          <template #icon>
            <LucideRefreshCw class="size-3.5" />
          </template>
          {{ $t('ui.button.refresh') }}
        </Button>
      </div>

      <!-- 三列详情卡片 -->
      <div class="grid grid-cols-1 gap-4 xl:grid-cols-3">
        <!-- 数据库 -->
        <section class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="mb-3 flex items-center justify-between border-b border-slate-100 pb-3 dark:border-[#1e2a3f]">
            <div class="flex items-center gap-2">
              <LucideDatabase class="size-4 text-blue-500" />
              <span class="text-sm font-semibold">{{ $t('page.serverMonitor.database') }}</span>
            </div>
            <Tag v-if="db?.pingOk === true" color="success" class="!m-0">
              {{ $t('page.serverMonitor.pingOk') }}
            </Tag>
            <Tag v-else-if="db?.pingOk === false" color="error" class="!m-0">
              {{ $t('page.serverMonitor.pingFail') }}
            </Tag>
          </div>
          <template v-if="db">
            <div
              v-if="maxOpen > 0"
              class="mb-3 rounded-md border border-slate-200/80 bg-slate-50/70 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]"
            >
              <div class="mb-1 flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400">
                <span>{{ $t('page.serverMonitor.openConnections') }} / {{ $t('page.serverMonitor.maxOpenConnections') }}</span>
                <span class="font-mono tabular-nums">{{ openConn }} / {{ maxOpen }} ({{ dbPercent }}%)</span>
              </div>
              <Progress
                :percent="dbPercent"
                :show-info="false"
                size="small"
                :stroke-color="dbPercent >= 85 ? '#ef4444' : dbPercent >= 60 ? '#f59e0b' : '#3b82f6'"
              />
            </div>
            <div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.dbDriver') }}</span>
                <span class="font-mono text-xs">{{ db.driver || '-' }}</span>
              </div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.maxOpenConnections') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ db.maxOpenConnections ?? '-' }}</span>
              </div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.openConnections') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ db.openConnections ?? '-' }}</span>
              </div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.inUseConnections') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ db.inUseConnections ?? 0 }}</span>
              </div>
              <div class="flex items-center justify-between gap-4 py-2.5">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.idleConnections') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ db.idleConnections ?? '-' }}</span>
              </div>
            </div>
            <div
              v-if="db.pingError"
              class="mt-3 rounded-md border border-red-500/30 bg-red-500/10 px-3 py-2 font-mono text-xs text-red-500"
            >
              {{ db.pingError }}
            </div>
          </template>
          <Empty v-else :description="$t('page.serverMonitor.noData')" />
        </section>

        <!-- Go 运行时 -->
        <section class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="mb-3 flex items-center justify-between border-b border-slate-100 pb-3 dark:border-[#1e2a3f]">
            <div class="flex items-center gap-2">
              <LucideZap class="size-4 text-sky-500" />
              <span class="text-sm font-semibold">{{ $t('page.serverMonitor.goRuntime') }}</span>
            </div>
            <Tag v-if="go?.version" color="blue" class="!m-0 font-mono text-xs">
              {{ go.version }}
            </Tag>
          </div>
          <template v-if="go">
            <div class="mb-3 rounded-md border border-slate-200/80 bg-slate-50/70 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]">
              <div class="mb-1 flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400">
                <span>{{ $t('page.serverMonitor.memAlloc') }} / {{ $t('page.serverMonitor.memSys') }}</span>
                <span class="font-mono tabular-nums">{{ memPercent }}%</span>
              </div>
              <Progress
                :percent="memPercent"
                :show-info="false"
                size="small"
                :stroke-color="memPercent >= 85 ? '#ef4444' : memPercent >= 65 ? '#f59e0b' : '#0ea5e9'"
              />
            </div>
            <div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.numGoroutine') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ go.numGoroutine ?? '-' }}</span>
              </div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.memAlloc') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ fmtBytes(memAlloc) }}</span>
              </div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.memSys') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ fmtBytes(memSys) }}</span>
              </div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.gcCycles') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ go.gcCycles ?? '-' }}</span>
              </div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 last:border-b-0 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.uptime') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ fmtUptime(go.uptimeSeconds) }}</span>
              </div>
              <div v-if="go.startedAt" class="flex items-center justify-between gap-4 py-2.5">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.startTime') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ formatDateTime(go.startedAt) }}</span>
              </div>
            </div>
          </template>
          <Empty v-else :description="$t('page.serverMonitor.noData')" />
        </section>

        <!-- 主机信息 -->
        <section class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="mb-3 flex items-center justify-between border-b border-slate-100 pb-3 dark:border-[#1e2a3f]">
            <div class="flex items-center gap-2">
              <LucideServer class="size-4 text-indigo-500" />
              <span class="text-sm font-semibold">{{ $t('page.serverMonitor.host') }}</span>
            </div>
            <Tag v-if="host?.os || host?.arch" color="geekblue" class="!m-0 font-mono text-xs">
              {{ `${host.os ?? '-'} / ${host.arch ?? '-'}` }}
            </Tag>
          </div>
          <template v-if="host">
            <div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.hostname') }}</span>
                <span class="inline-flex items-center gap-1.5 font-mono text-xs">
                  <span>{{ host.hostname || '-' }}</span>
                  <button
                    v-if="host.hostname"
                    type="button"
                    class="text-primary inline-flex cursor-pointer items-center border-0 bg-transparent p-0 opacity-75 hover:opacity-100"
                    @click="handleCopyHost(host.hostname)"
                  >
                    <LucideCheck v-if="copiedHost" class="size-3.5 text-green-500" />
                    <LucideCopy v-else class="size-3.5" />
                  </button>
                </span>
              </div>
              <div class="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 dark:border-[#1e2a3f]">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.os') }}</span>
                <span class="font-mono text-xs">{{ `${host.os ?? '-'} / ${host.arch ?? '-'}` }}</span>
              </div>
              <div class="flex items-center justify-between gap-4 py-2.5">
                <span class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.serverMonitor.numCpu') }}</span>
                <span class="font-mono text-xs tabular-nums">{{ host.numCpu ?? '-' }}</span>
              </div>
            </div>
          </template>
          <Empty v-else :description="$t('page.serverMonitor.noData')" />
        </section>
      </div>
    </div>
  </Page>
</template>
