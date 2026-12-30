<script setup lang="ts">
import type { FormInstance } from 'ant-design-vue';

import { computed, reactive, ref } from 'vue';

import { $t } from '@vben/locales';

import { Button, Form, FormItem, InputPassword, notification } from 'ant-design-vue';
import { CheckCircle2, Lock, XCircle } from 'lucide-vue-next';

import { useChangePassword } from '#/api';
import { useAuthStore } from '#/stores';

const { mutateAsync: changePassword } = useChangePassword();
const authStore = useAuthStore();

const formRef = ref<FormInstance>();
const submitLoading = ref(false);

const formState = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
});

const strength = computed(() => {
  const pwd = formState.newPassword;
  const rules = [
    { key: 'len', label: $t('page.user.ruleLen8'), ok: pwd.length >= 8 },
    { key: 'letter', label: $t('page.user.ruleLetter'), ok: /[A-Za-z]/.test(pwd) },
    { key: 'digit', label: $t('page.user.ruleDigit'), ok: /\d/.test(pwd) },
    { key: 'special', label: $t('page.user.ruleSpecial'), ok: /[^A-Za-z0-9]/.test(pwd) },
  ];
  const score = rules.filter((r) => r.ok).length;
  const meta =
    score <= 1
      ? { text: $t('page.user.strengthWeak'), color: 'bg-rose-500', textColor: 'text-rose-500' }
      : score === 2
        ? { text: $t('page.user.strengthFair'), color: 'bg-amber-500', textColor: 'text-amber-500' }
        : score === 3
          ? { text: $t('page.user.strengthStrong'), color: 'bg-blue-500', textColor: 'text-blue-500' }
          : { text: $t('page.user.strengthVeryStrong'), color: 'bg-emerald-500', textColor: 'text-emerald-500' };
  return { rules, score, meta };
});

async function handleSubmit() {
  try {
    await formRef.value?.validate();
  } catch {
    return;
  }

  if (formState.newPassword !== formState.confirmPassword) {
    notification.error({
      message: $t('ui.notification.password_mismatch'),
    });
    return;
  }

  submitLoading.value = true;
  try {
    await changePassword({
      oldPassword: formState.oldPassword,
      newPassword: formState.newPassword,
    });

    // 后端改密成功即吊销本人全部会话（含当前会话），前端同步 forceLogout
    // （不调已失效的 logout API），由路由守卫重定向到登录页。
    notification.success({
      message: $t('ui.notification.password_changed'),
    });
    formState.oldPassword = '';
    formState.newPassword = '';
    formState.confirmPassword = '';
    authStore.forceLogout();
  } catch (error: any) {
    console.error('Failed to change password:', error);
    notification.error({
      message: error?.message || $t('ui.notification.update_failed'),
    });
  } finally {
    submitLoading.value = false;
  }
}
</script>

<template>
  <div
    class="max-w-[540px] rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
  >
    <div
      class="mb-4 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
    >
      <Lock class="h-3.5 w-3.5" />
      <span>{{ $t('page.user.editPasswordTitle') }}</span>
    </div>

    <Form ref="formRef" layout="vertical" :model="formState">
      <FormItem
        name="oldPassword"
        :label="$t('page.user.form.oldPassword')"
        :rules="[{ required: true, message: $t('page.user.form.oldPassword') }]"
      >
        <InputPassword
          v-model:value="formState.oldPassword"
          :placeholder="$t('ui.placeholder.input')"
        />
      </FormItem>

      <FormItem
        name="newPassword"
        :label="$t('page.user.form.newPassword')"
        :rules="[{ required: true, message: $t('page.user.form.newPassword') }]"
      >
        <InputPassword
          v-model:value="formState.newPassword"
          :placeholder="$t('ui.placeholder.input')"
        />
      </FormItem>

      <div
        v-if="formState.newPassword"
        class="mb-4 rounded-md border border-slate-200 bg-white/80 p-3 dark:border-[#243247] dark:bg-[#131c2e]"
      >
        <div class="mb-2 flex items-center justify-between text-xs">
          <span class="text-slate-500 dark:text-slate-400">{{ $t('page.user.passwordStrength') }}</span>
          <span :class="['font-medium', strength.meta.textColor]">
            {{ strength.meta.text }}
          </span>
        </div>
        <div class="mb-2.5 grid grid-cols-4 gap-1.5">
          <div
            v-for="idx in 4"
            :key="idx"
            :class="[
              'h-1.5 rounded-full transition-colors',
              idx <= strength.score
                ? strength.meta.color
                : 'bg-slate-200 dark:bg-slate-700/60',
            ]"
          />
        </div>
        <div class="flex flex-wrap gap-x-4 gap-y-1 text-xs">
          <span
            v-for="rule in strength.rules"
            :key="rule.key"
            :class="[
              'inline-flex items-center gap-1',
              rule.ok
                ? 'text-emerald-600 dark:text-emerald-400'
                : 'text-slate-400 dark:text-slate-500',
            ]"
          >
            <CheckCircle2 v-if="rule.ok" class="h-3.5 w-3.5" />
            <XCircle v-else class="h-3.5 w-3.5" />
            {{ rule.label }}
          </span>
        </div>
      </div>

      <FormItem
        name="confirmPassword"
        :label="$t('page.user.form.confirmPassword')"
        :rules="[{ required: true, message: $t('page.user.form.confirmPassword') }]"
        class="!mb-5"
      >
        <InputPassword
          v-model:value="formState.confirmPassword"
          :placeholder="$t('ui.placeholder.input')"
        />
      </FormItem>

      <div
        class="flex items-center justify-between border-t border-slate-200 pt-4 dark:border-[#243247]"
      >
        <span class="text-xs text-slate-500 dark:text-slate-400">
          {{ $t('page.user.reloginAfterChange') }}
        </span>
        <Button type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ $t('page.user.button.updatePassword') }}
        </Button>
      </div>
    </Form>
  </div>
</template>
