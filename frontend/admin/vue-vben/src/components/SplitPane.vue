<script lang="ts" setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

import { ColPage, Page } from '@vben/common-ui';

defineOptions({ name: 'SplitPane' });

/**
 * 三端统一的堆叠闸（权威值与推导见 docs/design-language.md §4）。
 *
 * 判据取「右栏按声明比例分到的宽度」而不是视口宽：各端 chrome（react/vben 侧栏 224 + 内容内边距、
 * ele 侧栏 210 + 边距）不同且侧栏可折叠/全屏，分栏比例又每页不同（55% / 60% / 75%），
 * 只有栏位的绝对宽度是三端同一的量。
 */
const RIGHT_PANE_MIN_WIDTH = 720;

/** 堆叠模式下每栏最小高度（px），与 ele 端 ProSplitter 同值 */
const MIN_PANEL_HEIGHT = 480;

// ColPage 的 left slot 透传折叠句柄（leftCollapsible 开启时页面据此渲染折叠按钮）；
// ColPage 自身的 slot 类型是 {}，这里声明本组件对外契约，页面才能解构 collapse
defineSlots<{
  left?: (slotProps: { collapse?: () => void; expand?: () => void }) => unknown;
  default?: () => unknown;
}>();

const props = withDefaults(
  defineProps<{
    autoContentHeight?: boolean;
    leftCollapsedWidth?: number;
    leftCollapsible?: boolean;
    leftMaxWidth?: number;
    leftMinWidth?: number;
    leftWidth?: number;
    minPanelHeight?: number;
    rightCollapsedWidth?: number;
    rightCollapsible?: boolean;
    rightMaxWidth?: number;
    rightMinWidth?: number;
    rightWidth?: number;
    resizable?: boolean;
    splitHandle?: boolean;
    splitLine?: boolean;
    /** 右栏分配宽低于该值时改为上下堆叠 */
    stackBelowPaneWidth?: number;
  }>(),
  {
    autoContentHeight: false,
    leftCollapsedWidth: 0,
    leftCollapsible: false,
    leftMaxWidth: undefined,
    leftMinWidth: undefined,
    leftWidth: 30,
    minPanelHeight: MIN_PANEL_HEIGHT,
    rightCollapsedWidth: 0,
    rightCollapsible: false,
    rightMaxWidth: undefined,
    rightMinWidth: undefined,
    rightWidth: 70,
    resizable: true,
    splitHandle: true,
    splitLine: false,
    stackBelowPaneWidth: RIGHT_PANE_MIN_WIDTH,
  },
);

const hostRef = ref<HTMLDivElement | null>(null);
const containerWidth = ref(0);

const stacked = computed(
  () =>
    containerWidth.value > 0 &&
    containerWidth.value * (props.rightWidth / 100) < props.stackBelowPaneWidth,
);

const colPageProps = computed(() => ({
  leftCollapsedWidth: props.leftCollapsedWidth,
  leftCollapsible: props.leftCollapsible,
  leftMaxWidth: props.leftMaxWidth,
  leftMinWidth: props.leftMinWidth,
  leftWidth: props.leftWidth,
  rightCollapsedWidth: props.rightCollapsedWidth,
  rightCollapsible: props.rightCollapsible,
  rightMaxWidth: props.rightMaxWidth,
  rightMinWidth: props.rightMinWidth,
  rightWidth: props.rightWidth,
  resizable: props.resizable,
  splitHandle: props.splitHandle,
  splitLine: props.splitLine,
}));

let observer: undefined | ResizeObserver;

function measure() {
  if (hostRef.value) {
    containerWidth.value = hostRef.value.clientWidth;
  }
}

onMounted(() => {
  // 挂载即量一次：containerWidth 初值 0 会让首帧按分栏渲染，量完再翻会闪一帧
  measure();
  if (typeof ResizeObserver === 'undefined') return;
  observer = new ResizeObserver(measure);
  if (hostRef.value) observer.observe(hostRef.value);
});

onBeforeUnmount(() => {
  observer?.disconnect();
  observer = undefined;
});
</script>

<template>
  <div ref="hostRef" class="flex h-full w-full flex-col">
    <!-- 宽容器：沿用 ColPage 的可拖拽左右分栏 -->
    <ColPage
      v-if="!stacked"
      v-bind="colPageProps"
      :auto-content-height="autoContentHeight"
    >
      <!-- 透传 ColPage 的 left slot props（含 expand/collapse 折叠句柄）：
           页面左栏据此渲染自己的折叠按钮（leftCollapsible 开启时） -->
      <template #left="slotProps">
        <slot name="left" v-bind="slotProps"></slot>
      </template>
      <slot></slot>
    </ColPage>

    <!-- 窄容器：上下堆叠。百分比栏位放不下内嵌表格（右栏 60% 时列宽合计已超栏宽），
         堆叠后每栏独占整行、表格各自横向滚动 -->
    <Page v-else :auto-content-height="autoContentHeight">
      <div class="flex h-full min-h-0 flex-col gap-3 overflow-auto">
        <div
          class="flex flex-1 flex-col"
          :style="{ minHeight: `${minPanelHeight}px` }"
        >
          <slot name="left"></slot>
        </div>
        <div
          class="flex flex-1 flex-col"
          :style="{ minHeight: `${minPanelHeight}px` }"
        >
          <slot></slot>
        </div>
      </div>
    </Page>
  </div>
</template>

<style scoped lang="scss">
/* 左右分栏之间留出 16px 呼吸间距（对齐 react / vue-element），避免两张卡片边框紧贴 */
:deep([data-panel]:first-of-type) {
  padding-inline-end: 8px;
}

:deep([data-panel]:last-of-type) {
  padding-inline-start: 8px;
}

/* ===== 分割条视觉重制（2026-12-05）=====
   基座默认：1px 实线（--border）+ 同色圆角把手块常驻悬在半空——与两卡自身
   描边同色，读成三道平行线，把手块像渲染残渣。改为「平时隐形、悬停浮现」：
   - 默认：整条透明（分隔由两卡自身描边 + 12px 空隙表达）
   - 悬停/拖动：主色淡线浮现 + 把手块显形（卡面底、描边、muted 前景图标）
   拖拽热区由基座 after 伪元素（约 8px）保证，此处不动 */
:deep([data-panel-resize-handle-enabled]) {
  background-color: transparent;
  cursor: col-resize;
  transition: background-color 0.15s ease;

  > div {
    opacity: 0;
    transition: opacity 0.15s ease;
  }

  &:hover,
  &:focus-visible,
  &[data-resize-handle-active],
  &[data-resize-handle-state='hover'],
  &[data-resize-handle-state='drag'] {
    background-color: color-mix(in srgb, hsl(var(--primary)) 45%, transparent);

    > div {
      opacity: 1;
      background-color: hsl(var(--card));
      border-color: hsl(var(--border));
      color: hsl(var(--muted-foreground));
      box-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
    }
  }
}
</style>
