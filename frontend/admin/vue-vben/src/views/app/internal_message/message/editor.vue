<script lang="ts" setup>
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';

import {
  Alert as AAlert,
  Button as AButton,
  Card as ACard,
  Col as ACol,
  Form as AForm,
  FormItem as AFormItem,
  Input as AInput,
  Modal,
  notification,
  RadioButton as ARadioButton,
  RadioGroup as ARadioGroup,
  Row as ARow,
  Select as ASelect,
  Skeleton as ASkeleton,
  Space as ASpace,
} from 'ant-design-vue';

import { Editor, EditorType } from '#/adapter/component/Editor';
import {
  type internal_messageservicev1_SendMessageRequest as SendMessageRequest,
} from '#/api';
import {
  fetchGetInternalMessage,
  fetchListMessageCategories,
  fetchListUsers,
  internalMessageStatusList,
  internalMessageTypeList,
  PaginationQuery,
  useSendMessage,
  useUpdateInternalMessage,
} from '#/api';

const LIST_PATH = '/internal-message/messages';

const route = useRoute();
const router = useRouter();
const { mutateAsync: sendMessage } = useSendMessage();
const { mutateAsync: updateInternalMessage } = useUpdateInternalMessage();

const messageId = computed(() =>
  route.params.id ? String(route.params.id) : undefined,
);
const isCreate = computed(() => !messageId.value);

const formRef = ref();
const loading = ref(false);
const detailLoading = ref(false);
const dirty = ref(false);
const initializing = ref(true);

const categoryOptions = ref<{ label: string; value: string }[]>([]);
const userOptions = ref<{ label: string; value: string }[]>([]);

const formData = reactive({
  status: 'DRAFT',
  type: 'NOTIFICATION',
  categoryId: undefined as string | undefined,
  title: '',
  content: '',
  sendScope: 'ALL' as 'ALL' | 'USERS',
  targetUserIds: [] as string[],
});

const pageTitle = computed(() =>
  isCreate.value
    ? $t('page.internalMessage.drawer.create')
    : $t('page.internalMessage.drawer.update'),
);

const submitLabel = computed(() => {
  if (!isCreate.value) return $t('ui.button.ok');
  return formData.status === 'DRAFT'
    ? $t('page.internalMessage.saveDraft')
    : $t('page.internalMessage.sendNow');
});

const rules = computed(() => ({
  title: [{ required: true, message: $t('ui.placeholder.input') }],
  status: [{ required: true, message: $t('ui.placeholder.select') }],
  type: [{ required: true, message: $t('ui.placeholder.select') }],
  categoryId: [{ required: true, message: $t('ui.placeholder.select') }],
  targetUserIds:
    isCreate.value && formData.sendScope === 'USERS'
      ? [{ required: true, message: $t('page.internalMessage.requiredTargetUsers') }]
      : [],
}));

watch(
  formData,
  () => {
    if (!initializing.value) dirty.value = true;
  },
  { deep: true },
);

watch(
  () => formData.sendScope,
  (val) => {
    if (val === 'USERS') void loadUserOptions();
  },
);

async function loadCategories() {
  try {
    const result = await fetchListMessageCategories(
      new PaginationQuery({ formValues: { is_enabled: true } }),
    );
    categoryOptions.value = (result.items || []).map((c: any) => ({
      label: c.name || String(c.id),
      value: String(c.id),
    }));
  } catch (error) {
    console.error('Failed to load categories:', error);
  }
}

async function loadUserOptions() {
  if (userOptions.value.length > 0) return;
  try {
    const result = await fetchListUsers(new PaginationQuery({}));
    userOptions.value = (result.items || []).map((u: any) => ({
      label: u.nickname ? `${u.nickname} (${u.username})` : String(u.username),
      value: String(u.id),
    }));
  } catch (error) {
    console.error('Failed to load users:', error);
  }
}

async function loadDetail(id: string) {
  detailLoading.value = true;
  try {
    const row = await fetchGetInternalMessage({ id } as any);
    if (row) {
      formData.status = row.status ?? 'DRAFT';
      formData.type = row.type ?? 'NOTIFICATION';
      formData.categoryId =
        row.categoryId && String(row.categoryId) !== '0'
          ? String(row.categoryId)
          : undefined;
      formData.title = row.title ?? '';
      formData.content = row.content ?? '';
    }
  } catch (error) {
    console.error('Failed to load internal message detail:', error);
    notification.error({ message: $t('ui.notification.load_failed') });
  } finally {
    detailLoading.value = false;
  }
}

function handleBack() {
  if (!dirty.value) {
    void router.push(LIST_PATH);
    return;
  }
  Modal.confirm({
    title: $t('page.internalMessage.unsavedTitle'),
    content: $t('page.internalMessage.unsavedDesc'),
    okText: $t('page.internalMessage.leaveConfirm'),
    cancelText: $t('ui.button.cancel'),
    onOk: () => router.push(LIST_PATH),
  });
}

async function handleSubmit() {
  try {
    await formRef.value?.validate();
  } catch {
    // 表单校验失败，antd 已在表单项上标错
    return;
  }

  loading.value = true;
  try {
    if (isCreate.value) {
      const { sendScope, targetUserIds, ...rest } = formData;
      await sendMessage(
        (sendScope === 'USERS'
          ? { ...rest, targetUserIds }
          : { ...rest, targetAll: true }) as SendMessageRequest,
      );
      notification.success({ message: $t('ui.notification.create_success') });
    } else {
      const { sendScope: _s, targetUserIds: _u, ...editValues } = formData;
      await updateInternalMessage({ id: messageId.value!, values: editValues });
      notification.success({ message: $t('ui.notification.update_success') });
    }
    dirty.value = false;
    await router.push(LIST_PATH);
  } catch (error) {
    console.error('Failed to submit internal message:', error);
    notification.error({
      message: isCreate.value
        ? $t('ui.notification.create_failed')
        : $t('ui.notification.update_failed'),
    });
  } finally {
    loading.value = false;
  }
}

async function handleUploadImage(_file: File): Promise<string> {
  return '';
}

onMounted(async () => {
  await loadCategories();
  if (messageId.value) {
    await loadDetail(messageId.value);
  }
  initializing.value = false;
});
</script>

<template>
  <Page>
    <div class="flex flex-col gap-4">
      <ACard :body-style="{ padding: '12px 20px' }">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <ASpace :size="12">
            <AButton @click="handleBack">
              {{ $t('page.internalMessage.backToList') }}
            </AButton>
            <span class="text-base font-medium">{{ pageTitle }}</span>
          </ASpace>
          <ASpace :size="8">
            <AButton @click="handleBack">{{ $t('ui.button.cancel') }}</AButton>
            <AButton type="primary" :loading="loading" @click="handleSubmit">
              {{ submitLabel }}
            </AButton>
          </ASpace>
        </div>
      </ACard>

      <ACard v-if="detailLoading">
        <ASkeleton active :paragraph="{ rows: 8 }" />
      </ACard>

      <AForm
        v-else
        ref="formRef"
        :model="formData"
        :rules="rules"
        layout="vertical"
      >
        <ARow :gutter="[16, 16]">
          <ACol :xs="24" :lg="16">
            <ACard>
              <AFormItem :label="$t('page.internalMessage.title')" name="title">
                <AInput
                  v-model:value="formData.title"
                  size="large"
                  allow-clear
                  show-count
                  :maxlength="200"
                  :placeholder="$t('ui.placeholder.input')"
                />
              </AFormItem>

              <AFormItem
                :label="$t('page.internalMessage.content')"
                name="content"
                style="margin-bottom: 0"
              >
                <Editor
                  v-model="formData.content"
                  :editor-type="EditorType.RICH_TEXT"
                  :height="560"
                  :placeholder="$t('ui.editor.please_input_content')"
                  :upload-image="handleUploadImage"
                />
              </AFormItem>
            </ACard>
          </ACol>

          <ACol :xs="24" :lg="8">
            <ACard :title="$t('page.internalMessage.publishSettings')">
              <AFormItem
                :label="$t('page.internalMessage.status')"
                name="status"
              >
                <ASelect
                  v-model:value="formData.status"
                  :options="internalMessageStatusList"
                  :placeholder="$t('ui.placeholder.select')"
                  show-search
                  option-filter-prop="label"
                />
              </AFormItem>

              <AFormItem :label="$t('page.internalMessage.type')" name="type">
                <ASelect
                  v-model:value="formData.type"
                  :options="internalMessageTypeList"
                  :placeholder="$t('ui.placeholder.select')"
                  show-search
                  option-filter-prop="label"
                />
              </AFormItem>

              <AFormItem
                :label="$t('page.internalMessage.categoryId')"
                name="categoryId"
              >
                <ASelect
                  v-model:value="formData.categoryId"
                  :options="categoryOptions"
                  :placeholder="$t('ui.placeholder.select')"
                  allow-clear
                  show-search
                  option-filter-prop="label"
                />
              </AFormItem>

              <template v-if="isCreate">
                <AFormItem
                  :label="$t('page.internalMessage.sendScope')"
                  name="sendScope"
                >
                  <ARadioGroup
                    v-model:value="formData.sendScope"
                    button-style="solid"
                  >
                    <ARadioButton value="ALL">
                      {{ $t('page.internalMessage.sendScopeAll') }}
                    </ARadioButton>
                    <ARadioButton value="USERS">
                      {{ $t('page.internalMessage.sendScopeUsers') }}
                    </ARadioButton>
                  </ARadioGroup>
                </AFormItem>

                <AAlert
                  v-if="formData.sendScope === 'ALL' && formData.status !== 'DRAFT'"
                  type="warning"
                  show-icon
                  :message="$t('page.internalMessage.sendAllWarning')"
                  style="margin-bottom: 16px"
                />

                <AFormItem
                  v-if="formData.sendScope === 'USERS'"
                  :label="$t('page.internalMessage.targetUsers')"
                  name="targetUserIds"
                >
                  <ASelect
                    v-model:value="formData.targetUserIds"
                    mode="multiple"
                    :options="userOptions"
                    :placeholder="$t('ui.placeholder.select')"
                    allow-clear
                    show-search
                    option-filter-prop="label"
                  />
                </AFormItem>

                <div
                  class="mt-2 rounded-lg border border-slate-200 bg-slate-50/60 p-3 text-xs leading-5 text-slate-600 dark:border-[#263349] dark:bg-[#161f30]/60 dark:text-slate-300"
                >
                  <div class="mb-1 flex items-center justify-between">
                    <span class="font-medium text-slate-700 dark:text-slate-200">{{ $t('page.internalMessage.sendSummaryTitle') }}</span>
                    <span
                      class="rounded bg-blue-500/15 px-1.5 py-0.5 text-[11px] leading-4 text-blue-600 dark:text-blue-400"
                    >
                      {{ formData.status === 'DRAFT' ? $t('page.internalMessage.statusDraft') : $t('page.internalMessage.statusPublishNow') }}
                    </span>
                  </div>
                  <div>{{ $t('page.internalMessage.targetScopeLabel') }}{{ formData.sendScope === 'ALL' ? $t('page.internalMessage.scopeAll') : $t('page.internalMessage.scopeSelected') }}</div>
                  <div class="text-slate-400">
                    {{
                      formData.status === 'DRAFT'
                        ? $t('page.internalMessage.draftHint')
                        : $t('page.internalMessage.publishHint')
                    }}
                  </div>
                </div>
              </template>
            </ACard>
          </ACol>
        </ARow>
      </AForm>
    </div>
  </Page>
</template>
