import { computed, ref } from "vue";
import type { TagType } from "./shared";
import {
  useMutation,
  useQuery,
  type UseMutationOptions,
  type UseQueryOptions,
} from "@tanstack/vue-query";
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
  identityservicev1_PlanQuota,
  identityservicev1_PlanModule,
  identityservicev1_Plan_ExpiryPolicy as Plan_ExpiryPolicy,
  identityservicev1_Plan_Version as Plan_Version,
  identityservicev1_PlanQuota_QuotaType as PlanQuota_QuotaType,
} from "@/api/generated/admin/service/v1";
import { makeUpdateMask, type PaginationQuery } from "@go-wind/admin-core";
import { apiClient } from "@/api/client";
import { queryClient } from "@/plugins/vue-query";
import { i18n } from "@go-wind/admin-element";

const t = i18n.global.t;

// ==============================
// 套餐管理
// ==============================

export function useListPlans(
  query: PaginationQuery,
  options?: UseQueryOptions<identityservicev1_ListPlanResponse, Error>
) {
  return useQuery({
    queryKey: ["listPlans", query],
    queryFn: () => apiClient.planService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListPlans(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ["listPlans", params],
    queryFn: () => apiClient.planService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useGetPlan(
  req: identityservicev1_GetPlanRequest,
  options?: UseQueryOptions<identityservicev1_Plan, Error>
) {
  return useQuery({
    queryKey: ["getPlan", req],
    queryFn: () => apiClient.planService.Get(req),
    ...options,
  });
}

export function useCreatePlan(options?: UseMutationOptions<{}, Error, Record<string, any>>) {
  return useMutation({
    mutationFn: (values) => apiClient.planService.Create({ data: { ...values } as any }),
    ...options,
  });
}

export function useUpdatePlan(
  options?: UseMutationOptions<{}, Error, { id: string; values: Record<string, any> }>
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
  options?: UseMutationOptions<{}, Error, identityservicev1_DeletePlanRequest>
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
  options?: UseQueryOptions<identityservicev1_ListPlanQuotaResponse, Error>
) {
  return useQuery({
    queryKey: ["listPlanQuotas", query],
    queryFn: () => apiClient.planQuotaService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListPlanQuotas(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ["listPlanQuotas", params],
    queryFn: () => apiClient.planQuotaService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useCreatePlanQuota(options?: UseMutationOptions<{}, Error, Record<string, any>>) {
  return useMutation({
    mutationFn: (values) => apiClient.planQuotaService.Create({ data: { ...values } as any }),
    ...options,
  });
}

export function useUpdatePlanQuota(
  options?: UseMutationOptions<{}, Error, { id: string; values: Record<string, any> }>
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
  options?: UseMutationOptions<{}, Error, identityservicev1_DeletePlanQuotaRequest>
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
  options?: UseQueryOptions<identityservicev1_ListPlanModuleResponse, Error>
) {
  return useQuery({
    queryKey: ["listPlanModules", query],
    queryFn: () => apiClient.planModuleService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListPlanModules(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ["listPlanModules", params],
    queryFn: () => apiClient.planModuleService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useCreatePlanModule(
  options?: UseMutationOptions<{}, Error, identityservicev1_PlanModule>
) {
  return useMutation({
    mutationFn: (data) => apiClient.planModuleService.Create({ data } as any),
    ...options,
  });
}

export function useDeletePlanModule(
  options?: UseMutationOptions<{}, Error, identityservicev1_DeletePlanModuleRequest>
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
  "DASHBOARD",
  "OPM",
  "SYSTEM",
  "DICT",
  "TENANT",
  "PERMISSION",
  "LOG",
  "INTERNAL_MESSAGE",
  "FILE",
  "TASK",
  "WORKFLOW",
  "AI",
  "PRINT",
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
    (m) => !!m.code && (m.status ?? "ON") !== "OFF"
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
  { value: "FREE", label: t("enum.plan.version.FREE") },
  { value: "STANDARD", label: t("enum.plan.version.STANDARD") },
  { value: "ENTERPRISE", label: t("enum.plan.version.ENTERPRISE") },
  { value: "PLAN_VERSION_UNSPECIFIED", label: t("enum.plan.version.PLAN_VERSION_UNSPECIFIED") },
]);

export function planVersionToName(version: Plan_Version) {
  const values = planVersionList.value;
  const matchedItem = values.find((item) => item.value === version);
  return matchedItem ? matchedItem.label : "";
}

export function planVersionToType(version: Plan_Version): TagType {
  switch (version) {
    case "ENTERPRISE":
      return "warning";
    case "STANDARD":
      return "primary";
    case "FREE":
      return "info";
    default:
      return "info";
  }
}

export const planExpiryPolicyList = computed(() => [
  { value: "BLOCK_LOGIN", label: t("enum.plan.expiryPolicy.BLOCK_LOGIN") },
  { value: "FREEZE", label: t("enum.plan.expiryPolicy.FREEZE") },
  { value: "READONLY", label: t("enum.plan.expiryPolicy.READONLY") },
  {
    value: "PLAN_EXPIRY_POLICY_UNSPECIFIED",
    label: t("enum.plan.expiryPolicy.PLAN_EXPIRY_POLICY_UNSPECIFIED"),
  },
]);

export function planExpiryPolicyToName(expiryPolicy: Plan_ExpiryPolicy) {
  const values = planExpiryPolicyList.value;
  const matchedItem = values.find((item) => item.value === expiryPolicy);
  return matchedItem ? matchedItem.label : "";
}

export function planExpiryPolicyToType(expiryPolicy: Plan_ExpiryPolicy): TagType {
  switch (expiryPolicy) {
    case "BLOCK_LOGIN":
      return "danger";
    case "FREEZE":
      return "warning";
    case "READONLY":
      return "primary";
    default:
      return "info";
  }
}

export const planQuotaTypeList = computed(() => [
  { value: "USER_LIMIT", label: t("enum.plan.quotaType.USER_LIMIT") },
  { value: "STORAGE", label: t("enum.plan.quotaType.STORAGE") },
  { value: "API_CALL", label: t("enum.plan.quotaType.API_CALL") },
  { value: "AI_TOKENS", label: t("enum.plan.quotaType.AI_TOKENS") },
]);

export function planQuotaTypeToName(quotaType: PlanQuota_QuotaType) {
  const values = planQuotaTypeList.value;
  const matchedItem = values.find((item) => item.value === quotaType);
  return matchedItem ? matchedItem.label : "";
}

export function planQuotaTypeToType(quotaType: PlanQuota_QuotaType): TagType {
  switch (quotaType) {
    case "API_CALL":
      return "warning";
    case "STORAGE":
      return "primary";
    case "USER_LIMIT":
      return "success";
    default:
      return "info";
  }
}
