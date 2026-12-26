<script lang="ts" setup>
import { computed, ref, watch } from 'vue';

import { $t } from '@vben/locales';

import {
  Button,
  Drawer,
  Empty,
  message,
  Popconfirm,
  Spin,
  Tag,
} from 'ant-design-vue';
import { useQueryClient } from '@tanstack/vue-query';

import type { biservicev1_BiDashboardRevision } from '#/api/generated/admin/service/v1';
import {
  useBiDashboardRevisions,
  useRestoreBiDashboardRevision,
} from '#/api/composables/bi_dashboard';

/**
 * 版本历史抽屉（垂直时间线）：每次保存留旧版快照（新快照在前），恢复 = 快照写回主表。
 * 恢复前服务端会先以 RESTORE 来源留底当前版本——误恢复可再恢复回来（可逆）。
 */

const visible = ref(false);
const dashboardId = ref<string | undefined>(undefined);
const restoringId = ref<string | undefined>(undefined);
const queryClient = useQueryClient();

const revisions = useBiDashboardRevisions(
  () => dashboardId.value,
  () => visible.value && !!dashboardId.value,
);
const loading = computed(() => revisions.isLoading.value);
const rows = computed<biservicev1_BiDashboardRevision[]>(
  () => (revisions.data.value?.items as any) || [],
);

const { mutateAsync: restoreRevision } = useRestoreBiDashboardRevision();

function parseSnapshotMeta(payload?: string): { chartCount?: number; themeKey?: string } {
  if (!payload) return {};
  try {
    const parsed = JSON.parse(payload);
    const chartCount = Array.isArray(parsed?.charts) ? parsed.charts.length : undefined;
    const themeKey = typeof parsed?.theme?.key === 'string' ? parsed.theme.key : undefined;
    return { chartCount, themeKey };
  } catch {
    // 历史快照 payload 非 JSON 时仅隐藏摘要，不阻断时间线渲染
    return {};
  }
}

async function handleRestore(row: biservicev1_BiDashboardRevision) {
  restoringId.value = row.id;
  try {
    await restoreRevision({ id: row.id });
    message.success($t('page.bi.revisionRestoreSuccess'));
    await queryClient.invalidateQueries({ queryKey: ['biDashboardRevisions', dashboardId.value] });
    await queryClient.invalidateQueries({ queryKey: ['listBiDashboards'] });
  } catch (e) {
    console.error('restore bi dashboard revision failed:', e);
  } finally {
    restoringId.value = undefined;
  }
}

watch(visible, (v) => {
  if (v && dashboardId.value) {
    void queryClient.invalidateQueries({ queryKey: ['biDashboardRevisions', dashboardId.value] });
  }
});

function open(id: string) {
  dashboardId.value = id;
  visible.value = true;
}

defineExpose({ open });
</script>

<template>
  <Drawer
    v-model:open="visible"
    :width="480"
    :destroy-on-close="true"
  >
    <template #title>
      <div class="flex items-center gap-2">
        <span>{{ $t('page.bi.revisionTitle') }}</span>
        <Tag v-if="rows.length > 0" class="!m-0 !rounded-full !text-xs">
          {{ $t('page.bi.revisionCount', { count: rows.length }) }}
        </Tag>
      </div>
    </template>

    <div
      class="mb-4 flex items-start gap-2 rounded-lg border px-3 py-2.5 text-xs leading-relaxed text-muted-foreground"
      style="background: hsl(var(--muted) / 0.45); border-color: hsl(var(--border));"
    >
      <svg class="mt-0.5 size-3.5 shrink-0 text-primary" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <circle cx="12" cy="12" r="10" />
        <path d="M12 16v-4" />
        <path d="M12 8h.01" />
      </svg>
      <span>{{ $t('page.bi.revisionTip') }}</span>
    </div>

    <Spin :spinning="loading">
      <div v-if="!loading && rows.length === 0" class="py-16">
        <Empty
          :image="Empty.PRESENTED_IMAGE_SIMPLE"
          :description="$t('page.bi.revisionEmpty')"
        />
      </div>

      <div v-else class="bi-rev-timeline">
        <div
          v-for="(row, index) in rows"
          :key="row.id ?? `${row.version}-${index}`"
          class="bi-rev-item"
        >
          <span
            class="bi-rev-dot"
            :class="{
              'is-restore': row.source === 'RESTORE',
              'is-latest': index === 0 && row.source !== 'RESTORE',
            }"
          />
          <div class="bi-rev-card" :class="{ 'is-latest': index === 0 }">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-1.5">
                  <Tag
                    :color="index === 0 ? 'blue' : 'default'"
                    class="!m-0 !rounded-md !font-mono !text-xs !font-medium"
                  >
                    v{{ row.version }}
                  </Tag>
                  <span class="truncate text-sm font-medium text-foreground">
                    {{ row.name || '—' }}
                  </span>
                  <Tag v-if="index === 0" color="processing" :bordered="false" class="!m-0 !rounded-full !text-[11px]">
                    {{ $t('page.bi.revisionLatest') }}
                  </Tag>
                  <Tag
                    :color="row.source === 'RESTORE' ? 'orange' : 'default'"
                    :bordered="false"
                    class="!m-0 !rounded-md !text-[11px]"
                  >
                    {{
                      row.source === 'RESTORE'
                        ? $t('page.bi.revisionSourceRestore')
                        : $t('page.bi.revisionSourceSave')
                    }}
                  </Tag>
                </div>

                <div class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
                  <span class="inline-flex items-center gap-1 font-mono tabular-nums">
                    <svg class="size-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                      <circle cx="12" cy="12" r="10" />
                      <polyline points="12 6 12 12 16 14" />
                    </svg>
                    {{ row.createdAt || '—' }}
                  </span>
                  <span
                    v-if="parseSnapshotMeta(row.payload).chartCount !== undefined"
                    class="inline-flex items-center gap-1"
                  >
                    <svg class="size-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                      <rect width="7" height="9" x="3" y="3" rx="1" />
                      <rect width="7" height="5" x="14" y="3" rx="1" />
                      <rect width="7" height="9" x="14" y="12" rx="1" />
                      <rect width="7" height="5" x="3" y="16" rx="1" />
                    </svg>
                    {{ $t('page.bi.revisionCharts', { count: parseSnapshotMeta(row.payload).chartCount }) }}
                  </span>
                  <span
                    v-if="parseSnapshotMeta(row.payload).themeKey"
                    class="rounded px-1.5 py-0.5 text-[11px]"
                    style="background: hsl(var(--muted))"
                  >
                    {{ parseSnapshotMeta(row.payload).themeKey }}
                  </span>
                </div>
              </div>

              <Popconfirm
                :title="$t('page.bi.revisionRestoreConfirm', { version: row.version })"
                placement="left"
                @confirm="handleRestore(row)"
              >
                <Button
                  type="link"
                  size="small"
                  class="!shrink-0 !px-2"
                  :loading="restoringId === row.id"
                >
                  {{ $t('page.bi.revisionRestore') }}
                </Button>
              </Popconfirm>
            </div>
          </div>
        </div>
      </div>
    </Spin>
  </Drawer>
</template>

<style scoped>
.bi-rev-timeline {
  position: relative;
  padding-left: 20px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.bi-rev-timeline::before {
  content: '';
  position: absolute;
  left: 6px;
  top: 12px;
  bottom: 12px;
  width: 1px;
  background: hsl(var(--border));
}

.bi-rev-item {
  position: relative;
}

.bi-rev-dot {
  position: absolute;
  left: -18px;
  top: 16px;
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: hsl(var(--muted-foreground) / 0.5);
  box-shadow: 0 0 0 2px hsl(var(--background));
}

.bi-rev-dot.is-latest {
  background: hsl(var(--primary));
  box-shadow: 0 0 0 3px hsl(var(--primary) / 0.2);
}

.bi-rev-dot.is-restore {
  background: hsl(var(--warning));
}

.bi-rev-card {
  padding: 14px;
  border-radius: 12px;
  background: hsl(var(--card));
  border: 1px solid hsl(var(--border));
  transition: border-color 0.15s ease;
}

.bi-rev-card.is-latest {
  border-color: hsl(var(--primary) / 0.45);
}
</style>
