import { useEffect, useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import { ListTable, PaginationQuery, TABLE, useProTableScrollY } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { DrawerForm, ProFormSelect, ProFormTextArea, ProFormSwitch, ProFormDependency } from '@ant-design/pro-components';
import { App, Button, Tag } from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined, ThunderboltOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  notificationservicev1_Channel,
  notificationservicev1_NotificationSubscription as NotificationSubscription,
  notificationservicev1_CreateNotificationSubscriptionRequest,
  notificationservicev1_UpdateNotificationSubscriptionRequest,
} from '@/api/generated/admin/service/v1';
import { PaginationQuery as PagedQuery } from '@go-wind/admin-react';
import {
  fetchListNotificationSubscriptions,
  useCreateNotificationSubscription,
  useDeleteNotificationSubscription,
  useTestDispatchNotificationSubscription,
  useUpdateNotificationSubscription,
} from '@/api/hooks/notification-subscription';
import { fetchListUsers } from '@/api/hooks/user';
import { fetchListNotificationChannels } from '@/api/hooks/notification-channel';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 通知订阅管理（租户级：事件 → 补充收件名单）
 *
 * 与路由规则页的分工：规则表（平台级）答"事件走哪个渠道"，这里答"这个事件额外通知谁"。
 * 事件发生时除默认投递外，逐订阅行、逐收件人再投一份；删掉订阅行只是回到默认投递，
 * 不影响任何既有链路（fail-open）。受众三档按渠道各占一列：站内信选人、邮箱 tags
 * 自由输入、Webhook 引用平台渠道行（钉钉/飞书群机器人，地址派发时从渠道行现读）。
 */

const CHANNEL_COLORS: Record<notificationservicev1_Channel, string> = {
  EMAIL: 'blue',
  SMS: 'green',
  WEBHOOK: 'purple',
  INTERNAL: 'cyan',
  EXT: 'geekblue',
  CHANNEL_UNSPECIFIED: 'default',
};

// 事件白名单与后端 subscribableEventTypes 对齐：监控告警 + 站内信广播（仅平台级
// 广播触发，后端拒绝 INTERNAL 渠道）+ 套餐到期/配额水位（租户级事件，随水位扫描
// 每日定向扇出，仅租户管理员可配）。
// 后续事件接入 = 后端白名单加值 + 这里加一项 + 翻译加一个 key，三处一起改。
const SUBSCRIBABLE_EVENTS = [
  'MONITOR_ALERT',
  'INTERNAL_MESSAGE',
  'PLAN_EXPIRING',
  'QUOTA_EXCEEDED',
] as const;

const channelOptions = (t: (key: string) => string) =>
  (['INTERNAL', 'EMAIL', 'WEBHOOK'] as const).map((value) => ({
    value,
    label: t(`channelMap.${value}`),
  }));

const eventTypeOptions = (t: (key: string) => string) =>
  SUBSCRIBABLE_EVENTS.map((value) => ({ value, label: t(`eventTypeMap.${value}`) }));

const NotificationSubscriptionPage = () => {
  const { t } = useTranslation('notification-subscription');
  const actionRef = useRef<ActionType>(null);
  const { message } = App.useApp();
  const containerRef = useRef<HTMLDivElement>(null);
  const tableScrollY = useProTableScrollY(containerRef);

  const [formOpen, setFormOpen] = useState(false);
  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(formOpen, () => setFormOpen(false));
  const [formMode, setFormMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<NotificationSubscription | undefined>();

  // 受众/渠道展示的名称映射：列表页不显示裸 ID，一次拉全量建索引（量级 = 本端可见用户数）
  const [userLabels, setUserLabels] = useState<Map<number, string>>(new Map());
  const [channelNames, setChannelNames] = useState<Map<number, string>>(new Map());
  const [webhookChannels, setWebhookChannels] = useState<{ label: string; value: number }[]>([]);

  useEffect(() => {
    let alive = true;
    (async () => {
      try {
        const [users, channels] = await Promise.all([
          fetchListUsers(new PagedQuery({})),
          fetchListNotificationChannels(new PagedQuery({})),
        ]);
        if (!alive) return;
        setUserLabels(
          new Map((users?.items || []).map((u: any) => [Number(u.id), u.nickname ? `${u.nickname}(${u.username})` : u.username])),
        );
        const items = channels?.items || [];
        setChannelNames(new Map(items.map((c: any) => [Number(c.id), c.name])));
        setWebhookChannels(
          items
            .filter((c: any) => c.type === 'WEBHOOK')
            .map((c: any) => ({ label: c.name, value: Number(c.id) })),
        );
      } catch (error: any) {
        // 名称映射拉不下来只影响列展示（回退 #id），不能把列表页打挂
        console.error('load subscription display maps failed', error);
      }
    })();
    return () => {
      alive = false;
    };
  }, []);

  const refresh = () => actionRef.current?.reload();

  const createMutation = useCreateNotificationSubscription();
  const updateMutation = useUpdateNotificationSubscription();
  const deleteMutation = useDeleteNotificationSubscription();
  const testMutation = useTestDispatchNotificationSubscription();

  const handleDelete = async (record: NotificationSubscription) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      refresh();
    } catch (error: any) {
      // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
      console.error('delete notification subscription failed', error);
      message.error(error.message || t('deleteFailed'));
    }
  };

  const handleTestDispatch = async (record: NotificationSubscription) => {
    if (!record.id) return;
    try {
      const resp = await testMutation.mutateAsync({ id: record.id });
      message.success(t('testDispatchSent', { count: resp.deliveryIds?.length || 0 }));
      refresh();
    } catch (error: any) {
      console.error('test dispatch of subscription failed', error);
      message.error(error.message || t('testDispatchFailed'));
    }
  };

  const handleSubmit = async (values: Record<string, any>) => {
    const data = {
      eventType: values.eventType,
      channel: values.channel,
      // int64 字段在生成 TS 里是 string 形态（protojson 的 int64 序列化约定）
      userIds: values.userIds?.length ? values.userIds.map(String) : undefined,
      emails: values.emails?.length ? values.emails : undefined,
      channelId: values.channelId ? String(values.channelId) : undefined,
      isEnabled: !!values.isEnabled,
      remark: values.remark,
    };
    try {
      if (formMode === 'create') {
        const req: notificationservicev1_CreateNotificationSubscriptionRequest = { data };
        await createMutation.mutateAsync(req);
        message.success(t('createSuccess'));
      } else if (selected?.id) {
        const req: notificationservicev1_UpdateNotificationSubscriptionRequest = {
          id: selected.id,
          data,
          // event_type 刻意不进掩码：换事件类型等于换一份名单，删旧建新才说得清
          updateMask: 'channel,userIds,emails,channelId,isEnabled,remark',
        };
        await updateMutation.mutateAsync(req);
        message.success(t('updateSuccess'));
      }
      setFormOpen(false);
      refresh();
      return true;
    } catch (error: any) {
      console.error('save notification subscription failed', error);
      message.error(error.message || t('saveFailed'));
      return false;
    }
  };

  const renderAudience = (record: NotificationSubscription) => {
    switch (record.channel) {
      case 'INTERNAL':
        return (
          record.userIds?.length
            ? record.userIds.map((id) => userLabels.get(Number(id)) ?? `#${id}`).join('、')
            : '-'
        );
      case 'EMAIL':
        return record.emails?.length ? record.emails.join('、') : '-';
      case 'WEBHOOK':
        return record.channelId ? `${channelNames.get(Number(record.channelId)) ?? ''}(#${record.channelId})` : '-';
      default:
        return '-';
    }
  };

  const columns: ProColumns<NotificationSubscription>[] = [
    {
      title: t('eventType'),
      dataIndex: 'eventType',
      width: 130,
      valueType: 'select',
      fieldProps: { options: eventTypeOptions(t) },
      render: (_, record) => (record.eventType ? t(`eventTypeMap.${record.eventType}`) : '-'),
    },
    {
      title: t('channel'),
      dataIndex: 'channel',
      width: 110,
      valueType: 'select',
      fieldProps: { options: channelOptions(t) },
      render: (_, record) =>
        record.channel ? (
          <Tag color={CHANNEL_COLORS[record.channel]}>{t(`channelMap.${record.channel}`)}</Tag>
        ) : (
          '-'
        ),
    },
    {
      title: t('audience'),
      dataIndex: 'audience',
      width: 280,
      ellipsis: true,
      hideInSearch: true,
      render: (_, record) => renderAudience(record),
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      width: 100,
      tooltip: t('isEnabledHint'),
      render: (_, record) =>
        record.isEnabled ? <Tag color="success">{t('enabledOn')}</Tag> : <Tag>{t('enabledOff')}</Tag>,
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      width: 200,
      ellipsis: true,
      render: (_, record) => record.remark || '-',
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updatedAt',
      width: 170,
      valueType: 'dateTime',
      hideInSearch: true,
    },
    {
      title: t('actions'),
      valueType: 'option',
      // 编辑+测试投递+删除 三个图标+文字按钮，与规则页同宽实测值
      width: 290,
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
              key: 'test',
              label: t('testDispatch'),
              icon: <ThunderboltOutlined />,
              tooltip: t('testDispatchHint'),
              confirm: { title: t('testDispatchConfirm') },
              onClick: () => handleTestDispatch(record),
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
      <div ref={containerRef} className="page-container-content">
        <ListTable<NotificationSubscription>
          actionRef={actionRef}
          columns={columns}
          request={async (params) => {
            const query = new PaginationQuery({
              paging: { page: params.current || 1, pageSize: params.pageSize || 20 },
              formValues: Object.fromEntries(
                Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
              ),
            });
            const response = await fetchListNotificationSubscriptions(query);
            return { data: response.items || [], total: Number(response.total ?? 0), success: true };
          }}
          rowKey="id"
          search={{ optionRender: searchOptionRender, labelWidth: 'auto', defaultCollapsed: true }}
          pagination={{ defaultPageSize: TABLE.DEFAULT_PAGE_SIZE, showSizeChanger: true }}
          options={{ density: true, fullScreen: true, setting: { settingIcon: <ColumnSlidersIcon /> }, reload: true }}
          toolBarRender={() => [
            <Button
              key="create"
              color="primary"
              variant="outlined"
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
          scroll={{ y: tableScrollY, x: 1100 }}
        />
      </div>

      <DrawerForm
        title={
          formMode === 'create'
            ? t('common:modal.create', { moduleName: t('title') })
            : t('common:modal.update', { moduleName: t('title') })
        }
        open={formOpen}
        onOpenChange={(v) => {
          // 关闭一律走 drawerProps.onClose 守卫；这里只放行打开
          if (v) setFormOpen(true);
        }}
        onValuesChange={handleValuesChange}
        drawerProps={{ destroyOnHidden: true, size: 600, onClose: guardClose }}
        submitTimeout={3000}
        onFinish={handleSubmit}
        initialValues={
          formMode === 'create'
            ? { eventType: 'MONITOR_ALERT', channel: 'INTERNAL', isEnabled: true }
            : { ...selected }
        }
        layout="horizontal"
        labelCol={{ flex: '0 0 120px' }}
        wrapperCol={{ flex: 'auto' }}
      >
        <ProFormSelect
          name="eventType"
          label={t('eventType')}
          options={eventTypeOptions(t)}
          disabled={formMode === 'edit'}
          rules={[{ required: true, message: t('requiredEventType') }]}
        />
        <ProFormDependency name={['eventType']}>
          {({ eventType }) => (
            <ProFormSelect
              name="channel"
              label={t('channel')}
              // 广播已覆盖全部站内信收件人：INTERNAL_MESSAGE 事件不提供 INTERNAL
              // 渠道（后端也会拒绝，但表单不该摆一个必失败的组合）
              options={channelOptions(t).filter(
                (o) => eventType !== 'INTERNAL_MESSAGE' || o.value !== 'INTERNAL',
              )}
              rules={[{ required: true, message: t('requiredChannel') }]}
            />
          )}
        </ProFormDependency>

        <ProFormDependency name={['channel']}>
          {({ channel }) => {
            if (channel === 'INTERNAL') {
              return (
                <ProFormSelect
                  name="userIds"
                  label={t('audienceUsers')}
                  placeholder={t('audienceUsersPlaceholder')}
                  mode="multiple"
                  request={async () => {
                    const res = await fetchListUsers(new PagedQuery({}));
                    return (res?.items || []).map((u: any) => ({
                      label: u.nickname ? `${u.nickname}(${u.username})` : u.username,
                      value: u.id,
                    }));
                  }}
                  rules={[{ required: true, message: t('requiredAudience') }]}
                  fieldProps={{
                    showSearch: true,
                    filterOption: (input: string, option: any) =>
                      (option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
                    optionFilterProp: 'label',
                  }}
                />
              );
            }
            if (channel === 'EMAIL') {
              return (
                <ProFormSelect
                  name="emails"
                  label={t('audienceEmails')}
                  placeholder={t('audienceEmailsPlaceholder')}
                  mode="tags"
                  rules={[{ required: true, message: t('requiredAudience') }]}
                  fieldProps={{
                    // tags 模式自由输入；保存前由后端做地址合法性校验，这里不拦格式
                    tokenSeparators: [',', ' '],
                  }}
                />
              );
            }
            if (channel === 'WEBHOOK') {
              return (
                <ProFormSelect
                  name="channelId"
                  label={t('audienceWebhook')}
                  placeholder={t('audienceWebhookPlaceholder')}
                  options={webhookChannels}
                  tooltip={t('audienceWebhookHint')}
                  rules={[{ required: true, message: t('requiredAudience') }]}
                />
              );
            }
            return null;
          }}
        </ProFormDependency>

        <ProFormSwitch name="isEnabled" label={t('isEnabled')} />
        <ProFormTextArea name="remark" label={t('remark')} fieldProps={{ rows: 2 }} />
      </DrawerForm>
    </ContentContainer>
  );
};

export default NotificationSubscriptionPage;
