<template>
  <ElDialog
    v-model="visible"
    width="560px"
    :close-on-click-modal="false"
    @closed="formRef?.resetFields()"
  >
    <template #header>
      <div class="ai-dialog-header">
        <span class="ai-dialog-header__badge">
          <ElIcon :size="14"><Lightning /></ElIcon>
        </span>
        <span class="el-dialog__title">{{ $t("pages.printTemplate.aiGenerateTitle") }}</span>
      </div>
    </template>

    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="ai-generate-form"
    >
      <ElFormItem
        :label="$t('pages.printTemplate.aiDescription')"
        prop="description"
        class="ai-generate-form__item--compact"
      >
        <ElInput
          v-model="formData.description"
          type="textarea"
          :autosize="{ minRows: 4, maxRows: 8 }"
          resize="none"
          maxlength="2000"
          show-word-limit
          :placeholder="$t('pages.printTemplate.aiDescriptionPlaceholder')"
        />
      </ElFormItem>

      <div class="ai-presets">
        <span class="ai-presets__label">{{ $t("pages.printTemplate.aiPresetLabel") }}</span>
        <button
          v-for="item in presets"
          :key="item.key"
          type="button"
          class="ai-presets__pill"
          @click="applyPreset(item.desc)"
        >
          {{ item.label }}
        </button>
      </div>

      <ElRow :gutter="12">
        <ElCol :span="12">
          <ElFormItem
            :label="$t('pages.printTemplate.paperSize')"
            prop="paperSize"
            class="ai-generate-form__item--compact"
          >
            <ElSelect v-model="formData.paperSize" class="w-full">
              <ElOption v-for="p in PAPER_SIZES" :key="p" :label="p" :value="p" />
            </ElSelect>
          </ElFormItem>
        </ElCol>
        <ElCol :span="12">
          <ElFormItem
            :label="$t('pages.printTemplate.orientation')"
            prop="orientation"
            class="ai-generate-form__item--compact"
          >
            <ElRadioGroup v-model="formData.orientation" class="ai-orientation-group">
              <ElRadioButton value="portrait">{{ $t("pages.printTemplate.portrait") }}</ElRadioButton>
              <ElRadioButton value="landscape">{{ $t("pages.printTemplate.landscape") }}</ElRadioButton>
            </ElRadioGroup>
          </ElFormItem>
        </ElCol>
      </ElRow>

      <ElFormItem
        :label="$t('pages.printTemplate.aiResourceKey')"
        prop="resourceKey"
        class="ai-generate-form__item--tight"
      >
        <ElInput
          v-model="formData.resourceKey"
          maxlength="100"
          clearable
          :placeholder="$t('pages.printTemplate.aiResourceKeyPlaceholder')"
          class="ai-resource-key-input"
        />
        <div class="ai-resource-key-tip">{{ $t("pages.printTemplate.aiResourceKeyTip") }}</div>
      </ElFormItem>
    </ElForm>

    <div class="ai-generate-hint">
      {{ $t("pages.printTemplate.aiGenerateHint") }}
    </div>

    <template #footer>
      <ElButton @click="visible = false">{{ $t("common.button.cancel") }}</ElButton>
      <ElButton type="primary" :icon="Lightning" :loading="submitting" @click="handleGenerate">
        {{ $t("pages.printTemplate.aiGenerateButton") }}
      </ElButton>
    </template>
  </ElDialog>
</template>

<script lang="ts" setup>
import { computed, reactive, ref } from "vue";
import {
  ElButton,
  ElCol,
  ElDialog,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElMessage,
  ElOption,
  ElRadioButton,
  ElRadioGroup,
  ElRow,
  ElSelect,
} from "element-plus";
import { Lightning } from "@element-plus/icons-vue";
import type { printservicev1_PrintTemplate } from "@/api/generated/admin/service/v1";
import { useGeneratePrintTemplate } from "@/api/composables/print_template";
import { $t } from "@go-wind/admin-element";

const PAPER_SIZES = ["A4", "A5", "A3", "B5"];

const emit = defineEmits<{ generated: [template: printservicev1_PrintTemplate] }>();

const { mutateAsync: generateTemplate } = useGeneratePrintTemplate();

const visible = ref(false);
const submitting = ref(false);
const formRef = ref();
const formData = reactive({
  description: "",
  paperSize: "A4",
  orientation: "portrait",
  resourceKey: "",
});
const formRules = {
  description: [
    {
      required: true,
      message: $t("pages.printTemplate.aiDescriptionRequired") || $t("common.validation.required"),
      trigger: "blur",
    },
  ],
};

const presets = computed(() => [
  {
    key: "outbound",
    label: $t("pages.printTemplate.aiPresetOutbound"),
    desc: $t("pages.printTemplate.aiPresetOutboundDesc"),
  },
  {
    key: "badge",
    label: $t("pages.printTemplate.aiPresetBadge"),
    desc: $t("pages.printTemplate.aiPresetBadgeDesc"),
  },
  {
    key: "purchase",
    label: $t("pages.printTemplate.aiPresetPurchase"),
    desc: $t("pages.printTemplate.aiPresetPurchaseDesc"),
  },
]);

function applyPreset(desc: string) {
  formData.description = desc;
  formRef.value?.clearValidate?.("description");
}

/** 描述文本截取为模板预填名（首行取 30 字符足够辨识，完整名用户在设计器里改） */
function nameFromDescription(description: string): string {
  const firstLine = description.split("\n")[0]?.trim() ?? "";
  return firstLine.length > 30 ? `${firstLine.slice(0, 30)}…` : firstLine;
}

async function handleGenerate() {
  await formRef.value?.validate();
  const description = formData.description.trim();
  submitting.value = true;
  try {
    // 产物不经本弹窗入库——交给设计器（ai 模式）预览，用户点保存才走 Create 链
    const resp = await generateTemplate({
      description,
      paperSize: formData.paperSize || undefined,
      orientation: formData.orientation || undefined,
      resourceKey: formData.resourceKey.trim() || undefined,
    });
    ElMessage.success($t("pages.printTemplate.aiGenerateSuccess"));
    visible.value = false;
    emit("generated", {
      name: nameFromDescription(description),
      payload: resp.payload,
      paperSize: formData.paperSize,
      orientation: formData.orientation,
      resourceKey: formData.resourceKey.trim() || undefined,
    } as printservicev1_PrintTemplate);
  } catch (e) {
    // ElMessage 错误提示由调用方（ProPage 请求层）统一弹出；此处带出原始错误对象防静默吞错
    console.error("ai generate print template failed:", e);
  } finally {
    submitting.value = false;
  }
}

defineExpose({ open: () => (visible.value = true) });
</script>

<style scoped>
.ai-dialog-header {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.ai-dialog-header__badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 6px;
  background: rgba(59, 130, 246, 0.14);
  color: #3b82f6;
}

.ai-generate-form__item--compact {
  margin-bottom: 14px !important;
}

.ai-generate-form__item--tight {
  margin-bottom: 10px !important;
}

.ai-presets {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: -4px;
  margin-bottom: 16px;
}

.ai-presets__label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.ai-presets__pill {
  padding: 2px 8px;
  font-size: 12px;
  line-height: 18px;
  color: var(--el-text-color-regular);
  background: rgba(100, 116, 139, 0.1);
  border: 1px solid rgba(148, 163, 184, 0.45);
  border-radius: 4px;
  cursor: pointer;
  user-select: none;
  transition: border-color 0.15s ease, color 0.15s ease, background-color 0.15s ease;
}

.ai-presets__pill:hover {
  color: #3b82f6;
  border-color: rgba(59, 130, 246, 0.6);
}

.ai-orientation-group {
  display: flex;
  width: 100%;
}

.ai-orientation-group :deep(.el-radio-button) {
  flex: 1;
}

.ai-orientation-group :deep(.el-radio-button__inner) {
  width: 100%;
}

.ai-resource-key-input :deep(.el-input__inner) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
}

.ai-resource-key-tip {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);
}

.ai-generate-hint {
  margin-top: 8px;
  padding: 8px 12px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);
  background: rgba(100, 116, 139, 0.06);
  border: 1px solid rgba(148, 163, 184, 0.18);
  border-radius: 6px;
}

.w-full {
  width: 100%;
}
</style>
