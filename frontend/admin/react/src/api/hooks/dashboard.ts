import type {
  ActionDistributionResponse,
  DashboardOverviewResponse,
  LoginTrendResponse,
  StatusDistributionResponse,
  TopRankingsResponse,
} from '@/api/generated/admin/service/v1';
import { useQuery, type UseQueryOptions } from '@tanstack/react-query';

import { apiClient } from '@/api/client';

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
  days: number,
  options?: UseQueryOptions<LoginTrendResponse, Error>,
) {
  return useQuery({
    queryKey: ['loginTrend', days],
    queryFn: () => apiClient.dashboardService.GetLoginTrend({ days }),
    ...options,
  });
}

// ------------------------------
// 3. 操作审计按 action 分布（支持时间窗口）
// ------------------------------
export function useOperationActionDistribution(
  days?: number,
  options?: UseQueryOptions<ActionDistributionResponse, Error>,
) {
  return useQuery({
    queryKey: ['operationActionDistribution', days ?? 'all'],
    queryFn: () =>
      apiClient.dashboardService.GetOperationActionDistribution(
        days && days > 0 ? { days } : {},
      ),
    ...options,
  });
}

// ------------------------------
// 4. 登录审计按 status 分布（支持时间窗口）
// ------------------------------
export function useLoginStatusDistribution(
  days?: number,
  options?: UseQueryOptions<StatusDistributionResponse, Error>,
) {
  return useQuery({
    queryKey: ['loginStatusDistribution', days ?? 'all'],
    queryFn: () =>
      apiClient.dashboardService.GetLoginStatusDistribution(
        days && days > 0 ? { days } : {},
      ),
    ...options,
  });
}

// ------------------------------
// 5. 高频活跃用户与异常登录失败 IP Top N 排行
// ------------------------------
export function useDashboardRankings(
  days: number,
  limit = 5,
  options?: UseQueryOptions<TopRankingsResponse, Error>,
) {
  return useQuery({
    queryKey: ['dashboardRankings', days, limit],
    queryFn: () => apiClient.dashboardService.GetTopRankings({ days, limit }),
    ...options,
  });
}
