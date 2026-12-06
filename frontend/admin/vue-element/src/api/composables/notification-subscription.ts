import { computed } from "vue";
import type { TagType } from "./shared";
import { useMutation, type UseMutationOptions } from "@tanstack/vue-query";
import type {
  notificationservicev1_Channel,
  notificationservicev1_CreateNotificationSubscriptionRequest,
  notificationservicev1_DeleteNotificationSubscriptionRequest,
  notificationservicev1_EventType,
  notificationservicev1_ListNotificationSubscriptionResponse,
  notificationservicev1_NotificationSubscription,
  notificationservicev1_TestDispatchSubscriptionRequest,
  notificationservicev1_TestDispatchSubscriptionResponse,
  notificationservicev1_UpdateNotificationSubscriptionRequest,
} from "@/api/generated/admin/service/v1";
import type { PaginationQuery } from "@go-wind/admin-core";
import { apiClient } from "@/api/client";
import { queryClient } from "@/plugins/vue-query";
import { i18n } from "@go-wind/admin-element";

const t = i18n.global.t;

// ==============================
// 通知订阅（租户级事件收件人补充名单）
// ==============================
//
// 与路由规则的分工：规则表（平台级）答"事件走哪个渠道"，订阅（租户级）答
// "这个事件额外通知谁"。事件发生时除默认投递外，逐订阅行、逐收件人再投一份；
// 删掉订阅行只是回到默认投递，不影响任何既有链路（fail-open）。

const LIST_KEY = "listNotificationSubscriptions";

/**
 * 更新掩码固定列举业务字段：event_type 刻意不进掩码——换事件类型等于换一份名单，
 * 删旧建新才说得清（与 react 基准一致）。
 */
const UPDATE_MASK = "channel,userIds,emails,channelId,isEnabled,remark";

/** 分页查询订阅（非 Hook，列表页 listAction 手动调用） */
export async function fetchListNotificationSubscriptions(
  params: PaginationQuery
): Promise<notificationservicev1_ListNotificationSubscriptionResponse> {
  return queryClient.fetchQuery({
    queryKey: [LIST_KEY, params],
    queryFn: () => apiClient.notificationSubscriptionService.ListNotificationSubscription(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

/** 创建订阅：CRUD 请求体必须包 { data: {...} } */
export function useCreateNotificationSubscription(
  options?: UseMutationOptions<
    notificationservicev1_NotificationSubscription,
    Error,
    notificationservicev1_CreateNotificationSubscriptionRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.notificationSubscriptionService.CreateNotificationSubscription(req),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: [LIST_KEY] }),
    ...options,
  });
}

/** 更新订阅：掩码在 composable 内固定（不含 eventType），调用方无从改坏它 */
export function useUpdateNotificationSubscription(
  options?: UseMutationOptions<
    {},
    Error,
    { id: string; data: notificationservicev1_NotificationSubscription }
  >
) {
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: notificationservicev1_NotificationSubscription }) =>
      apiClient.notificationSubscriptionService.UpdateNotificationSubscription({
        id,
        data,
        updateMask: UPDATE_MASK,
      }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: [LIST_KEY] }),
    ...options,
  });
}

/** 删除订阅 */
export function useDeleteNotificationSubscription(
  options?: UseMutationOptions<{}, Error, notificationservicev1_DeleteNotificationSubscriptionRequest>
) {
  return useMutation({
    mutationFn: (req) => apiClient.notificationSubscriptionService.DeleteNotificationSubscription(req),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: [LIST_KEY] }),
    ...options,
  });
}

/**
 * 测试投递：按这条订阅的受众当场走一遍扇出链（逐收件人落台账）。
 *
 * 这是 body:"*" 的自定义 RPC，收**扁平**请求体 { id, title, content }：多包一层 { data }
 * 会被 protojson 当未知字段丢掉，接口照样 200、字段全为空。
 */
export function useTestDispatchNotificationSubscription(
  options?: UseMutationOptions<
    notificationservicev1_TestDispatchSubscriptionResponse,
    Error,
    notificationservicev1_TestDispatchSubscriptionRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.notificationSubscriptionService.TestDispatchNotificationSubscription(req),
    ...options,
  });
}

// ==============================
// 订阅枚举与工具函数
// ==============================

// 事件白名单与后端 subscribableEventTypes 对齐：监控告警 + 站内信广播（仅平台级
// 广播触发，后端拒绝 INTERNAL 渠道）+ 套餐到期/配额水位（租户级事件，随水位扫描
// 每日定向扇出，仅租户管理员可配）。
// 后续事件接入 = 后端白名单加值 + 这里加一项 + 翻译加一个 key，三处一起改。
const SUBSCRIBABLE_EVENT_KEYS: notificationservicev1_EventType[] = [
  "MONITOR_ALERT",
  "INTERNAL_MESSAGE",
  "PLAN_EXPIRING",
  "QUOTA_EXCEEDED",
];

/** 订阅可选渠道：受众三档各对应一种渠道，收窄口径与告警规则一致 */
const SUBSCRIPTION_CHANNEL_KEYS: notificationservicev1_Channel[] = ["INTERNAL", "EMAIL", "WEBHOOK"];

/** 业务事件选项（搜索与表单共用，同一套白名单） */
export const notificationSubscriptionEventTypeList = computed(() =>
  SUBSCRIBABLE_EVENT_KEYS.map((value) => ({
    value,
    label: t(`enum.notificationSubscription.eventType.${value}`)
  }))
);

/** 渠道选项（搜索与表单下拉共用） */
export const notificationSubscriptionChannelList = computed(() =>
  SUBSCRIPTION_CHANNEL_KEYS.map((value) => ({
    value,
    label: t(`enum.notificationSubscription.channel.${value}`)
  }))
);

export function notificationSubscriptionEventTypeToName(eventType?: notificationservicev1_EventType) {
  if (!eventType) return "";
  const matched = notificationSubscriptionEventTypeList.value.find((item) => item.value === eventType);
  return matched ? matched.label : eventType;
}

export function notificationSubscriptionChannelToName(channel?: notificationservicev1_Channel) {
  if (!channel) return "";
  const matched = notificationSubscriptionChannelList.value.find((item) => item.value === channel);
  return matched ? matched.label : channel;
}

/** 渠道色：Element Plus 无 purple/cyan 语义色，按 info/warning 归入现有色板（与规则页同口径） */
const SUBSCRIPTION_CHANNEL_TAG_TYPE_MAP: Record<string, TagType> = {
  INTERNAL: "warning",
  EMAIL: "primary",
  WEBHOOK: "info",
  DEFAULT: "info"
};

export function notificationSubscriptionChannelToType(channel: notificationservicev1_Channel): TagType {
  return (
    SUBSCRIPTION_CHANNEL_TAG_TYPE_MAP[channel as string] ||
    SUBSCRIPTION_CHANNEL_TAG_TYPE_MAP.DEFAULT
  );
}
