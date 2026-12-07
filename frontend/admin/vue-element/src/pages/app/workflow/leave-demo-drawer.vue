<template>
  <ProModal
    v-model:visible="visible"
    :title="t('pages.leave_demo.applyTitle')"
    :config="{ component: 'drawer', drawer: { size: '480px' } }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-width="90px"
      class="drawer-form"
    >
      <ElFormItem :label="t('pages.leave_demo.leaveTypeLabel')" prop="leaveType">
        <ElSelect v-model="formData.leaveType" style="width: 100%">
          <ElOption
            v-for="lt in LEAVE_TYPES"
            :key="lt"
            :label="t(`pages.leave_demo.leaveType.${lt}`)"
            :value="lt"
          />
        </ElSelect>
      </ElFormItem>
      <ElFormItem :label="t('pages.leave_demo.startDate')" prop="startDate">
        <ElDatePicker
          v-model="formData.startDate"
          type="date"
          value-format="YYYY-MM-DDT00:00:00Z"
          :placeholder="t('pages.leave_demo.requiredDate')"
          style="width: 100%"
        />
      </ElFormItem>
      <ElFormItem :label="t('pages.leave_demo.endDate')" prop="endDate">
        <ElDatePicker
          v-model="formData.endDate"
          type="date"
          value-format="YYYY-MM-DDT00:00:00Z"
          :placeholder="t('pages.leave_demo.requiredDate')"
          style="width: 100%"
        />
      </ElFormItem>
      <ElFormItem :label="t('pages.leave_demo.daysPreview')">
        <span class="days-preview">{{ daysPreviewText }}</span>
      </ElFormItem>
      <ElFormItem :label="t('pages.leave_demo.reason')" prop="reason">
        <ElInput
          v-model="formData.reason"
          type="textarea"
          :rows="3"
          maxlength="512"
          show-word-limit
        />
      </ElFormItem>
    </ElForm>
    <template #footer>
      <ElButton @click="guard.requestClose(handleClose)">
        {{ $t("common.button.cancel") }}
      </ElButton>
      <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
        {{ t("pages.leave_demo.submit") }}
      </ElButton>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref } from "vue";
import {
  ElButton,
  ElDatePicker,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessage,
  ElOption,
  ElSelect,
} from "element-plus";
import dayjs from "dayjs";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import { useI18n } from "@go-wind/admin-element";
import { applyLeave } from "@/api/composables";

/**
 * 请假申请抽屉（M4 工作流示例业务）。
 * days 不让用户填：服务端按起止日历日计算，前端只做预估展示。
 */
const emit = defineEmits<{
  success: [];
}>();

const { t } = useI18n();

const LEAVE_TYPES = ["PERSONAL", "ANNUAL", "SICK", "COMPENSATORY"] as const;

const visible = ref(false);
const submitLoading = ref(false);
const formRef = ref();

const formData = reactive({
  leaveType: "ANNUAL" as (typeof LEAVE_TYPES)[number],
  startDate: undefined as string | undefined,
  endDate: undefined as string | undefined,
  reason: "",
});

const formRules = {
  leaveType: [
    { required: true, message: t("pages.leave_demo.requiredDate"), trigger: "change" },
  ],
  startDate: [
    { required: true, message: t("pages.leave_demo.requiredDate"), trigger: "change" },
  ],
  endDate: [
    { required: true, message: t("pages.leave_demo.requiredDate"), trigger: "change" },
  ],
  reason: [
    { required: true, message: t("pages.leave_demo.requiredReason"), trigger: "blur" },
  ],
};

const daysPreviewText = computed(() => {
  const { startDate: s, endDate: e } = formData;
  if (!s || !e) return "-";
  const days = dayjs(e).startOf("day").diff(dayjs(s).startOf("day"), "day") + 1;
  if (days <= 0) return "-";
  return t("pages.leave_demo.daysValue", { days });
});

function resetForm() {
  formData.leaveType = "ANNUAL";
  formData.startDate = undefined;
  formData.endDate = undefined;
  formData.reason = "";
}

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open() {
  visible.value = true;
  resetForm();
  // 填充完成后记录基线快照（回填不算脏）
  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

async function handleSubmit() {
  if (!formRef.value) return;

  // 二段式校验：validate 失败 reject 的是字段错误对象，先单独校验、失败即返回
  const valid = await formRef.value.validate().then(
    () => true,
    () => false,
  );
  if (!valid) return;

  try {
    submitLoading.value = true;
    const resp = await applyLeave({
      leaveType: formData.leaveType,
      startDate: formData.startDate,
      endDate: formData.endDate,
      reason: formData.reason ?? "",
    });
    ElMessage.success(t("pages.leave_demo.applySuccess", { id: resp.instanceId ?? "" }));
    emit("success");
    handleClose();
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error("apply leave failed", error);
    ElMessage.error(error?.message || t("pages.leave_demo.applyFailed"));
  } finally {
    submitLoading.value = false;
  }
}

defineExpose({ open });
</script>

<style lang="scss" scoped>
.days-preview {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
</style>
