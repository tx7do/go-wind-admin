<template>
  <div class="app-container ai-usage-page h-full flex flex-1 flex-col">
    <!-- 汇总卡：统一冷海蓝质感 + 右侧圆角图标徽章 -->
    <div class="mb-4 grid grid-cols-1 gap-4 sm:grid-cols-3">
      <div class="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:border-[#243247] dark:bg-[#0f172a]/70 dark:shadow-none">
        <div>
          <div class="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
            {{ t("pages.ai_usage.monthTokens") }}
          </div>
          <div class="font-mono text-2xl font-semibold tabular-nums text-blue-600 dark:text-blue-400">
            {{ monthTokens.toLocaleString() }}
          </div>
        </div>
        <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-blue-500/20 bg-blue-500/10 text-blue-500 dark:text-blue-400">
          <Icon icon="lucide:zap" class="text-lg" />
        </div>
      </div>

      <div class="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:border-[#243247] dark:bg-[#0f172a]/70 dark:shadow-none">
        <div>
          <div class="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
            {{ t("pages.ai_usage.monthCalls") }}
          </div>
          <div class="font-mono text-2xl font-semibold tabular-nums text-cyan-700 dark:text-cyan-400">
            {{ monthCalls.toLocaleString() }}
          </div>
        </div>
        <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-cyan-500/20 bg-cyan-500/10 text-cyan-500 dark:text-cyan-400">
          <Icon icon="lucide:plug" class="text-lg" />
        </div>
      </div>

      <div class="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:border-[#243247] dark:bg-[#0f172a]/70 dark:shadow-none">
        <div class="min-w-0 flex-1 pr-3">
          <div class="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
            {{ t("pages.ai_usage.quota") }}
          </div>
          <template v-if="quotaConfigured">
            <ElProgress
              :percentage="quotaPct"
              :stroke-width="6"
              :status="quotaPct > 80 ? 'exception' : undefined"
            />
            <div class="mt-1 font-mono text-xs tabular-nums text-slate-500 dark:text-slate-400">
              {{ monthTokens.toLocaleString() }} / {{ quotaLimit.toLocaleString() }}
            </div>
          </template>
          <div v-else class="font-mono text-2xl font-semibold text-slate-400 dark:text-slate-300">
            ∞
          </div>
        </div>
        <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-slate-400/20 bg-slate-500/10 text-slate-500 dark:text-slate-400">
          <Icon icon="lucide:gauge" class="text-lg" />
        </div>
      </div>
    </div>

    <!-- 流水列表：ProPage 统一搜索/分页/导出约定（与其余管理页一致） -->
    <div class="flex-1 min-h-0">
      <ProPage ref="pageRef" :config="pageConfig">
        <!-- 模型名：冷海蓝等宽胶囊 -->
        <template #modelName="scope: any">
          <span
            v-if="scope.row.modelName"
            class="inline-block max-w-full truncate rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
          >
            {{ scope.row.modelName }}
          </span>
          <span v-else class="text-slate-400">-</span>
        </template>

        <!-- Prompt Tokens -->
        <template #promptTokens="scope: any">
          <span class="font-mono text-xs tabular-nums">
            {{ Number(scope.row.promptTokens ?? 0).toLocaleString() }}
          </span>
        </template>

        <!-- Completion Tokens -->
        <template #completionTokens="scope: any">
          <span class="font-mono text-xs tabular-nums">
            {{ Number(scope.row.completionTokens ?? 0).toLocaleString() }}
          </span>
        </template>

        <!-- Total Tokens：加粗强调 -->
        <template #totalTokens="scope: any">
          <span class="font-mono text-xs font-semibold tabular-nums text-slate-800 dark:text-slate-100">
            {{ Number(scope.row.totalTokens ?? 0).toLocaleString() }}
          </span>
        </template>

        <!-- 耗时：>=1500ms 琥珀色警示 -->
        <template #durationMs="scope: any">
          <span
            v-if="scope.row.durationMs != null"
            class="font-mono text-xs tabular-nums"
            :class="scope.row.durationMs >= 1500 ? 'text-amber-600 dark:text-amber-400' : ''"
          >
            {{ Number(scope.row.durationMs).toLocaleString() }} ms
          </span>
          <span v-else class="text-slate-400">-</span>
        </template>

        <!-- 时间 -->
        <template #createdAt="scope: any">
          <span v-if="scope.row.createdAt" class="font-mono text-xs tabular-nums">
            {{ dayjs(scope.row.createdAt).format("YYYY-MM-DD HH:mm:ss") }}
          </span>
          <span v-else class="text-slate-400">-</span>
        </template>
      </ProPage>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from "vue";
import { ElMessage, ElProgress } from "element-plus";
import { Icon } from "@iconify/vue";
import dayjs from "dayjs";
import { useI18n } from "@go-wind/admin-element";
import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import { PaginationQuery } from "@go-wind/admin-core";
import { apiClient } from "@/api/client";
import { serverExportFile } from "@/api/composables/server-export";

const { t } = useI18n();

const pageRef = ref();

// 当前搜索条件（服务端导出透传用，与列表 listAction 同源——"导出的就是当前搜索看到的"）
const latestFormValuesRef = ref<Record<string, unknown>>({});

const monthTokens = ref(0);
const monthCalls = ref(0);
const quotaConfigured = ref(false);
const quotaLimit = ref(0);

const quotaPct = computed(() =>
  quotaConfigured.value && quotaLimit.value > 0
    ? Math.min(100, Math.round((monthTokens.value * 100) / (quotaLimit.value || 1)))
    : 0,
);

async function loadSummary() {
  try {
    const resp = await apiClient.aiUsageLogService.GetUsageSummary({});
    monthTokens.value = resp.monthTokens ?? 0;
    monthCalls.value = resp.monthCalls ?? 0;
    quotaConfigured.value = resp.quotaConfigured ?? false;
    // uint64 经 protojson 是字符串，参与算术前转回数字
    quotaLimit.value = Number(resp.quotaLimit ?? 0);
  } catch (error: any) {
    console.error("load usage summary failed:", error);
  }
}

/** 流水列表 fetcher：List + 分页参数（列表与导出共用） */
async function fetchUsageLogs(query: PaginationQuery) {
  return apiClient.aiUsageLogService.List(query.toRawParams());
}

// 服务端全量导出：当前搜索条件经 PaginationQuery 同源序列化透传，
// 导出的即当前搜索看到的；行范围由后端 viewer 语义决定（租户=本租户）。
const exportingServer = ref(false);
async function handleServerExport() {
  if (exportingServer.value) return;
  exportingServer.value = true;
  try {
    await serverExportFile(
      "admin/v1/ai/usage-logs:export",
      new PaginationQuery({ formValues: latestFormValuesRef.value }),
    );
    ElMessage.success(t("pages.ai_usage.exportServerSuccess"));
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error("server-side export failed", error);
    ElMessage.error(error?.message || t("pages.ai_usage.exportServerFailed"));
  } finally {
    exportingServer.value = false;
  }
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  exportFilename: "ai-usage-logs",
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: t("pages.ai_usage.model"),
        field: "modelName",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
    ],
  },
  table: {
    // 服务端全量导出：导出全部下拉的第三项，错误处理在本页 handleServerExport
    exportServer: handleServerExport,
    listAction: async (query: any) => {
      const { page, pageSize, ...rest } = query;
      latestFormValuesRef.value = rest;
      // formValues 字符串值由 PaginationQuery 统一转 __contains（搜索铁律）
      const result = await fetchUsageLogs(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: Object.keys(rest).length > 0 ? rest : undefined,
        }),
      );
      return { items: result.items || [], total: Number(result.total || 0) };
    },
    toolbar: [],
    toolbarRight: [],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    columns: [
      { type: "index", label: t("common.table.seq"), width: 60 },
      { prop: "modelName", label: t("pages.ai_usage.model"), width: 220, minWidth: 180, slotName: "modelName" },
      {
        prop: "promptTokens",
        label: t("pages.ai_usage.promptTokens"),
        width: 130,
        align: "right",
        slotName: "promptTokens",
      },
      {
        prop: "completionTokens",
        label: t("pages.ai_usage.completionTokens"),
        width: 140,
        align: "right",
        slotName: "completionTokens",
      },
      {
        prop: "totalTokens",
        label: t("pages.ai_usage.totalTokens"),
        width: 120,
        align: "right",
        slotName: "totalTokens",
      },
      {
        prop: "durationMs",
        label: t("pages.ai_usage.duration"),
        width: 110,
        align: "right",
        slotName: "durationMs",
      },
      {
        prop: "createdAt",
        label: t("pages.ai_usage.time"),
        width: 180,
        slotName: "createdAt",
      },
    ],
  },
}));

onMounted(() => {
  loadSummary();
});
</script>
