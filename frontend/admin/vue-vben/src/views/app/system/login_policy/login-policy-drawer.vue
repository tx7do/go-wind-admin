<script lang="ts" setup>
import type { FormInstance } from 'ant-design-vue';
import type { Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { Modal, notification } from 'ant-design-vue';

import {
  loginPolicyMethodList,
  loginPolicyTypeList,
  useCreateLoginPolicy,
  useUpdateLoginPolicy,
} from '#/api';

const { mutateAsync: createLoginPolicy } = useCreateLoginPolicy();
const { mutateAsync: updateLoginPolicy } = useUpdateLoginPolicy();

const data = ref<Record<string, any>>();
const formRef = ref<FormInstance>();

interface LoginPolicyFormState {
  targetId?: number | undefined;
  type?: string;
  method?: string;
  value?: string;
  reason?: string;
}

const formState = reactive<LoginPolicyFormState>({
  targetId: undefined,
  type: undefined,
  method: undefined,
  value: '',
  reason: '',
});

const rules = computed<Record<string, Rule[]>>(() => ({
  type: [
    {
      required: true,
      message: $t('ui.formRules.selectRequired', [$t('page.loginPolicy.type')]),
      trigger: 'change',
    },
  ],
  method: [
    {
      required: true,
      message: $t('ui.formRules.selectRequired', [$t('page.loginPolicy.method')]),
      trigger: 'change',
    },
  ],
  value: [
    {
      required: true,
      message: $t('ui.formRules.required', [$t('page.loginPolicy.value')]),
      trigger: 'blur',
    },
  ],
}));

const getTitle = computed(() =>
  data.value?.create
    ? $t('page.loginPolicy.button.create')
    : $t('page.loginPolicy.button.update'),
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

function filterMethodOption(input: string, option?: { label?: string }) {
  return (option?.label ?? '').toLowerCase().includes(input.toLowerCase());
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

    const payload: Record<string, any> = { ...formState };
    // target_id 是 proto uint32：留空不传，避免空串/null 触发 protojson 400
    if (payload.targetId === undefined || payload.targetId === null) {
      delete payload.targetId;
    }

    try {
      await (data.value?.create
        ? createLoginPolicy(payload)
        : updateLoginPolicy({ id: data.value?.row?.id, values: payload }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      markClean();
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save login policy:', error);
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
        formState.targetId =
          row.targetId !== undefined && row.targetId !== null && row.targetId !== ''
            ? Number(row.targetId)
            : undefined;
        formState.type = row.type ?? undefined;
        formState.method = row.method ?? undefined;
        formState.value = row.value ?? '';
        formState.reason = row.reason ?? '';
      } else {
        formState.targetId = undefined;
        formState.type = undefined;
        formState.method = undefined;
        formState.value = '';
        formState.reason = '';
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
    <a-form ref="formRef" :model="formState" :rules="rules" layout="vertical">
      <div class="space-y-4">
        <!-- 策略规则 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <a-form-item :label="$t('page.loginPolicy.type')" name="type">
              <a-radio-group
                v-model:value="formState.type"
                :options="loginPolicyTypeList"
                option-type="button"
                button-style="solid"
              />
            </a-form-item>

            <a-form-item :label="$t('page.loginPolicy.method')" name="method">
              <a-select
                v-model:value="formState.method"
                :options="loginPolicyMethodList"
                :placeholder="$t('ui.placeholder.select')"
                :filter-option="filterMethodOption"
                allow-clear
                show-search
              />
            </a-form-item>

            <a-form-item :label="$t('page.loginPolicy.value')" name="value">
              <a-input
                v-model:value="formState.value"
                :placeholder="$t('ui.placeholder.input')"
                allow-clear
                class="font-mono"
              />
            </a-form-item>

            <!-- proto 中 target_id 是 uint32（目标用户ID）；IP/地区类策略应留空，限制内容填"策略值" -->
            <a-form-item :label="$t('page.loginPolicy.targetId')" name="targetId">
              <a-input-number
                v-model:value="formState.targetId"
                :precision="0"
                :min="0"
                :placeholder="$t('ui.placeholder.input')"
                class="w-full"
              />
            </a-form-item>
          </div>
        </div>

        <!-- 原因说明 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <a-form-item
            :label="$t('page.loginPolicy.reason')"
            name="reason"
            class="!mb-0"
          >
            <a-textarea
              v-model:value="formState.reason"
              :placeholder="$t('ui.placeholder.input')"
              :rows="3"
              allow-clear
            />
          </a-form-item>
        </div>
      </div>
    </a-form>
  </Drawer>
</template>
