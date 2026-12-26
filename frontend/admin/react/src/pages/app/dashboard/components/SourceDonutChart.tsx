import { Button, Card, Empty, Skeleton, theme } from 'antd';
import ReactECharts from 'echarts-for-react';
import { useMemo } from 'react';
import type { ActionDistributionResponse } from '@/api/generated/admin/service/v1';
import { useI18n } from '@go-wind/admin-react';

interface SourceDonutChartProps {
  data?: ActionDistributionResponse;
  loading?: boolean;
  error?: Error | null;
  onRetry?: () => void;
}

/**
 * 操作类型分布环形图（静止态环中心显示总操作数，悬停切换具体类型）。
 */
export const SourceDonutChart = ({ data, loading, error, onRetry }: SourceDonutChartProps) => {
  const { token } = theme.useToken();
  const { t } = useI18n('dashboard');
  const { t: tAuditLog } = useI18n('operation-audit-log');

  const palette = useMemo(
    () => [
      token.colorPrimary,
      '#22D3EE',
      '#818CF8',
      token.colorSuccess,
      '#A78BFA',
      token.colorWarning,
      '#F472B6',
      '#2DD4BF',
      '#94A3B8',
    ],
    [token.colorPrimary, token.colorSuccess, token.colorWarning],
  );

  const actionLabel = (label?: string): string => {
    switch (label) {
      case 'CREATE':
        return tAuditLog('action.CREATE');
      case 'UPDATE':
        return tAuditLog('action.UPDATE');
      case 'DELETE':
        return tAuditLog('action.DELETE');
      case 'READ':
        return tAuditLog('action.READ');
      case 'ASSIGN':
        return tAuditLog('action.ASSIGN');
      case 'UNASSIGN':
        return tAuditLog('action.UNASSIGN');
      case 'EXPORT':
        return tAuditLog('action.EXPORT');
      case 'IMPORT':
        return tAuditLog('action.IMPORT');
      case 'OTHER':
        return tAuditLog('action.OTHER');
      default:
        return label ?? '';
    }
  };

  const items = data?.items ?? [];
  const total = items.reduce((sum, it) => sum + (it.count ?? 0), 0);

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
        text: total.toLocaleString(),
        subtext: t('analytics.totalOperations'),
        left: 'center',
        top: '35%',
        itemGap: 4,
        textStyle: {
          color: token.colorText,
          fontSize: 22,
          fontWeight: 600,
          fontFamily: 'inherit',
        },
        subtextStyle: {
          color: token.colorTextSecondary,
          fontSize: 12,
          fontFamily: 'inherit',
        },
      },
      legend: {
        orient: 'horizontal',
        bottom: 0,
        type: 'scroll',
        data: items.map((it) => actionLabel(it.label)),
        textStyle: {
          color: token.colorTextSecondary,
          fontSize: 12,
        },
        pageTextStyle: { color: token.colorTextSecondary },
        itemWidth: 10,
        itemHeight: 10,
        itemGap: 12,
      },
      series: [
        {
          name: t('charts.operationActionDistribution'),
          type: 'pie',
          radius: ['54%', '76%'],
          center: ['50%', '44%'],
          itemStyle: {
            borderRadius: 6,
            borderColor: token.colorBgContainer,
            borderWidth: 2,
          },
          label: { show: false },
          labelLine: { show: false },
          emphasis: { scaleSize: 5 },
          data: items.map((it, i) => ({
            value: it.count ?? 0,
            name: actionLabel(it.label),
            itemStyle: { color: palette[i % palette.length] },
          })),
        },
      ],
    };
  }, [items, total, token, palette, t, tAuditLog]);

  return (
    <Card
      title={t('charts.operationActionDistribution')}
      style={{ height: '100%' }}
      styles={{ body: { padding: 16 } }}
    >
      {loading ? (
        <Skeleton active paragraph={{ rows: 6 }} />
      ) : error ? (
        <div className="flex h-[268px] items-center justify-center">
          <Empty description={error.message}>
            {onRetry && (
              <Button size="small" type="primary" onClick={onRetry}>
                {t('common:button.retry', { defaultValue: 'Retry' })}
              </Button>
            )}
          </Empty>
        </div>
      ) : total === 0 ? (
        <div className="flex h-[268px] items-center justify-center">
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('analytics.noData')} />
        </div>
      ) : (
        <ReactECharts option={option} notMerge style={{ height: 268 }} />
      )}
    </Card>
  );
};
