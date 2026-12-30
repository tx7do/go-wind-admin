<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type {
  monitor_alertservicev1_MonitorAlertRule as MonitorAlertRule,
} from '#/api';

import { computed, h, onBeforeUnmount, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import {
  LucideCheck,
  LucideCopy,
  LucideFilePenLine,
  LucidePlay,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';
import { $t } from '@vben/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';

import { message, Modal, notification, Spin } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  fetchListMonitorAlertRules,
  PaginationQuery,
  useCreateMonitorAlertRule,
  useDeleteMonitorAlertRule,
  useEvaluateMonitorAlerts,
  useUpdateMonitorAlertRule,
} from '#/api';

/**
 * 监控告警规则：指标阈值 → 触发通知（联动通知域）。
 *
 * 渠道与目标显式写在规则上（不经路由表）。评估每 5 分钟自动跑一轮
 * （系统级常驻任务），「立即评估」手动触发同一内核；
 * 告警→恢复成对通知，持续越限按冷却间隔重发。
 */

const { mutateAsync: createRule } = useCreateMonitorAlertRule();
const { mutateAsync: updateRule } = useUpdateMonitorAlertRule();
const { mutateAsync: deleteRule } = useDeleteMonitorAlertRule();
const { mutateAsync: evaluateAlerts } = useEvaluateMonitorAlerts();

const metricOptions = [
  { value: 'GO_GOROUTINES', label: $t('page.monitorAlert.metricMap.GO_GOROUTINES') },
  { value: 'GO_MEM_ALLOC_MB', label: $t('page.monitorAlert.metricMap.GO_MEM_ALLOC_MB') },
  { value: 'DB_OPEN_CONNECTIONS', label: $t('page.monitorAlert.metricMap.DB_OPEN_CONNECTIONS') },
  { value: 'DB_PING_FAIL', label: $t('page.monitorAlert.metricMap.DB_PING_FAIL') },
  { value: 'REDIS_DB_SIZE', label: $t('page.monitorAlert.metricMap.REDIS_DB_SIZE') },
];

const opOptions = [
  { value: 'GE', label: $t('page.monitorAlert.opMap.GE') },
  { value: 'LE', label: $t('page.monitorAlert.opMap.LE') },
];

const channelOptions = [
  { value: 'EMAIL', label: $t('page.monitorAlert.channelMap.EMAIL') },
  { value: 'WEBHOOK', label: $t('page.monitorAlert.channelMap.WEBHOOK') },
];

function metricToName(metric?: string) {
  return metricOptions.find((o) => o.value === metric)?.label ?? '-';
}

function opToName(op?: string) {
  return opOptions.find((o) => o.value === op)?.label ?? '-';
}

function channelToName(channel?: string) {
  return channelOptions.find((o) => o.value === channel)?.label ?? '-';
}

const formOptions = {
  showCollapseButton: false,
  collapsed: false,
  submitOnEnter: true,
  wrapperClass: 'grid-cols-1 md:grid-cols-2 lg:grid-cols-3',
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.monitorAlert.name'),
      componentProps: { placeholder: $t('ui.placeholder.input'), allowClear: true },
    },
    {
      component: 'Select',
      fieldName: 'metric',
      label: $t('page.monitorAlert.metric'),
      componentProps: {
        allowClear: true,
        options: metricOptions,
        placeholder: $t('ui.placeholder.select'),
      },
    },
    {
      component: 'Select',
      fieldName: 'channel',
      label: $t('page.monitorAlert.channel'),
      componentProps: {
        allowClear: true,
        options: channelOptions,
        placeholder: $t('ui.placeholder.select'),
      },
    },
    {
      component: 'Input',
      fieldName: 'target',
      label: $t('page.monitorAlert.target'),
      componentProps: { placeholder: $t('ui.placeholder.input'), allowClear: true },
    },
    {
      component: 'Select',
      fieldName: 'lastFiring',
      label: $t('page.monitorAlert.lastFiring'),
      componentProps: {
        allowClear: true,
        options: [
          { value: true, label: $t('page.monitorAlert.firingNow') },
          { value: false, label: $t('page.monitorAlert.firingNo') },
        ],
        placeholder: $t('ui.placeholder.select'),
      },
    },
    {
      component: 'Select',
      fieldName: 'isEnabled',
      label: $t('page.monitorAlert.isEnabled'),
      componentProps: {
        allowClear: true,
        options: [
          { value: true, label: $t('page.monitorAlert.enabledOn') },
          { value: false, label: $t('page.monitorAlert.enabledOff') },
        ],
        placeholder: $t('ui.placeholder.select'),
      },
    },
  ],
};

const gridOptions: VxeGridProps<MonitorAlertRule> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: { isHover: true, keyField: 'id' },
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const values = (formValues ?? {}) as Record<string, any>;
        return fetchListMonitorAlertRules(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues: values,
          }),
        );
      },
    },
  },
  columns: [
    { title: $t('page.monitorAlert.name'), field: 'name', minWidth: 160 },
    {
      title: $t('page.monitorAlert.metric'),
      field: 'metric',
      slots: { default: 'metric' },
      width: 180,
    },
    {
      title: $t('page.monitorAlert.condition'),
      field: 'condition',
      slots: { default: 'condition' },
      width: 155,
    },
    {
      title: $t('page.monitorAlert.cooldownMinutes'),
      field: 'cooldownMinutes',
      width: 110,
      align: 'right',
      slots: { default: 'cooldownMinutes' },
    },
    {
      title: $t('page.monitorAlert.channel'),
      field: 'channel',
      slots: { default: 'channel' },
      width: 100,
    },
    {
      title: $t('page.monitorAlert.target'),
      field: 'target',
      minWidth: 230,
      slots: { default: 'target' },
    },
    {
      title: $t('page.monitorAlert.lastFiring'),
      field: 'lastFiring',
      slots: { default: 'lastFiring' },
      width: 110,
    },
    {
      title: $t('page.monitorAlert.lastAlertedAt'),
      field: 'lastAlertedAt',
      formatter: 'formatDateTime',
      width: 170,
    },
    {
      title: $t('page.monitorAlert.isEnabled'),
      field: 'isEnabled',
      slots: { default: 'isEnabled' },
      width: 90,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 160,
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

// ============ 复制目标 ============
const copiedTargetId = ref<string | undefined>();
let copiedTimer: ReturnType<typeof setTimeout> | undefined;

async function copyTarget(row: MonitorAlertRule) {
  if (!row.target) return;
  try {
    await navigator.clipboard.writeText(row.target);
    copiedTargetId.value = row.id;
    if (copiedTimer) clearTimeout(copiedTimer);
    copiedTimer = setTimeout(() => {
      copiedTargetId.value = undefined;
    }, 1500);
  } catch (error) {
    console.error('[monitor-alert] copy target failed', error);
  }
}

onBeforeUnmount(() => {
  if (copiedTimer) clearTimeout(copiedTimer);
});

// ============ 创建/编辑 ============
const editOpen = ref(false);
const editMode = ref<'create' | 'edit'>('create');
const editSaving = ref(false);
const editingId = ref<string>();

const form = reactive({
  channel: 'EMAIL',
  cooldownMinutes: 30,
  isEnabled: true,
  metric: undefined as string | undefined,
  name: '',
  op: 'GE',
  remark: '',
  target: '',
  threshold: undefined as number | undefined,
});

let formBaseline = '';

function captureBaseline() {
  formBaseline = JSON.stringify(form);
}

function requestCloseEdit() {
  if (editSaving.value) return;
  if (!formBaseline || JSON.stringify(form) === formBaseline) {
    formBaseline = '';
    editOpen.value = false;
    return;
  }
  Modal.confirm({
    title: $t('ui.drawer.unsavedMessage'),
    okText: $t('ui.drawer.discardButton'),
    cancelText: $t('common.cancel'),
    onOk: () => {
      formBaseline = '';
      editOpen.value = false;
    },
  });
}

function resetForm() {
  form.name = '';
  form.metric = undefined;
  form.op = 'GE';
  form.threshold = undefined;
  form.cooldownMinutes = 30;
  form.channel = 'EMAIL';
  form.target = '';
  form.isEnabled = true;
  form.remark = '';
}

function openCreate() {
  editMode.value = 'create';
  editingId.value = undefined;
  resetForm();
  captureBaseline();
  editOpen.value = true;
}

function openEdit(row: MonitorAlertRule) {
  editMode.value = 'edit';
  editingId.value = row.id;
  form.name = row.name || '';
  form.metric = row.metric;
  form.op = row.op || 'GE';
  form.threshold = row.threshold;
  form.cooldownMinutes = row.cooldownMinutes ?? 30;
  form.channel = row.channel || 'EMAIL';
  form.target = row.target || '';
  form.isEnabled = !!row.isEnabled;
  form.remark = row.remark || '';
  captureBaseline();
  editOpen.value = true;
}

function handleMetricChange(value: any) {
  // 切到布尔指标时清掉无意义的比较条件，避免把残留值提交给服务端
  if (value === 'DB_PING_FAIL') {
    form.op = 'GE';
    form.threshold = undefined;
  }
}

async function handleSave() {
  if (!form.name) {
    message.error($t('page.monitorAlert.requiredName'));
    return;
  }
  if (!form.metric) {
    message.error($t('page.monitorAlert.requiredMetric'));
    return;
  }
  const isPingFail = form.metric === 'DB_PING_FAIL';
  if (!isPingFail && !form.op) {
    message.error($t('page.monitorAlert.requiredOp'));
    return;
  }
  if (!isPingFail && (form.threshold === undefined || form.threshold === null)) {
    message.error($t('page.monitorAlert.requiredThreshold'));
    return;
  }
  if (!form.target) {
    message.error($t('page.monitorAlert.requiredTarget'));
    return;
  }

  editSaving.value = true;
  try {
    // CRUD 的请求体必须包 data；DB_PING_FAIL 是布尔指标，op/threshold 不给（服务端忽略）。
    // form 侧 metric/op 是宽 string，经断言收窄到 proto 枚举字面量
    const data = {
      channel: form.channel,
      cooldownMinutes: form.cooldownMinutes,
      isEnabled: form.isEnabled,
      metric: form.metric,
      name: form.name,
      op: isPingFail ? undefined : form.op,
      remark: form.remark,
      target: form.target,
      threshold: isPingFail ? undefined : form.threshold,
    };
    const ruleData = data as MonitorAlertRule;
    if (editMode.value === 'create') {
      await createRule({ data: ruleData });
      message.success($t('page.monitorAlert.createSuccess'));
    } else if (editingId.value) {
      await updateRule({
        data: ruleData,
        id: editingId.value,
        updateMask: 'name,metric,op,threshold,cooldownMinutes,channel,target,isEnabled,remark',
      });
      message.success($t('page.monitorAlert.updateSuccess'));
    }
    formBaseline = '';
    editOpen.value = false;
    await gridApi.reload();
  } catch (error: any) {
    console.error('[monitor-alert] save failed', error);
    message.error(error?.message || $t('page.monitorAlert.saveFailed'));
  } finally {
    editSaving.value = false;
  }
}

// ============ 删除 ============
async function handleDelete(row: MonitorAlertRule) {
  try {
    await deleteRule({ id: row.id });
    notification.success({ message: $t('page.monitorAlert.deleteSuccess') });
    await gridApi.reload();
  } catch (error: any) {
    console.error('[monitor-alert] delete failed', error);
    notification.error({
      message: error?.message || $t('page.monitorAlert.deleteFailed'),
    });
  }
}

// ============ 立即评估 ============
const evaluateOpen = ref(false);
const evaluateSaving = ref(false);
const evaluateOutcomes = ref<any[]>([]);

const REASON_MAP: Record<string, string> = {
  'cooldown elapsed, re-alerted': $t('page.monitorAlert.reasonCooldownElapsed'),
  'first firing': $t('page.monitorAlert.reasonFirstFiring'),
  'in cooldown': $t('page.monitorAlert.reasonInCooldown'),
  'no state change': $t('page.monitorAlert.reasonNoStateChange'),
  recovered: $t('page.monitorAlert.reasonRecovered'),
};

function translateReason(reason?: string) {
  if (!reason) return '';
  return REASON_MAP[reason.trim().toLowerCase()] || reason;
}

const sortedEvaluateOutcomes = computed(() =>
  [...evaluateOutcomes.value].sort(
    (a, b) => Number(Boolean(b.firing)) - Number(Boolean(a.firing)),
  ),
);

const evaluateFiringCount = computed(
  () => sortedEvaluateOutcomes.value.filter((o) => o.firing).length,
);

const evaluateNormalCount = computed(
  () => sortedEvaluateOutcomes.value.length - evaluateFiringCount.value,
);

function openEvaluate() {
  evaluateOutcomes.value = [];
  evaluateOpen.value = true;
  handleEvaluate();
}

async function handleEvaluate() {
  evaluateSaving.value = true;
  try {
    // body:"*" 自定义路由，请求体扁平：包一层 { data } 会被 protojson 当未知字段丢掉
    const resp = await evaluateAlerts({});
    evaluateOutcomes.value = (resp.outcomes ?? []) as any[];
  } catch (error: any) {
    console.error('[monitor-alert] evaluate failed', error);
    message.error(error?.message || $t('page.monitorAlert.evaluateFailed'));
  } finally {
    evaluateSaving.value = false;
  }
}

/* 操作列描述符：编辑/删除两钮全行内，删除 Popconfirm 确认 */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: openEdit,
    },
    {
      key: 'delete',
      label: $t('page.monitorAlert.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: { title: $t('page.monitorAlert.deleteConfirm') },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.system.monitorAlerts')">
      <template #toolbar-tools>
        <a-button
          class="mr-2 whitespace-nowrap"
          :loading="evaluateSaving"
          @click="openEvaluate"
        >
          <template #icon>
            <LucidePlay />
          </template>
          {{ $t('page.monitorAlert.evaluateNow') }}
        </a-button>
        <a-button type="primary" class="whitespace-nowrap" @click="openCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </a-button>
      </template>
      <template #metric="{ row }">
        <a-tag v-if="row.metric" color="geekblue">
          {{ metricToName(row.metric) }}
        </a-tag>
        <template v-else>-</template>
      </template>
      <template #condition="{ row }">
        <span
          v-if="row.metric === 'DB_PING_FAIL'"
          class="text-xs text-slate-500 dark:text-slate-300"
        >
          {{ $t('page.monitorAlert.pingFailCondition') }}
        </span>
        <span v-else class="font-mono text-xs tabular-nums">
          {{ opToName(row.op) }} {{ row.threshold ?? '-' }}
        </span>
      </template>
      <template #cooldownMinutes="{ row }">
        <span class="font-mono text-xs tabular-nums">
          {{ `${row.cooldownMinutes ?? 30} min` }}
        </span>
      </template>
      <template #channel="{ row }">
        <a-tag
          v-if="row.channel"
          :color="row.channel === 'WEBHOOK' ? 'cyan' : 'blue'"
        >
          {{ channelToName(row.channel) }}
        </a-tag>
        <template v-else>-</template>
      </template>
      <template #target="{ row }">
        <div v-if="row.target" class="inline-flex max-w-full min-w-0 items-center gap-1.5">
          <span
            class="min-w-0 truncate font-mono text-xs"
            :title="row.target"
          >
            {{ row.target }}
          </span>
          <button
            type="button"
            class="inline-flex shrink-0 cursor-pointer items-center justify-center rounded border-0 bg-transparent p-0.5 text-slate-400 transition-colors hover:bg-slate-200/70 hover:text-slate-700 dark:hover:bg-slate-700/60 dark:hover:text-slate-200"
            :aria-label="row.target"
            @click.stop="copyTarget(row)"
          >
            <LucideCheck
              v-if="copiedTargetId === row.id"
              class="size-3.5 text-emerald-500"
            />
            <LucideCopy v-else class="size-3.5" />
          </button>
        </div>
        <template v-else>-</template>
      </template>
      <template #lastFiring="{ row }">
        <a-tag
          v-if="row.lastFiring"
          color="error"
          class="inline-flex items-center gap-1.5"
        >
          <span
            class="inline-block size-1.5 animate-pulse rounded-full bg-red-500"
          />
          {{ $t('page.monitorAlert.firingNow') }}
        </a-tag>
        <a-tag v-else color="success">
          {{ $t('page.monitorAlert.firingNo') }}
        </a-tag>
      </template>
      <template #isEnabled="{ row }">
        <a-tag :color="row.isEnabled ? 'success' : 'default'">
          {{
            row.isEnabled
              ? $t('page.monitorAlert.enabledOn')
              : $t('page.monitorAlert.enabledOff')
          }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>

    <!-- 创建/编辑 -->
    <a-drawer
      :open="editOpen"
      :title="
        editMode === 'create'
          ? $t('page.monitorAlert.create')
          : $t('page.monitorAlert.edit')
      "
      destroy-on-close
      :width="720"
      @close="requestCloseEdit"
    >
      <a-form layout="vertical">
        <div class="space-y-4">
          <!-- 规则定义 -->
          <div
            class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
          >
            <a-form-item :label="$t('page.monitorAlert.name')" required>
              <a-input
                v-model:value="form.name"
                allow-clear
                :maxlength="100"
                :placeholder="$t('ui.placeholder.input')"
              />
            </a-form-item>
            <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
              <a-form-item :label="$t('page.monitorAlert.metric')" required>
                <a-select
                  v-model:value="form.metric"
                  :options="metricOptions"
                  :placeholder="$t('ui.placeholder.select')"
                  @change="handleMetricChange"
                />
              </a-form-item>
              <a-form-item :label="$t('page.monitorAlert.isEnabled')">
                <a-switch v-model:checked="form.isEnabled" />
              </a-form-item>
              <template v-if="form.metric !== 'DB_PING_FAIL'">
                <a-form-item
                  :label="$t('page.monitorAlert.op')"
                  required
                  class="md:!mb-0"
                >
                  <a-select v-model:value="form.op" :options="opOptions" />
                </a-form-item>
                <a-form-item
                  :label="$t('page.monitorAlert.threshold')"
                  required
                  class="!mb-0"
                >
                  <a-input-number
                    v-model:value="form.threshold"
                    :precision="2"
                    :step="1"
                    style="width: 100%"
                  />
                </a-form-item>
              </template>
            </div>
          </div>

          <!-- 通知配置 -->
          <div
            class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
          >
            <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
              <a-form-item :label="$t('page.monitorAlert.channel')" required>
                <a-select
                  v-model:value="form.channel"
                  :options="channelOptions"
                />
              </a-form-item>
              <a-form-item
                :help="$t('page.monitorAlert.cooldownHint')"
                :label="$t('page.monitorAlert.cooldownMinutes')"
              >
                <a-input-number
                  v-model:value="form.cooldownMinutes"
                  :max="1440"
                  :min="1"
                  :precision="0"
                  style="width: 100%"
                  suffix="min"
                />
              </a-form-item>
            </div>
            <a-form-item
              :help="$t('page.monitorAlert.targetHint')"
              :label="$t('page.monitorAlert.target')"
              required
              class="!mb-0"
            >
              <a-input
                v-model:value="form.target"
                allow-clear
                class="font-mono"
                :maxlength="500"
                :placeholder="$t('ui.placeholder.input')"
              />
            </a-form-item>
          </div>

          <!-- 备注 -->
          <div
            class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
          >
            <a-form-item :label="$t('page.monitorAlert.remark')" class="!mb-0">
              <a-textarea v-model:value="form.remark" allow-clear :rows="2" />
            </a-form-item>
          </div>
        </div>
      </a-form>
      <template #footer>
        <a-space style="display: flex; justify-content: flex-end">
          <a-button @click="requestCloseEdit">
            {{ $t('ui.button.cancel') }}
          </a-button>
          <a-button type="primary" :loading="editSaving" @click="handleSave">
            {{ $t('ui.button.ok') }}
          </a-button>
        </a-space>
      </template>
    </a-drawer>

    <!-- 立即评估 -->
    <a-modal
      v-model:open="evaluateOpen"
      :title="$t('page.monitorAlert.evaluateResultTitle')"
      :footer="null"
      width="580px"
      destroy-on-close
    >
      <Spin :spinning="evaluateSaving">
        <div
          v-if="!evaluateSaving && sortedEvaluateOutcomes.length === 0"
          class="py-6 text-center text-sm text-slate-500"
        >
          {{ $t('page.monitorAlert.evaluateEmpty') }}
        </div>
        <div v-else class="mt-2">
          <div class="mb-3 flex items-center gap-2 text-xs">
            <span
              class="rounded bg-slate-500/10 px-2 py-0.5 text-slate-600 dark:text-slate-300"
            >
              {{ $t('page.monitorAlert.totalOutcomes', { count: sortedEvaluateOutcomes.length }) }}
            </span>
            <span
              class="rounded px-2 py-0.5"
              :class="
                evaluateFiringCount > 0
                  ? 'bg-red-500/15 text-red-500'
                  : 'bg-slate-500/10 text-slate-500'
              "
            >
              {{ $t('page.monitorAlert.firingNow') }} {{ evaluateFiringCount }}
            </span>
            <span
              class="rounded bg-emerald-500/15 px-2 py-0.5 text-emerald-600 dark:text-emerald-400"
            >
              {{ $t('page.monitorAlert.firingNo') }} {{ evaluateNormalCount }}
            </span>
          </div>
          <div class="max-h-[460px] space-y-2 overflow-auto pr-1">
            <div
              v-for="(o, idx) in sortedEvaluateOutcomes"
              :key="`${o.ruleId ?? o.name ?? idx}-${idx}`"
              class="flex items-center justify-between gap-3 rounded-md border px-3 py-2 text-xs"
              :class="
                o.firing
                  ? 'border-red-500/35 bg-red-500/5'
                  : 'border-slate-200 dark:border-[#263349] dark:bg-[#161f30]'
              "
            >
              <div class="min-w-0">
                <div class="truncate font-medium">{{ o.name }}</div>
                <div
                  v-if="o.notified || translateReason(o.reason)"
                  class="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400"
                >
                  {{
                    o.notified
                      ? $t('page.monitorAlert.evaluateNotified')
                      : translateReason(o.reason)
                  }}
                </div>
              </div>
              <div class="flex shrink-0 items-center gap-2">
                <span class="font-mono tabular-nums">
                  {{
                    o.currentValue != null
                      ? Number(o.currentValue).toFixed(2)
                      : '-'
                  }}
                </span>
                <a-tag :color="o.firing ? 'error' : 'success'" class="!m-0">
                  {{
                    o.firing
                      ? $t('page.monitorAlert.firingNow')
                      : $t('page.monitorAlert.firingNo')
                  }}
                </a-tag>
              </div>
            </div>
          </div>
        </div>
      </Spin>
    </a-modal>
  </Page>
</template>
