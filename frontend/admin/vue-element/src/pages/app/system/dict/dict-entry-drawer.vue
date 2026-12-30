<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{
      component: 'drawer',
      drawer: { size: '740px' },
    }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <!-- 基础信息卡片 -->
      <div
        class="mb-4 rounded-md border border-slate-200 bg-slate-50/50 px-4 pt-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.dict.typeId')" prop="typeId">
            <ElSelect
              v-model="formData.typeId"
              :placeholder="$t('common.placeholder.select')"
              filterable
              clearable
              style="width: 100%"
            >
              <ElOption
                v-for="item in dictTypeList"
                :key="item.id"
                :label="item.typeName"
                :value="item.id"
              />
            </ElSelect>
          </ElFormItem>

          <ElFormItem :label="$t('pages.dict.entryValue')" prop="entryValue">
            <ElInput
              v-model="formData.entryValue"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-3">
          <ElFormItem :label="$t('pages.dict.numericValue')" prop="numericValue">
            <ElInputNumber
              v-model="formData.numericValue"
              :placeholder="$t('common.placeholder.input')"
              style="width: 100%"
            />
          </ElFormItem>

          <ElFormItem :label="$t('common.table.sortOrder')" prop="sortOrder">
            <ElInputNumber
              v-model="formData.sortOrder"
              :min="1"
              :placeholder="$t('common.placeholder.input')"
              style="width: 100%"
            />
          </ElFormItem>

          <ElFormItem :label="$t('common.table.status')" prop="isEnabled">
            <ElRadioGroup v-model="formData.isEnabled">
              <ElRadioButton
                v-for="item in enableBoolList"
                :key="String(item.value)"
                :value="item.value"
              >
                {{ item.label }}
              </ElRadioButton>
            </ElRadioGroup>
          </ElFormItem>
        </div>
      </div>
    </ElForm>

    <!-- 多语言配置卡片 -->
    <div
      class="overflow-hidden rounded-md border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
    >
      <div
        class="flex items-center justify-between border-b border-slate-200 bg-slate-50/80 px-4 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
      >
        <span class="text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("pages.dict.i18nConfig") }}
        </span>
        <span
          class="rounded-full px-2 py-0.5 text-[11px] leading-4"
          :class="
            filledI18nCount > 0
              ? 'bg-blue-500/15 text-blue-600 dark:text-blue-400'
              : 'bg-slate-200/80 text-slate-500 dark:bg-slate-700/70 dark:text-slate-300'
          "
        >
          {{ $t("pages.dict.filledProgress", { filled: filledI18nCount, total: i18nTableData.length }) }}
        </span>
      </div>
      <ElTable :data="i18nTableData" size="small">
        <ElTableColumn prop="languageCode" :label="$t('pages.dict.languageCode')" width="110">
          <template #default="{ row }">
            <span
              class="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:bg-[#1a2436] dark:text-slate-300"
            >
              {{ row.languageCode }}
            </span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="languageName" :label="$t('pages.dict.languageName')" width="110" />
        <ElTableColumn :label="$t('pages.dict.entryLabel')" width="150">
          <template #default="{ row }">
            <ElInput
              v-if="row.editing"
              v-model="row.entryLabel"
              size="small"
              @blur="handleSaveRow(row)"
              @keyup.enter="handleSaveRow(row)"
            />
            <span v-else-if="row.entryLabel" class="text-slate-800 dark:text-slate-100">
              {{ row.entryLabel }}
            </span>
            <span v-else class="text-xs italic text-slate-400">{{ $t("pages.dict.unfilled") }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('common.table.description')">
          <template #default="{ row }">
            <ElInput
              v-if="row.editing"
              v-model="row.description"
              size="small"
              @blur="handleSaveRow(row)"
              @keyup.enter="handleSaveRow(row)"
            />
            <span v-else-if="row.description" class="text-slate-600 dark:text-slate-300">
              {{ row.description }}
            </span>
            <span v-else class="text-xs italic text-slate-400">{{ $t("pages.dict.unfilled") }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('common.table.action')" width="120" fixed="right">
          <template #default="{ row }">
            <ElButton
              v-if="!row.editing"
              type="primary"
              link
              size="small"
              @click="handleEditRow(row)"
            >
              {{ $t("common.button.edit") }}
            </ElButton>
            <template v-else>
              <ElButton type="primary" link size="small" @click="handleSaveRow(row)">
                {{ $t("common.button.save") }}
              </ElButton>
              <ElButton link size="small" @click="handleCancelRow(row)">
                {{ $t("common.button.cancel") }}
              </ElButton>
            </template>
          </template>
        </ElTableColumn>
      </ElTable>
    </div>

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

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

import type { dictservicev1_DictType as DictType } from "@/api/generated/admin/service/v1";

import {
  enableBoolList,
  fetchListDictTypes,
  useCreateDictEntry,
  useUpdateDictEntry,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";
import { useDictViewStore } from "@/pages/app/system/dict/dict-view.state";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createDictEntry } = useCreateDictEntry();
const { mutateAsync: updateDictEntry } = useUpdateDictEntry();
const dictViewStore = useDictViewStore();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<string>();
const formRef = ref();

// 表单数据
const formData = reactive({
  typeId: undefined as string | undefined,
  entryValue: "",
  numericValue: undefined as number | undefined,
  sortOrder: 1,
  isEnabled: true,
});

// 多语言表格数据
const i18nTableData = ref<any[]>([]);
const i18nDataMap = ref<Record<string, { entryLabel?: string; description?: string }>>({});
const filledI18nCount = computed(
  () =>
    i18nTableData.value.filter(
      (row) => (row.entryLabel || "").trim() !== "" || (row.description || "").trim() !== ""
    ).length
);

// 字典类型列表
const dictTypeList = ref<(DictType & { id: string })[]>([]);

// 表单验证规则
const formRules = {
  typeId: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
  entryValue: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  sortOrder: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  isEnabled: [
    { required: true, message: $t("common.validation.selectRequired"), trigger: "change" },
  ],
};

// 标题
const title = computed(() =>
  isCreate.value
    ? $t("common.modal.create", { moduleName: $t("pages.dict.dictEntry") })
    : $t("common.modal.update", { moduleName: $t("pages.dict.dictEntry") })
);

// 加载字典类型列表
async function loadDictTypeList() {
  try {
    const result = await fetchListDictTypes(
      new PaginationQuery({ formValues: { is_enabled: true } })
    );
    dictTypeList.value = (result.items || []).filter(
      (item): item is DictType & { id: number } => item.id != null
    );
  } catch (error) {
    console.error("Failed to load dict type list:", error);
  }
}

// 加载语言列表
async function loadLanguageList() {
  try {
    const language = await dictViewStore.fetchLanguageList(1, 100, {});
    const items = language.items || [];

    i18nTableData.value = items
      .filter((lang: any) => lang.languageCode)
      .map((lang: any) => ({
        languageCode: lang.languageCode,
        languageName: lang.nativeName,
        entryLabel: i18nDataMap.value[lang.languageCode]?.entryLabel || "",
        description: i18nDataMap.value[lang.languageCode]?.description || "",
        editing: false,
      }));
  } catch (error) {
    console.error("Failed to load language list:", error);
  }
}

// 编辑行
function handleEditRow(row: any) {
  row._backup = { entryLabel: row.entryLabel, description: row.description };
  row.editing = true;
}

// 保存行（仅更新本地 i18nDataMap，统一在 handleSubmit 时提交，避免失焦即写库）
async function handleSaveRow(row: any) {
  row.editing = false;

  if (row.languageCode) {
    i18nDataMap.value[row.languageCode] = {
      entryLabel: row.entryLabel,
      description: row.description,
    };
  }
}

// 取消编辑
function handleCancelRow(row: any) {
  row.editing = false;
  if (row._backup) {
    row.entryLabel = row._backup.entryLabel;
    row.description = row._backup.description;
    delete row._backup;
  }
}

// 重置表单
function resetForm() {
  Object.assign(formData, {
    typeId: dictViewStore.currentTypeId,
    entryValue: "",
    numericValue: undefined,
    sortOrder: 1,
    isEnabled: true,
  });
  i18nTableData.value = [];
  i18nDataMap.value = {};
  formRef.value?.clearValidate();
}

// 打开抽屉
// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）；
// i18n 多语言行编辑态（i18nDataMap）纳入脏判定
const guard = useDrawerCloseGuard(() => ({ ...formData, i18nDataMap: i18nDataMap.value }));

async function open(data?: { create: boolean; row?: any }) {
  visible.value = true;
  isCreate.value = data?.create ?? true;
  currentId.value = data?.row?.id;

  // 重置表单
  resetForm();

  // 加载数据
  await loadDictTypeList();

  // 编辑时填充数据
  if (data?.row && !isCreate.value) {
    i18nDataMap.value = (data.row.i18n as Record<string, any>) || {};
    Object.assign(formData, {
      typeId: data.row.typeId || dictViewStore.currentTypeId,
      entryValue: data.row.entryValue || "",
      numericValue: data.row.numericValue,
      sortOrder: data.row.sortOrder || 1,
      isEnabled: data.row.isEnabled ?? true,
    });
  } else {
    formData.typeId = dictViewStore.currentTypeId ?? undefined;
  }

  // 加载语言列表
  await loadLanguageList();

  // 填充完成后记录基线快照（回填不算脏）
  guard.syncBaseline();
}

// 关闭抽屉
function handleClose() {
  visible.value = false;
  resetForm();
}

// 监听 visible：ProModal 通过遮罩/ESC/右上角关闭时 visible 会变 false，
// 但不会触发上面的 handleClose（那只是取消按钮的点击事件）。
// 此处统一在关闭时重置表单与 i18n 数据，避免上次编辑的残留串到下次打开。
watch(visible, (val) => {
  if (!val) resetForm();
});

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return;

  // 校验失败时 validate 会 reject 字段错误对象（非 false），用二段式区分校验失败与接口失败。
  // 否则 catch 里 `error !== false` 恒为 true，校验失败（如必填项为空）会误弹「创建/更新失败」。
  const valid = await formRef.value.validate().then(
    () => true,
    () => false
  );
  if (!valid) return;

  try {
    submitLoading.value = true;

    const submitData = {
      ...formData,
      i18n: i18nDataMap.value,
    };

    if (isCreate.value) {
      await createDictEntry(submitData);
      ElMessage.success($t("common.notification.create_success"));
    } else {
      await updateDictEntry({ id: currentId.value!, values: submitData });
      ElMessage.success($t("common.notification.update_success"));
    }

    handleClose();
    emit("success");
  } catch (error) {
    // 仅接口失败会进入此分支（校验失败已在上方提前 return）
    console.error("保存字典项失败", error);
    ElMessage.error(
      isCreate.value
        ? $t("common.notification.create_failed")
        : $t("common.notification.update_failed")
    );
  } finally {
    submitLoading.value = false;
  }
}

// 暴露方法
defineExpose({
  open,
});
</script>

<style lang="scss" scoped>
.drawer-form {
  padding-right: 12px;
}

.i18n-section {
  margin-top: 16px;
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
