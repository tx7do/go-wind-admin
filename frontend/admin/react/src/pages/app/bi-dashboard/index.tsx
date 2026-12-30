import "@go-wind/bi-react/style.css";
import { useEffect, useMemo, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Button, Select, Tooltip } from 'antd';
import {
  FullscreenExitOutlined,
  FullscreenOutlined,
} from '@ant-design/icons';
import { BiProvider, BiDashboard } from '@go-wind/bi-react';
import { layoutCharts } from '@go-wind/bi-core';
import type { BiDashboardSchema } from '@go-wind/bi-core';
import type { biservicev1_BiDashboard as BiDashboardRow } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { apiClient } from '@/api/client';
import { useI18n } from '@go-wind/admin-react';
import { usePageFullscreen } from '@go-wind/admin-react';
import { fetchListBiDashboards } from '@/api/hooks/bi-dashboard';
import { biDraftStorageKey } from '@/utils/bi-draft';
import { biResolvers } from '@/utils/bi-resolvers';

/** 草稿视图哨兵：?id=draft 显式看本地草稿（无 id 会被「自动加载默认大屏」接管） */
const DRAFT_SENTINEL = "draft";
/** 选择器选项数量上限：单租户仪表盘数量级小，一页拉全 */
const PICKER_PAGE_SIZE = 200;

function buildDemoSchema(t: (key: string, opts?: Record<string, any>) => string): Partial<BiDashboardSchema> {
  const cities = [
    t('demoCityBeijing'),
    t('demoCityShanghai'),
    t('demoCityGuangzhou'),
    t('demoCityShenzhen'),
    t('demoCityHangzhou'),
    t('demoCityChengdu'),
  ];
  const categories = [
    t('demoCatHardware'),
    t('demoCatSoftware'),
    t('demoCatService'),
  ];
  return {
    name: "default",
    linkage: { enabled: true },
    // 不钉主题预设：跟随宿主亮暗（大屏需要钉死时在设计器主题下拉里选预设）
    datasets: [
      {
        id: "ds_month",
        name: t('demoDatasetMonth'),
        type: "static",
        rows: Array.from({ length: 12 }, (_, i) => ({
          month: t('demoMonthLabel', { month: i + 1 }),
          sales: Math.round(80 + Math.sin(i / 2) * 60 + i * 8),
          target: 160,
        })),
      },
      {
        id: "ds_orders",
        name: t('demoDatasetOrders'),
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
        id: "c_bar", title: t('demoChartCityTop6'), datasetId: "ds_orders", type: "bar",
        x: 0, y: 0, w: 6, h: 4,
        encoding: { dimension: "city", measure: "amount" },
        aggregation: "sum", sort: { by: "measure", order: "desc", topN: 6 },
      },
      {
        id: "c_wide", title: t('demoChartSalesVsTarget'), datasetId: "ds_month", type: "bar",
        x: 6, y: 0, w: 6, h: 4,
        encoding: { dimension: "month", measures: ["sales", "target"] },
        style: { showLegend: true },
      },
      {
        id: "c_pie", title: t('demoChartCategoryShare'), datasetId: "ds_orders", type: "donut",
        x: 0, y: 4, w: 6, h: 4,
        encoding: { dimension: "category", measure: "amount" }, aggregation: "sum",
      },
      {
        id: "c_area", title: t('demoChartSalesTrend'), datasetId: "ds_month", type: "area",
        x: 6, y: 4, w: 6, h: 4,
        encoding: { dimension: "month", measure: "sales" },
      },
    ] as BiDashboardSchema["charts"],
  };
}

/** 内容高度（设计单位）：直接复用渲染器的布局函数，避免公式重复走样 */
function contentHeightOf(value: Partial<BiDashboardSchema>): number {
  return layoutCharts(value.charts ?? [], value.grid, 1920).height;
}

export default function BiDashboardPage() {
  const { t } = useI18n('biDashboard');
  // schema 来源优先级：?id=N 后端行 > ?id=draft 本地草稿（设计器无 id 落盘）> 内置演示。
  // 无 id（菜单默认进入）自动加载 sortOrder 最小的启用仪表盘（replace ?id=N），
  // 没有启用行时回落本地草稿/演示；工具条选择器可在各仪表盘/大屏/草稿间切换。
  const [searchParams, setSearchParams] = useSearchParams();
  const idParam = searchParams.get('id');
  // id 为 uint64（proto3 JSON 下是字符串），路由参数本就是字符串，直接透传；
  // 'draft' 是哨兵值（显式看本地草稿），不是真实 id
  const dashboardId = idParam ?? undefined;
  const isDraftView = dashboardId === DRAFT_SENTINEL;
  const realDashboardId = isDraftView ? undefined : dashboardId;

  const [schema, setSchema] = useState<Partial<BiDashboardSchema>>(() => buildDemoSchema(t));
  /** 选择器候选：启用中的仪表盘/大屏（kind≠TEMPLATE），按 sortOrder 升序 */
  const [dashboardOptions, setDashboardOptions] = useState<BiDashboardRow[]>([]);

  /** 拉选择器候选列表并按启用/种类过滤、sortOrder 排序（可见性与管理页一致：租户内全部） */
  function loadDashboardOptions(): Promise<BiDashboardRow[]> {
    return fetchListBiDashboards(
      new PaginationQuery({ paging: { page: 1, pageSize: PICKER_PAGE_SIZE } }),
    ).then((resp) => {
      const rows = (resp.items ?? []).filter(
        (row) => row.isEnabled !== false && row.kind !== 'TEMPLATE',
      );
      rows.sort(
        (a, b) =>
          (a.sortOrder ?? Number.MAX_SAFE_INTEGER) - (b.sortOrder ?? Number.MAX_SAFE_INTEGER) ||
          (a.name ?? '').localeCompare(b.name ?? ''),
      );
      setDashboardOptions(rows);
      return rows;
    });
  }

  /** 读本地草稿（与设计器共用隔离键），失败回落演示 schema */
  function loadDraft() {
    const saved = localStorage.getItem(biDraftStorageKey());
    if (saved) {
      try {
        setSchema(JSON.parse(saved));
      } catch (error) {
        // 脏数据不阻塞页面：记原始错误，继续用演示 schema
        console.error("[bi-dashboard] 本地 schema 解析失败，改用演示 schema", error);
      }
    }
  }

  useEffect(() => {
    if (realDashboardId) {
      // 后端行：拉 payload
      apiClient.biDashboardService
        .Get({ id: realDashboardId })
        .then((row) => {
          if (row.payload) {
            try {
              setSchema(JSON.parse(row.payload));
            } catch (error) {
              console.error('[bi-dashboard] 服务端 payload 解析失败，改用演示 schema', error);
            }
          }
        })
        .catch((error: unknown) => {
          console.error('[bi-dashboard] 拉取仪表盘失败，改用演示 schema', error);
        });
      return;
    }
    if (dashboardId === undefined) {
      // 无 id（菜单默认进入）：默认大屏 = sortOrder 最小的启用仪表盘，replace 落 ?id= 保持 URL 与内容一致；
      // 没有任何启用仪表盘时回落本地草稿/演示（兼容设计器无 id 草稿链路）
      loadDashboardOptions()
        .then((rows) => {
          const first = rows[0];
          if (first?.id !== undefined) {
            setSearchParams({ id: String(first.id) }, { replace: true });
          } else {
            loadDraft();
          }
        })
        .catch((error: unknown) => {
          console.error('[bi-dashboard] 拉取仪表盘列表失败，改用本地草稿', error);
          loadDraft();
        });
      return;
    }
    loadDraft();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [dashboardId]);

  // 选择器候选：带真实 id 直进（预览链接/分享 URL）时在此加载；无 id 落地由上面 effect 顺带填充
  useEffect(() => {
    if (realDashboardId) {
      loadDashboardOptions().catch((error: unknown) =>
        console.error('[bi-dashboard] 拉取仪表盘列表失败', error),
      );
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // 视口填充：BiDashboard 的 fit=width 只按容器宽等比缩放，高度随内容（8 行 ≈ 644 设计px），
  // 容器偏矮时会缩成半屏、下方留白。按容器宽高比反推设计宽：
  // 缩放比 = 容器宽/设计宽，令 内容高×缩放比 = 容器高 → designWidth = 内容高 × W/H。
  const bodyRef = useRef<HTMLDivElement | null>(null);
  const [designWidth, setDesignWidth] = useState(1920);

  useEffect(() => {
    const el = bodyRef.current;
    if (!el) return;
    const sync = () => {
      const width = el.clientWidth;
      // 留 2px 余量，避免取整误差把内容顶出滚动条
      const height = el.clientHeight - 2;
      const contentHeight = contentHeightOf(schema);
      if (width <= 0 || height <= 0 || contentHeight <= 0) return;
      setDesignWidth(
        Math.min(3840, Math.max(960, Math.round((contentHeight * width) / height))),
      );
    };
    const observer = new ResizeObserver(sync);
    observer.observe(el);
    sync();
    return () => observer.disconnect();
  }, [schema]);

  const { rootRef, isFullscreen, toggle } = usePageFullscreen<HTMLDivElement>();

  /** 选择器：按种类分组（仪表盘/大屏），末尾加「本地草稿」项 */
  const pickerOptions = useMemo(() => {
    const groups: { label: string; title?: string; options: { label: string; value: string }[] }[] = [];
    for (const meta of [
      { kind: 'DASHBOARD', label: t('kindDashboard') },
      { kind: 'SCREEN', label: t('kindScreen') },
    ]) {
      const rows = dashboardOptions.filter((row) => (row.kind ?? 'DASHBOARD') === meta.kind);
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
      { label: t('localDraft'), options: [{ label: t('localDraft'), value: DRAFT_SENTINEL }] },
    ];
  }, [dashboardOptions, t]);

  return (
    <div
      ref={rootRef}
      style={{
        height: '100%',
        padding: '12px 16px',
        boxSizing: 'border-box',
        display: 'flex',
        flexDirection: 'column',
      }}
    >
      {/* 工具条：编辑目标 + 切换仪表盘 + 全屏（进入时由 hook 补页面底色） */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, flexShrink: 0, paddingBottom: 8 }}>
        <span style={{ fontSize: 15, fontWeight: 600 }}>{t('dashboardTitle')}</span>
        <Select
          size="small"
          style={{ minWidth: 200, maxWidth: 320 }}
          placeholder={t('selectDashboard')}
          value={dashboardId ?? DRAFT_SENTINEL}
          options={pickerOptions}
          onChange={(value: string) => {
            // draft 哨兵保持显式 ?id=draft：与「无 id 自动加载默认大屏」互不侵占
            setSearchParams({ id: value }, { replace: true });
          }}
        />
        <span style={{ flex: 1 }} />
        {realDashboardId && (
          <Button
            size="small"
            onClick={() => {
              window.location.href = `/bi/designer?id=${realDashboardId}`;
            }}
          >
            {t('editInDesigner')}
          </Button>
        )}
        <Tooltip title={isFullscreen ? t('exitFullscreen') : t('fullscreen')}>
          <Button
            size="small"
            icon={isFullscreen ? <FullscreenExitOutlined /> : <FullscreenOutlined />}
            onClick={toggle}
          />
        </Tooltip>
      </div>

      {/* overflow:hidden 断掉"出滚动条→容器变窄→重算"的反馈环：设计宽已按可视区精确反推 */}
      <div ref={bodyRef} style={{ flex: 1, minHeight: 0, overflow: 'hidden' }}>
        {/* resolvers：api 型数据集宿主取数（params.path 约定见 utils/bi-resolvers.ts） */}
        <BiProvider env={{ emptyText: t('emptyText', { defaultValue: 'No data' }), resolvers: biResolvers }}>
          <BiDashboard schema={schema} view={{ designWidth, fit: 'width' }} />
        </BiProvider>
      </div>
    </div>
  );
}
