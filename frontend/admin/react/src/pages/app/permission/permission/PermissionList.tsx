import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton, ListTable, PaginationQuery, TABLE } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Tag, Typography, App, Empty, Popconfirm } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined, SyncOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { fetchListPermissions, useDeletePermission, useSyncPermissions } from '@/api/hooks/permission';
import { getStatusMap, getStatusOptions } from './constants';
import PermissionDrawer from './PermissionDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

interface PermissionListProps {
  groupId: number | null;
  group?: any | null;
}

/**
 * 权限点列表
 */
const PermissionList: React.FC<PermissionListProps> = ({ groupId, group }) => {
  const { t } = useTranslation('permission');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingPermission, setEditingPermission] = useState<any>(null);

  const statusMap = getStatusMap(t);

  const deleteMutation = useDeletePermission({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listPermissions'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const syncMutation = useSyncPermissions({
    onSuccess: () => {
      message.success(t('syncSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listPermissions'] });
      queryClient.invalidateQueries({ queryKey: ['listPermissionGroups'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('syncFailed'));
    },
  });

  const columns: ProColumns<any>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 160,
      fixed: 'left',
      render: (_, record) => <span className="font-medium">{record.name || '-'}</span>,
    },
    {
      title: t('code'),
      dataIndex: 'code',
      width: 210,
      ellipsis: true,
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
      title: t('groupName'),
      dataIndex: 'groupName',
      width: 140,
      hideInSearch: true,
      render: (_, record) =>
        record.groupName ? (
          <span className="text-slate-600 dark:text-slate-300">{record.groupName}</span>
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
        return status ? <Tag color={config.color}>{config.text}</Tag> : <span className="text-slate-400">-</span>;
      },
    },
    {
      title: t('action'),
      valueType: 'option',
      fixed: 'right',
      width: 140,
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setEditingPermission(record);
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
              onClick: () => record.id && deleteMutation.mutate({ id: record.id }),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <>
      <div className="page-container-content flex flex-col" style={{ padding: '0 8px', height: '100%' }}>
        {groupId ? (
          <ListTable<any>
            actionRef={actionRef}
            columns={columns}
            headerTitle={
              group ? (
                <span className="inline-flex items-center gap-2 text-sm font-medium">
                  <span>{group.name}</span>
                  {group.module && (
                    <span className="inline-flex items-center rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-[11px] font-normal text-slate-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-400">
                      {group.module}
                    </span>
                  )}
                </span>
              ) : (
                false
              )
            }
            params={{ groupId }}
            request={async (params) => {
              const query = new PaginationQuery({
                paging: {
                  page: params.current || 1,
                  pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
                },
                formValues: {
                  ...Object.fromEntries(
                    Object.entries(params).filter(
                      ([key]) => !['current', 'pageSize', 'groupId'].includes(key),
                    ),
                  ),
                  group_id: groupId,
                },
              });

              const response = await fetchListPermissions(query);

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
              span: 12,
            }}
            pagination={{
              defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
              showSizeChanger: true,
              showQuickJumper: true,
            }}
            toolBarRender={() => [
              <TableExportButton key="export" fetcher={fetchListPermissions} columns={columns} filename="permissions" />,
              <Popconfirm
                key="syncPermissions"
                title={t('syncConfirmTitle')}
                description={t('syncConfirmDesc')}
                onConfirm={() => syncMutation.mutateAsync()}
                okText={t('common:button.ok')}
                cancelText={t('common:button.cancel')}
              >
                <Button color="orange" variant="outlined" icon={<SyncOutlined />} loading={syncMutation.isPending}>
                  {t('syncPermissions')}
                </Button>
              </Popconfirm>,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setEditingPermission(null);
                  setDrawerMode('create');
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
            size="small"
            bordered
            cardBordered={false}
          />
        ) : (
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%' }}>
            <Empty description={t('selectGroupFirst')} />
          </div>
        )}
      </div>

      <PermissionDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingPermission}
        groupId={groupId!}
        onClose={() => {
          setDrawerOpen(false);
          setEditingPermission(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default PermissionList;
