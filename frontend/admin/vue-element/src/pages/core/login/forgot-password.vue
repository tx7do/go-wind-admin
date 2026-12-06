<template>
  <!-- 忘记密码页：复用登录壳（品牌区 + 表单卡），卡片内换渲染 ForgotPassword 面板。
       与 mfa-challenge 同构（对齐 react 的 /auth/forgot-password 独立页）。 -->
  <Login mode="forgot" />
</template>

<script setup lang="ts">
import Login from "./index.vue";
</script>
