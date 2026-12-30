<template>
  <div ref="rootRef" class="bi-dashboard-page">
    <!-- 工具栏：切换仪表盘 + 编辑 + 全屏 -->
    <div class="bi-dashboard-page__toolbar">
      <span class="bi-dashboard-page__title">{{ $t("pages.biDashboard.dashboardTitle") }}</span>
      <ElSelect
        class="bi-dashboard-page__picker"
        size="small"
        :model-value="dashboardId ?? DRAFT_SENTINEL"
        :placeholder="$t('pages.biDashboard.selectDashboard')"
        @change="onPickerChange"
      >
        <ElOptionGroup
          v-for="group in pickerGroups"
          :key="group.label"
          :label="group.label"
        >
          <ElOption
            v-for="opt in group.options"
            :key="opt.value"
            :label="opt.label"
            :value="opt.value"
          />
        </ElOptionGroup>
        <ElOption :label="$t('pages.biDashboard.localDraft')" :value="DRAFT_SENTINEL" />
      </ElSelect>
      <span class="bi-dashboard-page__spacer"></span>
      <ElButton v-if="realDashboardId" size="small" @click="goDesigner">
        {{ $t("common.button.edit") }}
      </ElButton>
      <ElTooltip :content="$t('pages.curd.toolbar.fullscreen')" placement="top">
        <ElButton circle @click="toggleFullscreen">
          <SvgIcon :icon="isFullscreen ? 'fullscreen-exit' : 'fullscreen'" />
        </ElButton>
      </ElTooltip>
    </div>

    <!-- 渲染器：schema 驱动（数据集 static 内嵌 / api 走注入的 resolver） -->
    <div ref="bodyRef" class="bi-dashboard-page__body">
      <BiDashboard
        ref="dashboardRef"
        :schema="schema"
        :view="{ designWidth, fit: 'width' }"
        @chart-click="onChartClick"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * BI 仪表盘页面：@go-wind/bi-vue 渲染器消费。
 * schema 落 localStorage（MVP 存储；后续接后端 dashboard CRUD）。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ElButton, ElOption, ElOptionGroup, ElSelect, ElTooltip } from "element-plus";
import { useFullscreen } from "@vueuse/core";
import { BiDashboard, provideBiEnv, setBiLocale } from "@go-wind/bi-vue";
import "@go-wind/bi-vue/style.css";
import { layoutCharts } from "@go-wind/bi-core";
import type { BiDashboardSchema } from "@go-wind/bi-core";
import {
  fetchBiDashboard,
  fetchListBiDashboards,
} from "@/api/composables/bi_dashboard";
import { PaginationQuery } from "@go-wind/admin-core";
import { useI18n } from "@go-wind/admin-element";
import { biDraftStorageKey } from "../biDraft";
import { biResolvers } from "../bi-resolvers";
import SvgIcon from "@/components/SvgIcon/index.vue";


defineOptions({ name: "BiDashboardPage" });

/** 草稿视图哨兵：?id=draft 显式看本地草稿（无 id 会被「自动加载默认大屏」接管），与 /bi/designer 草稿键共用 */
const DRAFT_SENTINEL = "draft";
/** 选择器选项数量上限：单租户仪表盘数量级小，一页拉全 */
const PICKER_PAGE_SIZE = 200;

const route = useRoute();
const router = useRouter();
const { t, locale } = useI18n();

// 仪表盘 ID 已是字符串（uint64 → protojson 字符串），路由 query 直接透传；
// 'draft' 是哨兵值（显式看本地草稿），不是真实 id
const dashboardId = computed(() => {
  const id = route.query.id;
  return typeof id === "string" && id !== "" && id !== "0" ? id : undefined;
});
const realDashboardId = computed(() =>
  dashboardId.value === DRAFT_SENTINEL ? undefined : dashboardId.value,
);

/** 选择器候选：启用中的仪表盘/大屏（kind≠TEMPLATE），按 sortOrder 升序 */
const dashboardOptions = ref<any[]>([]);

function loadDashboardOptions(): Promise<any[]> {
  return fetchListBiDashboards(
    new PaginationQuery({ paging: { page: 1, pageSize: PICKER_PAGE_SIZE } })
  ).then((resp: any) => {
    const rows = (resp.items ?? []).filter(
      (row: any) => row.isEnabled !== false && row.kind !== "TEMPLATE"
    );
    rows.sort(
      (a: any, b: any) =>
        (a.sortOrder ?? Number.MAX_SAFE_INTEGER) -
          (b.sortOrder ?? Number.MAX_SAFE_INTEGER) ||
        (a.name ?? "").localeCompare(b.name ?? "")
    );
    dashboardOptions.value = rows;
    return rows;
  });
}

/** 选择器分组：仪表盘/大屏两组（kind 无行则不出现），末尾模板里另有「本地草稿」项 */
const pickerGroups = computed(() => {
  const groups: { label: string; options: { label: string; value: string }[] }[] = [];
  for (const meta of [
    { kind: "DASHBOARD", label: t("pages.biDashboard.kindDashboard") },
    { kind: "SCREEN", label: t("pages.biDashboard.kindScreen") },
  ]) {
    const rows = dashboardOptions.value.filter(
      (row) => (row.kind ?? "DASHBOARD") === meta.kind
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
  return groups;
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
    rootRef.value.style.background = "";
  }
  void toggleFs();
}

function goDesigner() {
  void router.push({ path: "/bi/designer", query: { id: dashboardId.value } });
}
const dashboardRef = ref<InstanceType<typeof BiDashboard>>();

// env 注入：api 型数据集 resolver（params.path 约定见 bi-resolvers.ts）
provideBiEnv({ resolvers: biResolvers });

onMounted(() => {
  setBiLocale(locale.value.startsWith("zh") ? "zh-CN" : "en-US");
  loadSchema();
  // 带真实 id 直进（预览链接/分享 URL）时不会走 loadSchema 的「无 id」分支，
  // 这里补拉选择器候选；否则下拉只剩「本地草稿」，已选值因无匹配 option 显示为裸 id
  if (realDashboardId.value) {
    loadDashboardOptions().catch((error) => {
      console.error("[bi-dashboard] 拉取仪表盘列表失败", error);
    });
  }
});

// schema：渲染器响应式消费 ref，query 驱动加载
const schema = ref<Partial<BiDashboardSchema>>({});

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
      console.error("[bi-dashboard] 拉取仪表盘失败，改用草稿/演示 schema", error);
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
      console.error("[bi-dashboard] 拉取仪表盘列表失败，改用本地草稿", error);
    }
  }
  loadDraft();
  syncDesignWidth();
}

/** 读本地草稿（与设计器共用隔离键），无稿/脏数据回落演示 schema */
function loadDraft() {
  const saved = localStorage.getItem(biDraftStorageKey());
  if (saved) {
    try {
      schema.value = JSON.parse(saved);
      return;
    } catch (error) {
      console.error("[bi-dashboard] 本地草稿解析失败，改用演示 schema", error);
    }
  }
  schema.value = DEMO_SCHEMA;
}

// 选择器/URL 替换驱动的 id 变化都要重新加载（挂载由 onMounted 调一次，不 immediate 防重复）
watch(dashboardId, () => {
  void loadSchema();
});

function refresh() {
  void dashboardRef.value?.refresh();
}

// ============ 视口填充 ============
// BiDashboard 的 fit=width 只按容器宽等比缩放，高度随内容（8 行网格 ≈ 644 设计px），
// 在宽扁的容器里会缩成半屏高、下方留白。这里按容器宽高比反推设计宽：
// 缩放比 = 容器宽/设计宽，令 内容高×缩放比 = 容器高，即 designWidth = 内容高 × W/H。
// 结果是图表铺满整块可视区（charts 随容器拉伸，不做黑边 letterbox）。
const bodyRef = ref<HTMLElement | null>(null);
const designWidth = ref(1920);
let resizeObserver: ResizeObserver | null = null;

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
  if (!bodyRef.value) return;
  // 容器尺寸变化（窗口缩放 / 侧栏折叠）都要重算设计宽
  resizeObserver = new ResizeObserver(syncDesignWidth);
  resizeObserver.observe(bodyRef.value);
  syncDesignWidth();
});

onBeforeUnmount(() => {
  resizeObserver?.disconnect();
  resizeObserver = null;
});

function onChartClick(event: unknown) {
  console.log("[bi-dashboard] chart click:", event);
}

function buildDemoSchema(): Partial<BiDashboardSchema> {
  const cities = [
    t("pages.biDashboard.demoCityBeijing"),
    t("pages.biDashboard.demoCityShanghai"),
    t("pages.biDashboard.demoCityGuangzhou"),
    t("pages.biDashboard.demoCityShenzhen"),
    t("pages.biDashboard.demoCityHangzhou"),
    t("pages.biDashboard.demoCityChengdu"),
  ];
  const categories = [
    t("pages.biDashboard.demoCatHardware"),
    t("pages.biDashboard.demoCatSoftware"),
    t("pages.biDashboard.demoCatService"),
  ];
  return {
    name: "default",
    linkage: { enabled: true },
    // 不钉主题预设：跟随宿主亮暗（大屏需要钉死时在设计器主题下拉里选预设）
    datasets: [
      {
        id: "ds_month",
        name: t("pages.biDashboard.demoDatasetMonth"),
        type: "static",
        rows: Array.from({ length: 12 }, (_, i) => ({
          month: t("pages.biDashboard.demoMonthLabel", { month: i + 1 }),
          sales: Math.round(80 + Math.sin(i / 2) * 60 + i * 8),
          target: 160,
        })),
      },
      {
        id: "ds_orders",
        name: t("pages.biDashboard.demoDatasetOrders"),
        type: "static",
        rows: Array.from({ length: 48 }, (_, i) => ({
          city: cities[i % 6],
          category: categories[i % 3],
          amount: Math.round(50 + Math.random() * 450),
        })),
      },
    ],
    charts: [
      {
        id: "c_bar",
        title: t("pages.biDashboard.demoChartCityTop6"),
        datasetId: "ds_orders",
        type: "bar",
        x: 0, y: 0, w: 6, h: 4,
        encoding: { dimension: "city", measure: "amount" },
        aggregation: "sum",
        sort: { by: "measure", order: "desc", topN: 6 },
      },
      {
        id: "c_wide",
        title: t("pages.biDashboard.demoChartSalesVsTarget"),
        datasetId: "ds_month",
        type: "bar",
        x: 6, y: 0, w: 6, h: 4,
        encoding: { dimension: "month", measures: ["sales", "target"] },
        style: { showLegend: true },
      },
      {
        id: "c_pie",
        title: t("pages.biDashboard.demoChartCategoryShare"),
        datasetId: "ds_orders",
        type: "donut",
        x: 0, y: 4, w: 6, h: 4,
        encoding: { dimension: "category", measure: "amount" },
        aggregation: "sum",
      },
      {
        id: "c_area",
        title: t("pages.biDashboard.demoChartSalesTrend"),
        datasetId: "ds_month",
        type: "area",
        x: 6, y: 4, w: 6, h: 4,
        encoding: { dimension: "month", measure: "sales" },
      },
    ],
  };
}
const DEMO_SCHEMA: Partial<BiDashboardSchema> = buildDemoSchema();
</script>

<style scoped lang="scss">
.bi-dashboard-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 12px 16px;
  box-sizing: border-box;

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
    color: var(--el-text-color-primary);
  }

  &__picker {
    width: 220px;
    max-width: 320px;
  }

  &:fullscreen {
    background: var(--el-bg-color);
  }

  &__body {
    flex: 1;
    min-height: 0;
    // 断掉"出滚动条→容器变窄→重算设计宽"的反馈环：设计宽已按可视区精确反推
    overflow: hidden;
  }
}
</style>
