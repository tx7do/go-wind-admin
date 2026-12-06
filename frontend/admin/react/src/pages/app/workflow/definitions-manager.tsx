import { lazy, Suspense, useEffect, useState } from 'react';
import { App, Button, Form, Input, Modal, Space, Table, Tag, Tooltip } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { PlusOutlined, EditOutlined, CheckCircleOutlined, PauseCircleOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { useI18n } from '@go-wind/admin-react';
import { apiClient } from '@/api/client';
import { useTenantImpersonateStore } from '@/stores/tenant-impersonate';

// 页内日期文本（Timestamp 字符串 → 本地墙钟）；无值回退占位。
// 注意：utils/datetime.ts 只有 toProtoTimestamp，没有现成的 formatDateTimeText——
// 此前误从这里导入不存在的导出，eager import 链上模块级 SyntaxError 打死整个应用。
const formatDateTimeText = (value?: string) =>
  value ? dayjs(value).format('YYYY-MM-DD HH:mm:ss') : '—';

// 设计器抽屉按需加载（bpmn-js 体量大，不进首屏模块图——否则应用 bootstrap 挂死）。
// 设计器抽屉按需加载：放在 components/workflow/（pages/app/**/*.tsx 会被
// router eager glob，bpmn-js 链在 bootstrap 阶段求值会卡死应用——2026-12-06 实测）。
const DesignerDrawer = lazy(() => import('@/components/workflow/designer-drawer'));

/**
 * 流程定义管理（M3 设计器接入）：列表（四态）+ 新建（DRAFT）+ 设计器抽屉
 * （DRAFT 可编辑保存）+ 发布（服务端 flow.ValidateDefinition 校验）/禁用。
 *
 * 定义不可变语义：ENABLED 后内容不可改，改动须新建版本（新建同名 code 自增 version）。
 */

interface WorkflowDefinitionRow {
  id?: number;
  code?: string;
  version?: number;
  nodeConfig?: string;
  formSchema?: string;
  definitionStatus?: 'DRAFT' | 'ENABLED' | 'DISABLED';
  remark?: string;
  createdAt?: string;
}

export const DefinitionsManager = () => {
  const { t } = useI18n('workflow');
  const { message } = App.useApp();
  // 平台全域视图新建定义会落 tenant 0——而定义提交按租户隔离解析（tid>0），
  // tenant 0 的定义永远无法被发起。与「提交申请」同口径前置禁用。
  const platformScope = useTenantImpersonateStore((s) => !s.tenantId);
  const [rows, setRows] = useState<WorkflowDefinitionRow[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [loading, setLoading] = useState(false);

  const [createOpen, setCreateOpen] = useState(false);
  const [createForm] = Form.useForm();
  const [creating, setCreating] = useState(false);

  const [designerDef, setDesignerDef] = useState<WorkflowDefinitionRow | undefined>(undefined);

  async function load() {
    setLoading(true);
    try {
      const res = await apiClient.workflowService.ListWorkflowDefinition({
        page,
        pageSize,
        sorting: [],
      });
      setRows((res.items ?? []) as never);
      setTotal(Number(res.total ?? 0));
    } catch (error: unknown) {
      console.error('list workflow definitions failed', error);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page, pageSize]);

  async function createDefinition(values: { code: string; remark?: string }) {
    setCreating(true);
    try {
      await apiClient.workflowService.CreateWorkflowDefinition({
        data: {
          code: values.code,
          remark: values.remark,
          nodeConfig: '',
          formSchema: '[]',
        },
      });
      message.success(t('created'));
      setCreateOpen(false);
      createForm.resetFields();
      await load();
    } catch (error: unknown) {
      console.error('create workflow definition failed', error);
      message.error(error instanceof Error ? error.message : t('saveFailed'));
    } finally {
      setCreating(false);
    }
  }

  async function toggleStatus(row: WorkflowDefinitionRow, enable: boolean) {
    if (!row.id) return;
    try {
      await apiClient.workflowService.UpdateWorkflowDefinition({
        id: String(row.id),
        data: { definitionStatus: enable ? 'ENABLED' : 'DISABLED' },
        updateMask: 'definitionStatus',
      });
      message.success(enable ? t('published') : t('disabled'));
      await load();
    } catch (error: unknown) {
      console.error('toggle workflow definition status failed', error);
      message.error(error instanceof Error ? error.message : t('publishFailed'));
    }
  }

  const columns: ColumnsType<WorkflowDefinitionRow> = [
    { title: t('colCode'), dataIndex: 'code', width: 170 },
    { title: t('colVersion'), dataIndex: 'version', width: 90, render: (v) => `v${v ?? '?'}` },
    {
      title: t('colStatusDef'),
      dataIndex: 'definitionStatus',
      width: 110,
      render: (v: string) =>
        v === 'ENABLED' ? <Tag color="green">{t('defEnabled')}</Tag> : v === 'DISABLED' ? <Tag color="red">{t('defDisabled')}</Tag> : <Tag>{t('defDraft')}</Tag>,
    },
    { title: t('colRemark'), dataIndex: 'remark', ellipsis: true },
    {
      title: t('colTime'),
      dataIndex: 'createdAt',
      width: 170,
      render: (v: string) => formatDateTimeText(v),
    },
    {
      title: t('colAction'),
      width: 220,
      render: (_: unknown, row: WorkflowDefinitionRow) => {
        const isDraft = row.definitionStatus === 'DRAFT';
        return (
          <Space>
            {isDraft && (
              <Button size="small" icon={<EditOutlined />} onClick={() => setDesignerDef(row)}>
                {t('design')}
              </Button>
            )}
            {isDraft && (
              <Button size="small" icon={<CheckCircleOutlined />} onClick={() => toggleStatus(row, true)}>
                {t('publish')}
              </Button>
            )}
            {row.definitionStatus === 'ENABLED' && (
              <Button size="small" icon={<PauseCircleOutlined />} onClick={() => toggleStatus(row, false)}>
                {t('disable')}
              </Button>
            )}
          </Space>
        );
      },
    },
  ];

  return (
    <>
      <div style={{ marginBottom: 12 }}>
        <Tooltip title={platformScope ? t('platformScopeHint') : undefined}>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            disabled={platformScope}
            onClick={() => setCreateOpen(true)}
          >
            {t('newDefinition')}
          </Button>
        </Tooltip>
      </div>
      <Table
        rowKey="id"
        loading={loading}
        columns={columns}
        dataSource={rows}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: false,
          onChange: (p, ps) => {
            setPage(p);
            setPageSize(ps);
          },
        }}
      />

      <Modal
        title={t('newDefinition')}
        open={createOpen}
        onCancel={() => setCreateOpen(false)}
        onOk={() => createForm.validateFields().then(createDefinition)}
        confirmLoading={creating}
        destroyOnHidden
      >
        <Form form={createForm} layout="vertical">
          <Form.Item name="code" label={t('code')} rules={[{ required: true, message: t('codeRequired') }]}>
            <Input placeholder="leave-demo" />
          </Form.Item>
          <Form.Item name="remark" label={t('colRemark')}>
            <Input placeholder={t('remarkPlaceholder')} />
          </Form.Item>
        </Form>
      </Modal>

      {/* 设计器抽屉：React.lazy 按需加载（bpmn-js 不进首屏） */}
      {designerDef && (
        <Suspense fallback={null}>
          <DesignerDrawer
            def={designerDef}
            onClose={() => setDesignerDef(undefined)}
            onSaved={() => {
              setDesignerDef(undefined);
              load();
            }}
          />
        </Suspense>
      )}
    </>
  );
};
