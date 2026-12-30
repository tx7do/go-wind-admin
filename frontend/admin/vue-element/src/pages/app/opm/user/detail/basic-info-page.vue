<template>
  <div v-loading="pageLoading" class="h-full w-full overflow-auto">
    <div v-if="data" class="space-y-4 p-5">
      <!-- 顶部用户概览横幅 -->
      <div
        class="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div class="flex items-center gap-4">
          <UserAvatar :user="data" :size="72" :font-size="32" />
          <div class="space-y-1.5">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-xl font-semibold text-slate-900 dark:text-slate-100">
                {{ data.realname || data.username }}
              </span>
              <ElTag
                v-if="data.status"
                size="small"
                :type="userStatusToType(data.status)"
                class="!m-0"
              >
                {{ userStatusToName(data.status) || data.status }}
              </ElTag>
              <ElTag size="small" :type="genderToType(data.gender)" class="!m-0">
                {{ genderToName(data.gender) || "-" }}
              </ElTag>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="inline-flex cursor-pointer items-center gap-1 rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 transition-colors hover:border-slate-300 hover:text-slate-900 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300 dark:hover:border-[#3b4e6b] dark:hover:text-slate-100"
                @click="copyText(data.username)"
              >
                <span>@{{ data.username }}</span>
                <ElIcon class="text-[11px] opacity-70"><CopyDocument /></ElIcon>
              </button>
              <ElTag
                v-for="role in data.roleNames || []"
                :key="role"
                size="small"
                type="info"
                class="!m-0"
              >
                {{ role }}
              </ElTag>
            </div>
          </div>
        </div>
      </div>

      <!-- 分组信息卡片（2×2 响应网格） -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <!-- 卡片 1：账号与联系方式 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            <ElIcon><Message /></ElIcon>
            <span>{{ $t("pages.user.sectionAccountContact") }}</span>
          </div>
          <div class="divide-y divide-slate-200/70 dark:divide-[#1e293b]">
            <div class="flex items-start justify-between gap-4 py-2 text-sm">
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.nickname") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <span v-if="data.nickname">{{ data.nickname }}</span>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
            <div
              v-if="!isFieldHidden('email')"
              class="flex items-start justify-between gap-4 py-2 text-sm"
            >
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.email") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <button
                  v-if="data.email"
                  type="button"
                  class="inline-flex cursor-pointer items-center gap-1 font-mono text-xs text-slate-800 transition-colors hover:text-primary dark:text-slate-200"
                  @click="copyText(data.email)"
                >
                  <span>{{ data.email }}</span>
                  <ElIcon class="text-[11px] text-slate-400"><CopyDocument /></ElIcon>
                </button>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
            <div
              v-if="!isFieldHidden('mobile')"
              class="flex items-start justify-between gap-4 py-2 text-sm"
            >
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.mobile") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <button
                  v-if="data.mobile"
                  type="button"
                  class="inline-flex cursor-pointer items-center gap-1 font-mono text-xs tabular-nums text-slate-800 transition-colors hover:text-primary dark:text-slate-200"
                  @click="copyText(data.mobile)"
                >
                  <ElIcon class="text-[12px] text-slate-400"><Phone /></ElIcon>
                  <span>{{ data.mobile }}</span>
                  <ElIcon class="text-[11px] text-slate-400"><CopyDocument /></ElIcon>
                </button>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
            <div
              v-if="!isFieldHidden('region')"
              class="flex items-start justify-between gap-4 py-2 text-sm"
            >
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.region") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <span v-if="data.region">{{ data.region }}</span>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
            <div
              v-if="!isFieldHidden('address')"
              class="flex items-start justify-between gap-4 py-2 text-sm"
            >
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.address") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <span v-if="data.address">{{ data.address }}</span>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
          </div>
        </div>

        <!-- 卡片 2：组织与权限 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            <ElIcon><OfficeBuilding /></ElIcon>
            <span>{{ $t("pages.user.sectionOrgPermission") }}</span>
          </div>
          <div class="divide-y divide-slate-200/70 dark:divide-[#1e293b]">
            <div class="flex items-start justify-between gap-4 py-2 text-sm">
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.tenantName") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <span v-if="data.tenantName">{{ data.tenantName }}</span>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
            <div class="flex items-start justify-between gap-4 py-2 text-sm">
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.orgUnitName") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <div
                  v-if="(data.orgUnitNames ?? []).length > 0"
                  class="flex flex-wrap justify-end gap-1"
                >
                  <ElTag
                    v-for="org in data.orgUnitNames ?? []"
                    :key="org"
                    size="small"
                    type="info"
                    class="!m-0"
                  >
                    {{ org }}
                  </ElTag>
                </div>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
            <div class="flex items-start justify-between gap-4 py-2 text-sm">
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.positionName") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <div
                  v-if="(data.positionNames ?? []).length > 0"
                  class="flex flex-wrap justify-end gap-1"
                >
                  <ElTag
                    v-for="pos in data.positionNames ?? []"
                    :key="pos"
                    size="small"
                    type="primary"
                    class="!m-0"
                  >
                    {{ pos }}
                  </ElTag>
                </div>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
            <div class="flex items-start justify-between gap-4 py-2 text-sm">
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.roleNames") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <div
                  v-if="(data.roleNames ?? []).length > 0"
                  class="flex flex-wrap justify-end gap-1"
                >
                  <ElTag
                    v-for="role in data.roleNames ?? []"
                    :key="role"
                    size="small"
                    type="info"
                    class="!m-0"
                  >
                    {{ role }}
                  </ElTag>
                </div>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
          </div>
        </div>

        <!-- 卡片 3：登录与时间 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            <ElIcon><Clock /></ElIcon>
            <span>{{ $t("pages.user.sectionLoginTime") }}</span>
          </div>
          <div class="divide-y divide-slate-200/70 dark:divide-[#1e293b]">
            <div class="flex items-start justify-between gap-4 py-2 text-sm">
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("common.table.createdAt") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <span class="font-mono text-xs tabular-nums">
                  {{ formatDateTime(data.createdAt ?? "") || "-" }}
                </span>
              </div>
            </div>
            <div
              v-if="!isFieldHidden('lastLoginAt')"
              class="flex items-start justify-between gap-4 py-2 text-sm"
            >
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.lastLoginAt") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <span class="font-mono text-xs tabular-nums">
                  {{ formatDateTime(data.lastLoginAt ?? "") || "-" }}
                </span>
              </div>
            </div>
            <div
              v-if="!isFieldHidden('lastLoginIp')"
              class="flex items-start justify-between gap-4 py-2 text-sm"
            >
              <span class="shrink-0 text-slate-500 dark:text-slate-400">
                {{ $t("pages.user.detail.desc.lastLoginIp") }}
              </span>
              <div class="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
                <button
                  v-if="data.lastLoginIp"
                  type="button"
                  class="inline-flex cursor-pointer items-center gap-1 font-mono text-xs tabular-nums text-slate-800 transition-colors hover:text-primary dark:text-slate-200"
                  @click="copyText(data.lastLoginIp)"
                >
                  <span>{{ data.lastLoginIp }}</span>
                  <ElIcon class="text-[11px] text-slate-400"><CopyDocument /></ElIcon>
                </button>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
          </div>
        </div>

        <!-- 卡片 4：备注说明 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            <ElIcon><Document /></ElIcon>
            <span>{{ $t("pages.user.sectionRemark") }}</span>
          </div>
          <div class="py-2 text-sm leading-relaxed text-slate-700 dark:text-slate-300">
            <span v-if="data.remark">{{ data.remark }}</span>
            <span v-else class="text-slate-400">{{ $t("pages.user.noRemark") }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { ElAvatar, ElIcon, ElMessage, ElTag } from "element-plus";
import {
  Clock,
  CopyDocument,
  Document,
  Message,
  OfficeBuilding,
  Phone,
} from "@element-plus/icons-vue";
import { formatDateTime } from "@/utils";
import UserAvatar from "@/components/UserAvatar/index.vue";
import {
  $t,
  isFieldHidden as isFieldHiddenBase,
  useAccessStore,
} from "@go-wind/admin-element";

import { type identityservicev1_User as User } from "@/api/generated/admin/service/v1";
import {
  fetchUser,
  genderToName,
  genderToType,
  userStatusToName,
  userStatusToType,
} from "@/api/composables";

const props = defineProps({
  userId: { type: String, default: undefined },
});

const data = ref<User>();
const pageLoading = ref(true);

// 字段权限：User 资源上被隐藏的字段整项不渲染
const accessStore = useAccessStore();
function isFieldHidden(field: string): boolean {
  return isFieldHiddenBase(accessStore.hiddenFields, "User", field);
}

// 默认头像由 <UserAvatar> 统一处理

async function copyText(text?: string) {
  if (!text) return;
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("pages.user.copied"));
  } catch (error) {
    console.error("复制失败", error);
    ElMessage.error($t("pages.user.copyFailed"));
  }
}

/**
 * 重新加载用户信息
 */
async function reload() {
  if (props.userId) {
    pageLoading.value = true;
    try {
      data.value = await fetchUser({ id: props.userId });
    } finally {
      pageLoading.value = false;
    }
  }
}

reload();

defineExpose({ reload });
</script>
