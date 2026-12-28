import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { ListTable } from '@go-wind/admin-react';
import { Button, Tag, App } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { PaginationQuery } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import { fetchListPlans, useDeletePlan } from '@/api/hooks/plan';
import {
  getPlanVersionMap,
  getPlanVersionOptions,
  getExpiryPolicyMap,
  getExpiryPolicyOptions,
} from './constants';
import PlanDrawer from './components/PlanDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';

interface PlanListProps {
  currentPlanId: number | null;
  onPlanSelect: (plan: any) => void;
}

/**
 * 套餐目录列表（左侧）
 */
const PlanList: React.FC<PlanListProps> = ({ currentPlanId, onPlanSelect }) => {
  const { t } = useTranslation('plan');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingPlan, setEditingPlan] = useState<any>(null);

  const versionMap = getPlanVersionMap(t);
  const expiryPolicyMap = getExpiryPolicyMap(t);

  // 删除 mutation
  const deleteMutation = useDeletePlan({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listPlans'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 列配置（精简主视图列，避免半屏截断；次要列收进列设置/导出）
  const columns: ProColumns<any>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 120,
      ellipsis: true,
    },
    {
      title: t('versionLabel'),
      dataIndex: 'version',
      width: 96,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: getPlanVersionOptions(t),
      },
      render: (_, record) => {
        const item = (versionMap as Record<string, { text: string; color: string }>)[
          record.version as string
        ];
        return item ? (
          <Tag color={item.color} className="m-0">
            {item.text}
          </Tag>
        ) : (
          <span className="text-slate-400">-</span>
        );
      },
    },
    {
      title: t('expiryPolicyLabel'),
      dataIndex: 'expiryPolicy',
      width: 112,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: getExpiryPolicyOptions(t),
      },
      render: (_, record) => {
        const item = (expiryPolicyMap as Record<string, { text: string; color: string }>)[
          record.expiryPolicy as string
        ];
        return item ? (
          <Tag color={item.color} className="m-0">
            {item.text}
          </Tag>
        ) : (
          <span className="text-slate-400">-</span>
        );
      },
    },
    {
      title: t('dataRetentionDays'),
      dataIndex: 'dataRetentionDays',
      width: 100,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <span className="font-mono text-xs tabular-nums">{record.dataRetentionDays ?? 0}</span>
      ),
    },
    {
      title: t('description'),
      dataIndex: 'description',
      hideInSearch: true,
      hideInTable: true,
      ellipsis: true,
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      hideInSearch: true,
      hideInTable: true,
      ellipsis: true,
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      valueType: 'dateTime',
      hideInSearch: true,
      hideInTable: true,
      sorter: true,
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 140,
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
                setEditingPlan(record);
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
          headerTitle={t('planList')}
          request={async (params, sorter) => {
            const orderBy: string[] = [];
            if (sorter && Object.keys(sorter).length > 0) {
              for (const key in sorter) {
                orderBy.push((sorter[key] === 'ascend' ? '' : '-') + key);
              }
            }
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
              orderBy,
            });

            const response = await fetchListPlans(query);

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
            span: 8,
          }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
            showQuickJumper: true,
          }}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListPlans} columns={columns} filename="plans" />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditingPlan(null);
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
          onRow={(record) => ({
            onClick: () => {
              onPlanSelect(record);
            },
            className: record.id === currentPlanId ? 'ant-table-row-selected' : undefined,
            style: {
              cursor: 'pointer',
            },
          })}
        />
      </div>

      <PlanDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingPlan}
        onClose={() => {
          setDrawerOpen(false);
          setEditingPlan(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default PlanList;
