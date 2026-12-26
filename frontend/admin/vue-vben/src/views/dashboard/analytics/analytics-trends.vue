<script lang="ts" setup>
import type { LoginTrendResponse } from '#/api/generated/admin/service/v1';

import { computed, ref, watch } from 'vue';

import { $t } from '@vben/locales';
import { usePreferences } from '@vben/preferences';
import {
  EchartsUI,
  type EchartsUIType,
  useEcharts,
} from '@vben/plugins/echarts';

import { getAccentColor } from './chart-theme';

const props = defineProps<{
  data?: LoginTrendResponse;
}>();

const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);
const { isDark } = usePreferences();

function hexToRgba(color: string, alpha: number): string {
  const match = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(color.trim());
  if (!match) return color;
  let hex = match[1]!;
  if (hex.length === 3) {
    hex = hex
      .split('')
      .map((c) => c + c)
      .join('');
  }
  const value = Number.parseInt(hex, 16);
  const r = (value >> 16) & 255;
  const g = (value >> 8) & 255;
  const b = value & 255;
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

const option = computed<any>(() => {
  const points = props.data?.points ?? [];
  const primary = getAccentColor(0);
  const opColor = '#8B5CF6';
  const errColor = '#FF3860';
  const dates = points.map((p) => {
    const raw = p.date ?? '';
    return raw.length >= 10 ? raw.slice(5) : raw;
  });
  const loginSuccessName = $t('page.analytics.seriesLoginSuccess');
  const loginFailedName = $t('page.analytics.seriesLoginFailed');
  const operationName = $t('page.analytics.seriesOperation');

  return {
    grid: {
      bottom: 8,
      left: 8,
      right: 12,
      top: 36,
      outerBoundsMode: 'same',
      outerBoundsContain: 'axisLabel',
    },
    legend: {
      top: 0,
      right: 0,
      itemWidth: 10,
      itemHeight: 10,
      itemGap: 16,
      textStyle: {
        color: isDark.value ? '#8B949E' : '#676E7C',
        fontSize: 12,
      },
      data: [operationName, loginSuccessName, loginFailedName],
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
              { offset: 0, color: hexToRgba(opColor, 0.2) },
              { offset: 1, color: hexToRgba(opColor, 0) },
            ],
          },
        },
        lineStyle: { width: 2, color: opColor },
        itemStyle: { color: opColor },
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
              { offset: 0, color: hexToRgba(primary, 0.22) },
              { offset: 1, color: hexToRgba(primary, 0) },
            ],
          },
        },
        lineStyle: { width: 2.5, color: primary },
        itemStyle: { color: primary },
        data: points.map((p) => p.successCount ?? p.count ?? 0),
      },
      {
        name: loginFailedName,
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 5,
        showSymbol: false,
        lineStyle: { width: 2, type: 'dashed', color: errColor },
        itemStyle: { color: errColor },
        data: points.map((p) => p.failedCount ?? 0),
      },
    ],
    tooltip: {
      trigger: 'axis',
      backgroundColor: isDark.value ? '#1C2128' : 'rgba(255,255,255,0.96)',
      borderColor: isDark.value ? 'rgba(255,255,255,0.12)' : '#E5EAF2',
      textStyle: {
        color: isDark.value ? '#F8FAFC' : '#1F2937',
        fontSize: 12,
      },
      axisPointer: {
        type: 'line',
        lineStyle: {
          color: isDark.value ? 'rgba(255,255,255,0.16)' : '#CBD5E1',
          type: 'dashed',
        },
      },
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: dates,
      axisLine: {
        lineStyle: { color: isDark.value ? 'rgba(255,255,255,0.08)' : '#E5EAF2' },
      },
      axisLabel: {
        color: isDark.value ? '#8B949E' : '#676E7C',
        fontSize: 11,
      },
      axisTick: { show: false },
    },
    yAxis: {
      type: 'value',
      min: 0,
      max: (v: { max: number }) => (v.max < 4 ? 4 : null),
      minInterval: 1,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: {
        color: isDark.value ? '#8B949E' : '#676E7C',
        fontSize: 11,
      },
      splitLine: {
        lineStyle: {
          color: isDark.value ? 'rgba(255,255,255,0.06)' : '#EEF2F7',
          type: 'dashed',
        },
      },
    },
  };
});

watch(
  option,
  (val) => {
    renderEcharts(val);
  },
  { immediate: true, deep: true },
);

watch(isDark, () => renderEcharts(option.value));
</script>

<template>
  <EchartsUI ref="chartRef" height="100%" />
</template>
