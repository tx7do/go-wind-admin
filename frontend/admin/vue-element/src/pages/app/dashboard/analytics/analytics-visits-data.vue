<template>
  <EchartsUI ref="chartRef" height="100%" />
</template>

<script lang="ts" setup>
import type { ActionDistributionResponse } from "@/api/generated/admin/service/v1";

import { EchartsUI, EchartsUIType, useEcharts } from "@/plugins/echarts";
import { $t, usePreferences } from "@go-wind/admin-element";
import { getChartPalette } from "@/utils/chart-palette";

const props = defineProps<{
  data?: ActionDistributionResponse;
}>();

const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);
const { isDark } = usePreferences();

const actionLabel = (label?: string): string => {
  switch (label) {
    case "CREATE":
      return $t("enum.operationAuditLog.action.CREATE");
    case "UPDATE":
      return $t("enum.operationAuditLog.action.UPDATE");
    case "DELETE":
      return $t("enum.operationAuditLog.action.DELETE");
    case "READ":
      return $t("enum.operationAuditLog.action.READ");
    case "ASSIGN":
      return $t("enum.operationAuditLog.action.ASSIGN");
    case "UNASSIGN":
      return $t("enum.operationAuditLog.action.UNASSIGN");
    case "EXPORT":
      return $t("enum.operationAuditLog.action.EXPORT");
    case "IMPORT":
      return $t("enum.operationAuditLog.action.IMPORT");
    case "OTHER":
      return $t("enum.operationAuditLog.action.OTHER");
    default:
      return label ?? "";
  }
};

const total = computed(() =>
  (props.data?.items ?? []).reduce((sum, it) => sum + (it.count ?? 0), 0)
);

const chartOptions = computed(() => {
  const items = props.data?.items ?? [];
  return {
    title: {
      text: total.value.toLocaleString(),
      subtext: $t("pages.dashboard.totalOperations"),
      left: "center",
      top: "35%",
      itemGap: 4,
      textStyle: {
        color: isDark.value ? "#F8FAFC" : "#1F2937",
        fontSize: 22,
        fontWeight: 600,
      },
      subtextStyle: {
        color: isDark.value ? "#8B949E" : "#676E7C",
        fontSize: 12,
      },
    },
    legend: {
      bottom: 0,
      left: "center",
      type: "scroll",
      itemWidth: 10,
      itemHeight: 10,
      itemGap: 12,
      textStyle: {
        color: isDark.value ? "#8B949E" : "#676E7C",
        fontSize: 12,
      },
      pageTextStyle: {
        color: isDark.value ? "#8B949E" : "#676E7C",
      },
    },
    series: [
      {
        avoidLabelOverlap: false,
        color: getChartPalette(),
        data: items.map((it) => ({
          name: actionLabel(it.label),
          value: it.count ?? 0,
        })),
        emphasis: { scaleSize: 5 },
        itemStyle: {
          borderRadius: 6,
          borderColor: isDark.value ? "#111827" : "#FFFFFF",
          borderWidth: 2,
        },
        label: { show: false },
        labelLine: { show: false },
        name: $t("pages.dashboard.operationActionDistribution"),
        radius: ["54%", "76%"],
        center: ["50%", "44%"],
        type: "pie",
      },
    ],
    tooltip: {
      trigger: "item",
      formatter: "{b}: {c} ({d}%)",
      backgroundColor: isDark.value ? "#1C2128" : "rgba(255,255,255,0.96)",
      borderColor: isDark.value ? "rgba(255,255,255,0.12)" : "#E5EAF2",
      borderRadius: 8,
      textStyle: {
        color: isDark.value ? "#F8FAFC" : "#1F2937",
        fontSize: 12,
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
