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
} from 'ant-design-vue';

import { methodList, useCreateApi, useUpdateApi } from '#/api';

const { mutateAsync: createApi } = useCreateApi();
const { mutateAsync: updateApi } = useUpdateApi();

const data = ref<{ create?: boolean; row?: Record<string, any> }>();
const formRef = ref<FormInstance>();

const form = reactive({
  method: undefined as string | undefined,
  path: '',
  description: '',
  module: '',
  moduleDescription: '',
});

const rules = computed<Record<string, Rule[]>>(() => ({
  method: [{ required: true, message: $t('ui.placeholder.select') }],
  path: [
    { required: true, message: $t('ui.placeholder.input') },
    { max: 500 },
  ],
  description: [{ max: 200 }],
  module: [{ max: 100 }],
  moduleDescription: [{ max: 200 }],
}));

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.api.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.api.moduleName') }),
);

let baselineSnapshot: string | null = null;

function snapshotForm() {
  return JSON.stringify(form);
}

function resetForm(row?: Record<string, any>) {
  form.method = row?.method ?? undefined;
  form.path = row?.path ?? '';
  form.description = row?.description ?? '';
  form.module = row?.module ?? '';
  form.moduleDescription = row?.moduleDescription ?? '';
}

function filterMethodOption(input: string, option: any) {
  return String(option?.label ?? '')
    .toLowerCase()
    .includes(input.toLowerCase());
}

const [Drawer, drawerApi] = useVbenDrawer({
  class: 'w-[560px]',
  async onBeforeClose(): Promise<boolean> {
    if (baselineSnapshot === null || snapshotForm() === baselineSnapshot) {
      return true;
    }
    return new Promise<boolean>((resolve) => {
      Modal.confirm({
        title: $t('ui.drawer.unsavedMessage'),
        okText: $t('ui.drawer.discardButton'),
        cancelText: $t('common.cancel'),
        onOk: () => {
          baselineSnapshot = null;
          resolve(true);
        },
        onCancel: () => resolve(false),
      });
    });
  },
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    try {
      await formRef.value?.validate();
    } catch {
      // 表单校验失败，由 antd FormItem 就地提示
      return;
    }

    setLoading(true);
    const values = { ...form };

    try {
      await (data.value?.create
        ? createApi(values)
        : updateApi({ id: data.value?.row?.id, values }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      baselineSnapshot = null;
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save api:', error);
      notification.error({
        message: data.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      setLoading(false);
    }
  },

  async onOpenChange(isOpen: boolean) {
    if (isOpen) {
      data.value = drawerApi.getData<{
        create?: boolean;
        row?: Record<string, any>;
      }>();
      resetForm(data.value?.row);
      formRef.value?.clearValidate();
      baselineSnapshot = snapshotForm();
      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer class="w-[560px]" :title="getTitle">
    <Form ref="formRef" layout="vertical" :model="form" :rules="rules">
      <div class="space-y-4">
        <!-- 卡片 1：接口定义 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.api.sectionApiDef') }}
          </div>

          <FormItem :label="$t('page.api.method')" name="method">
            <Select
              v-model:value="form.method"
              :options="methodList"
              :placeholder="$t('ui.placeholder.select')"
              :filter-option="filterMethodOption"
              allow-clear
              show-search
              class="w-full"
            />
          </FormItem>

          <FormItem :label="$t('page.api.path')" name="path">
            <Input
              v-model:value="form.path"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
              class="font-mono"
            />
          </FormItem>

          <FormItem
            :label="$t('ui.table.description')"
            name="description"
            class="!mb-0"
          >
            <Input
              v-model:value="form.description"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
            />
          </FormItem>
        </div>

        <!-- 卡片 2：所属模块 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.api.sectionModule') }}
          </div>

          <FormItem :label="$t('page.api.module')" name="module">
            <Input
              v-model:value="form.module"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
              class="font-mono"
            />
          </FormItem>

          <FormItem
            :label="$t('page.api.moduleDescription')"
            name="moduleDescription"
            class="!mb-0"
          >
            <Input
              v-model:value="form.moduleDescription"
              :placeholder="$t('ui.placeholder.input')"
              allow-clear
            />
          </FormItem>
        </div>
      </div>
    </Form>
  </Drawer>
</template>
