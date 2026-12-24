<script lang="ts" setup>
import { computed } from 'vue';

import { useAntdDesignTokens } from '@vben/hooks';
import { preferences, usePreferences } from '@vben/preferences';

import { App, ConfigProvider, theme } from 'ant-design-vue';

import { antdLocale } from '#/locales';
import { showVueQueryDevtools, TanstackQueryDevtools } from '#/plugins/vue-query';

defineOptions({ name: 'App' });

const { isDark } = usePreferences();
const { tokens } = useAntdDesignTokens();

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
  <ConfigProvider :locale="antdLocale" :theme="tokenTheme">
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

/* §2.3 弹窗域同层（2026-11-08 对齐 react 基准）：antdv Modal 面 = colorBgElevated
   #1C2128，域内原生 Table 的面（全局 = colorBgContainer #111827）在弹窗里成了
   比面深一档的倒置内嵌——随弹窗面同层，仅靠边框区分。
   antdv cssinjs 规则带 :where 前缀零特异度，本条 (0,2,0) 直接压过，无需 !important。
   亮色两态同为白、天然同层，无需规则。 */
html.dark .ant-modal .ant-table {
  background-color: #1c2128;
}

/* §2.3 / §4 表头权威档：暗色 #1F2937 / #F8FAFC；浅色清透冷白 #F4F7FB。 */
html.dark .ant-table-thead > tr > th {
  background-color: #1f2937;
  color: #f8fafc;
}
html:not(.dark) .ant-table-thead > tr > th {
  background-color: #f4f7fb;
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
