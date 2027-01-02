<template>
  <div class="auth-panel-form">
    <!-- 平台登录 / 租户登录 分段切换（同心圆角 + 凹槽轨道 + 实面滑块，对齐 react 基准） -->
    <div class="login-mode-segmented" role="tablist">
      <button
        type="button"
        role="tab"
        :aria-selected="loginMode === 'platform'"
        class="login-mode-tab"
        :class="{ 'is-active': loginMode === 'platform' }"
        @click="handleModeChange('platform')"
      >
        {{ t("core.login.platformLogin") }}
      </button>
      <button
        type="button"
        role="tab"
        :aria-selected="loginMode === 'tenant'"
        class="login-mode-tab"
        :class="{ 'is-active': loginMode === 'tenant' }"
        @click="handleModeChange('tenant')"
      >
        {{ t("core.login.tenantLogin") }}
      </button>
    </div>

    <el-form
      ref="loginFormRef"
      :model="loginFormData"
      :rules="loginRules"
      label-position="top"
      :hide-required-asterisk="true"
      size="large"
      :validate-on-rule-change="false"
    >
      <!-- 租户编号（租户登录模式下展开） -->
      <el-form-item
        v-if="loginMode === 'tenant'"
        prop="tenant_code"
        :label="t('core.login.tenantCodeLabel')"
      >
        <el-input
          ref="tenantInputRef"
          v-model.trim="loginFormData.tenant_code"
          :placeholder="t('core.login.tenantCodePlaceholder')"
          :aria-label="t('core.login.tenantCodeLabel')"
          autocomplete="organization"
        >
          <template #prefix>
            <el-icon><OfficeBuilding /></el-icon>
          </template>
        </el-input>
      </el-form-item>

      <!-- 用户名 -->
      <el-form-item prop="username" :label="t('core.login.usernameLabel')">
        <el-input
          ref="usernameInputRef"
          v-model.trim="loginFormData.username"
          :placeholder="t('core.login.username')"
          :aria-label="t('core.login.usernameLabel')"
          autocomplete="username"
        >
          <template #prefix>
            <el-icon><User /></el-icon>
          </template>
        </el-input>
      </el-form-item>

      <!-- 密码 -->
      <el-form-item prop="password" :label="t('core.login.passwordLabel')">
        <el-input
          v-model.trim="loginFormData.password"
          :placeholder="t('core.login.password')"
          :aria-label="t('core.login.passwordLabel')"
          :type="passwordVisible ? 'text' : 'password'"
          autocomplete="current-password"
          @keydown="checkCapsLock"
          @keyup="checkCapsLock"
          @blur="isCapsLock = false"
          @keyup.enter="handleLoginSubmit"
        >
          <template #prefix>
            <el-icon><Lock /></el-icon>
          </template>
          <!-- 对齐 react/vben（antd defaultIconRender = visible ? Eye : EyeInvisible）：
               眼睛恒显、点按切明文，可见态显示睁眼（View）、隐藏态显示闭眼（Hide）。
               不用 el-input 的 show-password——2.14 起它含 !!nativeInputValue
               守卫，输入框为空时不渲染图标，与另两端行为不一致。 -->
          <template #suffix>
            <PasswordToggle v-model="passwordVisible" />
          </template>
        </el-input>
        <div v-if="isCapsLock" class="caps-lock-hint">
          <el-icon><Warning /></el-icon>
          <span>{{ t("core.login.capsLock") }}</span>
        </div>
      </el-form-item>

      <!-- 验证码：渐进式，后端要求时才出现 -->
      <el-form-item v-if="captchaRequired" prop="captchaCode" :label="t('core.login.captchaCode')">
        <div class="captcha-row">
          <el-input
            v-model.trim="loginFormData.captchaCode"
            :placeholder="t('core.login.captchaCode')"
            :aria-label="t('core.login.captchaCode')"
            autocomplete="off"
            @keyup.enter="handleLoginSubmit"
          >
            <template #prefix>
              <el-icon><Key /></el-icon>
            </template>
          </el-input>
          <div
            class="captcha-image"
            :title="t('core.login.captchaRefresh')"
            @click="refreshCaptcha"
          >
            <img v-if="captchaImage" :src="captchaImage" alt="captcha" />
            <span v-else class="captcha-image__placeholder">
              {{ t("core.login.captchaRefresh") }}
            </span>
          </div>
        </div>
      </el-form-item>

      <!-- 记住账号 与 忘记密码 同行左右对齐 -->
      <div class="login-meta-row">
        <el-checkbox v-model="loginFormData.rememberMe">
          {{ t("core.login.rememberMe") }}
        </el-checkbox>
        <el-link type="primary" underline="never" @click="goForgotPassword">
          {{ t("core.login.forgetPassword") }}
        </el-link>
      </div>

      <!-- 登录按钮 -->
      <el-form-item class="login-submit-item">
        <el-button
          :loading="loading"
          type="primary"
          class="login-submit-btn w-full"
          @click="handleLoginSubmit"
        >
          {{ t("core.login.login") }}
        </el-button>
      </el-form-item>

      <!-- SSO 登录（后端未配置时不渲染） -->
      <template v-if="ssoOn">
        <div class="sso-divider">
          <span>{{ t("core.sso.or") }}</span>
        </div>
        <el-button class="w-full" @click="handleSsoLogin">
          {{ t("core.sso.button") }}
        </el-button>
      </template>
    </el-form>
  </div>
</template>
<script setup lang="ts">
import type { FormInstance, InputInstance } from "element-plus";
import { OfficeBuilding, Warning } from "@element-plus/icons-vue";
import { useAuth } from "@go-wind/admin-element";
import { consumeLastLoginReject } from "@/api/composables";
import { ssoEnabled, startSsoLogin } from "@/composables/sso";
import { router } from "@/router";

const emit = defineEmits<{
  "tenant-branding": [branding: { found: boolean; name: string; logoUrl: string } | null];
}>();

const { t } = useI18n();
const authStore = useAuth();
const route = useRoute();

const loginFormRef = ref<FormInstance>();
const usernameInputRef = ref<InputInstance>();
const tenantInputRef = ref<InputInstance>();
const loading = ref(false);
// 登录模式：默认平台登录（避免选填租户框干扰心智与浏览器自动填充）
const loginMode = ref<"platform" | "tenant">("platform");
// 是否大写锁定
const isCapsLock = ref(false);

// SSO 开关（后端未配置 OIDC 时按钮不渲染）
const ssoOn = ref(false);
// 密码明文开关（suffix 眼睛按钮，见模板注释）
const passwordVisible = ref(false);

onMounted(() => {
  ssoEnabled().then((v) => (ssoOn.value = v)).catch(() => (ssoOn.value = false));
  nextTick(() => {
    usernameInputRef.value?.focus();
  });
});

function handleModeChange(mode: "platform" | "tenant") {
  if (loginMode.value === mode) return;
  loginMode.value = mode;
  if (mode === "platform") {
    loginFormData.value.tenant_code = "";
    emit("tenant-branding", null);
    nextTick(() => usernameInputRef.value?.focus());
  } else {
    nextTick(() => tenantInputRef.value?.focus());
  }
}

// 验证码状态。渐进式（issue #1）：初始不要求，后端对失败达阈值的登录
// 投递 CAPTCHA_REQUIRED reason（经 gateway 的 consumeLastLoginReject 截获）
// 才点亮验证码输入与图片，图片拉取随之懒加载。
const captchaRequired = ref(false);
const captchaId = ref("");
const captchaImage = ref("");
// 记住我
const loginFormData = ref<any>({
  tenant_code: "",
  username: "",
  password: "",
  captchaCode: "",
  // 模板中 v-model="loginFormData.rememberMe" 会读写该字段，
  // 显式初始化为 true 以对齐 react 默认勾选记住账号
  rememberMe: true,
});

const loginRules = computed(() => {
  return {
    tenant_code:
      loginMode.value === "tenant"
        ? [
            {
              required: true,
              trigger: "blur",
              message: t("core.login.message.tenantCode.required"),
            },
          ]
        : [],
    username: [
      {
        required: true,
        trigger: "blur",
        message: t("core.login.message.username.required"),
      },
    ],
    password: [
      {
        required: true,
        trigger: "blur",
        message: t("core.login.message.password.required"),
      },
      // 不设 min 长度规则：react/vben 两端均只做必填（密码策略由后端管），
      // 此前的 min:5 还与包文案「密码不能少于6位」互相矛盾。
    ],
    // 渐进式验证码：未要求时规则不出场（el-form validate-on-rule-change
    // 已关，动态展开不会触发全表重校）。
    captchaCode: captchaRequired.value
      ? [
          {
            required: true,
            trigger: "blur",
            message: t("core.login.message.captchaCode.required"),
          },
        ]
      : [],
  };
});

// 获取验证码
async function refreshCaptcha() {
  try {
    const resp = await authStore.getCaptcha();
    captchaId.value = resp?.captchaId ?? "";
    captchaImage.value = resp?.imageBase64 ?? "";
  } catch (error) {
    // 验证码获取失败不阻断页面
    console.error("获取验证码失败", error);
  }
}

onMounted(() => {
  if (captchaRequired.value) {
    refreshCaptcha();
  }
});

/**
 * 登录提交
 */
async function handleSsoLogin() {
  try {
    await startSsoLogin();
  } catch (err: any) {
    // 原始错误必须留在控制台：展示给用户的是归一化文案
    console.error("start sso login failed", err);
    ElMessage.error(err?.message || t("core.sso.failed"));
  }
}

async function handleLoginSubmit() {
  // 函数入口即同步捕获 redirect：此时当前路由必然是登录页，读取最可靠。
  const rawRedirect = (route.query.redirect as string) || "/";

  // 1. 表单验证
  const valid = await loginFormRef.value?.validate().then(
    () => true,
    () => false
  );
  if (!valid) return;

  loading.value = true;
  try {
    // 2. 执行登录（平台登录时不传 tenant_code）
    const result = await authStore.login(
      {
        ...loginFormData.value,
        tenant_code: loginMode.value === "tenant" ? loginFormData.value.tenant_code : "",
        captchaId: captchaId.value,
      },
      async () => {
        let decodedPath = "/";
        try {
          decodedPath = decodeURIComponent(rawRedirect);
        } catch {
          // 畸形 redirect 参数回退到根路径
          decodedPath = "/";
        }
        const safePath =
          typeof decodedPath === "string" &&
          decodedPath.startsWith("/") &&
          !decodedPath.startsWith("//")
            ? decodedPath
            : "/";
        await router.push(safePath);
      }
    );
    if (!result?.userInfo) {
      const reject = consumeLastLoginReject();
      const required =
        reject?.reason === "CAPTCHA_REQUIRED" ||
        reject?.metadata?.captchaRequired;
      if (required && !captchaRequired.value) {
        captchaRequired.value = true;
        refreshCaptcha();
        return;
      }
      if (captchaRequired.value) {
        refreshCaptcha();
      }
    }
  } finally {
    loading.value = false;
  }
}

// 检查输入大小写
function checkCapsLock(event: Event) {
  if (event instanceof KeyboardEvent && typeof event.getModifierState === "function") {
    isCapsLock.value = event.getModifierState("CapsLock");
  }
}

// 跳转找回密码页（/auth/forgot-password，独立认证壳路由）
async function goForgotPassword() {
  await router.push({ name: "ForgotPassword" });
}
</script>

<style lang="scss" scoped>
.auth-panel-form {
  display: flex;
  flex-direction: column;
}

.login-mode-segmented {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  padding: 3px;
  border-radius: 10px;
  margin-bottom: 24px;
  border: 1px solid rgba(255, 255, 255, 0.06);
  background-color: rgba(255, 255, 255, 0.04);
  box-shadow: none;

  html:not(.dark) & {
    border-color: transparent;
    background-color: #eef2f7;
    box-shadow: none;
  }
}

.login-mode-tab {
  appearance: none;
  border: none;
  background: transparent;
  border-radius: 7px;
  min-height: 34px;
  line-height: 34px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  color: var(--el-text-color-secondary);
  transition: background-color 0.2s ease, color 0.2s ease, box-shadow 0.2s ease;

  &:hover:not(.is-active) {
    color: var(--el-text-color-primary);
  }

  &.is-active {
    background-color: #1e2d45;
    color: #f8fafc;
    box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.08);

    html:not(.dark) & {
      background-color: #ffffff;
      color: var(--el-text-color-primary);
      box-shadow: 0 1px 3px rgba(15, 23, 42, 0.08);
    }
  }
}

.caps-lock-hint {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--gowind-warning-text);
}

.login-meta-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.login-submit-item {
  margin-bottom: 0 !important;
}

.login-submit-btn {
  height: 44px;
  border-radius: 8px;
}

.captcha-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  width: 100%;
}

.captcha-image {
  flex-shrink: 0;
  width: 120px;
  height: 44px;
  border-radius: 8px;
  overflow: hidden;
  border: 1px solid var(--el-border-color);
  background: var(--el-fill-color-light);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  &__placeholder {
    color: var(--el-text-color-placeholder);
    font-size: 12px;

    html:not(.dark) & {
      color: var(--gowind-solid-ink);
    }
  }
}
</style>
