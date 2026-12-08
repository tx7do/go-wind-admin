<script lang="ts" setup>
import type {
  internal_messageservicev1_InternalMessageRecipient as InboxItem,
} from '#/api/generated/admin/service/v1';
import type {
  online_sessionservicev1_OnlineSession as OnlineSession,
} from '#/api/generated/admin/service/v1';

import { computed } from 'vue';
import { useRouter } from 'vue-router';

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

/**
 * 工作台：操作入口聚合页（概览组的第二页，与分析页的"数据洞察"分工）。
 * 与 react / vue-element 端同构：快捷入口 + 我的站内信 + 我的活跃会话。
 * 快捷入口不做权限过滤——与「菜单可见但禁止访问」口径一致，无权限由路由闸渲染 403。
 * 注意 Avatar/Row/Col/List/Empty 未在 registerGlobComp 全局注册，必须显式导入，
 * 否则 Vue 当未知元素静默不渲染（见 registerGlobComp.ts 注释）。
 */
const QUICK_LINKS = [
  { path: '/opm/users', labelKey: 'menu.opm.user', icon: 'lucide:user' },
  { path: '/permission/roles', labelKey: 'menu.permission.role', icon: 'lucide:users' },
  { path: '/permission/menus', labelKey: 'menu.permission.menu', icon: 'lucide:menu' },
  { path: '/system/dict', labelKey: 'menu.system.dict', icon: 'lucide:book-open' },
  { path: '/system/tasks', labelKey: 'menu.system.task', icon: 'lucide:clock' },
  { path: '/system/files', labelKey: 'menu.system.file', icon: 'lucide:folder' },
  { path: '/system/online-sessions', labelKey: 'menu.system.onlineSessions', icon: 'lucide:globe' },
  { path: '/log/login-audit-logs', labelKey: 'menu.log.loginAuditLog', icon: 'lucide:file-search' },
];

const router = useRouter();
const userStore = useUserStore();

// 问候时段与日期：挂载/语言切换时计算一次，避免跨午夜渲染抖动。
// vue-i18n 命名插值是单花括号（{name}），文案键已按此书写。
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

// 站内信未读数与最近消息：queryKey 与顶栏通知弹层口径一致，缓存天然共享。
// userInfo 未就绪时禁用查询：undefined 条目会被 PaginationQuery 剥掉，
// 请求变成无 recipient 过滤的租户级查询，列出其他用户的收件记录。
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
// total（uint64）经 protojson 是字符串：转数字供计数比较/展示
const unreadCount = computed(() => Number(unreadQuery.data.value?.total ?? 0));

const inboxRecentQuery = useListUserInbox(
  new PaginationQuery({
    paging: { page: 1, pageSize: 7 },
    formValues: { recipient_user_id: userStore.userInfo?.id.toString() },
    orderBy: ['-created_at'],
  }),
  { enabled: hasUserId },
);
const inboxItems = computed(
  () => (inboxRecentQuery.data.value?.items ?? []) as InboxItem[],
);

const sessionsQuery = useListMyOnlineSessions();
const sessionItems = computed(
  () => (sessionsQuery.data.value?.items ?? []) as OnlineSession[],
);
</script>

<template>
  <Page>
    <div class="workspace-page">
      <!-- 欢迎横幅：左侧问候 + 右侧紧凑状态摘要（对齐 react 基准） -->
      <Card class="mb-4">
        <div class="flex flex-wrap items-center justify-between gap-4">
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
              <div class="text-lg font-semibold">{{ greetingText }}</div>
              <div class="mt-1 text-xs opacity-65">{{ todayText }}</div>
            </div>
          </div>
          <div class="flex shrink-0 items-center gap-6">
            <div
              class="cursor-pointer text-right"
              role="button"
              tabindex="0"
              @click="router.push('/internal-message/inbox')"
              @keydown.enter="router.push('/internal-message/inbox')"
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
              class="cursor-pointer text-right"
              role="button"
              tabindex="0"
              @click="router.push('/system/online-sessions')"
              @keydown.enter="router.push('/system/online-sessions')"
            >
              <div class="text-muted-foreground text-xs">
                {{ $t('page.workspace.mySessions.title') }}
              </div>
              <div class="text-[22px] font-semibold leading-tight tabular-nums">
                {{ sessionItems.length }}
              </div>
            </div>
          </div>
        </div>
      </Card>

      <!-- 快捷入口 -->
      <Card class="mb-4" :body-style="{ paddingTop: '12px' }">
        <template #title>{{ $t('page.workspace.quickAccess.title') }}</template>
        <Row :gutter="12">
          <Col
            v-for="link in QUICK_LINKS"
            :key="link.path"
            :xs="12"
            :sm="8"
            :lg="6"
          >
            <div
              class="quick-item"
              role="button"
              tabindex="0"
              @click="router.push(link.path)"
              @keydown.enter="router.push(link.path)"
            >
              <span class="quick-item__badge">
                <IconifyIcon
                  :icon="link.icon"
                  :width="18"
                  :height="18"
                  class="quick-item__icon"
                />
              </span>
              <span class="min-w-0 flex-1 truncate text-sm">{{ $t(link.labelKey) }}</span>
              <IconifyIcon
                icon="lucide:chevron-right"
                :width="14"
                :height="14"
                class="quick-item__arrow"
              />
            </div>
          </Col>
        </Row>
      </Card>

      <Row :gutter="16">
        <!-- 我的站内信 / 我的活跃会话：两列等高——Col 转 flex 让 Card 纵向撑满（Row
             默认 align-items:stretch，两 Col 高度本就相同，Card 不撑满才显参差）；
             lg 起给共同 min-height 整体拉高（站内信 7 行正好填满），窄屏单列不设免留白 -->
        <Col :xs="24" :lg="12" class="mb-4 flex lg:mb-0">
          <Card class="w-full lg:min-h-[360px]">
            <template #title>{{ $t('page.workspace.myMessages.title') }}</template>
            <template #extra>
              <a-button
                type="link"
                size="small"
                @click="router.push('/internal-message/inbox')"
              >
                {{ $t('page.workspace.myMessages.viewAll') }}
                <template v-if="unreadCount > 0">({{ unreadCount }})</template>
              </a-button>
            </template>
            <Empty
              v-if="inboxRecentQuery.isError.value"
              :description="inboxRecentQuery.error.value?.message"
            />
            <Empty
              v-else-if="inboxItems.length === 0"
              :description="$t('page.workspace.myMessages.empty')"
            />
            <div v-else>
              <div
                v-for="item in inboxItems"
                :key="item.id"
                class="list-row cursor-pointer"
                @click="router.push('/internal-message/inbox')"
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
                  {{ formatDateTime(item.createdAt ?? '') }}
                </span>
              </div>
            </div>
          </Card>
        </Col>

        <!-- 我的活跃会话 -->
        <Col :xs="24" :lg="12" class="flex">
          <Card class="w-full lg:min-h-[360px]">
            <template #title>{{ $t('page.workspace.mySessions.title') }}</template>
            <template #extra>
              <a-button
                type="link"
                size="small"
                @click="router.push('/system/online-sessions')"
              >
                {{ $t('page.workspace.mySessions.manage') }}
              </a-button>
            </template>
            <Empty
              v-if="sessionsQuery.isError.value"
              :description="sessionsQuery.error.value?.message"
            />
            <Empty
              v-else-if="sessionItems.length === 0"
              :description="$t('page.workspace.mySessions.empty')"
            />
            <div v-else>
              <div
                v-for="item in sessionItems"
                :key="item.jti"
                class="list-row"
              >
                <div class="flex min-w-0 flex-1 items-center gap-2">
                  <Tag :color="item.clientType === 'app' ? 'purple' : 'blue'">
                    {{
                      item.clientType === 'app'
                        ? $t('page.onlineSession.clientApp')
                        : $t('page.onlineSession.clientAdmin')
                    }}
                  </Tag>
                  <Tag v-if="item.current" color="success">
                    {{ $t('page.onlineSession.currentSession') }}
                  </Tag>
                  <span class="truncate text-sm">{{ item.ipAddress || '-' }}</span>
                </div>
                <span class="list-row__time">
                  {{ formatDateTime(item.loginAt ?? '') }}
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
.workspace-page {
  width: 100%;
}

.quick-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  margin-bottom: 12px;
  cursor: pointer;
  border-radius: 10px;
  border: 1px solid transparent;
  transition: background-color 0.2s ease, border-color 0.2s ease;
  /* 底色=前景色低透明度水洗（react 基准同语义：antd color-fill-quaternary→tertiary） */
  background: hsl(var(--foreground) / 6%);

  &:hover {
    background: hsl(var(--foreground) / 10%);
    border-color: hsl(var(--border));
  }

  &__badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    border-radius: 8px;
    background: hsl(var(--primary) / 12%);
  }

  &__icon {
    flex-shrink: 0;
    color: var(--gowind-primary-text);
  }

  &__arrow {
    flex-shrink: 0;
    opacity: 0.45;
  }
}

.list-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 4px;
  border-bottom: 1px solid hsl(var(--border)) /* 分隔线走主题边框变量 */;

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
      background: hsl(var(--primary));
    }
  }

  &__title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;

    &--unread {
      font-weight: 600;
    }
  }

  &__time {
    flex-shrink: 0;
    font-size: 12px;
    opacity: 0.65;
  }
}
</style>
