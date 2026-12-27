<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :loading="pageLoading"
    :config="{
      component: 'drawer',
      drawer: { size: '740px' },
    }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      v-loading="pageLoading"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <!-- 基本信息卡片 -->
      <div
        class="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 px-4 pt-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <ElFormItem :label="$t('pages.menu.type')" prop="type">
          <ElRadioGroup v-model="formData.type">
            <ElRadioButton v-for="item in menuTypeList" :key="item.value" :value="item.value">
              {{ item.label }}
            </ElRadioButton>
          </ElRadioGroup>
        </ElFormItem>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.menu.title')" prop="meta.title">
            <ElInput
              v-model="formData.meta.title"
              :placeholder="$t('common.placeholder.input')"
              clearable
            >
              <template v-if="titleSuffix" #append>
                {{ titleSuffix }}
              </template>
            </ElInput>
          </ElFormItem>

          <ElFormItem :label="$t('pages.menu.parentId')" prop="parentId">
            <ElTreeSelect
              v-model="formData.parentId"
              :data="menuTreeData"
              :props="{ label: 'meta.title', value: 'id', children: 'children' } as any"
              :placeholder="$t('common.placeholder.select')"
              filterable
              clearable
              check-strictly
              default-expand-all
              style="width: 100%"
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.menu.order')" prop="meta.order">
            <ElInputNumber
              v-model="formData.meta.order"
              :min="0"
              :placeholder="$t('common.placeholder.input')"
              style="width: 100%"
            />
          </ElFormItem>

          <ElFormItem v-if="!isButton(formData.type)" :label="$t('pages.menu.icon')" prop="meta.icon">
            <IconSelect v-model="formData.meta.icon" />
          </ElFormItem>

          <ElFormItem v-if="!isButton(formData.type)" :label="$t('pages.menu.path')" prop="path">
            <ElInput v-model="formData.path" :placeholder="$t('common.placeholder.input')" clearable />
          </ElFormItem>

          <ElFormItem v-if="isMenu(formData.type)" :label="$t('pages.menu.component')" prop="component">
            <ElInput
              v-model="formData.component"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>

          <ElFormItem
            v-if="!isCatalog(formData.type)"
            :label="$t('pages.menu.authority')"
            prop="meta.authority"
          >
            <ElSelect
              v-model="formData.meta.authority"
              :placeholder="$t('common.placeholder.input')"
              multiple
              filterable
              allow-create
              default-first-option
              style="width: 100%"
            >
              <ElOption
                v-for="auth in formData.meta.authority"
                :key="auth"
                :label="auth"
                :value="auth"
              />
            </ElSelect>
          </ElFormItem>

          <ElFormItem :label="$t('common.table.status')" prop="status">
            <ElRadioGroup v-model="formData.status">
              <ElRadioButton v-for="item in statusList" :key="item.value" :value="item.value">
                {{ item.label }}
              </ElRadioButton>
            </ElRadioGroup>
          </ElFormItem>
        </div>
      </div>

      <!-- 高级设置：3 列卡片式开关网格 -->
      <div
        v-if="visibleSwitchOptions.length > 0"
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 flex items-center justify-between">
          <span class="text-sm font-medium text-slate-800 dark:text-slate-100">
            {{ $t("pages.menu.advancedSettings") }}
          </span>
          <span
            class="rounded-full bg-slate-200/80 px-2 py-0.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300"
          >
            {{ checkedSwitchCount }}/{{ visibleSwitchOptions.length }}
          </span>
        </div>

        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 md:grid-cols-3">
          <label
            v-for="opt in visibleSwitchOptions"
            :key="opt.key"
            class="flex cursor-pointer items-center gap-2.5 rounded-md border px-3 py-2.5 transition-colors select-none"
            :class="
              formData.meta[opt.key]
                ? 'border-blue-500/60 bg-blue-50/80 dark:border-blue-500/60 dark:bg-blue-500/15'
                : 'border-slate-200 bg-white hover:border-slate-300 dark:border-[#2a3950] dark:bg-[#1a2436] dark:hover:border-[#3b4f6e]'
            "
          >
            <ElCheckbox v-model="formData.meta[opt.key]" class="!mr-0 !h-auto" />
            <span class="text-[13px] leading-none text-slate-700 dark:text-slate-200">
              {{ opt.label }}
            </span>
          </label>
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

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import IconSelect from "@/components/IconSelect/index.vue";
import {
  buildMenuTree,
  isButton,
  isCatalog,
  isMenu,
  menuTypeList,
  statusList,
  fetchListMenus,
  useCreateMenu,
  useUpdateMenu,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t, $te } from "@go-wind/admin-element";

type MetaSwitchKey =
  | "keepAlive"
  | "affixTab"
  | "hideInMenu"
  | "hideChildrenInMenu"
  | "hideInBreadcrumb"
  | "hideInTab";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createMenu } = useCreateMenu();
const { mutateAsync: updateMenu } = useUpdateMenu();

const visible = ref(false);
const submitLoading = ref(false);
const pageLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<string>();
const formRef = ref();
const menuTreeData = ref<any[]>([]);
const titleSuffix = ref("");

const formData = reactive({
  type: "MENU",
  parentId: "",
  path: "",
  component: "BasicLayout",
  meta: {
    title: "",
    icon: "",
    order: 1,
    authority: [] as string[],
    keepAlive: false,
    affixTab: false,
    hideInMenu: false,
    hideChildrenInMenu: false,
    hideInBreadcrumb: false,
    hideInTab: false,
  },
  status: "ON",
});

const visibleSwitchOptions = computed<Array<{ key: MetaSwitchKey; label: string }>>(() => {
  const type = formData.type;
  const all: Array<{ key: MetaSwitchKey; label: string; show: boolean }> = [
    { key: "keepAlive", label: $t("pages.menu.keepAlive"), show: isMenu(type) },
    {
      key: "affixTab",
      label: $t("pages.menu.affixTab"),
      show: ["EMBEDDED", "MENU"].includes(type),
    },
    { key: "hideInMenu", label: $t("pages.menu.hideInMenu"), show: !isButton(type) },
    {
      key: "hideChildrenInMenu",
      label: $t("pages.menu.hideChildrenInMenu"),
      show: ["CATALOG", "MENU"].includes(type),
    },
    {
      key: "hideInBreadcrumb",
      label: $t("pages.menu.hideInBreadcrumb"),
      show: !["BUTTON", "LINK"].includes(type),
    },
    {
      key: "hideInTab",
      label: $t("pages.menu.hideInTab"),
      show: !["BUTTON", "LINK"].includes(type),
    },
  ];
  return all.filter((item) => item.show).map(({ key, label }) => ({ key, label }));
});

const checkedSwitchCount = computed(
  () => visibleSwitchOptions.value.filter((opt) => formData.meta[opt.key]).length
);

const formRules = {
  "meta.title": [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  path: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  component: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  status: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
};

const title = computed(() =>
  isCreate.value ? $t("pages.menu.button.create") : $t("pages.menu.button.update")
);

watch(
  () => formData.meta.title,
  (newVal) => {
    if (newVal && $te(newVal)) {
      titleSuffix.value = $t(newVal);
    } else {
      titleSuffix.value = "";
    }
  }
);

const guard = useDrawerCloseGuard(() => ({ ...formData, titleSuffix: titleSuffix.value }));

async function open(row?: any) {
  visible.value = true;
  pageLoading.value = true;

  try {
    await loadMenuTree(row?.id);

    if (row) {
      isCreate.value = false;
      currentId.value = row.id;
      formData.type = row.type ?? "MENU";
      formData.parentId = row.parentId && row.parentId !== "0" ? row.parentId : "";
      formData.path = row.path ?? "";
      formData.component = row.component ?? "BasicLayout";
      formData.status = row.status ?? "ON";
      if (row.meta) {
        formData.meta = {
          title: row.meta.title ?? "",
          icon: row.meta.icon ?? "",
          order: row.meta.order ?? 1,
          authority: Array.isArray(row.meta.authority) ? [...row.meta.authority] : [],
          keepAlive: row.meta.keepAlive ?? false,
          affixTab: row.meta.affixTab ?? false,
          hideInMenu: row.meta.hideInMenu ?? false,
          hideChildrenInMenu: row.meta.hideChildrenInMenu ?? false,
          hideInBreadcrumb: row.meta.hideInBreadcrumb ?? false,
          hideInTab: row.meta.hideInTab ?? false,
        };
      }
      if (row.meta?.title && $te(row.meta.title)) {
        titleSuffix.value = $t(row.meta.title);
      }
    } else {
      isCreate.value = true;
      currentId.value = undefined;
      resetForm();
    }
  } finally {
    pageLoading.value = false;
  }

  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

function resetForm() {
  formData.type = "MENU";
  formData.parentId = "";
  formData.path = "";
  formData.component = "BasicLayout";
  formData.meta = {
    title: "",
    icon: "",
    order: 1,
    authority: [],
    keepAlive: false,
    affixTab: false,
    hideInMenu: false,
    hideChildrenInMenu: false,
    hideInBreadcrumb: false,
    hideInTab: false,
  };
  formData.status = "ON";
  titleSuffix.value = "";

  formRef.value?.clearValidate();
}

async function loadMenuTree(excludeId?: string) {
  try {
    const result = await fetchListMenus(new PaginationQuery({ formValues: { status: "ON" } }));
    menuTreeData.value = buildMenuTree(result.items || [], excludeId);
  } catch (error) {
    console.error("加载菜单树失败", error);
  }
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const values = { ...formData };
    values.parentId = formData.parentId || "0";

    if (isCreate.value) {
      await createMenu(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateMenu({ id: currentId.value!, values });
      ElMessage.success($t("common.notification.updateSuccess"));
    }

    emit("success");
    handleClose();
  } catch (error) {
    if (error !== false) {
      console.error("Submit menu failed:", error);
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

defineExpose({
  open,
});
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
</style>
