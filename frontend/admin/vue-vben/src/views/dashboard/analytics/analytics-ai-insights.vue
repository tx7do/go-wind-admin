<script lang="ts" setup>
import type { AiInsightAlert } from '#/api/generated/admin/service/v1';

import { ref } from 'vue';

import { $t } from '@vben/locales';
import { preferences } from '@vben/preferences';
import { Icon } from '@iconify/vue';

import { message } from 'ant-design-vue';

import { apiClient } from '#/api';

const alerts = ref<AiInsightAlert[] | null>(null);
const summary = ref('');
const generatedAt = ref('');
const insightsLoading = ref(false);

function severityTagColor(severity?: string): string {
  if (severity === 'HIGH') return 'red';
  if (severity === 'MEDIUM') return 'orange';
  return 'blue';
}

function severityBarClass(severity?: string): string {
  if (severity === 'HIGH') return 'bg-destructive';
  if (severity === 'MEDIUM') return 'bg-warning';
  return 'bg-primary';
}

function interpolate(template: string, facts?: Record<string, string>): string {
  if (!facts) return template;
  let text = template;
  for (const [key, val] of Object.entries(facts)) {
    text = text.split(`{{${key}}}`).join(val);
    text = text.split(`{${key}}`).join(val);
  }
  return text;
}

function renderTitle(alert: AiInsightAlert): string {
  const keys: Record<string, string> = {
    BRUTE_FORCE: 'page.aiInsights.bruteForceTitle',
    FAILED_OPS: 'page.aiInsights.failedOpsTitle',
    NIGHT_OPS: 'page.aiInsights.nightOpsTitle',
    SENSITIVE_OPS: 'page.aiInsights.sensitiveOpsTitle',
  };
  const key = keys[alert.type || ''];
  return key ? interpolate($t(key), alert.facts) : alert.facts?.detail || alert.type || '';
}

function renderDetail(alert: AiInsightAlert): string {
  const keys: Record<string, string> = {
    BRUTE_FORCE: 'page.aiInsights.bruteForceDetail',
    FAILED_OPS: 'page.aiInsights.failedOpsDetail',
    NIGHT_OPS: 'page.aiInsights.nightOpsDetail',
  };
  const key = keys[alert.type || ''];
  return key ? interpolate($t(key), alert.facts) : '';
}

async function handleScan() {
  insightsLoading.value = true;
  try {
    const lang = preferences.app.locale || 'zh-CN';
    const resp = await apiClient.dashboardService.GetAiInsights({ lang } as any);
    alerts.value = resp.alerts ?? [];
    summary.value = resp.summary ?? '';
    generatedAt.value = new Date().toLocaleTimeString(lang, {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  } catch (error) {
    console.error('dashboard ai insights failed:', error);
    message.error(error instanceof Error ? error.message : $t('page.aiInsights.scanFailed'));
  } finally {
    insightsLoading.value = false;
  }
}
</script>

<template>
  <div
    class="relative overflow-hidden rounded-xl border border-solid border-border bg-card p-5 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:shadow-none"
  >
    <!-- 左上角主题主色微光，与 React / Element 保持一致 -->
    <div
      class="pointer-events-none absolute -left-10 -top-10 h-28 w-28 rounded-full opacity-70"
      style="
        background: radial-gradient(
          circle,
          color-mix(in srgb, hsl(var(--primary)) 12%, transparent) 0%,
          transparent 70%
        );
      "
    ></div>

    <!-- 头部 -->
    <div class="relative mb-4 flex items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <div
          class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary/12 text-[color:var(--gowind-primary-text)]"
        >
          <Icon icon="lucide:bot" class="h-[18px] w-[18px]" />
        </div>
        <div>
          <div class="text-foreground text-sm font-semibold">
            {{ $t('page.aiInsights.title') }}
          </div>
          <div class="text-muted-foreground mt-0.5 text-xs">
            {{ $t('page.aiInsights.subtitle') }}
            <template v-if="generatedAt">
              · {{ generatedAt }}
            </template>
          </div>
        </div>
      </div>
      <a-button
        :loading="insightsLoading"
        type="primary"
        class="inline-flex items-center gap-1.5"
        @click="handleScan"
      >
        <Icon v-if="!insightsLoading" icon="lucide:zap" class="h-3.5 w-3.5" />
        <span>{{ alerts !== null ? $t('page.aiInsights.rescan') : $t('page.aiInsights.scan') }}</span>
      </a-button>
    </div>

    <!-- 内容态：加载 / 未扫描 / 无异常 / 告警列表 -->
    <a-skeleton v-if="insightsLoading && alerts === null" active :paragraph="{ rows: 4 }" />
    <div v-else-if="alerts === null" class="text-muted-foreground relative text-sm">
      {{ $t('page.aiInsights.empty') }}
    </div>
    <div v-else-if="alerts.length === 0" class="text-muted-foreground relative text-sm">
      {{ $t('page.aiInsights.noAnomaly') }}
    </div>
    <template v-else>
      <div class="relative space-y-3">
        <div
          v-for="(a, i) in alerts"
          :key="i"
          class="flex items-stretch gap-3 rounded-lg border border-solid border-border p-3"
        >
          <span :class="severityBarClass(a.severity)" class="w-1 shrink-0 rounded-full" />
          <div class="min-w-0">
            <div class="mb-0.5 flex flex-wrap items-center gap-2">
              <a-tag :color="severityTagColor(a.severity)" class="!m-0">
                {{ a.severity || 'LOW' }}
              </a-tag>
              <span class="text-foreground text-sm font-medium">{{ renderTitle(a) }}</span>
            </div>
            <div
              v-if="renderDetail(a)"
              class="text-muted-foreground text-xs leading-relaxed"
            >
              {{ renderDetail(a) }}
            </div>
            <div v-if="(a.items || []).length > 0" class="mt-1 space-y-0.5">
              <div
                v-for="(item, j) in a.items || []"
                :key="j"
                class="text-muted-foreground text-xs"
              >
                {{ item.createdAt }} · {{ item.username }} · {{ item.action }} · {{ item.resourceType }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <div v-if="summary" class="mt-3 border-t border-border pt-3">
        <div class="text-muted-foreground text-xs">
          {{ $t('page.aiInsights.assessment') }}
        </div>
        <div class="text-foreground mt-1 text-sm leading-relaxed">{{ summary }}</div>
      </div>
    </template>
  </div>
</template>
