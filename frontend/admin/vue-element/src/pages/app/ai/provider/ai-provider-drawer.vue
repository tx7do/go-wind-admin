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
      <!-- 基础信息 -->
      <div class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {{ t("pages.ai_provider.sectionBasic") }}
        </div>
        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="t('pages.ai_provider.name')" prop="name">
            <ElInput v-model="drawer.formData.name" :placeholder="t('pages.ai_provider.namePlaceholder')" clearable />
          </ElFormItem>

          <ElFormItem :label="t('pages.ai_provider.modelType')" prop="modelType">
            <div
              class="grid w-full grid-cols-2 rounded-lg border border-slate-200 bg-slate-100 p-0.5 dark:border-[#263349] dark:bg-[#131c2e]"
            >
              <button
                type="button"
                class="cursor-pointer rounded-md py-1.5 text-center text-xs font-medium transition-colors"
                :class="
                  drawer.formData.modelType === 'CLOUD'
                    ? 'bg-white text-slate-900 shadow-sm dark:bg-[#24344d] dark:text-slate-50'
                    : 'text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200'
                "
                @click="drawer.formData.modelType = 'CLOUD'"
              >
                {{ t("pages.ai_provider.modelTypeCloud") }}
              </button>
              <button
                type="button"
                class="cursor-pointer rounded-md py-1.5 text-center text-xs font-medium transition-colors"
                :class="
                  drawer.formData.modelType === 'LOCAL'
                    ? 'bg-white text-slate-900 shadow-sm dark:bg-[#24344d] dark:text-slate-50'
                    : 'text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200'
                "
                @click="drawer.formData.modelType = 'LOCAL'"
              >
                {{ t("pages.ai_provider.modelTypeLocal") }}
              </button>
            </div>
          </ElFormItem>
        </div>

        <!-- 云端 / 本地各自的连接配置，与 react 基准同构 -->
        <div v-if="drawer.formData.modelType === 'LOCAL'" class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="t('pages.ai_provider.modelName')" prop="modelName">
            <ElInput
              v-model="drawer.formData.modelName"
              class="[&_input]:font-mono"
              :placeholder="t('pages.ai_provider.modelNamePlaceholder')"
              clearable
            />
          </ElFormItem>
          <div class="grid grid-cols-3 gap-x-3">
            <ElFormItem :label="t('pages.ai_provider.localHost')" prop="localHost" class="col-span-2">
              <ElInput
                v-model="drawer.formData.localHost"
                class="[&_input]:font-mono"
                :placeholder="t('pages.ai_provider.localHostPlaceholder')"
                clearable
              />
            </ElFormItem>
            <ElFormItem :label="t('pages.ai_provider.localPort')" prop="localPort">
              <ElInputNumber
                v-model="drawer.formData.localPort"
                :min="1"
                :max="65535"
                :controls="false"
                class="!w-full [&_input]:font-mono"
              />
            </ElFormItem>
          </div>
        </div>
        <div v-else class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="t('pages.ai_provider.modelName')" prop="modelName">
            <ElInput
              v-model="drawer.formData.modelName"
              class="[&_input]:font-mono"
              :placeholder="t('pages.ai_provider.modelNamePlaceholder')"
              clearable
            />
          </ElFormItem>
          <ElFormItem :label="t('pages.ai_provider.baseUrl')" prop="baseUrl">
            <ElInput
              v-model="drawer.formData.baseUrl"
              class="[&_input]:font-mono"
              :placeholder="t('pages.ai_provider.baseUrlPlaceholder')"
              clearable
            />
          </ElFormItem>
        </div>
      </div>

      <!-- 认证与高级配置 -->
      <div class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {{ t("pages.ai_provider.sectionAuth") }}
        </div>
        <div v-if="drawer.formData.modelType === 'CLOUD'" class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="t('pages.ai_provider.organization')" prop="organization">
            <ElInput v-model="drawer.formData.organization" class="[&_input]:font-mono" clearable />
          </ElFormItem>
          <ElFormItem :label="t('pages.ai_provider.timeoutSeconds')" prop="timeoutSeconds">
            <ElInputNumber
              v-model="drawer.formData.timeoutSeconds"
              :min="1"
              :max="600"
              :controls="false"
              class="!w-full [&_input]:font-mono"
            />
          </ElFormItem>
          <!-- 密钥请求级字段：明文只在本次请求内存在，后端加密落库、读取视图只有脱敏 hint -->
          <ElFormItem :label="t('pages.ai_provider.apiKey')" prop="apiKey" class="sm:col-span-2">
            <ElInput
              v-model="drawer.formData.apiKey"
              :type="apiKeyVisible ? 'text' : 'password'"
              :placeholder="isCreate ? t('pages.ai_provider.apiKeyPlaceholder') : t('pages.ai_provider.apiKeyKeepExisting')"
            >
              <template #suffix>
                <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
                <PasswordToggle v-model="apiKeyVisible" />
              </template>
            </ElInput>
            <span
              v-if="!isCreate && currentHint"
              class="mt-1 inline-block rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-400"
            >
              {{ currentHint }}
            </span>
          </ElFormItem>
        </div>
        <ElFormItem v-else :label="t('pages.ai_provider.timeoutSeconds')" prop="timeoutSeconds">
          <ElInputNumber
            v-model="drawer.formData.timeoutSeconds"
            :min="1"
            :max="600"
            :controls="false"
            class="!w-full [&_input]:font-mono"
          />
        </ElFormItem>

        <ElFormItem :label="t('pages.ai_provider.systemPrompt')" prop="systemPrompt">
          <ElInput
            v-model="drawer.formData.systemPrompt"
            type="textarea"
            :autosize="{ minRows: 3, maxRows: 6 }"
            resize="none"
            :placeholder="t('pages.ai_provider.systemPromptPlaceholder')"
          />
        </ElFormItem>
      </div>

      <!-- 状态与备注 -->
      <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {{ t("pages.ai_provider.sectionStatus") }}
        </div>
        <div class="grid grid-cols-2 gap-x-4">
          <ElFormItem :label="t('pages.ai_provider.isDefault')" prop="isDefault">
            <ElSwitch v-model="drawer.formData.isDefault" />
            <div class="mt-1 w-full text-xs leading-normal text-slate-500 dark:text-slate-400">
              {{ t("pages.ai_provider.isDefaultTooltip") }}
            </div>
          </ElFormItem>

          <ElFormItem :label="t('pages.ai_provider.isEnabled')" prop="isEnabled">
            <ElSwitch v-model="drawer.formData.isEnabled" />
          </ElFormItem>
        </div>

        <ElFormItem :label="t('pages.ai_provider.remark')" prop="remark">
          <ElInput
            v-model="drawer.formData.remark"
            type="textarea"
            :autosize="{ minRows: 2, maxRows: 4 }"
            resize="none"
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
import { computed, ref } from "vue";
import {
  ElButton,
  ElForm,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElSwitch,
  type FormInstance,
  type FormRules,
} from "element-plus";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerForm } from "@/components/Pro/composables/useDrawerForm";
import { useI18n } from "@go-wind/admin-element";
import { createAiProvider, updateAiProvider } from "@/api/composables";

const emit = defineEmits<{ success: [] }>();
const { t } = useI18n();
const formRef = ref<FormInstance>();

const currentHint = ref("");
const apiKeyVisible = ref(false);

const isCreate = computed(() => drawer.isCreate.value);

const drawer = useDrawerForm({
  moduleKey: "pages.ai_provider.moduleName",
  width: "680px",
  defaults: {
    name: "",
    modelType: "CLOUD",
    modelName: "",
    baseUrl: "",
    organization: "",
    apiKey: "",
    localHost: "",
    localPort: 11434,
    timeoutSeconds: 60,
    systemPrompt: "",
    isDefault: false,
    isEnabled: true,
    remark: "",
  },
  createFn: async (values: Record<string, any>) => {
    const { apiKeyHint: _hint, ...data } = values;
    return createAiProvider(data);
  },
  updateFn: (id: string, values: Record<string, any>) => {
    const { apiKeyHint: _hint, ...data } = values;
    return updateAiProvider(id, data);
  },
});

const formRules: FormRules = {
  name: [{ required: true, message: t("pages.ai_provider.requiredName"), trigger: "blur" }],
  modelName: [{ required: true, message: t("pages.ai_provider.requiredModelName"), trigger: "blur" }],
  baseUrl: [
    {
      validator: (_rule: any, value: string, callback: (err?: Error) => void) => {
        if (drawer.formData.modelType === "CLOUD" && !value) {
          callback(new Error(t("pages.ai_provider.requiredBaseUrl")));
        } else {
          callback();
        }
      },
      trigger: "blur",
    },
  ],
};

defineExpose({
  open: (opts: { create: boolean; row?: any }) => {
    currentHint.value = opts.row?.apiKeyHint || "";
    // 编辑模式下显式回填表单声明字段（避免 useDrawerForm 默认不回填导致编辑态空白）
    drawer.open(opts, (row: any) => {
      if (!row) return;
      // 仅回填 defaults 声明的字段；apiKey 为机密不回显，保持空值
      drawer.formData.name = row.name ?? "";
      drawer.formData.modelType = row.modelType ?? "CLOUD";
      drawer.formData.modelName = row.modelName ?? "";
      drawer.formData.baseUrl = row.baseUrl ?? "";
      drawer.formData.organization = row.organization ?? "";
      drawer.formData.localHost = row.localHost ?? "";
      drawer.formData.localPort = row.localPort ?? 11434;
      drawer.formData.timeoutSeconds = row.timeoutSeconds ?? 60;
      drawer.formData.systemPrompt = row.systemPrompt ?? "";
      drawer.formData.isDefault = !!row.isDefault;
      drawer.formData.isEnabled = row.isEnabled ?? true;
      drawer.formData.remark = row.remark ?? "";
    });
  },
});
</script>

<style lang="scss" scoped>
</style>
