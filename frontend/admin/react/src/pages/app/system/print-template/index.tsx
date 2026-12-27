import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { ListTable } from '@go-wind/admin-react';
import { Tag, Button, App, Typography } from 'antd';
import {
  EditOutlined,
  DeleteOutlined,
  CopyOutlined,
  PlusOutlined,
  RobotOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { printservicev1_PrintTemplate as PrintTemplate } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import { fetchListPrintTemplates, useDeletePrintTemplate } from '@/api/hooks/print-template';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { orientationLabel } from './constants';
import TemplateDesignerDrawer from './components/TemplateDesignerDrawer';
import AiGenerateModal from './components/AiGenerateModal';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 打印模板管理页（单据打印设计器 TemplateData 载体；内置模板禁删可复制派生）
 */
const PrintTemplateManagement = () => {
  const { t } = useTranslation('printTemplate');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();


  // Drawer 状态管理
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit' | 'copy' | 'ai-generate'>('create');
  const [selectedTemplate, setSelectedTemplate] = useState<PrintTemplate | undefined>();
  const [aiModalOpen, setAiModalOpen] = useState(false);

  // 删除操作
  const deleteMutation = useDeletePrintTemplate({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listPrintTemplates'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 列配置
  const columns: ProColumns<PrintTemplate>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 210,
      ellipsis: true,
    },
    {
      title: t('code'),
      dataIndex: 'code',
      width: 220,
      ellipsis: true,
      render: (_, record) =>
        record.code ? (
          <Typography.Text
            className="font-mono text-xs"
            copyable={{ text: record.code }}
            ellipsis={{ tooltip: record.code }}
          >
            {record.code}
          </Typography.Text>
        ) : (
          '-'
        ),
    },
    {
      title: t('resourceKey'),
      dataIndex: 'resourceKey',
      width: 170,
      render: (_, record) =>
        record.resourceKey ? (
          <span className="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs">
            {record.resourceKey}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('paperSize'),
      dataIndex: 'paperSize',
      width: 100,
      hideInSearch: true,
      render: (_, record) =>
        record.paperSize ? (
          <span className="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs">
            {record.paperSize}
          </span>
        ) : (
          '-'
        ),
    },
    {
      title: t('orientation'),
      dataIndex: 'orientation',
      width: 100,
      hideInSearch: true,
      render: (_, record) => orientationLabel(t, record.orientation),
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      width: 95,
      valueType: 'select',
      fieldProps: {
        options: [
          { label: t('enabledTag'), value: true },
          { label: t('disabledTag'), value: false },
        ],
      },
      render: (_, record) => (
        <Tag color={record.isEnabled ? 'success' : 'default'}>
          {record.isEnabled ? t('enabledTag') : t('disabledTag')}
        </Tag>
      ),
    },
    {
      title: t('isBuiltIn'),
      dataIndex: 'isBuiltIn',
      width: 95,
      valueType: 'select',
      fieldProps: {
        options: [
          { label: t('builtInTag'), value: true },
          { label: t('customTag'), value: false },
        ],
      },
      render: (_, record) => (
        <Tag color={record.isBuiltIn ? 'gold' : 'default'}>
          {record.isBuiltIn ? t('builtInTag') : t('customTag')}
        </Tag>
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 180,
      valueType: 'dateTime',
      hideInSearch: true,
      sorter: true,
    },
    {
      title: t('action'),
      valueType: 'option',
      // 编辑+复制+删除 三个图标+文字按钮实测需 212px，200 会被单元格 ellipsis
      // 把「删除」裁成省略号（视觉上像多了个「…」触发器）
      width: 220,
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
                setDrawerMode('edit');
                setSelectedTemplate(record);
                setDrawerOpen(true);
              },
            },
            {
              key: 'copy',
              label: t('common:button.copy'),
              icon: <CopyOutlined />,
              onClick: () => {
                setDrawerMode('copy');
                setSelectedTemplate(record);
                setDrawerOpen(true);
              },
            },
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              hidden: !!record.isBuiltIn,
              confirm: {
                title: t('deleteConfirmTitle'),
                description: t('deleteConfirmDesc', { name: record.name || record.code || '' }),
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
          <ListTable<PrintTemplate>
            actionRef={actionRef}
            columns={columns}
            request={async (params, sorter, _filter) => {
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

              const response = await fetchListPrintTemplates(query);

              return {
                data: response.items || [],
                total: Number(response.total ?? 0),
                success: true,
              };
            }}
            rowKey="id"
            search={{ optionRender: searchOptionRender,
              labelWidth: 'auto',
              defaultCollapsed: false, collapseRender: false,
            }}
            pagination={{
              defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
              showSizeChanger: true,
              showQuickJumper: true,
            }}
            toolBarRender={() => [
              <TableExportButton
                key="export"
                fetcher={fetchListPrintTemplates}
                columns={columns}
                filename="print-templates"
              />,
              <Button
                key="ai-generate"
                icon={<RobotOutlined />}
                onClick={() => setAiModalOpen(true)}
              >
                {t('aiGenerate')}
              </Button>,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setDrawerMode('create');
                  setSelectedTemplate(undefined);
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
            scroll={{

              // 与列宽总和保持一致（80+200+200+160+110+110+100+100+180+220）：声明值
              // 小于实际列宽时，rc-table 给表头/表体的宽度基准不一致，固定右列的
              // sticky 落点会差出一个滚动条宽度（表头比表体左偏，用户截图的「错位」）
              x: 1390,
            }}
          />
        </div>
      </ContentContainer>

      {/* 模板设计器 Drawer（create/edit/copy/ai-generate 四态） */}
      <TemplateDesignerDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedTemplate}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedTemplate(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />

      {/* AI 一句话生成（M4-1）：产物确认交给设计器抽屉（ai-generate 模式），保存走 Create */}
      <AiGenerateModal
        open={aiModalOpen}
        onClose={() => setAiModalOpen(false)}
        onGenerated={(template) => {
          setDrawerMode('ai-generate');
          setSelectedTemplate(template);
          setDrawerOpen(true);
        }}
      />
    </>
  );
};

export default PrintTemplateManagement;
