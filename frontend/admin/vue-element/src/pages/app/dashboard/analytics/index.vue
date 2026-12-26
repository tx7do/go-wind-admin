<template>
  <div class="analytics-page">
    <!-- 轻量页头工具条：标题 + 全局时间窗口 + 更新时间 + 刷新 -->
    <div class="analytics-header">
      <div>
        <h1 class="analytics-title">{{ $t("pages.dashboard.pageTitle") }}</h1>
        <p class="analytics-subtitle">{{ $t("pages.dashboard.pageSubtitle") }}</p>
      </div>
      <div class="analytics-toolbar">
        <span v-if="lastUpdatedText" class="analytics-updated">
          {{ $t("pages.dashboard.updatedAt", { time: lastUpdatedText }) }}
        </span>
        <div class="range-segmented" role="tablist">
          <button
            v-for="opt in rangeOptions"
            :key="opt.value"
            type="button"
            role="tab"
            :aria-selected="days === opt.value"
            class="range-tab"
            :class="{ 'is-active': days === opt.value }"
            @click="days = opt.value"
          >
            {{ opt.label }}
          </button>
        </div>
        <el-button :loading="isRefreshing" @click="handleRefreshAll">
          {{ $t("pages.dashboard.refresh") }}
        </el-button>
      </div>
    </div>

    <!-- 第一行：4 张核心 KPI 指标卡（可点击跳转 + 昨日环比 + 副信息） -->
    <el-row v-if="overviewQuery.isLoading.value" :gutter="16" class="mb-4">
      <el-col v-for="i in 4" :key="i" :xs="24" :sm="12" :md="6">
        <el-card shadow="never" class="overview-card">
          <el-skeleton :rows="2" animated />
        </el-card>
      </el-col>
    </el-row>
    <el-card v-else-if="overviewQuery.isError.value" shadow="never" class="mb-4">
      <el-empty :description="overviewQuery.error.value?.message" :image-size="64">
        <el-button type="primary" size="small" @click="() => overviewQuery.refetch()">
          {{ $t("common.button.retry") }}
        </el-button>
      </el-empty>
    </el-card>
    <el-row v-else :gutter="16" class="mb-4">
      <el-col v-for="card in kpiCards" :key="card.key" :xs="24" :sm="12" :md="6">
        <div
          role="button"
          tabindex="0"
          class="kpi-card"
          @click="router.push(card.path)"
          @keydown.enter="router.push(card.path)"
        >
          <div class="kpi-top">
            <div class="kpi-text">
              <div class="kpi-title">{{ card.title }}</div>
              <div class="kpi-value">{{ card.value.toLocaleString() }}</div>
            </div>
            <div class="kpi-icon" :class="`tone-${card.tone}`">
              <Icon :icon="card.icon" :width="22" :height="22" />
            </div>
          </div>
          <div class="kpi-footer">
            <span v-if="card.delta" class="kpi-delta">
              <span class="delta-num" :class="`dir-${card.delta.direction}`">
                {{ card.delta.direction === "up" ? "↑" : card.delta.direction === "down" ? "↓" : "" }}{{ card.delta.text }}
              </span>
              <span class="delta-label">{{ card.delta.label }}</span>
            </span>
            <span class="kpi-subtitle">{{ card.subtitle }}</span>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 第二行：多系列活跃趋势（16 列） + 登录状态健康度环形图（8 列） -->
    <el-row :gutter="16" class="mb-4">
      <el-col :xs="24" :lg="16">
        <el-card shadow="never" class="chart-card">
          <template #header>
            <span class="card-title">{{ $t("pages.dashboard.loginTrend") }}</span>
          </template>
          <div v-if="trendQuery.isLoading.value" class="chart-box-trend">
            <el-skeleton :rows="6" animated />
          </div>
          <div v-else-if="trendQuery.isError.value" class="chart-box-trend is-empty">
            <el-empty :description="trendQuery.error.value?.message" :image-size="64">
              <el-button type="primary" size="small" @click="() => trendQuery.refetch()">
                {{ $t("common.button.retry") }}
              </el-button>
            </el-empty>
          </div>
          <div v-else-if="!hasTrendData" class="chart-box-trend is-empty">
            <el-empty :description="$t('pages.dashboard.noData')" :image-size="64" />
          </div>
          <div v-else class="chart-box-trend">
            <AnalyticsTrends :data="trendQuery.data.value" />
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="8">
        <el-card shadow="never" class="chart-card">
          <template #header>
            <span class="card-title">{{ $t("pages.dashboard.loginStatusDistribution") }}</span>
          </template>
          <div v-if="statusDistQuery.isLoading.value" class="chart-box-trend">
            <el-skeleton :rows="6" animated />
          </div>
          <div v-else-if="statusDistQuery.isError.value" class="chart-box-trend is-empty">
            <el-empty :description="statusDistQuery.error.value?.message" :image-size="64">
              <el-button type="primary" size="small" @click="() => statusDistQuery.refetch()">
                {{ $t("common.button.retry") }}
              </el-button>
            </el-empty>
          </div>
          <div v-else-if="!hasStatusData" class="chart-box-trend is-empty">
            <el-empty :description="$t('pages.dashboard.noData')" :image-size="64" />
          </div>
          <div v-else class="chart-box-trend">
            <AnalyticsVisitsSource :data="statusDistQuery.data.value" />
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 第三行：操作类型分布 + 高频操作用户 Top 5 + 异常登录失败 IP Top 5 -->
    <el-row :gutter="16" class="mb-4">
      <el-col :xs="24" :lg="8">
        <el-card shadow="never" class="chart-card">
          <template #header>
            <span class="card-title">{{ $t("pages.dashboard.operationActionDistribution") }}</span>
          </template>
          <div v-if="actionDistQuery.isLoading.value" class="chart-box-sm">
            <el-skeleton :rows="5" animated />
          </div>
          <div v-else-if="actionDistQuery.isError.value" class="chart-box-sm is-empty">
            <el-empty :description="actionDistQuery.error.value?.message" :image-size="64">
              <el-button type="primary" size="small" @click="() => actionDistQuery.refetch()">
                {{ $t("common.button.retry") }}
              </el-button>
            </el-empty>
          </div>
          <div v-else-if="!hasActionData" class="chart-box-sm is-empty">
            <el-empty :description="$t('pages.dashboard.noData')" :image-size="64" />
          </div>
          <div v-else class="chart-box-sm">
            <AnalyticsVisitsData :data="actionDistQuery.data.value" />
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="8">
        <RankingCard
          :title="$t('pages.dashboard.topActiveUsers')"
          :items="rankingsQuery.data.value?.activeUsers"
          :loading="rankingsQuery.isLoading.value"
          :error="rankingsQuery.isError.value ? rankingsQuery.error.value : null"
          :on-retry="() => rankingsQuery.refetch()"
          tone="primary"
          show-failed-badge
        />
      </el-col>
      <el-col :xs="24" :lg="8">
        <RankingCard
          :title="$t('pages.dashboard.topFailedIps')"
          :items="rankingsQuery.data.value?.failedLoginIps"
          :loading="rankingsQuery.isLoading.value"
          :error="rankingsQuery.isError.value ? rankingsQuery.error.value : null"
          :on-retry="() => rankingsQuery.refetch()"
          tone="danger"
          mono-label
        />
      </el-col>
    </el-row>

    <!-- 第四行：AI 安全与异常洞察（平台管理员专属，置底不抢首屏重心） -->
    <AiInsightsCard v-if="isPlatformUser" />
  </div>
</template>

<script lang="ts" setup>
import { Icon } from "@iconify/vue";
import { $t, useAppUserStore } from "@go-wind/admin-element";
import {
  useDashboardOverview,
  useDashboardRankings,
  useLoginStatusDistribution,
  useLoginTrend,
  useOperationActionDistribution,
} from "@/api/composables/dashboard";
import AnalyticsTrends from "./analytics-trends.vue";
import AiInsightsCard from "./ai-insights-card.vue";
import AnalyticsVisitsData from "./analytics-visits-data.vue";
import AnalyticsVisitsSource from "./analytics-visits-source.vue";
import RankingCard from "./ranking-card.vue";

type RangeDays = 7 | 14 | 30;
interface DeltaInfo {
  text: string;
  direction: "up" | "down" | "flat";
  label: string;
}

const router = useRouter();
const userStore = useAppUserStore();
const isPlatformUser = computed(() => Number((userStore.userInfo as any)?.tenantId ?? 0) === 0);

const days = ref<RangeDays>(7);
const rangeOptions = computed(() => [
  { label: $t("pages.dashboard.range7d"), value: 7 as RangeDays },
  { label: $t("pages.dashboard.range14d"), value: 14 as RangeDays },
  { label: $t("pages.dashboard.range30d"), value: 30 as RangeDays },
]);

const overviewQuery = useDashboardOverview();
const trendQuery = useLoginTrend(days);
const actionDistQuery = useOperationActionDistribution(days);
const statusDistQuery = useLoginStatusDistribution(days);
const rankingsQuery = useDashboardRankings(days, 5);

const isRefreshing = computed(
  () =>
    overviewQuery.isFetching.value ||
    trendQuery.isFetching.value ||
    actionDistQuery.isFetching.value ||
    statusDistQuery.isFetching.value ||
    rankingsQuery.isFetching.value
);

const lastUpdatedText = computed(() => {
  const ts = Math.max(
    overviewQuery.dataUpdatedAt.value,
    trendQuery.dataUpdatedAt.value,
    actionDistQuery.dataUpdatedAt.value,
    statusDistQuery.dataUpdatedAt.value,
    rankingsQuery.dataUpdatedAt.value
  );
  if (!ts) return "";
  return new Date(ts).toLocaleTimeString(undefined, {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
});

function handleRefreshAll() {
  overviewQuery.refetch();
  trendQuery.refetch();
  actionDistQuery.refetch();
  statusDistQuery.refetch();
  rankingsQuery.refetch();
}

function buildDelta(today: number, yesterday: number): DeltaInfo {
  const label = $t("pages.dashboard.vsYesterday");
  const diff = today - yesterday;
  if (diff === 0) return { text: "0%", direction: "flat", label };
  if (yesterday === 0) return { text: `+${diff}`, direction: "up", label };
  const pct = ((diff / yesterday) * 100).toFixed(1);
  return { text: `${diff > 0 ? "+" : ""}${pct}%`, direction: diff > 0 ? "up" : "down", label };
}

const kpiCards = computed(() => {
  const d = overviewQuery.data.value;
  const todayLogins = d?.todayLoginCount ?? 0;
  const todayLoginFailed = d?.todayLoginFailedCount ?? 0;
  const successRate =
    todayLogins > 0 ? `${(((todayLogins - todayLoginFailed) / todayLogins) * 100).toFixed(1)}%` : "—";
  const todayOps = d?.todayOperationCount ?? 0;
  const todayOpsFailed = d?.todayOperationFailedCount ?? 0;

  return [
    {
      key: "users",
      title: $t("pages.dashboard.userCount"),
      value: d?.userCount ?? 0,
      tone: "blue",
      icon: "lucide:user",
      subtitle: $t("pages.dashboard.newUsers7d", { count: d?.recentNewUserCount ?? 0 }),
      path: "/opm/users",
      delta: null as DeltaInfo | null,
    },
    {
      key: "logins",
      title: $t("pages.dashboard.todayLoginCount"),
      value: todayLogins,
      tone: "cyan",
      icon: "lucide:log-in",
      subtitle: $t("pages.dashboard.successRate", { rate: successRate }),
      path: "/log/login-audit-logs",
      delta: buildDelta(todayLogins, d?.yesterdayLoginCount ?? 0),
    },
    {
      key: "ops",
      title: $t("pages.dashboard.todayOperationCount"),
      value: todayOps,
      tone: "violet",
      icon: "lucide:file-text",
      subtitle: $t("pages.dashboard.failedCount", { count: todayOpsFailed }),
      path: "/log/operation-audit-logs",
      delta: buildDelta(todayOps, d?.yesterdayOperationCount ?? 0),
    },
    isPlatformUser.value
      ? {
          key: "tenants",
          title: $t("pages.dashboard.tenantCount"),
          value: d?.tenantCount ?? 0,
          tone: "emerald",
          icon: "lucide:server",
          subtitle: $t("pages.dashboard.tasksEnabled", {
            enabled: d?.enabledTaskCount ?? 0,
            total: d?.totalTaskCount ?? 0,
          }),
          path: "/tenant/members",
          delta: null as DeltaInfo | null,
        }
      : {
          key: "tasks",
          title: $t("pages.dashboard.enabledTasks"),
          value: d?.enabledTaskCount ?? 0,
          tone: "emerald",
          icon: "lucide:calendar-clock",
          subtitle: $t("pages.dashboard.tasksEnabled", {
            enabled: d?.enabledTaskCount ?? 0,
            total: d?.totalTaskCount ?? 0,
          }),
          path: "/system/tasks",
          delta: null as DeltaInfo | null,
        },
  ];
});

const hasTrendData = computed(() =>
  (trendQuery.data.value?.points ?? []).some(
    (p) => (p.count ?? 0) > 0 || (p.operationCount ?? 0) > 0 || (p.failedCount ?? 0) > 0
  )
);
const hasStatusData = computed(() =>
  (statusDistQuery.data.value?.items ?? []).some((it) => (it.count ?? 0) > 0)
);
const hasActionData = computed(() =>
  (actionDistQuery.data.value?.items ?? []).some((it) => (it.count ?? 0) > 0)
);
</script>

<style lang="scss" scoped>
.analytics-page {
  padding: 16px;
}

.analytics-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

.analytics-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  line-height: 1.3;
  color: var(--el-text-color-primary);
}

.analytics-subtitle {
  margin: 2px 0 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.analytics-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.analytics-updated {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}

.range-segmented {
  display: inline-flex;
  padding: 3px;
  border-radius: 10px;
  background-color: #eef2f7;

  html.dark & {
    background-color: #0b0f19;
    box-shadow: inset 0 1px 2px rgba(0, 0, 0, 0.45);
  }
}

.range-tab {
  appearance: none;
  border: none;
  background: transparent;
  border-radius: 7px;
  padding: 4px 12px;
  font-size: 12px;
  font-weight: 500;
  line-height: 20px;
  cursor: pointer;
  color: var(--el-text-color-secondary);
  transition: background-color 0.2s ease, color 0.2s ease, box-shadow 0.2s ease;

  &:hover:not(.is-active) {
    color: var(--el-text-color-primary);
  }

  &.is-active {
    background-color: #ffffff;
    color: var(--el-text-color-primary);
    box-shadow: 0 1px 3px rgba(15, 23, 42, 0.08);

    html.dark & {
      background-color: #1e293b;
      color: #f8fafc;
      box-shadow:
        0 1px 3px rgba(0, 0, 0, 0.4),
        inset 0 1px 0 rgba(255, 255, 255, 0.06);
    }
  }
}

.kpi-card {
  height: 100%;
  padding: 20px;
  border-radius: 12px;
  background-color: var(--el-bg-color);
  border: 1px solid var(--gowind-card-border);
  box-shadow: var(--gowind-card-shadow);
  cursor: pointer;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;

  &:hover {
    border-color: var(--el-color-primary-light-5);
  }
}

.kpi-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
}

.kpi-text {
  flex: 1;
  min-width: 0;
}

.kpi-title {
  margin-bottom: 10px;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.kpi-value {
  font-size: 28px;
  font-weight: 600;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-primary);
}

.kpi-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  margin-left: 12px;
  flex-shrink: 0;
  border-radius: 8px;

  &.tone-blue {
    background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
    color: var(--gowind-primary-text);
  }
  &.tone-cyan {
    background: rgba(6, 182, 212, 0.12);
    color: #0e7490;
    html.dark & {
      color: #22d3ee;
    }
  }
  &.tone-violet {
    background: rgba(139, 92, 246, 0.12);
    color: #7c3aed;
    html.dark & {
      color: #a78bfa;
    }
  }
  &.tone-emerald {
    background: rgba(16, 185, 129, 0.12);
    color: #047857;
    html.dark & {
      color: #34d399;
    }
  }
}

.kpi-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 10px;
  margin-top: 14px;
  padding-top: 10px;
  border-top: 1px solid var(--el-border-color-lighter);
  font-size: 12px;
}

.kpi-delta {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.delta-num {
  font-weight: 500;
  font-variant-numeric: tabular-nums;

  &.dir-up {
    color: var(--gowind-success-text);
  }
  &.dir-down {
    color: var(--gowind-danger-text);
  }
  &.dir-flat {
    color: var(--el-text-color-secondary);
  }
}

.delta-label,
.kpi-subtitle {
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}

.chart-card {
  height: 100%;
  border-radius: 12px;

  :deep(.el-card__body) {
    padding: 16px;
  }
}

.card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.chart-box-trend {
  height: 300px;

  &.is-empty {
    display: flex;
    align-items: center;
    justify-content: center;
  }
}

.chart-box-sm {
  height: 268px;

  &.is-empty {
    display: flex;
    align-items: center;
    justify-content: center;
  }
}

.overview-card {
  border-radius: 12px;
}
</style>
