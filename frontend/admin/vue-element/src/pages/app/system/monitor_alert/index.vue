<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @operate="handleOperate"
    >
      <!-- 指标 -->
      <template #metric="scope: any">
        <ElTag v-if="scope.row.metric" size="small" round effect="plain">
          {{ t(`pages.monitor_alert.metricMap.${scope.row.metric}`) }}
        </ElTag>
        <span v-else>-</span>
      </template>

      <!-- 触发条件：布尔指标单独说人话 -->
      <template #condition="scope: any">
        <span
          v-if="scope.row.metric === 'DB_PING_FAIL'"
          class="text-xs text-slate-500 dark:text-slate-300"
        >
          {{ t("pages.monitor_alert.pingFailCondition") }}
        </span>
        <span v-else class="font-mono text-xs tabular-nums">
          {{ t(`pages.monitor_alert.opMap.${scope.row.op}`) }} {{ scope.row.threshold ?? "-" }}
        </span>
      </template>

      <!-- 重发冷却 -->
      <template #cooldownMinutes="scope: any">
        <span class="font-mono text-xs tabular-nums">{{ `${scope.row.cooldownMinutes ?? 30} min` }}</span>
      </template>

      <!-- 当前状态：来自最近一轮自动评估（每 5 分钟） -->
      <template #lastFiring="scope: any">
        <ElTag v-if="scope.row.lastFiring" size="small" round type="danger">
          <span class="inline-flex items-center gap-1.5">
            <span class="inline-block size-1.5 animate-pulse rounded-full bg-red-500" />
            {{ t("pages.monitor_alert.firingNow") }}
          </span>
        </ElTag>
        <ElTag v-else size="small" round type="success">
          {{ t("pages.monitor_alert.firingNo") }}
        </ElTag>
      </template>

      <!-- 渠道 -->
      <template #channel="scope: any">
        <ElTag
          v-if="scope.row.channel"
          size="small"
          round
          :type="scope.row.channel === 'WEBHOOK' ? 'success' : 'primary'"
        >
          {{ t(`pages.monitor_alert.channelMap.${scope.row.channel}`) }}
        </ElTag>
        <span v-else>-</span>
      </template>

      <!-- 投递目标：等宽 + 溢出提示 + 一键复制 -->
      <template #target="scope: any">
        <div v-if="scope.row.target" class="flex min-w-0 items-center gap-1">
          <ElTooltip :content="scope.row.target" placement="top" :show-after="300">
            <span class="truncate font-mono text-xs">{{ scope.row.target }}</span>
          </ElTooltip>
          <ElButton
            link
            size="small"
            class="shrink-0 !p-0.5 text-slate-400 hover:text-primary"
            :icon="CopyDocument"
            @click.stop="copyTarget(scope.row.target)"
          />
        </div>
        <span v-else>-</span>
      </template>

      <!-- 启用：停用不是删除，是不再评估 -->
      <template #isEnabled="scope: any">
        <ElTag v-if="scope.row.isEnabled" size="small" round type="success">
          {{ t("pages.monitor_alert.enabledOn") }}
        </ElTag>
        <ElTag v-else size="small" round type="info">
          {{ t("pages.monitor_alert.enabledOff") }}
        </ElTag>
      </template>
    </ProPage>

    <!-- 创建/编辑抽屉 -->
    <MonitorAlertDrawer ref="drawerRef" @success="handleSuccess" />

    <!-- 立即评估：与后台每 5 分钟的自动扫描同一内核，结果逐规则展示 -->
    <ElDialog
      v-model="evaluateVisible"
      :title="t('pages.monitor_alert.evaluateResultTitle')"
      width="580px"
      align-center
      :close-on-click-modal="false"
    >
      <div v-if="sortedEvaluateOutcomes.length === 0" class="evaluate-empty">
        {{ t("pages.monitor_alert.evaluateEmpty") }}
      </div>
      <div v-else>
        <div class="mb-3 flex items-center gap-2 text-xs">
          <span class="rounded bg-slate-500/10 px-2 py-0.5 text-slate-600 dark:text-slate-300">
            {{ t("pages.monitor_alert.totalOutcomes", { count: sortedEvaluateOutcomes.length }) }}
          </span>
          <span
            class="rounded px-2 py-0.5"
            :class="
              evaluateFiringCount > 0
                ? 'bg-red-500/15 text-red-500'
                : 'bg-slate-500/10 text-slate-500'
            "
          >
            {{ t("pages.monitor_alert.firingNow") }} {{ evaluateFiringCount }}
          </span>
          <span class="rounded bg-emerald-500/15 px-2 py-0.5 text-emerald-600 dark:text-emerald-400">
            {{ t("pages.monitor_alert.firingNo") }} {{ evaluateNormalCount }}
          </span>
        </div>
        <div class="max-h-[460px] space-y-2 overflow-auto pr-1">
          <div
            v-for="(o, idx) in sortedEvaluateOutcomes"
            :key="`${o.name ?? idx}-${idx}`"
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
                v-if="formatOutcomeNote(o)"
                class="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400"
              >
                {{ formatOutcomeNote(o) }}
              </div>
            </div>
            <div class="flex shrink-0 items-center gap-2">
              <span class="font-mono tabular-nums">
                {{ o.currentValue != null ? Number(o.currentValue).toFixed(2) : "-" }}
              </span>
              <ElTag size="small" :type="o.firing ? 'danger' : 'success'" class="!m-0">
                {{ o.firing ? t("pages.monitor_alert.firingNow") : t("pages.monitor_alert.firingNo") }}
              </ElTag>
            </div>
          </div>
        </div>
      </div>
      <template #footer>
        <ElButton @click="evaluateVisible = false">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="evaluating" @click="handleEvaluate">
          {{ t("pages.monitor_alert.evaluateNow") }}
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import {
  ElButton,
  ElDialog,
  ElMessage,
  ElMessageBox,
  ElTag,
  ElTooltip,
} from "element-plus";
import { CaretRight, CopyDocument, Plus } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import MonitorAlertDrawer from "./monitor-alert-drawer.vue";
import type { monitor_alertservicev1_MonitorAlertRule as MonitorAlertRule } from "@/api/generated/admin/service/v1";
import {
  fetchListMonitorAlertRules,
  useDeleteMonitorAlertRule,
  useEvaluateMonitorAlerts,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { useI18n } from "@go-wind/admin-element";

const { t } = useI18n();

const pageRef = ref();
const drawerRef = ref();

const { mutateAsync: deleteRule } = useDeleteMonitorAlertRule();
const { mutateAsync: evaluateAlerts } = useEvaluateMonitorAlerts();

const evaluateVisible = ref(false);
const evaluating = ref(false);
const evaluateOutcomes = ref<any[]>([]);

const sortedEvaluateOutcomes = computed(() =>
  [...evaluateOutcomes.value].sort(
    (a, b) => Number(Boolean(b.firing)) - Number(Boolean(a.firing))
  )
);

const evaluateFiringCount = computed(
  () => sortedEvaluateOutcomes.value.filter((o) => o.firing).length
);

const evaluateNormalCount = computed(
  () => sortedEvaluateOutcomes.value.length - evaluateFiringCount.value
);

function translateReason(reason?: string): string {
  if (!reason) return "";
  const map: Record<string, string> = {
    "no state change": t("pages.monitor_alert.reasonNoStateChange"),
    "cooldown elapsed, re-alerted": t("pages.monitor_alert.reasonCooldownElapsed"),
    "in cooldown": t("pages.monitor_alert.reasonInCooldown"),
    "first firing": t("pages.monitor_alert.reasonFirstFiring"),
    recovered: t("pages.monitor_alert.reasonRecovered"),
  };
  return map[reason.trim().toLowerCase()] || reason;
}

function formatOutcomeNote(o: { notified?: boolean; reason?: string }): string {
  return o.notified ? t("pages.monitor_alert.evaluateNotified") : translateReason(o.reason);
}

async function copyTarget(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success(t("common.notification.copy_success"));
  } catch (error) {
    console.error("copy monitor alert target failed", error);
  }
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    isExpandable: false,
    showNumber: 6,
    fields: [
      {
        type: "input",
        label: t("pages.monitor_alert.name"),
        field: "name",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: t("pages.monitor_alert.metric"),
        field: "metric",
        attrs: { placeholder: t("common.placeholder.select"), clearable: true },
        options: [
          { value: "GO_GOROUTINES", label: t("pages.monitor_alert.metricMap.GO_GOROUTINES") },
          { value: "GO_MEM_ALLOC_MB", label: t("pages.monitor_alert.metricMap.GO_MEM_ALLOC_MB") },
          { value: "DB_OPEN_CONNECTIONS", label: t("pages.monitor_alert.metricMap.DB_OPEN_CONNECTIONS") },
          { value: "DB_PING_FAIL", label: t("pages.monitor_alert.metricMap.DB_PING_FAIL") },
          { value: "REDIS_DB_SIZE", label: t("pages.monitor_alert.metricMap.REDIS_DB_SIZE") },
        ],
      },
      {
        type: "select",
        label: t("pages.monitor_alert.channel"),
        field: "channel",
        attrs: { placeholder: t("common.placeholder.select"), clearable: true },
        options: [
          { value: "EMAIL", label: t("pages.monitor_alert.channelMap.EMAIL") },
          { value: "WEBHOOK", label: t("pages.monitor_alert.channelMap.WEBHOOK") },
        ],
      },
      {
        type: "input",
        label: t("pages.monitor_alert.target"),
        field: "target",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: t("pages.monitor_alert.lastFiring"),
        field: "lastFiring",
        attrs: { placeholder: t("common.placeholder.select"), clearable: true },
        options: [
          { value: true, label: t("pages.monitor_alert.firingNow") },
          { value: false, label: t("pages.monitor_alert.firingNo") },
        ],
      },
      {
        type: "select",
        label: t("pages.monitor_alert.isEnabled"),
        field: "isEnabled",
        attrs: { placeholder: t("common.placeholder.select"), clearable: true },
        options: [
          { value: true, label: t("pages.monitor_alert.enabledOn") },
          { value: false, label: t("pages.monitor_alert.enabledOff") },
        ],
      },
    ],
  },
  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListMonitorAlertRules(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [
      // 自定义工具栏按钮：走 @operate 分发（name !== edit/delete/view/add 即透传）
      {
        name: "evaluate",
        label: t("pages.monitor_alert.evaluateNow"),
        attrs: { icon: CaretRight },
      },
    ],
    toolbarRight: [
      {
        name: "add",
        label: "common.button.add",
        attrs: { type: "primary", icon: Plus },
      },
    ],
    defaultToolbar: ["refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    emptyActionText: "common.button.add",
    columns: [
      {
        prop: "name",
        label: t("pages.monitor_alert.name"),
        minWidth: 150,
      },
      {
        prop: "metric",
        label: t("pages.monitor_alert.metric"),
        width: 150,
        slotName: "metric",
      },
      {
        prop: "condition",
        label: t("pages.monitor_alert.condition"),
        width: 140,
        slotName: "condition",
      },
      {
        prop: "cooldownMinutes",
        label: t("pages.monitor_alert.cooldownMinutes"),
        width: 110,
        align: "right",
        slotName: "cooldownMinutes",
      },
      {
        prop: "channel",
        label: t("pages.monitor_alert.channel"),
        width: 100,
        slotName: "channel",
      },
      {
        prop: "target",
        label: t("pages.monitor_alert.target"),
        minWidth: 220,
        slotName: "target",
      },
      {
        prop: "lastFiring",
        label: t("pages.monitor_alert.lastFiring"),
        width: 110,
        slotName: "lastFiring",
      },
      {
        prop: "lastAlertedAt",
        label: t("pages.monitor_alert.lastAlertedAt"),
        width: 170,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "isEnabled",
        label: t("pages.monitor_alert.isEnabled"),
        width: 80,
        slotName: "isEnabled",
      },
      {
        prop: "action",
        label: t("common.table.action"),
        fixed: "right",
        width: 120,
        cellType: "tool",
        buttons: [
          { name: "edit", label: t("common.button.edit"), icon: "lucide:pen-line" },
          // 删除按钮刻意不叫 "delete"：删掉的规则不再评估，后果必须说清
          {
            name: "remove",
            label: t("common.button.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" },
          },
        ],
      },
    ],
  },
}));

function handleAdd() {
  drawerRef.value?.open({ create: true });
}

function handleEdit(row: MonitorAlertRule) {
  drawerRef.value?.open({ create: false, row });
}

function handleSuccess() {
  pageRef.value?.refresh();
}

async function handleOperate(data: { name: string; row?: MonitorAlertRule }) {
  if (data.name === "evaluate") {
    evaluateVisible.value = true;
    evaluateOutcomes.value = [];
    await handleEvaluate();
    return;
  }
  if (data.name !== "remove") return;

  const row = data.row;
  if (!row?.id) return;

  try {
    await ElMessageBox.confirm(
      t("pages.monitor_alert.deleteConfirm"),
      t("common.title.confirm"),
      {
        confirmButtonText: t("common.button.confirm"),
        cancelButtonText: t("common.button.cancel"),
        type: "warning",
        lockScroll: false,
      }
    );
  } catch (error) {
    // 取消是 ElMessageBox 的 reject("cancel")，属正常路径；其余形态（API 误用等）留痕
    if (error !== "cancel" && error !== "close") {
      console.error("delete confirm dialog rejected unexpectedly", error);
    }
    return;
  }

  try {
    await deleteRule({ id: row.id });
    ElMessage.success(t("pages.monitor_alert.deleteSuccess"));
    pageRef.value?.refresh();
  } catch (error: any) {
    // 用户看到的那句翻译不含服务端原因，原始错误必须留在控制台
    console.error("delete monitor alert rule failed", error);
    ElMessage.error(error?.message || t("pages.monitor_alert.deleteFailed"));
  }
}

// === 立即评估 ===
async function handleEvaluate() {
  evaluating.value = true;
  try {
    // body:"*" 自定义路由，请求体扁平：包一层 { data } 会被 protojson 当未知字段丢掉
    const resp = await evaluateAlerts({});
    evaluateOutcomes.value = resp.outcomes ?? [];
  } catch (error: any) {
    console.error("evaluate monitor alerts failed", error);
    ElMessage.error(error?.message || t("pages.monitor_alert.evaluateFailed"));
  } finally {
    evaluating.value = false;
  }
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}

.evaluate-empty {
  padding: 24px 0;
  text-align: center;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}
</style>
