import { Card, theme } from 'antd';
import ReactECharts from 'echarts-for-react';
import { useMemo } from 'react';
import type { StatusDistributionResponse } from '@/api/generated/admin/service/v1';
import { useI18n } from '@go-wind/admin-react';

interface SourcePieChartProps {
  data?: StatusDistributionResponse;
}

/**
 * 登录成功/失败占比饼图。
 * 后端返回 status 枚举名（SUCCESS/FAILED/...），这里经 i18n 转成本地化文案展示。
 */
export const SourcePieChart = ({ data }: SourcePieChartProps) => {
  const { token } = theme.useToken();
  const { t } = useI18n('dashboard');
  const { t: tAuditLog } = useI18n('login-audit-log');

  // 状态语义色：走 antd 语义 token（docs/design-language.md §4），未知状态回退中性灰
  const statusColors: Record<string, string> = useMemo(
    () => ({
      SUCCESS: token.colorSuccess,
      FAILED: token.colorError,
      PARTIAL: token.colorWarning,
    }),
    [token.colorSuccess, token.colorError, token.colorWarning],
  );
  const fallbackColor = '#94A3B8';

  const option = useMemo(() => {
    const items = data?.items ?? [];

    // 状态枚举名 → 本地化文案，复用登录审计日志模块的 status.* 翻译。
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

    return {
      tooltip: {
        trigger: 'item',
        formatter: '{b}: {c} ({d}%)',
        backgroundColor: token.colorBgElevated,
        borderColor: token.colorBorder,
        textStyle: { color: token.colorText },
      },
      legend: {
        orient: 'horizontal',
        bottom: 0,
        data: items.map((it) => statusLabel(it.label)),
        // 图例文字随主题取 token：原值 #94a3b8 是暗色档，浅色卡片上实测 2.56:1
        textStyle: {
          color: token.colorTextSecondary,
          fontSize: 12,
        },
        itemWidth: 10,
        itemHeight: 10,
        itemGap: 16,
      },
      series: [
        {
          name: t('charts.loginStatusDistribution'),
          type: 'pie',
          radius: ['35%', '75%'],
          center: ['50%', '48%'],
          roseType: 'area',
          itemStyle: {
            borderRadius: 8,
            borderColor: token.colorBgContainer,
            borderWidth: 2,
          },
          label: {
            show: false,
          },
          labelLine: {
            show: false,
          },
          emphasis: {
            scaleSize: 8,
          },
          data: items.map((it) => ({
            value: it.count,
            name: statusLabel(it.label),
            itemStyle: { color: statusColors[it.label ?? ''] ?? fallbackColor },
          })),
        },
      ],
    };
  }, [data, token, statusColors, t, tAuditLog]);

  return (
    <Card title={t('charts.loginStatusDistribution')} style={{ height: '100%' }}>
      <ReactECharts option={option} style={{ height: 280 }} />
    </Card>
  );
};
