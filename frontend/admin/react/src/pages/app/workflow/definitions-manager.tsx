import { useEffect, useRef, useState } from 'react';
import { App, Button, Drawer, Form, Input, Modal, Space, Table, Tag } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { PlusOutlined, EditOutlined, CheckCircleOutlined, PauseCircleOutlined } from '@ant-design/icons';
import { FlowDesigner } from '@go-wind/flow-designer-react';
import type { FlowDesignerRef } from '@go-wind/flow-designer-react';
import { apiClient } from '@/api/client';
import { useI18n } from '@go-wind/admin-react';
import { formatDateTimeText } from '@/utils/datetime';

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

interface DesignerDocument {
  version: number;
  key?: string;
  nodes: Array<Record<string, unknown>>;
  edges: Array<Record<string, unknown>>;
  [k: string]: unknown;
}

export const DefinitionsManager = () => {
  const { t } = useI18n('workflow');
  const { message } = App.useApp();
  const [rows, setRows] = useState<WorkflowDefinitionRow[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [loading, setLoading] = useState(false);

  // 新建定义弹窗
  const [createOpen, setCreateOpen] = useState(false);
  const [createForm] = Form.useForm();
  const [creating, setCreating] = useState(false);

  // 设计器抽屉（DRAFT 编辑）
  const designerRef = useRef<FlowDesignerRef>(null);
  const [designerDef, setDesignerDef] = useState<WorkflowDefinitionRow | undefined>(undefined);
  const [saving, setSaving] = useState(false);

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

  async function saveDesign() {
    if (!designerDef) return;
    setSaving(true);
    try {
      const doc = (await designerRef.current?.getDocument(designerDef.code)) as DesignerDocument;
      await apiClient.workflowService.UpdateWorkflowDefinition({
        id: String(designerDef.id),
        data: { nodeConfig: JSON.stringify(doc) },
        updateMask: 'nodeConfig',
      });
      message.success(t('saved'));
      setDesignerDef(undefined);
      await load();
    } catch (error: unknown) {
      console.error('save workflow design failed', error);
      message.error(error instanceof Error ? error.message : t('saveFailed'));
    } finally {
      setSaving(false);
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

  // 设计器初始文档：DRAFT 已有内容则加载，否则空画布
  const initialDoc = (() => {
    if (!designerDef?.nodeConfig) return undefined;
    try {
      return JSON.parse(designerDef.nodeConfig) as DesignerDocument;
    } catch {
      return undefined;
    }
  })();

  return (
    <>
      <div style={{ marginBottom: 12 }}>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>
          {t('newDefinition')}
        </Button>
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

      {/* 新建定义（DRAFT；设计器保存内容后发布） */}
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

      {/* 设计器抽屉（DRAFT 编辑；getDocument → UpdateWorkflowDefinition node_config） */}
      <Drawer
        title={`${t('designerTitle')} · ${designerDef?.code ?? ''} v${designerDef?.version ?? '?'}`}
        width="92%"
        open={designerDef !== undefined}
        onClose={() => setDesignerDef(undefined)}
        destroyOnHidden
        footer={
          <div style={{ textAlign: 'right' }}>
            <Space>
              <span style={{ color: 'var(--ant-color-text-tertiary)', fontSize: 12 }}>{t('draftEditableHint')}</span>
              <Button type="primary" loading={saving} onClick={saveDesign}>
                {t('save')}
              </Button>
            </Space>
          </div>
        }
      >
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, height: '100%' }}>
          <div data-gwf-canvas style={{ flex: 1, minHeight: 520 }}>
            <FlowDesigner
              ref={designerRef}
              document={initialDoc}
              height="100%"
            />
          </div>
        </div>
      </Drawer>
    </>
  );
};
