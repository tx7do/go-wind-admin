<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { notification, Tag } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  planQuotaTypeList,
  planVersionToColor,
  planVersionToName,
  useCreatePlanQuota,
  useUpdatePlanQuota,
} from '#/api';
import { usePlanViewStore } from '#/views/app/tenant/plan/plan-view.state';

const STORAGE_PRESETS = [
  { label: '1 GB', value: 1024 ** 3 },
  { label: '10 GB', value: 10 * 1024 ** 3 },
  { label: '100 GB', value: 100 * 1024 ** 3 },
  { label: '1 TB', value: 1024 ** 4 },
];

/** 将字节配额格式化为易读单位 */
function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return String(bytes);
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(units.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  const val = bytes / Math.pow(1024, i);
  return `${val % 1 === 0 ? val : val.toFixed(2)} ${units[i]}`;
}

const { mutateAsync: createPlanQuota } = useCreatePlanQuota();
const { mutateAsync: updatePlanQuota } = useUpdatePlanQuota();
const planViewStore = usePlanViewStore();

const data = ref<Record<string, any>>();
const selectedQuotaType = ref<string | undefined>(undefined);
const currentQuotaValue = ref<number | undefined>(undefined);

const currentPlan = computed(() => planViewStore.currentPlan);

const filteredQuotaTypeOptions = computed(() =>
  planQuotaTypeList.value.filter((item) => item.value !== 'PLAN_QUOTA_TYPE_UNSPECIFIED'),
);

const valueHint = computed(() => {
  const qt = selectedQuotaType.value;
  if (!qt) return null;
  if (qt === 'STORAGE') {
    const val = currentQuotaValue.value;
    return val !== undefined && Number.isFinite(val) && val >= 0
      ? `= ${formatBytes(val)}（${val.toLocaleString()} Bytes）`
      : $t('page.plan.quotaUnitBytes');
  }
  if (qt === 'USER_LIMIT') return $t('page.plan.quotaUnitUsers');
  if (qt === 'API_CALL') return $t('page.plan.quotaUnitCalls');
  if (qt === 'AI_TOKENS') return $t('page.plan.quotaUnitTokens');
  return null;
});

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.plan.planQuota') })
    : $t('ui.modal.update', { moduleName: $t('page.plan.planQuota') }),
);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  layout: 'vertical',
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'Select',
      fieldName: 'quotaType',
      label: $t('page.plan.quotaType'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: filteredQuotaTypeOptions,
        filterOption: (input: string, option: any) =>
          (option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
        onChange: (val: string | undefined) => {
          selectedQuotaType.value = val;
        },
      },
      rules: 'selectRequired',
    },
    {
      component: 'InputNumber',
      fieldName: 'quotaValue',
      label: $t('page.plan.quotaValue'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        min: 0,
        precision: 0,
        class: 'w-full font-mono tabular-nums',
        onChange: (val: number | null) => {
          currentQuotaValue.value = typeof val === 'number' ? val : undefined;
        },
      },
      rules: 'required',
    },
  ],
});

function applyPreset(val: number) {
  currentQuotaValue.value = val;
  baseFormApi.setValues({ quotaValue: val });
}

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const closeGuard = useFormCloseGuard(baseFormApi);

const [Drawer, drawerApi] = useVbenDrawer({
  onBeforeClose: () => closeGuard.onBeforeClose(),
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }

    setLoading(true);

    const values = await baseFormApi.getValues();
    const payload = {
      ...values,
      planId: planViewStore.currentPlanId,
    };

    try {
      await (data.value?.create
        ? createPlanQuota(payload)
        : updatePlanQuota({ id: data.value?.row?.id, values: payload }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      closeGuard.markClean();
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save plan quota:', error);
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

      if (data.value?.row === undefined) {
        await baseFormApi.resetForm();
        selectedQuotaType.value = undefined;
        currentQuotaValue.value = undefined;
      } else {
        const row = data.value.row;
        const nextVal =
          row.quotaValue !== undefined && row.quotaValue !== null
            ? Number(row.quotaValue)
            : undefined;
        selectedQuotaType.value =
          row.quotaType && row.quotaType !== 'PLAN_QUOTA_TYPE_UNSPECIFIED'
            ? row.quotaType
            : undefined;
        currentQuotaValue.value = Number.isFinite(nextVal) ? nextVal : undefined;
        await baseFormApi.setValues({
          quotaType: selectedQuotaType.value,
          quotaValue: currentQuotaValue.value,
        });
      }
      await closeGuard.syncBaseline();
      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer :title="getTitle" class="w-full max-w-[560px]">
    <div class="space-y-4">
      <!-- 所属套餐上下文栏 -->
      <div
        class="flex items-center justify-between rounded-lg border border-slate-200 bg-slate-50/70 px-4 py-3 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <span class="text-xs font-medium text-slate-500 dark:text-slate-400">
          {{ $t('page.plan.plan') }}
        </span>
        <div class="flex items-center gap-2">
          <span class="text-sm font-semibold text-slate-900 dark:text-slate-100">
            {{
              currentPlan?.name ??
                (planViewStore.currentPlanId ? `#${planViewStore.currentPlanId}` : '-')
            }}
          </span>
          <Tag
            v-if="currentPlan?.version"
            :color="planVersionToColor(currentPlan.version)"
            class="m-0"
          >
            {{ planVersionToName(currentPlan.version) }}
          </Tag>
        </div>
      </div>

      <!-- 配额配置卡片 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <BaseForm class="mx-0" />

        <div
          v-if="valueHint"
          class="mt-1 font-mono text-xs tabular-nums text-slate-500 dark:text-slate-400"
        >
          {{ valueHint }}
        </div>

        <div v-if="selectedQuotaType === 'STORAGE'" class="mt-2.5 flex flex-wrap gap-1.5">
          <button
            v-for="preset in STORAGE_PRESETS"
            :key="preset.label"
            type="button"
            class="cursor-pointer rounded-md border px-2.5 py-1 font-mono text-xs transition-colors"
            :class="
              currentQuotaValue === preset.value
                ? 'border-blue-500/60 bg-blue-500/15 font-medium text-blue-600 dark:text-blue-300'
                : 'border-slate-200 bg-white text-slate-600 hover:border-blue-400 hover:text-blue-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300 dark:hover:border-blue-500/60 dark:hover:text-blue-300'
            "
            @click="applyPreset(preset.value)"
          >
            {{ preset.label }}
          </button>
        </div>
      </div>
    </div>
  </Drawer>
</template>
