<template>
  <div class="p-4">
    <template v-if="isLoading">
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div
          v-for="i in 4"
          :key="i"
          class="rounded-md border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <ElSkeleton :rows="1" animated />
        </div>
      </div>
      <div
        class="mt-4 rounded-md border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
      >
        <ElSkeleton :rows="6" animated />
      </div>
    </template>

    <div v-else class="flex flex-col gap-4">
      <!-- 顶部 4 格核心 KPI -->
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div
          class="rounded-md border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.redis_cache_monitor.dbSize") }}</span>
            <ElIcon class="text-blue-500"><Coin /></ElIcon>
          </div>
          <div class="mt-2 font-mono text-2xl font-semibold text-slate-900 dark:text-slate-100">
            {{ Number(dbSize).toLocaleString() }}
          </div>
          <div class="mt-1 text-xs text-slate-400">
            {{ redisVersion ? `Redis v${redisVersion}` : "Keyspace" }}
          </div>
        </div>

        <div
          class="rounded-md border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.redis_cache_monitor.usedMemory") }}</span>
            <ElIcon class="text-emerald-500"><Cpu /></ElIcon>
          </div>
          <div class="mt-2 font-mono text-2xl font-semibold text-slate-900 dark:text-slate-100">
            {{ usedMemory }}
          </div>
          <div class="mt-1 text-xs text-slate-400">
            {{ uptimeDays != null ? $t("pages.redis_cache_monitor.uptimeDays", { days: uptimeDays }) : "Memory" }}
          </div>
        </div>

        <div
          class="rounded-md border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.redis_cache_monitor.activeClients") }}</span>
            <ElIcon class="text-sky-500"><Connection /></ElIcon>
          </div>
          <div class="mt-2 font-mono text-2xl font-semibold text-slate-900 dark:text-slate-100">
            {{ connectedClients }}
          </div>
          <div class="mt-1 text-xs text-slate-400">{{ $t("pages.redis_cache_monitor.clientsSubtitle") }}</div>
        </div>

        <div
          class="rounded-md border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.redis_cache_monitor.slowlogCardTitle") }}</span>
            <ElIcon :class="slowlog.length > 0 ? 'text-amber-500' : 'text-slate-400'">
              <Warning />
            </ElIcon>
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
            {{ slowlog.length > 0 ? $t("pages.redis_cache_monitor.slowlogAttention") : $t("pages.redis_cache_monitor.slowlogNormal") }}
          </div>
        </div>
      </div>

      <!-- INFO 分组面板 -->
      <div
        class="overflow-hidden rounded-md border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
      >
        <div
          class="flex flex-wrap items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-4 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
        >
          <ElInput
            v-model="search"
            size="small"
            clearable
            :prefix-icon="Search"
            :placeholder="$t('pages.redis_cache_monitor.searchPlaceholder')"
            class="min-w-[220px] max-w-[380px] flex-1"
          />
          <div class="ml-auto flex items-center gap-1.5">
            <ElButton size="small" :icon="Expand" @click="expandAll">
              {{ $t("pages.redis_cache_monitor.expand") }}
            </ElButton>
            <ElButton size="small" :icon="Fold" @click="collapseAll">
              {{ $t("pages.redis_cache_monitor.collapse") }}
            </ElButton>
            <ElButton size="small" :icon="Refresh" :loading="isFetching" @click="() => refetch()">
              {{ $t("pages.redis_cache_monitor.refresh") }}
            </ElButton>
          </div>
        </div>

        <ElEmpty
          v-if="filteredSections.length === 0"
          :description="$t('pages.redis_cache_monitor.noInfo')"
          class="my-8"
        />

        <div v-else class="divide-y divide-slate-200 dark:divide-[#263349]">
          <div v-for="(section, idx) in filteredSections" :key="section.name || idx">
            <button
              type="button"
              class="flex w-full cursor-pointer items-center justify-between border-0 bg-transparent px-4 py-2.5 text-left transition-colors hover:bg-slate-50 dark:bg-transparent dark:hover:bg-[#161f30]/80"
              @click="toggleSection(section.name)"
            >
              <span class="inline-flex items-center gap-2">
                <ElIcon :size="12" class="text-slate-400">
                  <ArrowDown v-if="isExpanded(section.name)" />
                  <ArrowRight v-else />
                </ElIcon>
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
                {{ $t("pages.redis_cache_monitor.noEntries") }}
              </div>
              <div
                v-else
                class="grid grid-cols-1 gap-x-6 gap-y-1.5 border-t border-slate-100 bg-slate-50/40 px-4 py-3 sm:grid-cols-2 dark:border-[#1e293b] dark:bg-[#0f172a]/50"
              >
                <div
                  v-for="(entry, eIdx) in section.entries"
                  :key="eIdx"
                  class="flex min-w-0 items-center justify-between gap-3 rounded px-2 py-1 hover:bg-white/70 dark:hover:bg-[#1a2436]"
                >
                  <span class="shrink-0 font-mono text-xs text-slate-500 dark:text-slate-400">
                    {{ entry.key }}
                  </span>
                  <div class="flex min-w-0 items-center gap-1.5">
                    <span
                      class="truncate font-mono text-xs text-slate-800 dark:text-slate-200"
                      :title="entry.value"
                    >
                      {{ entry.value || "-" }}
                    </span>
                    <ElIcon
                      v-if="entry.value"
                      :size="12"
                      class="shrink-0 cursor-pointer text-slate-400 hover:text-blue-500"
                      @click="copyText(entry.value)"
                    >
                      <DocumentCopy />
                    </ElIcon>
                  </div>
                </div>
              </div>
            </template>
          </div>
        </div>
      </div>

      <!-- SLOWLOG 慢查询表 -->
      <div
        class="overflow-hidden rounded-md border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
      >
        <div
          class="flex items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-4 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
        >
          <span class="text-sm font-semibold text-slate-800 dark:text-slate-100">
            {{ $t("pages.redis_cache_monitor.slowlogCardTitle") }}
          </span>
          <ElTag size="small" effect="light" :type="slowlog.length > 0 ? 'warning' : 'info'">
            {{ slowlog.length }}
          </ElTag>
        </div>
        <vxe-table
          :data="slowlog"
          size="small"
          border
          stripe
          show-overflow="tooltip"
          max-height="460"
          :row-config="{ isHover: true, keyField: 'id' }"
          :scroll-y="{ enabled: true, gt: 50 }"
          :empty-text="$t('pages.redis_cache_monitor.noSlowlog')"
        >
          <vxe-column field="id" :title="$t('pages.redis_cache_monitor.slowlogId')" width="80">
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ row.id }}</span>
            </template>
          </vxe-column>
          <vxe-column :title="$t('pages.redis_cache_monitor.createdAt')" width="180">
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ formatDateTime(row.createdAt ?? "") || "-" }}</span>
            </template>
          </vxe-column>
          <vxe-column :title="$t('pages.redis_cache_monitor.durationUsec')" width="130">
            <template #default="{ row }">
              <ElTag
                size="small"
                effect="light"
                :type="getDurationTagType(row.durationUsec)"
                class="!font-mono"
              >
                {{ formatDuration(row.durationUsec) }}
              </ElTag>
            </template>
          </vxe-column>
          <vxe-column
            field="clientAddr"
            :title="$t('pages.redis_cache_monitor.clientAddr')"
            width="180"
          >
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ row.clientAddr || "-" }}</span>
            </template>
          </vxe-column>
          <vxe-column
            field="clientName"
            :title="$t('pages.redis_cache_monitor.clientName')"
            width="120"
          >
            <template #default="{ row }">{{ row.clientName || "-" }}</template>
          </vxe-column>
          <vxe-column :title="$t('pages.redis_cache_monitor.args')" min-width="260">
            <template #default="{ row }">
              <code
                v-if="(row.args ?? []).length > 0"
                class="break-all rounded bg-slate-100 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:bg-[#1a2436] dark:text-slate-200"
              >
                {{ (row.args ?? []).join(" ") }}
              </code>
              <span v-else>-</span>
            </template>
          </vxe-column>
        </vxe-table>
      </div>

      <div class="text-xs text-slate-400 dark:text-slate-500">
        {{ $t("pages.redis_cache_monitor.disclaimer") }}
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElButton, ElEmpty, ElIcon, ElInput, ElMessage, ElSkeleton, ElTag } from "element-plus";
import {
  ArrowDown,
  ArrowRight,
  Coin,
  Connection,
  Cpu,
  DocumentCopy,
  Expand,
  Fold,
  Refresh,
  Search,
  Warning,
} from "@element-plus/icons-vue";
import { formatDateTime } from "@/utils";
import { $t } from "@go-wind/admin-element";
import { useRedisCacheMonitorInfo } from "@/api/composables";
import type {
  redis_cacheservicev1_RedisCacheMonitorInfo,
  redis_cacheservicev1_SlowLogEntry,
} from "@/api/generated/admin/service/v1";

const { data, isLoading, isFetching, refetch } = useRedisCacheMonitorInfo();
const search = ref("");
const expandedKeys = ref<string[]>(["Server"]);

const info = computed(
  () => (data.value as redis_cacheservicev1_RedisCacheMonitorInfo | undefined) ?? undefined
);
const sections = computed(
  () =>
    (info.value?.sections ?? []) as {
      name: string;
      entries: { key: string; value: string }[];
    }[]
);
const dbSize = computed(() => Number(info.value?.dbSize ?? 0));
const slowlog = computed(() => (info.value?.slowlog ?? []) as redis_cacheservicev1_SlowLogEntry[]);

function findValue(sectionName: string, entryKey: string): string | undefined {
  const sec = sections.value.find((s) => (s.name || "").toLowerCase() === sectionName.toLowerCase());
  return sec?.entries?.find((e) => (e.key || "").toLowerCase() === entryKey.toLowerCase())?.value;
}

const redisVersion = computed(() => findValue("Server", "redis_version"));
const usedMemory = computed(() => findValue("Memory", "used_memory_human") || "-");
const connectedClients = computed(() => findValue("Clients", "connected_clients") || "-");
const uptimeDays = computed(() => findValue("Server", "uptime_in_days"));

const normalizedQuery = computed(() => search.value.trim().toLowerCase());

const filteredSections = computed(() => {
  const q = normalizedQuery.value;
  if (!q) return sections.value;
  return sections.value
    .map((sec) => {
      if ((sec.name || "").toLowerCase().includes(q)) return sec;
      const entries = (sec.entries || []).filter(
        (e) =>
          (e.key || "").toLowerCase().includes(q) || (e.value || "").toLowerCase().includes(q)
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
  if (expandedKeys.value.includes(name)) {
    expandedKeys.value = expandedKeys.value.filter((k) => k !== name);
  } else {
    expandedKeys.value = [...expandedKeys.value, name];
  }
}

function expandAll() {
  expandedKeys.value = filteredSections.value.map((s) => s.name);
}

function collapseAll() {
  expandedKeys.value = [];
}

function formatDuration(val: unknown): string {
  const usec = Number(val ?? 0);
  return usec >= 1000 ? `${(usec / 1000).toFixed(2)} ms` : `${usec} µs`;
}

function getDurationTagType(val: unknown): "danger" | "warning" | "info" {
  const usec = Number(val ?? 0);
  if (usec >= 10000) return "danger";
  if (usec >= 1000) return "warning";
  return "info";
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (err) {
    console.error("Failed to copy text:", err);
  }
}
</script>
