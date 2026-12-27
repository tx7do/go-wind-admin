import { useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  Avatar,
  Button,
  Card,
  Col,
  Empty,
  Row,
  Skeleton,
  Tag,
  Typography,
} from 'antd';
import {
  BarChartOutlined,
  BookOutlined,
  CheckCircleOutlined,
  ClockCircleOutlined,
  FileSearchOutlined,
  GlobalOutlined,
  MenuOutlined,
  RightOutlined,
  TeamOutlined,
  UserOutlined,
} from '@ant-design/icons';
import {
  formatDateTime,
  PaginationQuery,
  useI18n,
  usePreferencesStore,
  useUserStore,
} from '@go-wind/admin-react';
import { apiClient } from '@/api/client';
import { useListMyOnlineSessions } from '@/api/hooks/online-session';
import { fetchListUserInbox } from '@/api/hooks/internal-message';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';

const { Text, Title } = Typography;

type LinkTone = 'blue' | 'cyan' | 'violet' | 'emerald';

const LINK_TONE_STYLE: Record<LinkTone, { bg: string; color: string }> = {
  blue: {
    bg: 'var(--ant-color-primary-bg)',
    color: 'var(--gowind-primary-text)',
  },
  cyan: {
    bg: 'rgba(6, 182, 212, 0.12)',
    color: '#0e7490',
  },
  violet: {
    bg: 'rgba(139, 92, 246, 0.12)',
    color: '#7c3aed',
  },
  emerald: {
    bg: 'rgba(16, 185, 129, 0.12)',
    color: '#047857',
  },
};

const QUICK_LINKS: Array<{
  path: string;
  labelKey: string;
  icon: React.ReactNode;
  tone: LinkTone;
}> = [
  { path: '/opm/users', labelKey: 'users', icon: <UserOutlined />, tone: 'blue' },
  { path: '/permission/roles', labelKey: 'roles', icon: <TeamOutlined />, tone: 'blue' },
  { path: '/permission/menus', labelKey: 'menus', icon: <MenuOutlined />, tone: 'blue' },
  { path: '/workflow/approval-center', labelKey: 'workflow-approval-center', icon: <CheckCircleOutlined />, tone: 'emerald' },
  { path: '/system/dict', labelKey: 'dict', icon: <BookOutlined />, tone: 'cyan' },
  { path: '/system/tasks', labelKey: 'tasks', icon: <ClockCircleOutlined />, tone: 'cyan' },
  { path: '/monitor/online-sessions', labelKey: 'online-sessions', icon: <GlobalOutlined />, tone: 'violet' },
  { path: '/log/login-audit-logs', labelKey: 'login-audit-log', icon: <FileSearchOutlined />, tone: 'emerald' },
];

const greetingKeyByHour = (hour: number) => {
  if (hour < 6) return 'workspace.greeting.night';
  if (hour < 12) return 'workspace.greeting.morning';
  if (hour < 18) return 'workspace.greeting.afternoon';
  return 'workspace.greeting.evening';
};

/** 简洁时间格式化：今日仅显示 HH:mm，往日显示完整格式化文本 */
function formatCompactTime(raw?: string): string {
  if (!raw) return '-';
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return formatDateTime(raw);
  const now = new Date();
  const isToday =
    d.getFullYear() === now.getFullYear() &&
    d.getMonth() === now.getMonth() &&
    d.getDate() === now.getDate();
  if (isToday) {
    return d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });
  }
  const mm = String(d.getMonth() + 1).padStart(2, '0');
  const dd = String(d.getDate()).padStart(2, '0');
  const hh = String(d.getHours()).padStart(2, '0');
  const min = String(d.getMinutes()).padStart(2, '0');
  return `${mm}-${dd} ${hh}:${min}`;
}

/**
 * 工作台：个人日常办公与快捷入口聚合页（含「我的待办」「我的站内信」「我的活跃会话」）。
 */
const Workspace = () => {
  const { t } = useI18n('dashboard');
  const { t: tRoutes } = useI18n('routes');
  const { t: tSession } = useI18n('online-session');
  const navigate = useNavigate();

  const userInfo = useUserStore((s) => s.userInfo);
  const locale = usePreferencesStore((s) => s.preferences.app.locale);
  const defaultAvatar = usePreferencesStore((s) => s.preferences.app.defaultAvatar);
  const isDark = usePreferencesStore((s) => s.preferences.theme.mode === 'dark');

  const greetingKey = useMemo(() => greetingKeyByHour(new Date().getHours()), []);
  const displayName = userInfo?.nickname || userInfo?.username || '';
  const greetingText = displayName
    ? t(`${greetingKey}With`, { name: displayName })
    : t(greetingKey);

  const todayText = useMemo(() => {
    const date = new Intl.DateTimeFormat(locale, {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      weekday: 'long',
    }).format(new Date());
    return t('workspace.today', { date });
  }, [locale, t]);

  // 我的站内信未读数
  const { data: inboxUnread } = useQuery({
    queryKey: ['inboxPreview', userInfo?.id],
    queryFn: async () => {
      const query = new PaginationQuery({
        paging: { page: 1, pageSize: 1 },
        formValues: { recipient_user_id: String(userInfo?.id), status: 'RECEIVED' },
      });
      return await fetchListUserInbox(query);
    },
    enabled: Boolean(userInfo?.id),
  });

  // 我的站内信最近 6 条
  const inboxRecentQuery = useQuery({
    queryKey: ['inboxPreviewList', userInfo?.id],
    queryFn: async () => {
      const query = new PaginationQuery({
        paging: { page: 1, pageSize: 6 },
        formValues: { recipient_user_id: String(userInfo?.id) },
      });
      return await fetchListUserInbox(query);
    },
    enabled: Boolean(userInfo?.id),
  });

  // 我的待办审批（来自既有 WorkflowService.GetMyTasks）
  const myTodosQuery = useQuery({
    queryKey: ['workspaceMyTodos', userInfo?.id],
    queryFn: () =>
      apiClient.workflowService.GetMyTasks({
        listType: 'PENDING',
        page: 1,
        pageSize: 6,
      }),
    enabled: Boolean(userInfo?.id),
    retry: 0,
  });

  const sessionsQuery = useListMyOnlineSessions();

  const unreadCount = Number(inboxUnread?.total ?? 0);
  const todoCount = Number(myTodosQuery.data?.total ?? 0);
  const inboxItems = inboxRecentQuery.data?.items ?? [];
  const todoItems = myTodosQuery.data?.items ?? [];
  const sessionItems = sessionsQuery.data?.items ?? [];

  const resolveToneColor = (tone: LinkTone) => {
    if (!isDark) return LINK_TONE_STYLE[tone].color;
    if (tone === 'cyan') return '#22d3ee';
    if (tone === 'violet') return '#a78bfa';
    if (tone === 'emerald') return '#34d399';
    return LINK_TONE_STYLE.blue.color;
  };

  return (
    <ContentContainer heightMode="auto" scrollable padding="16px">
      {/* 欢迎横幅 */}
      <div
        className={
          'relative overflow-hidden rounded-xl border border-solid ' +
          'border-[color:var(--ant-color-border-secondary)] ' +
          'bg-[color:var(--ant-color-bg-container)] px-6 py-5 ' +
          'shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:shadow-none'
        }
      >
        <div
          className="pointer-events-none absolute -top-12 -left-12 h-36 w-36 rounded-full opacity-70"
          style={{
            background:
              'radial-gradient(circle, color-mix(in srgb, var(--app-color-primary, #006be6) 14%, transparent) 0%, transparent 70%)',
          }}
        />
        <div className="relative flex flex-wrap items-center justify-between gap-4">
          <div className="flex min-w-0 flex-[1_1_260px] items-center gap-4">
            <Avatar
              size={52}
              src={userInfo?.avatar || defaultAvatar || undefined}
              icon={<UserOutlined />}
            />
            <div className="min-w-0 flex-1">
              <Title level={4} style={{ margin: '0 0 4px' }}>
                {greetingText}
              </Title>
              <Text type="secondary">{todayText}</Text>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-5 shrink-0">
            <div
              role="button"
              tabIndex={0}
              onClick={() => navigate('/workflow/approval-center')}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  navigate('/workflow/approval-center');
                }
              }}
              className="cursor-pointer text-right transition-opacity hover:opacity-80"
            >
              <div className="text-xs text-[color:var(--ant-color-text-secondary)]">
                {t('workspace.myTodos.title')}
              </div>
              <div
                className="text-[22px] font-semibold leading-tight tabular-nums"
                style={{
                  color: todoCount > 0 ? 'var(--gowind-warning-text)' : 'var(--ant-color-text)',
                }}
              >
                {todoCount}
              </div>
            </div>

            <div className="h-8 w-px" style={{ background: 'var(--ant-color-border-secondary)' }} />

            <div
              role="button"
              tabIndex={0}
              onClick={() => navigate('/inbox')}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  navigate('/inbox');
                }
              }}
              className="cursor-pointer text-right transition-opacity hover:opacity-80"
            >
              <div className="text-xs text-[color:var(--ant-color-text-secondary)]">
                {t('workspace.myMessages.title')}
              </div>
              <div
                className="text-[22px] font-semibold leading-tight tabular-nums"
                style={{
                  color: unreadCount > 0 ? 'var(--gowind-primary-text)' : 'var(--ant-color-text)',
                }}
              >
                {unreadCount}
              </div>
            </div>

            <div className="h-8 w-px" style={{ background: 'var(--ant-color-border-secondary)' }} />

            <div
              role="button"
              tabIndex={0}
              onClick={() => navigate('/monitor/online-sessions')}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  navigate('/monitor/online-sessions');
                }
              }}
              className="cursor-pointer text-right transition-opacity hover:opacity-80"
            >
              <div className="text-xs text-[color:var(--ant-color-text-secondary)]">
                {t('workspace.mySessions.title')}
              </div>
              <div className="text-[22px] font-semibold leading-tight tabular-nums text-[color:var(--ant-color-text)]">
                {sessionItems.length}
              </div>
            </div>

            <Button
              type="default"
              icon={<BarChartOutlined />}
              onClick={() => navigate('/dashboard/analytics')}
            >
              {t('workspace.goAnalytics')}
            </Button>
          </div>
        </div>
      </div>

      {/* 快捷入口（语义色分组） */}
      <Card
        title={t('workspace.quickAccess.title')}
        style={{ marginTop: 16 }}
        styles={{ body: { padding: 16 } }}
      >
        <Row gutter={[12, 12]}>
          {QUICK_LINKS.map((link) => (
            <Col xs={12} sm={8} lg={6} key={link.path}>
              <div
                role="button"
                tabIndex={0}
                onClick={() => navigate(link.path)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    navigate(link.path);
                  }
                }}
                className={
                  'group flex cursor-pointer items-center gap-3 rounded-[10px] border border-solid ' +
                  'border-[color:var(--ant-color-border-secondary)] px-3.5 py-3 ' +
                  'transition-all duration-200 hover:border-[color:var(--ant-color-primary-border)]'
                }
                style={{
                  background:
                    'color-mix(in srgb, var(--app-color-primary, #006be6) 2.5%, var(--ant-color-bg-container))',
                }}
              >
                <span
                  className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-[17px]"
                  style={{
                    background: LINK_TONE_STYLE[link.tone].bg,
                    color: resolveToneColor(link.tone),
                  }}
                >
                  {link.icon}
                </span>
                <Text className="min-w-0 flex-1 truncate text-sm">
                  {tRoutes(link.labelKey)}
                </Text>
                <RightOutlined className="shrink-0 text-[11px] text-[color:var(--ant-color-text-tertiary)] transition-transform duration-200 group-hover:translate-x-0.5" />
              </div>
            </Col>
          ))}
        </Row>
      </Card>

      {/* 三栏等高工作区：我的待办 / 我的站内信 / 我的活跃会话 */}
      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        {/* 我的待办 */}
        <Col xs={24} lg={8} style={{ display: 'flex' }}>
          <Card
            className="w-full lg:min-h-[340px]"
            title={t('workspace.myTodos.title')}
            styles={{ body: { padding: '8px 16px 16px' } }}
            extra={
              <Button
                type="link"
                size="small"
                icon={<RightOutlined />}
                iconPlacement="end"
                onClick={() => navigate('/workflow/approval-center')}
              >
                {t('workspace.myTodos.viewAll')}
                {todoCount > 0 ? ` (${todoCount})` : ''}
              </Button>
            }
          >
            {myTodosQuery.isLoading ? (
              <Skeleton active paragraph={{ rows: 5 }} title={false} />
            ) : myTodosQuery.isError ? (
              <div className="flex h-[240px] items-center justify-center">
                <Empty description={myTodosQuery.error.message}>
                  <Button size="small" onClick={() => myTodosQuery.refetch()}>
                    {t('common:button.retry', { defaultValue: 'Retry' })}
                  </Button>
                </Empty>
              </div>
            ) : todoItems.length === 0 ? (
              <div className="flex h-[240px] items-center justify-center">
                <Empty
                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                  description={t('workspace.myTodos.empty')}
                />
              </div>
            ) : (
              <div>
                {todoItems.map((item, index) => (
                  <div
                    key={item.taskId || item.instanceId || index}
                    role="button"
                    tabIndex={0}
                    onClick={() => navigate('/workflow/approval-center')}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        navigate('/workflow/approval-center');
                      }
                    }}
                    className="flex cursor-pointer items-center justify-between gap-2 px-1 py-2.5 transition-colors hover:opacity-85"
                    style={{
                      borderBottom:
                        index < todoItems.length - 1
                          ? '1px solid var(--ant-color-split)'
                          : undefined,
                    }}
                  >
                    <div className="flex min-w-0 flex-1 items-center gap-2">
                      <Tag color="warning" className="!m-0 shrink-0">
                        {item.statusLabel || t('workspace.myTodos.pendingStatus')}
                      </Tag>
                      <span className="truncate font-mono text-xs text-[color:var(--ant-color-text)]">
                        {t('workspace.myTodos.instancePrefix')} #{item.instanceId || item.taskId || '-'}
                      </span>
                    </div>
                    <Text type="secondary" className="shrink-0 text-xs tabular-nums">
                      {formatCompactTime(item.createdAt as string | undefined)}
                    </Text>
                  </div>
                ))}
              </div>
            )}
          </Card>
        </Col>

        {/* 我的站内信 */}
        <Col xs={24} lg={8} style={{ display: 'flex' }}>
          <Card
            className="w-full lg:min-h-[340px]"
            title={t('workspace.myMessages.title')}
            styles={{ body: { padding: '8px 16px 16px' } }}
            extra={
              <Button
                type="link"
                size="small"
                icon={<RightOutlined />}
                iconPlacement="end"
                onClick={() => navigate('/inbox')}
              >
                {t('workspace.myMessages.viewAll')}
                {unreadCount > 0 ? ` (${unreadCount})` : ''}
              </Button>
            }
          >
            {inboxRecentQuery.isLoading ? (
              <Skeleton active paragraph={{ rows: 5 }} title={false} />
            ) : inboxRecentQuery.isError ? (
              <div className="flex h-[240px] items-center justify-center">
                <Empty description={inboxRecentQuery.error.message}>
                  <Button size="small" onClick={() => inboxRecentQuery.refetch()}>
                    {t('common:button.retry', { defaultValue: 'Retry' })}
                  </Button>
                </Empty>
              </div>
            ) : inboxItems.length === 0 ? (
              <div className="flex h-[240px] items-center justify-center">
                <Empty
                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                  description={t('workspace.myMessages.empty')}
                />
              </div>
            ) : (
              <div>
                {inboxItems.map((item, index) => {
                  const unread = item.status === 'RECEIVED';
                  return (
                    <div
                      key={item.id}
                      role="button"
                      tabIndex={0}
                      onClick={() => navigate('/inbox')}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter' || e.key === ' ') {
                          e.preventDefault();
                          navigate('/inbox');
                        }
                      }}
                      className="flex cursor-pointer items-center gap-2 px-1 py-2.5 transition-colors hover:opacity-85"
                      style={{
                        borderBottom:
                          index < inboxItems.length - 1
                            ? '1px solid var(--ant-color-split)'
                            : undefined,
                      }}
                    >
                      <span
                        className="h-1.5 w-1.5 shrink-0 rounded-full"
                        style={{
                          background: unread ? 'var(--ant-color-primary)' : 'transparent',
                        }}
                      />
                      <span
                        className="min-w-0 flex-1 truncate text-[13px] text-[color:var(--ant-color-text)]"
                        style={{ fontWeight: unread ? 600 : 400 }}
                      >
                        {item.title || '-'}
                      </span>
                      <Text type="secondary" className="shrink-0 text-xs tabular-nums">
                        {formatCompactTime(item.createdAt as string | undefined)}
                      </Text>
                    </div>
                  );
                })}
              </div>
            )}
          </Card>
        </Col>

        {/* 我的活跃会话 */}
        <Col xs={24} lg={8} style={{ display: 'flex' }}>
          <Card
            className="w-full lg:min-h-[340px]"
            title={t('workspace.mySessions.title')}
            styles={{ body: { padding: '8px 16px 16px' } }}
            extra={
              <Button
                type="link"
                size="small"
                icon={<RightOutlined />}
                iconPlacement="end"
                onClick={() => navigate('/monitor/online-sessions')}
              >
                {t('workspace.mySessions.manage')}
              </Button>
            }
          >
            {sessionsQuery.isLoading ? (
              <Skeleton active paragraph={{ rows: 5 }} title={false} />
            ) : sessionsQuery.isError ? (
              <div className="flex h-[240px] items-center justify-center">
                <Empty description={sessionsQuery.error.message}>
                  <Button size="small" onClick={() => sessionsQuery.refetch()}>
                    {t('common:button.retry', { defaultValue: 'Retry' })}
                  </Button>
                </Empty>
              </div>
            ) : sessionItems.length === 0 ? (
              <div className="flex h-[240px] items-center justify-center">
                <Empty
                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                  description={t('workspace.mySessions.empty')}
                />
              </div>
            ) : (
              <div>
                {sessionItems.map((item, index) => (
                  <div
                    key={item.jti}
                    className="flex items-center justify-between gap-2 px-1 py-2.5"
                    style={{
                      borderBottom:
                        index < sessionItems.length - 1
                          ? '1px solid var(--ant-color-split)'
                          : undefined,
                    }}
                  >
                    <div className="flex min-w-0 flex-1 items-center gap-2">
                      <Tag color={item.clientType === 'app' ? 'purple' : 'blue'} className="!m-0">
                        {item.clientType === 'app'
                          ? tSession('clientApp')
                          : tSession('clientAdmin')}
                      </Tag>
                      {item.current && (
                        <Tag color="green" className="!m-0">
                          {tSession('currentSession')}
                        </Tag>
                      )}
                      <span className="truncate font-mono text-xs text-[color:var(--ant-color-text)]">
                        {item.ipAddress || '-'}
                      </span>
                    </div>
                    <Text type="secondary" className="shrink-0 text-xs tabular-nums">
                      {formatCompactTime(item.loginAt as string | undefined)}
                    </Text>
                  </div>
                ))}
              </div>
            )}
          </Card>
        </Col>
      </Row>
    </ContentContainer>
  );
};

export default Workspace;
