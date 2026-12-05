<script lang="ts" setup>
import { reactive } from 'vue';

import { createIconifyIcon } from '@vben/icons';

import SplitPane from '#/components/SplitPane.vue';

import OrgList from './org-list.vue';
import UserList from './user-list.vue';

// lucide 图标离线集合未导出 PanelLeft 系（照 org-list.vue 的 LucideFolder 先例自建）
const LucidePanelLeftClose = createIconifyIcon('lucide:panel-left-close');

const props = reactive({
  leftCollapsedWidth: 0,
  // 左树可折叠（2026-12-05 调优）：右栏 75% 下 15 列 minWidth 总和 ~1400 必横向滚，
  // 收起左树后右栏 ~1420px，配合列 floor 收编可全列免滚；展开态仍走分栏导航
  leftCollapsible: true,
  leftMaxWidth: 40,
  leftMinWidth: 20,
  leftWidth: 25,
  rightWidth: 75,
  resizable: true,
  splitHandle: true,
  splitLine: true,
});
</script>

<template>
  <SplitPane auto-content-height v-bind="props">
    <!-- 折叠按钮浮在左栏右上角（工具卡「当前选择」行右侧空白处）；
         收起后左栏归零，拖分割线即可恢复（reka splitter 从 0 拖动回到 min） -->
    <template #left="{ collapse }">
      <div class="relative h-full">
        <OrgList />
        <button
          v-if="collapse"
          class="bg-background hover:bg-accent absolute top-2.5 right-2 z-10 flex size-6 items-center justify-center rounded-md border border-border text-muted-foreground transition-colors"
          :title="$t('ui.tree.collapse_panel')"
          type="button"
          @click="collapse()"
        >
          <LucidePanelLeftClose class="size-3.5" />
        </button>
      </div>
    </template>
    <!-- 分割线右侧同距（issue #4）：左栏 m-3 与右侧 ml-3 对称 -->
    <div class="ml-3 h-full">
      <UserList />
    </div>
  </SplitPane>
</template>
