import { useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Button, Card, Col, Empty, Row, Segmented, Skeleton } from 'antd';
import {
  AuditOutlined,
  CloudServerOutlined,
  LoginOutlined,
  ReloadOutlined,
  ScheduleOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { useI18n, useUserStore } from '@go-wind/admin-react';
import {
  useDashboardOverview,
  useDashboardRankings,
  useLoginStatusDistribution,
  useLoginTrend,
  useOperationActionDistribution,
} from '@/api/hooks/dashboard';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import {
  AiInsightsCard,
  RankingCard,
  SourceDonutChart,
  SourcePieChart,
  StatsCard,
  TrendChart,
  type StatsCardDelta,
} from '../components';

type RangeDays = 7 | 14 | 30;

/** 计算今日 vs 昨日环比（昨日为 0 时直接显示绝对增量，避免误导的 ∞%） */
function buildDelta(today: number, yesterday: number, label: string): StatsCardDelta {
  const diff = today - yesterday;
  if (diff === 0) {
    return { text: '0%', direction: 'flat', label };
  }
  if (yesterday === 0) {
    return { text: `+${diff}`, direction: 'up', label };
  }
  const pct = ((diff / yesterday) * 100).toFixed(1);
  return {
    text: `${diff > 0 ? '+' : ''}${pct}%`,
    direction: diff > 0 ? 'up' : 'down',
    label,
  };
}

const Analytics = () => {
  const { t, i18n } = useI18n('dashboard');
  const navigate = useNavigate();
  const userInfo = useUserStore((s) => s.userInfo);
  const isPlatformUser = Number((userInfo as any)?.tenantId ?? 0) === 0;

  const [days, setDays] = useState<RangeDays>(7);

  // 所有查询独立管理 loading / error / empty，互不阻塞
  const overviewQuery = useDashboardOverview();
  const trendQuery = useLoginTrend(days);
  const actionDistQuery = useOperationActionDistribution(days);
  const statusDistQuery = useLoginStatusDistribution(days);
  const rankingsQuery = useDashboardRankings(days, 5);

  const isRefreshing =
    overviewQuery.isFetching ||
    trendQuery.isFetching ||
    actionDistQuery.isFetching ||
    statusDistQuery.isFetching ||
    rankingsQuery.isFetching;

  const lastUpdatedText = useMemo(() => {
    const ts = Math.max(
      overviewQuery.dataUpdatedAt,
      trendQuery.dataUpdatedAt,
      actionDistQuery.dataUpdatedAt,
      statusDistQuery.dataUpdatedAt,
      rankingsQuery.dataUpdatedAt,
    );
    if (!ts) return '';
    return new Date(ts).toLocaleTimeString(i18n.language, {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  }, [
    overviewQuery.dataUpdatedAt,
    trendQuery.dataUpdatedAt,
    actionDistQuery.dataUpdatedAt,
    statusDistQuery.dataUpdatedAt,
    rankingsQuery.dataUpdatedAt,
    i18n.language,
  ]);

  const handleRefreshAll = () => {
    overviewQuery.refetch();
    trendQuery.refetch();
    actionDistQuery.refetch();
    statusDistQuery.refetch();
    rankingsQuery.refetch();
  };

  const d = overviewQuery.data;
  const todayLogins = d?.todayLoginCount ?? 0;
  const todayLoginFailed = d?.todayLoginFailedCount ?? 0;
  const todayLoginSuccessRate =
    todayLogins > 0
      ? `${(((todayLogins - todayLoginFailed) / todayLogins) * 100).toFixed(1)}%`
      : '—';
  const todayOps = d?.todayOperationCount ?? 0;
  const todayOpsFailed = d?.todayOperationFailedCount ?? 0;
  const vsYesterday = t('analytics.vsYesterday');

  return (
    <ContentContainer heightMode="auto" scrollable padding="16px">
      {/* 轻量页头工具条：标题 + 全局时间窗口 + 更新时间 + 刷新 */}
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="m-0 text-lg font-semibold leading-tight text-[color:var(--ant-color-text)]">
            {t('analytics.title')}
          </h1>
          <p className="m-0 mt-0.5 text-xs text-[color:var(--ant-color-text-secondary)]">
            {t('analytics.subtitle')}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          {lastUpdatedText && (
            <span className="text-xs text-[color:var(--ant-color-text-secondary)] tabular-nums">
              {t('analytics.updatedAt', { time: lastUpdatedText })}
            </span>
          )}
          <Segmented
            value={days}
            onChange={(val) => setDays(val as RangeDays)}
            options={[
              { label: t('analytics.range7d'), value: 7 },
              { label: t('analytics.range14d'), value: 14 },
              { label: t('analytics.range30d'), value: 30 },
            ]}
          />
          <Button
            icon={<ReloadOutlined spin={isRefreshing} />}
            onClick={handleRefreshAll}
            loading={isRefreshing}
          >
            {t('analytics.refresh')}
          </Button>
        </div>
      </div>

      {/* 第一行：核心 KPI 指标卡（支持点击直达对应列表） */}
      {overviewQuery.isLoading ? (
        <Row gutter={[16, 16]}>
          {[0, 1, 2, 3].map((i) => (
            <Col xs={24} sm={12} lg={6} key={i}>
              <Card styles={{ body: { padding: 20 } }}>
                <Skeleton active title={{ width: '45%' }} paragraph={{ rows: 2, width: ['60%', '75%'] }} />
              </Card>
            </Col>
          ))}
        </Row>
      ) : overviewQuery.isError ? (
        <Card styles={{ body: { padding: '24px 16px', textAlign: 'center' } }}>
          <Empty description={overviewQuery.error?.message}>
            <Button type="primary" size="small" onClick={() => overviewQuery.refetch()}>
              {t('common:button.retry', { defaultValue: 'Retry' })}
            </Button>
          </Empty>
        </Card>
      ) : (
        <Row gutter={[16, 16]}>
          <Col xs={24} sm={12} lg={6}>
            <StatsCard
              title={t('stats.userCount')}
              value={d?.userCount ?? 0}
              tone="blue"
              icon={<UserOutlined style={{ fontSize: 22, color: 'currentColor' }} />}
              subtitle={t('analytics.newUsers7d', { count: d?.recentNewUserCount ?? 0 })}
              onClick={() => navigate('/opm/users')}
            />
          </Col>

          <Col xs={24} sm={12} lg={6}>
            <StatsCard
              title={t('stats.todayLoginCount')}
              value={todayLogins}
              tone="cyan"
              icon={<LoginOutlined style={{ fontSize: 22, color: 'currentColor' }} />}
              delta={buildDelta(todayLogins, d?.yesterdayLoginCount ?? 0, vsYesterday)}
              subtitle={t('analytics.successRate', { rate: todayLoginSuccessRate })}
              onClick={() => navigate('/log/login-audit-logs')}
            />
          </Col>

          <Col xs={24} sm={12} lg={6}>
            <StatsCard
              title={t('stats.todayOperationCount')}
              value={todayOps}
              tone="violet"
              icon={<AuditOutlined style={{ fontSize: 22, color: 'currentColor' }} />}
              delta={buildDelta(todayOps, d?.yesterdayOperationCount ?? 0, vsYesterday)}
              subtitle={t('analytics.failedCount', { count: todayOpsFailed })}
              onClick={() => navigate('/log/operation-audit-logs')}
            />
          </Col>

          <Col xs={24} sm={12} lg={6}>
            {isPlatformUser ? (
              <StatsCard
                title={t('stats.tenantCount')}
                value={d?.tenantCount ?? 0}
                tone="emerald"
                icon={<CloudServerOutlined style={{ fontSize: 22, color: 'currentColor' }} />}
                subtitle={t('analytics.tasksEnabled', {
                  enabled: d?.enabledTaskCount ?? 0,
                  total: d?.totalTaskCount ?? 0,
                })}
                onClick={() => navigate('/tenant/members')}
              />
            ) : (
              <StatsCard
                title={t('stats.enabledTasks')}
                value={d?.enabledTaskCount ?? 0}
                tone="emerald"
                icon={<ScheduleOutlined style={{ fontSize: 22, color: 'currentColor' }} />}
                subtitle={t('analytics.tasksEnabled', {
                  enabled: d?.enabledTaskCount ?? 0,
                  total: d?.totalTaskCount ?? 0,
                })}
                onClick={() => navigate('/system/tasks')}
              />
            )}
          </Col>
        </Row>
      )}

      {/* 第二行：双系列活跃趋势（16 列） + 登录状态健康度环形图（8 列） */}
      <Row gutter={[16, 16]} className="mt-4">
        <Col xs={24} lg={16}>
          <TrendChart
            data={trendQuery.data}
            loading={trendQuery.isLoading}
            error={trendQuery.isError ? trendQuery.error : null}
            onRetry={() => trendQuery.refetch()}
          />
        </Col>
        <Col xs={24} lg={8}>
          <SourcePieChart
            data={statusDistQuery.data}
            loading={statusDistQuery.isLoading}
            error={statusDistQuery.isError ? statusDistQuery.error : null}
            onRetry={() => statusDistQuery.refetch()}
          />
        </Col>
      </Row>

      {/* 第三行：操作类型分布 + 高频活跃用户 Top 5 + 异常登录失败 IP Top 5 */}
      <Row gutter={[16, 16]} className="mt-4">
        <Col xs={24} lg={8}>
          <SourceDonutChart
            data={actionDistQuery.data}
            loading={actionDistQuery.isLoading}
            error={actionDistQuery.isError ? actionDistQuery.error : null}
            onRetry={() => actionDistQuery.refetch()}
          />
        </Col>
        <Col xs={24} lg={8}>
          <RankingCard
            title={t('analytics.topActiveUsers')}
            items={rankingsQuery.data?.activeUsers}
            loading={rankingsQuery.isLoading}
            error={rankingsQuery.isError ? rankingsQuery.error : null}
            onRetry={() => rankingsQuery.refetch()}
            tone="primary"
            showFailedBadge
          />
        </Col>
        <Col xs={24} lg={8}>
          <RankingCard
            title={t('analytics.topFailedIps')}
            items={rankingsQuery.data?.failedLoginIps}
            loading={rankingsQuery.isLoading}
            error={rankingsQuery.isError ? rankingsQuery.error : null}
            onRetry={() => rankingsQuery.refetch()}
            tone="danger"
            monoLabel
          />
        </Col>
      </Row>

      {/* 第四行：AI 安全与异常洞察（平台管理员专属，置底不抢首屏重心） */}
      {isPlatformUser && (
        <div className="mt-4">
          <AiInsightsCard />
        </div>
      )}
    </ContentContainer>
  );
};

export default Analytics;
