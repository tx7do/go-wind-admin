<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: '640px' } }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <div class="space-y-4">
        <!-- 策略规则 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ElFormItem :label="$t('pages.login_policy.type')" prop="type">
              <ElRadioGroup v-model="formData.type">
                <ElRadioButton
                  v-for="item in loginPolicyTypeList"
                  :key="item.value"
                  :value="item.value"
                >
                  {{ item.label }}
                </ElRadioButton>
              </ElRadioGroup>
            </ElFormItem>

            <ElFormItem :label="$t('pages.login_policy.method')" prop="method">
              <ElSelect
                v-model="formData.method"
                :placeholder="$t('common.placeholder.select')"
                filterable
                clearable
                style="width: 100%"
              >
                <ElOption
                  v-for="item in loginPolicyMethodList"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </ElSelect>
            </ElFormItem>

            <ElFormItem :label="$t('pages.login_policy.value')" prop="value">
              <ElInput
                v-model="formData.value"
                class="font-mono"
                :placeholder="$t('common.placeholder.input')"
                clearable
              />
            </ElFormItem>

            <!-- proto 中 target_id 是 uint32（目标用户ID）；IP/地区类策略应留空，限制内容填"策略值" -->
            <ElFormItem :label="$t('pages.login_policy.targetId')" prop="targetId">
              <ElInputNumber
                v-model="formData.targetId"
                :min="0"
                :precision="0"
                :placeholder="$t('common.placeholder.input')"
                style="width: 100%"
              />
            </ElFormItem>
          </div>
        </div>

        <!-- 原因说明 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <ElFormItem :label="$t('pages.login_policy.reason')" prop="reason" class="!mb-0">
            <ElInput
              v-model="formData.reason"
              type="textarea"
              :rows="3"
              clearable
              :placeholder="$t('common.placeholder.input')"
            />
          </ElFormItem>
        </div>
      </div>
    </ElForm>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import { ElMessage } from "element-plus";

import {
  loginPolicyMethodList,
  loginPolicyTypeList,
  useCreateLoginPolicy,
  useUpdateLoginPolicy,
} from "@/api/composables";
import { $t } from "@go-wind/admin-element";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createLoginPolicy } = useCreateLoginPolicy();
const { mutateAsync: updateLoginPolicy } = useUpdateLoginPolicy();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<string>();
const formRef = ref();

// 表单数据
const formData = reactive<{
  targetId: number | undefined;
  type: string;
  method: string;
  value: string;
  reason: string;
}>({
  targetId: undefined,
  type: "",
  method: "",
  value: "",
  reason: "",
});

// 表单验证规则
const formRules = {
  type: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
  method: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
  value: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
};

// 标题
const title = computed(() =>
  isCreate.value ? $t("pages.login_policy.button.create") : $t("pages.login_policy.button.update")
);

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const guard = useDrawerCloseGuard(() => ({ ...formData }));

// 打开抽屉
function open(row?: any) {
  visible.value = true;

  if (row) {
    // 编辑模式
    isCreate.value = false;
    currentId.value = row.id;
    // 仅回填表单声明的字段，避免把 id/createdAt 等不可变字段灌入 formData
    formData.targetId =
      row.targetId !== undefined && row.targetId !== null && row.targetId !== ""
        ? Number(row.targetId)
        : undefined;
    formData.type = row.type ?? "";
    formData.method = row.method ?? "";
    formData.value = row.value ?? "";
    formData.reason = row.reason ?? "";
  } else {
    // 创建模式
    isCreate.value = true;
    currentId.value = undefined;
    resetForm();
  }

  // 填充完成后记录基线快照（回填不算脏）
  guard.syncBaseline();
}

// 关闭抽屉
function handleClose() {
  visible.value = false;
  resetForm();
}

// 重置表单
function resetForm() {
  formData.targetId = undefined;
  formData.type = "";
  formData.method = "";
  formData.value = "";
  formData.reason = "";

  formRef.value?.clearValidate();
}

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    // 标注为索引签名类型使 targetId 可 delete（表单字段类型上非可选）
    const values: Record<string, any> = { ...formData };

    // proto target_id 是 uint32：空串/undefined/null 会触发 protojson 400，留空不传
    if (values.targetId === undefined || values.targetId === null) {
      delete values.targetId;
    }

    if (isCreate.value) {
      await createLoginPolicy(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateLoginPolicy({ id: currentId.value!, values });
      ElMessage.success($t("common.notification.updateSuccess"));
    }

    emit("success");
    handleClose();
  } catch (error) {
    if (error !== false) {
      // 不是验证错误
      console.error("保存登录策略失败", error);
      ElMessage.error(
        isCreate.value
          ? $t("common.notification.createFailed")
          : $t("common.notification.updateFailed")
      );
    }
  } finally {
    submitLoading.value = false;
  }
}

// ProModal 关闭时自动重置表单
watch(visible, (val) => {
  if (!val) resetForm();
});

// 暴露方法给父组件
defineExpose({
  open,
});
</script>

<style lang="scss" scoped>
.drawer-form {
  padding-right: 10px;
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
