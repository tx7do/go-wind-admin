<template>
  <div class="max-w-[720px] space-y-4">
    <!-- 卡片 1：登录密码 -->
    <div
      class="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div class="flex items-center justify-between gap-4">
        <div class="flex items-start gap-3.5">
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600 dark:bg-blue-500/15 dark:text-blue-400"
          >
            <IconifyIcon icon="ri:lock-password-line" class="text-lg" />
          </div>
          <div class="min-w-0">
            <div class="text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ $t("pages.user.secureSetting.accountPassword") }}
            </div>
            <div class="mt-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.user.secureSetting.accountPasswordDesc") }}
            </div>
          </div>
        </div>
        <ElButton size="small" @click="emit('switchTab', '2')">
          {{ $t("pages.user.secureSetting.modify") }}
        </ElButton>
      </div>
    </div>

    <!-- 卡片 2：多因素认证 -->
    <div
      class="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div
        class="mb-3 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
      >
        <IconifyIcon icon="ri:shield-check-line" class="text-sm" />
        <span>{{ $t("pages.profile.mfaSection") }}</span>
      </div>
      <MfaManagement />
    </div>
  </div>
</template>

<script lang="ts" setup>
import { Icon as IconifyIcon } from "@iconify/vue";
import { $t } from "@go-wind/admin-element";
import MfaManagement from "./MfaManagement.vue";

// 密保问题/备用邮箱等演示条目已移除：后端无对应能力。
// 手机/邮箱绑定状态展示在“账号绑定”页；修改密码入口跳转对应 tab。
const emit = defineEmits<{ switchTab: [key: string] }>();
</script>
