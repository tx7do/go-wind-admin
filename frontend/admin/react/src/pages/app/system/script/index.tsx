import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { ListTable } from '@go-wind/admin-react';
import { Button, Popover, Switch, Tag, App } from 'antd';
import { ApiOutlined, DeleteOutlined, EditOutlined, PlusOutlined, PlayCircleOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { scriptservicev1_Script as Script } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { fetchListScripts, useDeleteScript, useUpdateScript, useListHookPoints } from '@/api/hooks/script';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { TABLE } from '@go-wind/admin-react';
import { getLanguageOptions, languageColorMap } from './constants';
import ScriptDrawer from './components/ScriptDrawer';
import ScriptLogDrawer from './components/ScriptLogDrawer';
import TestRunModal from './components/TestRunModal';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 脚本管理页面
 */
const ScriptManagement = () => {
  const { t } = useTranslation('script');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();


  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedScript, setSelectedScript] = useState<Script | undefined>();

  const [testRunOpen, setTestRunOpen] = useState(false);
  const [testRunTarget, setTestRunTarget] = useState<Script | undefined>();
  const [logOpen, setLogOpen] = useState(false);

  // 钩子点概览（工具栏弹出卡片）
  const hookPointsQuery = useListHookPoints({
    enabled: false,
  });

  const languageOptions = getLanguageOptions(t);

  const deleteMutation = useDeleteScript({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listScripts'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const toggleMutation = useUpdateScript({
    onSuccess: () => {
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listScripts'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
      actionRef.current?.reload();
    },
  });

  const columns: ProColumns<Script>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 210,
      ellipsis: true,
      copyable: true,
    },
    {
      title: t('language'),
      dataIndex: 'language',
      width: 110,
      valueType: 'select',
      fieldProps: { options: languageOptions },
      render: (_, record) => {
        const lang = record.language;
        if (!lang) return '-';
        return <Tag color={languageColorMap[lang]}>{lang === 'LUA' ? t('languageLua') : t('languageJavascript')}</Tag>;
      },
    },
    {
      title: t('hookPoint'),
      dataIndex: 'hookPoint',
      width: 200,
      ellipsis: true,
      render: (_, record) =>
        record.hookPoint ? (
          <Tag icon={<ApiOutlined />} color="geekblue" className="!m-0 font-mono text-xs">
            {record.hookPoint}
          </Tag>
        ) : (
          <Tag className="!m-0">{t('unmounted')}</Tag>
        ),
    },
    {
      title: t('priority'),
      dataIndex: 'priority',
      width: 80,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <span className="font-mono text-xs tabular-nums">{record.priority ?? 0}</span>
      ),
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
        <Switch
          checked={!!record.isEnabled}
          checkedChildren={t('enabledTag')}
          unCheckedChildren={t('disabledTag')}
          loading={toggleMutation.isPending && toggleMutation.variables?.id === record.id}
          onChange={(checked) => {
            if (!record.id) return;
            toggleMutation.mutate({ id: record.id, values: { isEnabled: checked } });
          }}
        />
      ),
    },
    {
      title: t('critical'),
      dataIndex: 'critical',
      width: 95,
      valueType: 'select',
      fieldProps: {
        options: [
          { label: t('critical'), value: true },
          { label: t('priorityNormal'), value: false },
        ],
      },
      render: (_, record) =>
        record.critical ? <Tag color="red">{t('critical')}</Tag> : <span className="text-slate-400">-</span>,
    },
    {
      title: t('version'),
      dataIndex: 'version',
      width: 75,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <span className="font-mono text-xs tabular-nums">{record.version ?? 1}</span>
      ),
    },
    {
      title: t('description'),
      dataIndex: 'description',
      hideInSearch: true,
      ellipsis: true,
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updatedAt',
      width: 170,
      valueType: 'dateTime',
      hideInSearch: true,
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 250,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'testRun',
              label: t('testRun'),
              icon: <PlayCircleOutlined />,
              onClick: () => {
                setTestRunTarget(record);
                setTestRunOpen(true);
              },
            },
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setDrawerMode('edit');
                setSelectedScript(record);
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
      <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
        <div className="page-container-content flex flex-col">
          <ListTable<Script>
            actionRef={actionRef}
            columns={columns}
            request={async (params, _sorter, _filter) => {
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
              });

              const response = await fetchListScripts(query);

              return {
                data: response.items || [],
                total: Number(response.total || 0),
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
              <TableExportButton key="export" fetcher={fetchListScripts} columns={columns} filename="scripts" />,
              <Popover
                key="hookPoints"
                title={t('hookPointsTitle')}
                trigger="click"
                onOpenChange={(visible) => visible && hookPointsQuery.refetch()}
                content={
                  <div className="w-[340px]">
                    <div className="mb-2.5 flex flex-wrap items-center gap-1.5 text-xs">
                      <span className="text-slate-500 dark:text-slate-400">{t('languages')}:</span>
                      {(hookPointsQuery.data?.languages || []).length === 0 ? (
                        <span className="text-slate-400">-</span>
                      ) : (
                        (hookPointsQuery.data?.languages || []).map((lang) => (
                          <Tag key={lang} className="!m-0 font-mono text-[11px]">
                            {lang}
                          </Tag>
                        ))
                      )}
                    </div>
                    {(hookPointsQuery.data?.items?.length || 0) === 0 ? (
                      <div className="py-2 text-xs text-slate-400">{t('hookPointsEmpty')}</div>
                    ) : (
                      <div className="max-h-60 space-y-1.5 overflow-auto">
                        {(hookPointsQuery.data?.items || []).map((hp) => (
                          <div
                            key={hp.name}
                            className="flex items-center justify-between gap-2 rounded-md border border-slate-200 bg-slate-50/70 px-2.5 py-1.5 dark:border-[#263349] dark:bg-[#161f30]"
                          >
                            <div className="min-w-0">
                              <Tag icon={<ApiOutlined />} color="geekblue" className="!m-0 font-mono text-xs">
                                {hp.name}
                              </Tag>
                              {hp.description ? (
                                <div className="mt-0.5 truncate text-[11px] text-slate-500 dark:text-slate-400">
                                  {hp.description}
                                </div>
                              ) : null}
                            </div>
                            <span className="shrink-0 rounded bg-slate-500/10 px-1.5 py-0.5 text-[11px] text-slate-500 dark:text-slate-300">
                              {t('hookPointScriptCount', { count: hp.scriptCount ?? 0 })}
                            </span>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                }
              >
                <Button>{t('hookPoints')}</Button>
              </Popover>,
              <Button key="logs" onClick={() => setLogOpen(true)}>
                {t('logTitle')}
              </Button>,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setDrawerMode('create');
                  setSelectedScript(undefined);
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
          />
        </div>
      </ContentContainer>

      {/* 脚本编辑/创建抽屉 */}
      <ScriptDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedScript}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedScript(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />

      {/* 试运行对话框 */}
      <TestRunModal
        open={testRunOpen}
        script={testRunTarget}
        onClose={() => {
          setTestRunOpen(false);
          setTestRunTarget(undefined);
        }}
        onSuccess={() => actionRef.current?.reload()}
      />

      {/* 执行日志抽屉 */}
      <ScriptLogDrawer open={logOpen} onClose={() => setLogOpen(false)} />
    </>
  );
};

export default ScriptManagement;
