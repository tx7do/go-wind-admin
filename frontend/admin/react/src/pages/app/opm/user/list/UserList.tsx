import { useState, useEffect, useRef } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import {
  TableExportButton,
  ListTable,
  PaginationQuery,
  TABLE,
  useAuthStore,
  useUserStore,
  parseResourceHiddenFields,
} from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Tag, App } from 'antd';
import {
  EditOutlined,
  DeleteOutlined,
  PlusOutlined,
  InfoCircleOutlined,
  SafetyOutlined,
  PrinterOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';

import { usePrintTemplateDialog } from '@/components/common/PrintTemplatePrint';
import { fetchListUsers, useDeleteUser } from '@/api/hooks/user';
import { fetchListRoles } from '@/api/hooks/role';
import { fetchListPositions } from '@/api/hooks/position';
import { useAdminResetMfa } from '@/api/hooks/mfa';
import { getUserStatusMap, getUserStatusOptions } from '../constants';
import UserDrawer from './UserDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

interface UserListProps {
  tenantId: string | undefined; // id 均为 uint64，proto3 JSON 下是字符串
  orgUnitId: string | undefined;
}

/**
 * 用户列表（右侧）
 */
const UserList: React.FC<UserListProps> = ({ tenantId, orgUnitId }) => {
  const { t } = useTranslation('user');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const navigate = useNavigate();

  // 行打印定式（docs/print_template.md §5）
  const { node: printDialogNode, print: printRow } = usePrintTemplateDialog();
  const [selectedRows, setSelectedRows] = useState<any[]>([]);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingUser, setEditingUser] = useState<any>(null);
  const [roleOptions, setRoleOptions] = useState<{ label: string; value: string }[]>([]);
  const [positionOptions, setPositionOptions] = useState<{ label: string; value: string }[]>([]);

  const statusMap = getUserStatusMap(t);

  // 加载角色、职位筛选下拉选项
  useEffect(() => {
    const isTenant = tenantId != null && tenantId !== '' && tenantId !== '0';
    fetchListRoles(
      new PaginationQuery({
        paging: { page: 1, pageSize: 200 },
        formValues: isTenant
          ? { status: 'ON', type: 'TENANT', tenant_id: tenantId }
          : { status: 'ON', type: 'SYSTEM' },
      }),
    )
      .then((res) => {
        setRoleOptions(
          (res?.items || []).map((item: any) => ({
            label: item.name || item.code || String(item.id),
            value: String(item.id),
          })),
        );
      })
      .catch((err) => {
        console.error('Failed to load role options for user search:', err);
        setRoleOptions([]);
      });

    fetchListPositions(
      new PaginationQuery({
        paging: { page: 1, pageSize: 200 },
        formValues: isTenant ? { status: 'ON', tenant_id: tenantId } : { status: 'ON' },
      }),
    )
      .then((res) => {
        setPositionOptions(
          (res?.items || []).map((item: any) => ({
            label: item.name || item.code || String(item.id),
            value: String(item.id),
          })),
        );
      })
      .catch((err) => {
        console.error('Failed to load position options for user search:', err);
        setPositionOptions([]);
      });
  }, [tenantId]);

  // 字段权限：当前用户在 User 资源上被隐藏的字段，命中的列整列不渲染
  const hiddenFieldEntries = useUserStore((s) => s.hiddenFields);
  const userHiddenFields = parseResourceHiddenFields(hiddenFieldEntries, 'User');

  // 当 tenantId 或 orgUnitId 变化时自动刷新列表
  useEffect(() => {
    actionRef.current?.reload();
  }, [tenantId, orgUnitId]);

  // 删除 mutation
  const deleteMutation = useDeleteUser({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listUsers'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 管理端救援重置：清空目标用户 TOTP 因子（仅平台侧操作者可见）
  const isPlatformSide = ['0', ''].includes(useAuthStore((s) => s.userInfo?.tenantId ?? ''));
  const adminResetMfa = useAdminResetMfa({
    onSuccess: () => {
      message.success(t('resetMfaSuccess'));
      actionRef.current?.reload();
    },
    onError: (err: Error) => message.error(err.message || t('resetMfaFailed')),
  });

  const columns: ProColumns<any>[] = ([
    {
      title: t('username'),
      dataIndex: 'username',
      width: 150,
      fixed: 'left',
      ellipsis: true,
      render: (_, record) =>
        record.username ? (
          <button
            type="button"
            className="cursor-pointer border-0 bg-transparent p-0 font-mono text-xs font-medium text-blue-600 transition-colors hover:underline dark:text-blue-400"
            onClick={() => navigate(`/opm/users/detail/${record.id}`)}
          >
            {record.username}
          </button>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('realname'),
      dataIndex: 'realname',
      width: 110,
      ellipsis: true,
      render: (_, record) =>
        record.realname ? (
          <span>{record.realname}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('nickname'),
      dataIndex: 'nickname',
      width: 120,
      ellipsis: true,
      render: (_, record) =>
        record.nickname ? (
          <span>{record.nickname}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('email'),
      dataIndex: 'email',
      width: 190,
      ellipsis: true,
      render: (_, record) =>
        record.email ? (
          <span className="font-mono text-xs">{record.email}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('mobile'),
      dataIndex: 'mobile',
      width: 130,
      render: (_, record) =>
        record.mobile ? (
          <span className="font-mono text-xs tabular-nums">{record.mobile}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('orgUnitIds'),
      dataIndex: 'orgUnitNames',
      width: 130,
      hideInSearch: true,
      render: (_, record) => {
        const names: string[] = record.orgUnitNames || [];
        if (names.length === 0) return <span className="text-slate-400">-</span>;
        return (
          <div className="flex flex-wrap gap-1">
            {names.map((name, idx) => (
              <Tag key={idx} className="!m-0">
                {name}
              </Tag>
            ))}
          </div>
        );
      },
    },
    {
      title: t('positionIds'),
      dataIndex: 'positionNames',
      width: 130,
      hideInSearch: true,
      render: (_, record) => {
        const names: string[] = record.positionNames || [];
        if (names.length === 0) return <span className="text-slate-400">-</span>;
        return (
          <div className="flex flex-wrap gap-1">
            {names.map((name, idx) => (
              <Tag key={idx} color="blue" className="!m-0">
                {name}
              </Tag>
            ))}
          </div>
        );
      },
    },
    {
      title: t('roleIds'),
      dataIndex: 'roleNames',
      width: 120,
      hideInSearch: true,
      render: (_, record) => {
        const names: string[] = record.roleNames || [];
        if (names.length === 0) return <span className="text-slate-400">-</span>;
        return (
          <div className="flex flex-wrap gap-1">
            {names.map((name, idx) => (
              <Tag key={idx} color="purple" className="!m-0">
                {name}
              </Tag>
            ))}
          </div>
        );
      },
    },
    {
      title: t('roleIds'),
      dataIndex: 'role_id',
      hideInTable: true,
      valueType: 'select',
      fieldProps: {
        options: roleOptions,
        showSearch: true,
        allowClear: true,
        optionFilterProp: 'label',
      },
    },
    {
      title: t('positionIds'),
      dataIndex: 'position_id',
      hideInTable: true,
      valueType: 'select',
      fieldProps: {
        options: positionOptions,
        showSearch: true,
        allowClear: true,
        optionFilterProp: 'label',
      },
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 90,
      valueType: 'select',
      fieldProps: {
        options: getUserStatusOptions(t),
      },
      render: (_, record) => {
        const status = record.status as string;
        const config = statusMap[status] || { text: status, color: 'default' };
        return status ? <Tag color={config.color}>{config.text}</Tag> : <span className="text-slate-400">-</span>;
      },
    },
    {
      title: t('lastLoginAt'),
      dataIndex: 'lastLoginAt',
      width: 168,
      hideInSearch: true,
      render: (_, record) =>
        record.lastLoginAt ? (
          <span className="font-mono text-xs tabular-nums">
            {formatTimestamp(record.lastLoginAt)}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 168,
      hideInSearch: true,
      render: (_, record) =>
        record.createdAt ? (
          <span className="font-mono text-xs tabular-nums">
            {formatTimestamp(record.createdAt)}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      width: 180,
      hideInSearch: true,
      ellipsis: true,
      render: (_, record) =>
        record.remark ? (
          <span>{record.remark}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 260,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'detail',
              label: t('detail'),
              icon: <InfoCircleOutlined />,
              onClick: () => navigate(`/opm/users/detail/${record.id}`),
            },
            {
              key: 'print',
              label: t('printTemplate:print'),
              icon: <PrinterOutlined />,
              onClick: () => printRow('system/user', record),
            },
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setEditingUser(record);
                setDrawerMode('edit');
                setDrawerOpen(true);
              },
            },
            {
              key: 'reset-mfa',
              label: t('resetMfa'),
              icon: <SafetyOutlined />,
              hidden: !isPlatformSide,
              confirm: { title: t('resetMfaConfirmTitle'), description: t('resetMfaConfirmDesc') },
              onClick: () =>
                record.id && adminResetMfa.mutate({ userId: record.id, method: 'TOTP' } as any),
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
              onClick: () => record.id && deleteMutation.mutate(record.id),
            },
          ]}
        />
      ),
    },
  ] satisfies ProColumns<any>[]).filter((col) => {
    const key = typeof col.dataIndex === 'string' ? col.dataIndex : undefined;
    return !key || !userHiddenFields.has(key);
  });

  return (
    <>
      <div
        className="page-container-content flex flex-col"
        style={{ padding: '0 0 0 8px', height: '100%' }}
      >
        <ListTable<any>
          actionRef={actionRef}
          columns={columns}
          headerTitle={false}
          params={{ tenantId, orgUnitId }}
          request={async (params) => {
            const formValues: Record<string, any> = {
              ...Object.fromEntries(
                Object.entries(params).filter(
                  ([key]) => !['current', 'pageSize', 'tenantId', 'orgUnitId'].includes(key),
                ),
              ),
            };
            if (tenantId != null) {
              formValues.tenant_id = tenantId;
            }
            if (orgUnitId != null) {
              formValues.org_unit_id = orgUnitId;
            }
            const query = new PaginationQuery({
              paging: {
                page: params.current || 1,
                pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
              },
              formValues,
            });

            const response = await fetchListUsers(query);

            return {
              data: response.items || [],
              total: Number(response.total ?? 0),
              success: true,
            };
          }}
          rowKey="id"
          rowSelection={{
            onChange: (_keys, rows) => setSelectedRows(rows),
            selections: true,
          }}
          search={{
            optionRender: searchOptionRender,
            labelWidth: 'auto',
            defaultCollapsed: true,
          }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
            showQuickJumper: true,
          }}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListUsers} columns={columns} filename="users" />,
            <Button
              key="print-batch"
              icon={<PrinterOutlined />}
              disabled={selectedRows.length === 0}
              onClick={() => printRow('system/user', selectedRows)}
            >
              {t('printTemplate:batchPrint')}
            </Button>,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditingUser(null);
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
      </div>

      <UserDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingUser}
        tenantId={tenantId}
        onClose={() => {
          setDrawerOpen(false);
          setEditingUser(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />

      {printDialogNode}
    </>
  );
};

export default UserList;

/**
 * 格式化 wellKnownTimestamp（秒级或毫秒级时间戳）
 */
function formatTimestamp(ts: any): string {
  if (!ts) return '-';
  let ms: number;
  if (typeof ts === 'object' && ts.seconds !== undefined) {
    ms = Number(ts.seconds) * 1000 + Math.floor((ts.nanos || 0) / 1e6);
  } else if (typeof ts === 'number') {
    ms = ts > 1e12 ? ts : ts * 1000;
  } else if (typeof ts === 'string') {
    ms = new Date(ts).getTime();
  } else {
    return '-';
  }
  const d = new Date(ms);
  if (isNaN(d.getTime())) return '-';
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}
