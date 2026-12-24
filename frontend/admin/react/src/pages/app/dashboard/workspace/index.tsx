import { useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  Avatar,
  Button,
  Card,
  Col,
  Empty,
  Listy,
  Row,
  Skeleton,
  Tag,
  Typography,
} from 'antd';
import {
  BookOutlined,
  ClockCircleOutlined,
  FileSearchOutlined,
  FolderOutlined,
  GlobalOutlined,
  MenuOutlined,
  RightOutlined,
  TeamOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { PaginationQuery } from '@go-wind/admin-react';
import { useI18n } from '@go-wind/admin-react';
import { useUserStore } from '@go-wind/admin-react';
import { usePreferencesStore } from '@go-wind/admin-react';
import { useListMyOnlineSessions } from '@/api/hooks/online-session';
import { fetchListUserInbox } from '@/api/hooks/internal-message';
import { formatDateTime } from '@go-wind/admin-react';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';

const { Text, Title } = Typography;

/**
 * 快捷入口：与 ele/vben 共用的叶子路由（三端路由对账过），label 复用
 * routes 命名空间的既有菜单文案，不新增同义 key。不做权限过滤——与
 * 「菜单可见但禁止访问」口径一致，无权限点击由路由闸渲染 403。
 */
const QUICK_LINKS = [
  { path: '/opm/users', labelKey: 'users', icon: <UserOutlined /> },
  { path: '/permission/roles', labelKey: 'roles', icon: <TeamOutlined /> },
  { path: '/permission/menus', labelKey: 'menus', icon: <MenuOutlined /> },
  { path: '/system/dict', labelKey: 'dict', icon: <BookOutlined /> },
  { path: '/system/tasks', labelKey: 'tasks', icon: <ClockCircleOutlined /> },
  { path: '/system/files', labelKey: 'files', icon: <FolderOutlined /> },
  { path: '/system/online-sessions', labelKey: 'online-sessions', icon: <GlobalOutlined /> },
  { path: '/log/login-audit-logs', labelKey: 'login-audit-log', icon: <FileSearchOutlined /> },
];

/** 按本地时段返回问候语 key（与 en/zh 各四条文案一一对应） */
const greetingKeyByHour = (hour: number) => {
  if (hour < 6) return 'workspace.greeting.night';
  if (hour < 12) return 'workspace.greeting.morning';
  if (hour < 18) return 'workspace.greeting.afternoon';
  return 'workspace.greeting.evening';
};

/**
 * 工作台：操作入口聚合页（概览组的第二页，与分析页的"数据洞察"分工）。
 * 数据全部来自既有接口，不新增后端资源。
 */
const Workspace = () => {
  const { t } = useI18n('dashboard');
  const { t: tRoutes } = useI18n('routes');
  const { t: tSession } = useI18n('online-session');
  const navigate = useNavigate();

  const userInfo = useUserStore((s) => s.userInfo);
  const locale = usePreferencesStore((s) => s.preferences.app.locale);
  const defaultAvatar = usePreferencesStore((s) => s.preferences.app.defaultAvatar);

  const greetingKey = useMemo(() => greetingKeyByHour(new Date().getHours()), []);
  const displayName = userInfo?.nickname || userInfo?.username || '';
  const greetingText = displayName
    ? t(`${greetingKey}With`, { name: displayName })
    : t(greetingKey);

  // 日期只在挂载/语言切换时格式化一次，避免跨午夜渲染抖动
  const todayText = useMemo(() => {
    const date = new Intl.DateTimeFormat(locale, {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      weekday: 'long',
    }).format(new Date());
    return t('workspace.today', { date });
  }, [locale, t]);

  // 站内信未读数与最近消息：queryKey 与顶栏通知弹层共用，缓存天然共享
  const { data: inboxUnread } = useQuery({
    queryKey: ['inboxPreview', userInfo?.id],
    queryFn: async () => {
      const query = new PaginationQuery({
        paging: { page: 1, pageSize: 1 },
        // recipient_user_id 必传：不传会查到同租户其他用户的收件记录（顶栏同款口径）
        formValues: { recipient_user_id: String(userInfo?.id), status: 'RECEIVED' },
      });
      return await fetchListUserInbox(query);
    },
    enabled: Boolean(userInfo?.id),
  });

  const inboxRecentQuery = useQuery({
    queryKey: ['inboxPreviewList', userInfo?.id],
    queryFn: async () => {
      const query = new PaginationQuery({
        // 7 行恰好填满等高后的卡片（与活跃会话卡等高，见下方 min-height 注释）
        paging: { page: 1, pageSize: 7 },
        formValues: { recipient_user_id: String(userInfo?.id) },
      });
      return await fetchListUserInbox(query);
    },
    enabled: Boolean(userInfo?.id),
  });

  const sessionsQuery = useListMyOnlineSessions();

  const unreadCount = Number(inboxUnread?.total ?? 0); // uint64 → string，转回 number 供比较/展示
  const inboxItems = inboxRecentQuery.data?.items ?? [];
  const sessionItems = sessionsQuery.data?.items ?? [];

  return (
    <ContentContainer heightMode="auto" scrollable padding="16px">
      {/* 欢迎横幅：左侧问候 + 右侧紧凑待办/状态摘要 */}
      <Card
        styles={{
          body: {
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            flexWrap: 'wrap',
            gap: 16,
            padding: '20px 24px',
          },
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 16, minWidth: 0, flex: '1 1 260px' }}>
          <Avatar
            size={52}
            src={userInfo?.avatar || defaultAvatar || undefined}
            icon={<UserOutlined />}
          />
          <div style={{ flex: 1, minWidth: 0 }}>
            <Title level={4} style={{ margin: '0 0 4px' }}>
              {greetingText}
            </Title>
            <Text type="secondary">{todayText}</Text>
          </div>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 24, flexShrink: 0 }}>
          <div
            role="button"
            tabIndex={0}
            onClick={() => navigate('/internal-message/inbox')}
            onKeyDown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                navigate('/internal-message/inbox');
              }
            }}
            style={{ cursor: 'pointer', textAlign: 'right' }}
          >
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-secondary)' }}>
              {t('workspace.myMessages.title')}
            </div>
            <div
              style={{
                fontSize: 22,
                fontWeight: 600,
                lineHeight: 1.3,
                fontVariantNumeric: 'tabular-nums',
                color: unreadCount > 0 ? 'var(--gowind-primary-text)' : 'var(--ant-color-text)',
              }}
            >
              {unreadCount}
            </div>
          </div>
          <div
            style={{
              width: 1,
              height: 32,
              background: 'var(--ant-color-border-secondary)',
            }}
          />
          <div
            role="button"
            tabIndex={0}
            onClick={() => navigate('/system/online-sessions')}
            onKeyDown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                navigate('/system/online-sessions');
              }
            }}
            style={{ cursor: 'pointer', textAlign: 'right' }}
          >
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-secondary)' }}>
              {t('workspace.mySessions.title')}
            </div>
            <div
              style={{
                fontSize: 22,
                fontWeight: 600,
                lineHeight: 1.3,
                fontVariantNumeric: 'tabular-nums',
                color: 'var(--ant-color-text)',
              }}
            >
              {sessionItems.length}
            </div>
          </div>
        </div>
      </Card>

      {/* 快捷入口 */}
      <Card title={t('workspace.quickAccess.title')} style={{ marginTop: 16 }}>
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
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 12,
                  padding: '12px 14px',
                  borderRadius: 10,
                  cursor: 'pointer',
                  background:
                    'color-mix(in srgb, var(--app-color-primary, #006be6) 3.5%, var(--ant-color-bg-container))',
                  border: '1px solid var(--ant-color-border-secondary)',
                  transition: 'background-color 0.2s ease, border-color 0.2s ease',
                }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.background =
                    'color-mix(in srgb, var(--app-color-primary, #006be6) 8%, var(--ant-color-bg-container))';
                  e.currentTarget.style.borderColor =
                    'color-mix(in srgb, var(--app-color-primary, #006be6) 30%, var(--ant-color-border-secondary))';
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.background =
                    'color-mix(in srgb, var(--app-color-primary, #006be6) 3.5%, var(--ant-color-bg-container))';
                  e.currentTarget.style.borderColor = 'var(--ant-color-border-secondary)';
                }}
              >
                <span
                  style={{
                    width: 36,
                    height: 36,
                    borderRadius: 8,
                    fontSize: 18,
                    color: 'var(--gowind-primary-text)',
                    background: 'var(--ant-color-primary-bg)',
                    display: 'inline-flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    flexShrink: 0,
                  }}
                >
                  {link.icon}
                </span>
                <Text
                  style={{
                    fontSize: 14,
                    flex: 1,
                    minWidth: 0,
                    overflow: 'hidden',
                    textOverflow: 'ellipsis',
                    whiteSpace: 'nowrap',
                  }}
                >
                  {tRoutes(link.labelKey)}
                </Text>
                <RightOutlined
                  style={{ fontSize: 11, color: 'var(--ant-color-text-tertiary)', flexShrink: 0 }}
                />
              </div>
            </Col>
          ))}
        </Row>
      </Card>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        {/* 我的站内信 / 我的活跃会话：两列等高——Col 转 flex 让 Card 纵向撑满（Row
            默认 align-items:stretch，两 Col 高度本就相同，Card 不撑满才显参差）；
            lg 起给共同 min-height 整体拉高（站内信 7 行正好填满），窄屏单列不设免留白 */}
        {/* display 用内联样式：tailwind 的 .flex 会被 antd react 后注入的 cssinjs
            列规则压回 block，等高就失效了（实测 3px 参差） */}
        <Col xs={24} lg={12} style={{ display: 'flex' }}>
          <Card
            className="w-full lg:min-h-[360px]"
            title={t('workspace.myMessages.title')}
            extra={
              <Button
                type="link"
                size="small"
                icon={<RightOutlined />}
                iconPlacement="end"
                onClick={() => navigate('/internal-message/inbox')}
              >
                {t('workspace.myMessages.viewAll')}
                {unreadCount > 0 ? ` (${unreadCount})` : ''}
              </Button>
            }
          >
            {inboxRecentQuery.isLoading ? (
              <Skeleton active paragraph={{ rows: 5 }} title={false} />
            ) : inboxRecentQuery.isError ? (
              <Empty description={inboxRecentQuery.error.message}>
                <Button onClick={() => inboxRecentQuery.refetch()}>
                  {t('common:button.retry', { defaultValue: 'Retry' })}
                </Button>
              </Empty>
            ) : inboxItems.length === 0 ? (
              <Empty description={t('workspace.myMessages.empty')} />
            ) : (
              <Listy
                items={inboxItems}
                rowKey="id"
                /* Listy 的 item 默认样式带 hover 背景与"含最后一行"的分隔线，
                   与原 List 的观感不同：hover 用透明背景压掉，分隔线改为在
                   itemRender 里按 index 自绘（末行无线），padding 一并搬到行容器 */
                styles={{ item: { padding: 0, background: 'transparent' } }}
                itemRender={(item, index) => {
                  const unread = item.status === 'RECEIVED';
                  return (
                    <div
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: 8,
                        width: '100%',
                        padding: '8px 4px',
                        cursor: 'pointer',
                        borderBottom:
                          index < inboxItems.length - 1
                            ? '1px solid var(--ant-color-split)'
                            : undefined,
                      }}
                      onClick={() => navigate('/internal-message/inbox')}
                    >
                      <span
                        style={{
                          width: 6,
                          height: 6,
                          borderRadius: '50%',
                          flexShrink: 0,
                          background: unread
                            ? 'var(--ant-color-primary)'
                            : 'transparent',
                        }}
                      />
                      <span
                        style={{
                          flex: 1,
                          minWidth: 0,
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap',
                          fontWeight: unread ? 600 : 400,
                          fontSize: 13,
                        }}
                      >
                        {item.title || '-'}
                      </span>
                      <Text type="secondary" style={{ fontSize: 12, flexShrink: 0 }}>
                        {formatDateTime(item.createdAt as any)}
                      </Text>
                    </div>
                  );
                }}
              />
            )}
          </Card>
        </Col>

        {/* 我的活跃会话 */}
        <Col xs={24} lg={12} style={{ display: 'flex' }}>
          <Card
            className="w-full lg:min-h-[360px]"
            title={t('workspace.mySessions.title')}
            extra={
              <Button
                type="link"
                size="small"
                icon={<RightOutlined />}
                iconPlacement="end"
                onClick={() => navigate('/system/online-sessions')}
              >
                {t('workspace.mySessions.manage')}
              </Button>
            }
          >
            {sessionsQuery.isLoading ? (
              <Skeleton active paragraph={{ rows: 5 }} title={false} />
            ) : sessionsQuery.isError ? (
              <Empty description={sessionsQuery.error.message}>
                <Button onClick={() => sessionsQuery.refetch()}>
                  {t('common:button.retry', { defaultValue: 'Retry' })}
                </Button>
              </Empty>
            ) : sessionItems.length === 0 ? (
              <Empty description={t('workspace.mySessions.empty')} />
            ) : (
              <Listy
                items={sessionItems}
                rowKey="jti"
                /* 与上方站内信列表同理：压掉 Listy 默认 hover/末行分隔线，
                   分隔线按 index 自绘 */
                styles={{ item: { padding: 0, background: 'transparent' } }}
                itemRender={(item, index) => (
                  <div
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: 8,
                      width: '100%',
                      padding: '8px 4px',
                      borderBottom:
                        index < sessionItems.length - 1
                          ? '1px solid var(--ant-color-split)'
                          : undefined,
                    }}
                  >
                    <div
                      style={{
                        flex: 1,
                        minWidth: 0,
                        display: 'flex',
                        alignItems: 'center',
                        gap: 8,
                      }}
                    >
                      <Tag color={item.clientType === 'app' ? 'purple' : 'blue'}>
                        {item.clientType === 'app'
                          ? tSession('clientApp')
                          : tSession('clientAdmin')}
                      </Tag>
                      {item.current && (
                        <Tag color="green">{tSession('currentSession')}</Tag>
                      )}
                      <Text style={{ fontSize: 13 }}>{item.ipAddress || '-'}</Text>
                    </div>
                    <Text type="secondary" style={{ fontSize: 12, flexShrink: 0 }}>
                      {formatDateTime(item.loginAt as any)}
                    </Text>
                  </div>
                )}
              />
            )}
          </Card>
        </Col>
      </Row>
    </ContentContainer>
  );
};

export default Workspace;
