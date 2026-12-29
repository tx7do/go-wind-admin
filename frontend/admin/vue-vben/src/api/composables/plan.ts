import type {
  identityservicev1_BusinessModule,
  identityservicev1_DeletePlanQuotaRequest,
  identityservicev1_DeletePlanRequest,
  identityservicev1_DeletePlanModuleRequest,
  identityservicev1_GetPlanRequest,
  identityservicev1_ListPlanQuotaResponse,
  identityservicev1_ListPlanResponse,
  identityservicev1_ListPlanModuleResponse,
  identityservicev1_Plan,
  identityservicev1_PlanModule,
  identityservicev1_PlanQuota,
} from '#/api/generated/admin/service/v1';

import { computed, ref } from 'vue';

import { i18n } from '@vben/locales';

import {
  useMutation,
  type UseMutationOptions,
  useQuery,
  type UseQueryOptions,
} from '@tanstack/vue-query';

import { apiClient } from '#/api/client';
import { queryClient } from '#/plugins/vue-query';
import { makeUpdateMask, type PaginationQuery } from '@go-wind/admin-core';

const t = i18n.global.t;

// ==============================
// 套餐管理
// ==============================

export function useListPlans(
  query: PaginationQuery,
  options?: UseQueryOptions<identityservicev1_ListPlanResponse, Error>,
) {
  return useQuery({
    queryKey: ['listPlans', query],
    queryFn: () => apiClient.planService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListPlans(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listPlans', params],
    queryFn: () => apiClient.planService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useGetPlan(
  req: identityservicev1_GetPlanRequest,
  options?: UseQueryOptions<identityservicev1_Plan, Error>,
) {
  return useQuery({
    queryKey: ['getPlan', req],
    queryFn: () => apiClient.planService.Get(req),
    ...options,
  });
}

export function useCreatePlan(
  options?: UseMutationOptions<object, Error, Record<string, any>>,
) {
  return useMutation({
    mutationFn: (values) =>
      apiClient.planService.Create({ data: { ...values } as identityservicev1_Plan }),
    ...options,
  });
}

export function useUpdatePlan(
  options?: UseMutationOptions<
    object,
    Error,
    { id: string; values: Record<string, any> }
  >,
) {
  return useMutation({
    mutationFn: ({ id, values }: { id: string; values: Record<string, any> }) =>
      apiClient.planService.Update({
        id,
        data: {
          ...values,
        },
        updateMask: makeUpdateMask(Object.keys(values ?? [])),
      }),
    ...options,
  });
}

export function useDeletePlan(
  options?: UseMutationOptions<
    object,
    Error,
    identityservicev1_DeletePlanRequest
  >,
) {
  return useMutation({
    mutationFn: (req) => apiClient.planService.Delete(req),
    ...options,
  });
}

// ==============================
// 套餐配额管理
// ==============================

export function useListPlanQuotas(
  query: PaginationQuery,
  options?: UseQueryOptions<identityservicev1_ListPlanQuotaResponse, Error>,
) {
  return useQuery({
    queryKey: ['listPlanQuotas', query],
    queryFn: () => apiClient.planQuotaService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListPlanQuotas(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listPlanQuotas', params],
    queryFn: () => apiClient.planQuotaService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useCreatePlanQuota(
  options?: UseMutationOptions<object, Error, Record<string, any>>,
) {
  return useMutation({
    mutationFn: (values) =>
      apiClient.planQuotaService.Create({ data: { ...values } as identityservicev1_PlanQuota }),
    ...options,
  });
}

export function useUpdatePlanQuota(
  options?: UseMutationOptions<
    object,
    Error,
    { id: string; values: Record<string, any> }
  >,
) {
  return useMutation({
    mutationFn: ({ id, values }: { id: string; values: Record<string, any> }) =>
      apiClient.planQuotaService.Update({
        id,
        data: {
          ...values,
        },
        updateMask: makeUpdateMask(Object.keys(values ?? [])),
      }),
    ...options,
  });
}

export function useDeletePlanQuota(
  options?: UseMutationOptions<
    object,
    Error,
    identityservicev1_DeletePlanQuotaRequest
  >,
) {
  return useMutation({
    mutationFn: (req) => apiClient.planQuotaService.Delete(req),
    ...options,
  });
}

// ==============================
// 套餐模块白名单管理
// ==============================

export function useListPlanModules(
  query: PaginationQuery,
  options?: UseQueryOptions<identityservicev1_ListPlanModuleResponse, Error>,
) {
  return useQuery({
    queryKey: ['listPlanModules', query],
    queryFn: () => apiClient.planModuleService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListPlanModules(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listPlanModules', params],
    queryFn: () => apiClient.planModuleService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useCreatePlanModule(
  options?: UseMutationOptions<object, Error, identityservicev1_PlanModule>,
) {
  return useMutation({
    mutationFn: (data) =>
      apiClient.planModuleService.Create({ data } as any),
    ...options,
  });
}

export function useDeletePlanModule(
  options?: UseMutationOptions<
    object,
    Error,
    identityservicev1_DeletePlanModuleRequest
  >,
) {
  return useMutation({
    mutationFn: (req) => apiClient.planModuleService.Delete(req),
    ...options,
  });
}

// ==============================
// 套餐枚举与工具函数
// ==============================

// 内置模块回退列表：业务模块注册表 RPC 尚未返回（或失败）时使用
const BUILTIN_MODULE_CODES = [
  'DASHBOARD',
  'OPM',
  'SYSTEM',
  'DICT',
  'TENANT',
  'PERMISSION',
  'LOG',
  'INTERNAL_MESSAGE',
  'FILE',
  'TASK',
  'WORKFLOW',
  'AI',
  'PRINT',
];

// 业务模块注册表缓存（issue #29）：套餐白名单下拉由 ListBusinessModules 驱动，
// 缺展示名时回退显示 code。
const businessModuleRegistry = ref<identityservicev1_BusinessModule[]>([]);
let businessModulesRequest: Promise<void> | null = null;

export async function fetchBusinessModules() {
  if (!businessModulesRequest) {
    businessModulesRequest = apiClient.planModuleService
      .ListBusinessModules({} as any)
      .then((resp) => {
        businessModuleRegistry.value = resp?.items ?? [];
      })
      .catch(() => {
        businessModulesRequest = null; // 失败不缓存，下次打开重试
      });
  }
  return businessModulesRequest;
}

export const planModuleList = computed(() => {
  const items = businessModuleRegistry.value.filter(
    (m) => !!m.code && (m.status ?? 'ON') !== 'OFF',
  );
  if (items.length > 0) {
    return items.map((m) => ({
      value: m.code as string,
      label: m.name || (m.code as string),
    }));
  }
  return BUILTIN_MODULE_CODES.map((code) => ({
    value: code,
    label: t(`enum.module.${code}`),
  }));
});

export const planVersionList = computed(() => [
  { value: 'FREE', label: t('enum.plan.version.FREE') },
  { value: 'STANDARD', label: t('enum.plan.version.STANDARD') },
  { value: 'ENTERPRISE', label: t('enum.plan.version.ENTERPRISE') },
]);

export function planVersionToName(version: string) {
  const values = planVersionList.value;
  const matchedItem = values.find((item) => item.value === version);
  return matchedItem ? matchedItem.label : '';
}

// 版本分类色使用 antd 预设调色板名（由主题 token 驱动，亮/暗自动切换）。
const PLAN_VERSION_COLOR_MAP: Record<
  string,
  'blue' | 'purple' | 'orange' | 'default'
> = {
  FREE: 'blue',
  STANDARD: 'purple',
  ENTERPRISE: 'orange',
  DEFAULT: 'default',
};

export function planVersionToColor(
  version: string,
): 'blue' | 'orange' | 'purple' | 'default' {
  return PLAN_VERSION_COLOR_MAP[version as string] ?? 'default';
}

export const planExpiryPolicyList = computed(() => [
  { value: 'BLOCK_LOGIN', label: t('enum.plan.expiryPolicy.BLOCK_LOGIN') },
  { value: 'FREEZE', label: t('enum.plan.expiryPolicy.FREEZE') },
  { value: 'READONLY', label: t('enum.plan.expiryPolicy.READONLY') },
]);

export function planExpiryPolicyToName(expiryPolicy: string) {
  const values = planExpiryPolicyList.value;
  const matchedItem = values.find((item) => item.value === expiryPolicy);
  return matchedItem ? matchedItem.label : '';
}

// 到期处置策略色使用 antd 预设状态名（由主题 token 驱动）。
// 语义：FREEZE=warning，BLOCK_LOGIN/READONLY/default=default。
const PLAN_EXPIRY_POLICY_COLOR_MAP: Record<
  string,
  'warning' | 'default'
> = {
  FREEZE: 'warning',
  DEFAULT: 'default',
};

export function planExpiryPolicyToColor(
  expiryPolicy: string,
): 'default' | 'warning' {
  return (
    PLAN_EXPIRY_POLICY_COLOR_MAP[expiryPolicy as string] ?? 'default'
  );
}

export const planQuotaTypeList = computed(() => [
  {
    value: 'USER_LIMIT',
    label: t('enum.plan.quotaType.USER_LIMIT'),
  },
  {
    value: 'STORAGE',
    label: t('enum.plan.quotaType.STORAGE'),
  },
  {
    value: 'API_CALL',
    label: t('enum.plan.quotaType.API_CALL'),
  },
  {
    value: 'AI_TOKENS',
    label: t('enum.plan.quotaType.AI_TOKENS'),
  },
]);

export function planQuotaTypeToName(quotaType: string) {
  const values = planQuotaTypeList.value;
  const matchedItem = values.find((item) => item.value === quotaType);
  return matchedItem ? matchedItem.label : '';
}
