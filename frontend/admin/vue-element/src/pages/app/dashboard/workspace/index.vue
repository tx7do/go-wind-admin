<template>
  <div class="workspace-page">
    <!-- 欢迎横幅：左侧问候 + 右侧紧凑状态摘要（对齐 react 基准） -->
    <el-card shadow="never" class="welcome-card">
      <div class="welcome-body">
        <div class="welcome-left">
          <el-avatar
            :size="52"
            :src="userStore.userInfo?.avatar || preferences.app.defaultAvatar"
          >
            {{ (userStore.userInfo?.nickname || userStore.userInfo?.username || "?").slice(0, 1) }}
          </el-avatar>
          <div class="welcome-text">
            <div class="welcome-greeting">{{ greetingText }}</div>
            <div class="welcome-date">{{ todayText }}</div>
          </div>
        </div>
        <div class="welcome-metrics">
          <div
            class="welcome-metric"
            role="button"
            tabindex="0"
            @click="router.push('/internal-message/inbox')"
            @keydown.enter="router.push('/internal-message/inbox')"
          >
            <div class="welcome-metric__label">
              {{ $t("pages.dashboard.workspace.myMessages.title") }}
            </div>
            <div
              class="welcome-metric__value"
              :class="{ 'is-highlight': Number(unreadCount) > 0 }"
            >
              {{ unreadCount }}
            </div>
          </div>
          <div class="welcome-metric__divider" />
          <div
            class="welcome-metric"
            role="button"
            tabindex="0"
            @click="router.push('/system/online-sessions')"
            @keydown.enter="router.push('/system/online-sessions')"
          >
            <div class="welcome-metric__label">
              {{ $t("pages.dashboard.workspace.mySessions.title") }}
            </div>
            <div class="welcome-metric__value">
              {{ (sessionsQuery.data.value?.items ?? []).length }}
            </div>
          </div>
        </div>
      </div>
    </el-card>

    <!-- 快捷入口 -->
    <el-card shadow="never" class="mb-5" :body-style="{ paddingTop: '12px' }">
      <template #header>
        <span class="card-title">{{ $t("pages.dashboard.workspace.quickAccess.title") }}</span>
      </template>
      <el-row :gutter="12">
        <el-col v-for="link in QUICK_LINKS" :key="link.path" :xs="12" :sm="8" :md="6">
          <div
            class="quick-item"
            role="button"
            tabindex="0"
            @click="router.push(link.path)"
            @keydown.enter="router.push(link.path)"
          >
            <span class="quick-item__badge">
              <SvgIcon :icon="link.icon" :size="18" class="quick-item__icon" />
            </span>
            <span class="quick-item__label">{{ $t(link.labelKey) }}</span>
            <SvgIcon icon="lucide:chevron-right" :size="14" class="quick-item__arrow" />
          </div>
        </el-col>
      </el-row>
    </el-card>

    <el-row :gutter="16">
      <!-- 我的站内信 / 我的活跃会话：两列等高——el-col 转 flex 让 el-card 纵向撑满
          （el-row 默认 stretch，两列高度本就相同，卡片不撑满才显参差）；md 起给共同
           min-height 整体拉高（站内信 7 行正好填满，断点与 :md="12" 一致），窄屏单列不设免留白 -->
      <el-col :xs="24" :md="12" class="pane-col mb-5-xs">
        <el-card shadow="never" class="pane-card">
          <template #header>
            <div class="pane-header">
              <span class="card-title">{{ $t("pages.dashboard.workspace.myMessages.title") }}</span>
              <el-button
                link
                type="primary"
                @click="router.push('/internal-message/inbox')"
              >
                {{ $t("pages.dashboard.workspace.myMessages.viewAll") }}
                <template v-if="unreadCount > 0">({{ unreadCount }})</template>
              </el-button>
            </div>
          </template>
          <div v-if="inboxRecentQuery.isLoading.value" class="pane-loading">
            <el-skeleton :rows="4" animated />
          </div>
          <el-empty
            v-else-if="inboxRecentQuery.isError.value"
            :description="inboxRecentQuery.error.value?.message"
          />
          <el-empty
            v-else-if="inboxItems.length === 0"
            :description="$t('pages.dashboard.workspace.myMessages.empty')"
          />
          <div v-else class="inbox-list">
            <div
              v-for="item in inboxItems"
              :key="item.id"
              class="inbox-item"
              @click="router.push('/internal-message/inbox')"
            >
              <span
                class="inbox-item__dot"
                :class="{ 'inbox-item__dot--unread': item.status === 'RECEIVED' }"
              />
              <span
                class="inbox-item__title"
                :class="{ 'inbox-item__title--unread': item.status === 'RECEIVED' }"
              >
                {{ item.title || "-" }}
              </span>
              <span class="inbox-item__time">{{ formatDateTime(item.createdAt ?? "") }}</span>
            </div>
          </div>
        </el-card>
      </el-col>

      <!-- 我的活跃会话 -->
      <el-col :xs="24" :md="12" class="pane-col">
        <el-card shadow="never" class="pane-card">
          <template #header>
            <div class="pane-header">
              <span class="card-title">{{ $t("pages.dashboard.workspace.mySessions.title") }}</span>
              <el-button link type="primary" @click="router.push('/system/online-sessions')">
                {{ $t("pages.dashboard.workspace.mySessions.manage") }}
              </el-button>
            </div>
          </template>
          <div v-if="sessionsQuery.isLoading.value" class="pane-loading">
            <el-skeleton :rows="4" animated />
          </div>
          <el-empty
            v-else-if="sessionsQuery.isError.value"
            :description="sessionsQuery.error.value?.message"
          />
          <el-empty
            v-else-if="(sessionsQuery.data.value?.items ?? []).length === 0"
            :description="$t('pages.dashboard.workspace.mySessions.empty')"
          />
          <div v-else class="session-list">
            <div v-for="item in sessionsQuery.data.value?.items ?? []" :key="item.jti" class="session-item">
              <div class="session-item__tags">
                <el-tag :type="item.clientType === 'app' ? 'warning' : 'primary'" effect="light">
                  {{ item.clientType === "app"
                    ? $t("pages.online_session.clientApp")
                    : $t("pages.online_session.clientAdmin") }}
                </el-tag>
                <el-tag v-if="item.current" type="success" effect="light">
                  {{ $t("pages.online_session.currentSession") }}
                </el-tag>
                <span class="session-item__ip">{{ item.ipAddress || "-" }}</span>
              </div>
              <span class="session-item__time">{{ formatDateTime(item.loginAt ?? "") }}</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script lang="ts" setup>
import { computed } from "vue";
import { useRouter } from "vue-router";
import SvgIcon from "@/components/SvgIcon/index.vue";
import { $t, i18n, preferences } from "@go-wind/admin-element";
import { useAppUserStore } from '@go-wind/admin-element';
import { useListMyOnlineSessions } from "@/api/composables/online-session";
import { useListUserInbox } from "@/api/composables/internal-message";
import { PaginationQuery } from "@go-wind/admin-core";
import { formatDateTime } from "@go-wind/admin-core";

/**
 * 工作台：操作入口聚合页（概览组的第二页，与分析页的"数据洞察"分工）。
 * 与 react 端同构：快捷入口 + 我的站内信 + 我的活跃会话。
 * labelKey 直接指到 routes 命名空间的既有菜单文案（ele 是嵌套键位），不新增同义 key。
 * 快捷入口不做权限过滤——与「菜单可见但禁止访问」口径一致，无权限由路由闸渲染 403。
 */
const QUICK_LINKS = [
  { path: "/opm/users", labelKey: "routes.opm.user", icon: "lucide:user" },
  { path: "/permission/roles", labelKey: "routes.permission.role", icon: "lucide:users" },
  { path: "/permission/menus", labelKey: "routes.permission.menu", icon: "lucide:menu" },
  { path: "/system/dict", labelKey: "routes.system.dict", icon: "lucide:book-open" },
  { path: "/system/tasks", labelKey: "routes.system.task", icon: "lucide:clock" },
  { path: "/system/files", labelKey: "routes.system.file", icon: "lucide:folder" },
  { path: "/system/online-sessions", labelKey: "routes.system.onlineSessions", icon: "lucide:globe" },
  { path: "/log/login-audit-logs", labelKey: "routes.log.loginAuditLog", icon: "lucide:file-search" },
];

const router = useRouter();
const userStore = useAppUserStore();

// 问候时段与日期：挂载/语言切换时计算一次，避免跨午夜渲染抖动
const greetingKey = computed(() => {
  const hour = new Date().getHours();
  if (hour < 6) return "night";
  if (hour < 12) return "morning";
  if (hour < 18) return "afternoon";
  return "evening";
});

const displayName = computed(
  () => userStore.userInfo?.nickname || userStore.userInfo?.username || ""
);

const greetingText = computed(() => {
  const base = `pages.dashboard.workspace.greeting.${greetingKey.value}`;
  return displayName.value
    ? $t(`${base}With`, { name: displayName.value })
    : $t(base);
});

const locale = computed(() => {
  const l = i18n.global.locale as unknown as { value?: string };
  return l?.value || "zh-CN";
});

const todayText = computed(() => {
  const date = new Intl.DateTimeFormat(locale.value, {
    year: "numeric",
    month: "long",
    day: "numeric",
    weekday: "long",
  }).format(new Date());
  return $t("pages.dashboard.workspace.today", { date });
});

// 站内信未读数与最近消息：queryKey 与收件箱页共用（PaginationQuery 结构相同），缓存天然共享。
// userInfo 未就绪时禁用查询：空串/undefined 会被 PaginationQuery 剥掉，
// 请求变成无 recipient 过滤的租户级查询，列出其他用户的收件记录。
const hasUserId = computed(() => !!userStore.userInfo?.id);
const unreadQuery = useListUserInbox(
  new PaginationQuery({
    paging: { page: 1, pageSize: 1 },
    formValues: {
      recipient_user_id: String(userStore.userInfo?.id ?? ""),
      status: "RECEIVED",
    },
  }),
  { enabled: hasUserId }
);
const unreadCount = computed(() => unreadQuery.data.value?.total ?? 0);

const inboxRecentQuery = useListUserInbox(
  new PaginationQuery({
    // 7 行恰好填满等高后的卡片（与活跃会话卡等高，见上方 min-height 注释）
    paging: { page: 1, pageSize: 7 },
    formValues: { recipient_user_id: String(userStore.userInfo?.id ?? "") },
  }),
  { enabled: hasUserId }
);
const inboxItems = computed(() => inboxRecentQuery.data.value?.items ?? []);

const sessionsQuery = useListMyOnlineSessions();
</script>

<style lang="scss" scoped>
.workspace-page {
  padding: 16px;
}

.mb-5-xs {
  margin-bottom: 16px;
}

@media (min-width: 992px) {
  .mb-5-xs {
    margin-bottom: 0;
  }
}

/* 两卡等高（见模板注释）：列转 flex 让卡片撑满列高，md 起再抬高到共同 min-height */
.pane-col {
  display: flex;
}

.pane-col .pane-card {
  width: 100%;
}

@media (min-width: 768px) {
  .pane-col .pane-card {
    min-height: 360px;
  }
}

.welcome-card {
  margin-bottom: 16px;
  border-radius: 12px;

  .welcome-body {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 16px;
  }

  .welcome-left {
    display: flex;
    align-items: center;
    gap: 16px;
    flex: 1 1 260px;
    min-width: 0;
  }

  .welcome-greeting {
    font-size: 18px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  .welcome-date {
    margin-top: 4px;
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }

  .welcome-metrics {
    display: flex;
    align-items: center;
    gap: 24px;
    flex-shrink: 0;
  }

  .welcome-metric {
    cursor: pointer;
    text-align: right;

    &__label {
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }

    &__value {
      font-size: 22px;
      font-weight: 600;
      line-height: 1.3;
      font-variant-numeric: tabular-nums;
      color: var(--el-text-color-primary);

      &.is-highlight {
        color: var(--gowind-primary-text);
      }
    }

    &__divider {
      width: 1px;
      height: 32px;
      background: var(--el-border-color-lighter);
    }
  }
}

.card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.pane-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.quick-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  margin-bottom: 12px;
  cursor: pointer;
  background: color-mix(in srgb, var(--el-color-primary) 3.5%, var(--el-bg-color));
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  transition: background-color 0.2s ease, border-color 0.2s ease;

  &:hover {
    background: color-mix(in srgb, var(--el-color-primary) 8%, var(--el-bg-color));
    border-color: color-mix(in srgb, var(--el-color-primary) 30%, var(--el-border-color-lighter));
  }

  &__badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    border-radius: 8px;
    background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  }

  &__icon {
    flex-shrink: 0;
    color: var(--gowind-primary-text);
  }

  &__label {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 14px;
    color: var(--el-text-color-regular);
  }

  &__arrow {
    flex-shrink: 0;
    color: var(--el-text-color-placeholder);
  }
}

.inbox-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 4px;
  cursor: pointer;
  border-bottom: 1px solid var(--el-border-color-extra-light);

  &:last-child {
    border-bottom: none;
  }

  &__dot {
    flex-shrink: 0;
    width: 6px;
    height: 6px;
    background: transparent;
    border-radius: 50%;

    &--unread {
      background: var(--el-color-primary);
    }
  }

  &__title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-size: 13px;
    color: var(--el-text-color-regular);
    text-overflow: ellipsis;
    white-space: nowrap;

    &--unread {
      font-weight: 600;
      color: var(--el-text-color-primary);
    }
  }

  &__time {
    flex-shrink: 0;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

.session-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 9px 4px;
  border-bottom: 1px solid var(--el-border-color-extra-light);

  &:last-child {
    border-bottom: none;
  }

  &__tags {
    display: flex;
    flex: 1;
    gap: 8px;
    align-items: center;
    min-width: 0;
  }

  &__ip {
    overflow: hidden;
    font-size: 13px;
    color: var(--el-text-color-regular);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &__time {
    flex-shrink: 0;
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}
</style>
