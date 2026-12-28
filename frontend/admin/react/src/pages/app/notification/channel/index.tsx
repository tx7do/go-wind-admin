import { useEffect, useRef, useMemo, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { TableExportButton } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { ListTable } from '@go-wind/admin-react';
import {
  ModalForm,
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormSelect,
  ProFormTextArea,
  ProFormSwitch,
  ProFormDependency,
} from '@ant-design/pro-components';
import { Button, Tag, App, Form, Typography } from 'antd';
import type { ProFormItemProps } from '@ant-design/pro-components';
import { EditOutlined, DeleteOutlined, PlusOutlined, SendOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type {
  notification_channelservicev1_NotificationChannel as NotificationChannel,
  notification_channelservicev1_SendTestRequest,
  notification_channelservicev1_CreateNotificationChannelRequest,
  notification_channelservicev1_UpdateNotificationChannelRequest,
} from '@/api/generated/admin/service/v1';
import { PaginationQuery, useUserStore } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import {
  fetchListNotificationChannels,
  useDeleteNotificationChannel,
  useSendTest,
  useUpdateNotificationChannel,
  useCreateNotificationChannel,
} from '@/api/hooks/notification-channel';
import { useListChannelSchemas, type ChannelSchema } from '@/api/hooks/notification-channel-schema';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';

/**
 * 渠道类型 → 文案/颜色。列必须按 record.type 渲染：一个渠道类型对应一列自己的配置
 * （SMTP 那几列对 WEBHOOK 没有意义，反之 webhookUrl 对邮件渠道为空），混着显示会读成"没配"。
 */
const CHANNEL_TYPE_LABEL_KEY: Partial<Record<NonNullable<NotificationChannel['type']>, string>> = {
  EMAIL: 'typeEmail',
  WEBHOOK: 'typeWebhook',
  SMS: 'typeSms',
};

// EXT_* 扩展渠道的展示名/分组来自后端 schema（settings 列那批），不在 i18n 里逐个维护。
// 判定"是不是扩展渠道"的唯一真理源 = schema 清单（hook 数据），组件内用 schemaByType。

const CHANNEL_TYPE_COLOR: Partial<Record<NonNullable<NotificationChannel['type']>, string>> = {
  EMAIL: 'blue',
  WEBHOOK: 'purple',
  SMS: 'cyan',
};

/** settings 读回显 JSON 容错解析：坏数据返回 undefined，动态表单按全空处理。 */
function safeParseSettings(raw: string): Record<string, unknown> | undefined {
  try {
    const parsed = JSON.parse(raw);
    return typeof parsed === 'object' && parsed !== null ? (parsed as Record<string, unknown>) : undefined;
  } catch {
    // 坏 JSON 容错返回 undefined，动态表单按全空处理
    return undefined;
  }
}

/** EXT_* 扩展渠道的 Tag 统一色。 */
const EXT_TAG_COLOR = 'geekblue';

/**
 * 短信服务商 → 文案。列值就是 proto SmsProvider 成员名的同一组字符串（枚举按名字配对）。
 */
const SMS_PROVIDER_LABEL_KEY: Record<
  NonNullable<NotificationChannel['smsProvider']>,
  string
> = {
  ALIYUN: 'providerAliyun',
  TENCENT: 'providerTencent',
};

/**
 * 签名风格 → 文案。列值就是后端 webhook_style.go 里的同一组字符串（枚举按名字配对），
 * 所以这里既不换算也不加前缀。
 */
const SIGN_STYLE_LABEL_KEY: Record<
  NonNullable<NotificationChannel['webhookSignStyle']>,
  string
> = {
  CUSTOM: 'signStyleCustom',
  NONE: 'signStyleNone',
  DINGTALK: 'signStyleDingtalk',
  FEISHU: 'signStyleFeishu',
  WECOM: 'signStyleWecom',
};

// 这一列可空，读到空值时按 CUSTOM 显示——它的实际行为就是 CUSTOM。
// （本机实测：PG 加列带 DEFAULT，存量行已被回填成 'CUSTOM'，所以空值只出现在直接写 SQL 置 NULL 的行。）
// EMAIL 行没有这一列，返回 undefined 由列渲染 '-'。
const signStyleKeyOf = (record: NotificationChannel): string | undefined =>
  record.type === 'WEBHOOK'
    ? SIGN_STYLE_LABEL_KEY[record.webhookSignStyle ?? 'CUSTOM']
    : undefined;

/**
 * （2026-12-07 起 webhook 参数与模板已移到通知路由规则页，此清单随使用点移除。）
 */

/**
 * 通知渠道管理页面（平台级配置）
 * 两类渠道：EMAIL（SMTP 账号）与 WEBHOOK（回调地址 + 可选签名密钥）。
 */
const NotificationChannelManagement = () => {
  const { t } = useTranslation('notification-channel');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  // 扩展渠道 schema：展示名/分组/动态表单的唯一数据源
  const schemasQuery = useListChannelSchemas();
  const schemas = useMemo(() => schemasQuery.data?.items ?? [], [schemasQuery.data]);
  const schemaByType = useMemo(
    () => new Map<string, ChannelSchema>(schemas.map((s) => [String(s.type), s])),
    [schemas],
  );
  const isExtType = (t?: string) => !!t && schemaByType.has(t);
  // 类型下拉按 schema 分组（EXT 部分），老三样固定在最前
  const extTypeOptions = useMemo(() => {
    const groups = new Map<string, { label: string; value: string }[]>();
    for (const s of schemas) {
      const g = String(s.group || 'EXT');
      if (!groups.has(g)) groups.set(g, []);
      groups.get(g)!.push({ label: String(s.label), value: String(s.type) });
    }
    return [...groups.entries()].map(([group, options]) => ({ group, label: t(`extGroup.${group}`), options }));
  }, [schemas, t]);

  // 渠道租户化：租户管理员仅可自建 WEBHOOK/EXT 渠道（EMAIL/SMS 平台专属，
  // 后端同样拒绝）；判定与租户切换器同一来源（角色码）。
  const isPlatformAdmin =
    useUserStore((s) => s.userRoles?.includes('platform:admin')) ?? false;

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerForm] = Form.useForm();
  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(drawerOpen, () => setDrawerOpen(false));
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<NotificationChannel | undefined>();
  const [testTarget, setTestTarget] = useState<NotificationChannel | undefined>();
  const [hideRemarkColumn, setHideRemarkColumn] = useState(() => window.innerWidth < 1440);

  useEffect(() => {
    if (!drawerOpen) return;
    drawerForm.resetFields();
    if (drawerMode === 'create') {
      drawerForm.setFieldsValue({
        type: 'EMAIL',
        smtpTls: 'START_TLS',
        smtpPort: 587,
        webhookSignStyle: 'CUSTOM',
        smsProvider: 'ALIYUN',
        enabled: true,
      });
    } else if (selected) {
      drawerForm.setFieldsValue({
        ...selected,
        password: undefined,
        webhookSecret: undefined,
        smsAccessSecret: undefined,
        webhookSignStyle: selected.webhookSignStyle ?? 'CUSTOM',
        type:
          selected.type === 'SMS'
            ? `SMS@${selected.smsProvider ?? 'ALIYUN'}`
            : selected.type,
        settings: selected.settings ? safeParseSettings(selected.settings) : undefined,
      });
    }
  }, [drawerOpen, drawerMode, selected, drawerForm]);

  useEffect(() => {
    const mq = window.matchMedia('(max-width: 1439px)');
    const sync = () => setHideRemarkColumn(mq.matches);
    sync();
    mq.addEventListener('change', sync);
    return () => mq.removeEventListener('change', sync);
  }, []);

  const refresh = () => {
    actionRef.current?.reload();
    queryClient.invalidateQueries({ queryKey: ['listNotificationChannels'] });
  };

  const deleteMutation = useDeleteNotificationChannel({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      refresh();
    },
  });

  const createMutation = useCreateNotificationChannel();
  const updateMutation = useUpdateNotificationChannel();
  const testMutation = useSendTest();

  const handleDelete = async (record: NotificationChannel) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
    } catch (error: any) {
      console.error('delete notification channel failed', error);
      message.error(error.message || t('deleteFailed'));
    }
  };

  const handleSubmit = async (values: Record<string, any>) => {
    // 三个密钥是请求级字段（不进 data）：读视图只有 hasPassword / hasWebhookSecret / hasSmsAccessSecret 布尔
    const { password, webhookSecret, smsAccessSecret, settings, ...data } = values;
    // 拆分选项合成键：SMS@ALIYUN / SMS@TENCENT → type=SMS + smsProvider
    if (String(data.type).startsWith('SMS@')) {
      data.smsProvider = String(data.type).split('@')[1];
      data.type = 'SMS';
    }
    // 扩展渠道：动态表单的 settings 对象序列化为 JSON 明文上送（sensitive 留空 = 保留已存值）
    if (isExtType(data.type)) {
      data.settings = settings ? JSON.stringify(settings) : '';
    } else {
      delete data.settings;
    }
    try {
      if (drawerMode === 'create') {
        const req: notification_channelservicev1_CreateNotificationChannelRequest = {
          data,
          password: password || undefined,
          smsAccessSecret: smsAccessSecret || undefined,
        };
        await createMutation.mutateAsync(req);
        message.success(t('createSuccess'));
      } else if (selected?.id) {
        const req: notification_channelservicev1_UpdateNotificationChannelRequest = {
          id: selected.id,
          data,
          password: password || undefined,
          smsAccessSecret: smsAccessSecret || undefined,
          updateMask: isExtType(data.type)
            ? 'name,type,settings,enabled,remark'
            : 'name,type,smtpHost,smtpPort,smtpUsername,smtpFrom,smtpFromName,smtpTls,smsProvider,smsAccessKeyId,smsSignName,smsAppId,smsRegion,enabled,remark',
        };
        await updateMutation.mutateAsync(req);
        message.success(t('updateSuccess'));
      }
      setDrawerOpen(false);
      refresh();
      return true;
    } catch (error: any) {
      console.error('save notification channel failed', error);
      message.error(error.message || t('saveFailed'));
      return false;
    }
  };

  const handleTestSend = async (values: { recipient: string }) => {
    if (!testTarget?.id) return false;
    const req: notification_channelservicev1_SendTestRequest = {
      id: testTarget.id,
      recipient: values.recipient,
    };
    try {
      await testMutation.mutateAsync(req);
      message.success(t('testSendSuccess'));
      setTestTarget(undefined);
      return true;
    } catch (error: any) {
      console.error('send test notification channel failed', error);
      message.error(error.message || t('testSendFailed'));
      return false;
    }
  };

  const searchTypeOptions = useMemo(() => {
    const groups = extTypeOptions.map((g) => ({
      label: g.label,
      title: g.label,
      options:
        g.group === 'SMS'
          ? [{ label: t('typeSms'), value: 'SMS' }, ...g.options]
          : g.options,
    }));
    const hasSmsGroup = extTypeOptions.some((g) => g.group === 'SMS');
    const base = [
      { label: t('typeEmail'), value: 'EMAIL' },
      { label: t('typeWebhook'), value: 'WEBHOOK' },
      ...(hasSmsGroup ? [] : [{ label: t('typeSms'), value: 'SMS' }]),
    ];
    return [...base, ...groups];
  }, [extTypeOptions, t]);

  const tlsLabelMap: Record<string, string> = {
    NONE: t('tlsNone'),
    START_TLS: t('tlsStartTls'),
    SSL: t('tlsSsl'),
  };

  const columns: ProColumns<NotificationChannel>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 180,
      ellipsis: true,
    },
    {
      title: t('type'),
      dataIndex: 'type',
      width: 140,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        showSearch: true,
        options: searchTypeOptions,
      },
      render: (_, record) =>
        record.type ? (
          <Tag color={CHANNEL_TYPE_COLOR[record.type] ?? EXT_TAG_COLOR} className="m-0">
            {schemaByType.get(record.type)?.label ?? t(CHANNEL_TYPE_LABEL_KEY[record.type] ?? record.type)}
          </Tag>
        ) : (
          '-'
        ),
    },
    {
      title: t('configSummary'),
      dataIndex: 'configSummary',
      search: false,
      width: 340,
      render: (_, record) => {
        if (record.type === 'EMAIL') {
          const endpoint = [record.smtpHost, record.smtpPort].filter(Boolean).join(':');
          const tlsLabel = record.smtpTls ? tlsLabelMap[record.smtpTls] || record.smtpTls : '';
          return (
            <div className="flex min-w-0 flex-col gap-0.5 text-xs">
              <div className="flex min-w-0 items-center gap-1.5">
                <span className="truncate font-mono text-slate-700 dark:text-slate-200">
                  {endpoint || '-'}
                </span>
                {tlsLabel ? (
                  <Tag className="m-0 shrink-0 px-1.5 py-0 text-[11px] leading-[18px]">
                    {tlsLabel}
                  </Tag>
                ) : null}
              </div>
              {record.smtpFrom ? (
                <span className="truncate text-slate-500 dark:text-slate-400">
                  {record.smtpFrom}
                </span>
              ) : null}
            </div>
          );
        }
        if (record.type === 'WEBHOOK') {
          const styleKey = signStyleKeyOf(record);
          return (
            <div className="flex min-w-0 items-center gap-1.5 text-xs">
              {record.webhookUrl ? (
                <Typography.Text
                  copyable={{ text: record.webhookUrl }}
                  ellipsis={{ tooltip: record.webhookUrl }}
                  className="max-w-[230px] font-mono text-xs"
                >
                  {record.webhookUrl}
                </Typography.Text>
              ) : (
                <span className="text-slate-400">-</span>
              )}
              {styleKey ? (
                <Tag className="m-0 shrink-0 px-1.5 py-0 text-[11px] leading-[18px]">
                  {t(styleKey)}
                </Tag>
              ) : null}
            </div>
          );
        }
        if (record.type === 'SMS') {
          const providerKey = record.smsProvider
            ? SMS_PROVIDER_LABEL_KEY[record.smsProvider]
            : undefined;
          return (
            <div className="flex min-w-0 items-center gap-1.5 text-xs">
              {providerKey ? (
                <Tag className="m-0 shrink-0 px-1.5 py-0 text-[11px] leading-[18px]">
                  {t(providerKey)}
                </Tag>
              ) : null}
              <span className="truncate text-slate-600 dark:text-slate-300">
                {record.smsSignName || '-'}
              </span>
            </div>
          );
        }
        // EXT_* 扩展渠道：若有脱敏 settings 对象，摘要展示非空键数量或首个可读值
        if (isExtType(record.type)) {
          const parsed = record.settings ? safeParseSettings(record.settings) : undefined;
          if (!parsed) return <span className="text-slate-400">-</span>;
          const entries = Object.entries(parsed).filter(([, v]) => v !== '' && v != null);
          if (entries.length === 0) return <span className="text-slate-400">-</span>;
          const preview = entries
            .slice(0, 2)
            .map(([k, v]) => `${k}: ${String(v)}`)
            .join(' · ');
          return (
            <span className="block truncate font-mono text-xs text-slate-500 dark:text-slate-400" title={preview}>
              {preview}
            </span>
          );
        }
        return <span className="text-slate-400">-</span>;
      },
    },
    {
      title: t('credential'),
      dataIndex: 'hasPassword',
      search: false,
      width: 100,
      render: (_, record) => {
        if (record.type === 'EMAIL') {
          return record.hasPassword ? (
            <Tag color="green" className="m-0">{t('passwordSet')}</Tag>
          ) : (
            <Tag className="m-0">{t('passwordNotSet')}</Tag>
          );
        }
        if (record.type === 'WEBHOOK') {
          return record.hasWebhookSecret ? (
            <Tag color="green" className="m-0">{t('passwordSet')}</Tag>
          ) : (
            <Tag className="m-0">{t('passwordNotSet')}</Tag>
          );
        }
        if (record.type === 'SMS') {
          return record.hasSmsAccessSecret ? (
            <Tag color="green" className="m-0">{t('passwordSet')}</Tag>
          ) : (
            <Tag className="m-0">{t('passwordNotSet')}</Tag>
          );
        }
        return <span className="text-slate-400">-</span>;
      },
    },
    {
      title: t('enabled'),
      dataIndex: 'enabled',
      width: 96,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: [
          { label: t('enabledOn'), value: true },
          { label: t('enabledOff'), value: false },
        ],
      },
      render: (_, record) =>
        record.enabled ? (
          <Tag color="success" className="m-0">{t('enabledOn')}</Tag>
        ) : (
          <Tag className="m-0">{t('enabledOff')}</Tag>
        ),
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      search: false,
      width: 160,
      ellipsis: true,
      hideInTable: hideRemarkColumn,
      render: (_, record) => record.remark || <span className="text-slate-400">-</span>,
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
                setDrawerMode('edit');
                setSelected(record);
                setDrawerOpen(true);
              },
            },
            {
              // 测试发送对"有收件目标语义"的渠道有意义：EMAIL 测 SMTP、SMS 发真验证码、
              // EXT_* 按 schema 发一条测试消息；WEBHOOK 的端到端验证在路由规则页。
              key: 'test',
              label: t('testSend'),
              icon: <SendOutlined />,
              hidden: !(record.type === 'EMAIL' || record.type === 'SMS' || isExtType(record.type)),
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

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        <ListTable<NotificationChannel>
          actionRef={actionRef}
          columns={columns}
          request={async (params) => {
            const query = new PaginationQuery({
              paging: { page: params.current || 1, pageSize: params.pageSize || 20 },
              formValues: Object.fromEntries(
                Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
              ),
            });
            const response = await fetchListNotificationChannels(query);
            return { data: response.items || [], total: Number(response.total ?? 0), success: true };
          }}
          rowKey="id"
          search={{ labelWidth: 'auto', span: 6, defaultCollapsed: false }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
          }}
          options={{ density: true, fullScreen: true, setting: { settingIcon: <ColumnSlidersIcon /> }, reload: true }}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListNotificationChannels} columns={columns} filename="notification-channels" />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setDrawerMode('create');
                setSelected(undefined);
                setDrawerOpen(true);
              }}
            >
              {t('common:button.add')}
            </Button>,
          ]}
          size="middle"
          bordered
        />
      </div>

      {/* 新建/编辑用抽屉不用弹窗：扩展渠道的 settings 动态表单字段多（6~8 个），
          弹窗高度挤不下；抽屉纵向空间足、与 ele 端渠道抽屉同形。 */}
      <DrawerForm
        form={drawerForm}
        title={drawerMode === 'create' ? t('common:modal.create', { moduleName: t('title') }) : t('common:modal.update', { moduleName: t('title') })}
        open={drawerOpen}
        onOpenChange={(v) => {
          // 关闭一律走 drawerProps.onClose 守卫；这里只放行打开
          if (v) setDrawerOpen(true);
        }}
        onValuesChange={handleValuesChange}
        drawerProps={{ destroyOnHidden: true, size: 680, onClose: guardClose }}
        submitTimeout={3000}
        onFinish={handleSubmit}
        layout="vertical"
      >
        <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 p-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionBasic')}
          </div>
          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText
              name="name"
              label={t('name')}
              rules={[{ required: true, message: t('requiredName') }]}
            />
            <ProFormSelect
              name="type"
              label={t('type')}
              options={
                isPlatformAdmin
                  ? [
                      { label: t('typeEmail'), value: 'EMAIL' },
                      { label: t('typeWebhook'), value: 'WEBHOOK' },
                      {
                        label: t('extGroup.SMS'),
                        title: t('extGroup.SMS'),
                        options: [
                          { label: t('smsAliyun'), value: 'SMS@ALIYUN' },
                          { label: t('smsTencent'), value: 'SMS@TENCENT' },
                          ...(extTypeOptions.find((g) => g.group === 'SMS')?.options ?? []),
                        ],
                      },
                      ...extTypeOptions
                        .filter((g) => g.group !== 'SMS')
                        .map((g) => ({ label: g.label, title: g.label, options: g.options })),
                    ]
                  : [
                      { label: t('typeWebhook'), value: 'WEBHOOK' },
                      ...extTypeOptions.map((g) => ({
                        label: g.label,
                        title: g.label,
                        options: g.options,
                      })),
                    ]
              }
              disabled={drawerMode === 'edit'}
              showSearch
              rules={[{ required: true }]}
            />
          </div>
        </div>

        {/* 三类渠道各自的配置项分组显示 */}
        <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 p-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionConfig')}
          </div>
          <ProFormDependency name={['type']}>
            {({ type }) =>
              type === 'WEBHOOK' ? (
                <div className="mb-3 rounded-md border border-slate-300/40 bg-slate-500/5 px-3 py-2.5 text-xs text-slate-500 dark:border-[#263349] dark:text-slate-400">
                  {t('webhookMovedHint')}
                </div>
              ) : isExtType(type) ? (
                <SettingsFormFields schema={schemaByType.get(String(type))} />
              ) : String(type).startsWith('SMS') ? (
                <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
                  <ProFormSelect
                    name="smsProvider"
                    label={t('smsProvider')}
                    tooltip={t('smsProviderHint')}
                    options={[
                      { label: t('providerAliyun'), value: 'ALIYUN' },
                      { label: t('providerTencent'), value: 'TENCENT' },
                    ]}
                    rules={[{ required: true, message: t('requiredSmsProvider') }]}
                  />
                  <ProFormText
                    name="smsSignName"
                    label={t('smsSignName')}
                    tooltip={t('smsSignNameHint')}
                    rules={[{ required: true, message: t('requiredSmsSignName') }]}
                  />
                  <ProFormText
                    name="smsAccessKeyId"
                    label={t('smsAccessKeyId')}
                    fieldProps={{ className: 'font-mono' }}
                    rules={[{ required: true, message: t('requiredSmsAccessKeyId') }]}
                  />
                  <ProFormText.Password
                    name="smsAccessSecret"
                    label={t('smsAccessSecret')}
                    placeholder={
                      drawerMode === 'edit' ? t('smsAccessSecretKeepHint') : t('smsAccessSecretPlaceholder')
                    }
                    tooltip={t('smsAccessSecretHint')}
                    rules={
                      drawerMode === 'create' ? [{ required: true, message: t('requiredSmsAccessSecret') }] : []
                    }
                  />
                  <ProFormText
                    name="smsAppId"
                    label={t('smsAppId')}
                    tooltip={t('smsAppIdHint')}
                    placeholder="1400000000"
                    fieldProps={{ className: 'font-mono' }}
                  />
                  <ProFormText
                    name="smsRegion"
                    label={t('smsRegion')}
                    tooltip={t('smsRegionHint')}
                    placeholder="ap-guangzhou"
                    fieldProps={{ className: 'font-mono' }}
                  />
                </div>
              ) : (
                <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
                  <ProFormText
                    name="smtpHost"
                    label={t('smtpHost')}
                    placeholder="smtp.example.com"
                    fieldProps={{ className: 'font-mono' }}
                  />
                  <ProFormDigit
                    name="smtpPort"
                    label={t('smtpPort')}
                    min={1}
                    max={65535}
                    fieldProps={{ precision: 0, className: 'w-full font-mono' }}
                  />
                  <ProFormText
                    name="smtpUsername"
                    label={t('smtpUsername')}
                    fieldProps={{ className: 'font-mono' }}
                  />
                  <ProFormText.Password
                    name="password"
                    label={t('password')}
                    placeholder={drawerMode === 'edit' ? t('passwordKeepHint') : t('passwordPlaceholder')}
                    rules={
                      drawerMode === 'create' ? [{ required: true, message: t('requiredPassword') }] : []
                    }
                  />
                  <ProFormText
                    name="smtpFrom"
                    label={t('smtpFrom')}
                    placeholder="noreply@example.com"
                    fieldProps={{ className: 'font-mono' }}
                  />
                  <ProFormText name="smtpFromName" label={t('smtpFromName')} placeholder="GoWind" />
                  <ProFormSelect
                    name="smtpTls"
                    label={t('smtpTls')}
                    options={[
                      { label: t('tlsNone'), value: 'NONE' },
                      { label: t('tlsStartTls'), value: 'START_TLS' },
                      { label: t('tlsSsl'), value: 'SSL' },
                    ]}
                  />
                </div>
              )
            }
          </ProFormDependency>
        </div>

        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionStatus')}
          </div>
          <ProFormSwitch name="enabled" label={t('enabled')} />
          <ProFormTextArea
            name="remark"
            label={t('remark')}
            fieldProps={{ autoSize: { minRows: 2, maxRows: 4 }, style: { resize: 'none' } }}
          />
        </div>
      </DrawerForm>

      <ModalForm<{ recipient: string }>
        title={
          testTarget?.type === 'SMS'
            ? t('testSendTitleSms', { name: testTarget?.name || '' })
            : isExtType(testTarget?.type)
              ? t('testSendTitleExt', { name: testTarget?.name || '' })
              : t('testSendTitle', { name: testTarget?.name || '' })
        }
        width={460}
        open={!!testTarget}
        onOpenChange={(open) => {
          if (!open) setTestTarget(undefined);
        }}
        modalProps={{ destroyOnHidden: true }}
        submitTimeout={5000}
        onFinish={handleTestSend}
      >
        {(() => {
          const isSms = testTarget?.type === 'SMS';
          const isExt = isExtType(testTarget?.type);
          const extTargetLabel =
            (testTarget?.type ? schemaByType.get(testTarget.type)?.targetLabel : undefined) ||
            t('testRecipientExt');
          const label = isSms
            ? t('testRecipientPhone')
            : isExt
              ? extTargetLabel
              : t('testRecipient');
          const requiredMsg = isSms
            ? t('requiredRecipientPhone')
            : isExt
              ? t('requiredRecipientExt', { label: extTargetLabel })
              : t('requiredRecipient');
          const placeholder = isSms
            ? '13800138000'
            : isExt
              ? t('requiredRecipientExt', { label: extTargetLabel })
              : 'you@example.com';
          return (
            <ProFormText
              name="recipient"
              label={label}
              rules={[
                { required: true, message: requiredMsg },
                ...(isSms
                  ? [{ pattern: /^\+?\d[\d\s-]{4,19}$/, message: t('invalidPhone') }]
                  : testTarget?.type === 'EMAIL'
                    ? [{ type: 'email' as const, message: t('invalidEmail') }]
                    : []),
              ]}
              placeholder={placeholder}
            />
          );
        })()}
      </ModalForm>
    </ContentContainer>
  );
};

export default NotificationChannelManagement;


/** schema 字段类型 → 动态表单（settings 命名空间：提交时 values.settings = {name: value}）。 */
function SettingsFormFields({ schema }: { schema: ChannelSchema | undefined }) {
  const { t } = useTranslation('notification-channel');
  if (!schema) return null;
  return (
    <>
      {schema.targetLabel && (
        <div style={{ color: 'var(--ant-color-text-tertiary, #aaa)', fontSize: 12, marginBottom: 8 }}>
          {t('ext.targetLabel', { label: schema.targetLabel })}
        </div>
      )}
      {(schema.fields ?? []).map((f) => {
        const name = ['settings', String(f.name)];
        const label = String(f.label ?? f.name);
        const rules = f.required ? [{ required: true, message: t('ext.required', { label }) }] : [];
        const common = { name, label, rules, tooltip: f.hint || undefined, extra: undefined };
        switch (f.type) {
          case 'textarea':
            return (
              <ProFormTextArea
                key={f.name}
                {...common}
                fieldProps={{ rows: 3, placeholder: f.placeholder }}
              />
            );
          case 'number':
            return (
              <ProFormDigit
                key={f.name}
                {...common}
                fieldProps={{ precision: 0, placeholder: f.placeholder }}
              />
            );
          case 'password':
            return (
              <ProFormText.Password
                key={f.name}
                {...(common as ProFormItemProps)}
                placeholder={f.placeholder || t('ext.secretKeepHint')}
              />
            );
          case 'select':
            return (
              <ProFormSelect
                key={f.name}
                {...common}
                options={(f.options ?? []).map((o) => ({ label: o === '' ? t('ext.optionDefault') : o, value: o }))}
                fieldProps={{ allowClear: true }}
              />
            );
          default:
            return <ProFormText key={f.name} {...common} placeholder={f.placeholder} />;
        }
      })}
    </>
  );
}
