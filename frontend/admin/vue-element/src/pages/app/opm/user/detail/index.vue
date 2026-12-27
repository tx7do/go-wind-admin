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
        <span class="page-title">{{ $t("pages.user.detail.title", { userId }) }}</span>
      </div>
      <div class="header-right">
        <ElButton type="danger" @click="handleBanAccount">
          {{ $t("pages.user.button.banAccount") }}
        </ElButton>
        <ElButton type="primary" @click="handleEditPassword">
          {{ $t("pages.user.button.editPassword") }}
        </ElButton>
      </div>
    </div>

    <!-- 标签页 -->
    <div class="page-content">
      <ElTabs v-model="activeTab" class="detail-tabs">
        <ElTabPane :label="$t('pages.user.detail.tab.basicInfo')" :name="TabEnum.BASIC_INFO" />
        <ElTabPane :label="$t('pages.user.detail.tab.apiAuditLog')" :name="TabEnum.API_AUDIT_LOG" />
        <ElTabPane
          :label="$t('pages.user.detail.tab.internalMessage')"
          :name="TabEnum.INTERNAL_MESSAGE"
        />
      </ElTabs>

      <!-- 标签页内容 -->
      <ElCard v-show="activeTab === TabEnum.BASIC_INFO" class="tab-content">
        <BasicInfoPage :user-id="userId" />
      </ElCard>
      <ElCard v-show="activeTab === TabEnum.API_AUDIT_LOG" class="tab-content">
        <ApiLogPage :user-id="userId" />
      </ElCard>
      <ElCard v-show="activeTab === TabEnum.INTERNAL_MESSAGE" class="tab-content">
        <InternalMessagePage :user-id="userId" />
      </ElCard>
    </div>

    <!-- 编辑密码弹窗 -->
    <EditPasswordModal ref="editPasswordModalRef" @success="handlePasswordSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ElMessage, ElMessageBox, ElButton, ElTabs, ElTabPane, ElCard } from "element-plus";
import { ArrowLeft } from "@element-plus/icons-vue";
import { $t } from "@go-wind/admin-element";

import { useUpdateUser } from "@/api/composables";
import { TabEnum } from "@/pages/app/opm/user/detail/types";

import ApiLogPage from "./api-log-page.vue";
import BasicInfoPage from "./basic-info-page.vue";
import EditPasswordModal from "./components/edit-password-modal.vue";
import InternalMessagePage from "./internal-message-page.vue";

const activeTab = ref<TabEnum>(TabEnum.BASIC_INFO);
const route = useRoute();
const router = useRouter();

// 路由参数本来就是字符串，ID 升级 uint64 后直接透传，不再 Number() 互转
const userId = computed(() => {
  const id = route.params.id;
  if (Array.isArray(id)) return id[0];
  return id || undefined;
});

const { mutateAsync: updateUser } = useUpdateUser();

const editPasswordModalRef = ref();

/**
 * 返回上一级页面
 */
function goBack() {
  router.push("/opm/users");
}

/**
 * 禁用账户
 */
async function handleBanAccount() {
  try {
    await ElMessageBox.confirm(
      $t("common.text.do_you_want_disable", {
        moduleName: $t("pages.user.moduleName"),
      }),
      $t("common.dialog.confirm"),
      {
        confirmButtonText: $t("common.button.ok"),
        cancelButtonText: $t("common.button.cancel"),
        type: "warning",
      }
    );

    if (userId.value === undefined) return;
    await updateUser({ id: userId.value, values: { status: "DISABLED" } });
    ElMessage.success($t("common.notification.update_status_success"));
  } catch (error) {
    // 用户取消是 ElMessageBox 的正常拒绝路径；其余错误留痕
    if (error !== "cancel" && error !== "close") {
      console.error("禁用用户失败", error);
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
  padding: 16px 20px;
  display: flex;
  flex-direction: column;
  overflow: hidden;

  .detail-tabs {
    flex-shrink: 0;
    margin-bottom: 16px;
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
