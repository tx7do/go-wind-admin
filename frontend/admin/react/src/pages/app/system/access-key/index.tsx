import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { ListTable } from '@go-wind/admin-react';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Alert, Button, Modal, Tag, Typography, App } from 'antd';
import {
  CopyOutlined,
  EditOutlined,
  DeleteOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { access_keyservicev1_AccessKey as AccessKey } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import {
  fetchListAccessKeys,
  useDeleteAccessKey,
  useResetAccessKeySecret,
} from '@/api/hooks/access-key';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import AccessKeyDrawer from './components/AccessKeyDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';

export default function AccessKeyPage() {
  const { t } = useTranslation('access-key');
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const actionRef = useRef<ActionType>(null);

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<AccessKey>();

  const resetMutation = useResetAccessKeySecret();
  const [resetSecretFor, setResetSecretFor] = useState<AccessKey>();
  const [resetSecretValue, setResetSecretValue] = useState<string | null>(null);

  const deleteMutation = useDeleteAccessKey({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listAccessKeys'] });
    },
    onError: (error: Error) => message.error(error.message || t('fetchFailed')),
  });

  const statusMap: Record<string, { text: string; color: string }> = {
    ON: { text: t('statusMap.ON'), color: 'success' },
    OFF: { text: t('statusMap.OFF'), color: 'default' },
  };

  const columns: ProColumns<AccessKey>[] = [
    { title: t('name'), dataIndex: 'name', ellipsis: true },
    {
      title: t('accessKey'),
      dataIndex: 'accessKey',
      width: 240,
      copyable: true,
      ellipsis: true,
      render: (_, record) =>
        record.accessKey ? (
          <Typography.Text
            className="font-mono text-xs"
            copyable={{ text: record.accessKey }}
            ellipsis={{ tooltip: record.accessKey }}
          >
            {record.accessKey}
          </Typography.Text>
        ) : (
          '-'
        ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 90,
      valueType: 'select',
      fieldProps: {
        options: [
          { label: t('statusMap.ON'), value: 'ON' },
          { label: t('statusMap.OFF'), value: 'OFF' },
        ],
      },
      render: (_, record) => {
        const cfg = statusMap[record.status as string] ?? {
          text: record.status,
          color: 'default',
        };
        return <Tag color={cfg.color}>{cfg.text}</Tag>;
      },
    },
    {
      title: t('expiresAt'),
      dataIndex: 'expiresAt',
      width: 210,
      hideInSearch: true,
      render: (_, record) => {
        if (!record.expiresAt) return <span className="text-slate-400">-</span>;
        const ts = new Date(record.expiresAt as string).getTime();
        const expired = Number.isFinite(ts) && ts < Date.now();
        return (
          <span className="inline-flex items-center gap-1.5 font-mono text-xs tabular-nums">
            <span className={expired ? 'text-red-500 dark:text-red-400' : undefined}>
              {String(record.expiresAt).replace('T', ' ').slice(0, 19)}
            </span>
            {expired ? (
              <Tag color="error" className="!m-0 text-[11px] leading-4">
                已过期
              </Tag>
            ) : null}
          </span>
        );
      },
    },
    {
      title: t('lastUsedAt'),
      dataIndex: 'lastUsedAt',
      width: 170,
      valueType: 'dateTime',
      hideInSearch: true,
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
      width: 250,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setDrawerMode('edit');
                setSelected(record);
                setDrawerOpen(true);
              },
            },
            {
              key: 'reset',
              label: t('resetSecret'),
              icon: <ReloadOutlined />,
              confirm: {
                title: t('resetConfirm'),
                okLoading: resetMutation.isPending,
              },
              onClick: () => {
                resetMutation.mutate(
                  { id: record.id! },
                  {
                    onSuccess: (resp) => {
                      message.success(t('resetSuccess'));
                      setResetSecretFor(record);
                      setResetSecretValue(resp.secret ?? null);
                    },
                    onError: (error: Error) => message.error(error.message || t('resetFailed')),
                  },
                );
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
              onClick: () => record.id && deleteMutation.mutate({ id: record.id }),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        <ListTable<AccessKey>
          actionRef={actionRef}
          columns={columns}
          rowKey="id"
          search={{ optionRender: searchOptionRender, labelWidth: 'auto', defaultCollapsed: false, collapseRender: false }}
          pagination={{
            defaultPageSize: 20,
            showSizeChanger: true,
          }}
          request={async (params) => {
            const { current, pageSize, ...rest } = params;
            const query = new PaginationQuery({
              paging: {
                page: current || 1,
                pageSize: pageSize || 20,
              },
              formValues: rest,
            });
            const res = await fetchListAccessKeys(query);
            return {
              data: res.items || [],
              total: Number(res.total ?? 0),
              success: true,
            };
          }}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListAccessKeys} columns={columns} filename="access-keys" />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setDrawerMode('create');
                setSelected(undefined);
                setDrawerOpen(true);
              }}
            >
              {t('common:button.add')}
            </Button>,
          ]}
          size="middle"
          bordered
        />
      </div>
      <Modal
        title={t('secretDialogTitle')}
        open={resetSecretValue !== null}
        onOk={() => {
          setResetSecretValue(null);
          setResetSecretFor(undefined);
          actionRef.current?.reload();
        }}
        onCancel={() => {
          setResetSecretValue(null);
          setResetSecretFor(undefined);
        }}
        cancelButtonProps={{ style: { display: 'none' } }}
        width={660}
      >
        <div className="space-y-3">
          <Alert type="warning" showIcon title={t('secretDialogHint')} />
          <div className="flex items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50 px-3.5 py-2.5 dark:border-[#263349] dark:bg-[#161f30]">
            <code className="min-w-0 flex-1 select-all overflow-x-auto whitespace-nowrap font-mono text-xs text-slate-800 dark:text-slate-100">
              {resetSecretValue}
            </code>
            <Button
              size="small"
              icon={<CopyOutlined />}
              onClick={async () => {
                try {
                  await navigator.clipboard.writeText(resetSecretValue ?? '');
                  message.success(t('common:notification.copy_success', { defaultValue: '已复制' }));
                } catch (error) {
                  console.error('copy secret failed', error);
                }
              }}
            >
              复制
            </Button>
          </div>
          <div className="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
            <span>{t('resetSecretFor')}:</span>
            <Tag className="!m-0 font-mono text-xs">{resetSecretFor?.accessKey}</Tag>
          </div>
        </div>
      </Modal>
      <AccessKeyDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selected}
        onClose={() => setDrawerOpen(false)}
        onSuccess={() => actionRef.current?.reload()}
      />
    </ContentContainer>
  );
}
