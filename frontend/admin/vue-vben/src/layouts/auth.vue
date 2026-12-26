<script lang="ts" setup>
// 对齐 react/ele：登录等认证页左上角不放品牌信息（logo/appName 不传，
// AuthPageLayout 内 v-if="logo || appName" 的品牌块即不渲染），仅保留右上角工具栏。
import { computed } from 'vue';

import { AuthPageLayout } from '@vben/layouts';

import { $t } from '#/locales';

const brandFeatures = computed(() => [
  { icon: 'lucide:network', label: $t('page.auth.brandFeatureTenant') },
  { icon: 'lucide:shield-check', label: $t('page.auth.brandFeatureRbac') },
  { icon: 'lucide:bot', label: $t('page.auth.brandFeatureAi') },
  { icon: 'lucide:file-search', label: $t('page.auth.brandFeatureAudit') },
]);
</script>

<template>
  <AuthPageLayout
    :features="brandFeatures"
    :page-description="$t('authentication.pageDesc')"
    :page-title="$t('authentication.pageTitle')"
  >
    <!-- 自定义工具栏 -->
    <!-- <template #toolbar></template> -->
  </AuthPageLayout>
</template>
