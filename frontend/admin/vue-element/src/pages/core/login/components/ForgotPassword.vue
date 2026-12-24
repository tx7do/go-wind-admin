<template>
  <div class="forgot-panel-form">
    <h3 class="forgot-panel-form__title">{{ t("core.login.forgotTitle") }}</h3>
    <p class="forgot-panel-form__desc">{{ t("core.login.forgotDesc") }}</p>

    <!-- 步骤 1：输入绑定的邮箱/手机号 → 发送验证码（邮箱走 SMTP，手机号走短信渠道） -->
    <el-form
      v-if="step === 1"
      ref="stepOneFormRef"
      :model="stepOneForm"
      :rules="stepOneRules"
      size="large"
      @submit.prevent
    >
      <el-form-item prop="identifier">
        <el-input
          v-model.trim="stepOneForm.identifier"
          :placeholder="t('core.login.forgotIdentifierPlaceholder')"
          :aria-label="t('core.login.forgotIdentifierPlaceholder')"
          autocomplete="off"
          @keyup.enter="handleSendCode"
        >
          <template #prefix>
            <el-icon><Message /></el-icon>
          </template>
        </el-input>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" class="w-full" :loading="sending" @click="handleSendCode">
          {{ t("core.login.forgotSendCode") }}
        </el-button>
      </el-form-item>
    </el-form>

    <!-- 步骤 2：验证码 + 新密码 → 重置成功回登录页 -->
    <el-form
      v-else
      ref="stepTwoFormRef"
      :model="stepTwoForm"
      :rules="stepTwoRules"
      size="large"
      @submit.prevent
    >
      <el-form-item prop="code">
        <el-input
          v-model.trim="stepTwoForm.code"
          :placeholder="t('core.login.forgotCodePlaceholder')"
          :aria-label="t('core.login.forgotCodePlaceholder')"
          autocomplete="off"
          @keyup.enter="handleResetSubmit"
        >
          <template #prefix>
            <el-icon><Key /></el-icon>
          </template>
        </el-input>
      </el-form-item>
      <el-form-item prop="newPassword">
        <el-input
          v-model.trim="stepTwoForm.newPassword"
          :placeholder="t('core.login.forgotNewPasswordPlaceholder')"
          :aria-label="t('core.login.forgotNewPasswordPlaceholder')"
          :type="passwordVisible ? 'text' : 'password'"
          autocomplete="new-password"
          @keyup.enter="handleResetSubmit"
        >
          <template #prefix>
            <el-icon><Lock /></el-icon>
          </template>
          <template #suffix>
            <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
            <PasswordToggle v-model="passwordVisible" />
          </template>
        </el-input>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" class="w-full" :loading="resetting" @click="handleResetSubmit">
          {{ t("core.login.forgotReset") }}
        </el-button>
      </el-form-item>
    </el-form>

    <div class="forgot-panel-form__footer">
      <el-link type="primary" underline="never" @click="backToLogin">
        {{ t("core.login.forgotBackToLogin") }}
      </el-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { FormInstance } from "element-plus";
import { ElMessage } from "element-plus";
import { Message, Key, Lock } from "@element-plus/icons-vue";
import { forgotPassword, resetPasswordByCode } from "@/api/composables";
import { LOGIN_PATH } from "@/constants";
import { router } from "@/router";

const t = useI18n().t;

const step = ref<1 | 2>(1);
const identifier = ref("");
const sending = ref(false);
const resetting = ref(false);
// 新密码明文开关（suffix 眼睛按钮，与登录面板同款）
const passwordVisible = ref(false);

const stepOneFormRef = ref<FormInstance>();
const stepOneForm = ref({ identifier: "" });
const stepOneRules = {
  identifier: [
    {
      required: true,
      trigger: "blur",
      message: t("core.login.forgotIdentifierRequired"),
    },
  ],
};

const stepTwoFormRef = ref<FormInstance>();
const stepTwoForm = ref({ code: "", newPassword: "" });
const stepTwoRules = {
  code: [
    { required: true, trigger: "blur", message: t("core.login.forgotCodeRequired") },
  ],
  newPassword: [
    { required: true, trigger: "blur", message: t("core.login.forgotNewPasswordRequired") },
  ],
};

async function handleSendCode() {
  const valid = await stepOneFormRef.value
    ?.validate()
    .then(
      () => true,
      () => false
    );
  if (!valid) return;

  sending.value = true;
  try {
    await forgotPassword(stepOneForm.value.identifier);
    identifier.value = stepOneForm.value.identifier;
    step.value = 2;
    ElMessage.success(t("core.login.forgotCodeSent"));
  } catch (err: any) {
    // 原始错误必须留在控制台：展示给用户的是归一化文案
    console.error("send forgot-password code failed", err);
    ElMessage.error(err?.message || t("core.login.forgotSendFailed"));
  } finally {
    sending.value = false;
  }
}

async function handleResetSubmit() {
  const valid = await stepTwoFormRef.value
    ?.validate()
    .then(
      () => true,
      () => false
    );
  if (!valid) return;

  resetting.value = true;
  try {
    await resetPasswordByCode({
      identifier: identifier.value,
      code: stepTwoForm.value.code,
      new_password: stepTwoForm.value.newPassword,
    });
    ElMessage.success(t("core.login.forgotResetSuccess"));
    await router.push(LOGIN_PATH);
  } catch (err: any) {
    console.error("reset password by code failed", err);
    ElMessage.error(err?.message || t("core.login.forgotResetFailed"));
  } finally {
    resetting.value = false;
  }
}

async function backToLogin() {
  await router.push(LOGIN_PATH);
}
</script>

<style scoped>
.forgot-panel-form {
  width: 100%;
}
.forgot-panel-form__title {
  text-align: center;
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 8px;
}
.forgot-panel-form__desc {
  text-align: center;
  font-size: 13px;
  color: var(--el-text-color-secondary);
  margin-bottom: 24px;
}
.forgot-panel-form__footer {
  text-align: center;
  margin-top: 4px;
}
.w-full {
  width: 100%;
}
</style>
