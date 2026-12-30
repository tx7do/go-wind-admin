import { Button, Modal, Skeleton, Table, Tag, Typography } from 'antd';
import type { TableColumnsType } from 'antd';
import { CheckCircleOutlined, ReloadOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { formatDateTime } from '@go-wind/admin-react';
import { useInspectSystemTasks } from '@/api/hooks/task-monitor';
import { describeCronSpec } from './constants';

const { Text } = Typography;

/**
 * 系统级常驻任务弹窗（方案 C'：只读 asynq Inspector，零新表）。
 */
const SystemTasksModal = ({
  open,
  onClose,
}: {
  open: boolean;
  onClose: () => void;
}) => {
  const { t } = useTranslation('task');
  const inspectQuery = useInspectSystemTasks({ enabled: open });

  const scheduleColumns: TableColumnsType<Record<string, any>> = [
    {
      title: t('sysTaskType'),
      dataIndex: 'taskType',
      render: (value: string) => (
        <Tag color="geekblue" className="!m-0 font-mono text-xs">
          {value}
        </Tag>
      ),
    },
    {
      title: t('sysTaskCron'),
      dataIndex: 'cronSpec',
      width: 190,
      render: (value: string) => {
        if (!value) return '-';
        const desc = describeCronSpec(value, t);
        return (
          <div className="flex flex-col items-start gap-0.5 leading-tight">
            <span className="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs">
              {value}
            </span>
            {desc ? (
              <span className="text-[11px] text-slate-500 dark:text-slate-400">{desc}</span>
            ) : null}
          </div>
        );
      },
    },
    {
      title: t('sysTaskNext'),
      dataIndex: 'nextEnqueueAt',
      width: 165,
      render: (value: string) =>
        value ? <span className="font-mono text-xs tabular-nums">{formatDateTime(value)}</span> : '-',
    },
    {
      title: t('sysTaskPrev'),
      dataIndex: 'prevEnqueueAt',
      width: 165,
      render: (value: string) =>
        value ? (
          <span className="font-mono text-xs tabular-nums">{formatDateTime(value)}</span>
        ) : (
          <Text type="secondary" className="text-xs">
            {t('sysTaskNeverRun')}
          </Text>
        ),
    },
  ];

  const summaryColumns: TableColumnsType<Record<string, any>> = [
    {
      title: t('sysTaskType'),
      dataIndex: 'taskType',
      render: (value: string) => (
        <Tag color="geekblue" className="!m-0 font-mono text-xs">
          {value}
        </Tag>
      ),
    },
    {
      title: t('sysTaskActive'),
      dataIndex: 'active',
      width: 80,
      align: 'center',
      render: (value: number) => <span className="font-mono tabular-nums">{value ?? 0}</span>,
    },
    {
      title: t('sysTaskPending'),
      dataIndex: 'pending',
      width: 80,
      align: 'center',
      render: (value: number) => <span className="font-mono tabular-nums">{value ?? 0}</span>,
    },
    {
      title: t('sysTaskRetry'),
      dataIndex: 'retry',
      width: 80,
      align: 'center',
      render: (value: number) =>
        value > 0 ? (
          <Tag color="warning" className="!m-0 min-w-[28px] text-center font-mono tabular-nums">
            {value}
          </Tag>
        ) : (
          <span className="font-mono tabular-nums text-slate-400">{value ?? 0}</span>
        ),
    },
    {
      title: t('sysTaskArchived'),
      dataIndex: 'archived',
      width: 80,
      align: 'center',
      render: (value: number) =>
        value > 0 ? (
          <Tag color="error" className="!m-0 min-w-[28px] text-center font-mono tabular-nums">
            {value}
          </Tag>
        ) : (
          <span className="font-mono tabular-nums text-slate-400">{value ?? 0}</span>
        ),
    },
  ];

  const failureColumns: TableColumnsType<Record<string, any>> = [
    {
      title: t('sysTaskType'),
      dataIndex: 'taskType',
      width: 170,
      render: (value: string) => (
        <span className="font-mono text-xs">{value || '-'}</span>
      ),
    },
    {
      title: t('sysTaskState'),
      dataIndex: 'state',
      width: 90,
      render: (value: string) => (
        <Tag color={value === 'archived' ? 'error' : 'warning'} className="!m-0 font-mono text-xs">
          {value}
        </Tag>
      ),
    },
    { title: t('sysTaskLastError'), dataIndex: 'lastError', ellipsis: true },
    {
      title: t('sysTaskFailedAt'),
      dataIndex: 'lastFailedAt',
      width: 165,
      render: (value: string) =>
        value ? <span className="font-mono text-xs tabular-nums">{formatDateTime(value)}</span> : '-',
    },
    {
      title: t('sysTaskRetried'),
      key: 'retried',
      width: 85,
      align: 'center',
      render: (_, record) => (
        <span className="font-mono text-xs tabular-nums">
          {record.retried ?? 0}/{record.maxRetry ?? 0}
        </span>
      ),
    },
  ];

  const schedules = (inspectQuery.data?.schedules ?? []) as Record<string, any>[];
  const summaries = (inspectQuery.data?.summaries ?? []) as Record<string, any>[];
  const failures = summaries.flatMap((s: any) => s.recentFailures ?? []);

  return (
    <Modal
      title={
        <div className="flex items-center gap-3 pr-8">
          <span className="text-[15px] font-semibold">{t('sysTasksTitle')}</span>
          {inspectQuery.data?.queue ? (
            <span className="rounded bg-blue-500/10 px-2 py-0.5 font-mono text-xs font-normal text-blue-500 dark:text-blue-400">
              {inspectQuery.data.queue}
            </span>
          ) : null}
        </div>
      }
      open={open}
      onCancel={onClose}
      footer={
        <div className="flex items-center justify-between">
          <span className="text-xs text-slate-500 dark:text-slate-400">
            {inspectQuery.data
              ? t('sysTaskQueueHint', { queue: inspectQuery.data.queue ?? '' })
              : ''}
          </span>
          <div className="flex items-center gap-2">
            <Button
              icon={<ReloadOutlined />}
              loading={inspectQuery.isFetching}
              onClick={() => inspectQuery.refetch()}
            >
              {t('sysTaskRefresh')}
            </Button>
            <Button type="primary" onClick={onClose}>
              {t('common:button.close')}
            </Button>
          </div>
        </div>
      }
      width={880}
      destroyOnHidden
    >
      {inspectQuery.isLoading && (
        <div className="py-4">
          <Skeleton active paragraph={{ rows: 6 }} />
        </div>
      )}
      {inspectQuery.isError && (
        <div className="rounded-lg border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-500">
          {inspectQuery.error?.message || t('sysTaskLoadFailed')}
        </div>
      )}
      {inspectQuery.data && (
        <div className="space-y-4">
          {/* 调度计划 */}
          <section className="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50">
            <div className="mb-2.5 flex items-center gap-2">
              <span className="text-sm font-medium">{t('sysTaskSchedules')}</span>
              <span className="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-300">
                {schedules.length}
              </span>
            </div>
            <Table
              columns={scheduleColumns}
              dataSource={schedules}
              pagination={false}
              rowKey="taskType"
              size="small"
              bordered
            />
          </section>

          {/* 运行状态 */}
          <section className="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50">
            <div className="mb-2.5 flex items-center gap-2">
              <span className="text-sm font-medium">{t('sysTaskStates')}</span>
              <span className="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-300">
                {summaries.length}
              </span>
            </div>
            <Table
              columns={summaryColumns}
              dataSource={summaries}
              pagination={false}
              rowKey="taskType"
              size="small"
              bordered
            />
          </section>

          {/* 最近失败 */}
          <section className="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50">
            <div className="mb-2.5 flex items-center gap-2">
              <span className="text-sm font-medium">{t('sysTaskFailures')}</span>
              <span
                className={`rounded-full px-2 py-0.5 font-mono text-[11px] ${
                  failures.length > 0
                    ? 'bg-red-500/15 text-red-500'
                    : 'bg-emerald-500/15 text-emerald-500'
                }`}
              >
                {failures.length}
              </span>
            </div>
            {failures.length === 0 ? (
              <div className="flex items-center gap-2 rounded-md border border-emerald-500/20 bg-emerald-500/5 px-3 py-2.5 text-xs text-emerald-600 dark:text-emerald-400">
                <CheckCircleOutlined />
                <span>{t('sysTaskNoFailures')}</span>
              </div>
            ) : (
              <Table
                columns={failureColumns}
                dataSource={failures}
                pagination={false}
                rowKey={(r: any) =>
                  `${r.taskType}-${r.state}-${r.lastFailedAt ?? ''}-${r.retried ?? 0}`
                }
                size="small"
                bordered
              />
            )}
          </section>
        </div>
      )}
    </Modal>
  );
};

export default SystemTasksModal;
