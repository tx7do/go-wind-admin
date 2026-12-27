import { useEffect, useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import { ListTable, useUserStore } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import {
  DrawerForm,
  ModalForm,
  ProFormDependency,
  ProFormText,
  ProFormTextArea,
  ProFormSelect,
  ProFormSwitch,
} from '@ant-design/pro-components';
import { App, Button, Form, Segmented, Tag, Typography } from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined, ThunderboltOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  notificationservicev1_Channel,
  notificationservicev1_NotificationRule as NotificationRule,
  notificationservicev1_CreateNotificationRuleRequest,
  notificationservicev1_UpdateNotificationRuleRequest,
} from '@/api/generated/admin/service/v1';
import { useListChannelSchemas } from '@/api/hooks/notification-channel-schema';
import { PaginationQuery } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import {
  fetchListNotificationRules,
  useCreateNotificationRule,
  useDeleteNotificationRule,
  useTestDispatchNotification,
  useUpdateNotificationRule,
} from '@/api/hooks/notification-rule';
import { fetchListNotificationChannels } from '@/api/hooks/notification-channel';
import { fetchListUsers } from '@/api/hooks/user';

import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 通知路由规则管理（订阅已并入路由规则）。
 *
 * 每条规则 = 事件 + 渠道 + 渠道参数 + 订阅者 的一体化配置点：
 *   - 平台路由规则（平台管理员）：内置事件的渠道映射（找回密码验证码等），
 *     供 SendDirect 路由解析；
 *   - 租户订阅规则（租户管理员）：订阅类事件（告警/配额/审批完成等）的通知
 *     配置，带受众（站内信用户/邮箱/手机号）与 webhook/短信参数。
 *
 * 同一事件允许多条规则（多渠道扇出）：删掉一行 = 少一条投递；某事件的全部
 * 规则都被删后，该事件的调用会拿到「没有启用路由规则」的报错（不静默丢通知）。
 *
 * 参数跟着规则走：webhook 地址/密钥/风格/模板、短信模板 ID 都长在规则行，
 * 渠道行只剩账号级基础参数（SMTP 全套 / 短信服务商密钥与签名）。所以 WEBHOOK
 * 规则不选渠道（地址就是它的渠道），SMS 规则的渠道是可选的服务商账号。
 */

const CHANNEL_COLORS: Record<notificationservicev1_Channel, string> = {
  EMAIL: 'blue',
  SMS: 'green',
  WEBHOOK: 'purple',
  INTERNAL: 'cyan',
  EXT: 'geekblue',
  CHANNEL_UNSPECIFIED: 'default',
};

// 租户可订阅的事件集（与后端 isSubscribableEventForRule 白名单一致）
const TENANT_SUBSCRIBABLE_EVENTS = [
  'MONITOR_ALERT',
  'INTERNAL_MESSAGE',
  'PLAN_EXPIRING',
  'QUOTA_EXCEEDED',
  'APPROVAL_FINISHED',
] as const;

// 平台路由规则的事件集（内置事件路由）
const PLATFORM_RULE_EVENTS = [
  'PASSWORD_RESET_CODE',
  'CONTACT_BIND_CODE',
  'CHANNEL_TEST_EMAIL',
  'INTERNAL_MESSAGE',
] as const;

const channelOptions = (t: (key: string) => string) =>
  (['EMAIL', 'WEBHOOK', 'INTERNAL', 'SMS'] as const).map((value) => ({
    value,
    label: t(`channelMap.${value}`),
  }));

const extGroupedOptions = (schemas: { type?: unknown; group?: unknown; label?: unknown }[]) => {
  const groups = new Map<string, { label: string; value: string }[]>();
  for (const s of schemas) {
    const g = String(s.group || 'EXT');
    if (!groups.has(g)) groups.set(g, []);
    groups.get(g)!.push({ label: String(s.label), value: String(s.type) });
  }
  return [...groups.entries()].map(([group, options]) => ({ label: group, options }));
};

const NotificationRulePage = () => {
  const { t } = useTranslation('notification-rule');
  const extSchemas = useListChannelSchemas().data?.items ?? [];
  const isPlatformAdmin =
    useUserStore((s) => s.userRoles?.includes('platform:admin')) ?? false;
  const actionRef = useRef<ActionType>(null);
  const { message } = App.useApp();

  const [formOpen, setFormOpen] = useState(false);
  const [drawerForm] = Form.useForm();
  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(formOpen, () => setFormOpen(false));
  const [formMode, setFormMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<NotificationRule | undefined>();
  const [testTarget, setTestTarget] = useState<NotificationRule | undefined>();

  useEffect(() => {
    if (!formOpen) return;
    drawerForm.resetFields();
    if (formMode === 'create') {
      drawerForm.setFieldsValue({
        channel: isPlatformAdmin ? 'EMAIL' : 'WEBHOOK',
        isAsync: true,
        isEnabled: true,
        webhookSignStyle: 'CUSTOM',
      });
    } else if (selected) {
      drawerForm.setFieldsValue({
        ...selected,
        webhookSecret: undefined,
      });
    }
  }, [formOpen, formMode, selected, isPlatformAdmin, drawerForm]);

  const refresh = () => actionRef.current?.reload();

  const createMutation = useCreateNotificationRule();
  const updateMutation = useUpdateNotificationRule();
  const deleteMutation = useDeleteNotificationRule();
  const testMutation = useTestDispatchNotification();

  const handleDelete = async (record: NotificationRule) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      refresh();
    } catch (error: any) {
      // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
      console.error('delete notification rule failed', error);
      message.error(error.message || t('deleteFailed'));
    }
  };

  const handleSubmit = async (values: Record<string, any>) => {
    const data = {
      eventType: values.eventType,
      channel: values.channel,
      channelId: values.channelId || undefined,
      isAsync: !!values.isAsync,
      isEnabled: !!values.isEnabled,
      remark: values.remark,
      // WEBHOOK 规则四参数
      webhookUrl: values.webhookUrl || undefined,
      webhookSecret: values.webhookSecret || undefined,
      webhookSignStyle: values.webhookSignStyle || undefined,
      webhookPayloadTemplate: values.webhookPayloadTemplate || undefined,
      // SMS 规则模板
      smsTemplateCode: values.smsTemplateCode || undefined,
      // 订阅者（受众三列）
      userIds: values.userIds?.length ? values.userIds.map(String) : undefined,
      emails: values.emails?.length ? values.emails : undefined,
      phones: values.phones?.length ? values.phones : undefined,
    };
    try {
      if (formMode === 'create') {
        const req: notificationservicev1_CreateNotificationRuleRequest = { data };
        await createMutation.mutateAsync(req);
        message.success(t('createSuccess'));
      } else if (selected?.id) {
        const req: notificationservicev1_UpdateNotificationRuleRequest = {
          id: selected.id,
          data,
          // event_type 刻意不进掩码：改事件类型等于换一条路由，删旧建新才说得清；
          // webhookSecret 也不进掩码：留空 = 保留已存密钥（传了才覆盖）
          updateMask:
            'channel,channelId,isAsync,isEnabled,remark,webhookUrl,webhookSignStyle,webhookPayloadTemplate,smsTemplateCode,userIds,emails,phones',
        };
        await updateMutation.mutateAsync(req);
        message.success(t('updateSuccess'));
      }
      setFormOpen(false);
      refresh();
      return true;
    } catch (error: any) {
      console.error('save notification rule failed', error);
      message.error(error.message || t('saveFailed'));
      return false;
    }
  };

  const handleTestDispatch = async (values: { target?: string }) => {
    if (!testTarget?.id) return false;
    try {
      const resp = await testMutation.mutateAsync({
        id: testTarget.id,
        target: values.target || undefined,
      });
      // 异步规则回 SENDING：这次只是「已交给队列」，说「已投递」而不说「已送达」
      message.success(
        resp.status === 'SENDING'
          ? t('testDispatchQueued', { id: resp.deliveryId })
          : t('testDispatchSent', { id: resp.deliveryId }),
      );
      setTestTarget(undefined);
      return true;
    } catch (error: any) {
      console.error('test dispatch failed', error);
      message.error(error.message || t('testDispatchFailed'));
      return false;
    }
  };

  const columns: ProColumns<NotificationRule>[] = [
    {
      title: t('eventType'),
      dataIndex: 'eventType',
      width: 150,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        showSearch: true,
        options: [...(isPlatformAdmin ? PLATFORM_RULE_EVENTS : []), ...TENANT_SUBSCRIBABLE_EVENTS].map(
          (value) => ({ value, label: t(`eventTypeMap.${value}`) }),
        ),
      },
      render: (_, record) =>
        record.eventType ? t(`eventTypeMap.${record.eventType}`) : '-',
    },
    {
      title: t('channel'),
      dataIndex: 'channel',
      width: 110,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        showSearch: true,
        options: [
          ...channelOptions(t),
          ...extGroupedOptions(extSchemas),
        ],
      },
      render: (_, record) =>
        record.channel ? (
          <Tag color={CHANNEL_COLORS[record.channel]} className="m-0">
            {t(`channelMap.${record.channel}`)}
          </Tag>
        ) : (
          '-'
        ),
    },
    {
      title: t('subscribers'),
      dataIndex: 'subscribers',
      width: 220,
      ellipsis: true,
      hideInSearch: true,
      render: (_, record) => {
        switch (record.channel) {
          case 'INTERNAL':
            return record.userIds?.length ? (
              <div className="flex flex-wrap gap-1">
                {record.userIds.map((id) => (
                  <span
                    key={id}
                    className="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-600 dark:text-slate-300"
                  >
                    #{id}
                  </span>
                ))}
              </div>
            ) : (
              <span className="text-slate-400">-</span>
            );
          case 'EMAIL':
            return record.emails?.length ? (
              <span className="font-mono text-xs">{record.emails.join('、')}</span>
            ) : (
              <span className="text-slate-400">-</span>
            );
          case 'SMS':
            return record.phones?.length ? (
              <span className="font-mono text-xs">{record.phones.join('、')}</span>
            ) : (
              <span className="text-slate-400">-</span>
            );
          case 'WEBHOOK':
            return record.webhookUrl ? (
              <Typography.Text
                copyable={{ text: record.webhookUrl }}
                ellipsis={{ tooltip: record.webhookUrl }}
                className="max-w-[190px] font-mono text-xs"
              >
                {record.webhookUrl}
              </Typography.Text>
            ) : (
              <span className="text-slate-400">-</span>
            );
          default:
            return <span className="text-slate-400">-</span>;
        }
      },
    },
    {
      title: t('isAsync'),
      dataIndex: 'isAsync',
      width: 100,
      tooltip: t('isAsyncHint'),
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: [
          { label: t('isAsyncOn'), value: true },
          { label: t('isAsyncOff'), value: false },
        ],
      },
      render: (_, record) =>
        record.isAsync ? (
          <Tag color="geekblue" className="m-0">{t('isAsyncOn')}</Tag>
        ) : (
          <Tag className="m-0">{t('isAsyncOff')}</Tag>
        ),
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      width: 96,
      tooltip: t('isEnabledHint'),
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: [
          { label: t('enabledOn'), value: true },
          { label: t('enabledOff'), value: false },
        ],
      },
      render: (_, record) =>
        record.isEnabled ? (
          <Tag color="success" className="m-0">{t('enabledOn')}</Tag>
        ) : (
          <Tag className="m-0">{t('enabledOff')}</Tag>
        ),
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      ellipsis: true,
      hideInSearch: true,
      render: (_, record) => record.remark || <span className="text-slate-400">-</span>,
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updatedAt',
      width: 168,
      valueType: 'dateTime',
      hideInSearch: true,
      render: (_, record) =>
        record.updatedAt ? (
          <span className="font-mono text-xs tabular-nums">{record.updatedAt}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('actions'),
      valueType: 'option',
      width: 240,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('shortEdit'),
              icon: <EditOutlined />,
              onClick: () => {
                setFormMode('edit');
                setSelected(record);
                setFormOpen(true);
              },
            },
            {
              // 站内信规则不给测试按钮：它需要一条真实的消息本体，填个收件人 ID 测不出东西
              key: 'test',
              label: t('testDispatch'),
              icon: <ThunderboltOutlined />,
              hidden: record.channel === 'INTERNAL',
              tooltip: t('testDispatchHint'),
              onClick: () => setTestTarget(record),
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

  // 事件下拉按身份分集：平台管理员多一组内置事件；租户管理员仅订阅类
  const eventTypeSelectOptions = [
    ...(isPlatformAdmin
      ? PLATFORM_RULE_EVENTS.map((value) => ({ value, label: t(`eventTypeMap.${value}`) }))
      : []),
    ...TENANT_SUBSCRIBABLE_EVENTS.map((value) => ({ value, label: t(`eventTypeMap.${value}`) })),
  ];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        <ListTable<NotificationRule>
          actionRef={actionRef}
          columns={columns}
          request={async (params) => {
            const query = new PaginationQuery({
              paging: { page: params.current || 1, pageSize: params.pageSize || 20 },
              formValues: Object.fromEntries(
                Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
              ),
            });
            const response = await fetchListNotificationRules(query);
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
        />
      </div>

      <DrawerForm
        form={drawerForm}
        title={formMode === 'create' ? t('common:modal.create', { moduleName: t('title') }) : t('common:modal.update', { moduleName: t('title') })}
        open={formOpen}
        onOpenChange={(v) => {
          // 关闭一律走 drawerProps.onClose 守卫；这里只放行打开
          if (v) setFormOpen(true);
        }}
        onValuesChange={handleValuesChange}
        drawerProps={{ destroyOnHidden: true, size: 680, onClose: guardClose }}
        submitTimeout={3000}
        onFinish={handleSubmit}
        layout="vertical"
      >
        <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionRoute')}
          </div>
          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormSelect
              name="eventType"
              label={t('eventType')}
              options={eventTypeSelectOptions}
              disabled={formMode === 'edit'}
              rules={[{ required: true, message: t('requiredEventType') }]}
              fieldProps={{ showSearch: true }}
            />
            <ProFormSelect
              name="channel"
              label={t('channel')}
              options={[...channelOptions(t), ...extGroupedOptions(extSchemas)]}
              rules={[{ required: true, message: t('requiredChannel') }]}
            />
          </div>
          <Form.Item name="isAsync" label={t('isAsync')} tooltip={t('isAsyncHint')}>
            <Segmented
              block
              options={[
                { label: t('isAsyncOn'), value: true },
                { label: t('isAsyncOff'), value: false },
              ]}
            />
          </Form.Item>
        </div>

        <ProFormDependency name={['channel']}>
          {({ channel }) =>
            channel === 'WEBHOOK' ||
            channel === 'SMS' ||
            channel === 'INTERNAL' ||
            channel === 'EMAIL' ? (
              <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
                <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
                  {t('sectionTarget')}
                </div>
                {channel === 'WEBHOOK' && (
                  <>
                    <ProFormText
                      name="webhookUrl"
                      label={t('webhookUrl')}
                      tooltip={t('webhookUrlHint')}
                      rules={[{ required: true, message: t('requiredWebhookUrl') }]}
                      fieldProps={{ placeholder: 'https://...', className: 'font-mono' }}
                    />
                    <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
                      <ProFormText.Password
                        name="webhookSecret"
                        label={t('webhookSecret')}
                        fieldProps={{
                          placeholder:
                            formMode === 'edit' && selected?.hasWebhookSecret
                              ? t('webhookSecretKeep')
                              : undefined,
                        }}
                      />
                      <ProFormSelect
                        name="webhookSignStyle"
                        label={t('webhookSignStyle')}
                        options={['CUSTOM', 'NONE', 'DINGTALK', 'FEISHU', 'WECOM'].map((v) => ({
                          value: v,
                          label: v,
                        }))}
                      />
                    </div>
                    <ProFormTextArea
                      name="webhookPayloadTemplate"
                      label={t('webhookPayloadTemplate')}
                      tooltip={t('webhookPayloadTemplateHint')}
                      fieldProps={{
                        autoSize: { minRows: 3, maxRows: 6 },
                        style: { resize: 'none' },
                        className: 'font-mono',
                        placeholder: '{"msgtype":"text","text":{"content":"{{title}}"}}',
                      }}
                    />
                  </>
                )}

                {channel === 'SMS' && (
                  <>
                    <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
                      <ProFormSelect
                        name="channelId"
                        label={t('smsChannel')}
                        tooltip={t('smsChannelHint')}
                        request={async () => {
                          const resp = await fetchListNotificationChannels(
                            new PaginationQuery({ paging: { page: 1, pageSize: 200 } }),
                          );
                          return (resp.items || [])
                            .filter((c: any) => c.type === 'SMS')
                            .map((c: any) => ({ value: c.id, label: `${c.name} (#${c.id})` }));
                        }}
                        fieldProps={{ showSearch: true }}
                      />
                      <ProFormText
                        name="smsTemplateCode"
                        label={t('smsTemplateCode')}
                        tooltip={t('smsTemplateCodeHint')}
                        fieldProps={{ className: 'font-mono' }}
                        rules={[{ required: true, message: t('requiredSmsTemplateCode') }]}
                      />
                    </div>
                    <ProFormSelect
                      name="phones"
                      label={t('subscriberPhones')}
                      mode="tags"
                      rules={[{ required: true, message: t('requiredSubscribers') }]}
                      fieldProps={{ tokenSeparators: [',', ' '], open: false }}
                    />
                  </>
                )}

                {channel === 'INTERNAL' && (
                  <ProFormSelect
                    name="userIds"
                    label={t('subscriberUsers')}
                    mode="multiple"
                    rules={[{ required: true, message: t('requiredSubscribers') }]}
                    request={async () => {
                      const resp = await fetchListUsers(
                        new PaginationQuery({ paging: { page: 1, pageSize: 500 } }),
                      );
                      return (resp.items || []).map((u: any) => ({
                        value: u.id,
                        label: u.nickname ? `${u.nickname} (#${u.id})` : `#${u.id}`,
                      }));
                    }}
                    fieldProps={{ showSearch: true }}
                  />
                )}

                {channel === 'EMAIL' && (
                  <ProFormSelect
                    name="emails"
                    label={t('subscriberEmails')}
                    mode="tags"
                    rules={[{ required: true, message: t('requiredSubscribers') }]}
                    fieldProps={{ tokenSeparators: [',', ' '], open: false }}
                  />
                )}
              </div>
            ) : null
          }
        </ProFormDependency>

        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionStatus')}
          </div>
          <ProFormSwitch name="isEnabled" label={t('isEnabled')} tooltip={t('isEnabledHint')} />
          <ProFormTextArea
            name="remark"
            label={t('remark')}
            fieldProps={{ autoSize: { minRows: 2, maxRows: 4 }, style: { resize: 'none' } }}
          />
        </div>
      </DrawerForm>

      <ModalForm<{ target?: string }>
        title={t('testDispatchTitle', {
          event: testTarget?.eventType ? t(`eventTypeMap.${testTarget.eventType}`) : '',
        })}
        width={480}
        layout="vertical"
        open={!!testTarget}
        onOpenChange={(open) => {
          if (!open) setTestTarget(undefined);
        }}
        modalProps={{ destroyOnHidden: true }}
        submitter={{ searchConfig: { submitText: t('testDispatch') } }}
        submitTimeout={10000}
        onFinish={handleTestDispatch}
      >
        <div className="mb-3 rounded-md border border-slate-300/40 bg-slate-500/5 px-3 py-2 text-xs text-slate-500 dark:border-[#243247] dark:bg-[#0f172a]/55 dark:text-slate-400">
          {t('testDispatchHint')}
        </div>
        <ProFormText
          name="target"
          label={t('testTarget')}
          placeholder={t('testTargetPlaceholder')}
          extra={<span className="text-xs">{t('testTargetHint')}</span>}
          fieldProps={{ allowClear: true }}
        />
      </ModalForm>
    </ContentContainer>
  );
};

export default NotificationRulePage;
