<template>
  <ProSplitter :left-size="45" :left-min-size="25" :left-max-size="75">
    <template #left>
      <PlanList @select="handlePlanSelect" />
    </template>
    <template #right>
      <PlanQuotaList :plan="currentPlan" />
    </template>
  </ProSplitter>
</template>

<script lang="ts" setup>
import { ref } from "vue";

import ProSplitter from "@/components/Pro/ProSplitter/index.vue";

import PlanList from "./plan-list.vue";
import PlanQuotaList from "./plan-quota-list.vue";

const currentPlan = ref<any | null>(null);

function handlePlanSelect(plan: any) {
  currentPlan.value = plan;
}
</script>
