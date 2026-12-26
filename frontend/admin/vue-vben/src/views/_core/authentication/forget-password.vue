<script lang="ts" setup>
import type { VbenFormSchema } from '@vben/common-ui';

import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';

import { AuthenticationForgetPassword, z } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message } from 'ant-design-vue';

import { forgotPassword, resetPasswordByCode } from '#/api/composables';

defineOptions({ name: 'ForgetPassword' });

const router = useRouter();
const forgetRef = ref<InstanceType<typeof AuthenticationForgetPassword>>();

// 后端是两步验证码流（react 基准：步骤 1 发验证码 → 步骤 2 验证码+新密码重置），
// 包内 ForgetPassword 是单表单 + submit 事件的形态，两步流在宿主侧换 schema 实现。
const step = ref<1 | 2>(1);
const identifier = ref('');
const loading = ref(false);

onMounted(() => {
  // 对齐三端登录页：垂直布局 + 顶部标签
  forgetRef.value?.getFormApi()?.setState({ layout: 'vertical' });
});

const formSchema = computed((): VbenFormSchema[] => {
  if (step.value === 1) {
    return [
      {
        component: 'VbenInput',
        componentProps: {
          placeholder: $t('page.auth.forgotIdentifierPlaceholder'),
          autocomplete: 'off',
          class: 'h-11 rounded-lg',
        },
        fieldName: 'identifier',
        hideLabel: false,
        label: $t('page.auth.forgotIdentifier'),
        rules: z.string().min(1, { message: $t('page.auth.forgotIdentifierRequired') }),
      },
    ];
  }
  return [
    {
      component: 'VbenInput',
      componentProps: {
        placeholder: $t('page.auth.forgotCodePlaceholder'),
        autocomplete: 'off',
        class: 'h-11 rounded-lg',
      },
      fieldName: 'code',
      hideLabel: false,
      label: $t('page.auth.forgotCode'),
      rules: z.string().min(1, { message: $t('page.auth.forgotCodeRequired') }),
    },
    {
      component: 'VbenInputPassword',
      componentProps: {
        placeholder: $t('page.auth.forgotNewPasswordPlaceholder'),
        autocomplete: 'new-password',
        class: 'h-11 rounded-lg',
      },
      fieldName: 'newPassword',
      hideLabel: false,
      label: $t('page.auth.forgotNewPassword'),
      rules: z.string().min(1, { message: $t('page.auth.forgotNewPasswordRequired') }),
    },
  ];
});

async function handleSubmit(values: Record<string, any>) {
  loading.value = true;
  try {
    if (step.value === 1) {
      await forgotPassword(values.identifier as string);
      identifier.value = values.identifier as string;
      step.value = 2;
      message.success($t('page.auth.forgotCodeSent'));
    } else {
      await resetPasswordByCode({
        identifier: identifier.value,
        code: values.code as string,
        new_password: values.newPassword as string,
      });
      message.success($t('page.auth.forgotResetSuccess'));
      await router.push('/auth/login');
    }
  } catch (err: any) {
    // 原始错误必须留在控制台：展示给用户的是归一化文案
    console.error('forgot password flow failed', err);
    message.error(
      err?.message ||
        $t(step.value === 1 ? 'page.auth.forgotSendFailed' : 'page.auth.forgotResetFailed'),
    );
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <!-- 对齐 react / vue-element：标题与两步找回密码表单统一收进 24px 卡片，
       显式覆写 #title 插槽以去除包内默认文案自带的 emoji 后缀。 -->
  <div
    class="rounded-3xl border border-border bg-card p-8 sm:p-9 shadow-[0_8px_30px_rgba(15,23,42,0.06)] dark:shadow-[0_12px_40px_rgba(0,0,0,0.45)]"
  >
    <AuthenticationForgetPassword
      ref="forgetRef"
      class="forgot-auth-form"
      :form-schema="formSchema"
      :loading="loading"
      :sub-title="$t('page.auth.forgotDesc')"
      :submit-button-text="$t(step === 1 ? 'page.auth.forgotSendCode' : 'page.auth.forgotReset')"
      :title="$t('page.auth.forgotTitle')"
      @submit="handleSubmit"
    >
      <template #title>
        <span class="text-[28px] font-bold leading-tight tracking-[-0.4px]">
          {{ $t('page.auth.forgotTitle') }}
        </span>
      </template>
    </AuthenticationForgetPassword>

    <div class="mt-5 text-center">
      <button
        type="button"
        class="cursor-pointer border-0 bg-transparent text-[13px] text-[color:var(--gowind-primary-text)] transition-opacity hover:opacity-80"
        @click="router.push('/auth/login')"
      >
        {{ $t('page.auth.backToLogin') }}
      </button>
    </div>
  </div>
</template>

<style>
.forgot-auth-form form label {
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 500;
  color: #374151;
}
html.dark .forgot-auth-form form label {
  color: #dce3ed;
}
.forgot-auth-form button[aria-label='submit'] {
  height: 44px;
  border-radius: 8px;
}
/* 隐藏包内硬编码 $t('common.back') 的返回按钮（.forgot-auth-form 即组件根 div） */
.forgot-auth-form > div:last-child > button:not([aria-label='submit']) {
  display: none;
}
</style>
