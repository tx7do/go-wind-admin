<template>
  <div v-loading="pageLoading" class="flex flex-col gap-4 lg:flex-row lg:items-start">
    <!-- 左侧表单区 -->
    <div
      class="min-w-0 flex-1 rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div
        class="mb-4 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
      >
        {{ $t("pages.profile.personalInfoSection") }}
      </div>

      <ElForm ref="formRef" :model="formData" label-position="top">
        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.user.profile.field.nickname')">
            <ElInput
              v-model="formData.nickname"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.user.profile.field.realname')">
            <ElInput
              v-model="formData.realname"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.user.profile.field.email')">
            <ElInput
              v-model="formData.email"
              :placeholder="$t('common.placeholder.input')"
              disabled
              :input-style="monoInputStyle"
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.user.profile.field.mobile')">
            <ElInput
              v-model="formData.mobile"
              :placeholder="$t('common.placeholder.input')"
              disabled
              :input-style="monoTabularInputStyle"
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.user.profile.field.telephone')">
            <ElInput
              v-model="formData.telephone"
              :placeholder="$t('common.placeholder.input')"
              clearable
              :input-style="monoTabularInputStyle"
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.user.profile.field.gender')">
            <div
              class="inline-flex items-center rounded-md border border-slate-200 bg-slate-100/80 p-0.5 dark:border-white/[0.06] dark:bg-white/[0.04]"
            >
              <button
                v-for="item in genderOptions"
                :key="item.value"
                type="button"
                class="cursor-pointer rounded px-3.5 py-1 text-xs font-medium transition-all"
                :class="
                  formData.gender === item.value
                    ? 'bg-white text-slate-900 shadow-sm dark:bg-[#1e2d45] dark:text-[#f8fafc] dark:shadow-[inset_0_0_0_1px_rgba(255,255,255,0.08)]'
                    : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                "
                @click="formData.gender = item.value"
              >
                {{ item.label }}
              </button>
            </div>
          </ElFormItem>

          <ElFormItem :label="$t('pages.user.profile.field.region')">
            <ElInput
              v-model="formData.region"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>

          <!-- 偏好语言：事务性邮件（找回密码/换绑验证码）按此渲染，留空 = 跟随请求头 -->
          <ElFormItem :label="$t('pages.user.profile.field.locale')">
            <ElSelect
              v-model="formData.locale"
              :placeholder="$t('common.placeholder.select')"
              clearable
              class="w-full"
            >
              <ElOption
                v-for="opt in localeOptions"
                :key="opt.code"
                :label="opt.name"
                :value="opt.code"
              />
            </ElSelect>
          </ElFormItem>
        </div>

        <ElFormItem :label="$t('pages.user.profile.field.address')">
          <ElInput
            v-model="formData.address"
            :placeholder="$t('common.placeholder.input')"
            clearable
          />
        </ElFormItem>

        <ElFormItem :label="$t('pages.user.profile.field.description')" class="!mb-5">
          <ElInput
            v-model="formData.description"
            type="textarea"
            :rows="3"
            :placeholder="$t('common.placeholder.input')"
            clearable
          />
        </ElFormItem>

        <div class="flex justify-end border-t border-slate-200 pt-4 dark:border-[#243247]">
          <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
            {{ $t("pages.user.button.updateUserInfo") }}
          </ElButton>
        </div>
      </ElForm>
    </div>

    <!-- 右侧头像与账号概览卡片 -->
    <div
      class="w-full shrink-0 rounded-lg border border-slate-200 bg-slate-50/70 p-5 lg:w-[320px] dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div class="flex flex-col items-center border-b border-slate-200 pb-5 dark:border-[#243247]">
        <UserAvatar :user="userInfo" :size="88" :font-size="36" />
        <div class="mt-3 text-base font-semibold text-slate-900 dark:text-slate-100">
          {{ userInfo?.realname || userInfo?.nickname || userInfo?.username || "-" }}
        </div>
        <button
          v-if="userInfo?.username"
          type="button"
          class="mt-1 inline-flex cursor-pointer items-center gap-1.5 rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 transition-colors hover:border-blue-400 hover:text-blue-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300 dark:hover:border-blue-400/60 dark:hover:text-blue-300"
          :title="copiedKey === 'username' ? $t('pages.profile.copied') : $t('pages.profile.clickToCopy')"
          @click="copyText(userInfo.username, 'username')"
        >
          <span>@{{ userInfo.username }}</span>
          <IconifyIcon
            :icon="copiedKey === 'username' ? 'ri:check-line' : 'ri:file-copy-line'"
            class="text-[12px]"
            :class="copiedKey === 'username' ? 'text-emerald-500' : 'opacity-70'"
          />
        </button>

        <div class="mt-4 flex items-center gap-2">
          <ElUpload
            :show-file-list="false"
            accept="image/*"
            :before-upload="beforeAvatarUpload"
            :http-request="handleUploadAvatar"
          >
            <ElButton type="primary" size="small">
              <IconifyIcon icon="ri:upload-2-line" class="mr-1 text-sm" />
              {{ $t("pages.user.button.uploadAvatar") }}
            </ElButton>
          </ElUpload>
          <ElButton v-if="userInfo?.avatar" type="danger" plain size="small" @click="handleDeleteAvatar">
            <IconifyIcon icon="ri:delete-bin-line" class="mr-1 text-sm" />
            {{ $t("pages.user.button.deleteAvatar") }}
          </ElButton>
        </div>
      </div>

      <!-- 账号归属信息（只读）：自助页里唯一能看到自己的角色/组织/岗位/租户的入口 -->
      <div class="mt-3 divide-y divide-slate-200/70 dark:divide-[#1e293b]">
        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t("pages.user.profile.info.roleNames") }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <div v-if="userInfo?.roleNames?.length" class="flex flex-wrap justify-end gap-1">
              <ElTag
                v-for="role in userInfo.roleNames"
                :key="role"
                size="small"
                type="info"
                effect="plain"
                class="!m-0"
              >
                {{ role }}
              </ElTag>
            </div>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t("pages.user.profile.info.orgUnitNames") }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <div v-if="userInfo?.orgUnitNames?.length" class="flex flex-wrap justify-end gap-1">
              <ElTag
                v-for="org in userInfo.orgUnitNames"
                :key="org"
                size="small"
                effect="plain"
                class="!m-0"
              >
                {{ org }}
              </ElTag>
            </div>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t("pages.user.profile.info.positionNames") }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <div v-if="userInfo?.positionNames?.length" class="flex flex-wrap justify-end gap-1">
              <ElTag
                v-for="pos in userInfo.positionNames"
                :key="pos"
                size="small"
                type="primary"
                effect="plain"
                class="!m-0"
              >
                {{ pos }}
              </ElTag>
            </div>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t("pages.user.profile.info.tenantName") }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <span v-if="userInfo?.tenantName">{{ userInfo.tenantName }}</span>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t("pages.user.profile.info.lastLoginAt") }}
          </span>
          <div class="min-w-0 text-right font-mono font-medium tabular-nums text-slate-800 dark:text-slate-200">
            {{ formatDateTime(userInfo?.lastLoginAt ?? "") || "-" }}
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t("pages.user.profile.info.lastLoginIp") }}
          </span>
          <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
            <button
              v-if="userInfo?.lastLoginIp"
              type="button"
              class="inline-flex cursor-pointer items-center gap-1 font-mono text-xs tabular-nums text-slate-800 transition-colors hover:text-blue-600 dark:text-slate-200 dark:hover:text-blue-400"
              :title="copiedKey === 'lastLoginIp' ? $t('pages.profile.copied') : $t('pages.profile.clickToCopy')"
              @click="copyText(userInfo.lastLoginIp, 'lastLoginIp')"
            >
              <span>{{ userInfo.lastLoginIp }}</span>
              <IconifyIcon
                :icon="copiedKey === 'lastLoginIp' ? 'ri:check-line' : 'ri:file-copy-line'"
                class="text-[12px]"
                :class="copiedKey === 'lastLoginIp' ? 'text-emerald-500' : 'opacity-60'"
              />
            </button>
            <span v-else class="text-slate-400">-</span>
          </div>
        </div>

        <div class="flex items-start justify-between gap-3 py-2 text-xs">
          <span class="shrink-0 text-slate-500 dark:text-slate-400">
            {{ $t("pages.user.profile.info.createdAt") }}
          </span>
          <div class="min-w-0 text-right font-mono font-medium tabular-nums text-slate-800 dark:text-slate-200">
            {{ formatDateTime(userInfo?.createdAt ?? "") || "-" }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, reactive, ref } from "vue";
import { Icon as IconifyIcon } from "@iconify/vue";
import { ElMessage } from "element-plus";
import type { UploadRequestOptions, UploadRawFile } from "element-plus";

import {
  genderList,
  getMe,
  useDeleteAvatar,
  useUpdateUserProfile,
  useUploadAvatar,
} from "@/api/composables";
import { queryClient } from "@/plugins/vue-query";
import { formatDateTime } from "@/utils";
import UserAvatar from "@/components/UserAvatar/index.vue";
import type { identityservicev1_User } from "@/api/generated/admin/service/v1";
import { $t } from "@go-wind/admin-element";
import { localeOptions } from "@/locales/options";

const { mutateAsync: updateUserProfile } = useUpdateUserProfile();
const { mutateAsync: uploadAvatar } = useUploadAvatar();
const { mutateAsync: deleteAvatar } = useDeleteAvatar();

const currentUserId = ref<string>();
const submitLoading = ref(false);
const pageLoading = ref(true);
const formRef = ref();
const userInfo = ref<identityservicev1_User | null>(null);
const copiedKey = ref<string | null>(null);

const monoInputStyle = {
  fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
};
const monoTabularInputStyle = {
  fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
  fontVariantNumeric: "tabular-nums",
};

// 表单数据
const formData = reactive({
  nickname: "",
  realname: "",
  email: "",
  mobile: "",
  telephone: "",
  gender: "SECRET" as string,
  region: "",
  address: "",
  description: "",
  locale: "",
});

const genderOptions = computed(() => {
  const allowed = ["MALE", "FEMALE", "SECRET"];
  const mapped = genderList.value.filter((item) => allowed.includes(String(item.value)));
  if (mapped.length === 3) {
    return mapped.map((item) => ({ value: String(item.value), label: item.label }));
  }
  return [
    { value: "MALE", label: $t("pages.profile.genderMale") },
    { value: "FEMALE", label: $t("pages.profile.genderFemale") },
    { value: "SECRET", label: $t("pages.profile.genderSecret") },
  ];
});

// 默认头像由 <UserAvatar> 统一处理

async function copyText(text: string, key: string) {
  try {
    await navigator.clipboard.writeText(text);
    copiedKey.value = key;
    ElMessage.success($t("pages.profile.copied"));
    window.setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = null;
    }, 1500);
  } catch (error) {
    console.error("Failed to copy text:", error);
    ElMessage.error($t("pages.profile.copyFailed"));
  }
}

// 加载用户信息：资料表单与右侧只读块/头像同源，故直接取 getMe 的完整 User
async function loadUserData() {
  pageLoading.value = true;
  try {
    const data = await getMe();
    if (data) {
      userInfo.value = data;
      currentUserId.value = data.id;
      Object.assign(formData, {
        nickname: data.nickname || "",
        realname: data.realname || "",
        email: data.email || "",
        mobile: data.mobile || "",
        telephone: data.telephone || "",
        gender: data.gender || "SECRET",
        region: data.region || "",
        address: data.address || "",
        description: data.description || "",
        locale: data.locale || "",
      });
    }
  } catch (error) {
    console.error("Failed to load user data:", error);
  } finally {
    pageLoading.value = false;
  }
}

// 顶栏头像等消费方读的是 getMe / userProfile 两个键，改动后一起失效
function refreshUserProfile() {
  queryClient.invalidateQueries({ queryKey: ["getMe"] });
  queryClient.invalidateQueries({ queryKey: ["userProfile"] });
}

// 提交表单
async function handleSubmit() {
  submitLoading.value = true;

  try {
    // email/mobile 须经由账号绑定验证码流程修改，提交时剥离避免假成功
    const { email: _email, mobile: _mobile, ...profileValues } = formData;
    await updateUserProfile({ id: currentUserId.value!, values: profileValues });
    ElMessage.success($t("common.notification.updateSuccess"));
    refreshUserProfile();
  } catch (error: any) {
    console.error("Failed to update profile:", error);
    ElMessage.error(error?.message || $t("common.notification.updateFailed"));
  } finally {
    submitLoading.value = false;
  }
}

/**
 * 头像上传前置校验：仅允许图片，且不超过 5MB（后端上限 50MB，此处更严格以避免无谓的 base64 转换开销）
 */
function beforeAvatarUpload(file: UploadRawFile) {
  const isImage = file.type.startsWith("image/");
  const withinSize = file.size / 1024 / 1024 < 5;
  if (!isImage || !withinSize) {
    ElMessage.error($t("pages.user.profile.notice.uploadFailed"));
    return false;
  }
  return true;
}

/**
 * 头像上传：选中文件转 base64（剥离 dataURL 前缀）后提交。
 * 后端用 base64.StdEncoding.DecodeString 解码，不识别 dataURL 前缀，故必须传纯 base64。
 */
async function handleUploadAvatar(options: UploadRequestOptions) {
  const reader = new FileReader();
  reader.addEventListener("load", async () => {
    try {
      const dataUrl = reader.result as string;
      const base64 = dataUrl.replace(/^data:[^;]+;base64,/, "");
      await uploadAvatar({ imageBase64: base64 });
      await loadUserData();
      refreshUserProfile();
      ElMessage.success($t("pages.user.profile.notice.uploadSuccess"));
    } catch (error) {
      console.error("Failed to upload avatar:", error);
      ElMessage.error($t("pages.user.profile.notice.uploadFailed"));
    }
  });
  reader.addEventListener("error", () => {
    console.error("Failed to read avatar file:", reader.error);
    ElMessage.error($t("pages.user.profile.notice.uploadFailed"));
  });
  reader.readAsDataURL(options.file);
}

async function handleDeleteAvatar() {
  try {
    await deleteAvatar();
    await loadUserData();
    refreshUserProfile();
    ElMessage.success($t("common.notification.deleteSuccess"));
  } catch (error) {
    console.error("Failed to delete avatar:", error);
    ElMessage.error($t("common.notification.deleteFailed"));
  }
}

// 初始化
loadUserData();
</script>
