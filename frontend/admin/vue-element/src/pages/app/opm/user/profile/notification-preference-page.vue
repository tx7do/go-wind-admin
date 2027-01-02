<template>
  <div class="max-w-[760px] space-y-4">
    <!-- 卡片 1：静音时段 -->
    <div
      class="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div class="flex items-start justify-between gap-4">
        <div class="flex items-start gap-3">
          <div
            class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600 dark:bg-blue-500/15 dark:text-blue-400"
          >
            <IconifyIcon icon="ri:time-line" class="text-base" />
          </div>
          <div>
            <div class="text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ $t("pages.user.profile.notification.quietTitle") }}
            </div>
            <div class="mt-1 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
              {{ $t("pages.user.profile.notification.quietDesc") }}
            </div>
          </div>
        </div>
        <ElSwitch
          v-model="quietEnabled"
          inline-prompt
          :active-text="$t('pages.user.profile.notification.on')"
          :inactive-text="$t('pages.user.profile.notification.off')"
        />
      </div>

      <div
        v-if="quietEnabled"
        class="mt-4 flex flex-wrap items-center gap-3 border-t border-slate-200 pt-4 dark:border-[#243247]"
      >
        <span class="text-xs text-slate-500 dark:text-slate-400">
          {{ $t("pages.user.profile.notification.quietTimeRange") }}
        </span>
        <!-- 两个独立单点选择器而非 is-range：EP 的 range 时间选择器对 start>end（跨零点）的
             合法窗口会在挂载时把值改写成 00:00/23:00（实测 EP 2.14），单点选择器无此问题 -->
        <ElTimePicker
          v-model="quietStart"
          format="HH:mm"
          :minute-step="5"
          :clearable="false"
          :placeholder="$t('pages.user.profile.notification.startTime')"
          style="width: 120px"
        />
        <span class="text-slate-400">→</span>
        <ElTimePicker
          v-model="quietEnd"
          format="HH:mm"
          :minute-step="5"
          :clearable="false"
          :placeholder="$t('pages.user.profile.notification.endTime')"
          style="width: 120px"
        />
        <span class="text-[11px] text-slate-400 dark:text-slate-500">
          {{ $t("pages.profile.dndCrossMidnightTip") }}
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
          <IconifyIcon icon="ri:notification-3-line" class="text-slate-500 dark:text-slate-400" />
          <span class="text-sm font-semibold text-slate-900 dark:text-slate-100">
            {{ $t("pages.user.profile.notification.muteTitle") }}
          </span>
          <ElTag type="primary" size="small" class="!m-0 !rounded-full font-mono text-[11px]">
            {{ mutedCategoryIds.length }}/{{ allCategoryIds.length }}
          </ElTag>
        </div>
        <div v-if="categoryOptions.length > 0" class="flex items-center gap-1">
          <ElButton
            link
            type="primary"
            size="small"
            class="!h-auto !px-1.5 !py-0 !text-xs"
            @click="mutedCategoryIds = [...allCategoryIds]"
          >
            {{ $t("pages.profile.selectAll") }}
          </ElButton>
          <ElButton
            link
            type="primary"
            size="small"
            class="!h-auto !px-1.5 !py-0 !text-xs"
            @click="mutedCategoryIds = []"
          >
            {{ $t("pages.profile.clearAll") }}
          </ElButton>
        </div>
      </div>

      <p class="mb-3 text-xs text-slate-500 dark:text-slate-400">
        {{ $t("pages.user.profile.notification.muteDesc") }}
      </p>

      <ElCheckboxGroup
        v-if="categoryOptions.length > 0"
        v-model="mutedCategoryIds"
        class="grid w-full grid-cols-2 gap-2.5 sm:grid-cols-3 md:grid-cols-4"
      >
        <label
          v-for="opt in categoryOptions"
          :key="opt.value"
          class="flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2.5 text-xs transition-colors"
          :class="
            mutedCategoryIds.includes(opt.value)
              ? 'border-blue-500/70 bg-blue-500/15 text-slate-900 dark:border-blue-400/70 dark:bg-blue-500/20 dark:text-white'
              : 'border-slate-200 bg-white text-slate-700 hover:border-blue-400/60 dark:border-[color:var(--gowind-border-subtle)] dark:bg-[color:var(--gowind-surface-subtle)] dark:text-slate-300 dark:hover:border-blue-400/40 dark:hover:bg-[color:var(--gowind-surface-subtle-hover)]'
          "
        >
          <ElCheckbox :value="opt.value" class="!mr-0 !h-auto" />
          <span class="truncate font-medium">{{ opt.label }}</span>
        </label>
      </ElCheckboxGroup>
      <div v-else class="py-4 text-center text-xs text-slate-400">
        {{ $t("pages.user.profile.notification.noCategories") }}
      </div>
    </div>

    <!-- 底部操作栏 -->
    <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
      <span class="text-xs text-slate-500 dark:text-slate-400">
        {{ $t("pages.user.profile.notification.transactionalNote") }}
      </span>
      <ElButton type="primary" :loading="saving" @click="handleSave">
        {{ $t("pages.user.profile.notification.save") }}
      </ElButton>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from "vue";
import { Icon as IconifyIcon } from "@iconify/vue";
import { ElCheckbox, ElCheckboxGroup, ElMessage } from "element-plus";
import {
  useMyNotificationPreference,
  useMyNotifiableCategories,
  useUpdateMyNotificationPreference,
} from "@/api/composables/notification-preference";
import { $t } from "@go-wind/admin-element";

/**
 * 个人中心「通知偏好」（通知域 P3）：
 *  - 静音时段只抑制 SSE 实时推送，消息仍进收件箱；
 *  - 分类退订只约束全员广播，点对点定向发送不受影响。
 * 验证码等事务性出站邮件不经偏好层，不受本页任何配置影响。
 */

const quietEnabled = ref(false);
// 起/止各自独立绑定（el-time-picker 单点）：跨零点窗口（start>end）是合法配置
const quietStart = ref<Date>(minutesToDate(1320));
const quietEnd = ref<Date>(minutesToDate(480));
const mutedCategoryIds = ref<string[]>([]);
const saving = ref(false);

const { data: prefData } = useMyNotificationPreference();
const { data: categoriesData } = useMyNotifiableCategories();

const updateMutation = useUpdateMyNotificationPreference();

const categoryOptions = computed(() =>
  (categoriesData.value?.items ?? []).map((c) => ({
    label: c.name ?? "",
    value: String(c.id ?? ""),
  })),
);
const allCategoryIds = computed(() => categoryOptions.value.map((c) => c.value));

function minutesToDate(minutes: number): Date {
  const d = new Date();
  d.setHours(Math.floor(minutes / 60), minutes % 60, 0, 0);
  return d;
}

function dateToMinutes(value: Date | undefined): number | undefined {
  if (!(value instanceof Date) || Number.isNaN(value.getTime())) return undefined;
  return value.getHours() * 60 + value.getMinutes();
}

// 服务端状态到达/变化时回填本地编辑态（保存成功后的 refetch 也会走这里）
watch(
  prefData,
  (pref) => {
    if (!pref) return;
    quietEnabled.value = !!pref.quietEnabled;
    quietStart.value = minutesToDate(pref.quietStartMinute ?? 1320);
    quietEnd.value = minutesToDate(pref.quietEndMinute ?? 480);
    mutedCategoryIds.value = [...(pref.mutedCategoryIds ?? [])];
  },
  { immediate: true },
);

async function handleSave() {
  const startMinute = dateToMinutes(quietStart.value);
  const endMinute = dateToMinutes(quietEnd.value);
  if (quietEnabled.value && (startMinute === undefined || endMinute === undefined)) {
    ElMessage.warning($t("pages.user.profile.notification.quietTimeRequired"));
    return;
  }
  if (quietEnabled.value && startMinute === endMinute) {
    ElMessage.warning($t("pages.user.profile.notification.quietZeroWidth"));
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
    ElMessage.success($t("pages.user.profile.notification.saveSuccess"));
  } catch (error: any) {
    console.error("Failed to save notification preferences:", error);
    ElMessage.error(error?.message || $t("pages.user.profile.notification.saveFailed"));
  } finally {
    saving.value = false;
  }
}
</script>
