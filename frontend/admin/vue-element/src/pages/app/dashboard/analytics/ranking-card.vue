<template>
  <el-card shadow="never" class="ranking-card">
    <template #header>
      <span class="card-title">{{ title }}</span>
    </template>
    <div v-if="loading" class="ranking-body">
      <el-skeleton :rows="5" animated />
    </div>
    <div v-else-if="error" class="ranking-empty">
      <el-empty :description="error.message" :image-size="64">
        <el-button v-if="onRetry" size="small" type="primary" @click="onRetry">
          {{ $t("common.button.retry") }}
        </el-button>
      </el-empty>
    </div>
    <div v-else-if="items.length === 0" class="ranking-empty">
      <el-empty :description="$t('pages.dashboard.noData')" :image-size="64" />
    </div>
    <div v-else class="ranking-list">
      <div v-for="(item, idx) in items" :key="`${item.label}-${idx}`" class="ranking-item">
        <div class="ranking-row">
          <div class="ranking-left">
            <span
              class="rank-index"
              :class="{
                'is-top-primary': idx < 3 && tone === 'primary',
                'is-top-danger': idx < 3 && tone === 'danger',
              }"
            >
              {{ idx + 1 }}
            </span>
            <span class="rank-label" :class="{ 'is-mono': monoLabel }" :title="item.label">
              {{ item.label }}
            </span>
            <el-tag
              v-if="showFailedBadge && (item.failedCount ?? 0) > 0"
              size="small"
              type="danger"
              effect="plain"
            >
              {{ $t("pages.dashboard.failedBadge", { count: item.failedCount ?? 0 }) }}
            </el-tag>
          </div>
          <span class="rank-count">
            {{ $t("pages.dashboard.timesUnit", { count: item.count ?? 0 }) }}
          </span>
        </div>
        <div class="rank-track">
          <div
            class="rank-bar"
            :class="tone === 'danger' ? 'is-danger' : 'is-primary'"
            :style="{ width: `${barWidth(item.count ?? 0)}%` }"
          />
        </div>
      </div>
    </div>
  </el-card>
</template>

<script lang="ts" setup>
import type { RankingItem } from "@/api/generated/admin/service/v1";
import { $t } from "@go-wind/admin-element";

const props = withDefaults(
  defineProps<{
    title: string;
    items?: RankingItem[];
    loading?: boolean;
    error?: Error | null;
    onRetry?: () => void;
    tone?: "primary" | "danger";
    monoLabel?: boolean;
    showFailedBadge?: boolean;
  }>(),
  {
    items: () => [],
    loading: false,
    error: null,
    onRetry: undefined,
    tone: "primary",
    monoLabel: false,
    showFailedBadge: false,
  }
);

const maxCount = computed(() =>
  props.items.reduce((m, it) => Math.max(m, it.count ?? 0), 0)
);

function barWidth(count: number) {
  if (maxCount.value <= 0) return 0;
  return Math.max(6, Math.round((count / maxCount.value) * 100));
}
</script>

<style lang="scss" scoped>
.ranking-card {
  height: 100%;
  border-radius: 12px;

  :deep(.el-card__body) {
    padding: 16px;
  }
}

.card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.ranking-body,
.ranking-empty,
.ranking-list {
  height: 268px;
}

.ranking-empty {
  display: flex;
  align-items: center;
  justify-content: center;
}

.ranking-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
  overflow-y: auto;
  padding-top: 4px;
}

.ranking-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ranking-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
}

.ranking-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.rank-index {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-secondary);

  &.is-top-primary {
    background: color-mix(in srgb, var(--el-color-primary) 15%, transparent);
    color: var(--gowind-primary-text);
  }

  &.is-top-danger {
    background: color-mix(in srgb, var(--el-color-danger) 15%, transparent);
    color: var(--gowind-danger-text);
  }
}

.rank-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;

  &.is-mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    font-size: 12px;
  }
}

.rank-count {
  flex-shrink: 0;
  font-size: 12px;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-secondary);
}

.rank-track {
  height: 6px;
  width: 100%;
  border-radius: 999px;
  background: var(--el-fill-color-light);
  overflow: hidden;
}

.rank-bar {
  height: 100%;
  border-radius: 999px;
  transition: width 0.3s ease;

  &.is-primary {
    background-color: var(--el-color-primary);
  }

  &.is-danger {
    background-color: var(--el-color-danger);
  }
}
</style>
