import { useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import { ListTable, TableExportButton, PaginationQuery, TABLE } from '@go-wind/admin-react';
import { Button, Drawer, Tag, Tooltip, Typography } from 'antd';
import { EyeOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  notificationservicev1_Channel,
  notificationservicev1_DeliveryStatus,
  notificationservicev1_NotificationDelivery as NotificationDelivery,
} from '@/api/generated/admin/service/v1';
import { fetchListNotificationDeliveries } from '@/api/hooks/notification-delivery';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 通知投递台账（只读）
 *
 * 一行 = 一次投递事实。status 的语义差别值得看清：
 * SKIPPED 是"压根没发出去过"（渠道没配/没启用），FAILED 才是"发了但被退回"。
 * SENDING 有两种读法，靠 attempts 分辨：0 = 已入队还没开拨；>0 = 拨过号但还没定案。
 */

const STATUS_COLORS: Record<notificationservicev1_DeliveryStatus, string> = {
  SENDING: 'processing',
  SENT: 'success',
  FAILED: 'error',
  SKIPPED: 'warning',
  DELIVERY_STATUS_UNSPECIFIED: 'default',
};

const CHANNEL_COLORS: Record<notificationservicev1_Channel, string> = {
  EMAIL: 'blue',
  SMS: 'green',
  WEBHOOK: 'purple',
  INTERNAL: 'cyan',
  EXT: 'geekblue',
  CHANNEL_UNSPECIFIED: 'default',
};

const EVENT_TYPE_KEYS = [
  'MONITOR_ALERT',
  'PLAN_EXPIRING',
  'QUOTA_EXCEEDED',
  'APPROVAL_FINISHED',
  'PASSWORD_RESET_CODE',
  'CONTACT_BIND_CODE',
  'PHONE_BIND_CODE',
  'CHANNEL_TEST_EMAIL',
  'CHANNEL_TEST_SMS',
  'CHANNEL_TEST_EXT',
  'INTERNAL_MESSAGE',
] as const;

const statusOptions = (t: (key: string) => string) =>
  (['SENDING', 'SENT', 'FAILED', 'SKIPPED'] as const).map((value) => ({
    value,
    label: t(`statusMap.${value}`),
  }));

const eventTypeOptions = (t: (key: string, opts?: Record<string, unknown>) => string) =>
  EVENT_TYPE_KEYS.map((value) => ({
    value,
    label: t(`eventTypeMap.${value}`, { defaultValue: value }),
  }));

const channelOptions = (t: (key: string) => string) =>
  (['EMAIL', 'WEBHOOK', 'INTERNAL', 'SMS', 'EXT'] as const).map((value) => ({
    value,
    label: t(`channelMap.${value}`),
  }));

const toSnakeCase = (key: string) => key.replace(/[A-Z]/g, (c) => `_${c.toLowerCase()}`);

const NotificationDeliveryPage = () => {
  const { t } = useTranslation('notification-delivery');
  const actionRef = useRef<ActionType>(null);
  const latestFormValuesRef = useRef<Record<string, unknown>>({});
  const [detailRecord, setDetailRecord] = useState<NotificationDelivery | undefined>();

  const formatEventType = (eventType?: string) =>
    eventType ? t(`eventTypeMap.${eventType}`, { defaultValue: eventType }) : '-';

  const columns: ProColumns<NotificationDelivery>[] = [
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 168,
      valueType: 'dateTime',
      hideInSearch: true,
      sorter: true,
      render: (_, record) =>
        record.createdAt ? (
          <span className="font-mono text-xs tabular-nums">{record.createdAt}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('eventType'),
      dataIndex: 'eventType',
      width: 132,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        showSearch: true,
        options: eventTypeOptions(t),
      },
      render: (_, record) => formatEventType(record.eventType),
    },
    {
      title: t('channel'),
      dataIndex: 'channel',
      width: 96,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        showSearch: true,
        options: channelOptions(t),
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
      title: t('target'),
      dataIndex: 'target',
      width: 190,
      ellipsis: true,
      tooltip: t('targetMaskedHint'),
      fieldProps: { allowClear: true },
      render: (_, record) =>
        record.target ? (
          <span className="font-mono text-xs">{record.target}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 108,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: statusOptions(t),
      },
      render: (_, record) =>
        record.status ? (
          <Tag color={STATUS_COLORS[record.status]} className="m-0">
            {t(`statusMap.${record.status}`)}
          </Tag>
        ) : (
          '-'
        ),
    },
    {
      title: t('attempts'),
      dataIndex: 'attempts',
      width: 96,
      align: 'right',
      hideInSearch: true,
      tooltip: t('attemptsHint'),
      render: (_, record) => (
        <span className="font-mono text-xs tabular-nums">{record.attempts ?? 0}</span>
      ),
    },
    {
      title: t('requestId'),
      dataIndex: 'requestId',
      width: 185,
      ellipsis: { showTitle: false },
      tooltip: t('requestIdHint'),
      fieldProps: { allowClear: true },
      render: (_, record) =>
        record.requestId ? (
          <Typography.Text
            copyable={{ text: record.requestId }}
            ellipsis={{ tooltip: record.requestId }}
            className="max-w-[155px] font-mono text-xs"
          >
            {record.requestId}
          </Typography.Text>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('lastError'),
      dataIndex: 'lastError',
      hideInSearch: true,
      ellipsis: { showTitle: false },
      render: (_, record) =>
        record.lastError ? (
          <Tooltip title={record.lastError} placement="topLeft">
            <span className="block truncate font-mono text-xs text-rose-500 dark:text-rose-400">
              {record.lastError}
            </span>
          </Tooltip>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    // 以下次要字段移入详情抽屉，保留 hideInTable 以便导出/列设置按需勾选
    {
      title: t('recipientUserId'),
      dataIndex: 'recipientUserId',
      width: 110,
      hideInSearch: true,
      hideInTable: true,
      render: (_, record) => record.recipientUserId ?? '-',
    },
    {
      title: t('channelId'),
      dataIndex: 'channelId',
      width: 100,
      hideInSearch: true,
      hideInTable: true,
      render: (_, record) => record.channelId ?? '-',
    },
    {
      title: t('relatedId'),
      dataIndex: 'relatedId',
      width: 100,
      hideInSearch: true,
      hideInTable: true,
      tooltip: t('relatedIdHint'),
      render: (_, record) => record.relatedId ?? '-',
    },
    {
      title: t('sentAt'),
      dataIndex: 'sentAt',
      width: 168,
      valueType: 'dateTime',
      hideInSearch: true,
      hideInTable: true,
    },
    {
      title: t('actions'),
      valueType: 'option',
      width: 88,
      fixed: 'right',
      render: (_, record) => (
        <Button
          type="link"
          size="small"
          icon={<EyeOutlined />}
          onClick={() => setDetailRecord(record)}
        >
          {t('detail')}
        </Button>
      ),
    },
  ];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        <ListTable<NotificationDelivery>
          actionRef={actionRef}
          columns={columns}
          request={async (params, sorter) => {
            const formValues = Object.fromEntries(
              Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
            );
            latestFormValuesRef.current = formValues;
            const query = new PaginationQuery({
              paging: {
                page: params.current || 1,
                pageSize: params.pageSize || 20,
              },
              formValues,
              orderBy:
                sorter && Object.keys(sorter).length > 0
                  ? Object.entries(sorter).map(([key, value]) =>
                      value === 'ascend' ? toSnakeCase(key) : `-${toSnakeCase(key)}`,
                    )
                  : ['-created_at'],
            });

            const response = await fetchListNotificationDeliveries(query);

            return {
              data: response.items || [],
              total: Number(response.total ?? 0),
              success: true,
            };
          }}
          rowKey="id"
          search={{
            optionRender: searchOptionRender,
            labelWidth: 'auto',
            defaultCollapsed: false,
            collapseRender: false,
          }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
            showQuickJumper: true,
          }}
          toolBarRender={() => [
            <TableExportButton
              key="export"
              fetcher={fetchListNotificationDeliveries}
              columns={columns}
              filename="notification-deliveries"
              serverExport={{
                url: 'admin/v1/notification-deliveries:export',
                buildQuery: () => new PaginationQuery({ formValues: latestFormValuesRef.current }),
              }}
            />,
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

      <Drawer
        title={t('detailTitle')}
        open={!!detailRecord}
        size={560}
        onClose={() => setDetailRecord(undefined)}
        destroyOnHidden
      >
        {detailRecord ? (
          <div className="flex flex-col gap-4">
            <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
              <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
                {t('sectionSummary')}
              </div>
              <div className="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
                <div>
                  <div className="mb-1 text-xs text-slate-500 dark:text-slate-400">
                    {t('eventType')}
                  </div>
                  <div className="font-medium">{formatEventType(detailRecord.eventType)}</div>
                </div>
                <div>
                  <div className="mb-1 text-xs text-slate-500 dark:text-slate-400">
                    {t('status')}
                  </div>
                  <div>
                    {detailRecord.status ? (
                      <Tag color={STATUS_COLORS[detailRecord.status]} className="m-0">
                        {t(`statusMap.${detailRecord.status}`)}
                      </Tag>
                    ) : (
                      '-'
                    )}
                  </div>
                </div>
                <div>
                  <div className="mb-1 text-xs text-slate-500 dark:text-slate-400">
                    {t('channel')}
                  </div>
                  <div>
                    {detailRecord.channel ? (
                      <Tag color={CHANNEL_COLORS[detailRecord.channel]} className="m-0">
                        {t(`channelMap.${detailRecord.channel}`)}
                      </Tag>
                    ) : (
                      '-'
                    )}
                  </div>
                </div>
                <div>
                  <div className="mb-1 text-xs text-slate-500 dark:text-slate-400">
                    {t('attempts')}
                  </div>
                  <div className="font-mono tabular-nums">{detailRecord.attempts ?? 0}</div>
                </div>
                <div className="col-span-2">
                  <div className="mb-1 text-xs text-slate-500 dark:text-slate-400">
                    {t('target')}
                  </div>
                  <div className="break-all font-mono text-xs">{detailRecord.target || '-'}</div>
                </div>
              </div>
            </div>

            <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
              <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
                {t('sectionMeta')}
              </div>
              <div className="grid grid-cols-2 gap-x-4 gap-y-3 text-xs">
                <div>
                  <div className="mb-1 text-slate-500 dark:text-slate-400">{t('createdAt')}</div>
                  <div className="font-mono tabular-nums">{detailRecord.createdAt || '-'}</div>
                </div>
                <div>
                  <div className="mb-1 text-slate-500 dark:text-slate-400">{t('sentAt')}</div>
                  <div className="font-mono tabular-nums">{detailRecord.sentAt || '-'}</div>
                </div>
                <div>
                  <div className="mb-1 text-slate-500 dark:text-slate-400">
                    {t('recipientUserId')}
                  </div>
                  <div className="font-mono">{detailRecord.recipientUserId ?? '-'}</div>
                </div>
                <div>
                  <div className="mb-1 text-slate-500 dark:text-slate-400">{t('channelId')}</div>
                  <div className="font-mono">{detailRecord.channelId ?? '-'}</div>
                </div>
                <div>
                  <div className="mb-1 text-slate-500 dark:text-slate-400">{t('relatedId')}</div>
                  <div className="font-mono">{detailRecord.relatedId ?? '-'}</div>
                </div>
                <div className="col-span-2">
                  <div className="mb-1 text-slate-500 dark:text-slate-400">{t('requestId')}</div>
                  {detailRecord.requestId ? (
                    <Typography.Text copyable className="break-all font-mono text-xs">
                      {detailRecord.requestId}
                    </Typography.Text>
                  ) : (
                    '-'
                  )}
                </div>
              </div>
            </div>

            {detailRecord.lastError ? (
              <div className="rounded-lg border border-rose-500/30 bg-rose-500/10 p-4">
                <div className="mb-2 text-xs font-medium uppercase tracking-wider text-rose-500 dark:text-rose-400">
                  {t('sectionError')}
                </div>
                <pre className="m-0 whitespace-pre-wrap break-all font-mono text-xs text-rose-600 dark:text-rose-300">
                  {detailRecord.lastError}
                </pre>
              </div>
            ) : null}
          </div>
        ) : null}
      </Drawer>
    </ContentContainer>
  );
};

export default NotificationDeliveryPage;
