import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { ListTable } from '@go-wind/admin-react';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Tag, Tooltip, Typography, App } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined, CloudOutlined, LaptopOutlined, ApiOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { aiservicev1_AiProvider as AiProvider } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import {
  fetchListAiProviders,
  useDeleteAiProvider,
  useTestAiProviderConnection,
} from '@/api/hooks/ai-provider';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { TABLE } from '@go-wind/admin-react';
import AiProviderDrawer from './components/AiProviderDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';

export default function AiProviderPage() {
  const { t } = useTranslation('aiProvider');
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const actionRef = useRef<ActionType>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<AiProvider | undefined>(undefined);
  const [testingId, setTestingId] = useState<string | undefined>(undefined);

  const testMutation = useTestAiProviderConnection({
    onSuccess: (res) => {
      if (res.ok) {
        message.success(
          t('testConnectionSuccess', {
            model: res.model || '-',
            latencyMs: res.latencyMs ?? 0,
          }),
        );
      } else {
        message.error(t('testConnectionFailed', { error: res.errorMessage || '-' }));
      }
    },
    onError: (error: Error) => {
      console.error('test ai provider connection failed', error);
      message.error(error.message || t('testConnectionError'));
    },
    onSettled: () => setTestingId(undefined),
  });

  const deleteMutation = useDeleteAiProvider({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listAiProviders'] });
    },
    onError: (error: Error) => message.error(error.message || t('fetchFailed')),
  });

  const columns: ProColumns[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      render: (_, record) => (
        <span className="inline-flex items-center gap-2">
          {record.modelType === 'CLOUD' ? (
            <CloudOutlined style={{ color: 'var(--gowind-primary-text)' }} />
          ) : (
            // 内联 style 同上：.anticon 的无层规则会压过 Tailwind 颜色类，
            // 原先的 text-green-600 实际从未生效（本地/云端图标一直同色）。
            <LaptopOutlined style={{ color: 'var(--gowind-success-text)' }} />
          )}
          {record.name}
          {record.isDefault && (
            <Tag color="blue" className="ml-1">
              {t('isDefault')}
            </Tag>
          )}
        </span>
      ),
    },
    {
      title: t('modelType'),
      dataIndex: 'modelType',
      width: 110,
      // 搜索区用下拉；值保持字符串，PaginationQuery 会转成 modelType__contains（枚举列 LIKE 等价匹配）
      valueType: 'select',
      fieldProps: {
        options: [
          { label: t('modelTypeCloud'), value: 'CLOUD' },
          { label: t('modelTypeLocal'), value: 'LOCAL' },
        ],
      },
      render: (_, record) =>
        record.modelType === 'CLOUD' ? (
          <Tag color="blue">{t('modelTypeCloud')}</Tag>
        ) : (
          <Tag color="green">{t('modelTypeLocal')}</Tag>
        ),
    },
    {
      title: t('modelName'),
      dataIndex: 'modelName',
      width: 200,
      ellipsis: true,
      fieldProps: { allowClear: true },
      render: (_, record) =>
        record.modelName ? (
          <span className="inline-block max-w-full truncate rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200">
            {record.modelName}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      width: 90,
      // 布尔值必须保持 boolean（不能走 valueEnum 的字符串键）：PaginationQuery
      // 只对字符串追加 __contains，布尔保持 EQ——对 bool 列做 LIKE 在 PostgreSQL 会 500
      valueType: 'select',
      fieldProps: {
        options: [
          { label: t('statusMap.ON'), value: true },
          { label: t('statusMap.OFF'), value: false },
        ],
      },
      render: (_, record) =>
        record.isEnabled ? (
          <Tag color="success">{t('statusMap.ON')}</Tag>
        ) : (
          <Tag color="default">{t('statusMap.OFF')}</Tag>
        ),
    },
    {
      title: t('endpoint'),
      dataIndex: 'baseUrl',
      width: 260,
      ellipsis: true,
      hideInSearch: true,
      render: (_, record) => {
        const ep =
          record.modelType === 'CLOUD'
            ? record.baseUrl || ''
            : `${record.localHost || 'localhost'}:${record.localPort ?? 11434}`;
        return ep ? (
          <Typography.Text
            copyable={{ text: ep }}
            ellipsis={{ tooltip: ep }}
            className="max-w-[230px] font-mono text-xs"
          >
            {ep}
          </Typography.Text>
        ) : (
          <span className="text-slate-400">-</span>
        );
      },
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      ellipsis: true,
      hideInSearch: true,
      render: (_, record) => record.remark || <span className="text-slate-400">-</span>,
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 230,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'test',
              label: t('testConnection'),
              icon: <ApiOutlined />,
              loading: testingId === record.id,
              disabled: testingId !== undefined && testingId !== record.id,
              onClick: () => {
                if (!record.id) return;
                setTestingId(record.id);
                testMutation.mutate({ id: record.id });
              },
            },
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setSelected(record);
                setDrawerMode('edit');
                setDrawerOpen(true);
              },
            },
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: {
                title: t('deleteConfirmTitle'),
                description: t('deleteConfirmDesc', { moduleName: t('moduleName') }),
              },
              onClick: () => deleteMutation.mutate({ id: record.id! }),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
      <ListTable<AiProvider>
        actionRef={actionRef}
        rowKey="id"
        search={{ optionRender: searchOptionRender, labelWidth: 'auto', defaultCollapsed: false, collapseRender: false }}
        scroll={{ x: 1000 }}
        request={async (params) => {
          const { current, pageSize, ...rest } = params;
          const query = new PaginationQuery({
            paging: { page: current || 1, pageSize: pageSize || TABLE.DEFAULT_PAGE_SIZE },
            formValues: rest,
          });
          const res = await fetchListAiProviders(query);
          return { data: res.items || [], total: Number(res.total ?? 0), success: true };
        }}
        toolBarRender={() => [
          <TableExportButton key="export" fetcher={fetchListAiProviders} columns={columns} filename="ai-providers" />,
          <Tooltip key="create-tip" title={t('isDefaultTooltip')}>
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setSelected(undefined);
                setDrawerMode('create');
                setDrawerOpen(true);
              }}
            >
              {t('common:button.add')}
            </Button>
          </Tooltip>,
        ]}
        columns={columns}
      />
      <AiProviderDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selected}
        onClose={() => setDrawerOpen(false)}
        onSuccess={() => {
          setDrawerOpen(false);
          actionRef.current?.reload();
          queryClient.invalidateQueries({ queryKey: ['listAiProviders'] });
        }}
      />
      </div>
    </ContentContainer>
  );
}
