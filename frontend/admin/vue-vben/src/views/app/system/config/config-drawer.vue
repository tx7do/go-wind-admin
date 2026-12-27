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
  Modal,
  notification,
  Select,
  Switch,
} from 'ant-design-vue';

import { configValueTypeList, useCreateConfig, useUpdateConfig } from '#/api';

const { mutateAsync: createConfig } = useCreateConfig();
const { mutateAsync: updateConfig } = useUpdateConfig();

const data = ref<Record<string, any>>();
const formRef = ref<FormInstance>();

interface ConfigFormState {
  name: string;
  key: string;
  value: string;
  valueType: string;
  isBuiltIn: boolean;
}

const formState = reactive<ConfigFormState>({
  name: '',
  key: '',
  value: '',
  valueType: 'STRING',
  isBuiltIn: false,
});

const rules = computed<Record<string, Rule[]>>(() => ({
  name: [
    {
      required: true,
      message: $t('ui.formRules.required', [$t('page.config.name')]),
      trigger: 'blur',
    },
  ],
  key: [
    {
      required: true,
      message: $t('ui.formRules.required', [$t('page.config.key')]),
      trigger: 'blur',
    },
  ],
  value: [
    {
      required: true,
      message: $t('ui.formRules.required', [$t('page.config.value')]),
      trigger: 'blur',
    },
  ],
  valueType: [
    {
      required: true,
      message: $t('ui.formRules.selectRequired', [$t('page.config.valueType')]),
      trigger: 'change',
    },
  ],
}));

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.config.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.config.moduleName') }),
);

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
let baseline: null | string = null;

function syncBaseline() {
  baseline = JSON.stringify({ ...formState });
}

function markClean() {
  baseline = null;
}

function onBeforeClose(): Promise<boolean> {
  if (baseline === null) return Promise.resolve(true);
  const current = JSON.stringify({ ...formState });
  if (current === baseline) return Promise.resolve(true);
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
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    try {
      await formRef.value?.validate();
    } catch {
      return;
    }

    setLoading(true);

    const payload = {
      ...formState,
      valueType: formState.valueType ?? 'STRING',
      isBuiltIn: formState.isBuiltIn ?? false,
    };

    try {
      await (data.value?.create
        ? createConfig(payload)
        : updateConfig({ id: data.value?.row?.id, values: payload }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      markClean();
      drawerApi.close();
    } catch (error) {
      console.error('save config failed:', error);
      notification.error({
        message: data.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      setLoading(false);
    }
  },

  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      data.value = drawerApi.getData<Record<string, any>>();
      formRef.value?.clearValidate();

      const row = data.value?.row;
      if (row !== undefined) {
        formState.name = row.name ?? '';
        formState.key = row.key ?? '';
        formState.value = row.value ?? '';
        formState.valueType = row.valueType ?? 'STRING';
        formState.isBuiltIn = Boolean(row.isBuiltIn);
      } else {
        formState.name = '';
        formState.key = '';
        formState.value = '';
        formState.valueType = 'STRING';
        formState.isBuiltIn = false;
      }

      syncBaseline();
      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer :title="getTitle" class="w-[640px]">
    <Form ref="formRef" :model="formState" :rules="rules" layout="vertical">
      <div class="space-y-4">
        <!-- 基本信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <FormItem :label="$t('page.config.name')" name="name">
            <Input
              v-model:value="formState.name"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
            />
          </FormItem>

          <FormItem
            :label="$t('page.config.key')"
            name="key"
            extra="e.g. sys.login.captchaEnabled"
            class="!mb-0"
          >
            <Input
              v-model:value="formState.key"
              placeholder="e.g. sys.login.captchaEnabled"
              allow-clear
              class="font-mono"
            />
          </FormItem>
        </div>

        <!-- 参数值与类型 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <FormItem :label="$t('page.config.valueType')" name="valueType">
              <Select
                v-model:value="formState.valueType"
                :options="configValueTypeList"
                :placeholder="$t('ui.placeholder.select')"
                :allow-clear="false"
                class="w-full"
              />
            </FormItem>

            <FormItem :label="$t('page.config.isBuiltIn')" name="isBuiltIn">
              <Switch v-model:checked="formState.isBuiltIn" />
            </FormItem>
          </div>

          <FormItem :label="$t('page.config.value')" name="value" class="!mb-0">
            <Input
              v-model:value="formState.value"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
              class="font-mono"
            />
          </FormItem>
        </div>
      </div>
    </Form>
  </Drawer>
</template>
