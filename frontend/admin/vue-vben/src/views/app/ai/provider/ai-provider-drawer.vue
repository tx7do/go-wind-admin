<script lang="ts" setup>
import type { FormInstance } from 'ant-design-vue';
import type { Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import {
  Form,
  FormItem,
  Input,
  InputNumber,
  InputPassword,
  message,
  Modal,
  Segmented,
  Switch,
  Textarea,
  Tooltip,
} from 'ant-design-vue';

import { createAiProvider, updateAiProvider } from '#/api';

interface FormState {
  apiKey?: string;
  baseUrl?: string;
  isDefault: boolean;
  isEnabled: boolean;
  localHost?: string;
  localPort?: number;
  modelName?: string;
  modelType: 'CLOUD' | 'LOCAL';
  name?: string;
  organization?: string;
  remark?: string;
  systemPrompt?: string;
  timeoutSeconds?: number;
}

const emit = defineEmits<{ success: [] }>();

const data = ref<{ create?: boolean; row?: any }>({});
const currentHint = ref('');
const formRef = ref<FormInstance>();
let baseline: string | null = null;

const defaultState = (): FormState => ({
  name: undefined,
  modelType: 'CLOUD',
  modelName: undefined,
  baseUrl: undefined,
  organization: undefined,
  apiKey: undefined,
  localHost: undefined,
  localPort: 11434,
  timeoutSeconds: 60,
  systemPrompt: undefined,
  isDefault: false,
  isEnabled: true,
  remark: undefined,
});

const formState = reactive<FormState>(defaultState());

const modelTypeOptions = computed(() => [
  { label: $t('page.aiProvider.modelTypeCloud'), value: 'CLOUD' },
  { label: $t('page.aiProvider.modelTypeLocal'), value: 'LOCAL' },
]);

const rules = computed<Record<string, Rule[]>>(() => ({
  name: [{ required: true, message: $t('page.aiProvider.requiredName') }],
  modelType: [{ required: true }],
  modelName: [{ required: true, message: $t('page.aiProvider.requiredModelName') }],
  baseUrl:
    formState.modelType === 'CLOUD'
      ? [{ required: true, message: $t('page.aiProvider.requiredBaseUrl') }]
      : [],
}));

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.aiProvider.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.aiProvider.moduleName') }),
);

function syncBaseline() {
  baseline = JSON.stringify(formState);
}

function markClean() {
  baseline = null;
}

async function onBeforeClose(): Promise<boolean> {
  if (baseline === null) return true;
  if (JSON.stringify(formState) === baseline) return true;
  return new Promise<boolean>((resolve) => {
    Modal.confirm({
      title: $t('ui.drawer.unsavedMessage'),
      okText: $t('ui.drawer.discardButton'),
      cancelText: $t('common.cancel'),
      onOk: () => {
        baseline = null;
        resolve(true);
      },
      onCancel: () => resolve(false),
    });
  });
}

const [Drawer, drawerApi] = useVbenDrawer({
  onBeforeClose,
  class: 'w-[680px]',
  onConfirm: async () => {
    try {
      await formRef.value?.validate();
    } catch (error) {
      console.error('validate ai provider form failed:', error);
      return;
    }
    const payload: Record<string, any> = { ...formState };
    if (!payload.apiKey) {
      delete payload.apiKey;
    }
    try {
      drawerApi.setState({ loading: true });
      if (data.value?.create) {
        await createAiProvider(payload);
        message.success($t('ui.notification.create_success'));
      } else {
        await updateAiProvider(data.value?.row?.id, payload);
        message.success($t('ui.notification.update_success'));
      }
      markClean();
      emit('success');
      drawerApi.close();
    } catch (error) {
      console.error('save ai provider failed:', error);
      message.error(error instanceof Error ? error.message : $t('page.aiProvider.saveFailed'));
    } finally {
      drawerApi.setState({ loading: false });
    }
  },
  onCancel: () => drawerApi.close(),
  async onOpenChange(isOpen) {
    if (isOpen) {
      data.value = drawerApi.getData<{ create?: boolean; row?: any }>() ?? {};
      const row = data.value?.row;
      currentHint.value = row?.apiKeyHint || '';
      formRef.value?.clearValidate();
      if (!data.value?.create && row) {
        Object.assign(formState, defaultState(), {
          name: row.name,
          modelType: row.modelType ?? 'CLOUD',
          modelName: row.modelName,
          baseUrl: row.baseUrl,
          organization: row.organization,
          localHost: row.localHost,
          localPort: row.localPort ?? 11434,
          timeoutSeconds: row.timeoutSeconds ?? 60,
          systemPrompt: row.systemPrompt,
          isDefault: !!row.isDefault,
          isEnabled: row.isEnabled ?? true,
          remark: row.remark,
          apiKey: undefined,
        });
      } else {
        Object.assign(formState, defaultState());
      }
      syncBaseline();
    }
  },
});
</script>

<template>
  <Drawer class="w-[680px]" :title="getTitle">
    <Form ref="formRef" :model="formState" :rules="rules" layout="vertical">
      <!-- 基础信息 -->
      <div
        class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
        >
          {{ $t('page.aiProvider.sectionBasic') }}
        </div>
        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <FormItem name="name" :label="$t('page.aiProvider.name')">
            <Input
              v-model:value="formState.name"
              :placeholder="$t('page.aiProvider.namePlaceholder')"
            />
          </FormItem>
          <FormItem name="modelType" :label="$t('page.aiProvider.modelType')">
            <Segmented
              v-model:value="formState.modelType"
              block
              :options="modelTypeOptions"
            />
          </FormItem>
        </div>

        <div
          v-if="formState.modelType === 'LOCAL'"
          class="grid grid-cols-1 gap-x-4 sm:grid-cols-2"
        >
          <FormItem name="modelName" :label="$t('page.aiProvider.modelName')">
            <Input
              v-model:value="formState.modelName"
              class="font-mono"
              :placeholder="$t('page.aiProvider.modelNamePlaceholder')"
            />
          </FormItem>
          <div class="grid grid-cols-3 gap-x-3">
            <FormItem
              name="localHost"
              :label="$t('page.aiProvider.localHost')"
              class="col-span-2"
            >
              <Input
                v-model:value="formState.localHost"
                class="font-mono"
                :placeholder="$t('page.aiProvider.localHostPlaceholder')"
              />
            </FormItem>
            <FormItem name="localPort" :label="$t('page.aiProvider.localPort')">
              <InputNumber
                v-model:value="formState.localPort"
                :min="1"
                :max="65535"
                :precision="0"
                class="w-full font-mono"
                :placeholder="$t('page.aiProvider.localPortPlaceholder')"
              />
            </FormItem>
          </div>
        </div>
        <div v-else class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <FormItem name="modelName" :label="$t('page.aiProvider.modelName')">
            <Input
              v-model:value="formState.modelName"
              class="font-mono"
              :placeholder="$t('page.aiProvider.modelNamePlaceholder')"
            />
          </FormItem>
          <FormItem name="baseUrl" :label="$t('page.aiProvider.baseUrl')">
            <Input
              v-model:value="formState.baseUrl"
              class="font-mono"
              :placeholder="$t('page.aiProvider.baseUrlPlaceholder')"
            />
          </FormItem>
        </div>
      </div>

      <!-- 认证与高级配置 -->
      <div
        class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
        >
          {{ $t('page.aiProvider.sectionAuth') }}
        </div>
        <div
          v-if="formState.modelType === 'CLOUD'"
          class="grid grid-cols-1 gap-x-4 sm:grid-cols-2"
        >
          <FormItem name="organization" :label="$t('page.aiProvider.organization')">
            <Input v-model:value="formState.organization" class="font-mono" />
          </FormItem>
          <FormItem
            name="timeoutSeconds"
            :label="$t('page.aiProvider.timeoutSeconds')"
          >
            <InputNumber
              v-model:value="formState.timeoutSeconds"
              :min="1"
              :max="600"
              :precision="0"
              class="w-full font-mono"
            />
          </FormItem>
          <FormItem
            name="apiKey"
            :label="$t('page.aiProvider.apiKey')"
            class="sm:col-span-2"
          >
            <InputPassword
              v-model:value="formState.apiKey"
              autocomplete="new-password"
              :placeholder="
                data.create
                  ? $t('page.aiProvider.apiKeyPlaceholder')
                  : $t('page.aiProvider.apiKeyKeepExisting')
              "
            />
            <template v-if="!data.create && currentHint" #extra>
              <span
                class="mt-1 inline-block rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-400"
              >
                {{ currentHint }}
              </span>
            </template>
          </FormItem>
        </div>
        <FormItem
          v-else
          name="timeoutSeconds"
          :label="$t('page.aiProvider.timeoutSeconds')"
        >
          <InputNumber
            v-model:value="formState.timeoutSeconds"
            :min="1"
            :max="600"
            :precision="0"
            class="w-full font-mono"
          />
        </FormItem>
        <FormItem name="systemPrompt" :label="$t('page.aiProvider.systemPrompt')">
          <Textarea
            v-model:value="formState.systemPrompt"
            :placeholder="$t('page.aiProvider.systemPromptPlaceholder')"
            :auto-size="{ minRows: 3, maxRows: 6 }"
            style="resize: none"
          />
        </FormItem>
      </div>

      <!-- 状态与备注 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
        >
          {{ $t('page.aiProvider.sectionStatus') }}
        </div>
        <div class="grid grid-cols-2 gap-x-4">
          <FormItem name="isDefault">
            <template #label>
              <Tooltip :title="$t('page.aiProvider.isDefaultTooltip')">
                <span>{{ $t('page.aiProvider.isDefault') }}</span>
              </Tooltip>
            </template>
            <Switch v-model:checked="formState.isDefault" />
          </FormItem>
          <FormItem name="isEnabled" :label="$t('page.aiProvider.isEnabled')">
            <Switch v-model:checked="formState.isEnabled" />
          </FormItem>
        </div>
        <FormItem name="remark" :label="$t('page.aiProvider.remark')">
          <Textarea
            v-model:value="formState.remark"
            :auto-size="{ minRows: 2, maxRows: 4 }"
            style="resize: none"
          />
        </FormItem>
      </div>
    </Form>
  </Drawer>
</template>
