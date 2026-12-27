<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';

import { $t } from '@vben/locales';

import {
  Button,
  Form,
  FormItem,
  Input,
  message,
  Modal,
  Segmented,
  Select,
  Tag,
  Textarea,
} from 'ant-design-vue';
import { Zap } from 'lucide-vue-next';

import type { printservicev1_PrintTemplate } from '#/api/generated/admin/service/v1';
import { useGeneratePrintTemplate } from '#/api/composables/print_template';

const PAPER_SIZES = ['A4', 'A5', 'A3', 'B5'];

const emit = defineEmits<{ generated: [template: printservicev1_PrintTemplate] }>();

const { mutateAsync: generateTemplate } = useGeneratePrintTemplate();

const visible = ref(false);
const submitting = ref(false);

const formData = reactive({
  description: '',
  paperSize: 'A4',
  orientation: 'portrait',
  resourceKey: '',
});

const descriptionFilled = computed(() => !!formData.description.trim());

const presets = computed(() => [
  {
    key: 'outbound',
    label: $t('page.printTemplate.aiPresetOutbound'),
    desc: $t('page.printTemplate.aiPresetOutboundDesc'),
  },
  {
    key: 'badge',
    label: $t('page.printTemplate.aiPresetBadge'),
    desc: $t('page.printTemplate.aiPresetBadgeDesc'),
  },
  {
    key: 'purchase',
    label: $t('page.printTemplate.aiPresetPurchase'),
    desc: $t('page.printTemplate.aiPresetPurchaseDesc'),
  },
]);

const orientationOptions = computed(() => [
  { value: 'portrait', label: $t('page.printTemplate.portrait') },
  { value: 'landscape', label: $t('page.printTemplate.landscape') },
]);

/** 描述文本截取为模板预填名（首行取 30 字符足够辨识，完整名用户在设计器里改） */
function nameFromDescription(description: string): string {
  const firstLine = description.split('\n')[0]?.trim() ?? '';
  return firstLine.length > 30 ? `${firstLine.slice(0, 30)}…` : firstLine;
}

async function handleGenerate() {
  const description = formData.description.trim();
  if (!description) {
    message.warning($t('page.printTemplate.aiDescriptionRequired'));
    return;
  }
  submitting.value = true;
  try {
    // 产物不经本弹窗入库——交给设计器（ai 模式）预览，用户点保存才走 Create 链
    const resp = await generateTemplate({
      description,
      paperSize: formData.paperSize || undefined,
      orientation: formData.orientation || undefined,
      resourceKey: formData.resourceKey.trim() || undefined,
    });
    message.success($t('page.printTemplate.aiGenerateSuccess'));
    visible.value = false;
    emit('generated', {
      name: nameFromDescription(description),
      payload: resp.payload,
      paperSize: formData.paperSize,
      orientation: formData.orientation,
      resourceKey: formData.resourceKey.trim() || undefined,
    } as printservicev1_PrintTemplate);
  } catch (e) {
    // message 错误提示由请求层统一弹出；此处带出原始错误对象防静默吞错
    console.error('ai generate print template failed:', e);
  } finally {
    submitting.value = false;
  }
}

function open() {
  formData.description = '';
  formData.paperSize = 'A4';
  formData.orientation = 'portrait';
  formData.resourceKey = '';
  visible.value = true;
}

defineExpose({ open });
</script>

<template>
  <Modal
    v-model:open="visible"
    :mask-closable="false"
    :width="560"
  >
    <template #title>
      <span class="inline-flex items-center gap-2">
        <span
          class="inline-flex h-6 w-6 items-center justify-center rounded-md text-xs"
          style="background: rgba(59, 130, 246, 0.14); color: #3b82f6"
        >
          <Zap class="h-3.5 w-3.5" />
        </span>
        <span>{{ $t('page.printTemplate.aiGenerateTitle') }}</span>
      </span>
    </template>
    <Form layout="vertical" class="mt-1">
      <FormItem :label="$t('page.printTemplate.aiDescription')" required style="margin-bottom: 14px">
        <Textarea
          v-model:value="formData.description"
          :auto-size="{ minRows: 4, maxRows: 8 }"
          :maxlength="2000"
          show-count
          :placeholder="$t('page.printTemplate.aiDescriptionPlaceholder')"
          style="resize: none"
        />
      </FormItem>
      <div class="-mt-1 mb-4 flex flex-wrap items-center gap-1.5">
        <span class="text-muted-foreground text-xs">
          {{ $t('page.printTemplate.aiPresetLabel') }}
        </span>
        <Tag
          v-for="item in presets"
          :key="item.key"
          class="m-0 cursor-pointer select-none border border-slate-300/60 bg-slate-500/10 text-xs transition-colors hover:border-blue-500/60 hover:text-blue-400"
          @click="formData.description = item.desc"
        >
          {{ item.label }}
        </Tag>
      </div>
      <div class="flex gap-3">
        <FormItem :label="$t('page.printTemplate.paperSize')" class="flex-1" style="margin-bottom: 14px">
          <Select v-model:value="formData.paperSize" :options="PAPER_SIZES.map((p) => ({ value: p, label: p }))" />
        </FormItem>
        <FormItem :label="$t('page.printTemplate.orientation')" class="flex-1" style="margin-bottom: 14px">
          <Segmented
            v-model:value="formData.orientation"
            block
            :options="orientationOptions"
          />
        </FormItem>
      </div>
      <FormItem :label="$t('page.printTemplate.aiResourceKey')" style="margin-bottom: 10px">
        <Input
          v-model:value="formData.resourceKey"
          :maxlength="100"
          allow-clear
          :placeholder="$t('page.printTemplate.aiResourceKeyPlaceholder')"
          class="font-mono"
        />
        <template #extra>
          <span class="text-xs">{{ $t('page.printTemplate.aiResourceKeyTip') }}</span>
        </template>
      </FormItem>
    </Form>
    <div class="mt-2 rounded-md border border-slate-400/15 bg-slate-500/5 px-3 py-2 text-xs text-slate-400">
      {{ $t('page.printTemplate.aiGenerateHint') }}
    </div>
    <template #footer>
      <Button @click="visible = false">{{ $t('common.cancel') }}</Button>
      <Button type="primary" :loading="submitting" :disabled="!descriptionFilled" @click="handleGenerate">
        <template #icon>
          <Zap v-if="!submitting" class="inline h-3.5 w-3.5 -mt-0.5" />
        </template>
        {{ $t('page.printTemplate.aiGenerateButton') }}
      </Button>
    </template>
  </Modal>
</template>
