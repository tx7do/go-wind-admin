<script lang="ts" setup>
import type { Component } from 'vue';

import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { useUserStore } from '@vben/stores';

import { Card, TabPane, Tabs } from 'ant-design-vue';

import AccountBindPage from './account-bind-page.vue';
import BaseSettingPage from './base-setting-page.vue';
import EditPasswordPage from './edit-password-page.vue';
import MySessionsPage from './my-sessions-page.vue';
import NotificationPreferencePage from './notification-preference-page.vue';
import SecureSettingPage from './secure-setting-page.vue';
import TenantUsagePanel from './tenant-usage-panel.vue';

const settingList: { component: Component; key: string; name: string }[] = [
  {
    key: '1',
    name: $t('page.user.profile.tab.basicSettings'),
    component: BaseSettingPage,
  },
  {
    key: '2',
    name: $t('page.user.profile.tab.editPassword'),
    component: EditPasswordPage,
  },
  {
    key: '3',
    name: $t('page.user.profile.tab.securitySettings'),
    component: SecureSettingPage,
  },
  {
    key: '4',
    name: $t('page.user.profile.tab.accountBind'),
    component: AccountBindPage,
  },
  {
    key: '5',
    name: $t('page.user.profile.tab.activeSessions'),
    component: MySessionsPage,
  },
  {
    key: '6',
    name: $t('page.user.profile.tab.notification'),
    component: NotificationPreferencePage,
  },
];

const activeKey = ref('1');

// 套餐用量：仅租户用户可见（平台账号 tenantId 为 "0"/空 无套餐语义；ID 为字符串，不能只用 !! 判断）
const userStore = useUserStore();
const visibleSettingList = computed(() =>
  Number(userStore.userInfo?.tenantId) > 0
    ? [
        ...settingList,
        {
          key: '7',
          name: $t('page.user.profile.tab.tenantUsage'),
          component: TenantUsagePanel,
        },
      ]
    : settingList,
);

// 子页（安全设置/账号绑定）通过 switch-tab 事件跳转到对应设置页
const handleSwitchTab = (key: string) => {
  // 切换前释放旧面板内按钮焦点，避免隐藏面板 aria-hidden 触发 WAI-ARIA 警告
  if (document.activeElement instanceof HTMLElement) {
    document.activeElement.blur();
  }
  activeKey.value = key;
};
</script>

<template>
  <Page>
    <Card class="profile-card">
      <Tabs
        v-model:active-key="activeKey"
        tab-position="left"
        :tab-bar-style="{ width: '200px', flexShrink: 0 }"
        class="profile-tabs"
      >
        <TabPane v-for="item in visibleSettingList" :key="item.key" :tab="item.name">
          <div class="pane-title">{{ item.name }}</div>
          <component :is="item.component" @switch-tab="handleSwitchTab" />
        </TabPane>
      </Tabs>
    </Card>
  </Page>
</template>

<style lang="less" scoped>
.profile-card {
  min-height: calc(100vh - 140px);
}

.profile-tabs :deep(.ant-tabs-nav) {
  min-height: 360px;
}

.pane-title {
  margin-bottom: 24px;
  font-size: 18px;
  font-weight: 600;
}
</style>
