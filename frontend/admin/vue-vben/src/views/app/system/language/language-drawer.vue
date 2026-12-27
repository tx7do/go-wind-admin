<script lang="ts" setup>
import type { FormInstance } from 'ant-design-vue';
import type { Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { Modal, notification } from 'ant-design-vue';

import { useCreateLanguage, useUpdateLanguage } from '#/api';

const { mutateAsync: createLanguage } = useCreateLanguage();
const { mutateAsync: updateLanguage } = useUpdateLanguage();

const data = ref<Record<string, any>>();
const formRef = ref<FormInstance>();

interface LanguageFormState {
  languageName: string;
  languageCode: string;
  nativeName: string;
  sortOrder: number | undefined;
  isEnabled: boolean;
  isDefault: boolean;
}

const formState = reactive<LanguageFormState>({
  languageName: '',
  languageCode: '',
  nativeName: '',
  sortOrder: 1,
  isEnabled: true,
  isDefault: false,
});

const rules = computed<Record<string, Rule[]>>(() => ({
  languageName: [
    {
      required: true,
      message: $t('ui.formRules.required', [$t('page.language.languageName')]),
      trigger: 'blur',
    },
  ],
  languageCode: [
    {
      required: true,
      message: $t('ui.formRules.required', [$t('page.language.languageCode')]),
      trigger: 'blur',
    },
  ],
  nativeName: [
    {
      required: true,
      message: $t('ui.formRules.required', [$t('page.language.nativeName')]),
      trigger: 'blur',
    },
  ],
}));

const getTitle = computed(() =>
  data.value?.create
    ? $t('page.language.button.create')
    : $t('page.language.button.update'),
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
      isEnabled: formState.isEnabled ?? true,
      isDefault: formState.isDefault ?? false,
    };

    try {
      await (data.value?.create
        ? createLanguage(payload)
        : updateLanguage({ id: data.value?.row?.id, values: payload }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      markClean();
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save language:', error);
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
        formState.languageName = row.languageName ?? '';
        formState.languageCode = row.languageCode ?? '';
        formState.nativeName = row.nativeName ?? '';
        formState.sortOrder =
          row.sortOrder !== undefined && row.sortOrder !== null && row.sortOrder !== ''
            ? Number(row.sortOrder)
            : 0;
        formState.isEnabled = row.isEnabled ?? true;
        formState.isDefault = row.isDefault ?? false;
      } else {
        formState.languageName = '';
        formState.languageCode = '';
        formState.nativeName = '';
        formState.sortOrder = 1;
        formState.isEnabled = true;
        formState.isDefault = false;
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
  <Drawer :title="getTitle" class="w-[600px]">
    <a-form ref="formRef" :model="formState" :rules="rules" layout="vertical">
      <div class="space-y-4">
        <!-- 基本信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <a-form-item :label="$t('page.language.languageName')" name="languageName">
              <a-input
                v-model:value="formState.languageName"
                :placeholder="$t('ui.placeholder.input')"
                allow-clear
              />
            </a-form-item>

            <a-form-item :label="$t('page.language.languageCode')" name="languageCode">
              <a-input
                v-model:value="formState.languageCode"
                :placeholder="$t('ui.placeholder.input')"
                allow-clear
                class="font-mono"
              />
            </a-form-item>

            <a-form-item
              :label="$t('page.language.nativeName')"
              name="nativeName"
              class="md:!mb-0"
            >
              <a-input
                v-model:value="formState.nativeName"
                :placeholder="$t('ui.placeholder.input')"
                allow-clear
              />
            </a-form-item>

            <a-form-item :label="$t('ui.table.sortOrder')" name="sortOrder" class="!mb-0">
              <a-input-number
                v-model:value="formState.sortOrder"
                :precision="0"
                :min="0"
                :placeholder="$t('ui.placeholder.input')"
                class="w-full"
              />
            </a-form-item>
          </div>
        </div>

        <!-- 状态设置 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <a-form-item
              :label="$t('page.language.isEnabled')"
              name="isEnabled"
              class="md:!mb-0"
            >
              <a-switch v-model:checked="formState.isEnabled" />
            </a-form-item>

            <a-form-item
              :label="$t('page.language.isDefault')"
              name="isDefault"
              class="!mb-0"
            >
              <a-switch v-model:checked="formState.isDefault" />
            </a-form-item>
          </div>
        </div>
      </div>
    </a-form>
  </Drawer>
</template>
