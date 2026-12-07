import { lazy, Suspense, useRef, useState } from 'react';
import { App, Button, Form, Input, Modal, Tag, Tooltip } from 'antd';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { CheckCircleOutlined, FormOutlined, PauseCircleOutlined, PlusOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { ListTable, useI18n, useUserStore } from '@go-wind/admin-react';
import { apiClient } from '@/api/client';
import TableActions from '@/components/common/TableActions';
import { useTenantImpersonateStore } from '@/stores/tenant-impersonate';

// 页内日期文本（Timestamp 字符串 → 本地墙钟）；无值回退占位。
// 注意：utils/datetime.ts 只有 toProtoTimestamp，没有现成的 formatDateTimeText——
// 此前误从这里导入不存在的导出，eager import 链上模块级 SyntaxError 打死整个应用。
const formatDateTimeText = (value?: string) =>
  value ? dayjs(value).format('YYYY-MM-DD HH:mm:ss') : '—';

// 设计器抽屉按需加载：放在 components/workflow/（pages/app/**/*.tsx 会被
// router eager glob，bpmn-js 链在 bootstrap 阶段求值会卡死应用——2026-12-06 实测）。
const DesignerDrawer = lazy(() => import('@/components/workflow/designer-drawer'));

/**
 * 流程定义管理（M3 设计器接入）：列表（四态）+ 新建（DRAFT）+ 设计器抽屉
 * （DRAFT 可编辑保存）+ 发布（服务端 flow.ValidateDefinition 校验）/禁用。
 *
 * 定义不可变语义：ENABLED 后内容不可改，改动须新建版本（新建同名 code 自增
 * version）。平台全域视图（未选生效租户）禁用新建——tid=0 的定义无法被发起
 * （GetByCodeVersion 要求 tid>0），属死数据，与「提交申请」同口径门控。
 *
 * 列表用 ListTable：与其他三个 tab 同构，内置撑满接管（不传 scroll.y）——
 * 此前裸 antd Table 不在接管范围，流程定义 tab 是唯一没撑满的列表（2026-12-07）。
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
  const actionRef = useRef<ActionType>(null);
  // 代租户态读取一次即可：切换租户走整页重载
  // 平台全域视图 = 无代租户 且 用户自身不属于任何租户（租户用户直登时
// 没有代租户记录，但 JWT 自带租户上下文，新建/提交按其租户生效）
const platformScope =
  useTenantImpersonateStore((s) => !s.tenantId) &&
  !useUserStore((s) => s.isTenantUser());

  const [createOpen, setCreateOpen] = useState(false);
  const [createForm] = Form.useForm();
  const [creating, setCreating] = useState(false);

  const [designerDef, setDesignerDef] = useState<WorkflowDefinitionRow | undefined>(undefined);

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
      actionRef.current?.reload();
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
      actionRef.current?.reload();
    } catch (error: unknown) {
      console.error('toggle workflow definition status failed', error);
      message.error(error instanceof Error ? error.message : t('publishFailed'));
    }
  }

  const columns: ProColumns<WorkflowDefinitionRow>[] = [
    { title: t('colCode'), dataIndex: 'code', width: 170 },
    { title: t('colVersion'), dataIndex: 'version', width: 90, render: (_, row) => `v${row.version ?? '?'}` },
    {
      title: t('colStatusDef'),
      dataIndex: 'definitionStatus',
      width: 110,
      render: (_, row) =>
        row.definitionStatus === 'ENABLED' ? (
          <Tag color="green">{t('defEnabled')}</Tag>
        ) : row.definitionStatus === 'DISABLED' ? (
          <Tag color="red">{t('defDisabled')}</Tag>
        ) : (
          <Tag>{t('defDraft')}</Tag>
        ),
    },
    { title: t('colRemark'), dataIndex: 'remark', ellipsis: true },
    {
      title: t('colTime'),
      dataIndex: 'createdAt',
      width: 170,
      render: (_, row) => formatDateTimeText(row.createdAt),
    },
    {
      title: t('colAction'),
      valueType: 'option',
      width: 220,
      render: (_, row) => (
        <TableActions
          record={row}
          actions={[
            ...(row.definitionStatus === 'DRAFT'
              ? [
                  { key: 'design', label: t('design'), icon: <FormOutlined />, onClick: () => setDesignerDef(row) },
                  { key: 'publish', label: t('publish'), icon: <CheckCircleOutlined />, onClick: () => toggleStatus(row, true) },
                ]
              : []),
            ...(row.definitionStatus === 'ENABLED'
              ? [{ key: 'disable', label: t('disable'), icon: <PauseCircleOutlined />, onClick: () => toggleStatus(row, false) }]
              : []),
          ]}
        />
      ),
    },
  ];

  return (
    // ListTable 内置撑满接管要求 .listtable-fill 父级是 flex column
    //（requireFlexParent）——与三个任务 tab 同构。
    <div className="h-full flex flex-col">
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
      {/* ListTable 内置撑满接管（不传 scroll.y），页内不手写 useProTableScrollY 样板 */}
      <ListTable<WorkflowDefinitionRow>
        headerTitle={t('tabDefinitions')}
        actionRef={actionRef}
        rowKey={(row) => String(row.id ?? row.code ?? '')}
        search={false}
        options={{ reload: true, density: false, setting: false }}
        columns={columns}
        request={async (params: { current?: number; pageSize?: number }) => {
          const res = await apiClient.workflowService.ListWorkflowDefinition({
            page: params.current ?? 1,
            pageSize: params.pageSize ?? 20,
            sorting: [],
          });
          return {
            data: (res.items ?? []) as never,
            total: Number(res.total ?? 0),
            success: true,
          };
        }}
        pagination={{ defaultPageSize: 20 }}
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
            <Input placeholder="approval-demo" />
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
              actionRef.current?.reload();
            }}
          />
        </Suspense>
      )}
    </div>
  );
};
