import { hexToRgb } from "@go-wind/admin-core";

/**
 * 图表数据色板（docs/design-language.md §4：数据色板 = 主色阶梯 + 语义色）。
 * 与 react 基准端 SourceDonutChart 的扩展调色板保持三端一致：
 * 以主色 #006BE6 为核心的低饱和暗色友好序列（蓝→青→靛→绿→紫→黄→粉→青绿→灰）。
 */
export const CHART_PALETTE = [
  "#006BE6",
  "#22D3EE",
  "#818CF8",
  "#34D399",
  "#A78BFA",
  "#FBBF24",
  "#F472B6",
  "#2DD4BF",
  "#94A3B8",
];

/**
 * 读取运行时 CSS 变量色值（供 ECharts canvas 使用）。
 */
function readCssColor(varName: string, fallback: string): string {
  if (typeof window === "undefined") return fallback;
  return getComputedStyle(document.documentElement).getPropertyValue(varName).trim() || fallback;
}

/**
 * 读取运行时主题主色（--el-color-primary，由 preferences 注入），
 * 跟随用户自选主题色联动，对齐 react 端 LineChart 的 token.colorPrimary 用法。
 */
export function getChartPrimary(fallback = "#006BE6"): string {
  return readCssColor("--el-color-primary", fallback);
}

/**
 * 动态图表系列调色板：首色与语义色随主题 CSS 变量实时联动（docs/design-language.md §4）。
 */
export function getChartPalette(): string[] {
  return [
    getChartPrimary(),
    "#22D3EE",
    "#818CF8",
    readCssColor("--el-color-success", "#57D188"),
    "#A78BFA",
    readCssColor("--el-color-warning", "#EFBD48"),
    "#F472B6",
    "#2DD4BF",
    "#94A3B8",
  ];
}

/**
 * 登录审计等状态饼图的语义色映射（对齐 react SourcePieChart：成功=绿、失败=红、部分=警告）。
 */
export function getChartStatusColor(status?: string): string {
  switch (status) {
    case "SUCCESS":
      return readCssColor("--el-color-success", "#57D188");
    case "FAILED":
      return readCssColor("--el-color-danger", "#FF3860");
    case "PARTIAL":
      return readCssColor("--el-color-warning", "#EFBD48");
    default:
      return "#94A3B8";
  }
}

/** hex → rgba() 字符串，用于图表面积渐变等 α 衍生（docs/design-language.md §2.3） */
export function hexToRgba(hex: string, alpha: number): string {
  const [r, g, b] = hexToRgb(hex);
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

/**
 * 图表轴标签/次要文字色：ECharts 画在 canvas 上，不继承 CSS 变量，
 * 只能在建 option 时读 --el-text-color-secondary（§2.2 次要档，随主题注入）的实际值。
 */
export function getChartSecondaryText(fallback = "#676E7C"): string {
  if (typeof window === "undefined") return fallback;
  return (
    getComputedStyle(document.documentElement).getPropertyValue("--el-text-color-secondary").trim() ||
    fallback
  );
}
