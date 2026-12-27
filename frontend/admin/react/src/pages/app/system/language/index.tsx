import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { ListTable } from '@go-wind/admin-react';
import { Button, Tag, App } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { dictservicev1_Language as Language } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import { fetchListLanguages, useDeleteLanguage } from '@/api/hooks/language';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { enableBoolToColor } from './constants';
import LanguageDrawer from './components/LanguageDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 语言管理页面
 */
const LanguageManagement = () => {
  const { t } = useTranslation('language');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();


  // Drawer 状态管理
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedLanguage, setSelectedLanguage] = useState<Language | undefined>();

  // 删除操作
  const deleteMutation = useDeleteLanguage({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listLanguages'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 列配置
  const columns: ProColumns<Language>[] = [
    {
      title: t('nativeName'),
      dataIndex: 'nativeName',
      width: 140,
    },
    {
      title: t('languageName'),
      dataIndex: 'languageName',
      width: 150,
    },
    {
      title: t('languageCode'),
      dataIndex: 'languageCode',
      width: 140,
      render: (_, record) =>
        record.languageCode ? (
          <span className="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs">
            {record.languageCode}
          </span>
        ) : (
          '-'
        ),
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      width: 100,
      valueType: 'select',
      valueEnum: {
        true: { text: t('yes'), status: 'Success' },
        false: { text: t('no'), status: 'Error' },
      },
      render: (_, record) => {
        const enabled = record.isEnabled as boolean;
        return <Tag color={enableBoolToColor(enabled)}>{enabled ? t('yes') : t('no')}</Tag>;
      },
    },
    {
      title: t('isDefault'),
      dataIndex: 'isDefault',
      width: 100,
      hideInSearch: true,
      render: (_, record) =>
        record.isDefault ? (
          <Tag color="blue">{t('yes')}</Tag>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('sortOrder'),
      dataIndex: 'sortOrder',
      width: 90,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <span className="font-mono tabular-nums">{record.sortOrder ?? '-'}</span>
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 180,
      valueType: 'dateTime',
      hideInSearch: true,
      sorter: true,
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 150,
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
                setSelectedLanguage(record);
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
                description: t('deleteConfirmDesc', { name: record.languageName || '' }),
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
          <ListTable<Language>
            actionRef={actionRef}
            columns={columns}
            request={async (params, sorter, _filter) => {
              const query = new PaginationQuery({
                paging: {
                  page: params.current || 1,
                  pageSize: params.pageSize || 10,
                },
                formValues: Object.fromEntries(
                  Object.entries(params).filter(
                    ([key]) => !['current', 'pageSize'].includes(key),
                  ),
                ),
                orderBy:
                  sorter && Object.keys(sorter).length > 0
                    ? Object.entries(sorter).map(([key, value]) =>
                        value === 'ascend' ? key : `-${key}`,
                      )
                    : ['sortOrder'],
              });

              const response = await fetchListLanguages(query);

              return {
                data: response.items || [],
                total: Number(response.total ?? 0),
                success: true,
              };
            }}
            rowKey="id"
            search={{ optionRender: searchOptionRender,
              labelWidth: 'auto',
              defaultCollapsed: false, collapseRender: false,
            }}
            pagination={{
              defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
              showSizeChanger: true,
              showQuickJumper: true,
            }}
            toolBarRender={() => [
              <TableExportButton key="export" fetcher={fetchListLanguages} columns={columns} filename="languages" />,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setDrawerMode('create');
                  setSelectedLanguage(undefined);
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
            scroll={{

              x: 1100,
            }}
          />
        </div>
      </ContentContainer>

      {/* 语言编辑/创建 Drawer */}
      <LanguageDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedLanguage}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedLanguage(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default LanguageManagement;
