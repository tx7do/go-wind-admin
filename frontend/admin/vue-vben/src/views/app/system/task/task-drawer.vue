<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message, Modal, notification } from 'ant-design-vue';

import {
  enableBoolList,
  fetchListTaskTypeNames,
  taskTypeList,
  useCreateTask,
  useUpdateTask,
} from '#/api';

import JsonHighlight from './json-highlight.vue';
import { describeCronSpec } from './task-format';

const { mutateAsync: createTask } = useCreateTask();
const { mutateAsync: updateTask } = useUpdateTask();

const data = ref<Record<string, any>>();
const formRef = ref();
const typeNameOptions = ref<{ label: string; value: string }[]>([]);
const typeNameLoading = ref(false);

const form = reactive({
  name: '',
  enable: true,
  type: 'PERIODIC',
  typeName: undefined as string | undefined,
  cronSpec: '',
  taskPayload: '',
  remark: '',
  taskOptions: {
    maxRetry: 3 as number | undefined,
    timeout: undefined as number | undefined,
    deadline: undefined as string | undefined,
    processIn: undefined as string | undefined,
    processAt: undefined as string | undefined,
  },
});

let baselineSnapshot: null | string = null;

function syncBaseline() {
  baselineSnapshot = JSON.stringify(form);
}

function markClean() {
  baselineSnapshot = null;
}

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.task.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.task.moduleName') }),
);

const cronDesc = computed(() => describeCronSpec(form.cronSpec));

const hasPayload = computed(() => Boolean(form.taskPayload?.trim()));

async function loadTypeNames() {
  typeNameLoading.value = true;
  try {
    const result = await fetchListTaskTypeNames();
    const names = result?.typeNames || [];
    typeNameOptions.value = names.map((item: string) => ({
      label: item,
      value: item,
    }));
  } catch (error) {
    console.error('Failed to fetch task type names:', error);
    typeNameOptions.value = [];
  } finally {
    typeNameLoading.value = false;
  }
}

function resetForm(row?: any) {
  const taskOptions = row?.taskOptions || {};
  form.name = row?.name || '';
  form.enable = row?.enable ?? true;
  form.type = row?.type || 'PERIODIC';
  form.typeName = row?.typeName || undefined;
  form.cronSpec = row?.cronSpec || '';
  form.taskPayload = row?.taskPayload || '';
  form.remark = row?.remark || '';
  form.taskOptions = {
    maxRetry: taskOptions.maxRetry ?? 3,
    timeout: taskOptions.timeout,
    deadline: taskOptions.deadline || undefined,
    processIn: taskOptions.processIn || undefined,
    processAt: taskOptions.processAt || undefined,
  };
}

function handleFormatPayload() {
  const raw = form.taskPayload;
  if (!raw || !raw.trim()) return;
  try {
    form.taskPayload = JSON.stringify(JSON.parse(raw), null, 2);
  } catch (error) {
    console.warn('Failed to format invalid task payload JSON:', error);
    message.warning($t('page.task.invalidJsonPayload'));
  }
}

function filterOption(input: string, option: any) {
  return String(option?.label ?? '')
    .toLowerCase()
    .includes(input.toLowerCase());
}

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
async function onBeforeClose(): Promise<boolean> {
  if (baselineSnapshot === null) return true;
  if (JSON.stringify(form) === baselineSnapshot) return true;
  return new Promise<boolean>((resolve) => {
    Modal.confirm({
      title: $t('ui.drawer.unsavedMessage'),
      okText: $t('ui.drawer.discardButton'),
      cancelText: $t('common.cancel'),
      onOk: () => {
        markClean();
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
    } catch (error) {
      console.warn('Task form validation failed:', error);
      return;
    }

    setLoading(true);

    const payload = {
      name: form.name || '',
      type: form.type,
      typeName: form.typeName,
      taskPayload: form.taskPayload || '',
      cronSpec: form.cronSpec || '',
      enable: form.enable ?? true,
      remark: form.remark || '',
      taskOptions: {
        maxRetry: form.taskOptions.maxRetry ?? 3,
        timeout: form.taskOptions.timeout,
        deadline: form.taskOptions.deadline,
        processIn: form.taskOptions.processIn,
        processAt: form.taskOptions.processAt,
      },
    };

    try {
      await (data.value?.create
        ? createTask(payload)
        : updateTask({ id: data.value?.row?.id, values: payload }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      markClean();
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save task:', error);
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
      formRef.value?.clearValidate?.();
      resetForm(data.value?.create ? undefined : data.value?.row);
      syncBaseline();
      setLoading(false);
      await loadTypeNames();
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer class="w-[740px]" :title="getTitle">
    <a-form ref="formRef" layout="vertical" :model="form">
      <div class="space-y-4">
        <!-- 基本信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <a-form-item :label="$t('page.task.name')" name="name">
              <a-input
                v-model:value="form.name"
                :placeholder="$t('page.task.namePlaceholder')"
                allow-clear
                :maxlength="100"
              />
            </a-form-item>

            <a-form-item
              :label="$t('page.task.enable')"
              name="enable"
              :rules="[{ required: true }]"
            >
              <a-radio-group
                v-model:value="form.enable"
                option-type="button"
                button-style="solid"
                :options="enableBoolList"
              />
            </a-form-item>

            <a-form-item
              :label="$t('page.task.type')"
              name="type"
              :rules="[
                { required: true, message: $t('ui.formRules.selectRequired') },
              ]"
            >
              <a-select
                v-model:value="form.type"
                :placeholder="$t('ui.placeholder.select')"
                :options="taskTypeList"
                :filter-option="filterOption"
                allow-clear
                show-search
              />
            </a-form-item>

            <a-form-item
              :label="$t('page.task.typeName')"
              name="typeName"
              :rules="[{ required: true, message: $t('ui.formRules.required') }]"
            >
              <a-select
                v-model:value="form.typeName"
                class="font-mono"
                :loading="typeNameLoading"
                :placeholder="$t('ui.placeholder.select')"
                :options="typeNameOptions"
                :filter-option="filterOption"
                allow-clear
                show-search
              />
            </a-form-item>
          </div>
        </div>

        <!-- 调度与重试 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <a-form-item
              v-if="form.type === 'PERIODIC'"
              :label="$t('page.task.cronSpec')"
              name="cronSpec"
            >
              <a-input
                v-model:value="form.cronSpec"
                class="font-mono"
                :placeholder="$t('ui.placeholder.input')"
                allow-clear
              />
              <div
                v-if="cronDesc"
                class="mt-1 text-xs text-slate-500 dark:text-slate-400"
              >
                {{ cronDesc }}
              </div>
            </a-form-item>

            <a-form-item
              :label="$t('page.task.taskOptionsMaxRetry')"
              :name="['taskOptions', 'maxRetry']"
            >
              <a-input-number
                v-model:value="form.taskOptions.maxRetry"
                class="w-full"
                :min="0"
                :precision="0"
                :placeholder="$t('ui.placeholder.input')"
              />
            </a-form-item>

            <a-form-item
              v-if="['DELAY', 'WAIT_RESULT'].includes(form.type)"
              :label="$t('page.task.taskOptionsTimeout')"
              :name="['taskOptions', 'timeout']"
            >
              <a-input-number
                v-model:value="form.taskOptions.timeout"
                class="w-full"
                :min="0"
                :precision="0"
                :placeholder="$t('ui.placeholder.input')"
              />
            </a-form-item>

            <template v-if="form.type === 'DELAY'">
              <a-form-item
                :label="$t('page.task.taskOptionsDeadline')"
                :name="['taskOptions', 'deadline']"
              >
                <a-date-picker
                  v-model:value="form.taskOptions.deadline"
                  class="w-full"
                  show-time
                  allow-clear
                  value-format="YYYY-MM-DDTHH:mm:ss[Z]"
                  :placeholder="$t('ui.placeholder.select')"
                />
              </a-form-item>

              <a-form-item
                :label="$t('page.task.taskOptionsProcessIn')"
                :name="['taskOptions', 'processIn']"
              >
                <a-date-picker
                  v-model:value="form.taskOptions.processIn"
                  class="w-full"
                  show-time
                  allow-clear
                  value-format="YYYY-MM-DDTHH:mm:ss[Z]"
                  :placeholder="$t('ui.placeholder.select')"
                />
              </a-form-item>

              <a-form-item
                :label="$t('page.task.taskOptionsProcessAt')"
                :name="['taskOptions', 'processAt']"
              >
                <a-date-picker
                  v-model:value="form.taskOptions.processAt"
                  class="w-full"
                  show-time
                  allow-clear
                  value-format="YYYY-MM-DDTHH:mm:ss[Z]"
                  :placeholder="$t('ui.placeholder.select')"
                />
              </a-form-item>
            </template>
          </div>
        </div>

        <!-- 任务载荷与备注 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <a-form-item name="taskPayload">
            <template #label>
              <span class="inline-flex items-center gap-2">
                <span>{{ $t('page.task.taskPayload') }}</span>
                <a-button
                  type="link"
                  size="small"
                  class="!h-auto !p-0 text-xs"
                  @click="handleFormatPayload"
                >
                  {{ $t('page.task.formatJson') }}
                </a-button>
              </span>
            </template>
            <a-textarea
              v-model:value="form.taskPayload"
              class="font-mono text-xs"
              :rows="4"
              allow-clear
              :placeholder="$t('ui.placeholder.input')"
            />
          </a-form-item>

          <div
            v-if="hasPayload"
            class="-mt-2 mb-4 rounded-md border border-slate-200/80 bg-white/80 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]"
          >
            <div class="mb-1 text-[11px] text-slate-400">{{ $t('page.task.preview') }}</div>
            <JsonHighlight
              :value="form.taskPayload"
              class-name="m-0 max-h-40 overflow-auto whitespace-pre-wrap break-all font-mono text-xs leading-relaxed"
            />
          </div>

          <a-form-item
            class="!mb-0"
            :label="$t('ui.table.remark')"
            name="remark"
          >
            <a-textarea
              v-model:value="form.remark"
              :rows="2"
              allow-clear
              :placeholder="$t('ui.placeholder.input')"
            />
          </a-form-item>
        </div>
      </div>
    </a-form>
  </Drawer>
</template>
