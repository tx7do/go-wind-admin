<script lang="ts" setup>
import { computed, watchEffect } from 'vue';

import { useAntdDesignTokens } from '@vben/hooks';
import { preferences, usePreferences } from '@vben/preferences';

import { App, ConfigProvider, theme } from 'ant-design-vue';

import { useDirection } from '#/composables/use-direction';
import { antdLocale } from '#/locales';
import { showVueQueryDevtools, TanstackQueryDevtools } from '#/plugins/vue-query';

defineOptions({ name: 'App' });

const { isDark } = usePreferences();
const { tokens } = useAntdDesignTokens();
const { direction } = useDirection();

watchEffect(() => {
  if (typeof document !== 'undefined') {
    document.documentElement.setAttribute('dir', direction.value);
  }
});

const tokenTheme = computed(() => {
  const algorithm = isDark.value
    ? [theme.darkAlgorithm]
    : [theme.defaultAlgorithm];

  // antd 紧凑模式算法
  if (preferences.app.compact) {
    algorithm.push(theme.compactAlgorithm);
  }

  return {
    algorithm,
    token: tokens,
    components: {
      Drawer: {
        // 抽屉按 §2.3 属 L1 表面（#111827），不是浮层（#1C2128）；
        // 全局 colorBgElevated 取的是 --popover，单独把 Drawer 拨回 --card
        colorBgElevated: tokens.colorBgContainer,
      },
      // §2.3 表头权威档 #1F2937 的落地走文件底部 <style> 的 CSS 规则：antdv 4.2.6 的
      // 组件 token 合并不吃 headerBg/headerColor（react antd v5 键名）也不吃
      // tableHeaderBg/tableHeaderTextColor（内部名，实测两版都静默落空），CSS 直写。
    },
  };
});
</script>

<template>
  <ConfigProvider :direction="direction" :locale="antdLocale" :theme="tokenTheme">
    <App>
      <RouterView />
    </App>
    <!-- Vue Query Devtools（仅开发环境）：用显式开关而非 isDev 判断——
         VITE_QUERY_DEVTOOLS=false 时组件值为 null，模板条件若仍为真会 createVNode(null) 告警 -->
    <TanstackQueryDevtools v-if="showVueQueryDevtools" />
  </ConfigProvider>
</template>

<style>
/* ========== 2026-12-08 全站去灰提亮令牌覆写（docs/design-language.md §2.1/§2.2/§4） ==========
   本组件在 bootstrap.ts 中晚于 @vben/styles 与 @vben/styles/antd 挂载，此处全局样式在不触碰
   @go-wind/admin-vben 抽离基座包的前提下，将浅色画布、冷调微边、OKLCH 高饱和语义文字与页签交互
   统一对齐至 react 基准。 */
html:not(.dark) {
  /* §2.2 清透冷瓷白画布 #F7F9FC + 冷调微边 #E5EAF2（告别水泥灰感） */
  --background-deep: 216 45.5% 97.8%;
  --border: 217 32% 92.4%;
}

:root {
  /* §2.1 OKLCH 高饱和宝石深色锚点插值（白底与浅色标签软底均 ≥ 4.8:1，告别 sRGB 混黑发灰发褐） */
  --gowind-primary-text: color-mix(in oklch, hsl(var(--primary)) 92%, #002b66);
  --gowind-success-text: color-mix(in oklch, hsl(var(--success)) 30%, #046c4e);
  --gowind-warning-text: color-mix(in oklch, hsl(var(--warning)) 20%, #a84900);
  --gowind-danger-text: color-mix(in oklch, hsl(var(--destructive)) 45%, #b80d34);
  --metric-blue: var(--gowind-primary-text);
}

html.dark {
  --gowind-primary-text: color-mix(in oklch, hsl(var(--primary)) 76%, #ffffff);
  --gowind-success-text: color-mix(in oklch, hsl(var(--success)) 92%, #ffffff);
  --gowind-warning-text: color-mix(in oklch, hsl(var(--warning)) 92%, #ffffff);
  --gowind-danger-text: color-mix(in oklch, hsl(var(--destructive)) 88%, #ffffff);
}

/* 枚举色相标签浅色前景去灰提亮（对齐 react semantic-text.css） */
html:not(.dark) .ant-tag.ant-tag-gold {
  color: #a35e00 !important;
}
html:not(.dark) .ant-tag.ant-tag-green {
  color: #1d7a06 !important;
}
html:not(.dark) .ant-tag.ant-tag-cyan {
  color: #006d75 !important;
}
html:not(.dark) .ant-tag.ant-tag-orange {
  color: #ad4e00 !important;
}

/* 亮色模式：Segmented 轨道底色与描边（对齐 vue-element，避免在浅灰卡片上发虚） */
html:not(.dark) .ant-segmented {
  background-color: #eef2f6 !important;
  border: 1px solid #d9e2ec !important;
  border-radius: 8px !important;
  padding: 2px !important;
}
html:not(.dark) .ant-segmented .ant-segmented-item,
html:not(.dark) .ant-segmented .ant-segmented-thumb {
  border-radius: 6px !important;
}
html:not(.dark) .ant-segmented .ant-segmented-item {
  color: #475569 !important;
}
html:not(.dark) .ant-segmented .ant-segmented-item:hover:not(.ant-segmented-item-selected):not(.ant-segmented-item-disabled) {
  color: #0f172a !important;
}
html:not(.dark) .ant-segmented .ant-segmented-item-selected,
html:not(.dark) .ant-segmented .ant-segmented-thumb {
  background-color: #ffffff !important;
  color: #0f172a !important;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.08), 0 0 0 1px rgba(15, 23, 42, 0.04) !important;
}

/* Chrome 页签去灰微光（§4：浅色激活 12% 主色、悬停 6% 主色；暗色激活 18% 主色 + #161F30 深蓝微光） */
html:not(.dark) .tabs-chrome .tabs-chrome__item.is-active .tabs-chrome__background-content {
  background-color: hsl(var(--primary) / 12%);
}
html:not(.dark) .tabs-chrome .tabs-chrome__item.is-active .tabs-chrome__background-before,
html:not(.dark) .tabs-chrome .tabs-chrome__item.is-active .tabs-chrome__background-after {
  fill: hsl(var(--primary) / 12%);
}
html:not(.dark)
  .tabs-chrome
  .tabs-chrome__item:not(.dragging):hover:not(.is-active)
  .tabs-chrome__background
  .tabs-chrome__background-content {
  background-color: hsl(var(--primary) / 6%);
}
html.dark .tabs-chrome .tabs-chrome__item.is-active .tabs-chrome__background-content {
  background-color: color-mix(in srgb, hsl(var(--primary)) 18%, #161f30);
}
html.dark .tabs-chrome .tabs-chrome__item.is-active .tabs-chrome__background-before,
html.dark .tabs-chrome .tabs-chrome__item.is-active .tabs-chrome__background-after {
  fill: color-mix(in srgb, hsl(var(--primary)) 18%, #161f30);
}

/* ========== Modal 全局结构与外观（对齐 react pro-components-dark.css） ==========
   亮/暗双主题统一 header/footer 分割线、12px 圆角与关闭按钮 focus-ring 清理；
   暗色统一冷海蓝 #111827 + #263349 边，弹窗域内嵌表格随面同层。 */
.ant-modal .ant-modal-container,
.ant-modal .ant-modal-content {
  border-radius: 12px !important;
  padding: 0 !important;
  overflow: hidden;
}
.ant-modal .ant-modal-header {
  margin-bottom: 0 !important;
  padding: 16px 24px !important;
  border-bottom: 1px solid hsl(var(--border));
}
.ant-modal .ant-modal-body {
  padding: 20px 24px !important;
}
.ant-modal .ant-modal-footer {
  margin-top: 0 !important;
  padding: 12px 24px !important;
  border-top: 1px solid hsl(var(--border));
}
.ant-modal .ant-modal-close {
  top: 12px !important;
  inset-inline-end: 14px !important;
  width: 32px !important;
  height: 32px !important;
  border-radius: 8px !important;
  outline: none !important;
  box-shadow: none !important;
}
.ant-modal .ant-modal-close:focus {
  outline: none !important;
  box-shadow: none !important;
}
.ant-modal .ant-modal-close:focus-visible {
  outline: 1px solid rgba(148, 163, 184, 0.35) !important;
  outline-offset: 0 !important;
}
html.dark .ant-modal .ant-modal-container,
html.dark .ant-modal .ant-modal-content {
  background-color: #111827 !important;
  border: 1px solid #263349 !important;
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.55) !important;
}
html.dark .ant-modal .ant-modal-header {
  background-color: #111827 !important;
  border-bottom-color: #263349 !important;
}
html.dark .ant-modal .ant-modal-footer {
  background-color: #111827 !important;
  border-top-color: #263349 !important;
}
html.dark .ant-modal .ant-modal-close {
  color: #94a3b8 !important;
}
html.dark .ant-modal .ant-modal-close:hover {
  background-color: rgba(148, 163, 184, 0.14) !important;
  color: #f8fafc !important;
}
html.dark .ant-modal .ant-table,
html.dark .ant-modal .ant-table-placeholder {
  background-color: #111827 !important;
}

/* 暗黑模式：Segmented 层次与选中态优化（轻柔半透明轨道，融入卡片底色） */
html.dark {
  --gowind-surface-subtle: rgba(255, 255, 255, 0.04);
  --gowind-surface-subtle-hover: rgba(255, 255, 255, 0.07);
  --gowind-border-subtle: rgba(255, 255, 255, 0.08);
}
html.dark .ant-segmented {
  background-color: rgba(255, 255, 255, 0.04) !important;
  border: 1px solid rgba(255, 255, 255, 0.06) !important;
  border-radius: 8px !important;
  padding: 2px !important;
  box-shadow: none !important;
}
html.dark .ant-segmented .ant-segmented-item,
html.dark .ant-segmented .ant-segmented-thumb {
  border-radius: 6px !important;
}
html.dark .ant-segmented .ant-segmented-item {
  color: #94a3b8 !important;
}
html.dark .ant-segmented .ant-segmented-item:hover:not(.ant-segmented-item-selected):not(.ant-segmented-item-disabled) {
  color: #e2e8f0 !important;
}
html.dark .ant-segmented .ant-segmented-item-selected,
html.dark .ant-segmented .ant-segmented-thumb {
  background-color: #1e2d45 !important;
  color: #f8fafc !important;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.08) !important;
}

/* §2.3 / §4 表头权威档：暗色 #1F2937 / #F8FAFC；浅色清透冷白 #F4F7FB。 */
html.dark .ant-table-thead > tr > th {
  background-color: #1f2937;
  color: #f8fafc;
}
html:not(.dark) .ant-table-thead > tr > th {
  background-color: #f4f7fb;
}

/* 暗黑模式空态：统一冷蓝灰描边与微浮起面色，消除默认暗灰插画与卡片糊成一片 */
html.dark .ant-empty-description {
  color: #8b949e;
  font-size: 13px;
  letter-spacing: 0.02em;
}
html.dark .ant-empty-image {
  opacity: 0.95;
  margin-bottom: 8px;
}
html.dark .ant-empty-image svg {
  filter: drop-shadow(0 6px 14px rgba(0, 107, 230, 0.12));
}
html.dark .ant-empty-image svg ellipse {
  fill: rgba(148, 163, 184, 0.1) !important;
}
html.dark .ant-empty-image svg g {
  stroke: #4b5e7a !important;
}
html.dark .ant-empty-image svg g path:last-child {
  fill: #1a263a !important;
}

/* ========== §2.3 输入控件微浮起（2026-12-26 晚，三端同步） ==========
   暗色输入框：微浮起冷灰蓝底 #161F30 + 冷蓝灰实色边 #263349（hover #3B4C66），focus 主色，
   校验错误红边。原 #0B0F19 凹槽底嵌在 #111827 卡片上发黑“挖洞”。
   1) shadcn 系（VbenInput/Select/Textarea 等）：边走 --input、底写 bg-background——
      --input 直接改档（顺带 outline 按钮/toggle 的边一并转冷蓝灰）；底只能按 .border-input
      元素单独覆盖，不动全局 --background。
   2) antdv 系：常态/hover 规则全部用 :not() 避开 focused / status-* / disabled，
      让 antd 自己的聚焦主色边与错误红边照常生效（不用 !important，cssinjs 是 :where 低权重）。 */
html.dark {
  --input: 218deg 32% 22%;
}

html.dark input.border-input:not([type='checkbox']):not([type='radio']),
html.dark textarea.border-input,
html.dark button.border-input[role='combobox'] {
  background-color: #161f30;
}
html.dark input.border-input:not([type='checkbox']):not([type='radio']):not(:focus):hover,
html.dark textarea.border-input:not(:focus):hover,
html.dark button.border-input[role='combobox']:not(:focus):hover {
  border-color: #3b4c66;
}
html.dark .border-input[aria-invalid='true'] {
  border-color: hsl(var(--destructive));
}

html.dark .ant-input-affix-wrapper:not(.ant-input-affix-wrapper-disabled):not(.ant-input-affix-wrapper-borderless),
html.dark .ant-input:not(.ant-input-affix-wrapper .ant-input):not(.ant-input-disabled):not(.ant-input-borderless),
html.dark .ant-input-number:not(.ant-input-number-disabled):not(.ant-input-number-borderless),
html.dark .ant-picker:not(.ant-picker-disabled):not(.ant-picker-borderless),
html.dark
  .ant-select:not(.ant-select-disabled):not(.ant-select-customize-input):not(.ant-select-borderless)
  .ant-select-selector {
  background-color: #161f30;
}

/* 消除 affix-wrapper / InputNumber / DatePicker 内层原生 input 的深色底矩形（双层套框穿帮） */
html.dark .ant-input-affix-wrapper > input.ant-input,
html.dark .ant-input-affix-wrapper > textarea.ant-input,
html.dark .ant-input-number-input,
html.dark .ant-picker-input > input {
  background-color: transparent !important;
  border: none !important;
  box-shadow: none !important;
}

/* 暗黑模式全局表单标签对齐 §2.3 #DCE3ED（防止误染绿色或对比度异常） */
html.dark form label:not([class*='text-destructive']):not([class*='text-danger']),
html.dark .ant-form-item-label > label {
  color: #dce3ed;
}

html.dark .ant-input-affix-wrapper:not(.ant-input-affix-wrapper-disabled):not(.ant-input-affix-wrapper-focused):not(.ant-input-affix-wrapper-status-error):not(.ant-input-affix-wrapper-status-warning),
html.dark .ant-input:not(.ant-input-affix-wrapper .ant-input):not(.ant-input-disabled):not(:focus):not(.ant-input-status-error):not(.ant-input-status-warning),
html.dark .ant-input-number:not(.ant-input-number-disabled):not(.ant-input-number-focused):not(.ant-input-number-status-error):not(.ant-input-number-status-warning),
html.dark .ant-picker:not(.ant-picker-disabled):not(.ant-picker-focused):not(.ant-picker-status-error):not(.ant-picker-status-warning),
html.dark
  .ant-select:not(.ant-select-disabled):not(.ant-select-customize-input):not(.ant-select-focused):not(.ant-select-status-error):not(.ant-select-status-warning)
  .ant-select-selector {
  border-color: #263349;
}

html.dark .ant-input-affix-wrapper:not(.ant-input-affix-wrapper-disabled):not(.ant-input-affix-wrapper-focused):not(.ant-input-affix-wrapper-status-error):not(.ant-input-affix-wrapper-status-warning):hover,
html.dark .ant-input:not(.ant-input-affix-wrapper .ant-input):not(.ant-input-disabled):not(:focus):not(.ant-input-status-error):not(.ant-input-status-warning):hover,
html.dark .ant-input-number:not(.ant-input-number-disabled):not(.ant-input-number-focused):not(.ant-input-number-status-error):not(.ant-input-number-status-warning):hover,
html.dark .ant-picker:not(.ant-picker-disabled):not(.ant-picker-focused):not(.ant-picker-status-error):not(.ant-picker-status-warning):hover,
html.dark
  .ant-select:not(.ant-select-disabled):not(.ant-select-customize-input):not(.ant-select-focused):not(.ant-select-status-error):not(.ant-select-status-warning):hover
  .ant-select-selector {
  border-color: #3b4c66;
}

/* 暗黑模式复选框/树复选框（ant-design-vue 4.x 本体在 -inner）：提亮未勾选边框 */
html.dark .ant-checkbox-inner,
html.dark .ant-tree-checkbox-inner {
  background-color: #161f30;
  border-color: #475569;
}

html.dark .ant-checkbox-wrapper:hover .ant-checkbox-inner,
html.dark .ant-checkbox:hover .ant-checkbox-inner,
html.dark .ant-tree-checkbox:hover .ant-tree-checkbox-inner {
  border-color: hsl(var(--primary));
}

html.dark .ant-checkbox-checked .ant-checkbox-inner,
html.dark .ant-tree-checkbox-checked .ant-tree-checkbox-inner {
  background-color: hsl(var(--primary));
  border-color: hsl(var(--primary));
}

/* 暗黑模式分段单选按钮（对齐 react / vue-element） */
html.dark .ant-radio-button-wrapper:not(.ant-radio-button-wrapper-checked) {
  background-color: #161f30;
  border-color: #263349;
  color: #94a3b8;
}

html.dark .ant-radio-button-wrapper:not(.ant-radio-button-wrapper-checked):hover {
  color: #e2e8f0;
}

/* 暗黑模式富文本编辑器（TipTap）：统一冷调深蓝 + 去掉原生颜色选择器刺眼白框 */
html.dark .tiptap-editor-wrapper.tiptap-editor-dark {
  --tte-bg-primary: #0f172a !important;
  --tte-bg-secondary: #161f30 !important;
  --tte-bg-tertiary: #1e293b !important;
  --tte-toolbar-bg: #161f30 !important;
  --tte-statusbar-bg: #161f30 !important;
  --tte-border-primary: #263349 !important;
  --tte-border-secondary: #1e293b !important;
  --tte-toolbar-btn-hover: #223047 !important;
}

html.dark .tiptap-editor-dark .toolbar-color-picker {
  background-color: #161f30 !important;
  border: 1px solid #334155 !important;
  border-radius: 4px !important;
  padding: 2px !important;
  appearance: none;
  -webkit-appearance: none;
}

html.dark .tiptap-editor-dark .toolbar-color-picker:hover {
  border-color: hsl(var(--primary)) !important;
}

html.dark .tiptap-editor-dark .toolbar-color-picker::-webkit-color-swatch-wrapper {
  padding: 0;
}

html.dark .tiptap-editor-dark .toolbar-color-picker::-webkit-color-swatch {
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 2px;
}

/* ========== 暗黑模式：Monaco 代码编辑器冷海蓝主题覆写（对齐 react pro-components-dark.css） ========== */
html.dark .monaco-editor,
html.dark .monaco-editor-background,
html.dark .monaco-editor .inputarea.ime-input,
html.dark .monaco-editor .margin,
html.dark .monaco-editor .minimap,
html.dark .monaco-editor .minimap-shadow-visible {
  background-color: #111827 !important;
  --vscode-editor-background: #111827 !important;
  --vscode-editorGutter-background: #111827 !important;
}

html.dark .monaco-editor .margin {
  border-right: 1px solid #1e2a3f;
}

html.dark .monaco-editor .view-overlays .current-line {
  background-color: rgba(59, 130, 246, 0.08) !important;
  border-color: rgba(59, 130, 246, 0.14) !important;
}

html.dark .monaco-editor .margin-view-overlays .current-line-margin {
  background-color: rgba(59, 130, 246, 0.1) !important;
  border: none !important;
}

html.dark .monaco-editor .line-numbers {
  color: #64748b !important;
}

html.dark .monaco-editor .line-numbers.active-line-number {
  color: #cbd5e1 !important;
}

html.dark .monaco-scrollable-element > .scrollbar > .slider {
  background: rgba(148, 163, 184, 0.25) !important;
  border-radius: 9999px !important;
}

html.dark .monaco-scrollable-element > .scrollbar > .slider:hover {
  background: rgba(148, 163, 184, 0.45) !important;
}

html.dark .monaco-editor .decorationsOverviewRuler,
html.dark .monaco-editor .overview-ruler {
  background-color: transparent !important;
}

/* 暗黑模式 shadcn 浮层（DropdownMenu / Popover / HoverCard / Select 等）：
   基座包 --popover 默认 #1C2128（215deg 17.65% 13.33%，偏炭灰），与冷海蓝 #111827 顶栏割裂；
   调为与微浮起输入框同色的 #161F30，比顶栏略浮起半档且保持冷蓝调统一。
   选择器带 [data-theme] 以压过基座包 .dark[data-theme='default'] 的权重。 */
html.dark,
html.dark[data-theme='default'],
html.dark[data-theme='custom'] {
  --popover: 219.23deg 37.14% 13.73%;
}

/* 暗黑模式 Popover：统一冷海蓝表面 + 细边框 + 同色箭头（消除暖灰发闷） */
html.dark .ant-popover .ant-popover-inner {
  background-color: #111827 !important;
  border: 1px solid #263349 !important;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.45) !important;
}
html.dark .ant-popover .ant-popover-arrow::before,
html.dark .ant-popover .ant-popover-arrow::after {
  background-color: #111827 !important;
}
html.dark .ant-popover .ant-popover-title {
  color: #f8fafc !important;
  border-bottom-color: #1e2a3f !important;
}

/* 暗黑模式 Notification / Message：静态调用脱离 ConfigProvider 时默认文字为黑，
   此处统一冷海蓝表面 + 细边框 + 高对比浅色文字 */
html.dark .ant-notification .ant-notification-notice {
  background-color: #161f30 !important;
  border: 1px solid #263349 !important;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.5) !important;
}
html.dark .ant-notification .ant-notification-notice-message {
  color: #f8fafc !important;
}
html.dark .ant-notification .ant-notification-notice-description {
  color: #cbd5e1 !important;
}
html.dark .ant-notification .ant-notification-notice-close {
  color: #94a3b8 !important;
}
html.dark .ant-notification .ant-notification-notice-close:hover {
  color: #f8fafc !important;
  background-color: rgba(148, 163, 184, 0.14) !important;
}
html.dark .ant-message .ant-message-notice-content {
  background-color: #161f30 !important;
  border: 1px solid #263349 !important;
  color: #f8fafc !important;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.5) !important;
}

/* RTL 隔离区：代码/编辑器/URL/邮箱/显式标记的画布容器保持 LTR */
[dir='rtl'] pre,
[dir='rtl'] code,
[dir='rtl'] kbd,
[dir='rtl'] samp,
[dir='rtl'] .monaco-editor,
[dir='rtl'] .cm-editor,
[dir='rtl'] [data-ltr='true'],
[dir='rtl'] input[type='url'],
[dir='rtl'] input[type='email'] {
  direction: ltr;
  unicode-bidi: isolate;
}

/* @go-wind/admin-vben 的密码框眼睛按钮和复选框标签使用了物理方向类（right-0/pr-3、ml-2），
   RTL 下会导致眼睛图标盖住文字、复选框标签贴边；在宿主层镜像修正，无需改 node_modules。 */
[dir='rtl'] .relative > input ~ .absolute.right-0.pr-3 {
  right: auto;
  left: 0;
  padding-right: 0;
  padding-left: 0.75rem;
}

[dir='rtl'] .relative:has(> .absolute.right-0.pr-3) > input {
  padding-left: 2.25rem;
}

[dir='rtl'] .flex.items-center > button[role='checkbox'] + label.ml-2 {
  margin-left: 0;
  margin-right: 0.5rem;
}

@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.01ms !important;
    scroll-behavior: auto !important;
  }
}
</style>
