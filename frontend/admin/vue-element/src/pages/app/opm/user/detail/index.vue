<template>
  <div class="user-detail-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <ElButton link @click="goBack">
          <template #icon>
            <ArrowLeft />
          </template>
        </ElButton>
        <span class="page-title">{{ $t("pages.user.detailTitle") }}</span>
      </div>
      <div class="header-right">
        <ElButton
          :type="isDisabled ? 'primary' : 'danger'"
          :loading="statusUpdating"
          @click="handleToggleAccountStatus"
        >
          {{ isDisabled ? $t("pages.user.enableAccount") : $t("pages.user.button.banAccount") }}
        </ElButton>
        <ElButton type="primary" @click="handleEditPassword">
          {{ $t("pages.user.button.editPassword") }}
        </ElButton>
      </div>
    </div>

    <!-- 标签页 -->
    <div class="page-content">
      <div class="detail-tabs-wrap">
        <ElTabs v-model="activeTab" class="detail-tabs">
          <ElTabPane :name="TabEnum.BASIC_INFO">
            <template #label>
              <span class="inline-flex items-center gap-1.5">
                <ElIcon><User /></ElIcon>
                <span>{{ $t("pages.user.detail.tab.basicInfo") }}</span>
              </span>
            </template>
          </ElTabPane>
          <ElTabPane :name="TabEnum.LOGIN_LOG">
            <template #label>
              <span class="inline-flex items-center gap-1.5">
                <ElIcon><Key /></ElIcon>
                <span>{{ $t("pages.user.tabLoginLogs") }}</span>
              </span>
            </template>
          </ElTabPane>
          <ElTabPane :name="TabEnum.API_AUDIT_LOG">
            <template #label>
              <span class="inline-flex items-center gap-1.5">
                <ElIcon><Document /></ElIcon>
                <span>{{ $t("pages.user.detail.tab.apiAuditLog") }}</span>
              </span>
            </template>
          </ElTabPane>
          <ElTabPane :name="TabEnum.INTERNAL_MESSAGE">
            <template #label>
              <span class="inline-flex items-center gap-1.5">
                <ElIcon><Message /></ElIcon>
                <span>{{ $t("pages.user.detail.tab.internalMessage") }}</span>
              </span>
            </template>
          </ElTabPane>
        </ElTabs>
      </div>

      <div class="page-body">
        <!-- 标签页内容 -->
        <ElCard v-if="activeTab === TabEnum.BASIC_INFO" class="tab-content">
          <BasicInfoPage ref="basicInfoRef" :user-id="userId" />
        </ElCard>
        <LoginLogPage
          v-else-if="activeTab === TabEnum.LOGIN_LOG"
          :key="`login-${userId}`"
          class="min-h-0 flex-1"
          :user-id="userId"
        />
        <ApiLogPage
          v-else-if="activeTab === TabEnum.API_AUDIT_LOG"
          :key="`api-${userId}`"
          class="min-h-0 flex-1"
          :user-id="userId"
        />
        <InternalMessagePage
          v-else-if="activeTab === TabEnum.INTERNAL_MESSAGE"
          :key="`msg-${userId}`"
          class="min-h-0 flex-1"
          :user-id="userId"
        />
      </div>
    </div>

    <!-- 编辑密码弹窗 -->
    <EditPasswordModal ref="editPasswordModalRef" @success="handlePasswordSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ElButton,
  ElCard,
  ElIcon,
  ElMessage,
  ElMessageBox,
  ElTabPane,
  ElTabs,
} from "element-plus";
import { ArrowLeft, Document, Key, Message, User } from "@element-plus/icons-vue";
import { $t } from "@go-wind/admin-element";

import { fetchUser, useUpdateUser } from "@/api/composables";
import type { identityservicev1_User } from "@/api/generated/admin/service/v1";
import { queryClient } from "@/plugins/vue-query";
import { TabEnum } from "@/pages/app/opm/user/detail/types";

import ApiLogPage from "./api-log-page.vue";
import BasicInfoPage from "./basic-info-page.vue";
import EditPasswordModal from "./components/edit-password-modal.vue";
import InternalMessagePage from "./internal-message-page.vue";
import LoginLogPage from "./login-log-page.vue";

const activeTab = ref<TabEnum>(TabEnum.BASIC_INFO);
const route = useRoute();
const router = useRouter();

// 路由参数本来就是字符串，ID 升级 uint64 后直接透传，不再 Number() 互转
const userId = computed(() => {
  const id = route.params.id;
  if (Array.isArray(id)) return id[0];
  return id || undefined;
});

const userData = ref<identityservicev1_User>();
const isDisabled = computed(() => userData.value?.status === "DISABLED");

async function loadUserStatus() {
  if (!userId.value) return;
  try {
    userData.value = await fetchUser({ id: userId.value });
  } catch (error) {
    console.error("加载用户信息失败", error);
  }
}

watch(userId, () => {
  loadUserStatus();
}, { immediate: true });

const { mutateAsync: updateUser, isPending: statusUpdating } = useUpdateUser();

const basicInfoRef = ref<InstanceType<typeof BasicInfoPage>>();
const editPasswordModalRef = ref();

/**
 * 返回上一级页面
 */
function goBack() {
  router.push("/opm/users");
}

/**
 * 启用 / 禁用账户
 */
async function handleToggleAccountStatus() {
  const disabling = !isDisabled.value;
  try {
    await ElMessageBox.confirm(
      disabling
        ? $t("common.text.do_you_want_disable", {
            moduleName: $t("pages.user.moduleName"),
          })
        : $t("pages.user.enableConfirmDesc"),
      disabling ? $t("common.dialog.confirm") : $t("pages.user.enableConfirmTitle"),
      {
        confirmButtonText: $t("common.button.ok"),
        cancelButtonText: $t("common.button.cancel"),
        type: disabling ? "warning" : "info",
      }
    );

    if (userId.value === undefined) return;
    await updateUser({
      id: userId.value,
      values: { status: disabling ? "DISABLED" : "NORMAL" },
    });
    ElMessage.success(
      disabling
        ? $t("common.notification.update_status_success")
        : $t("common.notification.update_success")
    );
    await queryClient.invalidateQueries({ queryKey: ["getUser"] });
    await loadUserStatus();
    await basicInfoRef.value?.reload();
  } catch (error) {
    // 用户取消是 ElMessageBox 的正常拒绝路径；其余错误留痕
    if (error !== "cancel" && error !== "close") {
      console.error(disabling ? "禁用用户失败" : "启用用户失败", error);
    }
  }
}

/**
 * 编辑密码
 */
function handleEditPassword() {
  editPasswordModalRef.value?.open({ userId: userId.value });
}

/**
 * 密码修改成功
 */
function handlePasswordSuccess() {
  ElMessage.success($t("common.notification.update_success"));
}
</script>

<style lang="scss" scoped>
.user-detail-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  background-color: var(--el-bg-color);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid var(--el-border-color);

  .header-left {
    display: flex;
    align-items: center;
    gap: 10px;

    .page-title {
      font-size: 16px;
      font-weight: 500;
    }
  }

  .header-right {
    display: flex;
    gap: 8px;
  }
}

.page-content {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;

  .detail-tabs-wrap {
    flex-shrink: 0;
    padding: 0 20px;
    background-color: var(--el-bg-color);
    border-bottom: 1px solid var(--el-border-color);
  }

  .detail-tabs {
    flex-shrink: 0;

    :deep(.el-tabs__header) {
      margin-bottom: 0;
    }

    :deep(.el-tabs__nav-wrap::after) {
      display: none;
    }
  }

  .page-body {
    flex: 1;
    min-height: 0;
    padding: 16px 20px;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    background-color: var(--el-bg-color-page);
  }

  .tab-content {
    flex: 1;
    min-height: 0;
    overflow: hidden;

    :deep(.el-card__body) {
      height: 100%;
      overflow: hidden;
    }
  }
}
</style>
