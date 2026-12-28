import { useState, useEffect, useRef } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { ListTable } from '@go-wind/admin-react';
import { Button, Select, Tag, Tooltip, App, Empty } from 'antd';
import dayjs from 'dayjs';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { PaginationQuery } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import { fetchListPlanQuotas, useDeletePlanQuota } from '@/api/hooks/plan';
import { getPlanVersionMap, getQuotaTypeMap, getQuotaTypeOptions } from './constants';
import PlanQuotaDrawer from './components/PlanQuotaDrawer';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

interface PlanQuotaListProps {
  planId: number | null;
  plan?: any | null;
}

/** 将字节配额格式化为易读单位（保留原始字节 Tooltip） */
function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return String(bytes);
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(units.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  const val = bytes / Math.pow(1024, i);
  return `${val % 1 === 0 ? val : val.toFixed(1)} ${units[i]}`;
}

/**
 * 套餐配额列表（右侧）
 */
const PlanQuotaList: React.FC<PlanQuotaListProps> = ({ planId, plan }) => {
  const { t } = useTranslation('plan');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const quotaTypeMap = getQuotaTypeMap(t);
  const versionMap = getPlanVersionMap(t);

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingQuota, setEditingQuota] = useState<any>(null);
  const [quotaTypeFilter, setQuotaTypeFilter] = useState<string | undefined>(undefined);

  // 当 planId 变化时自动刷新列表
  useEffect(() => {
    if (planId) {
      actionRef.current?.reload();
    }
  }, [planId]);

  // 删除 mutation
  const deleteMutation = useDeletePlanQuota({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listPlanQuotas'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 列配置
  const columns: ProColumns<any>[] = [
    {
      title: t('quotaTypeLabel'),
      dataIndex: 'quotaType',
      width: 120,
      valueType: 'select',
      fieldProps: {
        options: getQuotaTypeOptions(t),
      },
      render: (_, record) => {
        const item = (quotaTypeMap as Record<string, { text: string; color: string }>)[record.quotaType as string];
        return item ? <Tag color={item.color}>{item.text}</Tag> : '-';
      },
    },
    {
      title: t('quotaValue'),
      dataIndex: 'quotaValue',
      width: 140,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => {
        const num = Number(record.quotaValue ?? 0);
        if (record.quotaType === 'STORAGE') {
          return (
            <Tooltip title={`${num.toLocaleString()} B`}>
              <span className="cursor-help font-mono text-xs font-medium tabular-nums">
                {formatBytes(num)}
              </span>
            </Tooltip>
          );
        }
        return (
          <span className="font-mono text-xs font-medium tabular-nums">
            {num.toLocaleString()}
          </span>
        );
      },
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      valueType: 'dateTime',
      width: 168,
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
      title: t('action'),
      valueType: 'option',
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
                setEditingQuota(record);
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
        {planId ? (
          <ListTable<any>
            actionRef={actionRef}
            columns={columns}
            headerTitle={
              plan ? (
                <span className="inline-flex items-center gap-2 text-sm font-medium">
                  <span>{plan.name}</span>
                  {(() => {
                    const v = (versionMap as Record<string, { text: string; color: string }>)[
                      plan.version as string
                    ];
                    return v ? (
                      <Tag color={v.color} className="m-0">
                        {v.text}
                      </Tag>
                    ) : null;
                  })()}
                </span>
              ) : (
                false
              )
            }
            params={{ planId, quotaType: quotaTypeFilter }}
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
                formValues: {
                  plan_id: planId,
                  ...(params.quotaType ? { quotaType: params.quotaType } : {}),
                },
                orderBy,
              });

              const response = await fetchListPlanQuotas(query);

              return {
                data: response.items || [],
                total: Number(response.total ?? 0),
                success: true,
              };
            }}
            rowKey="id"
            search={false}
            pagination={{
              defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
              showSizeChanger: true,
              showQuickJumper: true,
            }}
            toolBarRender={() => [
              <Select
                key="quotaTypeFilter"
                allowClear
                placeholder={t('quotaTypeLabel')}
                value={quotaTypeFilter}
                onChange={(val) => setQuotaTypeFilter(val)}
                options={getQuotaTypeOptions(t)}
                style={{ width: 140 }}
              />,
              <TableExportButton key="export" fetcher={fetchListPlanQuotas} columns={columns} filename="plan-quotas" />,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setEditingQuota(null);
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
            <Empty description={t('selectPlanFirst')} />
          </div>
        )}
      </div>

      <PlanQuotaDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingQuota}
        planId={planId!}
        plan={plan}
        onClose={() => {
          setDrawerOpen(false);
          setEditingQuota(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default PlanQuotaList;
