<script lang="ts" setup>
import { Button } from 'ant-design-vue';
import { Fallback } from '@vben/common-ui';
import { $t } from '@vben/locales';

import {
  clearImpersonatedTenant,
  getImpersonatedTenant,
} from '#/utils/tenant-impersonate';

defineOptions({ name: 'Fallback404Demo' });

// 代租户态下若当前路由不在目标租户的菜单里（切换后整页重载会落到 404），
// 错误页必须留一个出口：否则顶部切换器随布局一起消失，用户无法回到全域视图。
const impersonated = getImpersonatedTenant();

function exitImpersonation() {
  clearImpersonatedTenant();
  // 回到应用根，让路由按平台全域的菜单重建
  window.location.assign(import.meta.env.BASE_URL);
}
</script>

<template>
  <Fallback status="404" />
  <Button
    v-if="impersonated"
    type="primary"
    danger
    class="fixed right-4 top-4 z-10"
    @click="exitImpersonation"
  >
    {{ $t('page.role.tenantSwitcherExitImpersonation') }}
  </Button>
</template>
