<template>
  <div ref="rootRef" class="bi-dashboard-page">
    <div class="bi-dashboard-page__toolbar">
      <span class="bi-dashboard-page__title">{{ $t('page.bi.dashboardTitle') }}</span>
      <a-select
        class="bi-dashboard-page__picker"
        size="small"
        :value="dashboardId ?? DRAFT_SENTINEL"
        :placeholder="$t('page.bi.selectDashboard')"
        :options="pickerOptions"
        @change="onPickerChange"
      />
      <span class="bi-dashboard-page__spacer"></span>
      <a-button v-if="realDashboardId" size="small" @click="goDesigner">
        {{ $t('common.edit') }}
      </a-button>
      <VbenTooltip side="bottom">
        <template #trigger>
          <VbenIconButton @click="toggleFullscreen">
            <!-- 图标与框架顶栏 FullScreen 同款：Maximize 进 / 手抄 Minimize 出 -->
            <svg
              v-if="isFullscreen"
              class="text-foreground size-4"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M8 3v3a2 2 0 0 1-2 2H3" />
              <path d="M21 8h-3a2 2 0 0 1-2-2V3" />
              <path d="M3 16v3a2 2 0 0 0 2 2h3" />
              <path d="M16 21h3a2 2 0 0 0 2-2v-3" />
            </svg>
            <Maximize v-else class="text-foreground size-4" />
          </VbenIconButton>
        </template>
        {{ isFullscreen ? $t('page.bi.exitFullscreen') : $t('page.bi.fullscreen') }}
      </VbenTooltip>
    </div>
    <div ref="bodyRef" class="bi-dashboard-page__body">
      <BiDashboard
        :schema="schema"
        :view="{ designWidth, fit: 'width' }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * BI 仪表盘页面（vben 端）：@go-wind/bi-vue 渲染器。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { BiDashboard, provideBiEnv, setBiLocale } from '@go-wind/bi-vue';
import '@go-wind/bi-vue/style.css';
import { biResolvers } from '../bi-resolvers';
import { layoutCharts } from '@go-wind/bi-core';
import type { BiDashboardSchema } from '@go-wind/bi-core';
import { useRoute, useRouter } from 'vue-router';
import { useFullscreen } from '@vueuse/core';
import { VbenIconButton, VbenTooltip } from '@vben-core/shadcn-ui';
import { Maximize } from '@vben/icons';
import {
  fetchBiDashboard,
  fetchListBiDashboards,
} from '#/api/composables/bi_dashboard';
import { PaginationQuery } from '@go-wind/admin-core';
import { usePreferences } from '@vben/preferences';
import { $t } from '#/locales';
import { biDraftStorageKey } from '../bi-draft';

// env 注入：api 型数据集 resolver（params.path 约定见 bi-resolvers.ts）
provideBiEnv({ resolvers: biResolvers });

defineOptions({ name: 'BiDashboardPage' });

/** 草稿视图哨兵：?id=draft 显式看本地草稿（无 id 会被「自动加载默认大屏」接管），与 /bi/designer 草稿键共用 */
const DRAFT_SENTINEL = 'draft';
/** 选择器选项数量上限：单租户仪表盘数量级小，一页拉全 */
const PICKER_PAGE_SIZE = 200;

const route = useRoute();
const router = useRouter();
const { locale: appLocale } = usePreferences();

// 路由 id 本就是字符串（uint64 ID → proto3 JSON 为字符串）；空/0 视为无 id；
// 'draft' 是哨兵值（显式看本地草稿），不是真实 id
const dashboardId = computed(() => {
  const raw = route.query.id;
  return typeof raw === 'string' && raw !== '' && raw !== '0'
    ? raw
    : undefined;
});
const realDashboardId = computed(() =>
  dashboardId.value === DRAFT_SENTINEL ? undefined : dashboardId.value,
);

/** 选择器候选：启用中的仪表盘/大屏（kind≠TEMPLATE），按 sortOrder 升序 */
const dashboardOptions = ref<any[]>([]);

function loadDashboardOptions(): Promise<any[]> {
  return fetchListBiDashboards(
    new PaginationQuery({ paging: { page: 1, pageSize: PICKER_PAGE_SIZE } }),
  ).then((resp: any) => {
    const rows = (resp.items ?? []).filter(
      (row: any) => row.isEnabled !== false && row.kind !== 'TEMPLATE',
    );
    rows.sort(
      (a: any, b: any) =>
        (a.sortOrder ?? Number.MAX_SAFE_INTEGER) -
          (b.sortOrder ?? Number.MAX_SAFE_INTEGER) ||
        (a.name ?? '').localeCompare(b.name ?? ''),
    );
    dashboardOptions.value = rows;
    return rows;
  });
}

/** 选择器选项：按种类分组（仪表盘/大屏），末尾加「本地草稿」项 */
const pickerOptions = computed(() => {
  const groups: {
    label: string;
    options: { label: string; value: string }[];
  }[] = [];
  for (const meta of [
    { kind: 'DASHBOARD', label: $t('page.bi.kindDashboard') },
    { kind: 'SCREEN', label: $t('page.bi.kindScreen') },
  ]) {
    const rows = dashboardOptions.value.filter(
      (row) => (row.kind ?? 'DASHBOARD') === meta.kind,
    );
    if (rows.length > 0) {
      groups.push({
        label: meta.label,
        options: rows.map((row) => ({
          label: row.name || row.code || `#${row.id}`,
          value: String(row.id),
        })),
      });
    }
  }
  return [
    ...groups,
    {
      label: $t('page.bi.localDraft'),
      options: [{ label: $t('page.bi.localDraft'), value: DRAFT_SENTINEL }],
    },
  ];
});

function onPickerChange(value: string) {
  // draft 哨兵保持显式 ?id=draft：与「无 id 自动加载默认大屏」互不侵占
  void router.replace({ query: { ...route.query, id: value } });
}

// 全屏：进入时补页面底色（fullscreen 元素透出 UA 黑底）
const rootRef = ref<HTMLElement | null>(null);
const { isFullscreen, toggle: toggleFs } = useFullscreen(rootRef);

function toggleFullscreen() {
  if (!rootRef.value) return;
  if (!isFullscreen.value) {
    rootRef.value.style.background = getComputedStyle(document.documentElement).backgroundColor;
  } else {
    rootRef.value.style.background = '';
  }
  void toggleFs();
}

function goDesigner() {
  void router.push({ path: '/bi/designer', query: { id: String(dashboardId.value) } });
}
const biLocale = computed(() =>
  (appLocale.value ?? 'zh-CN').startsWith('zh') ? 'zh-CN' : 'en-US',
);

// ============ 视口填充 ============
// BiDashboard 的 fit=width 只按容器宽等比缩放，高度随内容（8 行网格 ≈ 644 设计px），
// 容器偏矮时会缩成半屏、下方留白。按容器宽高比反推设计宽：
// 缩放比 = 容器宽/设计宽，令 内容高×缩放比 = 容器高 → designWidth = 内容高 × W/H。
const bodyRef = ref<HTMLElement | null>(null);
const designWidth = ref(1920);
let resizeObserver: ResizeObserver | null = null;

// schema 来源优先级：?id=N 后端行 > ?id=draft 本地草稿 > 内置演示；
// 无 id（菜单默认进入）自动加载 sortOrder 最小的启用仪表盘（replace ?id=N），
// 没有启用行时回落本地草稿/演示；工具条选择器可在各仪表盘/大屏/草稿间切换
async function loadSchema() {
  const id = dashboardId.value;
  if (id && id !== DRAFT_SENTINEL) {
    try {
      const row = await fetchBiDashboard(id);
      if (row.payload) {
        schema.value = JSON.parse(row.payload);
        syncDesignWidth();
        return;
      }
    } catch (error) {
      console.error('[bi-dashboard] 拉取仪表盘失败，改用草稿/演示 schema', error);
    }
  }
  if (id === undefined) {
    try {
      const rows = await loadDashboardOptions();
      const first = rows[0];
      if (first?.id !== undefined) {
        void router.replace({ query: { ...route.query, id: String(first.id) } });
        return; // dashboardId 变化由下方 watch 接力加载
      }
    } catch (error) {
      console.error('[bi-dashboard] 拉取仪表盘列表失败，改用本地草稿', error);
    }
  }
  // 设计器保存过的草稿优先于内置演示（两页共用同一隔离键）
  const saved = localStorage.getItem(biDraftStorageKey());
  if (saved) {
    try {
      schema.value = JSON.parse(saved);
    } catch (error) {
      console.error('[bi-dashboard] 本地 schema 解析失败，改用演示 schema', error);
    }
  }
  syncDesignWidth();
}

// 选择器/URL 替换驱动的 id 变化都要重新加载（挂载由 onMounted 调一次，不 immediate 防重复）
watch(dashboardId, () => {
  void loadSchema();
});

/** 内容高度（设计单位）：直接复用渲染器的布局函数，避免公式重复走样 */
function contentHeightOf(value: Partial<BiDashboardSchema>): number {
  return layoutCharts(value.charts ?? [], value.grid, 1920).height;
}

function syncDesignWidth() {
  const el = bodyRef.value;
  if (!el) return;
  const width = el.clientWidth;
  // 留 2px 余量，避免取整误差把内容顶出滚动条
  const height = el.clientHeight - 2;
  const contentHeight = contentHeightOf(schema.value);
  if (width <= 0 || height <= 0 || contentHeight <= 0) return;
  designWidth.value = Math.min(3840, Math.max(960, Math.round((contentHeight * width) / height)));
}

onMounted(() => {
  setBiLocale(biLocale.value);
  void loadSchema();
  // 带真实 id 直进（预览链接/分享 URL）时不会走 loadSchema 的「无 id」分支，
  // 这里补拉选择器候选；否则下拉只剩「本地草稿」，已选值因无匹配 option 显示为裸 id
  if (realDashboardId.value) {
    loadDashboardOptions().catch((error) => {
      console.error('[bi-dashboard] 拉取仪表盘列表失败', error);
    });
  }
  if (!bodyRef.value) return;
  // 容器尺寸变化（窗口缩放 / 侧栏折叠）都要重算设计宽
  resizeObserver = new ResizeObserver(syncDesignWidth);
  resizeObserver.observe(bodyRef.value);
  syncDesignWidth();
});

watch(biLocale, (locale) => setBiLocale(locale));

onBeforeUnmount(() => {
  resizeObserver?.disconnect();
  resizeObserver = null;
});

const schema = ref<Partial<BiDashboardSchema>>({
  name: 'default',
  linkage: { enabled: true },
  // 不钉主题预设：跟随宿主亮暗（大屏需要钉死时在设计器主题下拉里选预设）
  datasets: [
    {
      id: 'ds_month',
      name: $t('page.bi.demoDatasetMonth'),
      type: 'static',
      rows: Array.from({ length: 12 }, (_, i) => ({
        month: $t('page.bi.demoMonthLabel', { month: i + 1 }),
        sales: Math.round(80 + Math.sin(i / 2) * 60 + i * 8),
        target: 160,
      })),
    },
    {
      id: 'ds_orders',
      name: $t('page.bi.demoDatasetOrders'),
      type: 'static',
      rows: Array.from({ length: 48 }, (_, i) => ({
        city: [$t('page.bi.demoCityBeijing'), $t('page.bi.demoCityShanghai'), $t('page.bi.demoCityGuangzhou'), $t('page.bi.demoCityShenzhen'), $t('page.bi.demoCityHangzhou'), $t('page.bi.demoCityChengdu')][i % 6],
        category: [$t('page.bi.demoCatHardware'), $t('page.bi.demoCatSoftware'), $t('page.bi.demoCatService')][i % 3],
        amount: Math.round(50 + Math.random() * 450),
      })),
    },
  ],
  charts: [
    {
      id: 'c_bar', title: $t('page.bi.demoChartCityTop6'), datasetId: 'ds_orders', type: 'bar',
      x: 0, y: 0, w: 6, h: 4,
      encoding: { dimension: 'city', measure: 'amount' },
      aggregation: 'sum', sort: { by: 'measure', order: 'desc', topN: 6 },
    },
    {
      id: 'c_wide', title: $t('page.bi.demoChartSalesVsTarget'), datasetId: 'ds_month', type: 'bar',
      x: 6, y: 0, w: 6, h: 4,
      encoding: { dimension: 'month', measures: ['sales', 'target'] },
      style: { showLegend: true },
    },
    {
      id: 'c_pie', title: $t('page.bi.demoChartCategoryShare'), datasetId: 'ds_orders', type: 'donut',
      x: 0, y: 4, w: 6, h: 4,
      encoding: { dimension: 'category', measure: 'amount' }, aggregation: 'sum',
    },
    {
      id: 'c_area', title: $t('page.bi.demoChartSalesTrend'), datasetId: 'ds_month', type: 'area',
      x: 6, y: 4, w: 6, h: 4,
      encoding: { dimension: 'month', measure: 'sales' },
    },
  ],
});
</script>

<style scoped lang="scss">
.bi-dashboard-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 12px 16px;
  box-sizing: border-box;

  &:fullscreen {
    background: hsl(var(--background));
  }

  &__toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-shrink: 0;
    padding-bottom: 10px;
  }

  &__spacer {
    flex: 1;
  }

  &__title {
    font-size: 15px;
    font-weight: 600;
  }

  &__picker {
    width: 220px;
    max-width: 320px;
  }

  &__body {
    flex: 1;
    min-height: 0;
    // 断掉"出滚动条→容器变窄→重算设计宽"的反馈环：设计宽已按可视区精确反推
    overflow: hidden;
  }
}
</style>
