<template>
  <!-- MFA 挑战页：复用登录壳（品牌区 + 表单卡），卡片内换渲染 MfaChallenge 面板。
       此前该路由直接挂 MfaChallenge 裸面板（后又误挂主后台 Layout），未认证用户
       会看到侧栏/顶栏或空白页；vben 同位置即复用 AuthenticationLogin（2026-12-04 对齐）。 -->
  <Login mode="mfa" />
</template>

<script setup lang="ts">
import Login from "./index.vue";
</script>
