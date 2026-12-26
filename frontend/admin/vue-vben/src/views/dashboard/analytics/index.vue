<script lang="ts" setup>
import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';
import { Empty } from 'ant-design-vue';

import { $t } from '@vben/locales';
import { useUserStore } from '@vben/stores';
import { Icon } from '@iconify/vue';

const simpleImage = Empty.PRESENTED_IMAGE_SIMPLE;

import {
  useDashboardOverview,
  useDashboardRankings,
  useLoginStatusDistribution,
  useLoginTrend,
  useOperationActionDistribution,
} from '#/api/composables/dashboard';

import AnalyticsAiInsights from './analytics-ai-insights.vue';
import AnalyticsTrends from './analytics-trends.vue';
import AnalyticsVisitsData from './analytics-visits-data.vue';
import AnalyticsVisitsSource from './analytics-visits-source.vue';
import RankingCard from './ranking-card.vue';

type RangeDays = 7 | 14 | 30;
interface DeltaInfo {
  text: string;
  direction: 'up' | 'down' | 'flat';
  label: string;
}

const router = useRouter();
const userStore = useUserStore();
const isPlatformUser = computed(
  () => Number((userStore.userInfo as any)?.tenantId ?? 0) === 0,
);

const days = ref<RangeDays>(7);
const rangeOptions = computed(() => [
  { label: $t('page.analytics.range7d'), value: 7 as RangeDays },
  { label: $t('page.analytics.range14d'), value: 14 as RangeDays },
  { label: $t('page.analytics.range30d'), value: 30 as RangeDays },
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
    rankingsQuery.isFetching.value,
);

const lastUpdatedText = computed(() => {
  const ts = Math.max(
    overviewQuery.dataUpdatedAt.value,
    trendQuery.dataUpdatedAt.value,
    actionDistQuery.dataUpdatedAt.value,
    statusDistQuery.dataUpdatedAt.value,
    rankingsQuery.dataUpdatedAt.value,
  );
  if (!ts) return '';
  return new Date(ts).toLocaleTimeString(undefined, {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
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
  const label = $t('page.analytics.vsYesterday');
  const diff = today - yesterday;
  if (diff === 0) return { text: '0%', direction: 'flat', label };
  if (yesterday === 0) return { text: `+${diff}`, direction: 'up', label };
  const pct = ((diff / yesterday) * 100).toFixed(1);
  return {
    text: `${diff > 0 ? '+' : ''}${pct}%`,
    direction: diff > 0 ? 'up' : 'down',
    label,
  };
}

const kpiCards = computed(() => {
  const d = overviewQuery.data.value;
  const todayLogins = d?.todayLoginCount ?? 0;
  const todayLoginFailed = d?.todayLoginFailedCount ?? 0;
  const successRate =
    todayLogins > 0
      ? `${(((todayLogins - todayLoginFailed) / todayLogins) * 100).toFixed(1)}%`
      : '—';
  const todayOps = d?.todayOperationCount ?? 0;
  const todayOpsFailed = d?.todayOperationFailedCount ?? 0;

  return [
    {
      key: 'users',
      title: $t('page.analytics.userCount'),
      value: d?.userCount ?? 0,
      chipClass: 'bg-primary/12 text-[color:var(--gowind-primary-text)]',
      icon: 'lucide:user',
      subtitle: $t('page.analytics.newUsers7d', { count: d?.recentNewUserCount ?? 0 }),
      path: '/opm/users',
      delta: null as DeltaInfo | null,
    },
    {
      key: 'logins',
      title: $t('page.analytics.todayLoginCount'),
      value: todayLogins,
      chipClass: 'bg-cyan-500/12 text-cyan-700 dark:text-cyan-400',
      icon: 'lucide:log-in',
      subtitle: $t('page.analytics.successRate', { rate: successRate }),
      path: '/log/login-audit-logs',
      delta: buildDelta(todayLogins, d?.yesterdayLoginCount ?? 0),
    },
    {
      key: 'ops',
      title: $t('page.analytics.todayOperationCount'),
      value: todayOps,
      chipClass: 'bg-violet-500/12 text-violet-600 dark:text-violet-400',
      icon: 'lucide:file-text',
      subtitle: $t('page.analytics.failedCount', { count: todayOpsFailed }),
      path: '/log/operation-audit-logs',
      delta: buildDelta(todayOps, d?.yesterdayOperationCount ?? 0),
    },
    isPlatformUser.value
      ? {
          key: 'tenants',
          title: $t('page.analytics.tenantCount'),
          value: d?.tenantCount ?? 0,
          chipClass: 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-400',
          icon: 'lucide:server',
          subtitle: $t('page.analytics.tasksEnabled', {
            enabled: d?.enabledTaskCount ?? 0,
            total: d?.totalTaskCount ?? 0,
          }),
          path: '/tenant/members',
          delta: null as DeltaInfo | null,
        }
      : {
          key: 'tasks',
          title: $t('page.analytics.enabledTasks'),
          value: d?.enabledTaskCount ?? 0,
          chipClass: 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-400',
          icon: 'lucide:calendar-clock',
          subtitle: $t('page.analytics.tasksEnabled', {
            enabled: d?.enabledTaskCount ?? 0,
            total: d?.totalTaskCount ?? 0,
          }),
          path: '/system/tasks',
          delta: null as DeltaInfo | null,
        },
  ];
});

const hasTrendData = computed(() =>
  (trendQuery.data.value?.points ?? []).some(
    (p) =>
      (p.count ?? 0) > 0 ||
      (p.operationCount ?? 0) > 0 ||
      (p.failedCount ?? 0) > 0,
  ),
);
const hasStatusData = computed(() =>
  (statusDistQuery.data.value?.items ?? []).some((it) => (it.count ?? 0) > 0),
);
const hasActionData = computed(() =>
  (actionDistQuery.data.value?.items ?? []).some((it) => (it.count ?? 0) > 0),
);
</script>

<template>
  <div class="p-4">
    <!-- 轻量页头工具条 -->
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-foreground m-0 text-lg font-semibold leading-tight">
          {{ $t('page.analytics.pageTitle') }}
        </h1>
        <p class="text-muted-foreground m-0 mt-0.5 text-xs">
          {{ $t('page.analytics.pageSubtitle') }}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2.5">
        <span v-if="lastUpdatedText" class="text-muted-foreground text-xs tabular-nums">
          {{ $t('page.analytics.updatedAt', { time: lastUpdatedText }) }}
        </span>
        <div
          class="inline-flex rounded-[10px] bg-[#eef2f7] p-[3px] dark:bg-[#0b0f19] dark:shadow-[inset_0_1px_2px_rgba(0,0,0,0.45)]"
          role="tablist"
        >
          <button
            v-for="opt in rangeOptions"
            :key="opt.value"
            type="button"
            role="tab"
            :aria-selected="days === opt.value"
            :class="
              days === opt.value
                ? 'bg-white text-foreground shadow-[0_1px_3px_rgba(15,23,42,0.08)] dark:bg-[#1e293b] dark:text-[#f8fafc] dark:shadow-[0_1px_3px_rgba(0,0,0,0.4),inset_0_1px_0_rgba(255,255,255,0.06)]'
                : 'bg-transparent text-muted-foreground hover:text-foreground'
            "
            class="cursor-pointer rounded-[7px] border-0 px-3 py-1 text-xs font-medium leading-5 transition-all duration-200"
            @click="days = opt.value"
          >
            {{ opt.label }}
          </button>
        </div>
        <a-button :loading="isRefreshing" @click="handleRefreshAll">
          {{ $t('page.analytics.refresh') }}
        </a-button>
      </div>
    </div>

    <!-- 第一行：4 张可点击 KPI 指标卡 -->
    <div
      v-if="overviewQuery.isLoading.value"
      class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4"
    >
      <a-card v-for="i in 4" :key="i" :body-style="{ padding: '20px' }">
        <a-skeleton active :paragraph="{ rows: 2 }" />
      </a-card>
    </div>
    <a-card v-else-if="overviewQuery.isError.value" :body-style="{ padding: '24px' }">
      <a-empty :description="overviewQuery.error.value?.message">
        <a-button type="primary" size="small" @click="() => overviewQuery.refetch()">
          {{ $t('page.analytics.retry') }}
        </a-button>
      </a-empty>
    </a-card>
    <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <div
        v-for="card in kpiCards"
        :key="card.key"
        role="button"
        tabindex="0"
        class="border-border bg-card cursor-pointer rounded-xl border p-5 shadow-[0_1px_2px_rgba(0,0,0,0.05)] transition-all duration-200 hover:border-primary/50 dark:shadow-none"
        @click="router.push(card.path)"
        @keydown.enter="router.push(card.path)"
      >
        <div class="flex items-start justify-between">
          <div class="min-w-0 flex-1">
            <div class="text-muted-foreground mb-2.5 text-sm">{{ card.title }}</div>
            <div class="text-foreground text-[28px] font-semibold leading-none tabular-nums">
              {{ card.value.toLocaleString() }}
            </div>
          </div>
          <div
            class="ml-3 flex h-11 w-11 shrink-0 items-center justify-center rounded-lg"
            :class="card.chipClass"
          >
            <Icon :icon="card.icon" class="h-[22px] w-[22px]" />
          </div>
        </div>
        <div class="border-border mt-3.5 flex flex-wrap items-center gap-x-2.5 gap-y-1 border-t pt-2.5 text-xs">
          <span v-if="card.delta" class="inline-flex items-center gap-1">
            <span
              class="font-medium tabular-nums"
              :class="
                card.delta.direction === 'up'
                  ? 'text-[color:var(--gowind-success-text)]'
                  : card.delta.direction === 'down'
                    ? 'text-[color:var(--gowind-danger-text)]'
                    : 'text-muted-foreground'
              "
            >
              {{ card.delta.direction === 'up' ? '↑' : card.delta.direction === 'down' ? '↓' : '' }}{{ card.delta.text }}
            </span>
            <span class="text-muted-foreground">{{ card.delta.label }}</span>
          </span>
          <span class="text-muted-foreground tabular-nums">{{ card.subtitle }}</span>
        </div>
      </div>
    </div>

    <!-- 第二行：多系列活跃趋势（16/24） + 登录状态健康度环形图（8/24） -->
    <div class="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-3">
      <a-card
        :title="$t('page.analytics.loginTrend')"
        class="lg:col-span-2"
        :body-style="{ padding: '16px' }"
      >
        <div v-if="trendQuery.isLoading.value" class="h-[300px]">
          <a-skeleton active :paragraph="{ rows: 7 }" />
        </div>
        <div
          v-else-if="trendQuery.isError.value"
          class="flex h-[300px] items-center justify-center"
        >
          <a-empty :description="trendQuery.error.value?.message">
            <a-button size="small" type="primary" @click="() => trendQuery.refetch()">
              {{ $t('page.analytics.retry') }}
            </a-button>
          </a-empty>
        </div>
        <div
          v-else-if="!hasTrendData"
          class="flex h-[300px] items-center justify-center"
        >
          <a-empty :image="simpleImage" :description="$t('page.analytics.noData')" />
        </div>
        <div v-else class="h-[300px]">
          <AnalyticsTrends :data="trendQuery.data.value" />
        </div>
      </a-card>

      <a-card
        :title="$t('page.analytics.loginStatusDistribution')"
        :body-style="{ padding: '16px' }"
      >
        <div v-if="statusDistQuery.isLoading.value" class="h-[300px]">
          <a-skeleton active :paragraph="{ rows: 7 }" />
        </div>
        <div
          v-else-if="statusDistQuery.isError.value"
          class="flex h-[300px] items-center justify-center"
        >
          <a-empty :description="statusDistQuery.error.value?.message">
            <a-button size="small" type="primary" @click="() => statusDistQuery.refetch()">
              {{ $t('page.analytics.retry') }}
            </a-button>
          </a-empty>
        </div>
        <div
          v-else-if="!hasStatusData"
          class="flex h-[300px] items-center justify-center"
        >
          <a-empty :image="simpleImage" :description="$t('page.analytics.noData')" />
        </div>
        <div v-else class="h-[300px]">
          <AnalyticsVisitsSource :data="statusDistQuery.data.value" />
        </div>
      </a-card>
    </div>

    <!-- 第三行：操作类型分布 + 高频操作用户 Top 5 + 异常登录失败 IP Top 5 -->
    <div class="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-3">
      <a-card
        :title="$t('page.analytics.operationActionDistribution')"
        :body-style="{ padding: '16px' }"
      >
        <div v-if="actionDistQuery.isLoading.value" class="h-[268px]">
          <a-skeleton active :paragraph="{ rows: 6 }" />
        </div>
        <div
          v-else-if="actionDistQuery.isError.value"
          class="flex h-[268px] items-center justify-center"
        >
          <a-empty :description="actionDistQuery.error.value?.message">
            <a-button size="small" type="primary" @click="() => actionDistQuery.refetch()">
              {{ $t('page.analytics.retry') }}
            </a-button>
          </a-empty>
        </div>
        <div
          v-else-if="!hasActionData"
          class="flex h-[268px] items-center justify-center"
        >
          <a-empty :image="simpleImage" :description="$t('page.analytics.noData')" />
        </div>
        <div v-else class="h-[268px]">
          <AnalyticsVisitsData :data="actionDistQuery.data.value" />
        </div>
      </a-card>

      <RankingCard
        :title="$t('page.analytics.topActiveUsers')"
        :items="rankingsQuery.data.value?.activeUsers"
        :loading="rankingsQuery.isLoading.value"
        :error="rankingsQuery.isError.value ? rankingsQuery.error.value : null"
        :on-retry="() => rankingsQuery.refetch()"
        tone="primary"
        show-failed-badge
      />

      <RankingCard
        :title="$t('page.analytics.topFailedIps')"
        :items="rankingsQuery.data.value?.failedLoginIps"
        :loading="rankingsQuery.isLoading.value"
        :error="rankingsQuery.isError.value ? rankingsQuery.error.value : null"
        :on-retry="() => rankingsQuery.refetch()"
        tone="danger"
        mono-label
      />
    </div>

    <!-- 第四行：AI 安全与异常洞察（平台管理员专属，置底不抢首屏重心） -->
    <AnalyticsAiInsights v-if="isPlatformUser" class="mt-4" />
  </div>
</template>
