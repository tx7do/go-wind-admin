import ReactECharts from 'echarts-for-react';
import { theme } from 'antd';
import { useMemo } from 'react';
import type { LoginTrendResponse } from '@/api/generated/admin/service/v1';
import { useI18n } from '@go-wind/admin-react';

interface LineChartProps {
  data?: LoginTrendResponse;
  height?: number;
}

const colorToRgba = (color: string, alpha: number): string => {
  const match = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(color.trim());
  if (!match) return color;
  let hex = match[1]!;
  if (hex.length === 3) {
    hex = hex
      .split('')
      .map((c) => c + c)
      .join('');
  }
  const value = parseInt(hex, 16);
  const r = (value >> 16) & 255;
  const g = (value >> 8) & 255;
  const b = value & 255;
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
};

/**
 * 登录与操作活跃多系列趋势折线图（登录成功 / 登录失败 / 操作审计）。
 */
export const LineChart = ({ data, height = 300 }: LineChartProps) => {
  const { token } = theme.useToken();
  const { t } = useI18n('dashboard');

  const option = useMemo(() => {
    const points = data?.points ?? [];
    const dates = points.map((p) => {
      const raw = p.date ?? '';
      return raw.length >= 10 ? raw.slice(5) : raw;
    });
    const loginSuccessName = t('analytics.seriesLoginSuccess');
    const loginFailedName = t('analytics.seriesLoginFailed');
    const operationName = t('analytics.seriesOperation');
    const opColor = '#8B5CF6';

    return {
      tooltip: {
        trigger: 'axis',
        backgroundColor: token.colorBgElevated,
        borderColor: token.colorBorder,
        textStyle: { color: token.colorText },
        axisPointer: {
          type: 'line',
          lineStyle: { color: token.colorSplit, type: 'dashed' },
        },
      },
      legend: {
        top: 0,
        right: 0,
        itemWidth: 10,
        itemHeight: 10,
        itemGap: 16,
        textStyle: {
          color: token.colorTextSecondary,
          fontSize: 12,
        },
        data: [operationName, loginSuccessName, loginFailedName],
      },
      grid: {
        left: '2%',
        right: '2%',
        bottom: '2%',
        top: 38,
        outerBoundsMode: 'same',
        outerBoundsContain: 'axisLabel',
      },
      xAxis: {
        type: 'category',
        boundaryGap: false,
        data: dates,
        axisLine: { lineStyle: { color: token.colorSplit } },
        axisTick: { show: false },
        axisLabel: {
          color: token.colorTextSecondary,
          fontSize: 11,
        },
      },
      yAxis: {
        type: 'value',
        min: 0,
        max: (v: { max: number }) => (v.max < 4 ? 4 : null),
        minInterval: 1,
        axisLine: { show: false },
        axisTick: { show: false },
        axisLabel: {
          color: token.colorTextSecondary,
          fontSize: 11,
        },
        splitLine: {
          lineStyle: {
            color: token.colorSplit,
            type: 'dashed',
          },
        },
      },
      series: [
        {
          name: operationName,
          type: 'line',
          smooth: true,
          symbol: 'circle',
          symbolSize: 5,
          showSymbol: false,
          areaStyle: {
            color: {
              type: 'linear',
              x: 0,
              y: 0,
              x2: 0,
              y2: 1,
              colorStops: [
                { offset: 0, color: colorToRgba(opColor, 0.2) },
                { offset: 1, color: colorToRgba(opColor, 0) },
              ],
            },
          },
          lineStyle: { width: 2, color: opColor },
          itemStyle: { color: opColor, borderColor: token.colorBgContainer, borderWidth: 1.5 },
          data: points.map((p) => p.operationCount ?? 0),
        },
        {
          name: loginSuccessName,
          type: 'line',
          smooth: true,
          symbol: 'circle',
          symbolSize: 5,
          showSymbol: false,
          areaStyle: {
            color: {
              type: 'linear',
              x: 0,
              y: 0,
              x2: 0,
              y2: 1,
              colorStops: [
                { offset: 0, color: colorToRgba(token.colorPrimary, 0.22) },
                { offset: 1, color: colorToRgba(token.colorPrimary, 0) },
              ],
            },
          },
          lineStyle: { width: 2.5, color: token.colorPrimary },
          itemStyle: {
            color: token.colorPrimary,
            borderColor: token.colorBgContainer,
            borderWidth: 1.5,
          },
          data: points.map((p) => p.successCount ?? p.count ?? 0),
        },
        {
          name: loginFailedName,
          type: 'line',
          smooth: true,
          symbol: 'circle',
          symbolSize: 5,
          showSymbol: false,
          lineStyle: { width: 2, type: 'dashed', color: token.colorError },
          itemStyle: {
            color: token.colorError,
            borderColor: token.colorBgContainer,
            borderWidth: 1.5,
          },
          data: points.map((p) => p.failedCount ?? 0),
        },
      ],
    };
  }, [data, token, t]);

  return <ReactECharts option={option} notMerge style={{ height }} />;
};
