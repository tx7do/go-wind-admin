import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton, ListTable, PaginationQuery, TABLE } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { Button, Input, Select, Tag, App } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { fetchListDictTypes, useDeleteDictType } from '@/api/hooks/dict';
import { enableBoolOptions, getEnableColor, getEnableLabel } from './constants';
import DictTypeDrawer from './DictTypeDrawer';

interface DictTypeListProps {
  currentTypeId: number | null;
  onTypeSelect: (type: any) => void;
}

/**
 * 字典类型列表（左侧）
 */
const DictTypeList: React.FC<DictTypeListProps> = ({ currentTypeId, onTypeSelect }) => {
  const { t } = useTranslation('dict-type');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingType, setEditingType] = useState<any>(null);

  // 自定义紧凑 2×2 搜索栏（避免 ProTable QueryFilter 在窄分栏下触发 <513px 居中堆叠断点）
  const [filterDraft, setFilterDraft] = useState<{
    typeName?: string;
    typeCode?: string;
    isEnabled?: boolean;
  }>({});
  const filterRef = useRef<{ typeName?: string; typeCode?: string; isEnabled?: boolean }>({});

  const applyFilter = () => {
    filterRef.current = { ...filterDraft };
    actionRef.current?.reload();
  };

  const resetFilter = () => {
    setFilterDraft({});
    filterRef.current = {};
    actionRef.current?.reload();
  };

  const deleteMutation = useDeleteDictType({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listDictTypes'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<any>[] = [
    {
      title: t('typeName'),
      dataIndex: 'typeName',
    },
    {
      title: t('typeCode'),
      dataIndex: 'typeCode',
      render: (_, record) => (
        <span className="font-mono text-xs">{record.typeCode || '-'}</span>
      ),
    },
    {
      title: t('status'),
      dataIndex: 'isEnabled',
      valueType: 'select',
      fieldProps: {
        options: enableBoolOptions(t),
      },
      render: (_, record) => (
        <Tag color={getEnableColor(record.isEnabled)}>
          {getEnableLabel(t, record.isEnabled)}
        </Tag>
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
                setEditingType(record);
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
              onClick: () => record.id && deleteMutation.mutate({ ids: [record.id] }),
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
                {t('typeName')}：
              </span>
              <Input
                value={filterDraft.typeName}
                placeholder="请输入"
                allowClear
                onChange={(e) => setFilterDraft((f) => ({ ...f, typeName: e.target.value }))}
                onPressEnter={applyFilter}
                className="min-w-0 flex-1"
              />
            </div>
            <div className="flex min-w-0 items-center gap-2">
              <span className="shrink-0 whitespace-nowrap text-xs text-[color:var(--ant-color-text-secondary)]">
                {t('typeCode')}：
              </span>
              <Input
                value={filterDraft.typeCode}
                placeholder="请输入"
                allowClear
                onChange={(e) => setFilterDraft((f) => ({ ...f, typeCode: e.target.value }))}
                onPressEnter={applyFilter}
                className="min-w-0 flex-1"
              />
            </div>
            <div className="flex min-w-0 items-center gap-2">
              <span className="shrink-0 whitespace-nowrap text-xs text-[color:var(--ant-color-text-secondary)]">
                {t('status')}：
              </span>
              <Select
                value={filterDraft.isEnabled}
                placeholder="请选择"
                allowClear
                options={enableBoolOptions(t)}
                onChange={(v) => setFilterDraft((f) => ({ ...f, isEnabled: v }))}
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
          headerTitle={t('dictTypeList')}
          request={async (params) => {
            const formValues = Object.fromEntries(
              Object.entries(filterRef.current).filter(
                ([, val]) => val !== undefined && val !== '',
              ),
            );
            const query = new PaginationQuery({
              paging: {
                page: params.current || 1,
                pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
              },
              formValues,
            });

            const response = await fetchListDictTypes(query);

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
            <TableExportButton key="export" fetcher={fetchListDictTypes} columns={columns} filename="dict-types" />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditingType(null);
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
              onTypeSelect(record);
            },
            className: record.id === currentTypeId ? 'ant-table-row-selected' : undefined,
            style: {
              cursor: 'pointer',
            },
          })}
        />
      </div>

      <DictTypeDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingType}
        onClose={() => {
          setDrawerOpen(false);
          setEditingType(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default DictTypeList;
