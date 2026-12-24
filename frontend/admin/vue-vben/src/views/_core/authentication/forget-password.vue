<script lang="ts" setup>
import type { VbenFormSchema } from '@vben/common-ui';

import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';

import { AuthenticationForgetPassword, z } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message } from 'ant-design-vue';

import { forgotPassword, resetPasswordByCode } from '#/api/composables';

defineOptions({ name: 'ForgetPassword' });

const router = useRouter();

// 后端是两步验证码流（react 基准：步骤 1 发验证码 → 步骤 2 验证码+新密码重置），
// 包内 ForgetPassword 是单表单 + submit 事件的形态，两步流在宿主侧换 schema 实现。
const step = ref<1 | 2>(1);
const identifier = ref('');
const loading = ref(false);

const formSchema = computed((): VbenFormSchema[] => {
  if (step.value === 1) {
    return [
      {
        component: 'VbenInput',
        componentProps: {
          placeholder: $t('page.auth.forgotIdentifierPlaceholder'),
          autocomplete: 'off',
        },
        fieldName: 'identifier',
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
      },
      fieldName: 'code',
      label: $t('page.auth.forgotCode'),
      rules: z.string().min(1, { message: $t('page.auth.forgotCodeRequired') }),
    },
    {
      component: 'VbenInputPassword',
      componentProps: {
        placeholder: $t('page.auth.forgotNewPasswordPlaceholder'),
        autocomplete: 'new-password',
      },
      fieldName: 'newPassword',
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
  <!-- 对齐 react/ele 两步找回密码流；复用包内 AuthenticationForgetPassword 的
       标题/描述/提交钮/返回登录钮（loginPath 默认 /auth/login 与本端一致）。
       title 显式传入以避开包内默认文案自带的 emoji 后缀。 -->
  <div
    class="rounded-3xl border border-border bg-card p-8 shadow-[0_8px_30px_rgba(15,23,42,0.06)] dark:shadow-[0_12px_40px_rgba(0,0,0,0.45)]"
  >
    <AuthenticationForgetPassword
      :form-schema="formSchema"
      :loading="loading"
      :sub-title="$t('page.auth.forgotDesc')"
      :submit-button-text="$t(step === 1 ? 'page.auth.forgotSendCode' : 'page.auth.forgotReset')"
      :title="$t('page.auth.forgetPassword')"
      @submit="handleSubmit"
    />
  </div>
</template>
