<script lang="ts" setup>
import type { RankingItem } from '#/api/generated/admin/service/v1';

import { computed } from 'vue';
import { Empty } from 'ant-design-vue';

import { $t } from '@vben/locales';

const simpleImage = Empty.PRESENTED_IMAGE_SIMPLE;

const props = withDefaults(
  defineProps<{
    title: string;
    items?: RankingItem[];
    loading?: boolean;
    error?: Error | null;
    onRetry?: () => void;
    tone?: 'primary' | 'danger';
    monoLabel?: boolean;
    showFailedBadge?: boolean;
  }>(),
  {
    items: () => [],
    loading: false,
    error: null,
    onRetry: undefined,
    tone: 'primary',
    monoLabel: false,
    showFailedBadge: false,
  },
);

const maxCount = computed(() =>
  props.items.reduce((m, it) => Math.max(m, it.count ?? 0), 0),
);

function barWidth(count: number) {
  if (maxCount.value <= 0) return 0;
  return Math.max(6, Math.round((count / maxCount.value) * 100));
}
</script>

<template>
  <a-card :title="title" class="h-full" :body-style="{ padding: '16px' }">
    <div v-if="loading" class="h-[268px]">
      <a-skeleton active :paragraph="{ rows: 6 }" />
    </div>
    <div v-else-if="error" class="flex h-[268px] items-center justify-center">
      <a-empty :description="error.message">
        <a-button v-if="onRetry" size="small" type="primary" @click="onRetry">
          {{ $t('page.analytics.retry') }}
        </a-button>
      </a-empty>
    </div>
    <div
      v-else-if="items.length === 0"
      class="flex h-[268px] items-center justify-center"
    >
      <a-empty :image="simpleImage" :description="$t('page.analytics.noData')" />
    </div>
    <div
      v-else
      class="flex h-[268px] flex-col gap-4 overflow-y-auto pt-1"
    >
      <div
        v-for="(item, idx) in items"
        :key="`${item.label}-${idx}`"
        class="space-y-1.5"
      >
        <div class="flex items-center justify-between gap-2 text-xs">
          <div class="flex min-w-0 items-center gap-2">
            <span
              class="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-md text-[11px] font-semibold tabular-nums"
              :class="
                idx < 3
                  ? tone === 'danger'
                    ? 'bg-red-500/15 text-[color:var(--gowind-danger-text)]'
                    : 'bg-primary/15 text-[color:var(--gowind-primary-text)]'
                  : 'bg-muted text-muted-foreground'
              "
            >
              {{ idx + 1 }}
            </span>
            <span
              class="text-foreground truncate text-[13px] font-medium"
              :class="{ 'font-mono text-xs': monoLabel }"
              :title="item.label"
            >
              {{ item.label }}
            </span>
            <a-tag
              v-if="showFailedBadge && (item.failedCount ?? 0) > 0"
              color="error"
              class="!m-0 !px-1.5 !text-[11px] !leading-[18px]"
            >
              {{ $t('page.analytics.failedBadge', { count: item.failedCount ?? 0 }) }}
            </a-tag>
          </div>
          <span class="text-muted-foreground shrink-0 text-xs font-medium tabular-nums">
            {{ $t('page.analytics.timesUnit', { count: item.count ?? 0 }) }}
          </span>
        </div>
        <div class="bg-muted h-1.5 w-full overflow-hidden rounded-full">
          <div
            class="h-full rounded-full transition-all duration-300"
            :style="{
              width: `${barWidth(item.count ?? 0)}%`,
              backgroundColor:
                tone === 'danger'
                  ? 'hsl(var(--destructive))'
                  : 'hsl(var(--primary))',
            }"
          ></div>
        </div>
      </div>
    </div>
  </a-card>
</template>
