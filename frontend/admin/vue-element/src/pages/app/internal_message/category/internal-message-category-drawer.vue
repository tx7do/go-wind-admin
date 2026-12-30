<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: '560px' } }"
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
        <!-- 卡片 1：{{ $t("pages.internal_message_category.sectionBasicInfo") }} -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.internal_message_category.sectionBasicInfo") }}
          </div>

          <ElFormItem :label="$t('pages.internal_message_category.name')" prop="name">
            <ElInput
              v-model="formData.name"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.internal_message_category.code')" prop="code">
            <ElInput
              v-model="formData.code"
              class="font-mono"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>

          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ElFormItem :label="$t('common.table.sortOrder')" prop="sortOrder" class="!mb-0">
              <ElInputNumber
                v-model="formData.sortOrder"
                :min="0"
                :max="9999"
                :precision="0"
                controls-position="right"
                class="w-full font-mono tabular-nums"
                style="width: 100%"
              />
            </ElFormItem>

            <ElFormItem :label="$t('common.table.status')" prop="isEnabled" class="!mb-0">
              <div
                class="inline-flex rounded-md border border-slate-200 bg-slate-100/80 p-0.5 dark:border-[#2a394f] dark:bg-[#0b1220]"
              >
                <button
                  v-for="opt in enabledOptions"
                  :key="String(opt.value)"
                  type="button"
                  class="cursor-pointer rounded px-3 py-1 text-xs font-medium transition-colors"
                  :class="
                    formData.isEnabled === opt.value
                      ? 'bg-white text-slate-900 shadow-sm dark:bg-[#1e2c44] dark:text-slate-100'
                      : 'text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200'
                  "
                  @click="formData.isEnabled = opt.value"
                >
                  {{ opt.label }}
                </button>
              </div>
            </ElFormItem>
          </div>
        </div>

        <!-- 卡片 2：{{ $t("pages.internal_message_category.sectionRemark") }} -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.internal_message_category.sectionRemark") }}
          </div>

          <ElFormItem :label="$t('common.table.remark')" prop="remark" class="!mb-0">
            <ElInput
              v-model="formData.remark"
              type="textarea"
              :placeholder="$t('common.placeholder.input')"
              :rows="2"
              clearable
            />
          </ElFormItem>
        </div>
      </div>
    </ElForm>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="loading" @click="handleSubmit">
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import { ref, reactive, computed, watch } from "vue";

import { useCreateMessageCategory, useUpdateMessageCategory } from "@/api/composables";
import { $t } from "@go-wind/admin-element";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits(["success"]);

const { mutateAsync: createMessageCategory } = useCreateMessageCategory();
const { mutateAsync: updateMessageCategory } = useUpdateMessageCategory();

const visible = ref(false);
const loading = ref(false);
const formRef = ref<FormInstance>();
const isCreate = ref(true);
const currentId = ref<string | undefined>();

const enabledOptions = computed(() => [
  { label: $t("common.switch.active"), value: true },
  { label: $t("common.switch.inactive"), value: false },
]);

// 表单数据
const formData = reactive({
  name: "",
  code: "",
  sortOrder: 1,
  isEnabled: true,
  remark: "",
});

// 表单验证规则
const formRules: FormRules = {
  name: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  code: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  isEnabled: [
    { required: true, message: $t("common.validation.selectRequired"), trigger: "change" },
  ],
};

// 标题
const title = computed(() =>
  isCreate.value
    ? $t("common.modal.create", { moduleName: $t("pages.internal_message_category.moduleName") })
    : $t("common.modal.update", { moduleName: $t("pages.internal_message_category.moduleName") })
);

// 重置表单
function resetForm() {
  formData.name = "";
  formData.code = "";
  formData.sortOrder = 1;
  formData.isEnabled = true;
  formData.remark = "";
  formRef.value?.clearValidate();
}

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const guard = useDrawerCloseGuard(() => ({ ...formData }));

// 打开抽屉
function open(row?: any) {
  visible.value = true;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    // 仅回填表单声明的字段，避免把 id/createdAt 等不可变字段灌入 formData
    formData.name = row.name ?? "";
    formData.code = row.code ?? "";
    formData.sortOrder = row.sortOrder ?? 1;
    formData.isEnabled = row.isEnabled ?? true;
    formData.remark = row.remark ?? "";
  } else {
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

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return;

  // 校验失败时 validate 会 reject 字段错误对象（非 false），用二段式区分校验失败与接口失败
  const valid = await formRef.value.validate().then(
    () => true,
    () => false
  );
  if (!valid) return;

  try {
    loading.value = true;

    // InternalMessageCategory proto 没有 remark 字段，残留会进 updateMask 触发 invalid field mask 500
    const { remark: _ignoredRemark, ...payload } = formData;

    if (isCreate.value) {
      await createMessageCategory({ data: payload });
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateMessageCategory({ id: currentId.value!, values: payload });
      ElMessage.success($t("common.notification.updateSuccess"));
    }

    emit("success");
    handleClose();
  } catch (error) {
    // 仅接口失败会进入此分支（校验失败已在上方提前 return）
    console.error("保存站内信分类失败", error);
    ElMessage.error(
      isCreate.value
        ? $t("common.notification.createFailed")
        : $t("common.notification.updateFailed")
    );
  } finally {
    loading.value = false;
  }
}

// ProModal 关闭时自动重置表单
watch(visible, (val) => {
  if (!val) resetForm();
});

// 暴露方法
defineExpose({
  open,
});
</script>

<style lang="scss" scoped>
.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
