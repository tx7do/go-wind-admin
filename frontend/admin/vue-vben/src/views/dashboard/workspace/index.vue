<script lang="ts" setup>
import type {
  internal_messageservicev1_InternalMessageRecipient as InboxItem,
  online_sessionservicev1_OnlineSession as OnlineSession,
} from '#/api/generated/admin/service/v1';

import { computed } from 'vue';
import { useRouter } from 'vue-router';
import { useQuery } from '@tanstack/vue-query';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { preferences } from '@vben/preferences';
import { useUserStore } from '@vben/stores';
import { formatDateTime } from '@vben/utils';

import { Icon as IconifyIcon } from '@iconify/vue';
import { Avatar, Card, Col, Empty, Row, Tag } from 'ant-design-vue';

import {
  PaginationQuery,
  useListMyOnlineSessions,
  useListUserInbox,
} from '#/api';
import { apiClient } from '#/api/client';

const simpleImage = Empty.PRESENTED_IMAGE_SIMPLE;

const QUICK_LINKS = [
  { path: '/opm/users', labelKey: 'menu.opm.user', icon: 'lucide:user', tone: 'blue' },
  { path: '/permission/roles', labelKey: 'menu.permission.role', icon: 'lucide:users', tone: 'blue' },
  { path: '/permission/menus', labelKey: 'menu.permission.menu', icon: 'lucide:menu', tone: 'blue' },
  { path: '/workflow/approval-center', labelKey: 'menu.workflow.approvalCenter', icon: 'lucide:check-circle-2', tone: 'emerald' },
  { path: '/system/dict', labelKey: 'menu.system.dict', icon: 'lucide:book-open', tone: 'cyan' },
  { path: '/system/tasks', labelKey: 'menu.system.task', icon: 'lucide:clock', tone: 'cyan' },
  { path: '/monitor/online-sessions', labelKey: 'menu.system.onlineSessions', icon: 'lucide:globe', tone: 'violet' },
  { path: '/log/login-audit-logs', labelKey: 'menu.log.loginAuditLog', icon: 'lucide:file-search', tone: 'emerald' },
];

function formatCompactTime(raw?: string): string {
  if (!raw) return '-';
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return formatDateTime(raw);
  const now = new Date();
  const isToday =
    d.getFullYear() === now.getFullYear() &&
    d.getMonth() === now.getMonth() &&
    d.getDate() === now.getDate();
  if (isToday) {
    return d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });
  }
  const mm = String(d.getMonth() + 1).padStart(2, '0');
  const dd = String(d.getDate()).padStart(2, '0');
  const hh = String(d.getHours()).padStart(2, '0');
  const min = String(d.getMinutes()).padStart(2, '0');
  return `${mm}-${dd} ${hh}:${min}`;
}

const router = useRouter();
const userStore = useUserStore();

const greetingKey = computed(() => {
  const hour = new Date().getHours();
  if (hour < 6) return 'night';
  if (hour < 12) return 'morning';
  if (hour < 18) return 'afternoon';
  return 'evening';
});

const displayName = computed(
  () => userStore.userInfo?.nickname || userStore.userInfo?.username || '',
);

const greetingText = computed(() => {
  const base = `page.workspace.greeting.${greetingKey.value}`;
  return displayName.value
    ? $t(`${base}With`, { name: displayName.value })
    : $t(base);
});

const todayText = computed(() => {
  const date = new Intl.DateTimeFormat(preferences.app.locale, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long',
  }).format(new Date());
  return $t('page.workspace.today', { date });
});

const hasUserId = computed(() => !!userStore.userInfo?.id);
const unreadQuery = useListUserInbox(
  new PaginationQuery({
    paging: { page: 1, pageSize: 1 },
    formValues: {
      recipient_user_id: userStore.userInfo?.id.toString(),
      status: 'RECEIVED',
    },
    orderBy: ['-created_at'],
  }),
  { enabled: hasUserId },
);
const unreadCount = computed(() => Number(unreadQuery.data.value?.total ?? 0));

const inboxRecentQuery = useListUserInbox(
  new PaginationQuery({
    paging: { page: 1, pageSize: 6 },
    formValues: { recipient_user_id: userStore.userInfo?.id.toString() },
    orderBy: ['-created_at'],
  }),
  { enabled: hasUserId },
);
const inboxItems = computed(
  () => (inboxRecentQuery.data.value?.items ?? []) as InboxItem[],
);

const myTodosQuery = useQuery({
  queryKey: computed(() => ['workspaceMyTodos', userStore.userInfo?.id]),
  queryFn: () =>
    apiClient.workflowService.GetMyTasks({
      listType: 'PENDING',
      page: 1,
      pageSize: 6,
    }),
  enabled: hasUserId,
  retry: 0,
});
const todoItems = computed(() => myTodosQuery.data.value?.items ?? []);
const todoCount = computed(() => Number(myTodosQuery.data.value?.total ?? 0));

const sessionsQuery = useListMyOnlineSessions();
const sessionItems = computed(
  () => (sessionsQuery.data.value?.items ?? []) as OnlineSession[],
);

function badgeClass(tone: string): string {
  if (tone === 'cyan') return 'bg-cyan-500/12 text-cyan-700 dark:text-cyan-400';
  if (tone === 'violet') return 'bg-violet-500/12 text-violet-600 dark:text-violet-400';
  if (tone === 'emerald') return 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-400';
  return 'bg-primary/12 text-[color:var(--gowind-primary-text)]';
}
</script>

<template>
  <Page>
    <div class="w-full">
      <!-- 欢迎横幅 -->
      <div
        class="border-border bg-card relative mb-4 overflow-hidden rounded-xl border px-6 py-5 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:shadow-none"
      >
        <div
          class="pointer-events-none absolute -left-12 -top-12 h-36 w-36 rounded-full opacity-70"
          style="
            background: radial-gradient(
              circle,
              color-mix(in srgb, hsl(var(--primary)) 14%, transparent) 0%,
              transparent 70%
            );
          "
        ></div>
        <div class="relative flex flex-wrap items-center justify-between gap-4">
          <div class="flex min-w-[260px] flex-1 items-center gap-4">
            <Avatar
              :size="52"
              :src="userStore.userInfo?.avatar || preferences.app.defaultAvatar"
            >
              {{
                (userStore.userInfo?.nickname || userStore.userInfo?.username || '?').slice(0, 1)
              }}
            </Avatar>
            <div class="min-w-0 flex-1">
              <div class="text-foreground text-lg font-semibold">{{ greetingText }}</div>
              <div class="text-muted-foreground mt-1 text-xs">{{ todayText }}</div>
            </div>
          </div>

          <div class="flex shrink-0 flex-wrap items-center gap-5">
            <div
              class="cursor-pointer text-right transition-opacity hover:opacity-80"
              role="button"
              tabindex="0"
              @click="router.push('/workflow/approval-center')"
              @keydown.enter="router.push('/workflow/approval-center')"
            >
              <div class="text-muted-foreground text-xs">
                {{ $t('page.workspace.myTodos.title') }}
              </div>
              <div
                class="text-[22px] font-semibold leading-tight tabular-nums"
                :style="{
                  color: todoCount > 0 ? 'var(--gowind-warning-text)' : undefined,
                }"
              >
                {{ todoCount }}
              </div>
            </div>

            <div class="bg-border h-8 w-px"></div>

            <div
              class="cursor-pointer text-right transition-opacity hover:opacity-80"
              role="button"
              tabindex="0"
              @click="router.push('/inbox')"
              @keydown.enter="router.push('/inbox')"
            >
              <div class="text-muted-foreground text-xs">
                {{ $t('page.workspace.myMessages.title') }}
              </div>
              <div
                class="text-[22px] font-semibold leading-tight tabular-nums"
                :style="{
                  color: unreadCount > 0 ? 'var(--gowind-primary-text)' : undefined,
                }"
              >
                {{ unreadCount }}
              </div>
            </div>

            <div class="bg-border h-8 w-px"></div>

            <div
              class="cursor-pointer text-right transition-opacity hover:opacity-80"
              role="button"
              tabindex="0"
              @click="router.push('/monitor/online-sessions')"
              @keydown.enter="router.push('/monitor/online-sessions')"
            >
              <div class="text-muted-foreground text-xs">
                {{ $t('page.workspace.mySessions.title') }}
              </div>
              <div class="text-foreground text-[22px] font-semibold leading-tight tabular-nums">
                {{ sessionItems.length }}
              </div>
            </div>

            <a-button
              class="inline-flex items-center gap-1.5"
              @click="router.push('/analytics')"
            >
              <IconifyIcon icon="lucide:bar-chart-2" :width="15" :height="15" />
              <span>{{ $t('page.workspace.goAnalytics') }}</span>
            </a-button>
          </div>
        </div>
      </div>

      <!-- 快捷入口（语义色分组） -->
      <Card class="mb-4" :body-style="{ padding: '16px 16px 4px' }">
        <template #title>{{ $t('page.workspace.quickAccess.title') }}</template>
        <Row :gutter="12">
          <Col v-for="link in QUICK_LINKS" :key="link.path" :xs="12" :sm="8" :lg="6">
            <div
              class="border-border group mb-3 flex cursor-pointer items-center gap-3 rounded-[10px] border px-3.5 py-3 transition-all duration-200 hover:border-primary/40"
              style="background: hsl(var(--primary) / 3%)"
              role="button"
              tabindex="0"
              @click="router.push(link.path)"
              @keydown.enter="router.push(link.path)"
            >
              <span
                class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-lg"
                :class="badgeClass(link.tone)"
              >
                <IconifyIcon :icon="link.icon" :width="17" :height="17" />
              </span>
              <span class="min-w-0 flex-1 truncate text-sm">{{ $t(link.labelKey) }}</span>
              <IconifyIcon
                icon="lucide:chevron-right"
                :width="14"
                :height="14"
                class="shrink-0 opacity-45 transition-transform duration-200 group-hover:translate-x-0.5"
              />
            </div>
          </Col>
        </Row>
      </Card>

      <!-- 三栏等高工作区：我的待办 / 我的站内信 / 我的活跃会话 -->
      <Row :gutter="16">
        <!-- 我的待办 -->
        <Col :xs="24" :lg="8" class="mb-4 flex lg:mb-0">
          <Card class="w-full lg:min-h-[340px]" :body-style="{ padding: '8px 16px 16px' }">
            <template #title>{{ $t('page.workspace.myTodos.title') }}</template>
            <template #extra>
              <a-button
                type="link"
                size="small"
                @click="router.push('/workflow/approval-center')"
              >
                {{ $t('page.workspace.myTodos.viewAll') }}
                <template v-if="todoCount > 0">({{ todoCount }})</template>
              </a-button>
            </template>
            <a-skeleton v-if="myTodosQuery.isLoading.value" active :paragraph="{ rows: 5 }" />
            <div
              v-else-if="myTodosQuery.isError.value"
              class="flex h-[240px] items-center justify-center"
            >
              <Empty :image="simpleImage" :description="myTodosQuery.error.value?.message">
                <a-button size="small" @click="() => myTodosQuery.refetch()">
                  {{ $t('page.workspace.retry') }}
                </a-button>
              </Empty>
            </div>
            <div
              v-else-if="todoItems.length === 0"
              class="flex h-[240px] items-center justify-center"
            >
              <Empty :image="simpleImage" :description="$t('page.workspace.myTodos.empty')" />
            </div>
            <div v-else>
              <div
                v-for="(item, idx) in todoItems"
                :key="item.taskId || item.instanceId || idx"
                class="list-row cursor-pointer transition-opacity hover:opacity-85"
                role="button"
                tabindex="0"
                @click="router.push('/workflow/approval-center')"
                @keydown.enter="router.push('/workflow/approval-center')"
              >
                <div class="flex min-w-0 flex-1 items-center gap-2">
                  <Tag color="warning" class="!m-0 shrink-0">
                    {{ item.statusLabel || $t('page.workspace.myTodos.pendingStatus') }}
                  </Tag>
                  <span class="text-foreground truncate font-mono text-xs">
                    {{ $t('page.workspace.myTodos.instancePrefix') }} #{{ item.instanceId || item.taskId || '-' }}
                  </span>
                </div>
                <span class="list-row__time">
                  {{ formatCompactTime(item.createdAt as string | undefined) }}
                </span>
              </div>
            </div>
          </Card>
        </Col>

        <!-- 我的站内信 -->
        <Col :xs="24" :lg="8" class="mb-4 flex lg:mb-0">
          <Card class="w-full lg:min-h-[340px]" :body-style="{ padding: '8px 16px 16px' }">
            <template #title>{{ $t('page.workspace.myMessages.title') }}</template>
            <template #extra>
              <a-button type="link" size="small" @click="router.push('/inbox')">
                {{ $t('page.workspace.myMessages.viewAll') }}
                <template v-if="unreadCount > 0">({{ unreadCount }})</template>
              </a-button>
            </template>
            <a-skeleton
              v-if="inboxRecentQuery.isLoading.value"
              active
              :paragraph="{ rows: 5 }"
            />
            <div
              v-else-if="inboxRecentQuery.isError.value"
              class="flex h-[240px] items-center justify-center"
            >
              <Empty :image="simpleImage" :description="inboxRecentQuery.error.value?.message">
                <a-button size="small" @click="() => inboxRecentQuery.refetch()">
                  {{ $t('page.workspace.retry') }}
                </a-button>
              </Empty>
            </div>
            <div
              v-else-if="inboxItems.length === 0"
              class="flex h-[240px] items-center justify-center"
            >
              <Empty :image="simpleImage" :description="$t('page.workspace.myMessages.empty')" />
            </div>
            <div v-else>
              <div
                v-for="item in inboxItems"
                :key="item.id"
                class="list-row cursor-pointer transition-opacity hover:opacity-85"
                @click="router.push('/inbox')"
              >
                <span
                  class="list-row__dot"
                  :class="{ 'list-row__dot--unread': item.status === 'RECEIVED' }"
                ></span>
                <span
                  class="list-row__title"
                  :class="{ 'list-row__title--unread': item.status === 'RECEIVED' }"
                >
                  {{ item.title || '-' }}
                </span>
                <span class="list-row__time">
                  {{ formatCompactTime(item.createdAt ?? '') }}
                </span>
              </div>
            </div>
          </Card>
        </Col>

        <!-- 我的活跃会话 -->
        <Col :xs="24" :lg="8" class="flex">
          <Card class="w-full lg:min-h-[340px]" :body-style="{ padding: '8px 16px 16px' }">
            <template #title>{{ $t('page.workspace.mySessions.title') }}</template>
            <template #extra>
              <a-button
                type="link"
                size="small"
                @click="router.push('/monitor/online-sessions')"
              >
                {{ $t('page.workspace.mySessions.manage') }}
              </a-button>
            </template>
            <a-skeleton v-if="sessionsQuery.isLoading.value" active :paragraph="{ rows: 5 }" />
            <div
              v-else-if="sessionsQuery.isError.value"
              class="flex h-[240px] items-center justify-center"
            >
              <Empty :image="simpleImage" :description="sessionsQuery.error.value?.message">
                <a-button size="small" @click="() => sessionsQuery.refetch()">
                  {{ $t('page.workspace.retry') }}
                </a-button>
              </Empty>
            </div>
            <div
              v-else-if="sessionItems.length === 0"
              class="flex h-[240px] items-center justify-center"
            >
              <Empty :image="simpleImage" :description="$t('page.workspace.mySessions.empty')" />
            </div>
            <div v-else>
              <div v-for="item in sessionItems" :key="item.jti" class="list-row">
                <div class="flex min-w-0 flex-1 items-center gap-2">
                  <Tag :color="item.clientType === 'app' ? 'purple' : 'blue'" class="!m-0">
                    {{
                      item.clientType === 'app'
                        ? $t('page.onlineSession.clientApp')
                        : $t('page.onlineSession.clientAdmin')
                    }}
                  </Tag>
                  <Tag v-if="item.current" color="success" class="!m-0">
                    {{ $t('page.onlineSession.currentSession') }}
                  </Tag>
                  <span class="truncate font-mono text-xs">{{ item.ipAddress || '-' }}</span>
                </div>
                <span class="list-row__time">
                  {{ formatCompactTime(item.loginAt ?? '') }}
                </span>
              </div>
            </div>
          </Card>
        </Col>
      </Row>
    </div>
  </Page>
</template>

<style scoped>
.list-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 4px;
  border-bottom: 1px solid hsl(var(--border));
}
.list-row:last-child {
  border-bottom: none;
}
.list-row__dot {
  flex-shrink: 0;
  width: 6px;
  height: 6px;
  background: transparent;
  border-radius: 50%;
}
.list-row__dot--unread {
  background: hsl(var(--primary));
}
.list-row__title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
}
.list-row__title--unread {
  font-weight: 600;
}
.list-row__time {
  flex-shrink: 0;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  opacity: 0.65;
}
</style>
