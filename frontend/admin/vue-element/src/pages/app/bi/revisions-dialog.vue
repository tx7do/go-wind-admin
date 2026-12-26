<template>
  <ElDrawer
    v-model="visible"
    :size="480"
    destroy-on-close
    append-to-body
  >
    <template #header>
      <div class="flex items-center gap-2">
        <span class="text-base font-semibold text-[color:var(--el-text-color-primary)]">
          {{ $t("pages.biDashboard.revisionTitle") }}
        </span>
        <ElTag v-if="rows.length > 0" size="small" round type="info">
          {{ $t("pages.biDashboard.revisionCount", { count: rows.length }) }}
        </ElTag>
      </div>
    </template>

    <div
      class="mb-4 flex items-start gap-2 rounded-lg px-3 py-2.5 text-xs leading-relaxed"
      style="
        background: var(--el-fill-color-light);
        border: 1px solid var(--el-border-color-lighter);
        color: var(--el-text-color-secondary);
      "
    >
      <ElIcon class="mt-0.5 shrink-0 text-[color:var(--el-color-primary)]">
        <InfoFilled />
      </ElIcon>
      <span>{{ $t("pages.biDashboard.revisionTip") }}</span>
    </div>

    <div v-loading="loading" class="min-h-[200px]">
      <ElEmpty
        v-if="!loading && rows.length === 0"
        :description="$t('pages.biDashboard.revisionEmpty')"
        class="py-16"
      />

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
                  <ElTag
                    size="small"
                    :type="index === 0 ? 'primary' : 'info'"
                    class="!font-mono !font-medium"
                  >
                    v{{ row.version }}
                  </ElTag>
                  <span class="truncate text-sm font-medium text-[color:var(--el-text-color-primary)]">
                    {{ row.name || "—" }}
                  </span>
                  <ElTag v-if="index === 0" size="small" round effect="plain" type="primary">
                    {{ $t("pages.biDashboard.revisionLatest") }}
                  </ElTag>
                  <ElTag
                    size="small"
                    effect="light"
                    :type="row.source === 'RESTORE' ? 'warning' : 'info'"
                  >
                    {{
                      row.source === "RESTORE"
                        ? $t("pages.biDashboard.revisionSourceRestore")
                        : $t("pages.biDashboard.revisionSourceSave")
                    }}
                  </ElTag>
                </div>

                <div class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-[color:var(--el-text-color-secondary)]">
                  <span class="inline-flex items-center gap-1 font-mono tabular-nums">
                    <ElIcon><Clock /></ElIcon>
                    {{ row.createdAt || "—" }}
                  </span>
                  <span
                    v-if="parseSnapshotMeta(row.payload).chartCount !== undefined"
                    class="inline-flex items-center gap-1"
                  >
                    <ElIcon><DataBoard /></ElIcon>
                    {{ $t("pages.biDashboard.revisionCharts", { count: parseSnapshotMeta(row.payload).chartCount }) }}
                  </span>
                  <span
                    v-if="parseSnapshotMeta(row.payload).themeKey"
                    class="rounded px-1.5 py-0.5 text-[11px]"
                    style="background: var(--el-fill-color)"
                  >
                    {{ parseSnapshotMeta(row.payload).themeKey }}
                  </span>
                </div>
              </div>

              <ElPopconfirm
                :title="$t('pages.biDashboard.revisionRestoreConfirm', { version: row.version })"
                placement="left"
                @confirm="handleRestore(row)"
              >
                <template #reference>
                  <ElButton
                    link
                    type="primary"
                    size="small"
                    class="shrink-0"
                    :loading="restoringId === row.id"
                  >
                    <ElIcon class="mr-1"><RefreshLeft /></ElIcon>
                    {{ $t("pages.biDashboard.revisionRestore") }}
                  </ElButton>
                </template>
              </ElPopconfirm>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ElDrawer>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from "vue";
import {
  ElButton,
  ElDrawer,
  ElEmpty,
  ElIcon,
  ElMessage,
  ElPopconfirm,
  ElTag,
} from "element-plus";
import { Clock, DataBoard, InfoFilled, RefreshLeft } from "@element-plus/icons-vue";
import type { biservicev1_BiDashboardRevision } from "@/api/generated/admin/service/v1";
import {
  useBiDashboardRevisions,
  useRestoreBiDashboardRevision,
} from "@/api/composables/bi_dashboard";
import { queryClient } from "@/plugins/vue-query";
import { $t } from "@go-wind/admin-element";

/**
 * 版本历史抽屉（垂直时间线）：每次保存留旧版快照（新快照在前），恢复 = 快照写回主表。
 * 恢复前服务端会先以 RESTORE 来源留底当前版本——误恢复可再恢复回来（可逆）。
 */

const visible = ref(false);
const dashboardId = ref<number | undefined>(undefined);
const restoringId = ref<string | undefined>(undefined);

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
    const themeKey = typeof parsed?.theme?.key === "string" ? parsed.theme.key : undefined;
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
    ElMessage.success($t("pages.biDashboard.revisionRestoreSuccess"));
    await queryClient.invalidateQueries({ queryKey: ["biDashboardRevisions", dashboardId.value] });
    await queryClient.invalidateQueries({ queryKey: ["listBiDashboards"] });
  } catch (e) {
    console.error("restore bi dashboard revision failed:", e);
  } finally {
    restoringId.value = undefined;
  }
}

watch(visible, (v) => {
  if (v && dashboardId.value) {
    void queryClient.invalidateQueries({ queryKey: ["biDashboardRevisions", dashboardId.value] });
  }
});

defineExpose({
  open(id: number) {
    dashboardId.value = id;
    visible.value = true;
  },
});
</script>

<style scoped lang="scss">
.bi-rev-timeline {
  position: relative;
  padding-left: 20px;
  display: flex;
  flex-direction: column;
  gap: 12px;

  &::before {
    content: "";
    position: absolute;
    left: 6px;
    top: 12px;
    bottom: 12px;
    width: 1px;
    background: var(--el-border-color-lighter);
  }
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
  background: var(--el-text-color-placeholder);
  box-shadow: 0 0 0 2px var(--el-bg-color);

  &.is-latest {
    background: var(--el-color-primary);
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--el-color-primary) 20%, transparent);
  }

  &.is-restore {
    background: var(--el-color-warning);
  }
}

.bi-rev-card {
  padding: 14px;
  border-radius: 12px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  transition: border-color 0.15s ease;

  &.is-latest {
    border-color: color-mix(in srgb, var(--el-color-primary) 45%, var(--el-border-color-lighter));
  }
}
</style>
