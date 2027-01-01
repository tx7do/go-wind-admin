<script lang="ts" setup>
import type { identityservicev1_User as User } from '#/api';

import { computed, reactive, ref } from 'vue';

import { $t } from '@vben/locales';
import { formatDateTime } from '@vben/utils';

import {
  Button,
  Form,
  FormItem,
  Input,
  notification,
  Segmented,
  Select,
  Tag,
  Textarea,
  TypographyText,
  Upload,
} from 'ant-design-vue';
import UserAvatar from '#/components/UserAvatar/index.vue';
import { Trash2, Upload as UploadIcon } from 'lucide-vue-next';

import {
  genderList,
  getMe,
  useDeleteAvatar,
  useUpdateUserProfile,
  useUploadAvatar,
} from '#/api';

const { mutateAsync: updateUserProfile } = useUpdateUserProfile();
const { mutateAsync: uploadAvatar } = useUploadAvatar();
const { mutateAsync: deleteAvatar } = useDeleteAvatar();

const user = ref<null | User>(null);
const loading = ref(true);
const saving = ref(false);

const formState = reactive({
  nickname: '',
  realname: '',
  email: '',
  mobile: '',
  telephone: '',
  gender: 'SECRET',
  region: '',
  address: '',
  description: '',
  locale: undefined as string | undefined,
});

// 偏好语言：事务性邮件（找回密码/换绑验证码）按此渲染，空值 = 跟随请求头
// 母语名不随界面语言变化（与后端 DefaultLanguages.native_name 一致）
const localeOptions = [
  { label: '简体中文', value: 'zh-CN' },
  { label: 'English', value: 'en-US' },
  { label: '繁體中文', value: 'zh-TW' },
  { label: '日本語', value: 'ja-JP' },
  { label: '한국어', value: 'ko-KR' },
  { label: 'Español', value: 'es-ES' },
  { label: 'Français', value: 'fr-FR' },
];

const genderOptions = genderList;

const displayName = computed(
  () => user.value?.realname || user.value?.nickname || user.value?.username || '-',
);

function syncFormFromUser(data: null | User) {
  formState.nickname = data?.nickname || '';
  formState.realname = data?.realname || '';
  formState.email = data?.email || '';
  formState.mobile = data?.mobile || '';
  formState.telephone = data?.telephone || '';
  formState.gender = data?.gender || 'SECRET';
  formState.region = data?.region || '';
  formState.address = data?.address || '';
  formState.description = data?.description || '';
  formState.locale = data?.locale || undefined;
}

async function handleSave() {
  if (!user.value?.id) return;
  saving.value = true;
  // email/mobile 须经由账号绑定验证码流程修改，提交时剥离避免假成功
  const { email: _email, mobile: _mobile, ...profileValues } = formState;
  try {
    await updateUserProfile({ id: user.value.id, values: profileValues });
    await reload();
    notification.success({
      message: $t('ui.notification.update_success'),
    });
  } catch (error: any) {
    console.error('Failed to update profile:', error);
    notification.error({
      message: error?.message || $t('ui.notification.update_failed'),
    });
  } finally {
    saving.value = false;
  }
}

/**
 * 头像上传前置校验：仅允许图片，且不超过 5MB（后端上限 50MB，此处更严格以避免无谓的 base64 转换开销）
 */
function beforeAvatarUpload(file: File): boolean {
  const isImage = file.type.startsWith('image/');
  const withinSize = file.size / 1024 / 1024 < 5;
  if (!isImage || !withinSize) {
    notification.error({
      message: $t('ui.notification.upload_failed'),
    });
    return false;
  }
  return true;
}

/**
 * 头像上传：将选中文件转为 base64（剥离 dataURL 前缀），调用 UploadAvatar，成功后刷新预览。
 * 后端用 base64.StdEncoding.DecodeString 解码，不识别 dataURL 前缀，故必须传纯 base64。
 */
function handleUploadAvatar(options: any) {
  const { file, onSuccess, onError } = options;

  const reader = new FileReader();
  reader.addEventListener('load', async (e) => {
    try {
      const dataUrl = e.target?.result as string;
      const base64 = dataUrl.replace(/^data:[^;]+;base64,/, '');
      await uploadAvatar({ imageBase64: base64 });
      await reload();
      onSuccess?.({}, file);
      notification.success({
        message: $t('ui.notification.upload_success'),
      });
    } catch (error: any) {
      console.error('Failed to upload avatar:', error);
      try {
        onError?.(error, file);
      } catch {
        // onError 自身异常无需上报：此时上传失败的 notification 已带出原因
      }
      notification.error({
        message: error?.message || $t('ui.notification.upload_failed'),
      });
    }
  });
  reader.addEventListener('error', () => {
    console.error('Failed to read avatar file:', reader.error);
    try {
      onError?.(reader.error, file);
    } catch {
      // 同上：reader 失败原因已由 upload_failed 提示承载
    }
    notification.error({
      message: $t('ui.notification.upload_failed'),
    });
  });
  reader.readAsDataURL(file);
}

/**
 * 删除头像：调用 DeleteAvatar，成功后刷新预览。
 */
async function handleDeleteAvatar() {
  try {
    await deleteAvatar();
    await reload();
    notification.success({
      message: $t('ui.notification.delete_success'),
    });
  } catch (error: any) {
    console.error('Failed to delete avatar:', error);
    notification.error({
      message: error?.message || $t('ui.notification.delete_failed'),
    });
  }
}

async function reload() {
  try {
    const res = await getMe();
    user.value = res ?? null;
    syncFormFromUser(user.value);
  } catch (error) {
    console.error('Failed to load user data:', error);
  } finally {
    loading.value = false;
  }
}

reload();
</script>

<template>
  <div v-if="!loading" class="flex flex-col gap-4 lg:flex-row lg:items-start">
    <!-- 左侧表单区 -->
    <div
      class="min-w-0 flex-1 rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div
        class="mb-4 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
      >
        {{ $t('page.user.personalInfoSection') }}
      </div>

      <Form layout="vertical" :model="formState">
        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <FormItem name="nickname" :label="$t('page.user.table.nickname')">
            <Input
              v-model:value="formState.nickname"
              allow-clear
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>

          <FormItem name="realname" :label="$t('page.user.table.realname')">
            <Input
              v-model:value="formState.realname"
              allow-clear
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>

          <FormItem name="email" :label="$t('page.user.table.email')">
            <Input
              v-model:value="formState.email"
              disabled
              class="font-mono"
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>

          <FormItem name="mobile" :label="$t('page.user.table.mobile')">
            <Input
              v-model:value="formState.mobile"
              disabled
              class="font-mono tabular-nums"
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>

          <FormItem name="telephone" :label="$t('page.user.table.telephone')">
            <Input
              v-model:value="formState.telephone"
              allow-clear
              class="font-mono tabular-nums"
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>

          <FormItem name="gender" :label="$t('page.user.table.gender')">
            <Segmented v-model:value="formState.gender" :options="genderOptions" />
          </FormItem>

          <FormItem name="region" :label="$t('page.user.table.region')">
            <Input
              v-model:value="formState.region"
              allow-clear
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>

          <FormItem name="locale" :label="$t('page.user.table.locale')">
            <Select
              v-model:value="formState.locale"
              allow-clear
              :options="localeOptions"
              :placeholder="$t('ui.placeholder.select')"
            />
          </FormItem>
        </div>

        <FormItem name="address" :label="$t('page.user.table.address')">
          <Input
            v-model:value="formState.address"
            allow-clear
            :placeholder="$t('ui.placeholder.input')"
          />
        </FormItem>

        <FormItem name="description" :label="$t('page.user.table.description')" class="!mb-5">
          <Textarea
            v-model:value="formState.description"
            :rows="3"
            allow-clear
            :placeholder="$t('ui.placeholder.input')"
          />
        </FormItem>

        <div class="flex justify-end border-t border-slate-200 pt-4 dark:border-[#243247]">
          <Button type="primary" :loading="saving" @click="handleSave">
            {{ $t('page.user.button.updateUserInfo') }}
          </Button>
        </div>
      </Form>
    </div>

    <!-- 右侧头像与账号概览卡片 -->
    <div
      class="w-full shrink-0 rounded-lg border border-slate-200 bg-slate-50/70 p-5 lg:w-[320px] dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div
        class="flex flex-col items-center border-b border-slate-200 pb-5 dark:border-[#243247]"
      >
        <UserAvatar :user="user" :size="88" :font-size="36" />
        <div class="mt-3 text-base font-semibold text-slate-900 dark:text-slate-100">
          {{ displayName }}
        </div>
        <TypographyText
          v-if="user?.username"
          :copyable="{ text: user.username }"
          class="!mb-0 mt-1 inline-flex items-center rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
        >
          @{{ user.username }}
        </TypographyText>
        <div class="mt-4 flex items-center gap-2">
          <Upload
            :show-upload-list="false"
            :multiple="false"
            accept="image/*"
            :before-upload="beforeAvatarUpload"
            :custom-request="handleUploadAvatar"
          >
            <Button type="primary" size="small">
              <template #icon>
                <UploadIcon class="inline-block h-3.5 w-3.5 align-[-2px]" />
              </template>
              {{ $t('page.user.button.uploadAvatar') }}
            </Button>
          </Upload>
          <Button v-if="user?.avatar" danger size="small" @click="handleDeleteAvatar">
            <template #icon>
              <Trash2 class="inline-block h-3.5 w-3.5 align-[-2px]" />
            </template>
            {{ $t('page.user.button.deleteAvatar') }}
          </Button>
        </div>
      </div>

      <div class="mt-3 divide-y divide-slate-200/70 dark:divide-[#1e293b]">
        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t('page.user.profile.info.roleNames') }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <div v-if="user?.roleNames?.length" class="flex flex-wrap justify-end gap-1">
              <Tag v-for="role in user.roleNames" :key="role" color="purple" class="!m-0">
                {{ role }}
              </Tag>
            </div>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t('page.user.profile.info.orgUnitNames') }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <div v-if="user?.orgUnitNames?.length" class="flex flex-wrap justify-end gap-1">
              <Tag v-for="org in user.orgUnitNames" :key="org" class="!m-0">
                {{ org }}
              </Tag>
            </div>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t('page.user.profile.info.positionNames') }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <div v-if="user?.positionNames?.length" class="flex flex-wrap justify-end gap-1">
              <Tag v-for="pos in user.positionNames" :key="pos" color="blue" class="!m-0">
                {{ pos }}
              </Tag>
            </div>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t('page.user.profile.info.tenantName') }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <span v-if="user?.tenantName">{{ user.tenantName }}</span>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t('page.user.profile.info.lastLoginAt') }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <span class="font-mono tabular-nums">
              {{ formatDateTime(user?.lastLoginAt ?? '') || '-' }}
            </span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t('page.user.profile.info.lastLoginIp') }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <TypographyText
              v-if="user?.lastLoginIp"
              :copyable="{ text: user.lastLoginIp }"
              class="!mb-0 font-mono text-xs tabular-nums text-slate-800 dark:text-slate-200"
            >
              {{ user.lastLoginIp }}
            </TypographyText>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t('page.user.profile.info.createdAt') }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <span class="font-mono tabular-nums">
              {{ formatDateTime(user?.createdAt ?? '') || '-' }}
            </span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
