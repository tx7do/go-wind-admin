import { useRef, useMemo, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import {
  Alert,
  DatePicker,
  Descriptions,
  Drawer,
  Tag,
  Tooltip,
  App,
  Button,
  Form,
  Input,
  Select,
} from 'antd';
import { ListTable, useUserStore } from '@go-wind/admin-react';
import { useTenantImpersonateStore } from '@/stores/tenant-impersonate';
import TableActions from '@/components/common/TableActions';
import {
  DeleteOutlined,
  FileDoneOutlined,
  PlusOutlined,
  UndoOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';
import { PaginationQuery } from '@go-wind/admin-react';
import type {
  demoservicev1_LeaveRequest as LeaveRequest,
  demoservicev1_LeaveStatus as LeaveStatus,
  demoservicev1_LeaveType as LeaveType,
} from '@/api/generated/admin/service/v1';
import {
  fetchListLeaveRequests,
  useApplyLeave,
  useDeleteLeaveRequest,
  useWithdrawLeave,
} from '@/api/hooks/leave-request';
import { toProtoTimestamp } from '@/utils/datetime';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { searchOptionRender } from '@/components/common/searchSubmitter';

/**
 * 请假 demo（M4 工作流示例业务）。
 *
 * 这个页面的意义是示范"业务模块怎么接审批"：前端只做三件事——
 * 提交申请（POST apply，days 由服务端算）、撤回（PENDING）、看状态流转；
 * 审批动作全部发生在审批中心（待办），这里只消费回写后的状态。
 * 后端接线见 leave_request_service.go；租户可在流程设计器里改造
 * 自举的 leave-demo 定义（审批人/节点随意改，页面无需跟着变）。
 */

const LEAVE_TYPES: LeaveType[] = ['PERSONAL', 'ANNUAL', 'SICK', 'COMPENSATORY'];

export default function LeaveDemoPage() {
  const { t } = useTranslation('leave-demo');
  const { message } = App.useApp();
  // 平台全域视图（无代租户 且 用户自身不属于任何租户）：请假是租户业务，
  // 后端对 tid=0 的读写明确拒绝——前端不发请求、锁申请入口并给指引。
  const platformScope =
    useTenantImpersonateStore((s) => !s.tenantId) &&
    !useUserStore((s) => s.isTenantUser());
  const queryClient = useQueryClient();
  const actionRef = useRef<ActionType>(null);

  const [applyOpen, setApplyOpen] = useState(false);
  const [detail, setDetail] = useState<LeaveRequest>();
  const [form] = Form.useForm();

  const invalidate = () => {
    actionRef.current?.reload();
    queryClient.invalidateQueries({ queryKey: ['listLeaveRequests'] });
  };

  const applyMutation = useApplyLeave({
    onSuccess: (resp) => {
      message.success(t('applySuccess', { id: resp.instanceId }));
      setApplyOpen(false);
      form.resetFields();
      invalidate();
    },
    onError: (error: Error) => message.error(error.message || t('applyFailed')),
  });

  const withdrawMutation = useWithdrawLeave({
    onSuccess: () => {
      message.success(t('withdrawSuccess'));
      invalidate();
    },
    onError: (error: Error) => message.error(error.message || t('withdrawFailed')),
  });

  const deleteMutation = useDeleteLeaveRequest({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      invalidate();
    },
    onError: (error: Error) => message.error(error.message || t('deleteFailed')),
  });

  const statusTag = useMemo(
    () =>
      ({
        PENDING: { text: t('status.PENDING'), color: 'processing' },
        APPROVED: { text: t('status.APPROVED'), color: 'success' },
        REJECTED: { text: t('status.REJECTED'), color: 'error' },
        WITHDRAWN: { text: t('status.WITHDRAWN'), color: 'default' },
      }) as Record<LeaveStatus, { text: string; color: string }>,
    [t],
  );

  const columns: ProColumns<LeaveRequest>[] = [
    { title: t('applicant'), dataIndex: 'applicantName', width: 110, ellipsis: true },
    {
      title: t('leaveTypeLabel'),
      dataIndex: 'leaveType',
      width: 100,
      valueEnum: Object.fromEntries(
        LEAVE_TYPES.map((v) => [v, { text: t(`leaveType.${v}`) }]),
      ),
      render: (_, record) => t(`leaveType.${record.leaveType}`),
    },
    {
      title: t('dateRange'),
      width: 210,
      hideInSearch: true,
      render: (_, record) =>
        `${dayjs(record.startDate).format('YYYY-MM-DD')} ~ ${dayjs(record.endDate).format('YYYY-MM-DD')}`,
    },
    { title: t('days'), dataIndex: 'days', width: 80, hideInSearch: true, render: (_, r) => r.days },
    { title: t('reason'), dataIndex: 'reason', ellipsis: true, hideInSearch: true },
    {
      title: t('statusLabel'),
      dataIndex: 'status',
      width: 100,
      valueType: 'select',
      fieldProps: {
        options: (Object.keys(statusTag) as LeaveStatus[]).map((v) => ({
          label: statusTag[v].text,
          value: v,
        })),
      },
      render: (_, record) => {
        const cfg = statusTag[record.status as LeaveStatus] ?? {
          text: record.status,
          color: 'default',
        };
        return <Tag color={cfg.color}>{cfg.text}</Tag>;
      },
    },
    {
      title: t('instanceId'),
      dataIndex: 'instanceId',
      width: 110,
      hideInSearch: true,
      render: (_, record) =>
        record.instanceId ? (
          <Tooltip title={t('instanceIdHint')}>
            <TypographyLink text={record.instanceId} />
          </Tooltip>
        ) : (
          '-'
        ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 170,
      valueType: 'dateTime',
      hideInSearch: true,
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 170,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'detail',
              label: t('detail'),
              icon: <FileDoneOutlined />,
              onClick: () => setDetail(record),
            },
            {
              key: 'withdraw',
              label: t('withdraw'),
              icon: <UndoOutlined />,
              hidden: record.status !== 'PENDING',
              confirm: { title: t('withdrawConfirmTitle') },
              onClick: () =>
                record.id && withdrawMutation.mutate({ id: record.id }),
            },
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              hidden: record.status === 'APPROVED',
              confirm: { title: t('deleteConfirmTitle') },
              onClick: () => record.id && deleteMutation.mutate({ id: record.id }),
            },
          ]}
        />
      ),
    },
  ];

  const submitApply = async () => {
    const values = await form.validateFields();
    applyMutation.mutate({
      leaveType: values.leaveType,
      startDate: toProtoTimestamp(values.startDate),
      endDate: toProtoTimestamp(values.endDate),
      reason: values.reason ?? '',
    });
  };

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      {platformScope && (
        // 平台全域视图（tid=0）看不到租户数据：给可见解释而不是静默空表
        <Alert type="warning" showIcon title={t('workflow:platformScopeHint')} className="mb-2" />
      )}
      <div className="page-container-content flex flex-col">
        <ListTable<LeaveRequest>
          actionRef={actionRef}
          columns={columns}
          rowKey="id"
          search={{ optionRender: searchOptionRender, labelWidth: 'auto', defaultCollapsed: false, collapseRender: false }}
          pagination={{ defaultPageSize: 20, showSizeChanger: true }}
          request={async (params) => {
            if (platformScope) return { data: [], total: 0, success: true };
            const { current, pageSize, ...rest } = params;
            const query = new PaginationQuery({
              paging: { page: current || 1, pageSize: pageSize || 20 },
              formValues: rest,
            });
            const res = await fetchListLeaveRequests(query);
            return { data: res.items || [], total: Number(res.total ?? 0), success: true };
          }}
          toolBarRender={() => [
            <Tooltip key="apply" title={platformScope ? t('workflow:platformScopeHint') : undefined}>
              <Button
                color="primary"
                variant="outlined"
                icon={<PlusOutlined />}
                disabled={platformScope}
                onClick={() => setApplyOpen(true)}
              >
                {t('apply')}
              </Button>
            </Tooltip>,
          ]}
          size="middle"
          bordered
        />
      </div>

      {/* 申请抽屉：days 不让用户填——服务端按日历日算，前端只做预估展示 */}
      <Drawer
        title={t('applyTitle')}
        size={480}
        open={applyOpen}
        destroyOnHidden
        onClose={() => setApplyOpen(false)}
        footer={undefined}
      >
        <Form form={form} layout="vertical" initialValues={{ leaveType: 'ANNUAL' }}>
          <Form.Item name="leaveType" label={t('leaveTypeLabel')} rules={[{ required: true }]}>
            <Select
              options={LEAVE_TYPES.map((v) => ({ label: t(`leaveType.${v}`), value: v }))}
            />
          </Form.Item>
          <Form.Item
            name="startDate"
            label={t('startDate')}
            rules={[{ required: true, message: t('requiredDate') }]}
          >
            <DatePicker style={{ width: '100%' }} allowClear={false} />
          </Form.Item>
          <Form.Item
            name="endDate"
            label={t('endDate')}
            rules={[{ required: true, message: t('requiredDate') }]}
          >
            <DatePicker style={{ width: '100%' }} allowClear={false} />
          </Form.Item>
          <Form.Item label={t('daysPreview')}>
            <DaysPreview form={form} />
          </Form.Item>
          <Form.Item
            name="reason"
            label={t('reason')}
            rules={[{ required: true, message: t('requiredReason') }]}
          >
            <Input.TextArea rows={3} maxLength={512} showCount />
          </Form.Item>
          <Button
            type="primary"
            block
            loading={applyMutation.isPending}
            onClick={submitApply}
          >
            {t('submit')}
          </Button>
        </Form>
      </Drawer>

      {/* 详情抽屉：单据快照 + 审批实例 ID（进度去审批中心看待办/已办） */}
      <Drawer
        title={t('detailTitle')}
        size={480}
        open={!!detail}
        destroyOnHidden
        onClose={() => setDetail(undefined)}
      >
        {detail && (
          <Descriptions column={1} size="small" bordered>
            <Descriptions.Item label={t('applicant')}>{detail.applicantName || '-'}</Descriptions.Item>
            <Descriptions.Item label={t('leaveTypeLabel')}>
              {t(`leaveType.${detail.leaveType}`)}
            </Descriptions.Item>
            <Descriptions.Item label={t('dateRange')}>
              {dayjs(detail.startDate).format('YYYY-MM-DD')} ~ {dayjs(detail.endDate).format('YYYY-MM-DD')}
            </Descriptions.Item>
            <Descriptions.Item label={t('days')}>{detail.days}</Descriptions.Item>
            <Descriptions.Item label={t('reason')}>{detail.reason || '-'}</Descriptions.Item>
            <Descriptions.Item label={t('status')}>
              <Tag color={statusTag[detail.status as LeaveStatus]?.color}>
                {statusTag[detail.status as LeaveStatus]?.text}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label={t('instanceId')}>
              {detail.instanceId || '-'}
            </Descriptions.Item>
            <Descriptions.Item label={t('createdAt')}>
              {dayjs(detail.createdAt).format('YYYY-MM-DD HH:mm:ss')}
            </Descriptions.Item>
          </Descriptions>
        )}
      </Drawer>
    </ContentContainer>
  );
}

/** 起止日期变化时的天数预估（纯展示；真值以服务端计算为准） */
function DaysPreview({ form }: { form: ReturnType<typeof Form.useForm>[0] }) {
  const { t } = useTranslation('leave-demo');
  const start = Form.useWatch('startDate', form);
  const end = Form.useWatch('endDate', form);
  const days = useMemo(() => {
    if (!start || !end) return null;
    const s = dayjs(start).startOf('day');
    const e = dayjs(end).startOf('day');
    if (e.isBefore(s)) return null;
    return e.diff(s, 'day') + 1;
  }, [start, end]);

  return <span>{days === null ? '-' : t('daysValue', { days })}</span>;
}

function TypographyLink({ text }: { text?: string }) {
  if (!text) return '-';
  return (
    <span style={{ fontFamily: 'monospace' }} title={text}>
      #{text}
    </span>
  );
}
