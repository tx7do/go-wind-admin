<script setup lang="ts">
import { usePreferences } from '@vben/preferences';

defineOptions({
  name: 'AuthenticationFormView',
});

const { authPanelCenter, authPanelLeft, authPanelRight } = usePreferences();
</script>

<template>
  <div
    :class="{
      'border-l': authPanelRight && !authPanelCenter,
      'border-r': authPanelLeft && !authPanelCenter,
    }"
    class="flex-col-center bg-background-deep border-border relative px-6 py-10 lg:flex-initial lg:px-8"
  >
    <slot></slot>
    <!-- Router View with KeepAlive（移除 Transition mode="out-in"：与 KeepAlive 切换
         异步路由组件时在 Vue 3 下会导致切出后新组件不挂载、面板塌空需硬刷新） -->
    <RouterView v-slot="{ Component }">
      <KeepAlive :include="['Login']">
        <component
          :is="Component"
          class="enter-x mt-6 w-full sm:mx-auto md:max-w-md"
        />
      </KeepAlive>
    </RouterView>

    <!-- Footer Copyright -->

    <div
      class="text-muted-foreground absolute bottom-3 flex text-center text-xs"
    >
      <slot name="copyright"> </slot>
    </div>
  </div>
</template>
