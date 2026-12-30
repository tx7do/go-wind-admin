<template>
  <ProModal
    v-model:visible="drawer.visible.value"
    :close-guard="drawer.closeGuard"
    :title="drawer.title.value"
    :loading="drawer.pageLoading.value"
    :config="{
      component: 'drawer',
      drawer: { size: drawer.drawerWidth },
    }"
  >
    <ElForm
      ref="formRef"
      :model="drawer.formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
      >
        <ElFormItem :label="t('pages.access_key.name')" prop="name">
          <ElInput
            v-model="drawer.formData.name"
            :placeholder="t('pages.access_key.namePlaceholder')"
            clearable
          />
        </ElFormItem>

        <ElFormItem v-if="!isCreate" :label="t('pages.access_key.status')" prop="status">
          <ElRadioGroup v-model="drawer.formData.status">
            <ElRadioButton value="ON">{{ t("pages.access_key.statusMap.ON") }}</ElRadioButton>
            <ElRadioButton value="OFF">{{ t("pages.access_key.statusMap.OFF") }}</ElRadioButton>
          </ElRadioGroup>
        </ElFormItem>

        <ElFormItem :label="t('pages.access_key.expiresAt')" prop="expiresAt" class="!mb-0">
          <ElDatePicker
            v-model="drawer.formData.expiresAt"
            type="datetime"
            :placeholder="t('common.placeholder.select')"
            style="width: 100%"
          />
          <div class="form-hint">{{ t("pages.access_key.expiresAtHint") }}</div>
        </ElFormItem>
      </div>
    </ElForm>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="drawer.guard.requestClose(drawer.close)">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton
          type="primary"
          :loading="drawer.submitLoading.value"
          @click="drawer.handleSubmit(formRef, () => emit('success'))"
        >
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>

  <!-- 一次性 Secret 展示：独立于抽屉，抽屉关闭后仍需可见 -->
  <ElDialog
    v-model="secretVisible"
    :title="t('pages.access_key.secretDialogTitle')"
    width="660px"
    align-center
    :close-on-click-modal="false"
    @closed="handleSecretClosed"
  >
    <div class="space-y-3">
      <ElAlert
        type="warning"
        show-icon
        :closable="false"
        :title="t('pages.access_key.secretDialogHint')"
      />
      <div
        class="flex items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50 px-3.5 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
      >
        <code
          class="min-w-0 flex-1 select-all overflow-x-auto whitespace-nowrap font-mono text-xs text-slate-800 dark:text-slate-100"
        >
          {{ createdSecret }}
        </code>
        <ElButton size="small" :icon="CopyDocument" @click="copySecret">{{ $t("pages.access_key.copy") }}</ElButton>
      </div>
    </div>
    <template #footer>
      <ElButton type="primary" @click="secretVisible = false">
        {{ $t("common.button.confirm") }}
      </ElButton>
    </template>
  </ElDialog>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import { ElMessage } from "element-plus";
import { CopyDocument } from "@element-plus/icons-vue";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerForm } from "@/components/Pro/composables/useDrawerForm";
import { useI18n } from "@go-wind/admin-element";
import {
  createAccessKey,
  updateAccessKey,
} from "@/api/composables/access_key";

const emit = defineEmits<{
  success: [];
}>();

const { t } = useI18n();

const formRef = ref();
const createdSecret = ref("");
const secretVisible = ref(false);
const isCreate = ref(true);

const drawer = useDrawerForm({
  moduleKey: "pages.access_key.moduleName",
  width: "560px",
  defaults: {
    name: "",
    status: "ON",
    expiresAt: undefined as string | undefined,
  },
  createFn: async (values: Record<string, any>) => {
    const resp = await createAccessKey(values);
    createdSecret.value = resp.secret ?? "";
    secretVisible.value = true;
    return resp;
  },
  updateFn: (id: string, values: Record<string, any>) => updateAccessKey(id, values),
});

const formRules = {
  name: [{ required: true, message: t("pages.access_key.requiredName"), trigger: "blur" }],
};

// 包装 open 以追踪创建/编辑模式（切换状态字段的显隐），并在编辑时显式回填
// 行数据（useDrawerForm 不做默认填充）。
function open(options: { create: boolean; row?: any }) {
  isCreate.value = options.create;
  drawer.open(options, (row: any) => {
    Object.assign(drawer.formData, {
      name: row.name || "",
      status: row.status || "ON",
      expiresAt: row.expiresAt || undefined,
    });
  });
}

defineExpose({ open });

async function copySecret() {
  try {
    await navigator.clipboard.writeText(createdSecret.value);
    ElMessage.success(t("common.notification.copy_success"));
  } catch (err: unknown) {
    console.error("copy secret failed:", err);
  }
}

function handleSecretClosed() {
  createdSecret.value = "";
  emit("success");
}
</script>

<style lang="scss" scoped>
.drawer-form {
  padding-right: 4px;
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.form-hint {
  width: 100%;
  margin-top: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  line-height: 1.4;
}
</style>
