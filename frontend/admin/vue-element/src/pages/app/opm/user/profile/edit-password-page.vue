<template>
  <div
    class="max-w-[540px] rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
  >
    <div
      class="mb-4 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
    >
      <IconifyIcon icon="ri:lock-password-line" class="text-sm" />
      <span>{{ $t("pages.profile.editPasswordTitle") }}</span>
    </div>

    <ElForm ref="formRef" :model="formData" :rules="formRules" label-position="top">
      <ElFormItem :label="$t('pages.user.form.oldPassword')" prop="oldPassword">
        <ElInput
          v-model="formData.oldPassword"
          :type="oldPwdVisible ? 'text' : 'password'"
          :placeholder="$t('common.placeholder.input')"
          clearable
        >
          <template #suffix>
            <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
            <PasswordToggle v-model="oldPwdVisible" />
          </template>
        </ElInput>
      </ElFormItem>

      <ElFormItem :label="$t('pages.user.form.newPassword')" prop="newPassword">
        <ElInput
          v-model="formData.newPassword"
          :type="newPwdVisible ? 'text' : 'password'"
          :placeholder="$t('common.placeholder.input')"
          clearable
        >
          <template #suffix>
            <PasswordToggle v-model="newPwdVisible" />
          </template>
        </ElInput>
      </ElFormItem>

      <div
        v-if="formData.newPassword"
        class="mb-4 rounded-md border border-slate-200 bg-white/80 p-3 dark:border-[#243247] dark:bg-[#131c2e]"
      >
        <div class="mb-2 flex items-center justify-between text-xs">
          <span class="text-slate-500 dark:text-slate-400">{{ $t("pages.profile.passwordStrength") }}</span>
          <span class="font-medium" :class="strength.meta.textColor">
            {{ strength.meta.text }}
          </span>
        </div>
        <div class="mb-2.5 grid grid-cols-4 gap-1.5">
          <div
            v-for="idx in 4"
            :key="idx"
            class="h-1.5 rounded-full transition-colors"
            :class="
              idx <= strength.score
                ? strength.meta.color
                : 'bg-slate-200 dark:bg-slate-700/60'
            "
          />
        </div>
        <div class="flex flex-wrap gap-x-4 gap-y-1 text-xs">
          <span
            v-for="rule in strength.rules"
            :key="rule.key"
            class="inline-flex items-center gap-1"
            :class="
              rule.ok
                ? 'text-emerald-600 dark:text-emerald-400'
                : 'text-slate-400 dark:text-slate-500'
            "
          >
            <IconifyIcon
              :icon="rule.ok ? 'ri:checkbox-circle-fill' : 'ri:close-circle-line'"
              class="text-sm"
            />
            {{ rule.label }}
          </span>
        </div>
      </div>

      <ElFormItem :label="$t('pages.user.form.confirmPassword')" prop="confirmPassword" class="!mb-5">
        <ElInput
          v-model="formData.confirmPassword"
          :type="confirmPwdVisible ? 'text' : 'password'"
          :placeholder="$t('common.placeholder.input')"
          clearable
        >
          <template #suffix>
            <PasswordToggle v-model="confirmPwdVisible" />
          </template>
        </ElInput>
      </ElFormItem>

      <div
        class="flex items-center justify-between border-t border-slate-200 pt-4 dark:border-[#243247]"
      >
        <span class="text-xs text-slate-500 dark:text-slate-400">
          {{ $t("pages.profile.reloginAfterChange") }}
        </span>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ $t("pages.user.button.updatePassword") }}
        </ElButton>
      </div>
    </ElForm>
  </div>
</template>

<script lang="ts" setup>
import { computed, reactive, ref } from "vue";
import { Icon as IconifyIcon } from "@iconify/vue";
import { ElMessage } from "element-plus";

import { useChangePassword } from "@/api/composables";
import { useAuth, $t } from "@go-wind/admin-element";

const { mutateAsync: changePassword } = useChangePassword();
const { forceLogout } = useAuth();

const submitLoading = ref(false);
const formRef = ref();

// 表单数据
const formData = reactive({
  oldPassword: "",
  newPassword: "",
  confirmPassword: "",
});

// 各密码字段明文开关（PasswordToggle 眼睛）
const oldPwdVisible = ref(false);
const newPwdVisible = ref(false);
const confirmPwdVisible = ref(false);

const strength = computed(() => {
  const pwd = formData.newPassword;
  const rules = [
    { key: "len", label: $t("pages.profile.ruleLen8"), ok: pwd.length >= 8 },
    { key: "letter", label: $t("pages.profile.ruleLetter"), ok: /[A-Za-z]/.test(pwd) },
    { key: "digit", label: $t("pages.profile.ruleDigit"), ok: /\d/.test(pwd) },
    { key: "special", label: $t("pages.profile.ruleSpecial"), ok: /[^A-Za-z0-9]/.test(pwd) },
  ];
  const score = rules.filter((r) => r.ok).length;
  const meta =
    score <= 1
      ? { text: $t("pages.profile.strengthWeak"), color: "bg-rose-500", textColor: "text-rose-500" }
      : score === 2
        ? { text: $t("pages.profile.strengthFair"), color: "bg-amber-500", textColor: "text-amber-500" }
        : score === 3
          ? { text: $t("pages.profile.strengthStrong"), color: "bg-blue-500", textColor: "text-blue-500" }
          : { text: $t("pages.profile.strengthVeryStrong"), color: "bg-emerald-500", textColor: "text-emerald-500" };
  return { rules, score, meta };
});

// 表单验证规则
const formRules = {
  oldPassword: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  newPassword: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  confirmPassword: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
};

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
  } catch {
    // 校验失败由 ElForm 就地标红，字段级错误对象无需再记日志
    return;
  }

  // 检查两次输入的密码是否一致
  if (formData.newPassword !== formData.confirmPassword) {
    ElMessage.error($t("common.notification.password_mismatch"));
    return;
  }

  submitLoading.value = true;

  try {
    await changePassword({ oldPassword: formData.oldPassword, newPassword: formData.newPassword });

    // 后端改密成功即吊销本人全部会话（含当前会话），前端同步 forceLogout
    // （不调已失效的 logout API），由路由守卫重定向到登录页。
    ElMessage.success($t("common.notification.passwordChanged"));
    forceLogout();
    return;
  } catch (error) {
    console.error("Failed to change password:", error);
    ElMessage.error((error as any)?.message || $t("common.notification.updateFailed"));
  } finally {
    submitLoading.value = false;
  }
}
</script>
