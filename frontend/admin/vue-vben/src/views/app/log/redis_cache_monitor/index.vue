<script lang="ts" setup>
import type {
  redis_cacheservicev1_RedisCacheMonitorInfo,
  redis_cacheservicev1_SlowLogEntry,
} from '#/api/generated/admin/service/v1';

import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { formatDateTime } from '@vben/utils';

import { Button, Empty, Input, Skeleton, Tag, Typography } from 'ant-design-vue';
import { VxeColumn, VxeTable } from '#/adapter/vxe-table';

import { useRedisCacheMonitorInfo } from '#/api';
import { $t } from '#/locales';

const { data, isLoading, isFetching, refetch } = useRedisCacheMonitorInfo();
const search = ref('');
const expandedKeys = ref<string[]>(['Server']);

const info = computed(
  () =>
    (data.value as redis_cacheservicev1_RedisCacheMonitorInfo | undefined) ??
    undefined,
);
const sections = computed(
  () =>
    (info.value?.sections ?? []) as {
      entries: { key: string; value: string }[];
      name: string;
    }[],
);
const dbSize = computed(() => Number(info.value?.dbSize ?? 0));
const slowlog = computed(
  () => (info.value?.slowlog ?? []) as redis_cacheservicev1_SlowLogEntry[],
);

function findValue(sectionName: string, entryKey: string): string | undefined {
  const sec = sections.value.find(
    (s) => (s.name || '').toLowerCase() === sectionName.toLowerCase(),
  );
  return sec?.entries?.find(
    (e) => (e.key || '').toLowerCase() === entryKey.toLowerCase(),
  )?.value;
}

const redisVersion = computed(() => findValue('Server', 'redis_version'));
const usedMemory = computed(() => findValue('Memory', 'used_memory_human') || '-');
const connectedClients = computed(
  () => findValue('Clients', 'connected_clients') || '-',
);
const uptimeDays = computed(() => findValue('Server', 'uptime_in_days'));

const normalizedQuery = computed(() => search.value.trim().toLowerCase());

const filteredSections = computed(() => {
  const q = normalizedQuery.value;
  if (!q) return sections.value;
  return sections.value
    .map((sec) => {
      if ((sec.name || '').toLowerCase().includes(q)) return sec;
      const entries = (sec.entries || []).filter(
        (e) =>
          (e.key || '').toLowerCase().includes(q) ||
          (e.value || '').toLowerCase().includes(q),
      );
      return entries.length > 0 ? { ...sec, entries } : null;
    })
    .filter(Boolean) as typeof sections.value;
});

function isExpanded(name: string): boolean {
  if (normalizedQuery.value) return true;
  return expandedKeys.value.includes(name);
}

function toggleSection(name: string) {
  expandedKeys.value = expandedKeys.value.includes(name)
    ? expandedKeys.value.filter((k) => k !== name)
    : [...expandedKeys.value, name];
}

function expandAll() {
  expandedKeys.value = filteredSections.value.map((s) => s.name);
}

function collapseAll() {
  expandedKeys.value = [];
}

function formatDuration(usec?: number | string): string {
  const n = Number(usec ?? 0);
  if (n >= 1000) return `${(n / 1000).toFixed(2)} ms`;
  return `${n} µs`;
}

function getDurationColor(usec?: number | string): string {
  const n = Number(usec ?? 0);
  if (n >= 10000) return 'error';
  if (n >= 1000) return 'warning';
  return 'default';
}
</script>

<template>
  <Page>
    <template v-if="isLoading">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div
          v-for="i in 4"
          :key="i"
          class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <Skeleton active :paragraph="{ rows: 1 }" />
        </div>
      </div>
      <div
        class="mt-4 rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
      >
        <Skeleton active :paragraph="{ rows: 6 }" />
      </div>
    </template>

    <div v-else class="flex flex-col gap-4">
      <!-- 顶部 4 格核心 KPI -->
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div
          class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <div class="text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.redisCacheMonitor.dbSize') }}
          </div>
          <div class="mt-2 font-mono text-2xl font-semibold text-slate-900 dark:text-slate-100">
            {{ dbSize.toLocaleString() }}
          </div>
          <div class="mt-1 text-xs text-slate-400">
            {{ redisVersion ? `Redis v${redisVersion}` : 'Keyspace' }}
          </div>
        </div>

        <div
          class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <div class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.redisCacheMonitor.usedMemory') }}</div>
          <div class="mt-2 font-mono text-2xl font-semibold text-slate-900 dark:text-slate-100">
            {{ usedMemory }}
          </div>
          <div class="mt-1 text-xs text-slate-400">
            {{ uptimeDays != null ? $t('page.redisCacheMonitor.uptimeDays', { days: uptimeDays }) : 'Memory' }}
          </div>
        </div>

        <div
          class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <div class="text-xs text-slate-500 dark:text-slate-400">{{ $t('page.redisCacheMonitor.activeClients') }}</div>
          <div class="mt-2 font-mono text-2xl font-semibold text-slate-900 dark:text-slate-100">
            {{ connectedClients }}
          </div>
          <div class="mt-1 text-xs text-slate-400">{{ $t('page.redisCacheMonitor.clientsSubtitle') }}</div>
        </div>

        <div
          class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <div class="text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.redisCacheMonitor.slowlogCardTitle') }}
          </div>
          <div
            class="mt-2 font-mono text-2xl font-semibold"
            :class="
              slowlog.length > 0
                ? 'text-amber-600 dark:text-amber-400'
                : 'text-slate-900 dark:text-slate-100'
            "
          >
            {{ slowlog.length }}
          </div>
          <div class="mt-1 text-xs text-slate-400">
            {{ slowlog.length > 0 ? $t('page.redisCacheMonitor.slowlogAttention') : $t('page.redisCacheMonitor.slowlogNormal') }}
          </div>
        </div>
      </div>

      <!-- INFO 分组面板 -->
      <div
        class="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
      >
        <div
          class="flex flex-wrap items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-4 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
        >
          <Input
            v-model:value="search"
            allow-clear
            class="min-w-[220px] max-w-[380px] flex-1"
            :placeholder="$t('page.redisCacheMonitor.searchPlaceholder')"
            size="small"
          />
          <div class="ml-auto flex items-center gap-1.5">
            <Button size="small" @click="expandAll">
              {{ $t('page.redisCacheMonitor.expand') }}
            </Button>
            <Button size="small" @click="collapseAll">
              {{ $t('page.redisCacheMonitor.collapse') }}
            </Button>
            <Button :loading="isFetching" size="small" @click="() => refetch()">
              {{ $t('page.redisCacheMonitor.refresh') }}
            </Button>
          </div>
        </div>

        <Empty
          v-if="filteredSections.length === 0"
          class="my-8"
          :description="$t('page.redisCacheMonitor.noInfo')"
        />

        <div v-else class="divide-y divide-slate-200 dark:divide-[#263349]">
          <div v-for="(section, idx) in filteredSections" :key="section.name || idx">
            <button
              class="flex w-full cursor-pointer items-center justify-between border-0 bg-transparent px-4 py-2.5 text-left transition-colors hover:bg-slate-50 dark:bg-transparent dark:hover:bg-[#161f30]/80"
              type="button"
              @click="toggleSection(section.name)"
            >
              <span class="inline-flex items-center gap-2">
                <span class="text-[10px] text-slate-400">
                  {{ isExpanded(section.name) ? '▼' : '▶' }}
                </span>
                <span class="text-sm font-semibold text-slate-800 dark:text-slate-100">
                  {{ section.name }}
                </span>
                <span
                  class="rounded-full bg-slate-200/80 px-2 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300"
                >
                  {{ section.entries.length }}
                </span>
              </span>
            </button>

            <template v-if="isExpanded(section.name)">
              <div
                v-if="section.entries.length === 0"
                class="px-4 pb-4 text-xs text-slate-400"
              >
                {{ $t('page.redisCacheMonitor.noEntries') }}
              </div>
              <div
                v-else
                class="grid grid-cols-1 gap-x-6 gap-y-1.5 border-t border-slate-100 bg-slate-50/40 px-4 py-3 sm:grid-cols-2 dark:border-[#1e293b] dark:bg-[#0f172a]/50"
              >
                <div
                  v-for="(entry, eIdx) in section.entries"
                  :key="eIdx"
                  class="flex min-w-0 items-baseline justify-between gap-3 rounded px-2 py-1 hover:bg-white/70 dark:hover:bg-[#1a2436]"
                >
                  <span class="shrink-0 font-mono text-xs text-slate-500 dark:text-slate-400">
                    {{ entry.key }}
                  </span>
                  <Typography.Text
                    :copyable="entry.value ? { text: entry.value } : false"
                    class="!m-0 min-w-0 truncate text-right !font-mono !text-xs !text-slate-800 dark:!text-slate-200"
                    :title="entry.value"
                  >
                    {{ entry.value || '-' }}
                  </Typography.Text>
                </div>
              </div>
            </template>
          </div>
        </div>
      </div>

      <!-- SLOWLOG 慢查询表 -->
      <div
        class="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
      >
        <div
          class="flex items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-4 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
        >
          <span class="text-sm font-semibold text-slate-800 dark:text-slate-100">
            {{ $t('page.redisCacheMonitor.slowlogCardTitle') }}
          </span>
          <Tag :bordered="false" :color="slowlog.length > 0 ? 'warning' : 'default'" class="!m-0">
            {{ slowlog.length }}
          </Tag>
        </div>
        <VxeTable
          :data="slowlog"
          :row-config="{ isHover: true, keyField: 'id' }"
          :scroll-y="{ enabled: true, gt: 50 }"
          border
          max-height="460"
          show-overflow="tooltip"
          size="small"
          stripe
          :empty-text="$t('page.redisCacheMonitor.noSlowlog')"
        >
          <VxeColumn field="id" :title="$t('page.redisCacheMonitor.slowlogId')" width="80">
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ row.id }}</span>
            </template>
          </VxeColumn>
          <VxeColumn :title="$t('page.redisCacheMonitor.createdAt')" width="180">
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ formatDateTime(row.createdAt ?? '') || '-' }}</span>
            </template>
          </VxeColumn>
          <VxeColumn :title="$t('page.redisCacheMonitor.durationUsec')" width="130">
            <template #default="{ row }">
              <Tag
                :bordered="false"
                :color="getDurationColor(row.durationUsec)"
                class="!m-0 !font-mono !text-xs"
              >
                {{ formatDuration(row.durationUsec) }}
              </Tag>
            </template>
          </VxeColumn>
          <VxeColumn
            field="clientAddr"
            :title="$t('page.redisCacheMonitor.clientAddr')"
            width="180"
          >
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ row.clientAddr || '-' }}</span>
            </template>
          </VxeColumn>
          <VxeColumn
            field="clientName"
            :title="$t('page.redisCacheMonitor.clientName')"
            width="120"
          >
            <template #default="{ row }">{{ row.clientName || '-' }}</template>
          </VxeColumn>
          <VxeColumn :title="$t('page.redisCacheMonitor.args')" min-width="260">
            <template #default="{ row }">
              <code
                v-if="(row.args ?? []).length > 0"
                class="break-all rounded bg-slate-100 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:bg-[#1a2436] dark:text-slate-200"
              >
                {{ (row.args ?? []).join(' ') }}
              </code>
              <span v-else>-</span>
            </template>
          </VxeColumn>
        </VxeTable>
      </div>

      <div class="text-xs text-slate-400 dark:text-slate-500">
        {{ $t('page.redisCacheMonitor.disclaimer') }}
      </div>
    </div>
  </Page>
</template>
