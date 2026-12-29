<template>
  <div class="login-layout">
    <!-- 顶部工具栏（对齐 react：仅右上角主题/语言，不放品牌信息） -->
    <div class="login-header">
      <div class="header-right">
        <ThemeSwitch class="header-icon" />
        <LangSelect class="header-icon" size="text-20px" />
      </div>
    </div>

    <!-- 主内容区 -->
    <div class="login-content">
      <!-- 左侧品牌展示 -->
      <div class="login-brand">
        <div class="brand-grid" />
        <div class="brand-content">
          <div class="brand-illustration">
            <SloganIcon class="slogan-icon" />
          </div>
          <div class="brand-wordmark">GOWIND</div>
          <div class="brand-info">
            <h2 class="brand-title">{{ t("core.login.brandTitle") }}</h2>
            <p class="brand-desc">{{ t("core.login.brandDesc") }}</p>
          </div>
          <div class="brand-features">
            <span class="brand-feature-pill">
              <Icon icon="lucide:network" class="feature-icon" />
              <span>{{ t("core.login.brandFeatureTenant") }}</span>
            </span>
            <span class="brand-feature-pill">
              <Icon icon="lucide:shield-check" class="feature-icon" />
              <span>{{ t("core.login.brandFeatureRbac") }}</span>
            </span>
            <span class="brand-feature-pill">
              <Icon icon="lucide:bot" class="feature-icon" />
              <span>{{ t("core.login.brandFeatureAi") }}</span>
            </span>
            <span class="brand-feature-pill">
              <Icon icon="lucide:file-search" class="feature-icon" />
              <span>{{ t("core.login.brandFeatureAudit") }}</span>
            </span>
          </div>
        </div>

        <!-- 桌面端版权信息置于品牌区底部 -->
        <div class="brand-copyright">
          <el-text size="small">{{ t("core.login.copyright") }}</el-text>
        </div>
      </div>

      <!-- 右侧登录表单 -->
      <div class="login-form-wrapper">
        <div class="login-form-container">
          <!-- 登录表单卡片（对齐 react：标题收进 24px 卡片内部） -->
          <div class="form-card">
            <!-- MFA/找回密码模式的标题/说明由各自面板自带，不再叠欢迎语 -->
            <div v-if="mode === 'login'" class="form-header">
              <template v-if="tenantBranding">
                <img
                  v-if="tenantBranding.logoUrl"
                  :src="tenantBranding.logoUrl"
                  :alt="tenantBranding.name"
                  class="tenant-logo"
                />
                <h2 class="form-title">{{ tenantBranding.name }}</h2>
                <p class="form-subtitle">{{ t("core.login.welcomeTitle") }}</p>
              </template>
              <template v-else>
                <h2 class="form-title">
                  {{ t("core.login.welcomeTitle") }}
                </h2>
                <p class="form-subtitle">{{ t("core.login.welcomeSubtitle") }}</p>
              </template>
            </div>

            <transition name="fade-slide" mode="out-in">
              <component
                :is="formComponents[mode]"
                class="auth-panel__form"
                @tenant-branding="tenantBranding = $event"
              />
            </transition>
          </div>

          <div v-if="mode === 'login'" class="form-admin-hint">
            {{ t("core.login.contactAdminHint") }}
          </div>
        </div>

        <!-- 窄屏（品牌区隐藏时）保留版权信息 -->
        <div class="form-copyright form-copyright-mobile">
          <el-text size="small">{{ t("core.login.copyright") }}</el-text>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Icon } from "@iconify/vue";
import ThemeSwitch from "@/components/ThemeSwitch/index.vue";
import SloganIcon from "./icons/slogan.vue";

const { t } = useI18n();

// mode：login = 账密登录；mfa = 二次验证（/auth/mfa-challenge 复用本壳，卡片内换面板）；
// forgot = 找回密码（/auth/forgot-password 复用本壳，对齐 react 基准）
const props = defineProps<{ mode?: "login" | "mfa" | "forgot" }>();
const mode = computed(() => props.mode ?? "login");

// 租户白标：由 Login 子组件在租户编号失焦时经 provide/inject 上报。
// 更简单的做法：白标状态放这里，经 props 传给子组件由其触发回调。
const tenantBranding = ref<{ found: boolean; name: string; logoUrl: string } | null>(null);

const formComponents = {
  login: defineAsyncComponent(() => import("./components/Login.vue")),
  mfa: defineAsyncComponent(() => import("./components/MfaChallenge.vue")),
  forgot: defineAsyncComponent(() => import("./components/ForgotPassword.vue")),
};
</script>

<style lang="scss" scoped>
.login-layout {
  display: flex;
  flex-direction: column;
  width: 100%;
  min-height: 100vh;
  background-color: #0b0f19;

  html:not(.dark) & {
    background-color: #f7f9fc;
  }
}

// 顶部 Header
.login-header {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 20px 40px;

  .header-right {
    display: flex;
    align-items: center;
    gap: 12px;

    .header-icon {
      cursor: pointer;
      transition: opacity 0.3s ease;

      &:hover {
        opacity: 0.7;
      }
    }
  }
}

// 主内容区
.login-content {
  display: flex;
  flex: 1;
  min-height: 0;
}

// 左侧品牌展示
.login-brand {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
  background:
    radial-gradient(ellipse 75% 60% at 50% 42%, color-mix(in srgb, var(--el-color-primary) 12%, #0b0f19) 0%, #0b0f19 72%),
    #0b0f19;
  position: relative;
  overflow: hidden;

  html:not(.dark) & {
    background: linear-gradient(
      135deg,
      #f0f6ff 0%,
      color-mix(in srgb, var(--el-color-primary) 11%, #eef4fc) 50%,
      #e6f0fd 100%
    );
  }

  .brand-grid {
    position: absolute;
    inset: 0;
    pointer-events: none;
    background-size: 28px 28px;
    background-image: radial-gradient(rgba(255, 255, 255, 0.08) 1px, transparent 1px);
    mask-image: radial-gradient(ellipse 68% 62% at 50% 46%, #000 10%, transparent 80%);
    -webkit-mask-image: radial-gradient(ellipse 68% 62% at 50% 46%, #000 10%, transparent 80%);

    html:not(.dark) & {
      background-image: radial-gradient(rgba(15, 23, 42, 0.08) 1px, transparent 1px);
    }
  }

  .brand-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    position: relative;
    z-index: 1;
    max-width: 520px;
  }

  .brand-illustration {
    margin-bottom: 10px;

    .slogan-icon {
      width: 220px;
      height: 220px;
    }
  }

  .brand-wordmark {
    font-size: 13px;
    font-weight: 600;
    letter-spacing: 0.36em;
    padding-left: 0.36em;
    text-transform: uppercase;
    margin-bottom: 10px;
    color: var(--gowind-primary-text);
  }

  .brand-info {
    .brand-title {
      font-size: 28px;
      font-weight: 700;
      letter-spacing: 0.4px;
      color: var(--el-text-color-primary);
      margin: 0 0 12px 0;
    }

    .brand-desc {
      font-size: 15px;
      line-height: 1.6;
      color: var(--el-text-color-secondary);
      margin: 0 0 28px 0;

      html:not(.dark) & {
        color: var(--el-text-color-regular);
      }
    }
  }

  .brand-features {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px 12px;
  }

  .brand-feature-pill {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    padding: 7px 16px;
    border-radius: 999px;
    font-size: 13px;
    line-height: 1.4;
    white-space: nowrap;
    color: var(--el-text-color-secondary);
    background: rgba(255, 255, 255, 0.04);
    border: 1px solid rgba(255, 255, 255, 0.08);

    .feature-icon {
      font-size: 14px;
      color: var(--gowind-primary-text);
      flex-shrink: 0;
    }

    html:not(.dark) & {
      color: var(--el-text-color-regular);
      background: rgba(255, 255, 255, 0.72);
      border-color: rgba(15, 23, 42, 0.08);
    }
  }

  .brand-copyright {
    position: absolute;
    bottom: 24px;
    left: 0;
    right: 0;
    text-align: center;
    z-index: 1;

    :deep(.el-text) {
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }

    html:not(.dark) & :deep(.el-text) {
      color: var(--el-text-color-regular);
      opacity: 0.78;
    }
  }
}

// 右侧登录表单（对齐 react UserLayout / design-language.md §4：56:44 布局，右半区取画布色托起 24px 表单卡片）
.login-form-wrapper {
  width: 44%;
  min-width: 480px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 56px 48px;
  background-color: #0b0f19;
  border-left: 1px solid rgba(255, 255, 255, 0.06);
  position: relative;

  html:not(.dark) & {
    background-color: #f7f9fc;
    border-left: 1px solid #e5eaf2;
  }

  .login-form-container {
    width: 100%;
    max-width: 440px;
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;

    .form-header {
      margin-bottom: 24px;

      .tenant-logo {
        max-height: 40px;
        max-width: 200px;
        object-fit: contain;
        margin-bottom: 12px;
      }

      .form-title {
        font-size: 28px;
        font-weight: 700;
        letter-spacing: -0.4px;
        color: var(--el-text-color-primary);
        margin: 0 0 6px 0;
      }

      .form-subtitle {
        font-size: 14px;
        line-height: 1.5;
        color: var(--el-text-color-secondary);
        margin: 0;
      }
    }

    // 登录表单卡片（对齐 react / design-language.md §4：实底表面色 + 24px 大圆角 + 克制阴影）
    .form-card {
      padding: 36px;
      border-radius: 24px;
      background-color: #111827;
      border: 1px solid rgba(255, 255, 255, 0.08);
      box-shadow: 0 12px 40px rgba(0, 0, 0, 0.45);

      html:not(.dark) & {
        background-color: #ffffff;
        border-color: #e5eaf2;
        box-shadow: 0 8px 30px rgba(15, 23, 42, 0.06);
      }
    }

    .form-admin-hint {
      margin-top: 20px;
      text-align: center;
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }
  }
}

// 响应式（对齐 react <1024px 断点）
@media (max-width: 1023px) {
  .login-content {
    flex-direction: column;
  }

  .login-brand {
    display: none;
  }

  .login-form-wrapper {
    width: 100%;
    min-width: 0;
    padding: 32px 20px 56px;

    .form-card {
      padding: 28px 24px;
    }

    .form-copyright-mobile {
      display: block;
    }
  }
}

// 覆盖表单样式
.auth-panel__form {
  :deep(.el-form-item) {
    margin-bottom: 18px;
  }

  :deep(.el-form-item__label) {
    height: auto !important;
    line-height: 1.4 !important;
    padding: 0 0 6px !important;
    font-size: 13px;
    font-weight: 500;
    color: #dce3ed;

    html:not(.dark) & {
      color: var(--el-text-color-regular);
    }
  }

  // 暗色：底/边/hover/focus/错误态统一走全站输入凹槽规范（styles/_dark-mode.scss 末尾，
  // design-language.md §2.3），这里只定登录页尺寸。不要再写 border——EP 的边是 inset
  // box-shadow，再加一圈实 border 会叠成双线、发灰。
  :deep(.el-input__wrapper) {
    border-radius: 8px;
    min-height: 44px;

    .el-input__inner {
      color: var(--el-text-color-primary) !important;
      font-weight: 400;

      &::placeholder {
        color: var(--el-text-color-secondary) !important;
      }
    }
  }

  :deep(input::placeholder),
  :deep(textarea::placeholder) {
    color: var(--el-text-color-secondary) !important;
  }

  // 输入框前缀图标颜色
  :deep(.el-input__prefix) {
    .el-icon {
      color: var(--el-text-color-placeholder) !important;
    }
  }

  // 输入框后缀图标颜色
  :deep(.el-input__suffix) {
    .el-icon {
      color: var(--el-text-color-placeholder) !important;
    }
  }

  :deep(.el-checkbox__label),
  :deep(.el-checkbox.is-checked .el-checkbox__label) {
    color: var(--el-text-color-primary) !important;
    font-weight: 400;
  }

  :deep(.el-checkbox__inner) {
    border-color: rgba(255, 255, 255, 0.25) !important;
    background-color: #111827 !important;
  }

  :deep(.el-checkbox.is-checked .el-checkbox__inner) {
    background-color: var(--el-color-primary) !important;
    border-color: var(--el-color-primary) !important;
  }

  :deep(.el-link) {
    color: var(--gowind-primary-text) !important;
    font-weight: 400;
    font-size: 13px;
    text-decoration: none;

    &:hover {
      opacity: 0.8;
      text-decoration: none;
    }
  }
}

// 亮色模式下的表单样式
html:not(.dark) {
  .auth-panel__form {
    :deep(.el-input__wrapper) {
      background-color: #ffffff !important;
      border: 1px solid var(--el-border-color) !important;
      box-shadow: none !important;

      &:hover {
        border-color: var(--el-color-primary) !important;
      }

      &.is-focus {
        border-color: var(--el-color-primary) !important;
        box-shadow: 0 0 0 1px var(--el-color-primary) inset !important;
      }

      .el-input__inner {
        color: var(--el-text-color-primary) !important;

        &::placeholder {
          color: var(--el-text-color-placeholder) !important;
        }
      }
    }

    :deep(input::placeholder),
    :deep(textarea::placeholder) {
      color: var(--el-text-color-placeholder) !important;
    }

    // 输入框前缀图标颜色
    :deep(.el-input__prefix) {
      .el-icon {
        color: var(--el-text-color-secondary) !important;
      }
    }

    // 输入框后缀图标颜色
    :deep(.el-input__suffix) {
      .el-icon {
        color: var(--el-text-color-secondary) !important;
      }
    }

    :deep(.el-checkbox__label),
    :deep(.el-checkbox.is-checked .el-checkbox__label) {
      color: var(--el-text-color-regular) !important;
    }

    :deep(.el-checkbox__inner) {
      border-color: var(--el-border-color) !important;
      background-color: #ffffff !important;
    }

    :deep(.el-link) {
      color: var(--gowind-primary-text) !important;
    }
  }
}

// 版权信息 - 窄屏时显示在底部
.form-copyright {
  position: absolute;
  bottom: 20px;
  left: 0;
  right: 0;
  text-align: center;

  :deep(.el-text) {
    color: var(--el-text-color-secondary);
    font-weight: 300;
  }
}

.form-copyright-mobile {
  display: none;
}
</style>
