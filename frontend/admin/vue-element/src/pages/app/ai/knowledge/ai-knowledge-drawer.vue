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
          {{ t("pages.ai_knowledge.sectionBasic") }}
        </div>
        <ElFormItem :label="t('pages.ai_knowledge.name')" prop="name">
          <ElInput v-model="drawer.formData.name" :placeholder="t('pages.ai_knowledge.namePlaceholder')" clearable />
        </ElFormItem>

        <ElFormItem :label="t('pages.ai_knowledge.description')" prop="description">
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
          {{ t("pages.ai_knowledge.sectionModel") }}
        </div>
        <ElFormItem :label="t('pages.ai_knowledge.provider')" prop="providerId">
          <ElSelect
            v-model="drawer.formData.providerId"
            class="w-full"
            filterable
            clearable
            :placeholder="t('pages.ai_knowledge.requiredProvider')"
          >
            <ElOption
              v-for="p in providerOptions"
              :key="p.value"
              :label="p.label"
              :value="p.value"
            />
          </ElSelect>
          <div class="mt-1 w-full text-xs leading-normal text-slate-500 dark:text-slate-400">
            {{ t("pages.ai_knowledge.providerTooltip") }}
          </div>
        </ElFormItem>

        <ElFormItem :label="t('pages.ai_knowledge.embeddingModel')" prop="embeddingModel">
          <ElInput
            v-model="drawer.formData.embeddingModel"
            class="font-mono"
            placeholder="text-embedding-3-small / bge-m3"
            clearable
          />
        </ElFormItem>
      </div>
    </ElForm>

    <template #footer>
      <ElButton @click="drawer.guard.requestClose(drawer.close)">{{ $t("common.button.cancel") }}</ElButton>
      <ElButton
        type="primary"
        :loading="drawer.submitLoading.value"
        @click="drawer.handleSubmit(formRef, () => emit('success'))"
      >
        {{ $t("common.button.confirm") }}
      </ElButton>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import {
  ElButton,
  ElForm,
  ElFormItem,
  ElInput,
  ElOption,
  ElSelect,
  type FormInstance,
  type FormRules,
} from "element-plus";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerForm } from "@/components/Pro/composables/useDrawerForm";
import { useI18n } from "@go-wind/admin-element";
import { PaginationQuery } from "@go-wind/admin-core";
import { createAiKnowledgeBase, fetchListAiProviders, updateAiKnowledgeBase } from "@/api/composables";

const emit = defineEmits<{ success: [] }>();
const { t } = useI18n();
const formRef = ref<FormInstance>();

const providerOptions = ref<{ label: string; value: string }[]>([]);

const drawer = useDrawerForm({
  moduleKey: "pages.ai_knowledge.moduleName",
  width: "640px",
  defaults: {
    name: "",
    description: "",
    providerId: undefined,
    embeddingModel: "",
  },
  createFn: async (values: Record<string, any>) => {
    return createAiKnowledgeBase(values);
  },
  updateFn: (id: string, values: Record<string, any>) => {
    return updateAiKnowledgeBase(id, values);
  },
  asyncSetup: async () => {
    // provider 下拉（启用项）
    try {
      const res = await fetchListAiProviders(
        new PaginationQuery({ paging: { page: 1, pageSize: 100 }, formValues: { isEnabled: true } }),
      );
      providerOptions.value = (res.items || []).map((p: any) => ({
        label: `${p.name || ""} / ${p.modelName || ""}`,
        value: p.id,
      }));
    } catch (error) {
      console.error("fetch providers for knowledge drawer failed:", error);
    }
  },
});

const formRules: FormRules = {
  name: [{ required: true, message: t("pages.ai_knowledge.requiredName"), trigger: "blur" }],
  providerId: [{ required: true, message: t("pages.ai_knowledge.requiredProvider"), trigger: "change" }],
  embeddingModel: [{ required: true, message: t("pages.ai_knowledge.requiredEmbeddingModel"), trigger: "blur" }],
};

// 包装 open：编辑模式下显式回填表单声明字段（避免 useDrawerForm 默认不回填导致编辑态空白）
function open(data?: { create?: boolean; row?: any }) {
  drawer.open(data, (row: any) => {
    if (!row) return;
    // 仅回填 defaults 声明的字段，不拷贝 id/createdAt 等不可变字段
    drawer.formData.name = row.name ?? "";
    drawer.formData.description = row.description ?? "";
    drawer.formData.providerId = row.providerId ?? undefined;
    drawer.formData.embeddingModel = row.embeddingModel ?? "";
  });
}

// 暴露方法给父组件
defineExpose({ open });
</script>
