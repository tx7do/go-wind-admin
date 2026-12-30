<script lang="ts" setup>
import { computed, ref, watch } from 'vue';
import { useRoute } from 'vue-router';

import { Page, useVbenModal } from '@vben/common-ui';
import { LucideArrowLeft } from '@vben/icons';
import {
  LogIn,
  Mail,
  ShieldCheck,
  User as UserIcon,
} from 'lucide-vue-next';
import { $t } from '@vben/locales';

import {
  Button,
  Card,
  notification,
  Popconfirm,
  TabPane,
  Tabs,
} from 'ant-design-vue';

import {
  type identityservicev1_User as User,
  fetchUser,
  useUpdateUser,
} from '#/api';
import { router } from '#/router';
import { TabEnum } from '#/views/app/opm/user/detail/types';

import ApiLogPage from './api-log-page.vue';
import BasicInfoPage from './basic-info-page.vue';
import EditPasswordModal from './components/edit-password-modal.vue';
import InternalMessagePage from './internal-message-page.vue';
import LoginLogPage from './login-log-page.vue';

const activeTab = ref<TabEnum>(TabEnum.BASIC_INFO);
const route = useRoute();

// 路由参数本就是字符串（uint64 ID → proto3 JSON 为字符串），直接透传
const userId = computed(() => {
  const id = route.params.id ?? '';
  return Array.isArray(id) ? id[0]! : id;
});

const userData = ref<User>();
const statusLoading = ref(false);
const refreshKey = ref(0);

const isDisabled = computed(() => userData.value?.status === 'DISABLED');

async function loadUser() {
  if (!userId.value) {
    userData.value = undefined;
    return;
  }
  try {
    userData.value = await fetchUser({ id: userId.value });
  } catch (error) {
    console.error('Failed to fetch user detail:', error);
  }
}

watch(userId, () => {
  loadUser();
}, { immediate: true });

const { mutateAsync: updateUser } = useUpdateUser();

const [Modal, modalApi] = useVbenModal({
  connectedComponent: EditPasswordModal,
});

function openModal(create: boolean, id?: any) {
  modalApi.setData({
    create,
    userId: id,
  });
  modalApi.open();
}

function goBack() {
  router.push('/opm/users');
}

async function handleToggleAccountStatus() {
  if (!userId.value) return;
  const targetStatus = isDisabled.value ? 'NORMAL' : 'DISABLED';
  statusLoading.value = true;
  try {
    await updateUser({ id: userId.value, values: { status: targetStatus } });
    notification.success({
      message: $t('ui.notification.update_status_success'),
    });
    await loadUser();
    refreshKey.value += 1;
  } catch (error) {
    console.error('Failed to toggle user account status:', error);
    notification.error({
      message: $t('ui.notification.update_status_failed'),
    });
  } finally {
    statusLoading.value = false;
  }
}

function handleEditPassword() {
  openModal(true, userId.value);
}
</script>

<template>
  <Page
    auto-content-height
    header-class="!pb-0"
    content-class="flex flex-col gap-4"
  >
    <template #title>
      <div class="flex items-center justify-between gap-4 pb-3">
        <div class="flex items-center gap-2.5">
          <Button type="text" @click="goBack">
            <template #icon>
              <LucideArrowLeft class="size-4" />
            </template>
          </Button>
          <span class="text-base font-semibold">{{ $t('page.user.detailTitle') }}</span>
        </div>
        <div class="flex items-center gap-2">
          <Popconfirm
            :cancel-text="$t('ui.button.cancel')"
            :ok-text="$t('ui.button.ok')"
            :title="
              isDisabled
                ? $t('page.user.enableConfirmTitle')
                : $t('ui.text.do_you_want_disable', {
                    moduleName: $t('page.user.moduleName'),
                  })
            "
            @confirm="handleToggleAccountStatus"
          >
            <Button :danger="!isDisabled" :loading="statusLoading">
              {{ isDisabled ? $t('page.user.enableAccount') : $t('page.user.disableAccount') }}
            </Button>
          </Popconfirm>
          <Button type="primary" @click="handleEditPassword">
            {{ $t('page.user.button.editPassword') }}
          </Button>
        </div>
      </div>
    </template>
    <template #description>
      <Tabs
        v-model:active-key="activeTab"
        class="[&_.ant-tabs-nav::before]:!border-b-0 [&_.ant-tabs-nav]:!mb-0"
        :tab-bar-style="{ marginBottom: 0 }"
      >
        <TabPane :key="TabEnum.BASIC_INFO">
          <template #tab>
            <span class="inline-flex items-center gap-1.5">
              <UserIcon class="size-4" />
              {{ $t('page.user.detail.tab.basicInfo') }}
            </span>
          </template>
        </TabPane>
        <TabPane :key="TabEnum.LOGIN_LOG">
          <template #tab>
            <span class="inline-flex items-center gap-1.5">
              <LogIn class="size-4" />
              {{ $t('page.user.tabLoginLogs') }}
            </span>
          </template>
        </TabPane>
        <TabPane :key="TabEnum.API_AUDIT_LOG">
          <template #tab>
            <span class="inline-flex items-center gap-1.5">
              <ShieldCheck class="size-4" />
              {{ $t('page.user.detail.tab.apiAuditLog') }}
            </span>
          </template>
        </TabPane>
        <TabPane :key="TabEnum.INTERNAL_MESSAGE">
          <template #tab>
            <span class="inline-flex items-center gap-1.5">
              <Mail class="size-4" />
              {{ $t('page.user.detail.tab.internalMessage') }}
            </span>
          </template>
        </TabPane>
      </Tabs>
    </template>

    <Card v-if="activeTab === TabEnum.BASIC_INFO" class="shrink-0">
      <BasicInfoPage :key="`${userId}-${refreshKey}`" :user-id="userId" />
    </Card>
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

    <Modal />
  </Page>
</template>
