<template>
  <div class="health-chart-wrap">
    <div class="health-chart-canvas">
      <EchartsUI ref="chartRef" height="100%" />
    </div>
    <div class="health-legend">
      <div v-for="row in rows" :key="row.label" class="health-legend-row">
        <span class="health-legend-name">
          <span class="health-dot" :style="{ backgroundColor: row.color }" />
          {{ row.name }}
        </span>
        <span class="health-legend-val">
          <strong>{{ row.count.toLocaleString() }}</strong>
          <span class="health-pct">{{ row.pct }}%</span>
        </span>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import type { StatusDistributionResponse } from "@/api/generated/admin/service/v1";

import { EchartsUI, EchartsUIType, useEcharts } from "@/plugins/echarts";
import { $t, usePreferences } from "@go-wind/admin-element";
import { getChartStatusColor } from "@/utils/chart-palette";

const props = defineProps<{
  data?: StatusDistributionResponse;
}>();

const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);
const { isDark } = usePreferences();

const statusLabel = (label?: string): string => {
  switch (label) {
    case "SUCCESS":
      return $t("enum.loginAuditLog.status.SUCCESS");
    case "FAILED":
      return $t("enum.loginAuditLog.status.FAILED");
    case "PARTIAL":
      return $t("enum.loginAuditLog.status.PARTIAL");
    default:
      return label ?? "";
  }
};

const total = computed(() =>
  (props.data?.items ?? []).reduce((sum, it) => sum + (it.count ?? 0), 0)
);

const successRate = computed(() => {
  const t = total.value;
  if (t === 0) return "0.0";
  const ok = (props.data?.items ?? [])
    .filter((it) => it.label === "SUCCESS")
    .reduce((sum, it) => sum + (it.count ?? 0), 0);
  return ((ok / t) * 100).toFixed(1);
});

const rows = computed(() => {
  const t = total.value;
  return (props.data?.items ?? []).map((it) => {
    const count = it.count ?? 0;
    return {
      label: it.label ?? "",
      name: statusLabel(it.label),
      count,
      pct: t > 0 ? ((count / t) * 100).toFixed(1) : "0.0",
      color: getChartStatusColor(it.label),
    };
  });
});

const chartOptions = computed(() => {
  const items = props.data?.items ?? [];
  return {
    title: {
      text: `${successRate.value}%`,
      subtext: $t("pages.dashboard.loginSuccessRate"),
      left: "center",
      top: "40%",
      itemGap: 4,
      textStyle: {
        color: isDark.value ? "#F8FAFC" : "#1F2937",
        fontSize: 28,
        fontWeight: 600,
      },
      subtextStyle: {
        color: isDark.value ? "#8B949E" : "#676E7C",
        fontSize: 12,
      },
    },
    series: [
      {
        avoidLabelOverlap: false,
        data: items.map((it) => ({
          name: statusLabel(it.label),
          value: it.count ?? 0,
          itemStyle: { color: getChartStatusColor(it.label) },
        })),
        emphasis: { scaleSize: 5 },
        itemStyle: {
          borderRadius: 6,
          borderColor: isDark.value ? "#111827" : "#FFFFFF",
          borderWidth: 2,
        },
        label: { show: false },
        labelLine: { show: false },
        name: $t("pages.dashboard.loginStatusDistribution"),
        radius: ["62%", "82%"],
        center: ["50%", "50%"],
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

<style lang="scss" scoped>
.health-chart-wrap {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  height: 100%;
}

.health-chart-canvas {
  height: 210px;
}

.health-legend {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-top: 10px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.health-legend-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  line-height: 20px;
}

.health-legend-name {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--el-text-color-secondary);
}

.health-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}

.health-legend-val {
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-primary);

  strong {
    font-weight: 500;
  }
}

.health-pct {
  margin-left: 8px;
  color: var(--el-text-color-secondary);
}
</style>
