import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { ListTable } from '@go-wind/admin-react';
import { Button, Divider, Popconfirm, Tag, Switch, App, Tooltip } from 'antd';
import { EditOutlined,
  DeleteOutlined,
  PlusOutlined,
  CaretRightOutlined,
  PauseOutlined,
  ReloadOutlined,
  CloudServerOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { taskservicev1_Task as Task } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import {
  fetchListTasks,
  useDeleteTask,
  useUpdateTask,
  useControlTask,
  useStartAllTasks,
  useStopAllTasks,
  useRestartAllTasks,
} from '@/api/hooks/task';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import SystemTasksModal from './SystemTasksModal';
import {
  describeCronSpec,
  getEnableOptions,
  getTaskTypeMap,
  getTaskTypeOptions,
} from './constants';
import TaskDrawer from './components/TaskDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';
import JsonHighlight from '@/components/common/JsonHighlight';

/**
 * 任务管理页面
 */
const TaskManagement = () => {
  const { t } = useTranslation('task');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();


  // Drawer 状态管理
const [sysTasksOpen, setSysTasksOpen] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedTask, setSelectedTask] = useState<Task | undefined>();

  const taskTypeMap = getTaskTypeMap(t);

  // 删除操作
  const deleteMutation = useDeleteTask({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listTasks'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 更新操作（用于启用/禁用切换）
  const updateMutation = useUpdateTask();

  // 记录当前正在切换启用/禁用的任务 id，使该行的 Switch 显示 loading，
  // 而不是所有行共享 updateMutation.isPending 导致全部开关同时转圈。
  const [loadingTaskId, setLoadingTaskId] = useState<string | undefined>(undefined);

  // 控制单个任务
  const controlMutation = useControlTask({
    onSuccess: () => {
      message.success(t('operationSuccess'));
      actionRef.current?.reload();
    },
    onError: () => {
      message.error(t('operationFailed'));
    },
  });

  // 全部启动
  const startAllMutation = useStartAllTasks({
    onSuccess: () => {
      message.success(t('operationSuccess'));
      actionRef.current?.reload();
    },
    onError: () => {
      message.error(t('operationFailed'));
    },
  });

  // 全部停止
  const stopAllMutation = useStopAllTasks({
    onSuccess: () => {
      message.success(t('operationSuccess'));
      actionRef.current?.reload();
    },
    onError: () => {
      message.error(t('operationFailed'));
    },
  });

  // 全部重启
  const restartAllMutation = useRestartAllTasks({
    onSuccess: () => {
      message.success(t('operationSuccess'));
      actionRef.current?.reload();
    },
    onError: () => {
      message.error(t('operationFailed'));
    },
  });

  // 启用/禁用切换（id 为 uint64 字符串，直接透传）
  const handleEnableChange = async (record: Task, checked: boolean) => {
    setLoadingTaskId(record.id);
    try {
      await updateMutation.mutateAsync({
        id: record.id!,
        values: { enable: checked },
      });
      await controlMutation.mutateAsync({
        typeName: record.typeName as string,
        controlType: checked ? 'Start' : 'Stop',
      });
      message.success(t('updateStatusSuccess'));
      actionRef.current?.reload();
    } catch (error) {
      console.error('Failed to update task status:', error);
      message.error(t('updateStatusFailed'));
    } finally {
      setLoadingTaskId(undefined);
    }
  };

  // 列配置
  const columns: ProColumns<Task>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 180,
      ellipsis: true,
      render: (_, record) => record.name || record.typeName || '-',
    },
    {
      title: t('typeName'),
      dataIndex: 'typeName',
      width: 190,
      ellipsis: true,
      render: (_, record) => (
        <span className="font-mono text-xs">{record.typeName || '-'}</span>
      ),
    },
    {
      title: t('type'),
      dataIndex: 'type',
      width: 110,
      valueType: 'select',
      fieldProps: {
        options: getTaskTypeOptions(t),
      },
      render: (_, record) => {
        const type = record.type as keyof typeof taskTypeMap;
        const config = taskTypeMap[type] || { text: type, color: 'default' };
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: t('taskPayload'),
      dataIndex: 'taskPayload',
      hideInSearch: true,
      ellipsis: true,
      render: (_, record) =>
        record.taskPayload ? (
          <Tooltip
            styles={{ container: { maxWidth: 420 } }}
            title={
              <JsonHighlight
                value={record.taskPayload}
                className="m-0 max-h-60 overflow-auto whitespace-pre-wrap break-all font-mono text-xs leading-relaxed"
              />
            }
          >
            <div className="truncate font-mono text-xs">
              <JsonHighlight
                value={record.taskPayload}
                format={false}
                className="m-0 inline whitespace-nowrap font-mono text-xs"
              />
            </div>
          </Tooltip>
        ) : (
          '-'
        ),
    },
    {
      title: t('cronSpec'),
      dataIndex: 'cronSpec',
      hideInSearch: true,
      width: 160,
      render: (_, record) => {
        if (!record.cronSpec) return '-';
        const desc = describeCronSpec(record.cronSpec, t);
        return (
          <div className="flex flex-col items-start gap-0.5 leading-tight">
            <span className="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs">
              {record.cronSpec}
            </span>
            {desc ? (
              <span className="text-[11px] text-slate-500 dark:text-slate-400">{desc}</span>
            ) : null}
          </div>
        );
      },
    },
    {
      title: t('enable'),
      dataIndex: 'enable',
      width: 100,
      valueType: 'select',
      fieldProps: {
        options: getEnableOptions(t),
      },
      render: (_, record) => (
        <Switch
          checked={record.enable as boolean}
          loading={loadingTaskId === record.id}
          onChange={(checked) => handleEnableChange(record, checked)}
        />
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 180,
      valueType: 'dateTime',
      hideInSearch: true,
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      hideInSearch: true,
      ellipsis: true,
    },
    {
      title: t('action'),
      valueType: 'option',
      // 行内 3 钮（编辑/启动/停止）+ 图标「更多」实测需 241px；310 是按全量四钮给的，
      // 第 4 钮收进下拉后列内 dead space ~70px，按钮视觉上偏在一边
      width: 250,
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
                setSelectedTask(record);
                setDrawerOpen(true);
              },
            },
            {
              key: 'start',
              label: t('start'),
              icon: <CaretRightOutlined />,
              success: true,
              // 取 §2.1 的文字档而不是 var(--ant-color-success)：浅色 success #57D188 在白底实测
              // 只有 1.93:1（旧值 #52c41a 也才 2.27:1），连图标的 3:1 档都不够
              confirm: {
                title: t('startTaskConfirmTitle'),
                description: t('startTaskConfirmDesc', { moduleName: t('moduleName') }),
              },
              onClick: () =>
                controlMutation.mutate({ typeName: record.typeName as string, controlType: 'Start' }),
            },
            {
              key: 'stop',
              label: t('stop'),
              icon: <PauseOutlined />,
              danger: true,
              confirm: {
                title: t('stopTaskConfirmTitle'),
                description: t('stopTaskConfirmDesc', { moduleName: t('moduleName') }),
              },
              onClick: () =>
                controlMutation.mutate({ typeName: record.typeName as string, controlType: 'Stop' }),
            },
            {
              key: 'restart',
              label: t('restart'),
              icon: <ReloadOutlined />,
              confirm: {
                title: t('restartTaskConfirmTitle'),
                description: t('restartTaskConfirmDesc', { moduleName: t('moduleName') }),
              },
              onClick: () =>
                controlMutation.mutate({
                  typeName: record.typeName as string,
                  controlType: 'Restart',
                }),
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
        <div className="page-container-content flex flex-col">
          <ListTable<Task>
            actionRef={actionRef}
            columns={columns}
            request={async (params, _sorter, _filter) => {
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
              });

              const response = await fetchListTasks(query);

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
            pagination={false}
            toolBarRender={() => [
              <Button
                key="sysTasks"
                icon={<CloudServerOutlined />}
                onClick={() => setSysTasksOpen(true)}
              >
                {t('sysTasksButton')}
              </Button>,
              <Divider key="div-1" orientation="vertical" className="!mx-0" />,
              <Popconfirm
                key="startAll"
                title={t('startAllConfirmTitle')}
                description={t('startAllConfirmDesc', { moduleName: t('moduleName') })}
                onConfirm={() => startAllMutation.mutate()}
                okText={t('common:button.ok')}
                cancelText={t('common:button.cancel')}
              >
                <Button color="green" variant="outlined" icon={<CaretRightOutlined />} loading={startAllMutation.isPending}>
                  {t('startAll')}
                </Button>
              </Popconfirm>,
              <Popconfirm
                key="stopAll"
                title={t('stopAllConfirmTitle')}
                description={t('stopAllConfirmDesc', { moduleName: t('moduleName') })}
                onConfirm={() => stopAllMutation.mutate()}
                okText={t('common:button.ok')}
                cancelText={t('common:button.cancel')}
              >
                <Button color="danger" variant="outlined" icon={<PauseOutlined />} loading={stopAllMutation.isPending}>
                  {t('stopAll')}
                </Button>
              </Popconfirm>,
              <Popconfirm
                key="restartAll"
                title={t('restartAllConfirmTitle')}
                description={t('restartAllConfirmDesc', { moduleName: t('moduleName') })}
                onConfirm={() => restartAllMutation.mutate()}
                okText={t('common:button.ok')}
                cancelText={t('common:button.cancel')}
              >
                <Button color="orange" variant="outlined" icon={<ReloadOutlined />} loading={restartAllMutation.isPending}>
                  {t('restartAll')}
                </Button>
              </Popconfirm>,
              <Divider key="div-2" orientation="vertical" className="!mx-0" />,
              <TableExportButton key="export" fetcher={fetchListTasks} columns={columns} filename="tasks" />,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setDrawerMode('create');
                  setSelectedTask(undefined);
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
      <SystemTasksModal
        open={sysTasksOpen}
        onClose={() => setSysTasksOpen(false)}
      />

      {/* 任务编辑/创建 Drawer */}
      <TaskDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedTask}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedTask(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default TaskManagement;
