import { useRef } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import dayjs, { type Dayjs } from 'dayjs';
import { ListTable, PaginationQuery, TABLE, useProTableScrollY } from '@go-wind/admin-react';
import { Tag } from 'antd';
import { useTranslation } from 'react-i18next';
import type { auditservicev1_LoginAuditLog as LoginAuditLog } from '@/api/generated/admin/service/v1';
import { fetchListLoginAuditLogs } from '@/api/hooks/login-audit-log';
import {
  getStatusMap,
  getStatusOptions,
  getActionTypeMap,
  getActionTypeOptions,
  getRiskLevelMap,
} from '@/pages/app/log/login-audit-log/constants';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

interface LoginLogPageProps {
  userId: string | number | undefined;
}

/**
 * 用户详情 - 登录日志 Tab
 */
const LoginLogPage: React.FC<LoginLogPageProps> = ({ userId }) => {
  const { t } = useTranslation('login-audit-log');
  const actionRef = useRef<ActionType>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const tableScrollY = useProTableScrollY(containerRef);

  const statusMap = getStatusMap(t);
  const actionTypeMap = getActionTypeMap(t);
  const riskLevelMap = getRiskLevelMap(t);

  const columns: ProColumns<LoginAuditLog>[] = [
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 168,
      hideInSearch: true,
      render: (_, record) =>
        record.createdAt ? (
          <span className="font-mono text-xs tabular-nums">
            {dayjs(record.createdAt).format('YYYY-MM-DD HH:mm:ss')}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      valueType: 'dateTimeRange',
      hideInTable: true,
      search: {
        transform: (values?: Array<string | Dayjs>) => {
          const fmt = (v?: string | Dayjs) =>
            typeof v === 'string' ? v : v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : undefined;
          return {
            created_at__gte: fmt(values?.[0]),
            created_at__lte: fmt(values?.[1]),
          };
        },
      },
      fieldProps: {
        showTime: true,
        presets: [
          {
            label: t('common:dateRange.today'),
            value: [dayjs().startOf('day'), dayjs().endOf('day')],
          },
          {
            label: t('common:dateRange.yesterday'),
            value: [
              dayjs().subtract(1, 'day').startOf('day'),
              dayjs().subtract(1, 'day').endOf('day')],
          },
          {
            label: t('common:dateRange.thisWeek'),
            value: [dayjs().startOf('week'), dayjs().endOf('week')],
          },
          {
            label: t('common:dateRange.lastWeek'),
            value: [
              dayjs().subtract(1, 'week').startOf('week'),
              dayjs().subtract(1, 'week').endOf('week')],
          },
          {
            label: t('common:dateRange.thisMonth'),
            value: [dayjs().startOf('month'), dayjs().endOf('month')],
          },
          {
            label: t('common:dateRange.lastMonth'),
            value: [
              dayjs().subtract(1, 'month').startOf('month'),
              dayjs().subtract(1, 'month').endOf('month')],
          },
        ],
      },
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 100,
      valueType: 'select',
      fieldProps: {
        options: getStatusOptions(t),
        allowClear: true,
      },
      render: (_, record) => {
        const config = statusMap[record.status as keyof typeof statusMap];
        if (!config) return record.status || <span className="text-slate-400">-</span>;
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: t('actionType'),
      dataIndex: 'actionType',
      width: 110,
      valueType: 'select',
      fieldProps: {
        options: getActionTypeOptions(t),
        allowClear: true,
      },
      render: (_, record) => {
        const config = actionTypeMap[record.actionType as keyof typeof actionTypeMap];
        if (!config) return record.actionType || <span className="text-slate-400">-</span>;
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: t('riskLevel'),
      dataIndex: 'riskLevel',
      width: 95,
      hideInSearch: true,
      render: (_, record) => {
        const config = riskLevelMap[record.riskLevel as keyof typeof riskLevelMap];
        if (!config) return record.riskLevel || <span className="text-slate-400">-</span>;
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: t('ipAddress'),
      dataIndex: 'ipAddress',
      width: 140,
      render: (_, record) =>
        record.ipAddress ? (
          <span className="font-mono text-xs tabular-nums">{record.ipAddress}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('geoLocation'),
      dataIndex: 'geoLocation',
      width: 150,
      hideInSearch: true,
      render: (_, record) => {
        const geo = record.geoLocation as any;
        const text = geo ? `${geo.province || ''} ${geo.city || ''}`.trim() : '';
        return text ? <span>{text}</span> : <span className="text-slate-400">-</span>;
      },
    },
    {
      title: t('platform'),
      dataIndex: 'deviceInfo',
      width: 180,
      hideInSearch: true,
      render: (_, record) => {
        const info = record.deviceInfo as any;
        const text = info ? `${info.osName || ''} ${info.browserName || ''}`.trim() : '';
        return text ? <span>{text}</span> : <span className="text-slate-400">-</span>;
      },
    },
  ];

  return (
    <div
      ref={containerRef}
      style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', height: '100%' }}
    >
      <ListTable<LoginAuditLog>
        actionRef={actionRef}
        columns={columns}
        params={{ userId }}
        request={async (params) => {
          const formValues: Record<string, any> = {};
          Object.entries(params).forEach(([key, value]) => {
            if (!['current', 'pageSize', 'userId'].includes(key) && value !== undefined && value !== '') {
              formValues[key] = value;
            }
          });
          if (userId) {
            formValues.user_id = userId.toString();
          }

          const query = new PaginationQuery({
            paging: {
              page: params.current || 1,
              pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
            },
            formValues,
          });

          const response = await fetchListLoginAuditLogs(query);

          return {
            data: response.items || [],
            total: Number(response.total ?? 0),
            success: true,
          };
        }}
        rowKey="id"
        form={{ colon: false }}
        search={{
          optionRender: searchOptionRender,
          labelWidth: 'auto',
          defaultCollapsed: true,
        }}
        pagination={{
          defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
          showSizeChanger: true,
          showQuickJumper: true,
        }}
        options={{
          density: true,
          fullScreen: true,
          setting: { settingIcon: <ColumnSlidersIcon /> },
          reload: true,
        }}
        size="middle"
        bordered
        cardBordered
        scroll={{ y: tableScrollY }}
      />
    </div>
  );
};

export default LoginLogPage;
