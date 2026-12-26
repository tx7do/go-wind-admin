<template>
  <EchartsUI ref="chartRef" height="100%" />
</template>

<script lang="ts" setup>
import type { LoginTrendResponse } from "@/api/generated/admin/service/v1";

import { EchartsUI, EchartsUIType, useEcharts } from "@/plugins/echarts";
import { $t, usePreferences } from "@go-wind/admin-element";
import { getChartPrimary, getChartSecondaryText, hexToRgba } from "@/utils/chart-palette";

const props = defineProps<{
  data?: LoginTrendResponse;
}>();

const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);
const { isDark } = usePreferences();

const chartOptions = computed(() => {
  const points = props.data?.points ?? [];
  const primary = getChartPrimary();
  const opColor = "#8B5CF6";
  const errColor = "#FF3860";
  const dates = points.map((p) => {
    const raw = p.date ?? "";
    return raw.length >= 10 ? raw.slice(5) : raw;
  });
  const loginSuccessName = $t("pages.dashboard.seriesLoginSuccess");
  const loginFailedName = $t("pages.dashboard.seriesLoginFailed");
  const operationName = $t("pages.dashboard.seriesOperation");

  return {
    grid: {
      bottom: 8,
      left: 8,
      right: 12,
      top: 36,
      outerBoundsMode: "same",
      outerBoundsContain: "axisLabel",
    },
    legend: {
      top: 0,
      right: 0,
      itemWidth: 10,
      itemHeight: 10,
      itemGap: 16,
      textStyle: {
        color: getChartSecondaryText(),
        fontSize: 12,
      },
      data: [operationName, loginSuccessName, loginFailedName],
    },
    series: [
      {
        name: operationName,
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 5,
        showSymbol: false,
        areaStyle: {
          color: {
            type: "linear",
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
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 5,
        showSymbol: false,
        areaStyle: {
          color: {
            type: "linear",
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
        type: "line",
        smooth: true,
        symbol: "circle",
        symbolSize: 5,
        showSymbol: false,
        lineStyle: { width: 2, type: "dashed", color: errColor },
        itemStyle: { color: errColor },
        data: points.map((p) => p.failedCount ?? 0),
      },
    ],
    tooltip: {
      trigger: "axis",
      backgroundColor: isDark.value ? "#1C2128" : "rgba(255,255,255,0.96)",
      borderColor: isDark.value ? "rgba(255,255,255,0.12)" : "#E5EAF2",
      borderRadius: 8,
      textStyle: {
        color: isDark.value ? "#F8FAFC" : "#1F2937",
        fontSize: 12,
      },
      axisPointer: {
        type: "line",
        lineStyle: {
          color: isDark.value ? "rgba(255,255,255,0.16)" : "#CBD5E1",
          type: "dashed",
        },
      },
    },
    xAxis: {
      type: "category",
      boundaryGap: false,
      data: dates,
      axisLine: {
        lineStyle: { color: isDark.value ? "rgba(255,255,255,0.08)" : "#E5EAF2" },
      },
      axisLabel: {
        color: getChartSecondaryText(),
        fontSize: 11,
      },
      axisTick: { show: false },
    },
    yAxis: {
      type: "value",
      min: 0,
      max: (v: { max: number }) => (v.max < 4 ? 4 : null),
      minInterval: 1,
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: {
        color: getChartSecondaryText(),
        fontSize: 11,
      },
      splitLine: {
        lineStyle: {
          color: isDark.value ? "rgba(255,255,255,0.06)" : "#EEF2F7",
          type: "dashed",
        },
      },
    },
  };
});

watch(
  () => chartOptions.value,
  (options) => {
    renderEcharts(options as any);
  },
  { immediate: true, deep: true }
);
</script>
