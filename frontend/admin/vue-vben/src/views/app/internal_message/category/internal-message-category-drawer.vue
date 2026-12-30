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
  Modal,
  notification,
  Segmented,
  Textarea,
} from 'ant-design-vue';

import {
  enableList,
  useCreateMessageCategory,
  useUpdateMessageCategory,
} from '#/api';

interface FormState {
  code: string;
  isEnabled: boolean;
  name: string;
  remark: string;
  sortOrder: number;
}

const { mutateAsync: createMessageCategory } = useCreateMessageCategory();
const { mutateAsync: updateMessageCategory } = useUpdateMessageCategory();

const data = ref<{ create?: boolean; row?: any }>();
const formRef = ref<FormInstance>();

const defaultState = (): FormState => ({
  name: '',
  code: '',
  sortOrder: 1,
  isEnabled: true,
  remark: '',
});

const formState = reactive<FormState>(defaultState());

// ant-design-vue Segmented 仅接受 string | number，这里做 boolean <-> 'true'|'false' 双向映射
const isEnabledValue = computed<string>({
  get: () => (formState.isEnabled ? 'true' : 'false'),
  set: (val) => {
    formState.isEnabled = val === 'true';
  },
});

const rules = computed<Record<string, Rule[]>>(() => ({
  name: [{ required: true, message: $t('ui.formRules.required') }],
  code: [{ required: true, message: $t('ui.formRules.required') }],
  isEnabled: [{ required: true, message: $t('ui.formRules.selectRequired') }],
}));

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', {
        moduleName: $t('page.internalMessageCategory.moduleName'),
      })
    : $t('ui.modal.update', {
        moduleName: $t('page.internalMessageCategory.moduleName'),
      }),
);

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
let baseline: string | null = null;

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
  class: 'w-[560px]',
  onBeforeClose,
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    try {
      await formRef.value?.validate();
    } catch (error) {
      console.error('Failed to validate internal message category form:', error);
      return;
    }

    setLoading(true);

    // InternalMessageCategory proto 没有 remark 字段，残留会进 updateMask 触发 invalid field mask 500
    const payload: Record<string, any> = { ...formState };
    delete payload.remark;

    try {
      await (data.value?.create
        ? createMessageCategory(payload)
        : updateMessageCategory({ id: data.value?.row?.id, values: payload }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      markClean();
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save internal message category:', error);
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
      data.value = drawerApi.getData<Record<string, any>>();
      formRef.value?.clearValidate();

      const row = data.value?.row;
      if (!data.value?.create && row) {
        Object.assign(formState, defaultState(), {
          name: row.name || '',
          code: row.code || '',
          sortOrder: row.sortOrder ?? 1,
          isEnabled: row.isEnabled ?? true,
          remark: row.remark || '',
        });
      } else {
        Object.assign(formState, defaultState());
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
  <Drawer class="w-[560px]" :title="getTitle">
    <Form ref="formRef" :model="formState" :rules="rules" layout="vertical">
      <div class="space-y-4">
        <!-- 卡片 1：基础信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.internalMessageCategory.sectionBasicInfo') }}
          </div>

          <FormItem name="name" :label="$t('page.internalMessageCategory.name')">
            <Input
              v-model:value="formState.name"
              allow-clear
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>

          <FormItem name="code" :label="$t('page.internalMessageCategory.code')">
            <Input
              v-model:value="formState.code"
              allow-clear
              class="font-mono"
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>

          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <FormItem name="sortOrder" :label="$t('ui.table.sortOrder')" class="!mb-0">
              <InputNumber
                v-model:value="formState.sortOrder"
                :min="0"
                :precision="0"
                class="w-full font-mono tabular-nums"
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="isEnabled" :label="$t('ui.table.status')" class="!mb-0">
              <Segmented
                v-model:value="isEnabledValue"
                :options="enableList"
              />
            </FormItem>
          </div>
        </div>

        <!-- 卡片 2：备注说明 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.internalMessageCategory.sectionRemark') }}
          </div>

          <FormItem name="remark" :label="$t('ui.table.remark')" class="!mb-0">
            <Textarea
              v-model:value="formState.remark"
              allow-clear
              :rows="2"
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>
        </div>
      </div>
    </Form>
  </Drawer>
</template>
