<script lang="ts" setup>
import { reactive } from 'vue';

import SplitPane from '#/components/SplitPane.vue';

import PermissionGroupList from '#/views/app/permission/permission/permission-group-list.vue';
import PermissionList from '#/views/app/permission/permission/permission-list.vue';

const props = reactive({
  leftCollapsedWidth: 0,
  leftCollapsible: false,
  leftMaxWidth: 50,
  leftMinWidth: 40,
  leftWidth: 40,
  rightWidth: 60,
  resizable: true,
  splitHandle: true,
  splitLine: true,
});
</script>

<template>
  <SplitPane auto-content-height v-bind="props">
    <template #left>
      <PermissionGroupList />
    </template>
    <!-- 分割线右侧同距（对齐 /opm/users 的 ml-3 模式，2026-12-05） -->
    <div class="ml-3 h-full">
      <PermissionList />
    </div>
  </SplitPane>
</template>
