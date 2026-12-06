import { useEffect, useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { ListTable, useI18n, useProTableScrollY } from '@go-wind/admin-react';
import { App, Button, Drawer, Form, Input, InputNumber, Modal, Space, Tabs, Tag, Timeline } from 'antd';
import { CheckCircleOutlined, CloseCircleOutlined, SendOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { apiClient } from '@/api/client';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';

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

// 任务详情抽屉：任务本体 + 审批历史时间线 + 申请表单数据（GetTask，仅待办人可见）。
const TaskDetailDrawer: React.FC<{
  taskId?: number;
  onClose: () => void;
}> = ({ taskId, onClose }) => {
  const { t } = useI18n('workflow');
  const [detail, setDetail] = useState<Awaited<ReturnType<typeof apiClient.workflowService.GetTask>> | undefined>(undefined);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    if (taskId === undefined) {
      setDetail(undefined);
      setFailed(false);
      return;
    }
    apiClient.workflowService
      .GetTask({ id: String(taskId) })
      .then(setDetail)
      .catch((error: unknown) => {
        // 原始错误必须留在控制台：抽屉内只有归一化文案
        console.error('load workflow task detail failed', error);
        setFailed(true);
      });
  }, [taskId]);

  const logs = detail?.logs ?? [];

  return (
    <Drawer title={`${t('detailTitle')} #${taskId ?? ''}`} width={520} open={taskId !== undefined} onClose={onClose} destroyOnHidden>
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
          <Input placeholder="leave-demo" />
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
  const containerRef = useRef<HTMLDivElement>(null);
  const tableScrollY = useProTableScrollY(containerRef);
  const [auditTaskId, setAuditTaskId] = useState<number | undefined>(undefined);
  const [detailTaskId, setDetailTaskId] = useState<number | undefined>(undefined);

  const isPending = listType === 'PENDING';
  const header = isPending
    ? t('listPendingHeader')
    : listType === 'DONE'
      ? t('listDoneHeader')
      : t('listSubmittedHeader');

  const columns: ProColumns[] = [
    { title: t('colInstanceId'), dataIndex: 'instanceId', width: 110, render: (_: unknown, row: Record<string, unknown>) => String(row.instanceId ?? '—') },
    { title: t('colTaskId'), dataIndex: 'taskId', width: 110, render: (_: unknown, row: Record<string, unknown>) => String(row.taskId ?? '—') },
    {
      title: t('colStatus'),
      dataIndex: 'statusLabel',
      width: 150,
      render: (_: unknown, row: Record<string, unknown>) => {
        const label = row.auditAction ?? row.statusLabel;
        return label ? String(label) : '—';
      },
    },
    { title: t('colTime'), dataIndex: 'createdAt', width: 170, render: (_: unknown, row: Record<string, unknown>) => formatDateTimeText(row.createdAt) },
    {
      title: t('colAction'),
      valueType: 'option',
      width: 130,
      render: (_: unknown, row: Record<string, unknown>) => {
        const links: React.ReactNode[] = [];
        if (isPending && row.taskId) {
          links.push(<a key="audit" onClick={() => setAuditTaskId(Number(row.taskId))}>{t('audit')}</a>);
        }
        if (row.instanceId) {
          links.push(<a key="detail" onClick={() => setDetailTaskId(Number(row.instanceId))}>{t('detailTitle')}</a>);
        }
        return links;
      },
    },
  ];

  return (
    <>
      <ListTable
        headerTitle={header}
        actionRef={actionRef}
        rowKey={(row: Record<string, unknown>) => `${row.taskId ?? 'i'}-${row.instanceId ?? 0}`}
        search={false}
        options={{ reload: true, density: false, setting: false }}
        scroll={{ y: tableScrollY }}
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
      <TaskDetailDrawer taskId={detailTaskId} onClose={() => setDetailTaskId(undefined)} />
    </>
  );
};

const DefinitionsTab: React.FC = () => {
  const { t } = useI18n('workflow');
  const actionRef = useRef<ActionType>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const tableScrollY = useProTableScrollY(containerRef);

  const columns: ProColumns[] = [
    { title: t('colCode'), dataIndex: 'code', width: 170 },
    { title: t('colVersion'), dataIndex: 'version', width: 90, render: (_: unknown, row: Record<string, unknown>) => String(row.version ?? '—') },
    {
      title: t('colStatusDef'),
      dataIndex: 'definitionStatus',
      width: 110,
      render: (_: unknown, row: Record<string, unknown>) => {
        const v = String(row.definitionStatus ?? '');
        if (v === 'ENABLED') return <Tag color="green">{t('defEnabled')}</Tag>;
        if (v === 'DISABLED') return <Tag color="red">{t('defDisabled')}</Tag>;
        return <Tag>{t('defDraft')}</Tag>;
      },
    },
    { title: t('colRemark'), dataIndex: 'remark', width: 260, render: (_: unknown, row: Record<string, unknown>) => String(row.remark ?? '—') },
    { title: t('colCreatedAt'), dataIndex: 'createdAt', width: 170, render: (_: unknown, row: Record<string, unknown>) => formatDateTimeText(row.createdAt) },
  ];

  return (
    <ListTable
      headerTitle={t('tabDefinitions')}
      actionRef={actionRef}
      rowKey="id"
      search={false}
      options={{ reload: true, density: false, setting: false }}
      scroll={{ y: tableScrollY }}
      columns={columns}
      request={async (params: { current?: number; pageSize?: number }) => {
        const res = await apiClient.workflowService.ListWorkflowDefinition({
          page: params.current ?? 1,
          pageSize: params.pageSize ?? 20,
          sorting: [],
        });
        return { data: (res?.items ?? []) as never, total: Number(res?.total ?? 0), success: true };
      }}
      pagination={{ defaultPageSize: 20 }}
    />
  );
};

const ApprovalCenter = () => {
  const { t } = useI18n('workflow');
  const [applyOpen, setApplyOpen] = useState(false);

  return (
    <ContentContainer>
      <div>
        <Tabs
          defaultActiveKey="pending"
          items={[
            { key: 'pending', label: t('tabPending'), children: <TaskList listType="PENDING" /> },
            { key: 'done', label: t('tabDone'), children: <TaskList listType="DONE" /> },
            { key: 'submitted', label: t('tabSubmitted'), children: <TaskList listType="SUBMITTED" /> },
            { key: 'definitions', label: t('tabDefinitions'), children: <DefinitionsTab /> },
          ]}
          tabBarExtraContent={
            <Button type="primary" icon={<SendOutlined />} onClick={() => setApplyOpen(true)}>
              {t('submitApply')}
            </Button>
          }
        />
      </div>
      <SubmitApplyModal open={applyOpen} onCancel={() => setApplyOpen(false)} onDone={() => setApplyOpen(false)} />
    </ContentContainer>
  );
};

export default ApprovalCenter;
