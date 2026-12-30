<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: 560 } }"
    :close-guard="guard.allowClose"
  >
    <div class="space-y-4">
      <!-- 所属套餐上下文栏 -->
      <div
        class="flex items-center justify-between rounded-lg border border-slate-200 bg-slate-50/70 px-4 py-3 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <span class="text-xs font-medium text-slate-500 dark:text-slate-400">
          {{ $t("pages.plan.planId") }}
        </span>
        <div class="flex items-center gap-2">
          <span class="text-sm font-semibold text-slate-900 dark:text-slate-100">
            {{ currentPlan?.name ?? (parentPlanId ? `#${parentPlanId}` : "-") }}
          </span>
          <ElTag
            v-if="currentPlan?.version"
            size="small"
            round
            :type="planVersionToType(currentPlan.version)"
          >
            {{ planVersionToName(currentPlan.version) }}
          </ElTag>
        </div>
      </div>

      <!-- 配额配置卡片 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <ElForm ref="formRef" :model="formData" :rules="formRules" label-position="top">
          <ElFormItem :label="$t('pages.plan.quotaType')" prop="quotaType" required>
            <ElSelect
              v-model="formData.quotaType"
              :placeholder="$t('common.placeholder.select')"
              filterable
              clearable
              class="w-full"
            >
              <ElOption
                v-for="item in filteredQuotaTypeList"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
            </ElSelect>
          </ElFormItem>

          <ElFormItem :label="$t('pages.plan.quotaValue')" prop="quotaValue" class="!mb-0">
            <ElInputNumber
              v-model="formData.quotaValue"
              :min="0"
              :precision="0"
              controls-position="right"
              :placeholder="$t('common.placeholder.input')"
              class="!w-full [&_.el-input__inner]:!text-left [&_.el-input__inner]:!font-mono [&_.el-input__inner]:!tabular-nums"
            />
          </ElFormItem>
        </ElForm>

        <div
          v-if="valueHint"
          class="mt-2 font-mono text-xs tabular-nums text-slate-500 dark:text-slate-400"
        >
          {{ valueHint }}
        </div>

        <div v-if="formData.quotaType === 'STORAGE'" class="mt-2.5 flex flex-wrap gap-1.5">
          <button
            v-for="preset in STORAGE_PRESETS"
            :key="preset.label"
            type="button"
            class="cursor-pointer rounded-md border px-2.5 py-1 font-mono text-xs transition-colors"
            :class="
              formData.quotaValue === preset.value
                ? 'border-blue-500/60 bg-blue-500/15 font-medium text-blue-600 dark:text-blue-300'
                : 'border-slate-200 bg-white text-slate-600 hover:border-blue-400 hover:text-blue-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300 dark:hover:border-blue-500/60 dark:hover:text-blue-300'
            "
            @click="formData.quotaValue = preset.value"
          >
            {{ preset.label }}
          </button>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <ElButton @click="guard.requestClose(handleClose)">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="loading" @click="handleSubmit">
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from "vue";

import { ElButton, ElForm, ElFormItem, ElInputNumber, ElMessage, ElOption, ElSelect, ElTag } from "element-plus";
import type { FormInstance, FormRules } from "element-plus";

import {
  planQuotaTypeList,
  planVersionToName,
  planVersionToType,
  useCreatePlanQuota,
  useUpdatePlanQuota,
} from "@/api/composables";
import type { identityservicev1_PlanQuota as PlanQuota } from "@/api/generated/admin/service/v1";
import { $t } from "@go-wind/admin-element";
import { injectProModalApi } from "@/components/Pro";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import { usePlanViewStore } from "@/pages/app/tenant/plan/plan-view.state";

const STORAGE_PRESETS = [
  { label: "1 GB", value: 1024 ** 3 },
  { label: "10 GB", value: 10 * 1024 ** 3 },
  { label: "100 GB", value: 100 * 1024 ** 3 },
  { label: "1 TB", value: 1024 ** 4 },
];

/** 将字节配额格式化为易读单位 */
function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return String(bytes);
  if (bytes === 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  const i = Math.min(units.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  const val = bytes / Math.pow(1024, i);
  return `${val % 1 === 0 ? val : val.toFixed(2)} ${units[i]}`;
}

// 通过 inject 获取列表页传入的 modalApi
const modalApi = injectProModalApi();

// 主表选中套餐：从 store 读取
const planViewStore = usePlanViewStore();
const parentPlanId = computed(() => planViewStore.currentPlanId);
const currentPlan = computed(() => {
  const id = parentPlanId.value;
  if (!id) return null;
  return planViewStore.planList.items?.find((item) => String(item.id) === String(id)) ?? null;
});

// 过滤掉 UNSPECIFIED 占位项
const filteredQuotaTypeList = computed(() =>
  planQuotaTypeList.value.filter((item) => item.value !== "PLAN_QUOTA_TYPE_UNSPECIFIED")
);

// 直接读取响应式的 store.sharedData。
const data = computed(() => modalApi.store.sharedData as { create?: boolean; row?: PlanQuota });
const isCreate = computed(() => !!data.value.create);

const visible = computed({
  get: () => modalApi.store.isOpen,
  set: (v) => {
    if (!v) modalApi.close();
  },
});

const { mutateAsync: createPlanQuotaMut } = useCreatePlanQuota();
const { mutateAsync: updatePlanQuotaMut } = useUpdatePlanQuota();

// 加载状态
const loading = ref(false);

// 表单数据
const formData = ref<{
  quotaType: string | undefined;
  quotaValue: number | undefined;
}>({
  quotaType: undefined,
  quotaValue: undefined,
});

const formRef = ref<FormInstance>();

// 表单校验规则
const formRules: FormRules = {
  quotaType: [
    { required: true, message: $t("common.validation.selectRequired"), trigger: "change" },
  ],
};

// 动态单位换算提示
const valueHint = computed(() => {
  const qt = formData.value.quotaType;
  if (!qt) return null;
  if (qt === "STORAGE") {
    const val = formData.value.quotaValue;
    return val !== undefined && Number.isFinite(val) && val >= 0
      ? `= ${formatBytes(val)}（${val.toLocaleString()} Bytes）`
      : $t("pages.plan.quotaUnitBytes");
  }
  if (qt === "USER_LIMIT") return $t("pages.plan.quotaUnitUsers");
  if (qt === "API_CALL") return $t("pages.plan.quotaUnitCalls");
  if (qt === "AI_TOKENS") return $t("pages.plan.quotaUnitTokens");
  return null;
});

// 弹窗标题
const title = computed(() =>
  isCreate.value
    ? $t("common.modal.create", { moduleName: $t("pages.plan.quotaName") })
    : $t("common.modal.update", { moduleName: $t("pages.plan.quotaName") })
);

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const guard = useDrawerCloseGuard(() => ({ ...formData.value }));

watch(visible, (val) => {
  if (val) {
    if (!isCreate.value && data.value.row) {
      // 编辑模式
      const row = data.value.row;
      formData.value = {
        quotaType:
          row.quotaType && row.quotaType !== "PLAN_QUOTA_TYPE_UNSPECIFIED"
            ? row.quotaType
            : undefined,
        // uint64 经 protojson 是字符串，表单数值输入框需要数字
        quotaValue:
          row.quotaValue !== undefined && row.quotaValue !== null
            ? Number(row.quotaValue)
            : undefined,
      };
    } else {
      // 创建模式
      resetForm();
    }

    // 填充完成后记录基线快照（回填不算脏）
    guard.syncBaseline();
  } else {
    resetForm();
  }
});

// 重置表单
const resetForm = () => {
  formData.value = {
    quotaType: undefined,
    quotaValue: undefined,
  };
  formRef.value?.clearValidate();
};

// 关闭弹窗
const handleClose = () => {
  modalApi.close();
  resetForm();
};

// 提交表单
const handleSubmit = async () => {
  try {
    loading.value = true;

    if (!formRef.value) return;
    await formRef.value.validate();

    const planId = parentPlanId.value;
    if (!planId) {
      ElMessage.error($t("common.notification.update_failed"));
      return;
    }

    const quotaValue = formData.value.quotaValue ?? 0;

    if (isCreate.value) {
      await createPlanQuotaMut({
        planId,
        quotaType: formData.value.quotaType!,
        quotaValue,
      });
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      if (!data.value.row?.id) {
        ElMessage.error($t("common.notification.update_failed"));
        return;
      }
      await updatePlanQuotaMut({
        id: data.value.row!.id,
        values: {
          planId,
          quotaType: formData.value.quotaType!,
          quotaValue,
        },
      });
      ElMessage.success($t("common.notification.update_success"));
    }

    modalApi.close();
  } catch (error) {
    console.error("Submit error:", error);
  } finally {
    loading.value = false;
  }
};
</script>
