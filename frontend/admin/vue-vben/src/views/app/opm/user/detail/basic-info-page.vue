<script setup lang="ts">
import { ref, watch } from 'vue';

import {
  Clock,
  FileText,
  Mail,
  Phone,
  Users,
} from 'lucide-vue-next';
import { $t } from '@vben/locales';
import { useAccessStore } from '@vben/stores';
import { formatDateTime } from '@vben/utils';

import { Spin, Tag, TypographyText } from 'ant-design-vue';
import UserAvatar from '#/components/UserAvatar/index.vue';

import {
  type identityservicev1_User as User,
  fetchUser,
  genderToColor,
  genderToName,
  userStatusToColor,
  userStatusToName,
} from '#/api';
import { parseResourceHiddenFields } from '#/utils';

const props = defineProps({
  userId: { type: String, default: undefined },
});

const data = ref<User>();
const loading = ref(false);

// 字段权限：User 资源上被隐藏的字段整项不渲染（隐藏集仅随登录聚合，取一次快照）
const userHiddenFields = parseResourceHiddenFields(
  useAccessStore().hiddenFields,
  'User',
);

// 默认头像由 <UserAvatar> 统一处理

async function reload() {
  if (!props.userId) {
    data.value = undefined;
    return;
  }
  loading.value = true;
  try {
    data.value = await fetchUser({ id: props.userId });
  } catch (error) {
    console.error('Failed to load user basic info:', error);
  } finally {
    loading.value = false;
  }
}

watch(
  () => props.userId,
  () => {
    reload();
  },
  { immediate: true },
);
</script>

<template>
  <div v-if="loading" class="flex justify-center p-12">
    <Spin size="large" />
  </div>
  <div v-else-if="data" class="space-y-4 p-1">
    <!-- 顶部用户概览横幅 -->
    <div
      class="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div class="flex items-center gap-4">
        <UserAvatar :user="data" :size="72" :font-size="32" />
        <div class="space-y-1.5">
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-xl font-semibold text-slate-900 dark:text-slate-100">
              {{ data.realname || data.username }}
            </span>
            <Tag
              v-if="data.status"
              class="!m-0"
              :color="userStatusToColor(data.status)"
            >
              {{ userStatusToName(data.status) || data.status }}
            </Tag>
            <Tag class="!m-0" :color="genderToColor(data.gender)">
              {{ genderToName(data.gender) || '-' }}
            </Tag>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <TypographyText
              class="!mb-0 inline-flex items-center rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
              :copyable="{ text: data.username || '' }"
            >
              @{{ data.username }}
            </TypographyText>
            <Tag
              v-for="role in data.roleNames || []"
              :key="role"
              class="!m-0"
              color="purple"
            >
              {{ role }}
            </Tag>
          </div>
        </div>
      </div>
    </div>

    <!-- 分组信息卡片（2×2 响应网格） -->
    <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <!-- 卡片 1：账号与联系方式 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          <Mail class="size-3.5" />
          <span>{{ $t('page.user.sectionAccountContact') }}</span>
        </div>
        <div class="divide-y divide-slate-200/70 dark:divide-[#1e293b]">
          <div class="flex items-start justify-between gap-4 py-2 text-sm">
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.nickname') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <span v-if="data.nickname">{{ data.nickname }}</span>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>

          <div
            v-if="!userHiddenFields.has('email')"
            class="flex items-start justify-between gap-4 py-2 text-sm"
          >
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.email') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <TypographyText
                v-if="data.email"
                class="!mb-0 font-mono text-xs text-slate-800 dark:text-slate-200"
                :copyable="{ text: data.email }"
              >
                {{ data.email }}
              </TypographyText>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>

          <div
            v-if="!userHiddenFields.has('mobile')"
            class="flex items-start justify-between gap-4 py-2 text-sm"
          >
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.mobile') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <TypographyText
                v-if="data.mobile"
                class="!mb-0 inline-flex items-center gap-1 font-mono text-xs tabular-nums text-slate-800 dark:text-slate-200"
                :copyable="{ text: data.mobile }"
              >
                <Phone class="inline size-3 text-slate-400" />
                {{ data.mobile }}
              </TypographyText>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>

          <div
            v-if="!userHiddenFields.has('region')"
            class="flex items-start justify-between gap-4 py-2 text-sm"
          >
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.region') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <span v-if="data.region">{{ data.region }}</span>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>

          <div
            v-if="!userHiddenFields.has('address')"
            class="flex items-start justify-between gap-4 py-2 text-sm"
          >
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.address') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <span v-if="data.address">{{ data.address }}</span>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 卡片 2：组织与权限 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          <Users class="size-3.5" />
          <span>{{ $t('page.user.sectionOrgPermission') }}</span>
        </div>
        <div class="divide-y divide-slate-200/70 dark:divide-[#1e293b]">
          <div class="flex items-start justify-between gap-4 py-2 text-sm">
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.tenantName') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <span v-if="data.tenantName">{{ data.tenantName }}</span>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>

          <div class="flex items-start justify-between gap-4 py-2 text-sm">
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.orgUnitName') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <div
                v-if="(data.orgUnitNames ?? []).length > 0"
                class="flex flex-wrap justify-end gap-1"
              >
                <Tag
                  v-for="org in data.orgUnitNames"
                  :key="org"
                  class="!m-0"
                >
                  {{ org }}
                </Tag>
              </div>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>

          <div class="flex items-start justify-between gap-4 py-2 text-sm">
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.positionName') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <div
                v-if="(data.positionNames ?? []).length > 0"
                class="flex flex-wrap justify-end gap-1"
              >
                <Tag
                  v-for="pos in data.positionNames"
                  :key="pos"
                  class="!m-0"
                  color="blue"
                >
                  {{ pos }}
                </Tag>
              </div>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>

          <div class="flex items-start justify-between gap-4 py-2 text-sm">
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.roleNames') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <div
                v-if="(data.roleNames ?? []).length > 0"
                class="flex flex-wrap justify-end gap-1"
              >
                <Tag
                  v-for="role in data.roleNames"
                  :key="role"
                  class="!m-0"
                  color="purple"
                >
                  {{ role }}
                </Tag>
              </div>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 卡片 3：登录与时间 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          <Clock class="size-3.5" />
          <span>{{ $t('page.user.sectionLoginTime') }}</span>
        </div>
        <div class="divide-y divide-slate-200/70 dark:divide-[#1e293b]">
          <div class="flex items-start justify-between gap-4 py-2 text-sm">
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('ui.table.createdAt') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <span class="font-mono text-xs tabular-nums">
                {{ data.createdAt ? formatDateTime(data.createdAt) : '-' }}
              </span>
            </div>
          </div>

          <div
            v-if="!userHiddenFields.has('lastLoginAt')"
            class="flex items-start justify-between gap-4 py-2 text-sm"
          >
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.lastLoginAt') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <span class="font-mono text-xs tabular-nums">
                {{ data.lastLoginAt ? formatDateTime(data.lastLoginAt) : '-' }}
              </span>
            </div>
          </div>

          <div
            v-if="!userHiddenFields.has('lastLoginIp')"
            class="flex items-start justify-between gap-4 py-2 text-sm"
          >
            <span class="shrink-0 text-slate-500 dark:text-slate-400">
              {{ $t('page.user.detail.desc.lastLoginIp') }}
            </span>
            <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
              <TypographyText
                v-if="data.lastLoginIp"
                class="!mb-0 font-mono text-xs tabular-nums text-slate-800 dark:text-slate-200"
                :copyable="{ text: data.lastLoginIp }"
              >
                {{ data.lastLoginIp }}
              </TypographyText>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 卡片 4：备注说明 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
        >
          <FileText class="size-3.5" />
          <span>{{ $t('page.user.sectionRemark') }}</span>
        </div>
        <div class="py-2 text-sm leading-relaxed text-slate-700 dark:text-slate-300">
          <span v-if="data.remark">{{ data.remark }}</span>
          <span v-else class="text-slate-400">{{ $t('page.user.noRemark') }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
