<template>
  <div class="app-container h-full w-full overflow-auto">
    <!-- 骨架屏 -->
    <template v-if="isLoading">
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <div
          v-for="i in 4"
          :key="i"
          class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <ElSkeleton :rows="1" animated />
        </div>
      </div>
      <div class="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-3">
        <div
          v-for="i in 3"
          :key="i"
          class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
        >
          <ElSkeleton :rows="4" animated />
        </div>
      </div>
    </template>

    <div v-else class="space-y-4">
      <!-- 顶部 4-KPI 概览条 -->
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <!-- 数据库状态 -->
        <div class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.server_monitor.database") }}</span>
            <ElIcon class="text-sm opacity-70"><Coin /></ElIcon>
          </div>
          <div class="mt-2 flex items-center gap-2">
            <template v-if="db?.pingOk === true">
              <span class="inline-block h-2.5 w-2.5 rounded-full bg-emerald-500" />
              <span class="text-xl font-semibold text-emerald-500">{{ $t("pages.server_monitor.pingOk") }}</span>
            </template>
            <template v-else-if="db?.pingOk === false">
              <span class="inline-block h-2.5 w-2.5 rounded-full bg-red-500" />
              <span class="text-xl font-semibold text-red-500">{{ $t("pages.server_monitor.pingFail") }}</span>
            </template>
            <span v-else class="text-xl font-semibold text-slate-400">-</span>
          </div>
          <div class="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
            {{ db ? `${openConn} / ${maxOpen || "∞"} (${db.driver || "-"})` : "-" }}
          </div>
        </div>

        <!-- 堆内存分配 -->
        <div class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.server_monitor.memAlloc") }}</span>
            <ElIcon class="text-sm opacity-70"><Monitor /></ElIcon>
          </div>
          <div class="mt-2 font-mono text-xl font-semibold tabular-nums text-slate-900 dark:text-slate-50">
            {{ go ? fmtBytes(memAlloc) : "-" }}
          </div>
          <div class="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
            {{ go ? `${$t("pages.server_monitor.memSys")} ${fmtBytes(memSys)}` : "-" }}
          </div>
        </div>

        <!-- Goroutine 数 -->
        <div class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.server_monitor.numGoroutine") }}</span>
            <ElIcon class="text-sm opacity-70"><Lightning /></ElIcon>
          </div>
          <div class="mt-2 font-mono text-xl font-semibold tabular-nums text-slate-900 dark:text-slate-50">
            {{ go ? (go.numGoroutine ?? "-") : "-" }}
          </div>
          <div class="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
            {{ go ? `${$t("pages.server_monitor.gcCycles")} ${go.gcCycles ?? 0}` : "-" }}
          </div>
        </div>

        <!-- 运行时长 -->
        <div class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.server_monitor.uptime") }}</span>
            <ElIcon class="text-sm opacity-70"><Clock /></ElIcon>
          </div>
          <div class="mt-2 font-mono text-xl font-semibold tabular-nums text-slate-900 dark:text-slate-50">
            {{ go ? fmtUptime(go.uptimeSeconds) : "-" }}
          </div>
          <div class="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
            {{ go?.version || "-" }}
          </div>
        </div>
      </div>

      <!-- 刷新控制条 -->
      <div class="flex items-center justify-between rounded-lg border border-slate-200 bg-white px-4 py-2 dark:border-[#263349] dark:bg-[#111827]">
        <div class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
          <span class="inline-block h-2 w-2 animate-pulse rounded-full bg-emerald-500" />
          <span>{{ $t("pages.server_monitor.disclaimer") }}</span>
        </div>
        <ElButton size="small" :icon="Refresh" :loading="isFetching" @click="() => refetch()">
          {{ $t("common.button.refresh") }}
        </ElButton>
      </div>

      <!-- 三列详情卡片 -->
      <div class="grid grid-cols-1 gap-4 xl:grid-cols-3">
        <!-- 数据库 -->
        <section class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="mb-3 flex items-center justify-between border-b border-slate-100 pb-3 dark:border-[#1e2a3f]">
            <div class="flex items-center gap-2">
              <ElIcon class="text-blue-500"><Coin /></ElIcon>
              <span class="text-sm font-semibold">{{ $t("pages.server_monitor.database") }}</span>
            </div>
            <ElTag v-if="db?.pingOk === true" type="success" size="small">
              {{ $t("pages.server_monitor.pingOk") }}
            </ElTag>
            <ElTag v-else-if="db?.pingOk === false" type="danger" size="small">
              {{ $t("pages.server_monitor.pingFail") }}
            </ElTag>
          </div>

          <template v-if="db">
            <div
              v-if="maxOpen > 0"
              class="mb-3 rounded-md border border-slate-200/80 bg-slate-50/70 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]"
            >
              <div class="mb-1 flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400">
                <span>{{ $t("pages.server_monitor.openConnections") }} / {{ $t("pages.server_monitor.maxOpenConnections") }}</span>
                <span class="font-mono tabular-nums">{{ openConn }} / {{ maxOpen }} ({{ dbPercent }}%)</span>
              </div>
              <ElProgress
                :percentage="dbPercent"
                :show-text="false"
                :stroke-width="6"
                :color="dbPercent >= 85 ? '#ef4444' : dbPercent >= 60 ? '#f59e0b' : '#3b82f6'"
              />
            </div>
            <div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.dbDriver") }}</span>
                <span class="kv-value">{{ db.driver || "-" }}</span>
              </div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.maxOpenConnections") }}</span>
                <span class="kv-value">{{ db.maxOpenConnections ?? "-" }}</span>
              </div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.openConnections") }}</span>
                <span class="kv-value">{{ db.openConnections ?? "-" }}</span>
              </div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.inUseConnections") }}</span>
                <span class="kv-value">{{ db.inUseConnections ?? 0 }}</span>
              </div>
              <div class="kv-row">
                <span class="kv-label">{{ $t("pages.server_monitor.idleConnections") }}</span>
                <span class="kv-value">{{ db.idleConnections ?? "-" }}</span>
              </div>
            </div>
            <div
              v-if="db.pingError"
              class="mt-3 rounded-md border border-red-500/30 bg-red-500/10 px-3 py-2 font-mono text-xs text-red-500"
            >
              {{ db.pingError }}
            </div>
          </template>
          <ElEmpty v-else :description="$t('pages.server_monitor.noData')" />
        </section>

        <!-- Go 运行时 -->
        <section class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="mb-3 flex items-center justify-between border-b border-slate-100 pb-3 dark:border-[#1e2a3f]">
            <div class="flex items-center gap-2">
              <ElIcon class="text-sky-500"><Lightning /></ElIcon>
              <span class="text-sm font-semibold">{{ $t("pages.server_monitor.goRuntime") }}</span>
            </div>
            <ElTag v-if="go?.version" size="small" class="font-mono text-xs">
              {{ go.version }}
            </ElTag>
          </div>

          <template v-if="go">
            <div class="mb-3 rounded-md border border-slate-200/80 bg-slate-50/70 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]">
              <div class="mb-1 flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400">
                <span>{{ $t("pages.server_monitor.memAlloc") }} / {{ $t("pages.server_monitor.memSys") }}</span>
                <span class="font-mono tabular-nums">{{ memPercent }}%</span>
              </div>
              <ElProgress
                :percentage="memPercent"
                :show-text="false"
                :stroke-width="6"
                :color="memPercent >= 85 ? '#ef4444' : memPercent >= 65 ? '#f59e0b' : '#0ea5e9'"
              />
            </div>
            <div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.numGoroutine") }}</span>
                <span class="kv-value">{{ go.numGoroutine ?? "-" }}</span>
              </div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.memAlloc") }}</span>
                <span class="kv-value">{{ fmtBytes(memAlloc) }}</span>
              </div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.memSys") }}</span>
                <span class="kv-value">{{ fmtBytes(memSys) }}</span>
              </div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.gcCycles") }}</span>
                <span class="kv-value">{{ go.gcCycles ?? "-" }}</span>
              </div>
              <div class="kv-row" :class="go.startedAt ? 'border-b border-slate-100 dark:border-[#1e2a3f]' : ''">
                <span class="kv-label">{{ $t("pages.server_monitor.uptime") }}</span>
                <span class="kv-value">{{ fmtUptime(go.uptimeSeconds) }}</span>
              </div>
              <div v-if="go.startedAt" class="kv-row">
                <span class="kv-label">{{ $t("pages.server_monitor.startTime") }}</span>
                <span class="kv-value">{{ formatDateTime(go.startedAt as any) }}</span>
              </div>
            </div>
          </template>
          <ElEmpty v-else :description="$t('pages.server_monitor.noData')" />
        </section>

        <!-- 主机信息 -->
        <section class="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <div class="mb-3 flex items-center justify-between border-b border-slate-100 pb-3 dark:border-[#1e2a3f]">
            <div class="flex items-center gap-2">
              <ElIcon class="text-indigo-500"><Monitor /></ElIcon>
              <span class="text-sm font-semibold">{{ $t("pages.server_monitor.host") }}</span>
            </div>
            <ElTag v-if="host?.os || host?.arch" type="info" size="small" class="font-mono text-xs">
              {{ `${host.os ?? "-"} / ${host.arch ?? "-"}` }}
            </ElTag>
          </div>

          <template v-if="host">
            <div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.hostname") }}</span>
                <span class="kv-value inline-flex items-center gap-1.5">
                  <span>{{ host.hostname || "-" }}</span>
                  <ElIcon
                    v-if="host.hostname"
                    class="cursor-pointer text-[var(--el-color-primary)] opacity-75 hover:opacity-100"
                    @click="handleCopy(host.hostname)"
                  >
                    <CopyDocument />
                  </ElIcon>
                </span>
              </div>
              <div class="kv-row border-b border-slate-100 dark:border-[#1e2a3f]">
                <span class="kv-label">{{ $t("pages.server_monitor.os") }}</span>
                <span class="kv-value">{{ `${host.os ?? "-"} / ${host.arch ?? "-"}` }}</span>
              </div>
              <div class="kv-row">
                <span class="kv-label">{{ $t("pages.server_monitor.numCpu") }}</span>
                <span class="kv-value">{{ host.numCpu ?? "-" }}</span>
              </div>
            </div>
          </template>
          <ElEmpty v-else :description="$t('pages.server_monitor.noData')" />
        </section>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed } from "vue";
import { ElButton, ElEmpty, ElIcon, ElMessage, ElProgress, ElSkeleton, ElTag } from "element-plus";
import { Clock, Coin, CopyDocument, Lightning, Monitor, Refresh } from "@element-plus/icons-vue";
import { useServerMonitorInfo } from "@/api/composables";
import type { server_monitorservicev1_ServerMonitorInfo } from "@/api/generated/admin/service/v1";
import { formatDateTime } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { data, isLoading, isFetching, refetch } = useServerMonitorInfo();

const info = computed(
  () => (data.value as server_monitorservicev1_ServerMonitorInfo | undefined) ?? undefined
);
const go = computed(() => info.value?.go);
const db = computed(() => info.value?.database);
const host = computed(() => info.value?.host);

const memAlloc = computed(() => Number(go.value?.memAllocBytes ?? 0));
const memSys = computed(() => Number(go.value?.memSysBytes ?? 0));
const memPercent = computed(() =>
  memSys.value > 0 ? Math.min(100, Math.round((memAlloc.value / memSys.value) * 100)) : 0
);

const maxOpen = computed(() => Number(db.value?.maxOpenConnections ?? 0));
const openConn = computed(() => Number(db.value?.openConnections ?? 0));
const dbPercent = computed(() =>
  maxOpen.value > 0 ? Math.min(100, Math.round((openConn.value / maxOpen.value) * 100)) : 0
);

function fmtBytes(bytes?: number | string): string {
  const n = Number(bytes ?? 0);
  if (!Number.isFinite(n)) return "-";
  if (n >= 1024 ** 3) return `${(n / 1024 ** 3).toFixed(2)} GB`;
  if (n >= 1024 ** 2) return `${(n / 1024 ** 2).toFixed(2)} MB`;
  if (n >= 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${n} B`;
}

function fmtUptime(seconds?: number | string): string {
  const s = Number(seconds ?? 0);
  if (!Number.isFinite(s)) return "-";
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d}d ${h}h ${m}m`;
  if (h > 0) return `${h}h ${m}m`;
  return `${m}m ${Math.floor(s % 60)}s`;
}

async function handleCopy(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("复制失败", error);
  }
}
</script>

<style lang="scss" scoped>
.kv-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 0;
}

.kv-label {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.kv-value {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: right;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

:deep(.el-progress-bar__outer) {
  background-color: rgba(148, 163, 184, 0.16);
}
</style>
