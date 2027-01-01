import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton, ListTable, PaginationQuery } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Input, Select, Tag, App } from 'antd';
import {
  EditOutlined,
  DeleteOutlined,
  PlusOutlined,
  NodeExpandOutlined,
  NodeCollapseOutlined,
  ReloadOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { fetchListPermissionGroups, useDeletePermissionGroup } from '@/api/hooks/permission-group';
import { getStatusMap, getStatusOptions } from './constants';
import PermissionGroupDrawer from './PermissionGroupDrawer';

interface PermissionGroupListProps {
  currentGroupId: number | null;
  onGroupSelect: (groupId: number, group?: any) => void;
}

/**
 * 权限分组列表（树形表格）
 */
const PermissionGroupList: React.FC<PermissionGroupListProps> = ({
  currentGroupId,
  onGroupSelect,
}) => {
  const { t } = useTranslation('permission-group');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingGroup, setEditingGroup] = useState<any>(null);

  const [treeData, setTreeData] = useState<any[]>([]);
  const [expandedRowKeys, setExpandedRowKeys] = useState<readonly React.Key[]>([]);

  // 自定义紧凑搜索栏（避免 ProTable QueryFilter 在窄分栏下触发 <513px 居中堆叠断点）
  const [filterDraft, setFilterDraft] = useState<{
    name?: string;
    module?: string;
    status?: string;
  }>({});
  const filterRef = useRef<{ name?: string; module?: string; status?: string }>({});

  const applyFilter = () => {
    filterRef.current = { ...filterDraft };
    actionRef.current?.reload();
  };

  const resetFilter = () => {
    setFilterDraft({});
    filterRef.current = {};
    actionRef.current?.reload();
  };

  const statusMap = getStatusMap(t);

  const cleanEmptyChildren = (nodes: any[]): void => {
    nodes.forEach((n) => {
      if (n.children) {
        if (n.children.length === 0) {
          delete n.children;
        } else {
          cleanEmptyChildren(n.children);
        }
      }
    });
  };

  const deleteMutation = useDeletePermissionGroup({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listPermissionGroups'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const handleExpandAll = (data: any[]) => {
    const keys: React.Key[] = [];
    const collectKeys = (items: any[]) => {
      items.forEach((item) => {
        keys.push(item.id as number);
        if (item.children?.length) collectKeys(item.children);
      });
    };
    collectKeys(data);
    setExpandedRowKeys(keys);
  };

  const handleCollapseAll = () => {
    setExpandedRowKeys([]);
  };

  const columns: ProColumns<any>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 150,
      ellipsis: true,
      render: (_, record) => <span className="font-medium">{record.name || '-'}</span>,
    },
    {
      title: t('module'),
      dataIndex: 'module',
      width: 100,
      ellipsis: true,
      render: (_, record) =>
        record.module ? (
          <span className="inline-flex items-center rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300">
            {record.module}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 76,
      valueType: 'select',
      fieldProps: {
        options: getStatusOptions(t),
      },
      render: (_, record) => {
        const status = record.status as keyof typeof statusMap;
        const config = statusMap[status] || { text: status, color: 'default' };
        return status ? <Tag color={config.color} className="!mr-0">{config.text}</Tag> : <span className="text-slate-400">-</span>;
      },
    },
    {
      title: t('action'),
      valueType: 'option',
      fixed: 'right',
      width: 155,
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setEditingGroup(record);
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
      <div className="page-container-content flex flex-col gap-3" style={{ padding: '0 8px', height: '100%' }}>
        <div
          className="rounded-lg px-4 py-3"
          style={{
            backgroundColor: 'var(--ant-color-bg-container)',
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div className="grid grid-cols-2 gap-x-4 gap-y-2.5">
            <div className="flex min-w-0 items-center gap-2">
              <span className="shrink-0 whitespace-nowrap text-xs text-[color:var(--ant-color-text-secondary)]">
                {t('name')}：
              </span>
              <Input
                value={filterDraft.name}
                placeholder="请输入"
                allowClear
                onChange={(e) => setFilterDraft((f) => ({ ...f, name: e.target.value }))}
                onPressEnter={applyFilter}
                className="min-w-0 flex-1"
              />
            </div>
            <div className="flex min-w-0 items-center gap-2">
              <span className="shrink-0 whitespace-nowrap text-xs text-[color:var(--ant-color-text-secondary)]">
                {t('module')}：
              </span>
              <Input
                value={filterDraft.module}
                placeholder="请输入"
                allowClear
                onChange={(e) => setFilterDraft((f) => ({ ...f, module: e.target.value }))}
                onPressEnter={applyFilter}
                className="min-w-0 flex-1"
              />
            </div>
            <div className="flex min-w-0 items-center gap-2">
              <span className="shrink-0 whitespace-nowrap text-xs text-[color:var(--ant-color-text-secondary)]">
                {t('status')}：
              </span>
              <Select
                value={filterDraft.status}
                placeholder="请选择"
                allowClear
                options={getStatusOptions(t)}
                onChange={(v) => setFilterDraft((f) => ({ ...f, status: v }))}
                className="min-w-0 flex-1"
              />
            </div>
            <div className="flex items-center justify-end gap-2">
              <Button type="primary" icon={<SearchOutlined />} onClick={applyFilter}>
                搜索
              </Button>
              <Button type="text" icon={<ReloadOutlined />} onClick={resetFilter}>
                重置
              </Button>
            </div>
          </div>
        </div>
        <ListTable<any>
          actionRef={actionRef}
          columns={columns}
          headerTitle={false}
          request={async () => {
            const formValues = Object.fromEntries(
              Object.entries(filterRef.current).filter(
                ([, val]) => val !== undefined && val !== '',
              ),
            );
            const query = new PaginationQuery({ formValues });

            const response = await fetchListPermissionGroups(query);
            const items = (response.items || []) as any[];
            cleanEmptyChildren(items);
            setTreeData(items);

            const keys: React.Key[] = [];
            const collectKeys = (nodes: any[]) => {
              nodes.forEach((n) => {
                keys.push(n.id as number);
                if (n.children?.length) collectKeys(n.children);
              });
            };
            collectKeys(items);
            setExpandedRowKeys(keys);

            return {
              data: items,
              total: (response as any).total ?? items.length,
              success: true,
            };
          }}
          rowKey="id"
          search={false}
          pagination={false}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListPermissionGroups} columns={columns} filename="permission-groups" />,
            <Button
              key="expandAll"
              icon={<NodeExpandOutlined />}
              size="small"
              onClick={() => handleExpandAll(treeData)}
            >
              {t('expandAll')}
            </Button>,
            <Button
              key="collapseAll"
              icon={<NodeCollapseOutlined />}
              size="small"
              onClick={handleCollapseAll}
            >
              {t('collapseAll')}
            </Button>,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditingGroup(null);
                setDrawerMode('create');
                setDrawerOpen(true);
              }}
            >
              {t('common:button.add')}
            </Button>,
          ]}
          options={{
            density: false,
            fullScreen: false,
            setting: false,
            reload: true,
          }}
          size="small"
          bordered
          cardBordered={false}
          scroll={{ x: 'max-content' }}
          expandable={{
            expandedRowKeys,
            onExpandedRowsChange: (keys) => setExpandedRowKeys(keys),
          }}
          onRow={(record) => ({
            onClick: () => {
              onGroupSelect(record.id, record);
            },
            className: record.id === currentGroupId ? 'ant-table-row-selected' : undefined,
            style: {
              cursor: 'pointer',
            },
          })}
        />
      </div>

      <PermissionGroupDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingGroup}
        onClose={() => {
          setDrawerOpen(false);
          setEditingGroup(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default PermissionGroupList;
