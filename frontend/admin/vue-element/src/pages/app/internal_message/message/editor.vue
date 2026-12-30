<template>
  <div class="app-container h-full flex flex-1 flex-col gap-4">
    <!-- 顶部操作栏 -->
    <ElCard shadow="never" :body-style="{ padding: '12px 20px' }">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <ElButton :icon="ArrowLeft" @click="handleBack">
            {{ $t("pages.internal_message.backToList") }}
          </ElButton>
          <span class="text-base font-medium">{{ pageTitle }}</span>
        </div>
        <div class="flex items-center gap-2">
          <ElButton @click="handleBack">{{ $t("common.button.cancel") }}</ElButton>
          <ElButton type="primary" :loading="loading" @click="handleSubmit">
            {{ submitLabel }}
          </ElButton>
        </div>
      </div>
    </ElCard>

    <ElCard v-if="detailLoading" shadow="never">
      <ElSkeleton :rows="8" animated />
    </ElCard>

    <ElForm
      v-else
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-position="top"
    >
      <ElRow :gutter="16">
        <!-- 左栏：标题 + 富文本正文 -->
        <ElCol :xs="24" :lg="16">
          <ElCard shadow="never">
            <ElFormItem :label="$t('pages.internal_message.title')" prop="title">
              <ElInput
                v-model="formData.title"
                size="large"
                maxlength="200"
                show-word-limit
                clearable
                :placeholder="$t('common.placeholder.input')"
              />
            </ElFormItem>

            <ElFormItem
              :label="$t('pages.internal_message.content')"
              prop="content"
              style="margin-bottom: 0"
            >
              <Editor
                v-model="formData.content"
                :editor-type="EditorType.RICH_TEXT"
                :height="560"
              />
            </ElFormItem>
          </ElCard>
        </ElCol>

        <!-- 右栏：发布设置与发送范围 -->
        <ElCol :xs="24" :lg="8">
          <ElCard shadow="never" :header="$t('pages.internal_message.publishSettings')">
            <ElFormItem :label="$t('pages.internal_message.status')" prop="status">
              <ElSelect
                v-model="formData.status"
                :placeholder="$t('common.placeholder.select')"
                style="width: 100%"
              >
                <ElOption
                  v-for="item in statusOptions"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </ElSelect>
            </ElFormItem>

            <ElFormItem :label="$t('pages.internal_message.type')" prop="type">
              <ElSelect
                v-model="formData.type"
                :placeholder="$t('common.placeholder.select')"
                style="width: 100%"
              >
                <ElOption
                  v-for="item in typeOptions"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </ElSelect>
            </ElFormItem>

            <ElFormItem :label="$t('pages.internal_message.categoryId')" prop="categoryId">
              <ElSelect
                v-model="formData.categoryId"
                :placeholder="$t('common.placeholder.select')"
                filterable
                clearable
                style="width: 100%"
              >
                <ElOption
                  v-for="item in categoryOptions"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </ElSelect>
            </ElFormItem>

            <template v-if="isCreate">
              <ElFormItem :label="$t('pages.internal_message.sendScope')" prop="sendScope">
                <ElRadioGroup v-model="formData.sendScope">
                  <ElRadioButton value="ALL">
                    {{ $t("pages.internal_message.sendScopeAll") }}
                  </ElRadioButton>
                  <ElRadioButton value="USERS">
                    {{ $t("pages.internal_message.sendScopeUsers") }}
                  </ElRadioButton>
                </ElRadioGroup>
              </ElFormItem>

              <ElAlert
                v-if="formData.sendScope === 'ALL' && formData.status !== 'DRAFT'"
                type="warning"
                show-icon
                :closable="false"
                :title="$t('pages.internal_message.sendAllWarning')"
                style="margin-bottom: 16px"
              />

              <ElFormItem
                v-if="formData.sendScope === 'USERS'"
                :label="$t('pages.internal_message.targetUsers')"
                prop="targetUserIds"
              >
                <ElSelect
                  v-model="formData.targetUserIds"
                  multiple
                  filterable
                  clearable
                  :placeholder="$t('common.placeholder.select')"
                  style="width: 100%"
                >
                  <ElOption
                    v-for="u in userOptions"
                    :key="u.value"
                    :label="u.label"
                    :value="u.value"
                  />
                </ElSelect>
              </ElFormItem>

              <div
                class="mt-2 rounded-md border border-slate-200 bg-slate-50/60 p-3 text-xs leading-5 text-slate-600 dark:border-[#263349] dark:bg-[#161f30]/60 dark:text-slate-300"
              >
                <div class="mb-1 flex items-center justify-between">
                  <span class="font-medium text-slate-700 dark:text-slate-200">{{ $t("pages.internal_message.sendSummaryTitle") }}</span>
                  <span
                    class="rounded bg-blue-500/15 px-1.5 py-0.5 text-[11px] leading-4 text-blue-600 dark:text-blue-400"
                  >
                    {{ formData.status === "DRAFT" ? $t("pages.internal_message.statusDraft") : $t("pages.internal_message.statusPublishNow") }}
                  </span>
                </div>
                <div>{{ $t("pages.internal_message.targetScopeLabel") }}{{ formData.sendScope === "ALL" ? $t("pages.internal_message.scopeAll") : $t("pages.internal_message.scopeSelected") }}</div>
                <div class="text-slate-400">
                  {{
                    formData.status === "DRAFT"
                      ? $t("pages.internal_message.draftHint")
                      : $t("pages.internal_message.publishHint")
                  }}
                </div>
              </div>
            </template>
          </ElCard>
        </ElCol>
      </ElRow>
    </ElForm>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ElAlert, ElMessage, ElMessageBox, type FormInstance, type FormRules } from "element-plus";
import { ArrowLeft } from "@element-plus/icons-vue";

import { Editor, EditorType } from "@/components/Editor";
import {
  internalMessageStatusList,
  internalMessageTypeList,
  fetchGetInternalMessage,
  fetchListMessageCategories,
  fetchListUsers,
  useSendMessage,
  useUpdateInternalMessage,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const LIST_PATH = "/internal-message/messages";

const route = useRoute();
const router = useRouter();
const { mutateAsync: sendMessage } = useSendMessage();
const { mutateAsync: updateMessage } = useUpdateInternalMessage();

const messageId = computed(() => (route.params.id ? String(route.params.id) : undefined));
const isCreate = computed(() => !messageId.value);

const formRef = ref<FormInstance>();
const loading = ref(false);
const detailLoading = ref(false);
const dirty = ref(false);
const initializing = ref(true);

const categoryOptions = ref<{ label: string; value: string }[]>([]);
const userOptions = ref<{ label: string; value: string }[]>([]);

const formData = reactive({
  status: "DRAFT",
  type: "NOTIFICATION",
  categoryId: undefined as string | undefined,
  title: "",
  content: "",
  sendScope: "ALL" as "ALL" | "USERS",
  targetUserIds: [] as string[],
});

const statusOptions = computed(() => internalMessageStatusList.value);
const typeOptions = computed(() => internalMessageTypeList.value);

const pageTitle = computed(() =>
  isCreate.value
    ? $t("pages.internal_message.drawer.create")
    : $t("pages.internal_message.drawer.update")
);

const submitLabel = computed(() => {
  if (!isCreate.value) return $t("common.button.confirm");
  return formData.status === "DRAFT"
    ? $t("pages.internal_message.saveDraft")
    : $t("pages.internal_message.sendNow");
});

const formRules: FormRules = {
  status: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
  type: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
  categoryId: [
    { required: true, message: $t("common.validation.selectRequired"), trigger: "change" },
  ],
  title: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  targetUserIds: [
    {
      validator: (_rule, value: string[], callback) => {
        if (formData.sendScope === "USERS" && (!value || value.length === 0)) {
          callback(new Error($t("pages.internal_message.requiredTargetUsers")));
        } else {
          callback();
        }
      },
      trigger: "change",
    },
  ],
};

watch(
  formData,
  () => {
    if (!initializing.value) dirty.value = true;
  },
  { deep: true }
);

watch(
  () => formData.sendScope,
  (val) => {
    if (val === "USERS") loadUserOptions();
  }
);

async function loadCategories() {
  try {
    const result = await fetchListMessageCategories(
      new PaginationQuery({ formValues: { is_enabled: true } })
    );
    categoryOptions.value = (result.items || []).map((c: any) => ({
      label: c.name || String(c.id),
      value: String(c.id),
    }));
  } catch (error) {
    console.error("加载分类失败", error);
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
    console.error("加载用户列表失败", error);
  }
}

async function loadDetail(id: string) {
  detailLoading.value = true;
  try {
    const row = await fetchGetInternalMessage({ id } as any);
    if (row) {
      formData.status = row.status ?? "DRAFT";
      formData.type = row.type ?? "NOTIFICATION";
      formData.categoryId =
        row.categoryId && String(row.categoryId) !== "0" ? String(row.categoryId) : undefined;
      formData.title = row.title ?? "";
      formData.content = row.content ?? "";
    }
  } catch (error) {
    console.error("加载站内信详情失败", error);
    ElMessage.error($t("common.notification.loadFailed"));
  } finally {
    detailLoading.value = false;
  }
}

async function handleBack() {
  if (!dirty.value) {
    router.push(LIST_PATH);
    return;
  }
  try {
    await ElMessageBox.confirm(
      $t("pages.internal_message.unsavedDesc"),
      $t("pages.internal_message.unsavedTitle"),
      {
        confirmButtonText: $t("pages.internal_message.leaveConfirm"),
        cancelButtonText: $t("common.button.cancel"),
        type: "warning",
      }
    );
    router.push(LIST_PATH);
  } catch {
    // 用户取消
  }
}

async function handleSubmit() {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().then(
    () => true,
    () => false
  );
  if (!valid) return;

  try {
    loading.value = true;
    if (isCreate.value) {
      const { sendScope, targetUserIds, ...rest } = formData;
      await sendMessage(
        (sendScope === "USERS"
          ? { ...rest, targetUserIds }
          : { ...rest, targetAll: true }) as any
      );
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      const { sendScope: _scope, targetUserIds: _uids, ...editValues } = formData;
      await updateMessage({ id: messageId.value!, values: editValues });
      ElMessage.success($t("common.notification.updateSuccess"));
    }
    dirty.value = false;
    router.push(LIST_PATH);
  } catch (error) {
    console.error("保存站内信失败", error);
    ElMessage.error(
      isCreate.value
        ? $t("common.notification.createFailed")
        : $t("common.notification.updateFailed")
    );
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  await loadCategories();
  if (messageId.value) {
    await loadDetail(messageId.value);
  }
  initializing.value = false;
});
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  overflow: auto;
}
</style>
