<script lang="ts" setup>
import type { StatusDistributionResponse } from '#/api/generated/admin/service/v1';

import { computed, ref, watch } from 'vue';

import { $t } from '@vben/locales';
import { usePreferences } from '@vben/preferences';
import {
  EchartsUI,
  type EchartsUIType,
  useEcharts,
} from '@vben/plugins/echarts';

import { getStatusColor } from './chart-theme';

const props = defineProps<{
  data?: StatusDistributionResponse;
}>();

const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);
const { isDark } = usePreferences();

const statusLabel = (label?: string): string => {
  switch (label) {
    case 'SUCCESS':
      return $t('enum.loginAuditLog.status.SUCCESS');
    case 'FAILED':
      return $t('enum.loginAuditLog.status.FAILED');
    case 'PARTIAL':
      return $t('enum.loginAuditLog.status.PARTIAL');
    default:
      return label ?? '';
  }
};

const total = computed(() =>
  (props.data?.items ?? []).reduce((sum, it) => sum + (it.count ?? 0), 0),
);

const successRate = computed(() => {
  const t = total.value;
  if (t === 0) return '0.0';
  const ok = (props.data?.items ?? [])
    .filter((it) => it.label === 'SUCCESS')
    .reduce((sum, it) => sum + (it.count ?? 0), 0);
  return ((ok / t) * 100).toFixed(1);
});

const rows = computed(() => {
  const t = total.value;
  return (props.data?.items ?? []).map((it) => {
    const count = it.count ?? 0;
    return {
      label: it.label ?? '',
      name: statusLabel(it.label),
      count,
      pct: t > 0 ? ((count / t) * 100).toFixed(1) : '0.0',
      color: getStatusColor(it.label),
    };
  });
});

const option = computed<any>(() => {
  const items = props.data?.items ?? [];
  return {
    title: {
      text: `${successRate.value}%`,
      subtext: $t('page.analytics.loginSuccessRate'),
      left: 'center',
      top: '40%',
      itemGap: 4,
      textStyle: {
        color: isDark.value ? '#F8FAFC' : '#1F2937',
        fontSize: 28,
        fontWeight: 600,
      },
      subtextStyle: {
        color: isDark.value ? '#8B949E' : '#676E7C',
        fontSize: 12,
      },
    },
    series: [
      {
        avoidLabelOverlap: false,
        data: items.map((it) => ({
          name: statusLabel(it.label),
          value: it.count ?? 0,
          itemStyle: { color: getStatusColor(it.label) },
        })),
        emphasis: { scaleSize: 5 },
        itemStyle: {
          borderRadius: 6,
          borderColor: isDark.value ? '#111827' : '#FFFFFF',
          borderWidth: 2,
        },
        label: { show: false },
        labelLine: { show: false },
        name: $t('page.analytics.loginStatusDistribution'),
        radius: ['62%', '82%'],
        center: ['50%', '50%'],
        type: 'pie',
      },
    ],
    tooltip: {
      trigger: 'item',
      formatter: '{b}: {c} ({d}%)',
      backgroundColor: isDark.value ? '#1C2128' : 'rgba(255,255,255,0.96)',
      borderColor: isDark.value ? 'rgba(255,255,255,0.12)' : '#E5EAF2',
      textStyle: {
        color: isDark.value ? '#F8FAFC' : '#1F2937',
        fontSize: 12,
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
  <div class="flex h-full flex-col justify-between">
    <div class="h-[210px]">
      <EchartsUI ref="chartRef" height="100%" />
    </div>
    <div class="space-y-1.5 border-t border-border pt-2.5">
      <div
        v-for="row in rows"
        :key="row.label"
        class="flex items-center justify-between text-xs leading-5"
      >
        <span class="text-muted-foreground inline-flex items-center gap-2">
          <span
            class="inline-block h-2.5 w-2.5 rounded-full"
            :style="{ backgroundColor: row.color }"
          ></span>
          {{ row.name }}
        </span>
        <span class="text-foreground tabular-nums">
          <span class="font-medium">{{ row.count.toLocaleString() }}</span>
          <span class="text-muted-foreground ml-2">{{ row.pct }}%</span>
        </span>
      </div>
    </div>
  </div>
</template>
