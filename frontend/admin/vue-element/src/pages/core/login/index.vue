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
        <div class="brand-content">
          <div class="brand-illustration">
            <SloganIcon class="slogan-icon" />
          </div>
          <div class="brand-info">
            <h2 class="brand-title">{{ t("core.login.brandTitle") }}</h2>
            <p class="brand-desc">{{ t("core.login.brandDesc") }}</p>
          </div>
        </div>
      </div>

      <!-- 右侧登录表单 -->
      <div class="login-form-wrapper">
        <div class="login-form-container">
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

          <!-- 登录表单卡片（对齐 react：24px 圆角 + 边框 + 主色柔影） -->
          <div class="form-card">
            <transition name="fade-slide" mode="out-in">
              <component
                :is="formComponents[mode]"
                class="auth-panel__form"
                @tenant-branding="tenantBranding = $event"
              />
            </transition>
          </div>
        </div>

        <!-- 版权信息 - 放在右侧面板最底部 -->
        <div class="form-copyright">
          <el-text size="small">{{ t("core.login.copyright") }}</el-text>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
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
  align-items: center;
  justify-content: center;
  padding: 40px;
  background: radial-gradient(ellipse at center, #111827 0%, #0b0f19 70%);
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

  &::before {
    content: "";
    position: absolute;
    top: 30%;
    left: 20%;
    width: 250px;
    height: 250px;
    background: radial-gradient(circle, color-mix(in srgb, var(--el-color-primary) 8%, transparent) 0%, transparent 70%);
    border-radius: 50%;
    filter: blur(60px);
  }

  &::after {
    content: "";
    position: absolute;
    bottom: 25%;
    right: 15%;
    width: 180px;
    height: 180px;
    background: radial-gradient(circle, color-mix(in srgb, var(--el-color-primary) 6%, transparent) 0%, transparent 70%);
    border-radius: 50%;
    filter: blur(50px);
  }

  .brand-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    position: relative;
    z-index: 1;
  }

  .brand-illustration {
    margin-bottom: 36px;

    .slogan-icon {
      width: 360px;
      height: 360px;
      filter: drop-shadow(0 8px 32px color-mix(in srgb, var(--el-color-primary) 30%, transparent));

      /* 外层不再整体浮动：vben 遗留的 5s 上下 20px 跳动与 SVG 内部
         24s~70s 慢速旋转体系不搭；生命感由 SVG 内光晕呼吸承担。 */

      html:not(.dark) & {
        filter: drop-shadow(0 8px 32px color-mix(in srgb, var(--el-color-primary) 20%, transparent));
      }
    }
  }

  .brand-info {
    .brand-title {
      font-size: 26px;
      font-weight: 700;
      letter-spacing: 0.5px;
      color: var(--el-text-color-primary);
      margin: 0 0 14px 0;
    }

    // 两态都写死过灰阶（暗 #9ca3af / 浅 #6b7280），浅色那支实测 4.22 < 4.5。
    // 暗色回到次要档（#8B949E，实测 5.90）；浅色这块面板的底是
    // radial #E8F0FF→#F5F7FF，比 §2.2 验证次要档 #676E7C 的四处浅底都亮，
    // 实测只有 4.48——所以浅色取常规档 #606266（实测 5.34），不动面板色相。
    .brand-desc {
      font-size: 15px;
      line-height: 1.6;
      color: var(--el-text-color-secondary);
      margin: 0;

      html:not(.dark) & {
        color: var(--el-text-color-regular);
      }
    }
  }
}

// 右侧登录表单（对齐 react UserLayout / design-language.md §4：右半区取画布色托起 24px 表单卡片，避免同色叠卡）
.login-form-wrapper {
  width: 48%;
  min-width: 500px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 64px 56px;
  background-color: #0b0f19;
  border-left: 1px solid rgba(255, 255, 255, 0.08);
  position: relative;

  html:not(.dark) & {
    background-color: #f7f9fc;
    border-left: 1px solid #e5eaf2;
  }

  .login-form-container {
    width: 100%;
    max-width: 420px;
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;

    .form-header {
      margin-bottom: 24px;

      .tenant-logo {
  max-height: 48px;
  max-width: 200px;
  object-fit: contain;
  margin-bottom: 12px;
}

.form-title {
        font-size: 22px;
        font-weight: 600;
        color: var(--el-text-color-primary);
        margin: 0 0 8px 0;
      }

    // 次要档统一吃 token：原两态写死 #6b7a8d / #6b7280，暗色实测 4.05 < 4.5
    .form-subtitle {
      font-size: 13px;
      color: var(--el-text-color-secondary);
      margin: 0;
    }
  }

  // 登录表单卡片（对齐 react / design-language.md §4：实底表面色 + 24px 大圆角 + 克制阴影）
  .form-card {
    padding: 32px;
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

  }
}

// 响应式
@media (max-width: 768px) {
  .login-content {
    flex-direction: column;
  }

  .login-brand {
    display: none;
  }

  .login-form-wrapper {
    width: 100%;
    min-width: auto;
    padding: 40px 20px;
  }
}

// 覆盖表单样式
.auth-panel__form {
  :deep(.el-form-item) {
    margin-bottom: 16px;
  }

  // 暗色模式下的表单样式（对齐设计语言：输入框与表面同层 + 白 α 边框）
  :deep(.el-input__wrapper) {
    background-color: #111827 !important;
    border: 1px solid rgba(255, 255, 255, 0.1) !important;
    box-shadow: none !important;
    transition: all 0.2s ease;

    &:hover {
      border-color: rgba(255, 255, 255, 0.2) !important;
    }

    &.is-focus {
      border-color: var(--el-color-primary) !important;
      box-shadow:
        0 0 0 1px var(--el-color-primary) inset,
        0 0 12px color-mix(in srgb, var(--el-color-primary) 15%, transparent) !important;
    }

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

  :deep(.el-checkbox__label) {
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
    font-weight: 500;
    text-decoration: underline;
    text-decoration-color: color-mix(in srgb, var(--el-color-primary) 30%, transparent);
    text-underline-offset: 2px;

    &:hover {
      color: var(--el-color-primary-light-5) !important;
      text-decoration-color: var(--el-color-primary-light-5);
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

    :deep(.el-checkbox__label) {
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

// 版权信息 - 固定在右侧面板底部
.form-copyright {
  position: absolute;
  bottom: 20px;
  left: 0;
  right: 0;
  text-align: center;

  // 版权属 §2.2 点名的次要文字：原写 #5a6a80 / #9ca3af，实测暗 3.22、浅 2.54，两态都不达标
  :deep(.el-text) {
    color: var(--el-text-color-secondary);
    font-weight: 300;
  }
}
</style>
