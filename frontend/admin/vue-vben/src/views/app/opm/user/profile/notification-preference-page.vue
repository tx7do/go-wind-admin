<script lang="ts" setup>
import { computed, ref, watch } from 'vue';

import { $t } from '@vben/locales';

import {
  Button,
  Checkbox,
  CheckboxGroup,
  message,
  Spin,
  Switch,
  Tag,
  TimePicker,
} from 'ant-design-vue';
import { Bell, Clock } from 'lucide-vue-next';

import {
  useMyNotifiableCategories,
  useMyNotificationPreference,
  useUpdateMyNotificationPreference,
} from '#/api';

/**
 * 个人中心「通知偏好」（通知域 P3）：
 *  - 静音时段只抑制 SSE 实时推送，消息仍进收件箱；
 *  - 分类退订只约束全员广播，点对点定向发送不受影响。
 * 验证码等事务性出站邮件不经偏好层，不受本页任何配置影响。
 */

const quietEnabled = ref(false);
// 起/止各自独立绑定（"HH:mm" 字符串）：跨零点窗口（start>end）是合法配置
const quietStart = ref<string>('22:00');
const quietEnd = ref<string>('08:00');
const mutedCategoryIds = ref<string[]>([]);
const saving = ref(false);

const { data: prefData, isLoading: prefLoading } = useMyNotificationPreference();
const { data: categoriesData } = useMyNotifiableCategories();

const updateMutation = useUpdateMyNotificationPreference();

const categoryOptions = computed(() =>
  (categoriesData.value?.items ?? []).map((c) => ({
    label: c.name ?? '',
    value: c.id ?? '',
  })),
);

const allCategoryIds = computed(() => categoryOptions.value.map((c) => c.value));

function timeToMinutes(value: string | undefined): number | undefined {
  if (!value) return undefined;
  const parts = value.split(':');
  const h = Number(parts[0]);
  const m = Number(parts[1]);
  if (Number.isNaN(h) || Number.isNaN(m)) return undefined;
  return h * 60 + m;
}

function minutesToTime(minutes: number): string {
  const h = Math.floor(minutes / 60)
    .toString()
    .padStart(2, '0');
  const m = (minutes % 60).toString().padStart(2, '0');
  return `${h}:${m}`;
}

// 服务端状态到达/变化时回填本地编辑态（保存成功后的 refetch 也会走这里）
watch(
  prefData,
  (pref) => {
    if (!pref) return;
    quietEnabled.value = !!pref.quietEnabled;
    quietStart.value = minutesToTime(pref.quietStartMinute ?? 1320);
    quietEnd.value = minutesToTime(pref.quietEndMinute ?? 480);
    mutedCategoryIds.value = [...(pref.mutedCategoryIds ?? [])];
  },
  { immediate: true },
);

async function handleSave() {
  const startMinute = timeToMinutes(quietStart.value);
  const endMinute = timeToMinutes(quietEnd.value);
  if (quietEnabled.value && (startMinute === undefined || endMinute === undefined)) {
    message.warning($t('page.user.profile.notification.quietTimeRequired'));
    return;
  }
  if (quietEnabled.value && startMinute === endMinute) {
    message.warning($t('page.user.profile.notification.quietZeroWidth'));
    return;
  }

  saving.value = true;
  try {
    await updateMutation.mutateAsync({
      quietEnabled: quietEnabled.value,
      quietStartMinute: startMinute,
      quietEndMinute: endMinute,
      mutedCategoryIds: mutedCategoryIds.value,
    });
    message.success($t('page.user.profile.notification.saveSuccess'));
  } catch (error: any) {
    console.error('Failed to save notification preferences:', error);
    message.error(error?.message || $t('page.user.profile.notification.saveFailed'));
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <Spin v-if="prefLoading" class="my-12 block" />

  <div v-else class="max-w-[760px] space-y-4">
    <!-- 卡片 1：静音时段 -->
    <div
      class="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div class="flex items-start justify-between gap-4">
        <div class="flex items-start gap-3">
          <div
            class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600 dark:bg-blue-500/15 dark:text-blue-400"
          >
            <Clock class="h-4 w-4" />
          </div>
          <div>
            <div class="text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ $t('page.user.profile.notification.quietTitle') }}
            </div>
            <div class="mt-1 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
              {{ $t('page.user.profile.notification.quietDesc') }}
            </div>
          </div>
        </div>
        <Switch
          v-model:checked="quietEnabled"
          :checked-children="$t('ui.switch.on')"
          :un-checked-children="$t('ui.switch.off')"
        />
      </div>

      <div
        v-if="quietEnabled"
        class="mt-4 flex flex-wrap items-center gap-3 border-t border-slate-200 pt-4 dark:border-[#243247]"
      >
        <span class="text-xs text-slate-500 dark:text-slate-400">
          {{ $t('page.user.profile.notification.quietTimeRange') }}
        </span>
        <!-- 两个独立单点选择器而非 TimeRangePicker：antd-vue 的范围时间选择器会把
             start>end（跨零点）的合法窗口交换/改写（实测 4.2.6），单点选择器无此问题 -->
        <TimePicker
          v-model:value="quietStart"
          value-format="HH:mm"
          format="HH:mm"
          :minute-step="5"
          :allow-clear="false"
          :placeholder="$t('page.user.profile.notification.startTime')"
          class="w-[120px] font-mono tabular-nums"
        />
        <span class="text-slate-400">→</span>
        <TimePicker
          v-model:value="quietEnd"
          value-format="HH:mm"
          format="HH:mm"
          :minute-step="5"
          :allow-clear="false"
          :placeholder="$t('page.user.profile.notification.endTime')"
          class="w-[120px] font-mono tabular-nums"
        />
        <span class="text-[11px] text-slate-400 dark:text-slate-500">
          {{ $t('page.user.dndCrossMidnightTip') }}
        </span>
      </div>
    </div>

    <!-- 卡片 2：分类退订（网格勾选卡片 + 全选/清空） -->
    <div
      class="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div
        class="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 pb-3 dark:border-[#243247]"
      >
        <div class="flex items-center gap-2">
          <Bell class="h-4 w-4 text-slate-500 dark:text-slate-400" />
          <span class="text-sm font-semibold text-slate-900 dark:text-slate-100">
            {{ $t('page.user.profile.notification.muteTitle') }}
          </span>
          <Tag color="blue" :bordered="false" class="!m-0 !rounded-full font-mono text-[11px]">
            {{ mutedCategoryIds.length }}/{{ allCategoryIds.length }}
          </Tag>
        </div>

        <div v-if="categoryOptions.length > 0" class="flex items-center gap-1">
          <Button
            type="link"
            size="small"
            class="!h-auto !px-1.5 !py-0 !text-xs"
            @click="mutedCategoryIds = [...allCategoryIds]"
          >
            {{ $t('page.user.selectAll') }}
          </Button>
          <Button
            type="link"
            size="small"
            class="!h-auto !px-1.5 !py-0 !text-xs"
            @click="mutedCategoryIds = []"
          >
            {{ $t('page.user.clearAll') }}
          </Button>
        </div>
      </div>

      <p class="mb-3 text-xs text-slate-500 dark:text-slate-400">
        {{ $t('page.user.profile.notification.muteDesc') }}
      </p>

      <CheckboxGroup
        v-if="categoryOptions.length > 0"
        v-model:value="mutedCategoryIds"
        class="!grid w-full grid-cols-2 gap-2.5 sm:grid-cols-3 md:grid-cols-4"
      >
        <label
          v-for="opt in categoryOptions"
          :key="opt.value"
          :class="[
            'flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2.5 text-xs transition-colors',
            mutedCategoryIds.includes(opt.value)
              ? 'border-blue-500/70 bg-blue-500/15 text-slate-900 dark:border-blue-400/70 dark:bg-blue-500/20 dark:text-white'
              : 'border-slate-200 bg-white text-slate-700 hover:border-blue-400/60 dark:border-[color:var(--gowind-border-subtle)] dark:bg-[color:var(--gowind-surface-subtle)] dark:text-slate-300 dark:hover:border-blue-400/40 dark:hover:bg-[color:var(--gowind-surface-subtle-hover)]',
          ]"
        >
          <Checkbox :value="opt.value" />
          <span class="truncate font-medium">{{ opt.label }}</span>
        </label>
      </CheckboxGroup>
      <div v-else class="py-4 text-center text-xs text-slate-400">
        {{ $t('page.user.profile.notification.noCategories') }}
      </div>
    </div>

    <!-- 底部操作栏 -->
    <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
      <span class="text-xs text-slate-500 dark:text-slate-400">
        {{ $t('page.user.profile.notification.transactionalNote') }}
      </span>
      <Button type="primary" :loading="saving" @click="handleSave">
        {{ $t('page.user.profile.notification.save') }}
      </Button>
    </div>
  </div>
</template>
