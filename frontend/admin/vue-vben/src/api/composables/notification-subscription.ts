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
} from '#/api/generated/admin/service/v1';
import type { PaginationQuery } from '@go-wind/admin-core';

import { computed } from 'vue';

import { i18n } from '@vben/locales';

import { useMutation, type UseMutationOptions } from '@tanstack/vue-query';

import { apiClient } from '#/api/client';
import { queryClient } from '#/plugins/vue-query';

const t = i18n.global.t;

// ==============================
// 通知订阅（租户级事件收件人补充名单）
//
// 与路由规则的分工：规则表（平台级）答"事件走哪个渠道"，订阅（租户级）答
// "这个事件额外通知谁"。事件发生时除默认投递外，逐订阅行、逐收件人再投一份；
// 删掉订阅行只是回到默认投递，不影响任何既有链路（fail-open）。
// ==============================

const LIST_KEY = 'listNotificationSubscriptions';

/**
 * 更新掩码固定这六列：event_type 刻意不进掩码——换事件类型等于换一份名单，
 * 删旧建新才说得清（所以编辑态里那一栏也是禁用的）。
 */
export const NOTIFICATION_SUBSCRIPTION_UPDATE_MASK =
  'channel,userIds,emails,channelId,isEnabled,remark';

export async function fetchListNotificationSubscriptions(
  params: PaginationQuery,
): Promise<notificationservicev1_ListNotificationSubscriptionResponse> {
  return queryClient.fetchQuery({
    queryKey: [LIST_KEY, params],
    queryFn: () =>
      apiClient.notificationSubscriptionService.ListNotificationSubscription(
        params.toRawParams(),
      ),
    staleTime: 0,
    retry: 0,
  });
}

export function useCreateNotificationSubscription(
  options?: UseMutationOptions<
    notificationservicev1_NotificationSubscription,
    Error,
    notificationservicev1_CreateNotificationSubscriptionRequest
  >,
) {
  return useMutation({
    mutationFn: (req: notificationservicev1_CreateNotificationSubscriptionRequest) =>
      apiClient.notificationSubscriptionService.CreateNotificationSubscription(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [LIST_KEY] });
    },
    ...options,
  });
}

/**
 * 更新只带固定掩码（NOTIFICATION_SUBSCRIPTION_UPDATE_MASK），不接受"按变化字段生成"：
 * 掩码里少了哪一列，那一列就悄悄改不动，而订阅页的表单本来就一次提交整行。
 */
export function useUpdateNotificationSubscription(
  options?: UseMutationOptions<
    {},
    Error,
    notificationservicev1_UpdateNotificationSubscriptionRequest
  >,
) {
  return useMutation({
    mutationFn: (req: notificationservicev1_UpdateNotificationSubscriptionRequest) =>
      apiClient.notificationSubscriptionService.UpdateNotificationSubscription(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [LIST_KEY] });
    },
    ...options,
  });
}

export function useDeleteNotificationSubscription(
  options?: UseMutationOptions<
    {},
    Error,
    notificationservicev1_DeleteNotificationSubscriptionRequest
  >,
) {
  return useMutation({
    mutationFn: (req: notificationservicev1_DeleteNotificationSubscriptionRequest) =>
      apiClient.notificationSubscriptionService.DeleteNotificationSubscription(req),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [LIST_KEY] });
    },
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
  >,
) {
  return useMutation({
    mutationFn: (req: notificationservicev1_TestDispatchSubscriptionRequest) =>
      apiClient.notificationSubscriptionService.TestDispatchNotificationSubscription(req),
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
  'MONITOR_ALERT',
  'INTERNAL_MESSAGE',
  'PLAN_EXPIRING',
  'QUOTA_EXCEEDED',
];

/** 订阅可选渠道：受众三档各对应一种渠道，收窄口径与告警规则一致 */
const SUBSCRIPTION_CHANNEL_KEYS: notificationservicev1_Channel[] = [
  'INTERNAL',
  'EMAIL',
  'WEBHOOK',
];

export const notificationSubscriptionEventTypeList = computed(() =>
  SUBSCRIBABLE_EVENT_KEYS.map((value) => ({
    label: t(`page.notificationSubscription.eventTypeMap.${value}`),
    value,
  })),
);

export const notificationSubscriptionChannelOptionList = computed(() =>
  SUBSCRIPTION_CHANNEL_KEYS.map((value) => ({
    label: t(`page.notificationSubscription.channelMap.${value}`),
    value,
  })),
);

export function notificationSubscriptionEventTypeToName(
  eventType?: notificationservicev1_EventType,
) {
  if (!eventType) return '';
  const matched = notificationSubscriptionEventTypeList.value.find(
    (item) => item.value === eventType,
  );
  return matched ? matched.label : eventType;
}

export function notificationSubscriptionChannelToName(
  channel?: notificationservicev1_Channel,
) {
  if (!channel) return '';
  const matched = notificationSubscriptionChannelOptionList.value.find(
    (item) => item.value === channel,
  );
  return matched ? matched.label : channel;
}

/** 渠道色：antd 预设色与 react 端 CHANNEL_COLORS 对齐 */
const SUBSCRIPTION_CHANNEL_COLOR_MAP: Record<string, string> = {
  INTERNAL: 'cyan',
  EMAIL: 'blue',
  WEBHOOK: 'purple',
  DEFAULT: 'default',
};

export function notificationSubscriptionChannelToColor(
  channel?: notificationservicev1_Channel,
) {
  return (
    SUBSCRIPTION_CHANNEL_COLOR_MAP[channel as string] ||
    SUBSCRIPTION_CHANNEL_COLOR_MAP.DEFAULT
  );
}

const ENABLED_COLOR_MAP: Record<string, string> = {
  true: 'success',
  false: 'default',
};

export function notificationSubscriptionEnabledToColor(enabled?: boolean) {
  return ENABLED_COLOR_MAP[String(!!enabled)] || 'default';
}

export function notificationSubscriptionEnabledToName(enabled?: boolean) {
  return !!enabled
    ? t('page.notificationSubscription.enabledOn')
    : t('page.notificationSubscription.enabledOff');
}
