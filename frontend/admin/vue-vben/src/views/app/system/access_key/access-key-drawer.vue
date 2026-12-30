<script lang="ts" setup>
import type { FormInstance } from 'ant-design-vue';
import type { Rule } from 'ant-design-vue/es/form';
import type { Dayjs } from 'dayjs';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { LucideCopy } from '@vben/icons';
import { $t } from '@vben/locales';

import {
  Alert,
  Button,
  DatePicker,
  Form,
  FormItem,
  Input,
  Modal,
  notification,
  RadioGroup,
} from 'ant-design-vue';
import dayjs from 'dayjs';

import { useCreateAccessKey, useUpdateAccessKey } from '#/api';

const { mutateAsync: createAccessKey } = useCreateAccessKey();
const { mutateAsync: updateAccessKey } = useUpdateAccessKey();

const data = ref<Record<string, any>>();
const formRef = ref<FormInstance>();
const secretVisible = ref(false);
const createdSecret = ref('');

interface AccessKeyFormState {
  name: string;
  status: string;
  expiresAt: Dayjs | undefined;
}

const formState = reactive<AccessKeyFormState>({
  name: '',
  status: 'ON',
  expiresAt: undefined,
});

const statusOptions = computed(() => [
  { label: $t('page.accessKey.statusOn'), value: 'ON' },
  { label: $t('page.accessKey.statusOff'), value: 'OFF' },
]);

const rules = computed<Record<string, Rule[]>>(() => ({
  name: [
    {
      required: true,
      message: $t('ui.formRules.required', [$t('page.accessKey.name')]),
      trigger: 'blur',
    },
  ],
}));

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.accessKey.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.accessKey.moduleName') }),
);

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
let baseline: null | string = null;

function serializeState() {
  return JSON.stringify({
    name: formState.name,
    status: formState.status,
    expiresAt: formState.expiresAt ? formState.expiresAt.toISOString() : null,
  });
}

function syncBaseline() {
  baseline = serializeState();
}

function markClean() {
  baseline = null;
}

function onBeforeClose(): Promise<boolean> {
  if (baseline === null) return Promise.resolve(true);
  if (serializeState() === baseline) return Promise.resolve(true);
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

    try {
      // proto Timestamp 只接受 RFC3339；DatePicker 值为 dayjs，需显式转 ISO 串
      const expiresAt = formState.expiresAt
        ? formState.expiresAt.toISOString()
        : undefined;

      if (data.value?.create) {
        const resp = await createAccessKey({
          name: formState.name,
          expiresAt,
        });
        notification.success({
          message: $t('ui.notification.create_success'),
        });
        markClean();
        if (resp.secret) {
          // 一次性 Secret 展示：Modal teleport 到 body，抽屉关闭后仍可见
          createdSecret.value = resp.secret;
          secretVisible.value = true;
        }
        drawerApi.close();
      } else {
        await updateAccessKey({
          id: data.value?.row?.id,
          values: {
            name: formState.name,
            status: formState.status,
            expiresAt,
          },
        });
        notification.success({
          message: $t('ui.notification.update_success'),
        });
        markClean();
        drawerApi.close();
      }
    } catch (error) {
      console.error('Failed to save access key:', error);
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
        formState.status = row.status ?? 'ON';
        formState.expiresAt = row.expiresAt ? dayjs(row.expiresAt) : undefined;
      } else {
        formState.name = '';
        formState.status = 'ON';
        formState.expiresAt = undefined;
      }

      syncBaseline();
      setLoading(false);
    }
  },
});

async function copySecret() {
  try {
    await navigator.clipboard.writeText(createdSecret.value);
    notification.success({ message: $t('page.accessKey.secretCopied') });
  } catch (err: unknown) {
    console.error('copy secret failed:', err);
  }
}

function closeSecretModal() {
  secretVisible.value = false;
  createdSecret.value = '';
}

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer :title="getTitle" class="w-[560px]">
    <Form ref="formRef" :model="formState" :rules="rules" layout="vertical">
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
      >
        <FormItem :label="$t('page.accessKey.name')" name="name">
          <Input
            v-model:value="formState.name"
            :placeholder="$t('ui.placeholder.input')"
            allow-clear
          />
        </FormItem>

        <FormItem
          v-if="!data?.create"
          :label="$t('page.accessKey.status')"
          name="status"
        >
          <RadioGroup
            v-model:value="formState.status"
            option-type="button"
            button-style="solid"
            :options="statusOptions"
          />
        </FormItem>

        <FormItem
          :label="$t('page.accessKey.expiresAt')"
          name="expiresAt"
          :extra="$t('page.accessKey.expiresAtHint')"
          class="!mb-0"
        >
          <DatePicker
            v-model:value="formState.expiresAt"
            show-time
            class="w-full"
            :placeholder="$t('ui.placeholder.select')"
          />
        </FormItem>
      </div>
    </Form>
  </Drawer>

  <Modal
    :open="secretVisible"
    :title="$t('page.accessKey.secretDialogTitle')"
    :mask-closable="false"
    width="660px"
    @cancel="closeSecretModal"
  >
    <template #footer>
      <Button type="primary" @click="closeSecretModal">
        {{ $t('common.confirm') }}
      </Button>
    </template>
    <div class="space-y-3">
      <Alert
        type="warning"
        show-icon
        :message="$t('page.accessKey.secretDialogHint')"
      />
      <div
        class="flex items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50 px-3.5 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
      >
        <code
          class="min-w-0 flex-1 select-all overflow-x-auto whitespace-nowrap font-mono text-xs text-slate-800 dark:text-slate-100"
        >
          {{ createdSecret }}
        </code>
        <Button size="small" class="shrink-0" @click="copySecret">
          <template #icon>
            <LucideCopy class="h-3.5 w-3.5" />
          </template>
          {{ $t('page.accessKey.copy') }}
        </Button>
      </div>
    </div>
  </Modal>
</template>
