import type { ProColumns, ActionType } from '@ant-design/pro-components';
import { ListTable } from '@go-wind/admin-react';
import TableActions from '@/components/common/TableActions';
import { App, Tag, Tooltip, Typography } from 'antd';
import { LogoutOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  online_sessionservicev1_OnlineSession as OnlineSession,
} from '@/api/generated/admin/service/v1';
import {
  fetchListOnlineSessions,
  useForceLogoutSession,
} from '@/api/hooks/online-session';
import { TableExportButton } from '@go-wind/admin-react';
import { TABLE } from '@go-wind/admin-react';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';
import { useRef } from 'react';

/** 轻量解析 User-Agent 为可读摘要（如 Chrome 159 · Windows 10） */
const parseUserAgent = (ua?: string): string => {
  if (!ua) return '-';
  let browser = '';
  const edge = ua.match(/Edg\/(\d+)/);
  const chrome = ua.match(/Chrome\/(\d+)/);
  const firefox = ua.match(/Firefox\/(\d+)/);
  const safari = ua.match(/Version\/(\d+).*Safari/);
  if (edge) browser = `Edge ${edge[1]}`;
  else if (chrome) browser = `Chrome ${chrome[1]}`;
  else if (firefox) browser = `Firefox ${firefox[1]}`;
  else if (safari) browser = `Safari ${safari[1]}`;

  let os = '';
  if (/Windows NT 10\.0/.test(ua)) os = 'Windows';
  else if (/Windows NT/.test(ua)) os = 'Windows';
  else if (/Mac OS X/.test(ua)) os = /iPhone|iPad/.test(ua) ? 'iOS' : 'macOS';
  else if (/Android/.test(ua)) os = 'Android';
  else if (/Linux/.test(ua)) os = 'Linux';

  if (browser && os) return `${browser} · ${os}`;
  return browser || os || ua;
};

/**
 * 在线用户（在线会话）页面
 * 数据来自 Redis 会话元数据：登录 / 刷新轮换 / MFA 验证通过时写入，
 * 随 refresh token 过期或吊销消失。支持按用户名/IP 搜索与强制下线。
 */
const OnlineSessionPage = () => {
  const { t } = useTranslation('online-session');
  const actionRef = useRef<ActionType>(null);
  const { message } = App.useApp();

  const forceLogoutMutation = useForceLogoutSession({
    onSuccess: () => {
      message.success(t('forceLogoutSuccess'));
      actionRef.current?.reload();
    },
  });

  const handleForceLogout = async (record: OnlineSession) => {
    if (!record.jti || record.userId === undefined) {
      return;
    }
    try {
      await forceLogoutMutation.mutateAsync({
        clientType: record.clientType,
        userId: record.userId,
        jti: record.jti,
      });
    } catch (error: any) {
      console.error('Failed to force logout session:', error);
      message.error(error.message || t('forceLogoutFailed'));
    }
  };

  const columns: ProColumns<OnlineSession>[] = [
    {
      title: t('username'),
      dataIndex: 'username',
      width: 150,
      ellipsis: true,
      hideInSearch: true, // 后端仅支持 keyword 聚合过滤（用户名/IP），单独的 username 搜索不生效
      render: (_, record) => (
        <span className="inline-flex items-center gap-2 font-medium">
          <span className="inline-block size-2 shrink-0 rounded-full bg-emerald-500" />
          <span className="truncate">{record.username || record.userId || '-'}</span>
        </span>
      ),
    },
    {
      title: t('tenant'),
      dataIndex: 'tenantId',
      width: 90,
      hideInSearch: true,
      render: (_, record) =>
        Number(record.tenantId ?? 0) === 0 ? (
          <Tag>{t('platform')}</Tag>
        ) : (
          <span className="font-mono text-xs tabular-nums">#{record.tenantId}</span>
        ),
    },
    {
      title: t('clientType'),
      dataIndex: 'clientType',
      width: 100,
      hideInSearch: true,
      render: (_, record) =>
        record.clientType === 'app' ? (
          <Tag color="purple">{t('clientApp')}</Tag>
        ) : (
          <Tag color="blue">{t('clientAdmin')}</Tag>
        ),
    },
    {
      title: t('ipAddress'),
      dataIndex: 'ipAddress',
      width: 150,
      ellipsis: true,
      hideInSearch: true, // 同上，IP 过滤并入 keyword
      render: (_, record) =>
        record.ipAddress ? (
          <Typography.Text
            className="font-mono text-xs"
            copyable={{ text: record.ipAddress }}
          >
            {record.ipAddress}
          </Typography.Text>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('userAgent'),
      dataIndex: 'userAgent',
      hideInSearch: true,
      ellipsis: { showTitle: false },
      render: (_, record) => (
        <Tooltip
          styles={{ container: { maxWidth: 420 } }}
          title={record.userAgent || '-'}
          placement="topLeft"
        >
          <span className="text-xs">{parseUserAgent(record.userAgent)}</span>
        </Tooltip>
      ),
    },
    {
      title: t('deviceId'),
      dataIndex: 'deviceId',
      width: 140,
      hideInSearch: true,
      ellipsis: true,
      render: (_, record) =>
        record.deviceId ? (
          <span className="font-mono text-xs">{record.deviceId}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('loginAt'),
      dataIndex: 'loginAt',
      width: 170,
      valueType: 'dateTime',
      hideInSearch: true,
    },
    {
      // 搜索框只有一个"用户名/IP"关键词，对应后端 keyword 过滤
      title: t('keyword'),
      dataIndex: 'keyword',
      hideInTable: true,
      fieldProps: {
        placeholder: t('keywordPlaceholder'),
      },
    },
    {
      title: t('actions'),
      valueType: 'option',
      // 实测需 109px，110 仅剩 1px 余量，抬到 120 留字体渲染误差空间
      width: 120,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'force-logout',
              label: t('forceLogout'),
              icon: <LogoutOutlined />,
              danger: true,
              confirm: {
                title: t('forceLogoutConfirm'),
                description: t('forceLogoutConfirmDesc', {
                  user: record.username || record.userId,
                }),
                okLoading: forceLogoutMutation.isPending,
              },
              onClick: () => handleForceLogout(record),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        <ListTable<OnlineSession>
          actionRef={actionRef}
          columns={columns}
          request={async (params) => {
            const response = await fetchListOnlineSessions({
              page: params.current || 1,
              pageSize: params.pageSize || 20,
              keyword: (params.keyword as string) || undefined,
            });
            return {
              data: response.items || [],
              total: Number(response.total ?? 0),
              success: true,
            };
          }}
          toolBarRender={() => [
            <TableExportButton
              key="export"
              fetcher={(q) =>
                fetchListOnlineSessions({
                  page: Number(q.paging?.page) || 1,
                  pageSize: Number(q.paging?.pageSize) || 1000,
                  keyword: (q.formValues?.keyword as string) || undefined,
                })
              }
              columns={columns}
              filename="online-sessions"
            />,
          ]}
          rowKey={(record) => `${record.clientType}-${record.userId}-${record.jti}`}
          search={{ optionRender: searchOptionRender,
            labelWidth: 'auto',
            defaultCollapsed: false, collapseRender: false,
          }}
          polling={30}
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
          cardBordered={false}
          scroll={{

            x: 1200,
          }}
        />
      </div>
    </ContentContainer>
  );
};

export default OnlineSessionPage;
