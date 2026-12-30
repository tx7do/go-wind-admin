<template>
  <div>
    <div class="max-w-[720px] space-y-3">
      <div
        v-for="item in bindList"
        :key="item.key"
        class="flex items-center justify-between gap-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div class="flex min-w-0 items-center gap-3.5">
          <div
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg"
            :class="
              item.bound
                ? 'bg-emerald-500/10 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-400'
                : 'bg-slate-200/70 text-slate-500 dark:bg-[#1a2436] dark:text-slate-400'
            "
          >
            <IconifyIcon :icon="item.avatar" class="text-lg" />
          </div>
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold text-slate-900 dark:text-slate-100">
                {{ item.title }}
              </span>
              <ElTag :type="item.bound ? 'success' : 'info'" size="small" class="!m-0">
                {{ item.bound ? $t("pages.profile.bound") : $t("pages.profile.unbound") }}
              </ElTag>
            </div>
            <div class="mt-1 truncate text-xs text-slate-500 dark:text-slate-400">
              <span v-if="item.bound" class="font-mono">{{ item.valueText }}</span>
              <span v-else>{{ item.description }}</span>
            </div>
          </div>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <ElButton
            v-if="item.key === 'email'"
            type="primary"
            plain
            size="small"
            @click="openBind"
          >
            {{
              user?.email
                ? $t("pages.user.accountBind.rebind")
                : $t("pages.user.accountBind.bindNow")
            }}
          </ElButton>
          <ElButton size="small" @click="emit('switchTab', '1')">
            {{ $t("pages.user.accountBind.modify") }}
          </ElButton>
        </div>
      </div>
    </div>

    <!-- 绑定邮箱抽屉：发送验证码 → 输入验证码完成绑定 -->
    <ElDrawer
      v-model="bindOpen"
      :title="$t('pages.user.accountBind.bindEmailTitle')"
      size="480px"
      :append-to-body="true"
      :destroy-on-close="true"
    >
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <ElForm label-position="top">
          <ElFormItem :label="$t('pages.user.accountBind.newEmail')" required>
            <ElInput
              v-model="bindEmail"
              :placeholder="$t('pages.user.accountBind.newEmailPlaceholder')"
              :input-style="monoInputStyle"
            />
          </ElFormItem>
          <ElFormItem :label="$t('pages.user.accountBind.vcode')" required class="!mb-0">
            <div class="flex w-full gap-2">
              <ElInput
                v-model="bindCode"
                :placeholder="$t('pages.user.accountBind.vcodePlaceholder')"
                :input-style="monoTabularInputStyle"
              />
              <ElButton :disabled="codeSent" :loading="sending" @click="handleSendCode">
                {{
                  codeSent
                    ? $t("pages.user.accountBind.codeSent")
                    : $t("pages.user.accountBind.sendVcode")
                }}
              </ElButton>
            </div>
          </ElFormItem>
        </ElForm>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <ElButton @click="bindOpen = false">{{ $t("common.button.cancel") }}</ElButton>
          <ElButton type="primary" :loading="verifying" @click="handleVerify">
            {{ $t("common.button.confirm") }}
          </ElButton>
        </div>
      </template>
    </ElDrawer>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { Icon as IconifyIcon } from "@iconify/vue";
import { ElMessage } from "element-plus";

import { useGetUserProfile } from "@/api/composables";
import { apiClient } from "@/api/client";
import { queryClient } from "@/plugins/vue-query";
import { $t } from "@go-wind/admin-element";

const emit = defineEmits<{ switchTab: [key: string] }>();

const { data: user } = useGetUserProfile();

const monoInputStyle = {
  fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
};
const monoTabularInputStyle = {
  fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
  fontVariantNumeric: "tabular-nums",
};

const maskEmail = (email: string) => {
  const at = email.lastIndexOf("@");
  if (at <= 0) return email;
  return `${email.slice(0, Math.min(2, at))}***${email.slice(at)}`;
};

const maskPhone = (phone: string) => {
  if (phone.length < 7) return phone;
  return `${phone.slice(0, 3)}****${phone.slice(-4)}`;
};

interface BindItem {
  key: string;
  title: string;
  bound: boolean;
  valueText: string;
  description: string;
  avatar: string;
}

const bindList = computed<BindItem[]>(() => {
  const email = user.value?.email ?? "";
  const mobile = user.value?.mobile ?? "";

  return [
    {
      key: "email",
      title: $t("pages.user.accountBind.email"),
      bound: !!email,
      valueText: email ? maskEmail(email) : "",
      description: email
        ? $t("pages.user.accountBind.bound", { value: maskEmail(email) })
        : $t("pages.user.accountBind.unbound"),
      avatar: "ri:mail-line",
    },
    {
      key: "phone",
      title: $t("pages.user.accountBind.phone"),
      bound: !!mobile,
      valueText: mobile ? maskPhone(mobile) : "",
      description: mobile
        ? $t("pages.user.accountBind.bound", { value: maskPhone(mobile) })
        : $t("pages.user.accountBind.unbound"),
      avatar: "ri:smartphone-line",
    },
  ];
});

// ===== 绑定邮箱（发送验证码 → 校验并写入 EMAIL 凭证）=====
const bindOpen = ref(false);
const bindEmail = ref("");
const bindCode = ref("");
const codeSent = ref(false);
const sending = ref(false);
const verifying = ref(false);

function openBind() {
  bindEmail.value = user.value?.email ?? "";
  bindCode.value = "";
  codeSent.value = false;
  bindOpen.value = true;
}

async function handleSendCode() {
  const email = bindEmail.value.trim();
  if (!email) {
    ElMessage.error($t("pages.user.accountBind.newEmailRequired"));
    return;
  }
  sending.value = true;
  try {
    await apiClient.userProfileService.BindContact({ email: { email } });
    codeSent.value = true;
    ElMessage.success($t("pages.user.accountBind.codeSent"));
  } catch (error: any) {
    console.error("Failed to send bind code:", error);
    ElMessage.error(error?.message || $t("pages.user.accountBind.vcodeSendFailed"));
  } finally {
    sending.value = false;
  }
}

async function handleVerify() {
  const email = bindEmail.value.trim();
  if (!email || !bindCode.value) {
    ElMessage.error($t("pages.user.accountBind.vcodeRequired"));
    return;
  }
  verifying.value = true;
  try {
    await apiClient.userProfileService.VerifyContact({
      email: { email, code: bindCode.value },
    });
    ElMessage.success($t("pages.user.accountBind.bindSuccess"));
    bindOpen.value = false;
    // 刷新用户信息以更新绑定状态展示（本页读 userProfile，顶栏头像等读 getMe）
    queryClient.invalidateQueries({ queryKey: ["getMe"] });
    queryClient.invalidateQueries({ queryKey: ["userProfile"] });
  } catch (error: any) {
    console.error("Failed to verify bind code:", error);
    ElMessage.error(error?.message || $t("pages.user.accountBind.bindFailed"));
  } finally {
    verifying.value = false;
  }
}
</script>
