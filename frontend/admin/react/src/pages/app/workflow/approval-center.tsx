import { useEffect, useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { ListTable, useI18n, useUserStore } from '@go-wind/admin-react';
import { Alert, App, Button, Drawer, Form, Input, InputNumber, Modal, Space, Tabs, Tag, Timeline, Tooltip } from 'antd';
import { AuditOutlined, CheckCircleOutlined, CloseCircleOutlined, EyeOutlined, SendOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { apiClient } from '@/api/client';
import TableActions from '@/components/common/TableActions';
import { useTenantImpersonateStore } from '@/stores/tenant-impersonate';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { DefinitionsManager } from './definitions-manager';

// 页内日期文本（Timestamp 字符串 → 本地墙钟）；无值回退占位。
const formatDateTimeText = (value: unknown) =>
  value ? dayjs(String(value)).format('YYYY-MM-DD HH:mm:ss') : '—';

/**
 * 审批中心（go-wind-flow 工作流引擎集成）：我的任务（待办/已办/我的申请）审批
 * 动作、流程定义列表、提交申请。后端 13 RPC BFF 见 docs/workflow_module_design.md §7。
 */

type ListType = 'PENDING' | 'DONE' | 'SUBMITTED';

type AuditAction = 'ADD_APPROVER' | 'APPROVE' | 'FORWARD' | 'REJECT';

const AuditForm: React.FC<{
  open: boolean;
  taskId?: number;
  onCancel: () => void;
  onDone: () => void;
}> = ({ open, taskId, onCancel, onDone }) => {
  const { t } = useI18n('workflow');
  const { message } = App.useApp();
  const [form] = Form.useForm();

  async function submit(action: AuditAction) {
    const values = await form.validateFields();
    try {
      await apiClient.workflowService.AuditTask({
        taskId: String(taskId ?? ''),
        action,
        comment: values.comment ?? '',
        forwardTo: values.forwardTo ? Number(values.forwardTo) : undefined,
        additionalApprover: undefined,
      });
      message.success(t('auditDone'));
      form.resetFields();
      onDone();
    } catch (e: unknown) {
      message.error(e instanceof Error ? e.message : t('auditFailed'));
    }
  }

  return (
    <Modal
      title={`${t('auditTitle')} #${taskId ?? ''}`}
      open={open}
      onCancel={onCancel}
      footer={null}
      destroyOnHidden
    >
      <Form form={form} layout="vertical">
        <Form.Item name="comment" label={t('comment')}>
          <Input.TextArea rows={3} />
        </Form.Item>
        <Form.Item name="forwardTo" label={t('forwardTo')}>
          <InputNumber min={1} style={{ width: '100%' }} />
        </Form.Item>
        <Space>
          <Button type="primary" icon={<CheckCircleOutlined />} onClick={() => submit('APPROVE')}>
            {t('approve')}
          </Button>
          <Button danger icon={<CloseCircleOutlined />} onClick={() => submit('REJECT')}>
            {t('reject')}
          </Button>
          <Button onClick={() => submit('FORWARD')}>{t('forward')}</Button>
          <Button onClick={() => submit('ADD_APPROVER')}>{t('addApprover')}</Button>
        </Space>
      </Form>
    </Modal>
  );
};

// 任务详情抽屉：待办人视图（taskId：任务本体+历史+表单）/ 实例视图
// （instanceId：历史+表单，已办/我的申请行没有 taskId）。
const TaskDetailDrawer: React.FC<{
  taskId?: number;
  instanceId?: number;
  onClose: () => void;
}> = ({ taskId, instanceId, onClose }) => {
  const { t } = useI18n('workflow');
  const [detail, setDetail] = useState<Awaited<ReturnType<typeof apiClient.workflowService.GetTask>> | undefined>(undefined);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    if (taskId === undefined && instanceId === undefined) {
      setDetail(undefined);
      setFailed(false);
      return;
    }
    const req = taskId !== undefined ? { id: String(taskId) } : { instance_id: String(instanceId) };
    apiClient.workflowService
      .GetTask(req)
      .then(setDetail)
      .catch((error: unknown) => {
        // 原始错误必须留在控制台：抽屉内只有归一化文案
        console.error('load workflow task detail failed', error);
        setFailed(true);
      });
  }, [taskId, instanceId]);

  const logs = detail?.logs ?? [];

  return (
    <Drawer
      title={`${t('detailTitle')} #${taskId ?? instanceId ?? ''}`}
      size={520}
      open={taskId !== undefined || instanceId !== undefined}
      onClose={onClose}
      destroyOnHidden
    >
      {failed && <span>{t('detailFailed')}</span>}
      {!failed && detail?.task && (
        <>
          <p style={{ marginTop: 0 }}>
            {t('colTaskId')}: #{detail.task.id} &nbsp; {t('assignee')}: #{detail.task.assigneeUserId}
          </p>
          <h4>{t('detailForm')}</h4>
          <pre style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-all', background: 'var(--ant-color-fill-tertiary)', padding: 12, borderRadius: 8 }}>
            {detail.formData || '—'}
          </pre>
          <h4>{t('detailLogs')}</h4>
          <Timeline
            items={logs.map((log) => ({
              children: `#${log.id} ${log.logAction ?? ''} ${log.comment ?? ''} · ${formatDateTimeText(log.createdAt)}`,
            }))}
          />
        </>
      )}
      {!failed && detail && !detail.task && (
        <>
          <p style={{ marginTop: 0 }}>
            {t('colInstanceId')}: #{instanceId}
          </p>
          <h4>{t('detailForm')}</h4>
          <pre style={{ whiteSpace: 'pre-wrap', wordBreak: 'break-all', background: 'var(--ant-color-fill-tertiary)', padding: 12, borderRadius: 8 }}>
            {detail.formData || '—'}
          </pre>
          <h4>{t('detailLogs')}</h4>
          <Timeline
            items={logs.map((log) => ({
              children: `#${log.id} ${log.logAction ?? ''} ${log.comment ?? ''} · ${formatDateTimeText(log.createdAt)}`,
            }))}
          />
        </>
      )}
    </Drawer>
  );
};

const SubmitApplyModal: React.FC<{
  open: boolean;
  onCancel: () => void;
  onDone: () => void;
}> = ({ open, onCancel, onDone }) => {
  const { t } = useI18n('workflow');
  const { message } = App.useApp();
  const [form] = Form.useForm();

  async function submit() {
    const values = await form.validateFields();
    try {
      await apiClient.workflowService.SubmitApply({
        code: values.code,
        version: values.version ? Number(values.version) : undefined,
        formData: values.formData ?? '{}',
      });
      message.success(t('submitted'));
      form.resetFields();
      onDone();
    } catch (e: unknown) {
      message.error(e instanceof Error ? e.message : t('submitFailed'));
    }
  }

  return (
    <Modal
      title={t('submitTitle')}
      open={open}
      onCancel={onCancel}
      onOk={submit}
      destroyOnHidden
      okText={t('submit')}
    >
      <Form form={form} layout="vertical">
        <Form.Item name="code" label={t('code')} rules={[{ required: true, message: t('codeRequired') }]}>
          <Input placeholder="approval-demo" />
        </Form.Item>
        <Form.Item name="version" label={t('version')}>
          <InputNumber min={1} style={{ width: '100%' }} />
        </Form.Item>
        <Form.Item name="formData" label={t('formData')} rules={[{ required: true, message: t('formRequired') }]}>
          <Input.TextArea rows={6} placeholder='{"days": 1, "reason": "..."}' />
        </Form.Item>
      </Form>
    </Modal>
  );
};

const TaskList: React.FC<{ listType: ListType }> = ({ listType }) => {
  const { t } = useI18n('workflow');
  const actionRef = useRef<ActionType>(null);
  const [auditTaskId, setAuditTaskId] = useState<number | undefined>(undefined);
  const [detailIds, setDetailIds] = useState<{ taskId?: number; instanceId?: number }>({});

  const isPending = listType === 'PENDING';

  const statusTag = (raw: unknown) => {
    const label = raw ? String(raw) : '';
    if (!label) return '—';
    const upper = label.toUpperCase();
    const color =
      upper.includes('APPROV') || upper.includes('DONE') || upper.includes('PASS')
        ? 'green'
        : upper.includes('REJECT') || upper.includes('DENY')
          ? 'red'
          : upper.includes('FORWARD')
            ? 'purple'
            : 'blue';
    return (
      <Tag color={color} variant="filled" className="!m-0 !rounded-md !text-xs">
        {label}
      </Tag>
    );
  };

  const columns: ProColumns[] = [
    {
      title: t('colInstanceId'),
      dataIndex: 'instanceId',
      width: 120,
      render: (_: unknown, row: Record<string, unknown>) => (
        <span className="font-mono tabular-nums">{row.instanceId ? `#${row.instanceId}` : '—'}</span>
      ),
    },
    {
      title: t('colTaskId'),
      dataIndex: 'taskId',
      width: 120,
      render: (_: unknown, row: Record<string, unknown>) => (
        <span className="font-mono tabular-nums">{row.taskId ? `#${row.taskId}` : '—'}</span>
      ),
    },
    {
      title: t('colStatus'),
      dataIndex: 'statusLabel',
      width: 150,
      render: (_: unknown, row: Record<string, unknown>) => statusTag(row.auditAction ?? row.statusLabel),
    },
    {
      title: t('colTime'),
      dataIndex: 'createdAt',
      width: 180,
      render: (_: unknown, row: Record<string, unknown>) => (
        <span className="font-mono text-xs tabular-nums" style={{ color: 'var(--gowind-secondary-text)' }}>
          {formatDateTimeText(row.createdAt)}
        </span>
      ),
    },
    {
      title: t('colAction'),
      valueType: 'option',
      width: 150,
      render: (_: unknown, row: Record<string, unknown>) => (
        <TableActions
          record={row}
          actions={[
            ...(isPending && row.taskId
              ? [{ key: 'audit', label: t('audit'), icon: <AuditOutlined />, onClick: () => setAuditTaskId(Number(row.taskId)) }]
              : []),
            ...(row.instanceId
              ? [
                  {
                    key: 'detail',
                    label: t('detailTitle'),
                    icon: <EyeOutlined />,
                    // 有 taskId（待办行）走待办人视图；否则按实例查发起进展
                    onClick: () =>
                      setDetailIds(
                        row.taskId
                          ? { taskId: Number(row.taskId) }
                          : { instanceId: Number(row.instanceId) },
                      ),
                  },
                ]
              : []),
          ]}
        />
      ),
    },
  ];

  return (
    // ListTable 内置撑满接管要求 .listtable-fill 的父级是 flex column
    //（requireFlexParent）——缺 flex 会被判定为自然高度场景而放弃接管。
    <div className="h-full flex flex-col">
      {/* ListTable 内置撑满接管（不传 scroll.y），页内不再手写 useProTableScrollY 样板 */}
      <ListTable
        actionRef={actionRef}
        rowKey={(row: Record<string, unknown>) => `${row.taskId ?? 'i'}-${row.instanceId ?? 0}`}
        search={false}
        options={{ reload: true, density: false, setting: false }}
        columns={columns}
        request={async (params: { current?: number; pageSize?: number }) => {
          const res = await apiClient.workflowService.GetMyTasks({
            listType,
            page: params.current ?? 1,
            pageSize: params.pageSize ?? 20,
          });
          return { data: (res?.items ?? []) as never, total: Number(res?.total ?? 0), success: true };
        }}
        pagination={{ defaultPageSize: 20 }}
      />
      <AuditForm
        open={auditTaskId !== undefined}
        taskId={auditTaskId ?? undefined}
        onCancel={() => setAuditTaskId(undefined)}
        onDone={() => {
          setAuditTaskId(undefined);
          actionRef.current?.reload();
        }}
      />
      <TaskDetailDrawer
        taskId={detailIds.taskId}
        instanceId={detailIds.instanceId}
        onClose={() => setDetailIds({})}
      />
    </div>
  );
};

const ApprovalCenter = () => {
  const { t } = useI18n('workflow');
  const [applyOpen, setApplyOpen] = useState(false);
  // 平台全域视图（未选生效租户）发起审批会被后端 fail-closed 拒绝：
  // 定义按租户隔离，tid=0 解析不到任何定义。按钮前置禁用 + 指引文案。
  // 平台全域视图 = 无代租户 且 用户自身不属于任何租户（租户用户直登时
// 没有代租户记录，但 JWT 自带租户上下文，新建/提交按其租户生效）
const platformScope =
  useTenantImpersonateStore((s) => !s.tenantId) &&
  !useUserStore((s) => s.isTenantUser());

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="h-full flex flex-col gap-3">
        {platformScope && (
          <Alert
            type="warning"
            showIcon
            title={t('platformScopeHint')}
          />
        )}

        {/* 统一 L1 工作区卡片：将 Tabs 与表格收拢在同一平面，消除悬浮违和感 */}
        <div
          className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl"
          style={{
            background: 'var(--ant-color-bg-container)',
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <Tabs
            className="workflow-tabs flex-1 min-h-0"
            defaultActiveKey="pending"
            tabBarStyle={{
              margin: 0,
              padding: '0 20px',
              borderBottom: '1px solid var(--ant-color-border-secondary)',
            }}
            items={[
              { key: 'pending', label: t('tabPending'), children: <TaskList listType="PENDING" /> },
              { key: 'done', label: t('tabDone'), children: <TaskList listType="DONE" /> },
              { key: 'submitted', label: t('tabSubmitted'), children: <TaskList listType="SUBMITTED" /> },
              { key: 'definitions', label: t('tabDefinitions'), children: <DefinitionsManager /> },
            ]}
            tabBarExtraContent={
              <Tooltip title={platformScope ? t('platformScopeHint') : undefined}>
                <Button
                  type="primary"
                  icon={<SendOutlined />}
                  disabled={platformScope}
                  onClick={() => setApplyOpen(true)}
                >
                  {t('submitApply')}
                </Button>
              </Tooltip>
            }
          />
        </div>
      </div>
      <SubmitApplyModal open={applyOpen} onCancel={() => setApplyOpen(false)} onDone={() => setApplyOpen(false)} />
    </ContentContainer>
  );
};

export default ApprovalCenter;
