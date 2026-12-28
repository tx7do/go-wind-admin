import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { ListTable } from '@go-wind/admin-react';
import { Segmented, Tag, Button, Typography, App } from 'antd';
import dayjs from 'dayjs';
import {
  EditOutlined,
  DeleteOutlined,
  PlusOutlined,
  UndoOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { identityservicev1_Tenant } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import {
  fetchListTenants,
  fetchTrashTenants,
  useDeleteTenant,
  usePurgeTenant,
  useRestoreTenant,
} from '@/api/hooks/tenant';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import {
  getTenantTypeMap,
  getAuditStatusMap,
  getTenantStatusMap,
  TENANT_TYPE_STATUS,
  AUDIT_STATUS_STATUS,
  TENANT_STATUS_STATUS,
} from './constants';
import TenantDrawer from './components/TenantDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 租户列表页面
 */
const TenantList = () => {
  const { t } = useTranslation('tenant');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();

  const { message } = App.useApp();


  // Drawer 状态管理
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedTenant, setSelectedTenant] = useState<identityservicev1_Tenant | undefined>();

  // 回收站二态（issue #3）：active=在营名录 / trash=已删除（停车）租户
  const [viewMode, setViewMode] = useState<'active' | 'trash'>('active');

  const tenantTypeMap = getTenantTypeMap(t);
  const auditStatusMap = getAuditStatusMap(t);
  const tenantStatusMap = getTenantStatusMap(t);

  // 删除操作
  const deleteMutation = useDeleteTenant({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listTenants'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 回收站：恢复 / 彻底删除
  const restoreMutation = useRestoreTenant({
    onSuccess: () => {
      message.success(t('restoreSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['trashTenants'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });
  const purgeMutation = usePurgeTenant({
    onSuccess: () => {
      message.success(t('purgeSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['trashTenants'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 列配置（ProColumns 提供更丰富的 valueType）
  const columns: ProColumns<identityservicev1_Tenant>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 190,
      ellipsis: true,
      formItemProps: {
        rules: [{ max: 50, message: t('maxChars', { max: 50 }) }],
      },
    },
    {
      title: t('code'),
      dataIndex: 'code',
      width: 180,
      render: (_, record) =>
        record.code ? (
          <Typography.Text
            copyable={{ text: record.code }}
            className="inline-flex max-w-[155px] items-center rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
          >
            {record.code}
          </Typography.Text>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('adminUsername'),
      dataIndex: 'adminUserName',
      width: 150,
      hideInSearch: true,
      render: (_, record) =>
        record.adminUserName ? (
          <span className="font-mono text-xs">{record.adminUserName}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('tenantType'),
      dataIndex: 'type',
      valueType: 'select',
      valueEnum: Object.fromEntries(
        Object.entries(TENANT_TYPE_STATUS).map(([key, status]) => [
          key,
          {
            text: tenantTypeMap[key as keyof typeof tenantTypeMap]?.text || t('typeUnknown'),
            status,
          },
        ]),
      ),
      render: (_, record) => {
        const type = record.type as keyof typeof tenantTypeMap;
        const config = tenantTypeMap[type] || { text: t('typeUnknown'), color: 'default' };
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: t('auditStatus'),
      dataIndex: 'auditStatus',
      valueType: 'select',
      valueEnum: Object.fromEntries(
        Object.entries(AUDIT_STATUS_STATUS).map(([key, status]) => [
          key,
          {
            text: auditStatusMap[key as keyof typeof auditStatusMap]?.text || t('auditUnknown'),
            status,
          },
        ]),
      ),
      render: (_, record) => {
        const status = record.auditStatus as keyof typeof auditStatusMap;
        const config = auditStatusMap[status];
        if (!config) {
          return status ? (
            <Tag className="m-0">{t('auditUnknown')}</Tag>
          ) : (
            <span className="text-slate-400">-</span>
          );
        }
        return (
          <Tag color={config.color} className="m-0">
            {config.text}
          </Tag>
        );
      },
    },
    {
      title: t('status'),
      dataIndex: 'status',
      valueType: 'select',
      valueEnum: Object.fromEntries(
        Object.entries(TENANT_STATUS_STATUS).map(([key, status]) => [
          key,
          {
            text: tenantStatusMap[key as keyof typeof tenantStatusMap]?.text || t('statusUnknown'),
            status,
          },
        ]),
      ),
      render: (_, record) => {
        const status = record.status as keyof typeof tenantStatusMap;
        const config = tenantStatusMap[status] || { text: t('statusUnknown'), color: 'default' };
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 170,
      valueType: 'dateTime',
      hideInSearch: true,
      sorter: true,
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
      title: t('memberCount'),
      dataIndex: 'memberCount',
      width: 96,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <span className="font-mono text-xs tabular-nums">{record.memberCount ?? 0}</span>
      ),
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      hideInSearch: true,
      ellipsis: true,
      render: (_, record) => record.remark || <span className="text-slate-400">-</span>,
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 160,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={
            viewMode === 'trash'
              ? [
                  {
                    key: 'restore',
                    label: t('restore'),
                    icon: <UndoOutlined />,
                    confirm: {
                      title: t('restoreConfirm', { name: record.name }),
                    },
                    onClick: () =>
                      record.id && restoreMutation.mutate({ id: record.id }),
                  },
                  {
                    key: 'purge',
                    label: t('purge'),
                    icon: <DeleteOutlined />,
                    danger: true,
                    confirm: {
                      title: t('purgeConfirmTitle'),
                      description: t('purgeConfirmDesc'),
                    },
                    onClick: () =>
                      record.id && purgeMutation.mutate({ id: record.id }),
                  },
                ]
              : [
                  {
                    key: 'edit',
                    label: t('common:button.edit'),
                    icon: <EditOutlined />,
                    onClick: () => {
                      setDrawerMode('edit');
                      setSelectedTenant(record);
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
                      description: t('deleteConfirmDesc', { name: record.name }),
                    },
                    onClick: () =>
                      record.id && deleteMutation.mutate({ id: record.id }),
                  },
                ]
          }
        />
      ),
    },
  ];

  return (
    <>
      <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
        <div className="page-container-content flex flex-col">
          <ListTable<identityservicev1_Tenant>
            actionRef={actionRef}
            columns={columns}
            request={async (params, sorter, _filter) => {
              // 构建查询对象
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

              // 调用 API（回收站模式下走已删除列表）
              const response =
                viewMode === 'trash'
                  ? await fetchTrashTenants(query)
                  : await fetchListTenants(query);

              // ProTable 要求返回格式：{ data, total, success }
              return {
                data: response.items || [],
                total: Number(response.total ?? 0),
                success: true,
              };
            }}
            rowKey="id"
            search={{ optionRender: searchOptionRender,
              labelWidth: 'auto',
              defaultCollapsed: true,
              span: 4,
            }}
            pagination={{
              defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
              showSizeChanger: true,
              showQuickJumper: true,
            }}
            toolBarRender={() => [
              <Segmented
                key="viewMode"
                size="small"
                value={viewMode}
                onChange={(value) => {
                  setViewMode(value as 'active' | 'trash');
                  actionRef.current?.reload();
                }}
                options={[
                  { label: t('activeTenants'), value: 'active' },
                  { label: t('trash'), value: 'trash' },
                ]}
              />,
              viewMode === 'active' && (
                <TableExportButton key="export" fetcher={fetchListTenants} columns={columns} filename="tenants" />
              ),
              viewMode === 'active' && (
                <Button
                  key="create"
                  type="primary"
                  icon={<PlusOutlined />}
                  onClick={() => {
                    setDrawerMode('create');
                    setSelectedTenant(undefined);
                    setDrawerOpen(true);
                  }}
                >
                  {t('common:button.add')}
                </Button>
              ),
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

            }}
          />
        </div>
      </ContentContainer>

      {/* 租户编辑/创建 Drawer */}
      <TenantDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedTenant}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedTenant(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default TenantList;
