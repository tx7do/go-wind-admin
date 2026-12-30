<script lang="ts" setup>
import type { FormInstance } from 'ant-design-vue';

import { computed, reactive, ref } from 'vue';

import { $t } from '@vben/locales';

import { Button, Drawer, Form, FormItem, Input, message, Tag } from 'ant-design-vue';
import { Mail, Smartphone } from 'lucide-vue-next';

import { apiClient, useGetUserProfile } from '#/api';
import { queryClient } from '#/plugins/vue-query';

const emit = defineEmits<{ switchTab: [key: string] }>();

const { data: user } = useGetUserProfile();

const maskEmail = (email: string) => {
  const at = email.lastIndexOf('@');
  if (at <= 0) return email;
  return `${email.slice(0, Math.min(2, at))}***${email.slice(at)}`;
};

const maskPhone = (phone: string) => {
  if (phone.length < 7) return phone;
  return `${phone.slice(0, 3)}****${phone.slice(-4)}`;
};

const bindList = computed(() => {
  const email = user.value?.email ?? '';
  const mobile = user.value?.mobile ?? '';

  return [
    {
      key: 'email',
      title: $t('page.user.profile.bind.email'),
      bound: !!email,
      valueText: email ? maskEmail(email) : '',
      description: email
        ? $t('page.user.profile.bind.bound', { value: maskEmail(email) })
        : $t('page.user.profile.bind.unbound'),
    },
    {
      key: 'phone',
      title: $t('page.user.profile.bind.phone'),
      bound: !!mobile,
      valueText: mobile ? maskPhone(mobile) : '',
      description: mobile
        ? $t('page.user.profile.bind.bound', { value: maskPhone(mobile) })
        : $t('page.user.profile.bind.unbound'),
    },
  ];
});

// ===== 绑定邮箱（发送验证码 → 校验并写入 EMAIL 凭证）=====
const bindOpen = ref(false);
const bindFormRef = ref<FormInstance>();
const bindForm = reactive({ email: '', code: '' });
const codeSent = ref(false);
const sending = ref(false);
const verifying = ref(false);

function openBind() {
  bindForm.email = user.value?.email ?? '';
  bindForm.code = '';
  codeSent.value = false;
  bindOpen.value = true;
}

async function handleSendCode() {
  try {
    await bindFormRef.value?.validateFields(['email']);
  } catch {
    return;
  }
  const email = bindForm.email.trim();
  if (!email) {
    message.error($t('page.user.profile.bind.newEmailRequired'));
    return;
  }
  sending.value = true;
  try {
    await apiClient.userProfileService.BindContact({ email: { email } });
    codeSent.value = true;
    message.success($t('page.user.profile.bind.codeSent'));
  } catch (error: any) {
    console.error('Failed to send bind code:', error);
    message.error(error?.message || $t('page.user.profile.bind.vcodeSendFailed'));
  } finally {
    sending.value = false;
  }
}

async function handleVerify() {
  try {
    await bindFormRef.value?.validate();
  } catch {
    return;
  }
  const email = bindForm.email.trim();
  const code = bindForm.code.trim();
  if (!email || !code) {
    message.error($t('page.user.profile.bind.vcodeRequired'));
    return;
  }
  verifying.value = true;
  try {
    await apiClient.userProfileService.VerifyContact({
      email: { email, code },
    });
    message.success($t('page.user.profile.bind.bindSuccess'));
    bindOpen.value = false;
    queryClient.invalidateQueries({ queryKey: ['getMe'] });
  } catch (error: any) {
    console.error('Failed to verify bind code:', error);
    message.error(error?.message || $t('page.user.profile.bind.bindFailed'));
  } finally {
    verifying.value = false;
  }
}
</script>

<template>
  <div class="max-w-[720px] space-y-3">
    <div
      v-for="item in bindList"
      :key="item.key"
      class="flex items-center justify-between gap-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div class="flex min-w-0 items-center gap-3.5">
        <div
          :class="
            item.bound
              ? 'flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-emerald-500/10 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-400'
              : 'flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-slate-200/70 text-slate-500 dark:bg-[#1a2436] dark:text-slate-400'
          "
        >
          <Mail v-if="item.key === 'email'" class="h-5 w-5" />
          <Smartphone v-else class="h-5 w-5" />
        </div>
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <span class="text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ item.title }}
            </span>
            <Tag :color="item.bound ? 'success' : 'default'" class="!m-0">
              {{ item.bound ? $t('page.user.bound') : $t('page.user.unbound') }}
            </Tag>
          </div>
          <div class="mt-1 truncate text-xs text-slate-500 dark:text-slate-400">
            <span v-if="item.bound" class="font-mono">{{ item.valueText }}</span>
            <span v-else>{{ item.description }}</span>
          </div>
        </div>
      </div>

      <div class="flex shrink-0 items-center gap-2">
        <Button
          v-if="item.key === 'email'"
          type="primary"
          ghost
          size="small"
          @click="openBind"
        >
          {{
            user?.email
              ? $t('page.user.profile.bind.rebind')
              : $t('page.user.profile.bind.bindNow')
          }}
        </Button>
        <Button size="small" @click="emit('switchTab', '1')">
          {{ $t('page.user.profile.bind.modify') }}
        </Button>
      </div>
    </div>
  </div>

  <!-- 绑定邮箱抽屉：发送验证码 → 校验并写入 EMAIL 凭证 -->
  <Drawer
    v-model:open="bindOpen"
    :title="$t('page.user.profile.bind.bindEmailTitle')"
    destroy-on-close
    :width="480"
  >
    <div
      class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <Form ref="bindFormRef" layout="vertical" :model="bindForm">
        <FormItem
          name="email"
          :label="$t('page.user.profile.bind.newEmail')"
          :rules="[{ required: true, message: $t('page.user.profile.bind.newEmailRequired') }]"
        >
          <Input
            v-model:value="bindForm.email"
            class="font-mono"
            :placeholder="$t('page.user.profile.bind.newEmailPlaceholder')"
          />
        </FormItem>
        <FormItem
          name="code"
          :label="$t('page.user.profile.bind.vcode')"
          :rules="[{ required: true, message: $t('page.user.profile.bind.vcodeRequired') }]"
          class="!mb-0"
        >
          <div class="flex gap-2">
            <Input
              v-model:value="bindForm.code"
              class="font-mono tabular-nums"
              :placeholder="$t('page.user.profile.bind.vcodePlaceholder')"
            />
            <Button :disabled="codeSent" :loading="sending" @click="handleSendCode">
              {{
                codeSent
                  ? $t('page.user.profile.bind.codeSent')
                  : $t('page.user.profile.bind.sendVcode')
              }}
            </Button>
          </div>
        </FormItem>
      </Form>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <Button @click="bindOpen = false">{{ $t('ui.button.cancel') }}</Button>
        <Button type="primary" :loading="verifying" @click="handleVerify">
          {{ $t('ui.button.ok') }}
        </Button>
      </div>
    </template>
  </Drawer>
</template>
