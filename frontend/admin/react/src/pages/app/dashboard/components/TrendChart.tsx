import { Button, Card, Empty, Skeleton } from 'antd';
import type { LoginTrendResponse } from '@/api/generated/admin/service/v1';
import { useI18n } from '@go-wind/admin-react';
import { LineChart } from './LineChart';

interface TrendChartProps {
  data?: LoginTrendResponse;
  loading?: boolean;
  error?: Error | null;
  onRetry?: () => void;
  extra?: React.ReactNode;
}

/**
 * 登录与操作活跃趋势卡片（含独立 loading / error / empty 态）。
 */
export const TrendChart = ({ data, loading, error, onRetry, extra }: TrendChartProps) => {
  const { t } = useI18n('dashboard');
  const points = data?.points ?? [];
  const hasAnyValue = points.some(
    (p) => (p.count ?? 0) > 0 || (p.operationCount ?? 0) > 0 || (p.failedCount ?? 0) > 0,
  );

  return (
    <Card
      title={t('charts.loginTrend')}
      extra={extra}
      style={{ height: '100%' }}
      styles={{ body: { padding: 16 } }}
    >
      {loading ? (
        <Skeleton active paragraph={{ rows: 7 }} />
      ) : error ? (
        <div className="flex h-[300px] items-center justify-center">
          <Empty description={error.message}>
            {onRetry && (
              <Button size="small" type="primary" onClick={onRetry}>
                {t('common:button.retry', { defaultValue: 'Retry' })}
              </Button>
            )}
          </Empty>
        </div>
      ) : !hasAnyValue ? (
        <div className="flex h-[300px] items-center justify-center">
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('analytics.noData')} />
        </div>
      ) : (
        <LineChart data={data} height={300} />
      )}
    </Card>
  );
};
