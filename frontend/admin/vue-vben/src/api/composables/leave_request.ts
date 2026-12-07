import { apiClient } from '#/api/client';
import type { PaginationQuery } from '@go-wind/admin-core';
import type {
  demoservicev1_ApplyLeaveRequest,
  demoservicev1_LeaveRequest,
} from '#/api/generated/admin/service/v1';

/** 分页查询请假申请（M4 工作流示例业务） */
export async function fetchListLeaveRequests(query: PaginationQuery) {
  return apiClient.leaveRequestService.ListLeaveRequests(query.toRawParams());
}

/** 查询请假申请详情 */
export async function fetchLeaveRequest(id: string) {
  return apiClient.leaveRequestService.GetLeaveRequest({ id });
}

/** 提交请假申请（创建单据 + 发起审批；days 服务端按起止日历日算） */
export async function applyLeave(data: Partial<demoservicev1_ApplyLeaveRequest>) {
  return apiClient.leaveRequestService.ApplyLeave(
    data as demoservicev1_ApplyLeaveRequest,
  );
}

/** 撤回申请（仅 PENDING；终态由审批终结回调回写） */
export async function withdrawLeave(id: string) {
  return apiClient.leaveRequestService.WithdrawLeave({ id });
}

/** 删除申请（APPROVED 单据不可删） */
export async function deleteLeaveRequest(id: string) {
  return apiClient.leaveRequestService.DeleteLeaveRequest({ id });
}

export type { demoservicev1_LeaveRequest as LeaveRequest };
