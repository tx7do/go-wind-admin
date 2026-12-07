import { useMutation, type UseMutationOptions } from '@tanstack/react-query';
import { apiClient } from '@/api/client';
import { type PaginationQuery, queryClient } from '@go-wind/admin-react';
import type {
  demoservicev1_ApplyLeaveRequest as ApplyLeaveRequest,
  demoservicev1_ApplyLeaveResponse as ApplyLeaveResponse,
  demoservicev1_DeleteLeaveRequestRequest,
  demoservicev1_LeaveRequest as LeaveRequest,
  demoservicev1_WithdrawLeaveRequest,
} from '@/api/generated/admin/service/v1';

/** 非组件上下文取列表（ProTable request） */
export async function fetchListLeaveRequests(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listLeaveRequests', params],
    queryFn: () => apiClient.leaveRequestService.ListLeaveRequests(params.toRawParams()),
    retry: 0,
  });
}

/** 提交请假申请（创建单据 + 发起审批；days 服务端按起止日历日算） */
export function useApplyLeave(
  options?: UseMutationOptions<ApplyLeaveResponse, Error, ApplyLeaveRequest>,
) {
  return useMutation({
    mutationFn: (data) => apiClient.leaveRequestService.ApplyLeave(data),
    ...options,
  });
}

/** 撤回申请（仅 PENDING；终态由审批终结回调回写） */
export function useWithdrawLeave(
  options?: UseMutationOptions<{}, Error, demoservicev1_WithdrawLeaveRequest>,
) {
  return useMutation({
    mutationFn: (req) => apiClient.leaveRequestService.WithdrawLeave(req),
    ...options,
  });
}

/** 删除申请（APPROVED 单据不可删） */
export function useDeleteLeaveRequest(
  options?: UseMutationOptions<{}, Error, demoservicev1_DeleteLeaveRequestRequest>,
) {
  return useMutation({
    mutationFn: (req) => apiClient.leaveRequestService.DeleteLeaveRequest(req),
    ...options,
  });
}

export type { LeaveRequest };
