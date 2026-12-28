import { useRef } from 'react';
import { useNavigate } from 'react-router-dom';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton, ListTable, PaginationQuery } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Tag, App } from 'antd';
import dayjs from 'dayjs';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { internal_messageservicev1_InternalMessage as InternalMessage } from '@/api/generated/admin/service/v1';
import {
  fetchListInternalMessages,
  useDeleteInternalMessage,
} from '@/api/hooks/internal-message';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { getStatusMap, getStatusOptions, getTypeMap, getTypeOptions } from './constants';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 内部消息列表页面
 */
const InternalMessageList = () => {
  const { t } = useTranslation('internal-message');
  const navigate = useNavigate();
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const statusMap = getStatusMap(t);
  const typeMap = getTypeMap(t);

  const deleteMutation = useDeleteInternalMessage({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listInternalMessages'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<InternalMessage>[] = [
    {
      title: t('title'),
      dataIndex: 'title',
      width: 280,
      ellipsis: true,
      render: (_, record) =>
        record.title ? (
          <button
            type="button"
            className="cursor-pointer border-0 bg-transparent p-0 text-left font-medium text-blue-600 transition-colors hover:underline dark:text-blue-400"
            onClick={() => navigate(`/internal-message/messages/edit/${record.id}`)}
          >
            {record.title}
          </button>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('categoryName'),
      dataIndex: 'categoryName',
      width: 140,
      hideInSearch: true,
      render: (_, record) =>
        record.categoryName ? (
          <Tag className="!m-0">{record.categoryName}</Tag>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 110,
      valueType: 'select',
      fieldProps: {
        options: getStatusOptions(t),
      },
      render: (_, record) => {
        const status = record.status as keyof typeof statusMap;
        const config = statusMap[status] || { text: status, color: 'default' };
        return status ? (
          <Tag color={config.color}>{config.text}</Tag>
        ) : (
          <span className="text-slate-400">-</span>
        );
      },
    },
    {
      title: t('type'),
      dataIndex: 'type',
      width: 110,
      valueType: 'select',
      fieldProps: {
        options: getTypeOptions(t),
      },
      render: (_, record) => {
        const type = (record as any).type as keyof typeof typeMap;
        const config = typeMap[type] || { text: type, color: 'default' };
        return type ? (
          <Tag color={config.color}>{config.text}</Tag>
        ) : (
          <span className="text-slate-400">-</span>
        );
      },
    },
    {
      title: t('senderName'),
      dataIndex: 'senderName',
      width: 130,
      hideInSearch: true,
      render: (_, record) =>
        record.senderName ? (
          <span className="font-mono text-xs">{record.senderName}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 168,
      valueType: 'dateTime',
      hideInSearch: true,
      render: (_, record) =>
        record.createdAt ? (
          <span className="font-mono text-xs tabular-nums">
            {dayjs(record.createdAt).format('YYYY-MM-DD HH:mm:ss')}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('action'),
      valueType: 'option',
      fixed: 'right',
      width: 150,
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => navigate(`/internal-message/messages/edit/${record.id}`),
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
        <ListTable<InternalMessage>
          actionRef={actionRef}
          columns={columns}
          request={async (params, _sorter, _filter) => {
            const formValues: Record<string, any> = {};
            Object.entries(params).forEach(([key, value]) => {
              if (!['current', 'pageSize'].includes(key) && value !== undefined) {
                formValues[key] = value;
              }
            });

            const query = new PaginationQuery({
              formValues,
            });

            const response = await fetchListInternalMessages(query);

            return {
              data: response.items || [],
              total: Number(response.total ?? 0),
              success: true,
            };
          }}
          rowKey="id"
          search={{
            optionRender: searchOptionRender,
            labelWidth: 'auto',
            defaultCollapsed: false,
            collapseRender: false,
          }}
          pagination={false}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListInternalMessages} columns={columns} filename="im-messages" />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => navigate('/internal-message/messages/create')}
            >
              {t('common:button.add')}
            </Button>,
          ]}
          options={{
            density: true,
            fullScreen: true,
            setting: { settingIcon: <ColumnSlidersIcon /> },
            reload: true,
          }}
          size="middle"
          bordered
          cardBordered={false}
        />
      </div>
    </ContentContainer>
  );
};

export default InternalMessageList;
