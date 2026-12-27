import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { ListTable } from '@go-wind/admin-react';
import { Button, Tag, App, Typography } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { authenticationservicev1_LoginPolicy as LoginPolicy } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import { fetchListLoginPolicies, useDeleteLoginPolicy } from '@/api/hooks/login-policy';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { getPolicyTypeMap, getPolicyMethodMap, getPolicyMethodOptions } from './constants';
import LoginPolicyDrawer from './components/LoginPolicyDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 登录策略管理页面
 */
const LoginPolicyManagement = () => {
  const { t } = useTranslation('login-policy');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();


  // Drawer 状态管理
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedPolicy, setSelectedPolicy] = useState<LoginPolicy | undefined>();

  const policyTypeMap = getPolicyTypeMap(t);
  const policyMethodMap = getPolicyMethodMap(t);

  // 删除操作
  const deleteMutation = useDeleteLoginPolicy({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listLoginPolicies'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 列配置
  const columns: ProColumns<LoginPolicy>[] = [
    {
      title: t('targetId'),
      dataIndex: 'targetId',
      width: 110,
      hideInSearch: true,
      render: (_, record) =>
        record.targetId ? (
          <span className="font-mono text-xs tabular-nums">{record.targetId}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('type'),
      dataIndex: 'type',
      width: 100,
      valueType: 'select',
      valueEnum: Object.fromEntries(
        Object.entries(policyTypeMap).map(([key, config]) => [
          key,
          { text: config.text, status: key === 'ALLOW' ? 'Success' : 'Error' },
        ]),
      ),
      render: (_, record) => {
        const type = record.type as keyof typeof policyTypeMap;
        const config = policyTypeMap[type] || { text: type, color: 'default' };
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: t('method'),
      dataIndex: 'method',
      width: 120,
      valueType: 'select',
      valueEnum: Object.fromEntries(
        getPolicyMethodOptions(t).map(({ label, value }) => [
          value,
          { text: label, status: 'Default' as const },
        ]),
      ),
      render: (_, record) => {
        const method = record.method as keyof typeof policyMethodMap;
        const config = policyMethodMap[method] || { text: method, color: 'default' };
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: t('value'),
      dataIndex: 'value',
      width: 220,
      render: (_, record) =>
        record.value ? (
          <Typography.Text
            className="font-mono text-xs"
            copyable={{ text: record.value }}
            ellipsis={{ tooltip: record.value }}
          >
            {record.value}
          </Typography.Text>
        ) : (
          '-'
        ),
    },
    {
      title: t('reason'),
      dataIndex: 'reason',
      hideInSearch: true,
      ellipsis: true,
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
                setSelectedPolicy(record);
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
          <ListTable<LoginPolicy>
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
                    : undefined,
              });

              const response = await fetchListLoginPolicies(query);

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
              <TableExportButton key="export" fetcher={fetchListLoginPolicies} columns={columns} filename="login-policies" />,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setDrawerMode('create');
                  setSelectedPolicy(undefined);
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

              x: 1000,
            }}
          />
        </div>
      </ContentContainer>

      {/* 登录策略编辑/创建 Drawer */}
      <LoginPolicyDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedPolicy}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedPolicy(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default LoginPolicyManagement;
