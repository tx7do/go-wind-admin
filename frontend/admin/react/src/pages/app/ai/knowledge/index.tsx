import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { ListTable } from '@go-wind/admin-react';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Tag, App } from 'antd';
import { DeleteOutlined, EditOutlined, FileTextOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { aiservicev1_AiKnowledgeBase as AiKnowledgeBase } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { fetchListAiKnowledgeBases, useDeleteAiKnowledgeBase } from '@/api/hooks/ai-knowledge';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { TABLE } from '@go-wind/admin-react';
import KnowledgeDrawer from './components/KnowledgeDrawer';
import DocsDrawer from './components/DocsDrawer';

export default function AiKnowledgePage() {
  const { t } = useTranslation('aiKnowledge');
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const actionRef = useRef<ActionType>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<AiKnowledgeBase | undefined>(undefined);
  const [docsTarget, setDocsTarget] = useState<AiKnowledgeBase | undefined>(undefined);
  const [docsOpen, setDocsOpen] = useState(false);

  const deleteMutation = useDeleteAiKnowledgeBase({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listAiKnowledgeBases'] });
    },
    onError: (error: Error) => message.error(error.message || t('fetchFailed')),
  });

  const columns: ProColumns[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 200,
      ellipsis: true,
      fieldProps: { allowClear: true },
    },
    {
      title: t('description'),
      dataIndex: 'description',
      ellipsis: true,
      fieldProps: { allowClear: true },
      render: (_, record) => record.description || <span className="text-slate-400">-</span>,
    },
    {
      title: t('embeddingModel'),
      dataIndex: 'embeddingModel',
      width: 220,
      fieldProps: { allowClear: true },
      render: (_, record) =>
        record.embeddingModel ? (
          <span className="inline-block max-w-full truncate rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200">
            {record.embeddingModel}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('docCount'),
      dataIndex: 'docCount',
      width: 96,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <Tag
          color="blue"
          className="m-0 cursor-pointer font-mono tabular-nums"
          onClick={() => {
            setDocsTarget(record);
            setDocsOpen(true);
          }}
        >
          {record.docCount ?? 0}
        </Tag>
      ),
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 240,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'docs',
              label: t('docs'),
              icon: <FileTextOutlined />,
              onClick: () => {
                setDocsTarget(record);
                setDocsOpen(true);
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
              confirm: { title: t('deleteConfirmTitle'), description: t('deleteConfirmDesc') },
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
        <ListTable<AiKnowledgeBase>
          actionRef={actionRef}
          rowKey="id"
          search={{ labelWidth: 'auto', span: 6, defaultCollapsed: false }}
          request={async (params) => {
            const { current, pageSize, ...rest } = params;
            const query = new PaginationQuery({
              paging: { page: current || 1, pageSize: pageSize || TABLE.DEFAULT_PAGE_SIZE },
              formValues: rest,
            });
            const res = await fetchListAiKnowledgeBases(query);
            return { data: res.items || [], total: Number(res.total ?? 0), success: true };
          }}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListAiKnowledgeBases} columns={columns} filename="ai-knowledge-bases" />,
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
            </Button>,
          ]}
          columns={columns}
        />
        <KnowledgeDrawer
          open={drawerOpen}
          mode={drawerMode}
          data={selected}
          onClose={() => setDrawerOpen(false)}
          onSuccess={() => {
            setDrawerOpen(false);
            actionRef.current?.reload();
            queryClient.invalidateQueries({ queryKey: ['listAiKnowledgeBases'] });
          }}
        />
        <DocsDrawer
          open={docsOpen}
          data={docsTarget}
          onClose={() => setDocsOpen(false)}
        />
      </div>
    </ContentContainer>
  );
}
