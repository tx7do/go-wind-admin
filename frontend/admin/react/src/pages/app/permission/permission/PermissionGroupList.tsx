import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton, ListTable, PaginationQuery } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Tag, App } from 'antd';
import {
  EditOutlined,
  DeleteOutlined,
  PlusOutlined,
  NodeExpandOutlined,
  NodeCollapseOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { fetchListPermissionGroups, useDeletePermissionGroup } from '@/api/hooks/permission-group';
import { getStatusMap, getStatusOptions } from './constants';
import PermissionGroupDrawer from './PermissionGroupDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';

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
      width: 180,
      ellipsis: true,
      render: (_, record) => <span className="font-medium">{record.name || '-'}</span>,
    },
    {
      title: t('module'),
      dataIndex: 'module',
      width: 150,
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
      width: 84,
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
      width: 136,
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
      <div className="page-container-content flex flex-col" style={{ padding: '0 8px', height: '100%' }}>
        <ListTable<any>
          actionRef={actionRef}
          columns={columns}
          headerTitle={false}
          request={async (params) => {
            const query = new PaginationQuery({
              formValues: Object.fromEntries(
                Object.entries(params).filter(
                  ([key]) => !['current', 'pageSize'].includes(key),
                ),
              ),
            });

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
          search={{
            optionRender: searchOptionRender,
            labelWidth: 'auto',
            defaultCollapsed: false,
            collapseRender: false,
            span: 8,
          }}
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
