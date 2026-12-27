<template>
  <ProModal
    v-model:visible="drawer.visible.value"
    :close-guard="drawer.closeGuard"
    :title="drawer.title.value"
    :loading="drawer.pageLoading.value"
    :config="{
      component: 'drawer',
      drawer: { size: drawer.drawerWidth },
    }"
  >
    <ElForm
      ref="formRef"
      :model="drawer.formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <div class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {{ t("pages.ai_agent.sectionBasic") }}
        </div>
        <ElFormItem :label="t('pages.ai_agent.name')" prop="name">
          <ElInput v-model="drawer.formData.name" clearable />
        </ElFormItem>

        <ElFormItem :label="t('pages.ai_agent.description')" prop="description">
          <ElInput
            v-model="drawer.formData.description"
            type="textarea"
            :autosize="{ minRows: 2, maxRows: 5 }"
            resize="none"
          />
        </ElFormItem>
      </div>

      <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {{ t("pages.ai_agent.sectionStatus") }}
        </div>
        <ElFormItem :label="t('pages.ai_agent.enabled')" prop="enabled">
          <ElSwitch v-model="drawer.formData.enabled" />
        </ElFormItem>
      </div>
    </ElForm>

    <template #footer>
      <div class="flex justify-end gap-2.5">
        <ElButton @click="drawer.guard.requestClose(drawer.close)">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton
          type="primary"
          :loading="drawer.submitLoading.value"
          @click="drawer.handleSubmit(formRef, () => emit('success'))"
        >
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import {
  ElButton,
  ElForm,
  ElFormItem,
  ElInput,
  ElSwitch,
} from "element-plus";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerForm } from "@/components/Pro/composables/useDrawerForm";
import { useI18n } from "@go-wind/admin-element";
import {
  createAiAgentApp,
  updateAiAgentApp,
} from "@/api/composables";

const emit = defineEmits<{
  success: [];
}>();

const { t } = useI18n();

const formRef = ref();
const isCreate = ref(true);

const drawer = useDrawerForm({
  moduleKey: "pages.ai_agent.moduleName",
  width: "640px",
  defaults: {
    name: "",
    description: "",
    enabled: true,
  },
  createFn: async (values: Record<string, any>) => {
    return createAiAgentApp(values);
  },
  updateFn: (id: string, values: Record<string, any>) => {
    return updateAiAgentApp(id, values, "name,description,enabled");
  },
});

const formRules = computed(() => ({
  name: [
    { required: true, message: t("pages.ai_agent.requiredName"), trigger: "blur" },
  ],
}));

// 包装 open：追踪创建/编辑模式，编辑时显式回填行数据
function open(options: { create: boolean; row?: any }) {
  isCreate.value = options.create;
  drawer.open(options, (row: any) => {
    Object.assign(drawer.formData, {
      name: row.name || "",
      description: row.description || "",
      enabled: !!row.enabled,
    });
  });
}

defineExpose({ open });
</script>
