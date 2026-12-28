import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton, ListTable, PaginationQuery, useProTableScrollY } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import SplitPane from '@/components/common/SplitPane';
import { Button, Tag, Typography, App } from 'antd';
import dayjs from 'dayjs';
import {
  EditOutlined,
  DeleteOutlined,
  PlusOutlined,
  NodeExpandOutlined,
  NodeCollapseOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { identityservicev1_OrgUnit as OrgUnit } from '@/api/generated/admin/service/v1';
import { fetchListOrgUnits, useDeleteOrgUnit } from '@/api/hooks/org-unit';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { getStatusMap, getStatusOptions, getOrgTypeMap, getOrgTypeOptions } from './constants';
import OrgDrawer from './components/OrgDrawer';
import OrgList from '../user/list/OrgList';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 组织架构管理页面
 *
 * 树形表格展示组织层级结构，支持搜索、CRUD 操作
 */
const OrgUnitManagement = () => {
  const { t } = useTranslation('org-unit');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const containerRef = useRef<HTMLDivElement>(null);
  const tableScrollY = useProTableScrollY(containerRef);

  // Drawer 状态管理
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedOrg, setSelectedOrg] = useState<OrgUnit | undefined>();

  // 树数据
  const [treeData, setTreeData] = useState<OrgUnit[]>([]);

  // 租户与左树选中态（uint64 字符串；undefined = 全部）
  const [currentTenantId, setCurrentTenantId] = useState<string | undefined>(undefined);
  const [selectedOrgNode, setSelectedOrgNode] = useState<any | null>(null);
  const selectedOrgKey: React.Key | undefined = selectedOrgNode?.id ?? undefined;
  const handleTenantSelect = (tenantId: string | undefined) => {
    setCurrentTenantId(tenantId);
    setSelectedOrgNode(null);
  };
  const handleOrgNodeSelect = (node: any | null) => {
    setSelectedOrgNode(node);
  };

  const statusMap = getStatusMap(t);
  const orgTypeMap = getOrgTypeMap(t);

  // 删除操作
  const deleteMutation = useDeleteOrgUnit({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listOrgUnits'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 清理 API 返回树形数据中的空 children 数组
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

  // 展开全部/折叠全部
  const [expandedRowKeys, setExpandedRowKeys] = useState<readonly React.Key[]>([]);

  const handleExpandAll = (data: OrgUnit[]) => {
    const keys: React.Key[] = [];
    const collectKeys = (items: OrgUnit[]) => {
      items.forEach((item) => {
        keys.push(item.id ?? '');
        if ((item as any).children?.length) {
          collectKeys((item as any).children);
        }
      });
    };
    collectKeys(data);
    setExpandedRowKeys(keys);
  };

  const handleCollapseAll = () => {
    setExpandedRowKeys([]);
  };

  // 列配置
  const columns: ProColumns<OrgUnit>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 220,
      fixed: 'left',
      render: (_, record) => <span className="font-medium">{record.name || '-'}</span>,
    },
    {
      title: t('code'),
      dataIndex: 'code',
      width: 170,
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
      title: t('type'),
      dataIndex: 'type',
      width: 95,
      valueType: 'select',
      fieldProps: {
        options: getOrgTypeOptions(t),
      },
      render: (_, record) => {
        const type = record.type as keyof typeof orgTypeMap;
        const config = orgTypeMap[type] || { text: type, color: 'default' };
        return type ? <Tag color={config.color}>{config.text}</Tag> : <span className="text-slate-400">-</span>;
      },
    },
    {
      title: t('description'),
      dataIndex: 'description',
      width: 220,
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
      title: t('leaderName'),
      dataIndex: 'leaderName',
      width: 110,
      hideInSearch: true,
      render: (_, record) =>
        record.leaderName ? (
          <span className="font-mono text-xs">{record.leaderName}</span>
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
        record.remark ? (
          <span>{record.remark}</span>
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
                setSelectedOrg(record);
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
        <SplitPane>
          <SplitPane.Panel defaultSize="24%" min="16%" max="38%">
            <OrgList
              currentOrgUnitId={undefined}
              currentTenantId={currentTenantId}
              onTenantSelect={handleTenantSelect}
              onOrgSelect={() => {}}
              externalSelectedKey={selectedOrgKey}
              onOrgSelectNode={handleOrgNodeSelect}
            />
          </SplitPane.Panel>
          <SplitPane.Panel>
            <div ref={containerRef} style={{ height: '100%', paddingLeft: 8 }}>
              <ListTable<OrgUnit>
                actionRef={actionRef}
                columns={columns}
                params={{
                  tenant_id: currentTenantId,
                  parentId: selectedOrgNode?.id ? String(selectedOrgNode.id) : undefined,
                }}
                request={async (params, _sorter, _filter) => {
                  const formEntries = Object.entries(params).filter(
                    ([key, value]) =>
                      !['current', 'pageSize'].includes(key) &&
                      value !== undefined &&
                      value !== '',
                  );
                  const query = new PaginationQuery({
                    formValues: Object.fromEntries(formEntries),
                  });

                  const response = await fetchListOrgUnits(query);
                  const items = (response.items || []) as OrgUnit[];
                  cleanEmptyChildren(items as any[]);
                  setTreeData(items);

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
                }}
                pagination={false}
                toolBarRender={() => [
                  <TableExportButton key="export" fetcher={fetchListOrgUnits} columns={columns} filename="org-units" />,
                  <Button
                    key="expandAll"
                    icon={<NodeExpandOutlined />}
                    onClick={() => handleExpandAll(treeData)}
                  >
                    {t('expandAll')}
                  </Button>,
                  <Button key="collapseAll" icon={<NodeCollapseOutlined />} onClick={handleCollapseAll}>
                    {t('collapseAll')}
                  </Button>,
                  <Button
                    key="create"
                    type="primary"
                    icon={<PlusOutlined />}
                    onClick={() => {
                      setDrawerMode('create');
                      setSelectedOrg(undefined);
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
                scroll={{ y: tableScrollY }}
                expandable={{
                  expandedRowKeys,
                  onExpandedRowsChange: (keys) => setExpandedRowKeys(keys),
                }}
              />
            </div>
          </SplitPane.Panel>
        </SplitPane>
      </ContentContainer>

      <OrgDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedOrg}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedOrg(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default OrgUnitManagement;
