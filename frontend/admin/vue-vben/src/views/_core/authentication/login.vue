<script lang="ts" setup>
import type { VbenFormSchema } from '@vben/common-ui';

import { computed, h, onMounted, ref } from 'vue';

import { AuthenticationLogin, z } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message } from 'ant-design-vue';

import { useAuthStore } from '#/stores';
import { fetchGenerateCaptcha } from '#/api/composables';
import { ssoEnabled, startSsoLogin } from '#/api/composables/sso';
import { fetchTenantBranding } from '#/api/composables/tenant-branding';

defineOptions({ name: 'Login' });

const authStore = useAuthStore();
const authLoginRef = ref<InstanceType<typeof AuthenticationLogin>>();

// 验证码状态。渐进式（issue #1）：初始不要求验证码，后端对同一
// ip+用户名失败达阈值后的登录投递 CAPTCHA_REQUIRED reason，收到才亮
// 验证码输入与图片（图片拉取也随之懒加载）。
const captchaRequired = ref(false);
const captchaId = ref('');
const captchaImage = ref('');
const captchaLoading = ref(false);

// SSO 开关（后端未配置 OIDC 时按钮不渲染）
const ssoOn = ref(false);

// 登录模式：默认平台登录（避免选填租户框干扰心智与浏览器自动填充）
const loginMode = ref<'platform' | 'tenant'>('platform');

// 租户白标：租户编号输入失焦后拉取，命中替换欢迎标题
const tenantBranding = ref<{ found: boolean; name: string; logoUrl: string } | null>(null);

function handleModeChange(mode: 'platform' | 'tenant') {
  if (loginMode.value === mode) return;
  loginMode.value = mode;
  if (mode === 'platform') {
    tenantBranding.value = null;
  }
}

async function applyTenantBranding(event: any) {
  const trimmed = (event?.target?.value ?? '').trim();
  if (!trimmed) {
    tenantBranding.value = null;
    return;
  }
  try {
    const branding = await fetchTenantBranding(trimmed);
    tenantBranding.value = branding.found ? branding : null;
  } catch (brandingError) {
    // 白标是非关键路径：失败静默保持默认品牌，原始错误留控制台
    console.warn('fetch tenant branding failed', brandingError);
    tenantBranding.value = null;
  }
}

async function refreshCaptcha() {
  captchaLoading.value = true;
  try {
    const resp = await fetchGenerateCaptcha();
    captchaId.value = resp.captchaId ?? '';
    captchaImage.value = resp.imageBase64 ?? '';
  } catch (error) {
    console.error('Failed to refresh captcha:', error);
    // 验证码获取失败不阻断页面
  } finally {
    captchaLoading.value = false;
  }
}

onMounted(() => {
  // 切换为垂直表单布局：标签紧贴输入框上方（对齐 react / vue-element），
  // 避免 AuthenticationLogin 默认 horizontal 布局给 label 固定宽度挤成两行。
  authLoginRef.value?.getFormApi()?.setState({ layout: 'vertical' });
  if (captchaRequired.value) {
    refreshCaptcha();
  }
  // SSO 开关探测：失败/未配置都不显示按钮（非关键路径，静默降级）
  ssoEnabled()
    .then((v) => (ssoOn.value = v))
    .catch(() => (ssoOn.value = false));
});

async function handleSsoLogin() {
  try {
    await startSsoLogin();
  } catch (err: any) {
    // 原始错误必须留在控制台：展示给用户的是归一化文案
    console.error('start sso login failed', err);
    message.error(err?.message || $t('page.sso.failed'));
  }
}

// 验证码图片渲染函数（响应式读取 captchaImage / captchaLoading）
// 作为函数式组件传入 suffix，由 VbenRenderContent 通过 h() 渲染
const renderCaptchaImage = () =>
  h(
    'div',
    {
      role: 'button',
      tabindex: 0,
      'aria-label': $t('authentication.captchaRefresh'),
      title: $t('authentication.captchaRefresh'),
      onClick: () => {
        if (!captchaLoading.value) refreshCaptcha();
      },
      onKeydown: (e: KeyboardEvent) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          if (!captchaLoading.value) refreshCaptcha();
        }
      },
      style: {
        height: '36px',
        width: '110px',
        flexShrink: '0',
        cursor: 'pointer',
        borderRadius: '8px',
        overflow: 'hidden',
        border: '1px solid hsl(var(--border))',
        background: 'hsl(var(--input))',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
      },
    },
    captchaImage.value
      ? [
          h('img', {
            src: captchaImage.value,
            alt: 'captcha',
            style: {
              height: '100%',
              width: '100%',
              objectFit: 'cover',
            },
          }),
        ]
      : [
          h(
            'span',
            { style: { color: 'hsl(var(--muted-foreground))', fontSize: '12px' } },
            captchaLoading.value ? '...' : $t('authentication.captchaRefresh'),
          ),
        ],
  );

const formSchema = computed((): VbenFormSchema[] => {
  return [
    ...(loginMode.value === 'tenant'
      ? [
          {
            component: 'VbenInput',
            componentProps: {
              placeholder: $t('page.auth.tenantCodePlaceholder'),
              autocomplete: 'organization',
              class: 'h-11 rounded-lg',
              onBlur: applyTenantBranding,
            },
            fieldName: 'tenant_code',
            hideLabel: false,
            label: $t('authentication.tenantCode'),
            rules: z
              .string()
              .min(1, { message: $t('page.auth.tenantCodeRequired') }),
          },
        ]
      : []),
    {
      component: 'VbenInput',
      componentProps: {
        placeholder: $t('authentication.usernameTip'),
        autocomplete: 'username',
        class: 'h-11 rounded-lg',
      },
      fieldName: 'username',
      hideLabel: false,
      label: $t('page.auth.usernameLabel'),
      rules: z.string().min(1, { message: $t('authentication.usernameTip') }),
    },
    {
      component: 'VbenInputPassword',
      componentProps: {
        placeholder: $t('authentication.password'),
        autocomplete: 'current-password',
        class: 'h-11 rounded-lg',
      },
      fieldName: 'password',
      hideLabel: false,
      label: $t('authentication.password'),
      rules: z.string().min(1, { message: $t('authentication.passwordTip') }),
    },
    // 渐进式验证码：未触发要求时字段不渲染（form-api 对被删字段显式
    // 清值，重新点亮时输入框/校验干净回归）。
    ...(captchaRequired.value
      ? [
          {
            component: 'VbenInput',
            componentProps: {
              placeholder: $t('authentication.captchaTip'),
              autocomplete: 'off',
              class: 'w-auto flex-1 min-w-0',
            },
            fieldName: 'captchaValue',
            label: $t('authentication.captcha'),
            rules: z
              .string()
              .min(1, { message: $t('authentication.captchaTip') }),
            suffix: renderCaptchaImage,
          },
        ]
      : []),
  ];
});

// 包装 authLogin：提交时把 captchaId 一并传入，平台模式不传 tenant_code
async function handleSubmit(values: Record<string, any>) {
  const result = await authStore.authLogin({
    ...values,
    tenant_code:
      loginMode.value === 'tenant' ? values.tenant_code?.trim() : undefined,
    captchaId: captchaRequired.value ? captchaId.value : undefined,
  });
  // 渐进式验证码：后端要求验证码（CAPTCHA_REQUIRED）时点亮输入与图片；
  // 已处于要求态的失败则刷新图片。
  if (result?.captchaRequired && !captchaRequired.value) {
    captchaRequired.value = true;
    refreshCaptcha();
    return;
  }
  if (!result?.userInfo) {
    if (captchaRequired.value) {
      refreshCaptcha();
    }
  }
}
</script>

<template>
  <!-- 对齐 react / vue-element：标题与表单统一收进 24px 圆角认证大面板 -->
  <div>
    <div
      class="login-card rounded-3xl border border-[#e5eaf2] bg-white p-8 sm:p-9 shadow-[0_8px_30px_rgba(15,23,42,0.06)] dark:border-[#1e2d45] dark:bg-[#0f1726] dark:shadow-[0_24px_64px_rgba(0,0,0,0.6),inset_0_1px_0_rgba(255,255,255,0.05)]"
    >
      <div class="mb-6">
        <template v-if="tenantBranding">
          <img
            v-if="tenantBranding.logoUrl"
            :src="tenantBranding.logoUrl"
            :alt="tenantBranding.name"
            class="mb-3 max-h-10 max-w-[200px] object-contain"
          />
          <h2
            class="text-foreground mb-1.5 text-[28px] font-bold leading-tight tracking-[-0.4px]"
          >
            {{ tenantBranding.name }}
          </h2>
          <p class="text-muted-foreground text-[14px] leading-relaxed">
            {{ $t('authentication.welcomeBack') }}
          </p>
        </template>
        <template v-else>
          <h2
            class="text-foreground mb-1.5 text-[28px] font-bold leading-tight tracking-[-0.4px]"
          >
            {{ $t('authentication.welcomeBack') }}
          </h2>
          <p class="text-muted-foreground text-[14px] leading-relaxed">
            {{ $t('authentication.loginSubtitle') }}
          </p>
        </template>
      </div>

      <!-- 平台登录 / 租户登录 分段切换（暗色采用轻柔半透明轨道，融入卡片底色） -->
      <div
        class="login-mode-switch mb-6 grid grid-cols-2 rounded-[10px] border border-[#e5eaf2] bg-[#f1f5f9] p-[3px] dark:border-white/[0.06] dark:bg-white/[0.04]"
        role="tablist"
      >
        <button
          type="button"
          role="tab"
          :aria-selected="loginMode === 'platform'"
          :class="
            loginMode === 'platform'
              ? 'is-active border border-[#e2e8f0] bg-white text-[#0f172a] shadow-[0_1px_2px_rgba(15,23,42,0.06)] dark:border-white/[0.08] dark:text-[#f8fafc]'
              : 'border border-transparent bg-transparent text-[#64748b] hover:text-[#0f172a] dark:text-[#7c8ea8] dark:hover:text-[#cbd5e1]'
          "
          class="min-h-[34px] cursor-pointer rounded-[7px] text-[13px] font-medium leading-[32px] transition-all duration-150"
          @click="handleModeChange('platform')"
        >
          {{ $t('page.auth.platformLogin') }}
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="loginMode === 'tenant'"
          :class="
            loginMode === 'tenant'
              ? 'is-active border border-[#e2e8f0] bg-white text-[#0f172a] shadow-[0_1px_2px_rgba(15,23,42,0.06)] dark:border-white/[0.08] dark:text-[#f8fafc]'
              : 'border border-transparent bg-transparent text-[#64748b] hover:text-[#0f172a] dark:text-[#7c8ea8] dark:hover:text-[#cbd5e1]'
          "
          class="min-h-[34px] cursor-pointer rounded-[7px] text-[13px] font-medium leading-[32px] transition-all duration-150"
          @click="handleModeChange('tenant')"
        >
          {{ $t('page.auth.tenantLogin') }}
        </button>
      </div>

      <AuthenticationLogin
        ref="authLoginRef"
        class="login-auth-form"
        :form-schema="formSchema"
        :loading="authStore.loginLoading"
        :show-code-login="false"
        :show-forget-password="true"
        :show-qrcode-login="false"
        :show-register="false"
        :show-third-party-login="false"
        forget-password-path="/auth/forgot-password"
        @submit="handleSubmit"
      >
        <!-- 标题已统一渲染在卡片顶部，置空默认标题块 -->
        <template #title><span class="hidden"></span></template>
      </AuthenticationLogin>

      <template v-if="ssoOn">
        <div class="my-4 flex items-center gap-3">
          <div class="h-px flex-1 bg-border"></div>
          <span class="text-muted-foreground text-xs">{{ $t('page.sso.or') }}</span>
          <div class="h-px flex-1 bg-border"></div>
        </div>
        <a-button block size="large" @click="handleSsoLogin">
          {{ $t('page.sso.button') }}
        </a-button>
      </template>
    </div>

    <div class="text-muted-foreground mt-5 text-center text-xs">
      {{ $t('page.auth.contactAdminHint') }}
    </div>
  </div>
</template>

<style>
/* 对齐 react / vue-element：垂直布局由 formApi.setState({ layout: 'vertical' }) 原生驱动，
   此处仅微调标签颜色/间距与登录按钮高度圆角。 */
.login-auth-form form label {
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 500;
  color: #374151;
}
html.dark .login-auth-form form label {
  color: #e2e8f0;
}
html.dark .login-mode-switch .is-active {
  background-color: #1e2d45;
  box-shadow: none;
}
html.dark .login-auth-form input.border-input {
  background-color: #131e31 !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
  color: #f8fafc !important;
  transition:
    border-color 0.18s ease,
    box-shadow 0.18s ease,
    background-color 0.18s ease;
}
html.dark .login-auth-form input.border-input::placeholder {
  color: #6b7f99 !important;
}
html.dark .login-auth-form input.border-input:not(:focus):hover {
  border-color: rgba(255, 255, 255, 0.18) !important;
  background-color: #16233a !important;
}
html.dark .login-auth-form input.border-input:focus {
  border-color: #006be6 !important;
  background-color: #16233a !important;
  box-shadow: 0 0 0 3px rgba(0, 107, 230, 0.2) !important;
}
.login-auth-form button[aria-label='login'] {
  height: 44px;
  border-radius: 8px;
  font-weight: 600;
  box-shadow: 0 4px 14px rgba(0, 107, 230, 0.35);
}
</style>
