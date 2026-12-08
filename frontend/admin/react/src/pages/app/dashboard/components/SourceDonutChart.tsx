import { Card, theme } from 'antd';
import ReactECharts from 'echarts-for-react';
import { useMemo } from 'react';
import type { ActionDistributionResponse } from '@/api/generated/admin/service/v1';
import { useI18n } from '@go-wind/admin-react';

interface SourceDonutChartProps {
  data?: ActionDistributionResponse;
}

/**
 * 操作类型分布环形图。
 * 后端返回 action 枚举名（CREATE/UPDATE/...），这里经 i18n 转成本地化文案展示，
 * 复用操作审计日志模块的 action.* 翻译。
 */
export const SourceDonutChart = ({ data }: SourceDonutChartProps) => {
  const { token } = theme.useToken();
  const { t } = useI18n('dashboard');
  const { t: tAuditLog } = useI18n('operation-audit-log');

  // 主色系扩展调色板：首色随当前主题主色 token 联动，其余保持暗浅双态友好的扩展序列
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

  // 操作类型枚举名 → 本地化文案，复用操作审计日志模块的 action.* 翻译。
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

  const option = useMemo(() => {
    const items = data?.items ?? [];
    return {
      tooltip: {
        trigger: 'item',
        formatter: '{b}: {c} ({d}%)',
        backgroundColor: token.colorBgElevated,
        borderColor: token.colorBorder,
        textStyle: { color: token.colorText },
      },
      // 悬停中心大字与全局画布文字一样不吃 CSS 层叠：不显式给色时 ECharts
      // 用默认 #333，暗色卡片上读不出来；跟图例同口径取 token。
      textStyle: {
        color: token.colorText,
      },
      legend: {
        orient: 'horizontal',
        bottom: 0,
        data: items.map((it) => actionLabel(it.label)),
        // 图例文字随主题取 token：原值 #94a3b8 是暗色档，浅色卡片上实测 2.56:1；
        // 画布文字不吃 CSS 层叠，只能在这里跟 LineChart 一样显式引用 token。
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
          name: t('charts.operationActionDistribution'),
          type: 'pie',
          radius: ['40%', '70%'],
          center: ['50%', '48%'],
          avoidLabelOverlap: false,
          itemStyle: {
            borderRadius: 10,
            borderColor: token.colorBgContainer,
            borderWidth: 2,
          },
          label: {
            show: false,
            position: 'center',
          },
          emphasis: {
            label: {
              show: true,
              fontSize: 20,
              fontWeight: 'bold',
              color: token.colorText,
            },
            scaleSize: 8,
          },
          labelLine: {
            show: false,
          },
          data: items.map((it, i) => ({
            value: it.count,
            name: actionLabel(it.label),
            itemStyle: { color: palette[i % palette.length] },
          })),
        },
      ],
    };
  }, [data, token, palette, t, tAuditLog]);

  return (
    <Card title={t('charts.operationActionDistribution')} style={{ height: '100%' }}>
      <ReactECharts option={option} style={{ height: 280 }} />
    </Card>
  );
};
