<template>
  <ElDialog
    v-model="visible"
    width="880px"
    align-center
    :close-on-click-modal="false"
    @open="loadOnce"
  >
    <template #header>
      <div class="flex items-center gap-3 pr-8">
        <span class="text-[15px] font-semibold">{{ t("pages.task.sysTasksTitle") }}</span>
        <span
          v-if="data?.queue"
          class="rounded bg-blue-500/10 px-2 py-0.5 font-mono text-xs font-normal text-blue-500 dark:text-blue-400"
        >
          {{ data.queue }}
        </span>
      </div>
    </template>

    <div v-if="loading" class="py-4">
      <ElSkeleton :rows="6" animated />
    </div>
    <div
      v-else-if="loadError"
      class="rounded-lg border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-500"
    >
      {{ loadError }}
    </div>
    <div v-else-if="data" class="space-y-4">
      <!-- 调度计划 -->
      <section
        class="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-2.5 flex items-center gap-2">
          <span class="text-sm font-medium">{{ t("pages.task.sysTaskSchedules") }}</span>
          <span
            class="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-300"
          >
            {{ schedules.length }}
          </span>
        </div>
        <ElTable :data="schedules" size="small" border row-key="taskType">
          <ElTableColumn
            prop="taskType"
            :label="t('pages.task.sysTaskType')"
            min-width="180"
          >
            <template #default="{ row }">
              <ElTag size="small" class="!m-0 font-mono text-xs">{{ row.taskType }}</ElTag>
            </template>
          </ElTableColumn>
          <ElTableColumn
            prop="cronSpec"
            :label="t('pages.task.sysTaskCron')"
            width="190"
          >
            <template #default="{ row }">
              <span v-if="!row.cronSpec">-</span>
              <div v-else class="flex flex-col items-start gap-0.5 leading-tight">
                <span class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs">
                  {{ row.cronSpec }}
                </span>
                <span
                  v-if="describeCronSpec(row.cronSpec)"
                  class="text-[11px] text-slate-500 dark:text-slate-400"
                >
                  {{ describeCronSpec(row.cronSpec) }}
                </span>
              </div>
            </template>
          </ElTableColumn>
          <ElTableColumn
            prop="nextEnqueueAt"
            :label="t('pages.task.sysTaskNext')"
            width="165"
          >
            <template #default="{ row }">
              <span v-if="row.nextEnqueueAt" class="font-mono text-xs tabular-nums">
                {{ formatDateTime(row.nextEnqueueAt) }}
              </span>
              <span v-else>-</span>
            </template>
          </ElTableColumn>
          <ElTableColumn
            prop="prevEnqueueAt"
            :label="t('pages.task.sysTaskPrev')"
            width="165"
          >
            <template #default="{ row }">
              <span v-if="row.prevEnqueueAt" class="font-mono text-xs tabular-nums">
                {{ formatDateTime(row.prevEnqueueAt) }}
              </span>
              <span v-else class="text-xs text-slate-400">
                {{ t("pages.task.sysTaskNeverRun") }}
              </span>
            </template>
          </ElTableColumn>
        </ElTable>
      </section>

      <!-- 运行状态 -->
      <section
        class="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-2.5 flex items-center gap-2">
          <span class="text-sm font-medium">{{ t("pages.task.sysTaskStates") }}</span>
          <span
            class="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-300"
          >
            {{ summaries.length }}
          </span>
        </div>
        <ElTable :data="summaries" size="small" border row-key="taskType">
          <ElTableColumn
            prop="taskType"
            :label="t('pages.task.sysTaskType')"
            min-width="180"
          >
            <template #default="{ row }">
              <ElTag size="small" class="!m-0 font-mono text-xs">{{ row.taskType }}</ElTag>
            </template>
          </ElTableColumn>
          <ElTableColumn
            prop="active"
            :label="t('pages.task.sysTaskActive')"
            width="80"
            align="center"
          >
            <template #default="{ row }">
              <span class="font-mono tabular-nums">{{ row.active ?? 0 }}</span>
            </template>
          </ElTableColumn>
          <ElTableColumn
            prop="pending"
            :label="t('pages.task.sysTaskPending')"
            width="80"
            align="center"
          >
            <template #default="{ row }">
              <span class="font-mono tabular-nums">{{ row.pending ?? 0 }}</span>
            </template>
          </ElTableColumn>
          <ElTableColumn
            prop="retry"
            :label="t('pages.task.sysTaskRetry')"
            width="80"
            align="center"
          >
            <template #default="{ row }">
              <ElTag
                v-if="row.retry > 0"
                size="small"
                type="warning"
                class="!m-0 min-w-[28px] text-center font-mono tabular-nums"
              >
                {{ row.retry }}
              </ElTag>
              <span v-else class="font-mono tabular-nums text-slate-400">
                {{ row.retry ?? 0 }}
              </span>
            </template>
          </ElTableColumn>
          <ElTableColumn
            prop="archived"
            :label="t('pages.task.sysTaskArchived')"
            width="80"
            align="center"
          >
            <template #default="{ row }">
              <ElTag
                v-if="row.archived > 0"
                size="small"
                type="danger"
                class="!m-0 min-w-[28px] text-center font-mono tabular-nums"
              >
                {{ row.archived }}
              </ElTag>
              <span v-else class="font-mono tabular-nums text-slate-400">
                {{ row.archived ?? 0 }}
              </span>
            </template>
          </ElTableColumn>
        </ElTable>
      </section>

      <!-- 最近失败 -->
      <section
        class="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-2.5 flex items-center gap-2">
          <span class="text-sm font-medium">{{ t("pages.task.sysTaskFailures") }}</span>
          <span
            :class="[
              'rounded-full px-2 py-0.5 font-mono text-[11px]',
              failures.length > 0
                ? 'bg-red-500/15 text-red-500'
                : 'bg-emerald-500/15 text-emerald-500',
            ]"
          >
            {{ failures.length }}
          </span>
        </div>
        <div
          v-if="failures.length === 0"
          class="flex items-center gap-2 rounded-md border border-emerald-500/20 bg-emerald-500/5 px-3 py-2.5 text-xs text-emerald-600 dark:text-emerald-400"
        >
          <ElIcon><CircleCheck /></ElIcon>
          <span>{{ t("pages.task.sysTaskNoFailures") }}</span>
        </div>
        <ElTable v-else :data="failures" size="small" border :row-key="failureRowKey">
          <ElTableColumn
            prop="taskType"
            :label="t('pages.task.sysTaskType')"
            width="170"
          >
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ row.taskType || "-" }}</span>
            </template>
          </ElTableColumn>
          <ElTableColumn
            prop="state"
            :label="t('pages.task.sysTaskState')"
            width="90"
          >
            <template #default="{ row }">
              <ElTag
                size="small"
                :type="row.state === 'archived' ? 'danger' : 'warning'"
                class="!m-0 font-mono text-xs"
              >
                {{ row.state }}
              </ElTag>
            </template>
          </ElTableColumn>
          <ElTableColumn
            prop="lastError"
            :label="t('pages.task.sysTaskLastError')"
            min-width="220"
            show-overflow-tooltip
          />
          <ElTableColumn
            prop="lastFailedAt"
            :label="t('pages.task.sysTaskFailedAt')"
            width="165"
          >
            <template #default="{ row }">
              <span v-if="row.lastFailedAt" class="font-mono text-xs tabular-nums">
                {{ formatDateTime(row.lastFailedAt) }}
              </span>
              <span v-else>-</span>
            </template>
          </ElTableColumn>
          <ElTableColumn :label="t('pages.task.sysTaskRetried')" width="85" align="center">
            <template #default="{ row }">
              <span class="font-mono text-xs tabular-nums">
                {{ row.retried ?? 0 }}/{{ row.maxRetry ?? 0 }}
              </span>
            </template>
          </ElTableColumn>
        </ElTable>
      </section>
    </div>

    <template #footer>
      <div class="flex items-center justify-between">
        <span class="text-xs text-slate-500 dark:text-slate-400">
          {{ data ? t("pages.task.sysTaskQueueHint", { queue: data.queue ?? "" }) : "" }}
        </span>
        <div class="flex items-center gap-2">
          <ElButton :icon="Refresh" :loading="loading" @click="loadOnce">
            {{ $t("common.button.refresh") }}
          </ElButton>
          <ElButton type="primary" @click="visible = false">
            {{ $t("common.button.close") }}
          </ElButton>
        </div>
      </div>
    </template>
  </ElDialog>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import {
  ElButton,
  ElDialog,
  ElIcon,
  ElMessage,
  ElSkeleton,
  ElTable,
  ElTableColumn,
  ElTag,
} from "element-plus";
import { CircleCheck, Refresh } from "@element-plus/icons-vue";

import { fetchInspectSystemTasks } from "@/api/composables";
import { formatDateTime } from "@/utils";
import { useI18n } from "@go-wind/admin-element";
import { describeCronSpec } from "./task-format";

/**
 * 系统级常驻任务弹窗（方案 C'：只读 asynq Inspector，零新表）。
 * 数据来自 asynq 本身：调度计划（cron + 上次/下次入队，上次为空 =
 * 本次运行会话内从未触发）+ 各任务类型的队列状态与最近失败明细。
 */

const { t } = useI18n();

const visible = ref(false);
const loading = ref(false);
const loadError = ref("");
const data = ref<Record<string, any> | null>(null);

const schedules = computed<Record<string, any>[]>(() => data.value?.schedules ?? []);
const summaries = computed<Record<string, any>[]>(() => data.value?.summaries ?? []);
const failures = computed<Record<string, any>[]>(() =>
  summaries.value.flatMap((s) => s.recentFailures ?? [])
);

function failureRowKey(row: Record<string, any>) {
  return `${row.taskType}-${row.state}-${row.lastFailedAt ?? ""}-${row.retried ?? 0}`;
}

async function loadOnce() {
  loading.value = true;
  loadError.value = "";
  try {
    data.value = (await fetchInspectSystemTasks()) as any;
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error("inspect system tasks failed", error);
    loadError.value = error?.message || t("pages.task.sysTaskLoadFailed");
    ElMessage.error(error?.message || t("pages.task.sysTaskLoadFailed"));
  } finally {
    loading.value = false;
  }
}

function open() {
  visible.value = true;
}

defineExpose({ open });
</script>
