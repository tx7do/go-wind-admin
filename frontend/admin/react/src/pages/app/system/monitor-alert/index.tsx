import { useEffect, useRef, useState } from 'react';
import type { ActionType, ProColumns, ProFormInstance } from '@ant-design/pro-components';
import { ListTable } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import {
  DrawerForm,
  ProFormDependency,
  ProFormText,
  ProFormTextArea,
  ProFormSelect,
  ProFormDigit,
  ProFormSwitch,
} from '@ant-design/pro-components';
import { App, Button, Tag, Tooltip } from 'antd';
import {
  CaretRightOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  monitor_alertservicev1_CreateMonitorAlertRuleRequest,
  monitor_alertservicev1_MonitorAlertRule as MonitorAlertRule,
  monitor_alertservicev1_UpdateMonitorAlertRuleRequest,
} from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import {
  fetchListMonitorAlertRules,
  useCreateMonitorAlertRule,
  useDeleteMonitorAlertRule,
  useEvaluateMonitorAlerts,
  useUpdateMonitorAlertRule,
} from '@/api/hooks/monitor-alert';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';

/**
 * 监控告警规则：指标阈值 → 触发通知（联动通知域）。
 *
 * 渠道与目标显式写在规则上（不经路由表）：告警是"点对点"的运营配置。
 * 评估每 5 分钟自动跑一轮（系统级常驻任务），「立即评估」手动触发同一内核；
 * 告警→恢复成对通知，持续越限按冷却间隔重发。
 */

const metricOptions = (t: (key: string) => string) =>
  (
    [
      'GO_GOROUTINES',
      'GO_MEM_ALLOC_MB',
      'DB_OPEN_CONNECTIONS',
      'DB_PING_FAIL',
      'REDIS_DB_SIZE',
    ] as const
  ).map((value) => ({ value, label: t(`metricMap.${value}`) }));

const opOptions = (t: (key: string) => string) =>
  (['GE', 'LE'] as const).map((value) => ({ value, label: t(`opMap.${value}`) }));

const channelOptions = (t: (key: string) => string) =>
  (['EMAIL', 'WEBHOOK'] as const).map((value) => ({ value, label: t(`channelMap.${value}`) }));

const MonitorAlertPage = () => {
  const { t } = useTranslation('monitor-alert');
  const actionRef = useRef<ActionType>(null);
  const formRef = useRef<ProFormInstance>(null);
  const { message, modal } = App.useApp();

  const [formOpen, setFormOpen] = useState(false);
  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(formOpen, () => setFormOpen(false));
  const [formMode, setFormMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<MonitorAlertRule | undefined>();

  // 每次打开抽屉时显式回填/重置，避免 initialValues 动态变化触发 ProForm 提示
  useEffect(() => {
    if (!formOpen) return;
    const timer = window.setTimeout(() => {
      if (formMode === 'edit' && selected) {
        formRef.current?.setFieldsValue({
          name: selected.name ?? '',
          metric: selected.metric,
          op: selected.op,
          threshold: selected.threshold,
          cooldownMinutes: selected.cooldownMinutes ?? 30,
          channel: selected.channel ?? 'EMAIL',
          target: selected.target ?? '',
          isEnabled: Boolean(selected.isEnabled),
          remark: selected.remark ?? '',
        });
      } else {
        formRef.current?.setFieldsValue({
          name: '',
          metric: undefined,
          op: undefined,
          threshold: undefined,
          cooldownMinutes: 30,
          channel: 'EMAIL',
          target: '',
          isEnabled: true,
          remark: '',
        });
      }
    }, 0);
    return () => window.clearTimeout(timer);
  }, [formOpen, formMode, selected]);

  const refresh = () => actionRef.current?.reload();

  const createMutation = useCreateMonitorAlertRule();
  const updateMutation = useUpdateMonitorAlertRule();
  const deleteMutation = useDeleteMonitorAlertRule();
  const evaluateMutation = useEvaluateMonitorAlerts();

  const handleDelete = async (record: MonitorAlertRule) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      refresh();
    } catch (error: any) {
      console.error('delete monitor alert rule failed', error);
      message.error(error.message || t('deleteFailed'));
    }
  };

  const handleEvaluate = async () => {
    try {
      const resp = await evaluateMutation.mutateAsync({});
      const translateReason = (reason?: string) => {
        if (!reason) return '';
        const map: Record<string, string> = {
          'no state change': t('reasonNoStateChange'),
          'cooldown elapsed, re-alerted': t('reasonCooldownElapsed'),
          'in cooldown': t('reasonInCooldown'),
          'first firing': t('reasonFirstFiring'),
          'recovered': t('reasonRecovered'),
        };
        return map[reason.trim().toLowerCase()] || reason;
      };
      const outcomes = [...(resp.outcomes ?? [])].sort(
        (a, b) => Number(Boolean(b.firing)) - Number(Boolean(a.firing)),
      );
      const firingCount = outcomes.filter((o) => o.firing).length;
      const normalCount = outcomes.length - firingCount;
      modal.info({
        title: t('evaluateResultTitle'),
        content:
          outcomes.length === 0 ? (
            <div className="text-sm text-slate-500">{t('evaluateEmpty')}</div>
          ) : (
            <div className="mt-2">
              <div className="mb-3 flex items-center gap-2 text-xs">
                <span className="rounded bg-slate-500/10 px-2 py-0.5 text-slate-600 dark:text-slate-300">
                  {t('totalOutcomes', { count: outcomes.length })}
                </span>
                <span
                  className={`rounded px-2 py-0.5 ${
                    firingCount > 0
                      ? 'bg-red-500/15 text-red-500'
                      : 'bg-slate-500/10 text-slate-500'
                  }`}
                >
                  {t('outcomeFiring')} {firingCount}
                </span>
                <span className="rounded bg-emerald-500/15 px-2 py-0.5 text-emerald-600 dark:text-emerald-400">
                  {t('outcomeNormal')} {normalCount}
                </span>
              </div>
              <div className="max-h-[460px] space-y-2 overflow-auto pr-1">
                {outcomes.map((o, idx) => {
                  const value = o.currentValue != null ? o.currentValue.toFixed(2) : '-';
                  const note = o.notified ? t('outcomeNotified') : translateReason(o.reason);
                  return (
                    <div
                      key={`${o.name ?? idx}-${idx}`}
                      className={`flex items-center justify-between gap-3 rounded-md border px-3 py-2 text-xs ${
                        o.firing
                          ? 'border-red-500/35 bg-red-500/5'
                          : 'border-slate-200 dark:border-[#263349] dark:bg-[#161f30]'
                      }`}
                    >
                      <div className="min-w-0">
                        <div className="truncate font-medium">{o.name}</div>
                        {note ? (
                          <div className="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400">
                            {note}
                          </div>
                        ) : null}
                      </div>
                      <div className="flex shrink-0 items-center gap-2">
                        <span className="font-mono tabular-nums">{value}</span>
                        <Tag color={o.firing ? 'error' : 'success'} className="!m-0">
                          {o.firing ? t('outcomeFiring') : t('outcomeNormal')}
                        </Tag>
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          ),
        width: 580,
      });
    } catch (error: any) {
      console.error('evaluate monitor alerts failed', error);
      message.error(error.message || t('evaluateFailed'));
    }
  };

  const handleSubmit = async (values: Record<string, any>) => {
    const isPingFail = values.metric === 'DB_PING_FAIL';
    const data = {
      name: values.name,
      metric: values.metric,
      // DB_PING_FAIL 是布尔指标，op/threshold 无意义不给
      op: isPingFail ? undefined : values.op,
      threshold: isPingFail ? undefined : values.threshold,
      cooldownMinutes: values.cooldownMinutes ?? 30,
      channel: values.channel,
      target: values.target,
      isEnabled: !!values.isEnabled,
      remark: values.remark,
    };
    try {
      if (formMode === 'create') {
        const req: monitor_alertservicev1_CreateMonitorAlertRuleRequest = { data };
        await createMutation.mutateAsync(req);
        message.success(t('createSuccess'));
      } else if (selected?.id) {
        const req: monitor_alertservicev1_UpdateMonitorAlertRuleRequest = {
          id: selected.id,
          data,
          updateMask: 'name,metric,op,threshold,cooldownMinutes,channel,target,isEnabled,remark',
        };
        await updateMutation.mutateAsync(req);
        message.success(t('updateSuccess'));
      }
      setFormOpen(false);
      refresh();
      return true;
    } catch (error: any) {
      console.error('save monitor alert rule failed', error);
      message.error(error.message || t('saveFailed'));
      return false;
    }
  };

  const columns: ProColumns<MonitorAlertRule>[] = [
    { title: t('name'), dataIndex: 'name', width: 160 },
    {
      title: t('metric'),
      dataIndex: 'metric',
      width: 180,
      valueType: 'select',
      fieldProps: { options: metricOptions(t) },
      render: (_, record) =>
        record.metric ? <Tag color="geekblue">{t(`metricMap.${record.metric}`)}</Tag> : '-',
    },
    {
      title: t('condition'),
      width: 155,
      hideInSearch: true,
      render: (_, record) =>
        record.metric === 'DB_PING_FAIL' ? (
          <span className="text-xs text-slate-500 dark:text-slate-300">{t('pingFailCondition')}</span>
        ) : (
          <span className="font-mono text-xs tabular-nums">
            {t(`opMap.${record.op}`)} {record.threshold ?? '-'}
          </span>
        ),
    },
    {
      title: t('cooldownMinutes'),
      dataIndex: 'cooldownMinutes',
      width: 110,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <span className="font-mono text-xs tabular-nums">{`${record.cooldownMinutes ?? 30} min`}</span>
      ),
    },
    {
      title: t('channel'),
      dataIndex: 'channel',
      width: 100,
      valueType: 'select',
      fieldProps: { options: channelOptions(t) },
      render: (_, record) =>
        record.channel ? (
          <Tag color={record.channel === 'WEBHOOK' ? 'cyan' : 'blue'}>
            {t(`channelMap.${record.channel}`)}
          </Tag>
        ) : (
          '-'
        ),
    },
    {
      title: t('target'),
      dataIndex: 'target',
      width: 230,
      ellipsis: true,
      copyable: true,
      render: (_, record) =>
        record.target ? <span className="font-mono text-xs">{record.target}</span> : '-',
    },
    {
      title: t('lastFiring'),
      dataIndex: 'lastFiring',
      width: 110,
      tooltip: t('lastFiringHint'),
      valueType: 'select',
      fieldProps: {
        options: [
          { label: t('firingNow'), value: true },
          { label: t('firingNo'), value: false },
        ],
      },
      render: (_, record) =>
        record.lastFiring ? (
          <Tag color="error" className="inline-flex items-center gap-1.5">
            <span className="inline-block size-1.5 animate-pulse rounded-full bg-red-500" />
            {t('firingNow')}
          </Tag>
        ) : (
          <Tag color="success">{t('firingNo')}</Tag>
        ),
    },
    {
      title: t('lastAlertedAt'),
      dataIndex: 'lastAlertedAt',
      width: 170,
      valueType: 'dateTime',
      hideInSearch: true,
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      width: 90,
      valueType: 'select',
      fieldProps: {
        options: [
          { label: t('enabledOn'), value: true },
          { label: t('enabledOff'), value: false },
        ],
      },
      render: (_, record) =>
        record.isEnabled ? (
          <Tag color="success">{t('enabledOn')}</Tag>
        ) : (
          <Tag>{t('enabledOff')}</Tag>
        ),
    },
    {
      title: t('actions'),
      valueType: 'option',
      width: 180,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setFormMode('edit');
                setSelected(record);
                setFormOpen(true);
              },
            },
            {
              key: 'delete',
              label: t('delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: { title: t('deleteConfirm') },
              onClick: () => handleDelete(record),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        <ListTable<MonitorAlertRule>
          actionRef={actionRef}
          columns={columns}
          request={async (params) => {
            const query = new PaginationQuery({
              paging: { page: params.current || 1, pageSize: params.pageSize || 20 },
              formValues: Object.fromEntries(
                Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
              ),
            });
            const response = await fetchListMonitorAlertRules(query);
            return { data: response.items || [], total: Number(response.total ?? 0), success: true };
          }}
          rowKey="id"
          search={{ optionRender: searchOptionRender, labelWidth: 'auto', defaultCollapsed: false, collapseRender: false }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
          }}
          options={{ density: true, fullScreen: true, setting: { settingIcon: <ColumnSlidersIcon /> }, reload: true }}
          toolBarRender={() => [
            <Tooltip key="evaluate-tip" title={t('evaluateHint')}>
              <Button
                key="evaluate"
                icon={<CaretRightOutlined />}
                loading={evaluateMutation.isPending}
                onClick={handleEvaluate}
              >
                {t('evaluateNow')}
              </Button>
            </Tooltip>,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setFormMode('create');
                setSelected(undefined);
                setFormOpen(true);
              }}
            >
              {t('common:button.add')}
            </Button>,
          ]}
          size="middle"
          bordered
          scroll={{ x: 1470 }}
        />
      </div>

      <DrawerForm
        formRef={formRef}
        title={formMode === 'create' ? t('common:modal.create', { moduleName: t('moduleName') }) : t('common:modal.update', { moduleName: t('moduleName') })}
        open={formOpen}
        onOpenChange={(v) => {
          // 关闭一律走 drawerProps.onClose 守卫；这里只放行打开
          if (v) setFormOpen(true);
        }}
        onValuesChange={handleValuesChange}
        drawerProps={{ destroyOnHidden: true, size: 720, onClose: guardClose }}
        submitTimeout={3000}
        onFinish={handleSubmit}
        initialValues={{ cooldownMinutes: 30, channel: 'EMAIL', isEnabled: true }}
        layout="vertical"
      >
        <div className="space-y-4">
          {/* 规则定义 */}
          <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
            <ProFormText
              name="name"
              label={t('name')}
              rules={[{ required: true, message: t('requiredName') }, { max: 100, message: t('maxChars', { max: 100 }) }]}
              fieldProps={{ allowClear: true }}
            />
            <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
              <ProFormSelect
                name="metric"
                label={t('metric')}
                options={metricOptions(t)}
                rules={[{ required: true, message: t('requiredMetric') }]}
              />
              <ProFormSwitch name="isEnabled" label={t('isEnabled')} />
              <ProFormDependency name={['metric']}>
                {({ metric }) =>
                  metric === 'DB_PING_FAIL' ? null : (
                    <>
                      <ProFormSelect
                        name="op"
                        label={t('op')}
                        options={opOptions(t)}
                        rules={[{ required: true, message: t('requiredOp') }]}
                        formItemProps={{ className: 'md:!mb-0' }}
                      />
                      <ProFormDigit
                        name="threshold"
                        label={t('threshold')}
                        fieldProps={{ precision: 2, step: 1, style: { width: '100%' } }}
                        rules={[{ required: true, message: t('requiredThreshold') }]}
                        formItemProps={{ className: '!mb-0' }}
                      />
                    </>
                  )
                }
              </ProFormDependency>
            </div>
          </div>

          {/* 通知配置 */}
          <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
            <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
              <ProFormSelect
                name="channel"
                label={t('channel')}
                options={channelOptions(t)}
                rules={[{ required: true, message: t('requiredChannel') }]}
              />
              <ProFormDigit
                name="cooldownMinutes"
                label={t('cooldownMinutes')}
                tooltip={t('cooldownHint')}
                min={1}
                max={1440}
                fieldProps={{ precision: 0, style: { width: '100%' }, suffix: 'min' }}
              />
            </div>
            <ProFormText
              name="target"
              label={t('target')}
              tooltip={t('targetHint')}
              rules={[{ required: true, message: t('requiredTarget') }, { max: 500, message: t('maxChars', { max: 500 }) }]}
              fieldProps={{ allowClear: true, className: 'font-mono' }}
              formItemProps={{ className: '!mb-0' }}
            />
          </div>

          {/* 备注 */}
          <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
            <ProFormTextArea
              name="remark"
              label={t('remark')}
              fieldProps={{ rows: 2, allowClear: true }}
              formItemProps={{ className: '!mb-0' }}
            />
          </div>
        </div>
      </DrawerForm>
    </ContentContainer>
  );
};

export default MonitorAlertPage;
