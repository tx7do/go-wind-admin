import {
  useDashboardOverview,
  useLoginStatusDistribution,
  useLoginTrend,
  useOperationActionDistribution,
} from '@/api/hooks/dashboard';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { Button, Card, Col, Empty, Row, Skeleton } from 'antd';
import {
  UserOutlined,
  TeamOutlined,
  LoginOutlined,
  AuditOutlined,
} from '@ant-design/icons';
import { useI18n } from '@go-wind/admin-react';
import { AiInsightsCard, SourceDonutChart, SourcePieChart, StatsCard, TrendChart } from '../components';

const Analytics = () => {
  const { t } = useI18n('dashboard');

  // 概览卡：数值来自后端 GetOverview。首屏加载走骨架屏占位（docs/design-language.md §2.7 / §4）。
  const overviewQuery = useDashboardOverview();
  const trendQuery = useLoginTrend(7);
  const actionDistQuery = useOperationActionDistribution();
  const statusDistQuery = useLoginStatusDistribution();

  if (overviewQuery.isLoading) {
    return (
      <ContentContainer heightMode="auto" scrollable padding="16px">
        <Row gutter={[16, 16]}>
          {[0, 1, 2, 3].map((i) => (
            <Col xs={24} sm={12} lg={6} key={i}>
              <Card styles={{ body: { padding: 20 } }}>
                <Skeleton active title={{ width: '45%' }} paragraph={{ rows: 1, width: ['60%'] }} />
              </Card>
            </Col>
          ))}
        </Row>
        <Card style={{ marginTop: 16 }} styles={{ body: { padding: 20 } }}>
          <Skeleton active title={{ width: '30%' }} paragraph={{ rows: 2 }} />
        </Card>
        <Card style={{ marginTop: 16 }} styles={{ body: { padding: 20 } }}>
          <Skeleton active title={{ width: '25%' }} paragraph={{ rows: 6 }} />
        </Card>
      </ContentContainer>
    );
  }

  if (overviewQuery.isError) {
    return (
      <ContentContainer heightMode="auto" scrollable padding="16px">
        <Card styles={{ body: { padding: '48px 24px', textAlign: 'center' } }}>
          <Empty description={overviewQuery.error?.message || t('common:requestFailed', { defaultValue: 'Failed to load data' })}>
            <Button type="primary" onClick={() => overviewQuery.refetch()}>
              {t('common:button.retry', { defaultValue: 'Retry' })}
            </Button>
          </Empty>
        </Card>
      </ContentContainer>
    );
  }

  const d = overviewQuery.data;
  // 每张卡片一个语义色（蓝/青/紫/绿），图标色与色块同系
  const iconPool = [
    <UserOutlined style={{ fontSize: 22, color: 'currentColor' }} />,
    <TeamOutlined style={{ fontSize: 22, color: 'currentColor' }} />,
    <LoginOutlined style={{ fontSize: 22, color: 'currentColor' }} />,
    <AuditOutlined style={{ fontSize: 22, color: 'currentColor' }} />,
  ];
  const tones = ['blue', 'cyan', 'violet', 'emerald'] as const;
  const values = [
    d?.userCount ?? 0,
    d?.roleCount ?? 0,
    d?.todayLoginCount ?? 0,
    d?.todayOperationCount ?? 0,
  ];
  const titleKeys = [
    'stats.userCount',
    'stats.roleCount',
    'stats.todayLoginCount',
    'stats.todayOperationCount',
  ];

  return (
    <ContentContainer heightMode="auto" scrollable padding="16px">
      {/* 统计卡片 */}
      <Row gutter={[16, 16]}>
        {values.map((v, i) => (
          <Col xs={24} sm={12} lg={6} key={i}>
            <StatsCard title={t(titleKeys[i]!)} value={v} icon={iconPool[i]} tone={tones[i]}>
            </StatsCard>
          </Col>
        ))}
      </Row>

      {/* AI 解读（按需生成，平台用户专属） */}
      <div style={{ marginTop: 16 }}>
        <AiInsightsCard />
      </div>

      {/* 登录趋势图 */}
      <TrendChart data={trendQuery.data} />

      {/* 第三行：操作类型分布 + 登录状态分布 */}
      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col xs={24} lg={12}>
          <SourceDonutChart data={actionDistQuery.data} />
        </Col>
        <Col xs={24} lg={12}>
          <SourcePieChart data={statusDistQuery.data} />
        </Col>
      </Row>
    </ContentContainer>
  );
};

export default Analytics;
