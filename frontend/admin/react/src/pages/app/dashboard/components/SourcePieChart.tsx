import { Button, Card, Empty, Skeleton, theme } from 'antd';
import ReactECharts from 'echarts-for-react';
import { useMemo } from 'react';
import type { StatusDistributionResponse } from '@/api/generated/admin/service/v1';
import { useI18n } from '@go-wind/admin-react';

interface SourcePieChartProps {
  data?: StatusDistributionResponse;
  loading?: boolean;
  error?: Error | null;
  onRetry?: () => void;
}

/**
 * 登录状态健康度环形图（替代容易产生面积误读的玫瑰图）。
 * 环中心直接展示成功率 %，下方列出各状态明细与占比。
 */
export const SourcePieChart = ({ data, loading, error, onRetry }: SourcePieChartProps) => {
  const { token } = theme.useToken();
  const { t } = useI18n('dashboard');
  const { t: tAuditLog } = useI18n('login-audit-log');

  const statusColors: Record<string, string> = useMemo(
    () => ({
      SUCCESS: token.colorSuccess,
      FAILED: token.colorError,
      PARTIAL: token.colorWarning,
    }),
    [token.colorSuccess, token.colorError, token.colorWarning],
  );
  const fallbackColor = '#94A3B8';

  const statusLabel = (label?: string): string => {
    switch (label) {
      case 'SUCCESS':
        return tAuditLog('status.SUCCESS');
      case 'FAILED':
        return tAuditLog('status.FAILED');
      case 'PARTIAL':
        return tAuditLog('status.PARTIAL');
      default:
        return label ?? '';
    }
  };

  const items = data?.items ?? [];
  const total = items.reduce((sum, it) => sum + (it.count ?? 0), 0);
  const successCount = items
    .filter((it) => it.label === 'SUCCESS')
    .reduce((sum, it) => sum + (it.count ?? 0), 0);
  const successRate = total > 0 ? ((successCount / total) * 100).toFixed(1) : '0.0';

  const option = useMemo(() => {
    return {
      tooltip: {
        trigger: 'item',
        formatter: '{b}: {c} ({d}%)',
        backgroundColor: token.colorBgElevated,
        borderColor: token.colorBorder,
        textStyle: { color: token.colorText },
      },
      title: {
        text: `${successRate}%`,
        subtext: t('analytics.loginSuccessRate'),
        left: 'center',
        top: '40%',
        itemGap: 4,
        textStyle: {
          color: token.colorText,
          fontSize: 28,
          fontWeight: 600,
          fontFamily: 'inherit',
        },
        subtextStyle: {
          color: token.colorTextSecondary,
          fontSize: 12,
          fontFamily: 'inherit',
        },
      },
      series: [
        {
          name: t('charts.loginStatusDistribution'),
          type: 'pie',
          radius: ['62%', '82%'],
          center: ['50%', '50%'],
          itemStyle: {
            borderRadius: 6,
            borderColor: token.colorBgContainer,
            borderWidth: 2,
          },
          label: { show: false },
          labelLine: { show: false },
          emphasis: { scaleSize: 5 },
          data: items.map((it) => ({
            value: it.count ?? 0,
            name: statusLabel(it.label),
            itemStyle: { color: statusColors[it.label ?? ''] ?? fallbackColor },
          })),
        },
      ],
    };
  }, [items, successRate, token, statusColors, t, tAuditLog]);

  return (
    <Card
      title={t('charts.loginStatusDistribution')}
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
      ) : total === 0 ? (
        <div className="flex h-[300px] items-center justify-center">
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('analytics.noData')} />
        </div>
      ) : (
        <div className="flex h-[300px] flex-col justify-between">
          <ReactECharts option={option} notMerge style={{ height: 210 }} />
          <div
            className="space-y-1.5 pt-2.5"
            style={{ borderTop: '1px solid var(--ant-color-split)' }}
          >
            {items.map((it) => {
              const count = it.count ?? 0;
              const pct = total > 0 ? ((count / total) * 100).toFixed(1) : '0.0';
              const color = statusColors[it.label ?? ''] ?? fallbackColor;
              return (
                <div
                  key={it.label}
                  className="flex items-center justify-between text-xs leading-5"
                >
                  <span className="inline-flex items-center gap-2 text-[color:var(--ant-color-text-secondary)]">
                    <span
                      className="inline-block h-2.5 w-2.5 rounded-full"
                      style={{ backgroundColor: color }}
                    />
                    {statusLabel(it.label)}
                  </span>
                  <span className="tabular-nums text-[color:var(--ant-color-text)]">
                    <span className="font-medium">{count.toLocaleString()}</span>
                    <span className="ml-2 text-[color:var(--ant-color-text-secondary)]">
                      {pct}%
                    </span>
                  </span>
                </div>
              );
            })}
          </div>
        </div>
      )}
    </Card>
  );
};
