import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton, ListTable, PaginationQuery } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Tag, Typography, App } from 'antd';
import dayjs from 'dayjs';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { internal_messageservicev1_InternalMessageCategory as Category } from '@/api/generated/admin/service/v1';
import { fetchListMessageCategories, useDeleteMessageCategory } from '@/api/hooks/internal-message';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { enableBoolToColor, getEnableBoolMap } from './constants';
import CategoryDrawer from './components/CategoryDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 内部消息分类管理页面
 */
const InternalMessageCategoryManagement = () => {
  const { t } = useTranslation('message-category');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedCategory, setSelectedCategory] = useState<Category | undefined>();

  const enableBoolMap = getEnableBoolMap(t);

  const deleteMutation = useDeleteMessageCategory({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listMessageCategories'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<Category>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 180,
      render: (_, record) => <span className="font-medium">{record.name || '-'}</span>,
    },
    {
      title: t('code'),
      dataIndex: 'code',
      width: 220,
      render: (_, record) =>
        record.code ? (
          <Typography.Text
            copyable={{ text: record.code }}
            className="!mb-0 inline-flex items-center rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
          >
            {record.code}
          </Typography.Text>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('sortOrder'),
      dataIndex: 'sortOrder',
      width: 72,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <span className="font-mono text-xs tabular-nums">{record.sortOrder ?? 0}</span>
      ),
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      width: 90,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: [
          { label: enableBoolMap.true?.text || t('statusEnabled'), value: true },
          { label: enableBoolMap.false?.text || t('statusDisabled'), value: false },
        ],
      },
      render: (_, record) => {
        const boolValue = !!record.isEnabled;
        const enabled = String(boolValue) as keyof typeof enableBoolMap;
        const config = enableBoolMap[enabled];
        return <Tag color={enableBoolToColor(boolValue)}>{config?.text || String(enabled)}</Tag>;
      },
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
      title: t('remark'),
      dataIndex: 'remark',
      hideInSearch: true,
      ellipsis: true,
      render: (_, record) =>
        (record as any).remark ? (
          <span>{(record as any).remark}</span>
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
              onClick: () => {
                setDrawerMode('edit');
                setSelectedCategory(record);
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
              onClick: () => record.id && deleteMutation.mutate({ id: record.id }),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <>
      <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
        <div className="page-container-content flex flex-col">
          <ListTable<Category>
            actionRef={actionRef}
            columns={columns}
            request={async (params, _sorter, _filter) => {
              const query = new PaginationQuery({
                formValues: Object.fromEntries(
                  Object.entries(params).filter(
                    ([key]) => !['current', 'pageSize'].includes(key),
                  ),
                ),
              });

              const response = await fetchListMessageCategories(query);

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
              <TableExportButton key="export" fetcher={fetchListMessageCategories} columns={columns} filename="im-categories" />,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setDrawerMode('create');
                  setSelectedCategory(undefined);
                  setDrawerOpen(true);
                }}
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

      <CategoryDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedCategory}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedCategory(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default InternalMessageCategoryManagement;
