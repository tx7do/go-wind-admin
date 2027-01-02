import { useMemo, useState } from 'react';
import { Table, Tag, Tooltip, App, Popconfirm, Button } from 'antd';
import type { TableColumnsType } from 'antd';
import { DesktopOutlined, LogoutOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import {
  useListMyOnlineSessions,
  useRevokeMyOnlineSession,
} from '@/api/hooks/online-session';
import type { online_sessionservicev1_OnlineSession as OnlineSession } from '@/api/generated/admin/service/v1';
import { formatDateTime } from '@go-wind/admin-react';

/** 将冗长的 User-Agent 解析为简洁的「浏览器 · 操作系统」展示 */
function formatUserAgent(ua?: string): string {
  if (!ua) return '-';
  if (ua.startsWith('curl/')) return ua;
  let browser = '';
  const edge = ua.match(/Edg\/([\d.]+)/);
  const chrome = ua.match(/Chrome\/([\d.]+)/);
  const firefox = ua.match(/Firefox\/([\d.]+)/);
  const safari = ua.match(/Version\/([\d.]+).*Safari/);
  if (edge) browser = `Edge ${edge[1].split('.')[0]}`;
  else if (chrome) browser = `Chrome ${chrome[1].split('.')[0]}`;
  else if (firefox) browser = `Firefox ${firefox[1].split('.')[0]}`;
  else if (safari) browser = `Safari ${safari[1].split('.')[0]}`;

  let os = '';
  if (/Windows NT 10/.test(ua)) os = 'Windows';
  else if (/Mac OS X/.test(ua)) os = 'macOS';
  else if (/Linux/.test(ua)) os = 'Linux';
  else if (/Android/.test(ua)) os = 'Android';
  else if (/iPhone|iPad/.test(ua)) os = 'iOS';

  if (browser && os) return `${browser} · ${os}`;
  return browser || os || ua;
}

const MySessions = () => {
  const { t } = useTranslation('online-session');
  const { message } = App.useApp();
  const { data, isLoading } = useListMyOnlineSessions();
  const [revokingAll, setRevokingAll] = useState(false);

  const revokeMutation = useRevokeMyOnlineSession({
    onSuccess: () => {
      message.success(t('revokeSuccess'));
    },
  });

  const items = data?.items ?? [];
  const otherSessions = useMemo(() => items.filter((s) => !s.current && s.jti), [items]);

  const handleRevoke = async (record: OnlineSession) => {
    if (!record.jti) return;
    try {
      await revokeMutation.mutateAsync({
        clientType: record.clientType,
        jti: record.jti,
      });
    } catch (error: any) {
      console.error('Failed to revoke session:', error);
      message.error(error.message || t('revokeFailed'));
    }
  };

  const handleRevokeAllOthers = async () => {
    if (otherSessions.length === 0) return;
    setRevokingAll(true);
    try {
      await Promise.all(
        otherSessions.map((s) =>
          revokeMutation.mutateAsync({ clientType: s.clientType, jti: s.jti! }),
        ),
      );
      message.success(t('revokeOthersSuccess', { ns: 'profile' }));
    } catch (error: any) {
      console.error('Failed to revoke other sessions:', error);
      message.error(error?.message || t('revokeFailed'));
    } finally {
      setRevokingAll(false);
    }
  };

  const columns: TableColumnsType<OnlineSession> = [
    {
      title: t('clientType'),
      dataIndex: 'clientType',
      width: 110,
      render: (_, record) =>
        record.clientType === 'app' ? (
          <Tag color="purple" className="!m-0">{t('clientApp')}</Tag>
        ) : (
          <Tag color="blue" className="!m-0">{t('clientAdmin')}</Tag>
        ),
    },
    {
      title: t('ipAddress'),
      dataIndex: 'ipAddress',
      width: 140,
      render: (val) =>
        val ? (
          <span className="font-mono text-xs tabular-nums">{val}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('userAgent'),
      dataIndex: 'userAgent',
      ellipsis: true,
      render: (val: string) =>
        val ? (
          <Tooltip title={val}>
            <span className="cursor-help font-mono text-xs text-slate-700 dark:text-slate-300">
              {formatUserAgent(val)}
            </span>
          </Tooltip>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('loginAt'),
      dataIndex: 'loginAt',
      width: 168,
      render: (val) => (
        <span className="font-mono text-xs tabular-nums">
          {formatDateTime(val as any) || '-'}
        </span>
      ),
    },
    {
      title: t('status'),
      width: 120,
      fixed: 'right',
      render: (_, record) =>
        record.current ? (
          <Tag color="success" className="!m-0">{t('currentSession')}</Tag>
        ) : (
          <Popconfirm
            title={t('revokeConfirm')}
            okButtonProps={{ loading: revokeMutation.isPending }}
            onConfirm={() => handleRevoke(record)}
          >
            <Button danger size="small" icon={<LogoutOutlined />}>
              {t('revoke')}
            </Button>
          </Popconfirm>
        ),
    },
  ];

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50/70 px-4 py-3 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="flex items-center gap-2.5">
          <DesktopOutlined className="text-slate-500 dark:text-slate-400" />
          <span className="text-xs text-slate-600 dark:text-slate-300">
            {t('mySessionsHint')}
          </span>
          <Tag color="blue" className="!m-0 !rounded-full font-mono text-[11px]">
            {items.length}
          </Tag>
        </div>

        {otherSessions.length > 0 && (
          <Popconfirm
            title={t('revokeOthersConfirm', { ns: 'profile', count: otherSessions.length })}
            onConfirm={handleRevokeAllOthers}
          >
            <Button danger size="small" icon={<LogoutOutlined />} loading={revokingAll}>
              {t('revokeOthersBtn', { ns: 'profile' })}
            </Button>
          </Popconfirm>
        )}
      </div>

      <Table<OnlineSession>
        rowKey={(record) => `${record.clientType}-${record.jti}`}
        dataSource={items}
        loading={isLoading}
        pagination={false}
        size="middle"
        bordered
        columns={columns}
        locale={{ emptyText: t('noSessions') }}
      />
    </div>
  );
};

export default MySessions;
