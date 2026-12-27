<template>
  <div class="workspace-page">
    <!-- 欢迎横幅：左侧问候 + 右侧三项摘要与分析页入口 -->
    <div class="welcome-card">
      <div class="welcome-glow" />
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
            @click="router.push('/workflow/approval-center')"
            @keydown.enter="router.push('/workflow/approval-center')"
          >
            <div class="welcome-metric__label">
              {{ $t("pages.dashboard.workspace.myTodos.title") }}
            </div>
            <div
              class="welcome-metric__value"
              :class="{ 'is-warning': todoCount > 0 }"
            >
              {{ todoCount }}
            </div>
          </div>
          <div class="welcome-metric__divider" />
          <div
            class="welcome-metric"
            role="button"
            tabindex="0"
            @click="router.push('/inbox')"
            @keydown.enter="router.push('/inbox')"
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
            @click="router.push('/monitor/online-sessions')"
            @keydown.enter="router.push('/monitor/online-sessions')"
          >
            <div class="welcome-metric__label">
              {{ $t("pages.dashboard.workspace.mySessions.title") }}
            </div>
            <div class="welcome-metric__value">
              {{ sessionItems.length }}
            </div>
          </div>
          <el-button @click="router.push('/dashboard/analytics')">
            <Icon icon="lucide:bar-chart-2" :width="15" :height="15" class="btn-icon" />
            {{ $t("pages.dashboard.workspace.goAnalytics") }}
          </el-button>
        </div>
      </div>
    </div>

    <!-- 快捷入口（语义色分组） -->
    <el-card shadow="never" class="quick-card" :body-style="{ padding: '16px 16px 4px' }">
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
            <span class="quick-item__badge" :class="`tone-${link.tone}`">
              <Icon :icon="link.icon" :width="17" :height="17" />
            </span>
            <span class="quick-item__label">{{ $t(link.labelKey) }}</span>
            <Icon icon="lucide:chevron-right" :width="14" :height="14" class="quick-item__arrow" />
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- 三栏等高工作区：我的待办 / 我的站内信 / 我的活跃会话 -->
    <el-row :gutter="16">
      <!-- 我的待办 -->
      <el-col :xs="24" :lg="8" class="pane-col mb-4-sm">
        <el-card shadow="never" class="pane-card" :body-style="{ padding: '8px 16px 16px' }">
          <template #header>
            <div class="pane-header">
              <span class="card-title">{{ $t("pages.dashboard.workspace.myTodos.title") }}</span>
              <el-button link type="primary" @click="router.push('/workflow/approval-center')">
                {{ $t("pages.dashboard.workspace.myTodos.viewAll") }}
                <template v-if="todoCount > 0">({{ todoCount }})</template>
              </el-button>
            </div>
          </template>
          <div v-if="myTodosQuery.isLoading.value" class="pane-loading">
            <el-skeleton :rows="4" animated />
          </div>
          <div v-else-if="myTodosQuery.isError.value" class="pane-empty">
            <el-empty :description="myTodosQuery.error.value?.message" :image-size="60">
              <el-button size="small" @click="() => myTodosQuery.refetch()">
                {{ $t("common.button.retry") }}
              </el-button>
            </el-empty>
          </div>
          <div v-else-if="todoItems.length === 0" class="pane-empty">
            <el-empty
              :description="$t('pages.dashboard.workspace.myTodos.empty')"
              :image-size="60"
            />
          </div>
          <div v-else>
            <div
              v-for="(item, idx) in todoItems"
              :key="item.taskId || item.instanceId || idx"
              class="list-row is-clickable"
              role="button"
              tabindex="0"
              @click="router.push('/workflow/approval-center')"
              @keydown.enter="router.push('/workflow/approval-center')"
            >
              <div class="row-left">
                <el-tag type="warning" size="small" effect="plain">
                  {{ item.statusLabel || $t("pages.dashboard.workspace.myTodos.pendingStatus") }}
                </el-tag>
                <span class="row-mono">
                  {{ $t("pages.dashboard.workspace.myTodos.instancePrefix") }} #{{ item.instanceId || item.taskId || "-" }}
                </span>
              </div>
              <span class="row-time">{{ formatCompactTime(item.createdAt as string | undefined) }}</span>
            </div>
          </div>
        </el-card>
      </el-col>

      <!-- 我的站内信 -->
      <el-col :xs="24" :lg="8" class="pane-col mb-4-sm">
        <el-card shadow="never" class="pane-card" :body-style="{ padding: '8px 16px 16px' }">
          <template #header>
            <div class="pane-header">
              <span class="card-title">{{ $t("pages.dashboard.workspace.myMessages.title") }}</span>
              <el-button link type="primary" @click="router.push('/inbox')">
                {{ $t("pages.dashboard.workspace.myMessages.viewAll") }}
                <template v-if="unreadCount > 0">({{ unreadCount }})</template>
              </el-button>
            </div>
          </template>
          <div v-if="inboxRecentQuery.isLoading.value" class="pane-loading">
            <el-skeleton :rows="4" animated />
          </div>
          <div v-else-if="inboxRecentQuery.isError.value" class="pane-empty">
            <el-empty :description="inboxRecentQuery.error.value?.message" :image-size="60">
              <el-button size="small" @click="() => inboxRecentQuery.refetch()">
                {{ $t("common.button.retry") }}
              </el-button>
            </el-empty>
          </div>
          <div v-else-if="inboxItems.length === 0" class="pane-empty">
            <el-empty
              :description="$t('pages.dashboard.workspace.myMessages.empty')"
              :image-size="60"
            />
          </div>
          <div v-else>
            <div
              v-for="item in inboxItems"
              :key="item.id"
              class="list-row is-clickable"
              role="button"
              tabindex="0"
              @click="router.push('/inbox')"
              @keydown.enter="router.push('/inbox')"
            >
              <span
                class="inbox-dot"
                :class="{ 'is-unread': item.status === 'RECEIVED' }"
              />
              <span
                class="row-title"
                :class="{ 'is-unread': item.status === 'RECEIVED' }"
              >
                {{ item.title || "-" }}
              </span>
              <span class="row-time">{{ formatCompactTime(item.createdAt ?? "") }}</span>
            </div>
          </div>
        </el-card>
      </el-col>

      <!-- 我的活跃会话 -->
      <el-col :xs="24" :lg="8" class="pane-col">
        <el-card shadow="never" class="pane-card" :body-style="{ padding: '8px 16px 16px' }">
          <template #header>
            <div class="pane-header">
              <span class="card-title">{{ $t("pages.dashboard.workspace.mySessions.title") }}</span>
              <el-button link type="primary" @click="router.push('/monitor/online-sessions')">
                {{ $t("pages.dashboard.workspace.mySessions.manage") }}
              </el-button>
            </div>
          </template>
          <div v-if="sessionsQuery.isLoading.value" class="pane-loading">
            <el-skeleton :rows="4" animated />
          </div>
          <div v-else-if="sessionsQuery.isError.value" class="pane-empty">
            <el-empty :description="sessionsQuery.error.value?.message" :image-size="60">
              <el-button size="small" @click="() => sessionsQuery.refetch()">
                {{ $t("common.button.retry") }}
              </el-button>
            </el-empty>
          </div>
          <div v-else-if="sessionItems.length === 0" class="pane-empty">
            <el-empty
              :description="$t('pages.dashboard.workspace.mySessions.empty')"
              :image-size="60"
            />
          </div>
          <div v-else>
            <div v-for="item in sessionItems" :key="item.jti" class="list-row">
              <div class="row-left">
                <el-tag
                  :type="item.clientType === 'app' ? 'warning' : 'primary'"
                  size="small"
                  effect="plain"
                >
                  {{
                    item.clientType === "app"
                      ? $t("pages.online_session.clientApp")
                      : $t("pages.online_session.clientAdmin")
                  }}
                </el-tag>
                <el-tag v-if="item.current" type="success" size="small" effect="plain">
                  {{ $t("pages.online_session.currentSession") }}
                </el-tag>
                <span class="row-mono">{{ item.ipAddress || "-" }}</span>
              </div>
              <span class="row-time">{{ formatCompactTime(item.loginAt ?? "") }}</span>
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
import { useQuery } from "@tanstack/vue-query";
import { Icon } from "@iconify/vue";
import { $t, i18n, preferences, useAppUserStore } from "@go-wind/admin-element";
import { formatDateTime, PaginationQuery } from "@go-wind/admin-core";
import { apiClient } from "@/api/client";
import { useListMyOnlineSessions } from "@/api/composables/online-session";
import { useListUserInbox } from "@/api/composables/internal-message";

const QUICK_LINKS = [
  { path: "/opm/users", labelKey: "routes.opm.user", icon: "lucide:user", tone: "blue" },
  { path: "/permission/roles", labelKey: "routes.permission.role", icon: "lucide:users", tone: "blue" },
  { path: "/permission/menus", labelKey: "routes.permission.menu", icon: "lucide:menu", tone: "blue" },
  { path: "/workflow/approval-center", labelKey: "routes.workflow.approvalCenter", icon: "lucide:check-circle-2", tone: "emerald" },
  { path: "/system/dict", labelKey: "routes.system.dict", icon: "lucide:book-open", tone: "cyan" },
  { path: "/system/tasks", labelKey: "routes.system.task", icon: "lucide:clock", tone: "cyan" },
  { path: "/monitor/online-sessions", labelKey: "routes.system.onlineSessions", icon: "lucide:globe", tone: "violet" },
  { path: "/log/login-audit-logs", labelKey: "routes.log.loginAuditLog", icon: "lucide:file-search", tone: "emerald" },
];

function formatCompactTime(raw?: string): string {
  if (!raw) return "-";
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return formatDateTime(raw);
  const now = new Date();
  const isToday =
    d.getFullYear() === now.getFullYear() &&
    d.getMonth() === now.getMonth() &&
    d.getDate() === now.getDate();
  if (isToday) {
    return d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
  }
  const mm = String(d.getMonth() + 1).padStart(2, "0");
  const dd = String(d.getDate()).padStart(2, "0");
  const hh = String(d.getHours()).padStart(2, "0");
  const min = String(d.getMinutes()).padStart(2, "0");
  return `${mm}-${dd} ${hh}:${min}`;
}

const router = useRouter();
const userStore = useAppUserStore();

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
  return displayName.value ? $t(`${base}With`, { name: displayName.value }) : $t(base);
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
const unreadCount = computed(() => Number(unreadQuery.data.value?.total ?? 0));

const inboxRecentQuery = useListUserInbox(
  new PaginationQuery({
    paging: { page: 1, pageSize: 6 },
    formValues: { recipient_user_id: String(userStore.userInfo?.id ?? "") },
  }),
  { enabled: hasUserId }
);
const inboxItems = computed(() => inboxRecentQuery.data.value?.items ?? []);

const myTodosQuery = useQuery({
  queryKey: computed(() => ["workspaceMyTodos", userStore.userInfo?.id]),
  queryFn: () =>
    apiClient.workflowService.GetMyTasks({
      listType: "PENDING",
      page: 1,
      pageSize: 6,
    }),
  enabled: hasUserId,
  retry: 0,
});
const todoItems = computed(() => myTodosQuery.data.value?.items ?? []);
const todoCount = computed(() => Number(myTodosQuery.data.value?.total ?? 0));

const sessionsQuery = useListMyOnlineSessions();
const sessionItems = computed(() => sessionsQuery.data.value?.items ?? []);
</script>

<style lang="scss" scoped>
.workspace-page {
  padding: 16px;
}

.mb-4-sm {
  margin-bottom: 16px;
}

@media (min-width: 1200px) {
  .mb-4-sm {
    margin-bottom: 0;
  }
}

.welcome-card {
  position: relative;
  overflow: hidden;
  margin-bottom: 16px;
  padding: 20px 24px;
  border-radius: 12px;
  background-color: var(--el-bg-color);
  border: 1px solid var(--gowind-card-border);
  box-shadow: var(--gowind-card-shadow);
}

.welcome-glow {
  pointer-events: none;
  position: absolute;
  top: -48px;
  left: -48px;
  width: 144px;
  height: 144px;
  border-radius: 50%;
  opacity: 0.7;
  background: radial-gradient(
    circle,
    color-mix(in srgb, var(--el-color-primary) 14%, transparent) 0%,
    transparent 70%
  );
}

.welcome-body {
  position: relative;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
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
  flex-wrap: wrap;
  align-items: center;
  gap: 20px;
  flex-shrink: 0;
}

.welcome-metric {
  cursor: pointer;
  text-align: right;
  transition: opacity 0.2s ease;

  &:hover {
    opacity: 0.8;
  }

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
    &.is-warning {
      color: var(--gowind-warning-text);
    }
  }

  &__divider {
    width: 1px;
    height: 32px;
    background: var(--el-border-color-lighter);
  }
}

.btn-icon {
  margin-right: 4px;
}

.quick-card {
  margin-bottom: 16px;
  border-radius: 12px;
}

.card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.quick-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  margin-bottom: 12px;
  cursor: pointer;
  background: color-mix(in srgb, var(--el-color-primary) 2.5%, var(--el-bg-color));
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  transition: border-color 0.2s ease, transform 0.2s ease;

  &:hover {
    border-color: var(--el-color-primary-light-5);
  }

  &:hover &__arrow {
    transform: translateX(2px);
  }

  &__badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    border-radius: 8px;

    &.tone-blue {
      background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
      color: var(--gowind-primary-text);
    }
    &.tone-cyan {
      background: rgba(6, 182, 212, 0.12);
      color: #0e7490;
      html.dark & {
        color: #22d3ee;
      }
    }
    &.tone-violet {
      background: rgba(139, 92, 246, 0.12);
      color: #7c3aed;
      html.dark & {
        color: #a78bfa;
      }
    }
    &.tone-emerald {
      background: rgba(16, 185, 129, 0.12);
      color: #047857;
      html.dark & {
        color: #34d399;
      }
    }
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
    transition: transform 0.2s ease;
  }
}

.pane-col {
  display: flex;
}

.pane-card {
  width: 100%;
  border-radius: 12px;

  @media (min-width: 1200px) {
    min-height: 340px;
  }
}

.pane-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.pane-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 240px;
}

.pane-loading {
  padding: 12px 0;
}

.list-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 4px;
  border-bottom: 1px solid var(--el-border-color-extra-light);

  &:last-child {
    border-bottom: none;
  }

  &.is-clickable {
    cursor: pointer;
    transition: opacity 0.15s ease;

    &:hover {
      opacity: 0.85;
    }
  }
}

.row-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  flex: 1;
}

.row-mono {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  color: var(--el-text-color-primary);
}

.inbox-dot {
  flex-shrink: 0;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: transparent;

  &.is-unread {
    background: var(--el-color-primary);
  }
}

.row-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  color: var(--el-text-color-regular);

  &.is-unread {
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
}

.row-time {
  flex-shrink: 0;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-secondary);
}
</style>
