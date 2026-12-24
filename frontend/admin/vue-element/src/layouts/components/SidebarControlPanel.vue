<template>
  <div
    class="sidebar-control-panel"
    :class="{ 'sidebar-control-panel--collapsed': collapsed }"
  >
    <!-- 折叠/展开按钮（48px 折叠态仅居中展示此钮，避免横向并排裁切） -->
    <ElTooltip
      :content="collapsed ? t('common.sidebar.expandMenu') : t('common.sidebar.collapseMenu')"
      :placement="collapsed ? 'right' : 'top'"
    >
      <div
        class="sidebar-control-panel__btn"
        role="button"
        tabindex="0"
        :aria-label="collapsed ? t('common.sidebar.expandMenu') : t('common.sidebar.collapseMenu')"
        @click="$emit('toggle-collapse')"
        @keydown.enter="$emit('toggle-collapse')"
        @keydown.space.prevent="$emit('toggle-collapse')"
      >
        <ElIcon :size="15">
          <DArrowLeft v-if="!collapsed" />
          <DArrowRight v-else />
        </ElIcon>
      </div>
    </ElTooltip>

    <!-- 固定/自动模式切换：仅展开态展示 -->
    <ElTooltip
      v-if="!collapsed"
      :content="
        expandOnHover ? t('common.sidebar.switchToFixed') : t('common.sidebar.switchToAuto')
      "
      placement="top"
    >
      <div
        class="sidebar-control-panel__btn"
        :class="{ 'is-pinned': !expandOnHover }"
        role="button"
        tabindex="0"
        :aria-label="
          expandOnHover ? t('common.sidebar.switchToFixed') : t('common.sidebar.switchToAuto')
        "
        @click="$emit('toggle-expand-on-hover')"
        @keydown.enter="$emit('toggle-expand-on-hover')"
        @keydown.space.prevent="$emit('toggle-expand-on-hover')"
      >
        <ElIcon :size="15" :class="{ 'is-unpinned': expandOnHover }">
          <svg viewBox="0 0 24 24" fill="currentColor" width="1em" height="1em">
            <path d="M16 12V4h1V2H7v2h1v8l-2 2v2h5.2v6h1.6v-6H18v-2l-2-2z" />
          </svg>
        </ElIcon>
      </div>
    </ElTooltip>
  </div>
</template>

<script setup lang="ts">
import { DArrowLeft, DArrowRight } from "@element-plus/icons-vue";
import { ElIcon, ElTooltip } from "element-plus";
import { useI18n } from "@go-wind/admin-element";

defineProps<{
  /** 侧边栏是否折叠 */
  collapsed: boolean;
  /** 是否启用鼠标悬停自动展开 */
  expandOnHover: boolean;
}>();

defineEmits<{
  "toggle-collapse": [];
  "toggle-expand-on-hover": [];
}>();

const { t } = useI18n();
</script>

<style lang="scss" scoped>
.sidebar-control-panel {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 10px;
  flex-shrink: 0;
  border-top: 1px solid var(--el-border-color-lighter);

  &--collapsed {
    justify-content: center;
    padding: 6px 0;
  }

  &__btn {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    cursor: pointer;
    border-radius: 8px;
    color: var(--el-text-color-secondary);
    background: transparent;
    transition: background-color 0.2s ease, color 0.2s ease;

    &.is-pinned {
      color: var(--gowind-primary-text);
    }

    &:hover {
      color: var(--gowind-primary-text);
      background: rgba(0, 0, 0, 0.04);
    }

    // 自动模式：pin 旋转 45° 表示「未钉住」
    .is-unpinned {
      transform: rotate(45deg);
    }
  }

  // 暗黑模式 / 深色侧边栏
  :global(html.dark) &,
  :global(html.semi-dark-sidebar) & {
    border-top-color: rgba(255, 255, 255, 0.08);

    .sidebar-control-panel__btn {
      color: rgba(255, 255, 255, 0.65);

      &.is-pinned {
        color: var(--gowind-primary-text);
      }

      &:hover {
        color: #ffffff;
        background: rgba(255, 255, 255, 0.08);
      }
    }
  }
}
</style>
