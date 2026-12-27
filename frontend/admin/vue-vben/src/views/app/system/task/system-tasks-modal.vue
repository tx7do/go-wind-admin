<script lang="ts" setup>
import { computed, h, ref, watch } from 'vue';

import {
  createIconifyIcon,
  LucideRefreshCw,
} from '@vben/icons';
import { $t } from '@vben/locales';

import {
  Button,
  message,
  Modal,
  Skeleton,
  Table,
  Tag,
} from 'ant-design-vue';

import { useInspectSystemTasks } from '#/api';

import { describeCronSpec } from './task-format';

const LucideCircleCheck = createIconifyIcon('lucide:circle-check');

/**
 * 系统级常驻任务弹窗（方案 C'：只读 asynq Inspector，零新表）。
 * 数据来自 asynq 本身：调度计划（cron + 上次/下次入队，上次为空 =
 * 本次运行会话内从未触发）+ 各任务类型的队列状态与最近失败明细。
 */

const props = defineProps<{ open: boolean }>();
const emit = defineEmits<{ 'update:open': [value: boolean] }>();

const { mutateAsync: inspect, data: inspectData, isPending } =
  useInspectSystemTasks();

const errorMessage = ref<null | string>(null);

const visible = computed({
  get: () => props.open,
  set: (value: boolean) => emit('update:open', value),
});

// 打开即拉取一次
watch(
  () => props.open,
  (open) => {
    if (open && !inspectData.value) {
      handleInspect();
    }
  },
);

const scheduleColumns = ([
  {
    title: $t('page.task.sysTaskType'),
    dataIndex: 'taskType',
    key: 'taskType',
  },
  {
    title: $t('page.task.sysTaskCron'),
    dataIndex: 'cronSpec',
    key: 'cronSpec',
    width: 190,
  },
  {
    title: $t('page.task.sysTaskNext'),
    dataIndex: 'nextEnqueueAt',
    key: 'nextEnqueueAt',
    width: 165,
  },
  {
    title: $t('page.task.sysTaskPrev'),
    dataIndex: 'prevEnqueueAt',
    key: 'prevEnqueueAt',
    width: 165,
  },
]) as any[];

const summaryColumns = ([
  {
    title: $t('page.task.sysTaskType'),
    dataIndex: 'taskType',
    key: 'taskType',
  },
  {
    title: $t('page.task.sysTaskActive'),
    dataIndex: 'active',
    key: 'active',
    width: 80,
    align: 'center',
  },
  {
    title: $t('page.task.sysTaskPending'),
    dataIndex: 'pending',
    key: 'pending',
    width: 80,
    align: 'center',
  },
  {
    title: $t('page.task.sysTaskRetry'),
    dataIndex: 'retry',
    key: 'retry',
    width: 80,
    align: 'center',
  },
  {
    title: $t('page.task.sysTaskArchived'),
    dataIndex: 'archived',
    key: 'archived',
    width: 80,
    align: 'center',
  },
]) as any[];

const failureColumns = ([
  {
    title: $t('page.task.sysTaskType'),
    dataIndex: 'taskType',
    key: 'taskType',
    width: 170,
  },
  {
    title: $t('page.task.sysTaskState'),
    dataIndex: 'state',
    key: 'state',
    width: 90,
  },
  {
    title: $t('page.task.sysTaskLastError'),
    dataIndex: 'lastError',
    ellipsis: true,
  },
  {
    title: $t('page.task.sysTaskFailedAt'),
    dataIndex: 'lastFailedAt',
    key: 'lastFailedAt',
    width: 165,
  },
  {
    title: $t('page.task.sysTaskRetried'),
    key: 'retried',
    width: 85,
    align: 'center',
  },
]) as any[];

const schedules = computed(() => (inspectData.value?.schedules ?? []) as any[]);
const summaries = computed(() => (inspectData.value?.summaries ?? []) as any[]);
const failures = computed(() =>
  summaries.value.flatMap((s) => s.recentFailures ?? []),
);

function failureRowKey(record: any) {
  return `${record.taskType}-${record.state}-${record.lastFailedAt ?? ''}-${record.retried ?? 0}`;
}

async function handleInspect() {
  errorMessage.value = null;
  try {
    await inspect({});
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error('[task-monitor] inspect failed', error);
    const msg = error?.message || $t('page.task.sysTaskLoadFailed');
    errorMessage.value = msg;
    message.error(msg);
  }
}

function formatTs(value: any) {
  return value ? String(value).replace('T', ' ').slice(0, 19) : '-';
}
</script>

<template>
  <Modal
    :open="visible"
    width="880px"
    destroy-on-close
    @update:open="visible = $event"
    @cancel="visible = false"
  >
    <template #title>
      <div class="flex items-center gap-3 pr-8">
        <span class="text-[15px] font-semibold">
          {{ $t('page.task.sysTasksTitle') }}
        </span>
        <span
          v-if="inspectData?.queue"
          class="rounded bg-blue-500/10 px-2 py-0.5 font-mono text-xs font-normal text-blue-500 dark:text-blue-400"
        >
          {{ inspectData.queue }}
        </span>
      </div>
    </template>

    <div v-if="isPending && !inspectData" class="py-4">
      <Skeleton active :paragraph="{ rows: 6 }" />
    </div>

    <div
      v-if="errorMessage"
      class="rounded-lg border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-500"
      :class="{ 'mb-4': !!inspectData }"
    >
      {{ errorMessage }}
    </div>

    <div v-if="inspectData" class="space-y-4">
      <!-- 调度计划 -->
      <section
        class="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-2.5 flex items-center gap-2">
          <span class="text-sm font-medium">
            {{ $t('page.task.sysTaskSchedules') }}
          </span>
          <span
            class="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-300"
          >
            {{ schedules.length }}
          </span>
        </div>
        <Table
          :columns="scheduleColumns"
          :data-source="schedules"
          :pagination="false"
          row-key="taskType"
          size="small"
          bordered
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'taskType'">
              <Tag color="geekblue" class="!m-0 font-mono text-xs">
                {{ record.taskType }}
              </Tag>
            </template>
            <template v-else-if="column.key === 'cronSpec'">
              <div
                v-if="record.cronSpec"
                class="flex flex-col items-start gap-0.5 leading-tight"
              >
                <span class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs">
                  {{ record.cronSpec }}
                </span>
                <span
                  v-if="describeCronSpec(record.cronSpec)"
                  class="text-[11px] text-slate-500 dark:text-slate-400"
                >
                  {{ describeCronSpec(record.cronSpec) }}
                </span>
              </div>
              <span v-else>-</span>
            </template>
            <template v-else-if="column.key === 'nextEnqueueAt'">
              <span
                v-if="record.nextEnqueueAt"
                class="font-mono text-xs tabular-nums"
              >
                {{ formatTs(record.nextEnqueueAt) }}
              </span>
              <span v-else>-</span>
            </template>
            <template v-else-if="column.key === 'prevEnqueueAt'">
              <span
                v-if="record.prevEnqueueAt"
                class="font-mono text-xs tabular-nums"
              >
                {{ formatTs(record.prevEnqueueAt) }}
              </span>
              <span v-else class="text-xs text-slate-400 dark:text-slate-500">
                {{ $t('page.task.sysTaskNeverRun') }}
              </span>
            </template>
          </template>
        </Table>
      </section>

      <!-- 运行状态 -->
      <section
        class="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-2.5 flex items-center gap-2">
          <span class="text-sm font-medium">
            {{ $t('page.task.sysTaskStates') }}
          </span>
          <span
            class="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-300"
          >
            {{ summaries.length }}
          </span>
        </div>
        <Table
          :columns="summaryColumns"
          :data-source="summaries"
          :pagination="false"
          row-key="taskType"
          size="small"
          bordered
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'taskType'">
              <Tag color="geekblue" class="!m-0 font-mono text-xs">
                {{ record.taskType }}
              </Tag>
            </template>
            <template v-else-if="column.key === 'active'">
              <span class="font-mono tabular-nums">{{ record.active ?? 0 }}</span>
            </template>
            <template v-else-if="column.key === 'pending'">
              <span class="font-mono tabular-nums">{{ record.pending ?? 0 }}</span>
            </template>
            <template v-else-if="column.key === 'retry'">
              <Tag
                v-if="record.retry > 0"
                color="warning"
                class="!m-0 min-w-[28px] text-center font-mono tabular-nums"
              >
                {{ record.retry }}
              </Tag>
              <span v-else class="font-mono tabular-nums text-slate-400">
                {{ record.retry ?? 0 }}
              </span>
            </template>
            <template v-else-if="column.key === 'archived'">
              <Tag
                v-if="record.archived > 0"
                color="error"
                class="!m-0 min-w-[28px] text-center font-mono tabular-nums"
              >
                {{ record.archived }}
              </Tag>
              <span v-else class="font-mono tabular-nums text-slate-400">
                {{ record.archived ?? 0 }}
              </span>
            </template>
          </template>
        </Table>
      </section>

      <!-- 最近失败 -->
      <section
        class="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-2.5 flex items-center gap-2">
          <span class="text-sm font-medium">
            {{ $t('page.task.sysTaskFailures') }}
          </span>
          <span
            class="rounded-full px-2 py-0.5 font-mono text-[11px]"
            :class="
              failures.length > 0
                ? 'bg-red-500/15 text-red-500'
                : 'bg-emerald-500/15 text-emerald-500'
            "
          >
            {{ failures.length }}
          </span>
        </div>
        <div
          v-if="failures.length === 0"
          class="flex items-center gap-2 rounded-md border border-emerald-500/20 bg-emerald-500/5 px-3 py-2.5 text-xs text-emerald-600 dark:text-emerald-400"
        >
          <LucideCircleCheck class="size-3.5 shrink-0" />
          <span>{{ $t('page.task.sysTaskNoFailures') }}</span>
        </div>
        <Table
          v-else
          :columns="failureColumns"
          :data-source="failures"
          :pagination="false"
          :row-key="failureRowKey"
          size="small"
          bordered
        >
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'taskType'">
              <span class="font-mono text-xs">{{ record.taskType || '-' }}</span>
            </template>
            <template v-else-if="column.key === 'state'">
              <Tag
                :color="record.state === 'archived' ? 'error' : 'warning'"
                class="!m-0 font-mono text-xs"
              >
                {{ record.state }}
              </Tag>
            </template>
            <template v-else-if="column.key === 'lastFailedAt'">
              <span
                v-if="record.lastFailedAt"
                class="font-mono text-xs tabular-nums"
              >
                {{ formatTs(record.lastFailedAt) }}
              </span>
              <span v-else>-</span>
            </template>
            <template v-else-if="column.key === 'retried'">
              <span class="font-mono text-xs tabular-nums">
                {{ record.retried ?? 0 }}/{{ record.maxRetry ?? 0 }}
              </span>
            </template>
          </template>
        </Table>
      </section>
    </div>

    <template #footer>
      <div class="flex items-center justify-between gap-4">
        <span class="text-left text-xs text-slate-500 dark:text-slate-400">
          {{
            inspectData
              ? $t('page.task.sysTaskQueueHint', {
                  queue: inspectData.queue ?? '',
                })
              : ''
          }}
        </span>
        <div class="flex shrink-0 items-center gap-2">
          <Button
            :icon="h(LucideRefreshCw, { class: 'size-3.5' })"
            :loading="isPending"
            @click="handleInspect"
          >
            {{ $t('ui.button.refresh') }}
          </Button>
          <Button type="primary" @click="visible = false">
            {{ $t('ui.button.close') }}
          </Button>
        </div>
      </div>
    </template>
  </Modal>
</template>
