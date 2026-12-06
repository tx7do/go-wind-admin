import {
  useMutation,
  useQueryClient,
  type UseMutationOptions,
} from '@tanstack/react-query';
import {
  type notificationservicev1_CreateNotificationSubscriptionRequest,
  type notificationservicev1_DeleteNotificationSubscriptionRequest,
  type notificationservicev1_ListNotificationSubscriptionResponse,
  type notificationservicev1_NotificationSubscription,
  type notificationservicev1_TestDispatchSubscriptionRequest,
  type notificationservicev1_TestDispatchSubscriptionResponse,
  type notificationservicev1_UpdateNotificationSubscriptionRequest,
} from '@/api/generated/admin/service/v1';
import { type PaginationQuery, queryClient } from '@go-wind/admin-react';
import { apiClient } from '@/api/client';

// ==============================
// 通知订阅（租户级事件收件人补充名单）
// ==============================

const LIST_KEY = 'listNotificationSubscriptions';

export function fetchListNotificationSubscriptions(
  query: PaginationQuery,
): Promise<notificationservicev1_ListNotificationSubscriptionResponse> {
  return queryClient.fetchQuery({
    queryKey: [LIST_KEY, query],
    queryFn: () => apiClient.notificationSubscriptionService.ListNotificationSubscription(query.toRawParams()),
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
  const queryClientRef = useQueryClient();
  return useMutation({
    mutationFn: (req) => apiClient.notificationSubscriptionService.CreateNotificationSubscription(req),
    onSuccess: () => queryClientRef.invalidateQueries({ queryKey: [LIST_KEY] }),
    ...options,
  });
}

export function useUpdateNotificationSubscription(
  options?: UseMutationOptions<{}, Error, notificationservicev1_UpdateNotificationSubscriptionRequest>,
) {
  const queryClientRef = useQueryClient();
  return useMutation({
    mutationFn: (req) => apiClient.notificationSubscriptionService.UpdateNotificationSubscription(req),
    onSuccess: () => queryClientRef.invalidateQueries({ queryKey: [LIST_KEY] }),
    ...options,
  });
}

export function useDeleteNotificationSubscription(
  options?: UseMutationOptions<{}, Error, notificationservicev1_DeleteNotificationSubscriptionRequest>,
) {
  const queryClientRef = useQueryClient();
  return useMutation({
    mutationFn: (req) => apiClient.notificationSubscriptionService.DeleteNotificationSubscription(req),
    onSuccess: () => queryClientRef.invalidateQueries({ queryKey: [LIST_KEY] }),
    ...options,
  });
}

/**
 * 测试投递：按这条订阅的受众当场走一遍扇出链（逐收件人落台账）。
 *
 * 回的是全部台账 ID（受众几人就几条），页面按条数如实报"已投给 N 个收件人"。
 */
export function useTestDispatchNotificationSubscription(
  options?: UseMutationOptions<
    notificationservicev1_TestDispatchSubscriptionResponse,
    Error,
    notificationservicev1_TestDispatchSubscriptionRequest
  >,
) {
  return useMutation({
    mutationFn: (req) => apiClient.notificationSubscriptionService.TestDispatchNotificationSubscription(req),
    ...options,
  });
}
