import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import {
  TableExportButton,
  ListTable,
  PaginationQuery,
  TABLE,
  useUserStore,
} from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Tag, Typography, App } from 'antd';
import dayjs from 'dayjs';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { permissionservicev1_Role as Role } from '@/api/generated/admin/service/v1';
import { fetchListRoles, useDeleteRole } from '@/api/hooks/role';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { getStatusMap, getStatusOptions, getDataScopeMap } from './constants';
import RoleDrawer from './components/RoleDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 角色管理页面
 */
const RoleManagement = () => {
  const { t } = useTranslation('role');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();
  // 角色值（code）仅平台管理员可见/可搜
  const isPlatformAdmin =
    useUserStore((s) => s.userRoles?.includes('platform:admin')) ?? false;

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedRole, setSelectedRole] = useState<Role | undefined>();

  const statusMap = getStatusMap(t);
  const dataScopeMap = getDataScopeMap(t);

  const deleteMutation = useDeleteRole({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listRoles'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<Role>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 170,
      render: (_, record) => <span className="font-medium">{record.name || '-'}</span>,
    },
    {
      title: t('code'),
      dataIndex: 'code',
      width: 220,
      hideInTable: !isPlatformAdmin,
      hideInSearch: !isPlatformAdmin,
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
      title: t('parentName'),
      dataIndex: 'parentName',
      width: 130,
      hideInSearch: true,
      render: (_, record) =>
        record.parentName ? (
          <span>{record.parentName}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('tenantName'),
      dataIndex: 'tenantName',
      width: 150,
      hideInSearch: true,
      render: (_, record) =>
        record.tenantName ? (
          <span>{record.tenantName}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 90,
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
      title: t('dataScope'),
      dataIndex: 'dataScope',
      width: 120,
      hideInSearch: true,
      render: (_, record) => {
        const ds = record.dataScope as string | undefined;
        if (!ds || ds === 'UNSPECIFIED' || ds === 'DATA_SCOPE_UNSPECIFIED') {
          return <span className="text-slate-400">-</span>;
        }
        const config = dataScopeMap[ds];
        return config ? (
          <Tag color={config.color}>{config.text}</Tag>
        ) : (
          <Tag color="default">{ds}</Tag>
        );
      },
    },
    {
      title: t('description'),
      dataIndex: 'description',
      width: 260,
      hideInSearch: true,
      ellipsis: true,
      render: (_, record) =>
        record.description ? (
          <span>{record.description}</span>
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
              onClick: () => {
                setDrawerMode('edit');
                setSelectedRole(record);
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
          <ListTable<Role>
            actionRef={actionRef}
            columns={columns}
            request={async (params, _sorter, _filter) => {
              const query = new PaginationQuery({
                paging: {
                  page: params.current || 1,
                  pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
                },
                formValues: Object.fromEntries(
                  Object.entries(params).filter(
                    ([key]) => !['current', 'pageSize'].includes(key),
                  ),
                ),
              });

              const response = await fetchListRoles(query);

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
            pagination={{
              defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
              showSizeChanger: true,
              showQuickJumper: true,
            }}
            toolBarRender={() => [
              <TableExportButton key="export" fetcher={fetchListRoles} columns={columns} filename="roles" />,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setDrawerMode('create');
                  setSelectedRole(undefined);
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

      <RoleDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedRole}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedRole(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default RoleManagement;
