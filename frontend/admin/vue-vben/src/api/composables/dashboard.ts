import type {
  ActionDistributionResponse,
  DashboardOverviewResponse,
  LoginTrendResponse,
  StatusDistributionResponse,
  TopRankingsResponse,
} from '#/api/generated/admin/service/v1';

import { computed, toValue, type MaybeRef } from 'vue';
import { useQuery, type UseQueryOptions } from '@tanstack/vue-query';

import { apiClient } from '#/api/client';

// =====================================================
// 首页分析概览（只读聚合统计）
// =====================================================

// ------------------------------
// 1. 概览统计卡片（含昨日环比与辅助指标）
// ------------------------------
export function useDashboardOverview(
  options?: UseQueryOptions<DashboardOverviewResponse, Error>,
) {
  return useQuery({
    queryKey: ['dashboardOverview'],
    queryFn: () => apiClient.dashboardService.GetOverview({}),
    ...options,
  });
}

// ------------------------------
// 2. 近 N 天登录与操作趋势
// ------------------------------
export function useLoginTrend(
  days: MaybeRef<number>,
  options?: UseQueryOptions<LoginTrendResponse, Error>,
) {
  return useQuery({
    queryKey: computed(() => ['loginTrend', toValue(days)]),
    queryFn: () => apiClient.dashboardService.GetLoginTrend({ days: toValue(days) }),
    ...options,
  });
}

// ------------------------------
// 3. 操作审计按 action 分布（支持时间窗口）
// ------------------------------
export function useOperationActionDistribution(
  days?: MaybeRef<number | undefined>,
  options?: UseQueryOptions<ActionDistributionResponse, Error>,
) {
  return useQuery({
    queryKey: computed(() => ['operationActionDistribution', toValue(days) ?? 'all']),
    queryFn: () => {
      const d = toValue(days);
      return apiClient.dashboardService.GetOperationActionDistribution(
        d && d > 0 ? { days: d } : {},
      );
    },
    ...options,
  });
}

// ------------------------------
// 4. 登录审计按 status 分布（支持时间窗口）
// ------------------------------
export function useLoginStatusDistribution(
  days?: MaybeRef<number | undefined>,
  options?: UseQueryOptions<StatusDistributionResponse, Error>,
) {
  return useQuery({
    queryKey: computed(() => ['loginStatusDistribution', toValue(days) ?? 'all']),
    queryFn: () => {
      const d = toValue(days);
      return apiClient.dashboardService.GetLoginStatusDistribution(
        d && d > 0 ? { days: d } : {},
      );
    },
    ...options,
  });
}

// ------------------------------
// 5. 高频活跃用户与异常登录失败 IP Top N 排行
// ------------------------------
export function useDashboardRankings(
  days: MaybeRef<number>,
  limit = 5,
  options?: UseQueryOptions<TopRankingsResponse, Error>,
) {
  return useQuery({
    queryKey: computed(() => ['dashboardRankings', toValue(days), limit]),
    queryFn: () =>
      apiClient.dashboardService.GetTopRankings({ days: toValue(days), limit }),
    ...options,
  });
}
