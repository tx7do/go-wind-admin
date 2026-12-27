<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: '600px' } }"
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
        <!-- 基本信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ElFormItem :label="$t('pages.language.languageName')" prop="languageName">
              <ElInput
                v-model="formData.languageName"
                :placeholder="$t('common.placeholder.input')"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.language.languageCode')" prop="languageCode">
              <ElInput
                v-model="formData.languageCode"
                class="font-mono"
                :placeholder="$t('common.placeholder.input')"
                clearable
              />
            </ElFormItem>

            <ElFormItem
              :label="$t('pages.language.nativeName')"
              prop="nativeName"
              class="md:!mb-0"
            >
              <ElInput
                v-model="formData.nativeName"
                :placeholder="$t('common.placeholder.input')"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="$t('common.table.sortOrder')" prop="sortOrder" class="!mb-0">
              <ElInputNumber
                v-model="formData.sortOrder"
                :min="0"
                :precision="0"
                :placeholder="$t('common.placeholder.input')"
                style="width: 100%"
              />
            </ElFormItem>
          </div>
        </div>

        <!-- 状态设置 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ElFormItem :label="$t('pages.language.isEnabled')" prop="isEnabled" class="md:!mb-0">
              <ElSwitch
                v-model="formData.isEnabled"
                :active-text="$t('common.status.enabled')"
                :inactive-text="$t('common.status.disabled')"
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.language.isDefault')" prop="isDefault" class="!mb-0">
              <ElSwitch
                v-model="formData.isDefault"
                :active-text="$t('common.status.enabled')"
                :inactive-text="$t('common.status.disabled')"
              />
            </ElFormItem>
          </div>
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

import { useCreateLanguage, useUpdateLanguage } from "@/api/composables";
import { $t } from "@go-wind/admin-element";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createLanguage } = useCreateLanguage();
const { mutateAsync: updateLanguage } = useUpdateLanguage();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<string>();
const formRef = ref();

// 表单数据
const formData = reactive({
  languageName: "",
  languageCode: "",
  nativeName: "",
  sortOrder: 1,
  isEnabled: true,
  isDefault: false,
});

// 表单验证规则
const formRules = {
  languageName: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  languageCode: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  nativeName: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
};

// 标题
const title = computed(() =>
  isCreate.value ? $t("pages.language.button.create") : $t("pages.language.button.update")
);

// 打开抽屉
// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open(row?: any) {
  visible.value = true;

  if (row) {
    // 编辑模式
    isCreate.value = false;
    currentId.value = row.id;
    // 仅回填表单声明的字段，避免把 id/createdAt 等不可变字段灌入 formData
    formData.languageName = row.languageName ?? "";
    formData.languageCode = row.languageCode ?? "";
    formData.nativeName = row.nativeName ?? "";
    formData.sortOrder = row.sortOrder ?? 1;
    formData.isEnabled = row.isEnabled ?? true;
    formData.isDefault = row.isDefault ?? false;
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
  formData.languageName = "";
  formData.languageCode = "";
  formData.nativeName = "";
  formData.sortOrder = 1;
  formData.isEnabled = true;
  formData.isDefault = false;

  formRef.value?.clearValidate();
}

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const values = { ...formData };

    if (isCreate.value) {
      await createLanguage(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateLanguage({ id: currentId.value!, values });
      ElMessage.success($t("common.notification.updateSuccess"));
    }

    emit("success");
    handleClose();
  } catch (error) {
    if (error !== false) {
      // 不是验证错误
      console.error(error);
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
