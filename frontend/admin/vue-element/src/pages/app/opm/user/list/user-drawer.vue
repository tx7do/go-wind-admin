<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :loading="pageLoading"
    :config="{
      component: 'drawer',
      drawer: { size: '640px' },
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
      <div class="space-y-4">
        <!-- 卡片 1：账号信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.user.sectionAccountInfo") }}
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ElFormItem :label="$t('pages.user.table.username')" prop="username">
              <ElInput
                v-model="formData.username"
                :placeholder="$t('common.placeholder.input')"
                :disabled="!isCreate"
                class="font-mono"
                clearable
              />
            </ElFormItem>

            <ElFormItem v-if="isCreate" :label="$t('pages.user.table.password')" prop="password">
              <ElInput
                v-model="formData.password"
                :type="pwdVisible ? 'text' : 'password'"
                :placeholder="$t('common.placeholder.input')"
                clearable
              >
                <template #suffix>
                  <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
                  <PasswordToggle v-model="pwdVisible" />
                </template>
              </ElInput>
            </ElFormItem>

            <ElFormItem :label="$t('pages.user.table.nickname')" prop="nickname">
              <ElInput
                v-model="formData.nickname"
                :placeholder="$t('common.placeholder.input')"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.user.table.realname')" prop="realname">
              <ElInput
                v-model="formData.realname"
                :placeholder="$t('common.placeholder.input')"
                clearable
              />
            </ElFormItem>

            <ElFormItem
              v-if="!isFieldHidden('email')"
              :label="$t('pages.user.table.email')"
              prop="email"
              class="!mb-0"
            >
              <ElInput
                v-model="formData.email"
                :placeholder="$t('common.placeholder.input')"
                class="font-mono"
                clearable
              />
            </ElFormItem>

            <ElFormItem
              v-if="!isFieldHidden('mobile')"
              :label="$t('pages.user.table.mobile')"
              prop="mobile"
              class="!mb-0"
            >
              <ElInput
                v-model="formData.mobile"
                :placeholder="$t('common.placeholder.input')"
                class="font-mono tabular-nums"
                clearable
              />
            </ElFormItem>
          </div>
        </div>

        <!-- 卡片 2：归属与权限 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.user.sectionAffiliationPerm") }}
          </div>
          <ElFormItem :label="$t('pages.user.form.role')" prop="roleIds">
            <ElTreeSelect
              v-model="formData.roleIds"
              :data="roleTreeData"
              node-key="id"
              multiple
              check-strictly
              :render-after-expand="false"
              filterable
              clearable
              :props="{ label: 'name', value: 'id', children: 'children' } as any"
              :placeholder="$t('common.placeholder.select')"
              class="w-full"
            />
          </ElFormItem>

          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ElFormItem :label="$t('pages.user.form.orgUnit')" prop="orgUnitIds" class="!mb-0">
              <ElTreeSelect
                v-model="formData.orgUnitIds"
                :data="orgUnitTreeData"
                node-key="id"
                multiple
                check-strictly
                :render-after-expand="false"
                default-expand-all
                filterable
                clearable
                :props="{ label: 'name', value: 'id', children: 'children' } as any"
                :placeholder="$t('common.placeholder.select')"
                class="w-full"
                @change="handleOrgUnitChange"
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.user.form.position')" prop="positionIds" class="!mb-0">
              <ElTreeSelect
                v-model="formData.positionIds"
                :data="positionTreeData"
                node-key="id"
                multiple
                check-strictly
                :render-after-expand="false"
                filterable
                clearable
                :props="{ label: 'name', value: 'id', children: 'children' } as any"
                :placeholder="$t('common.placeholder.select')"
                class="w-full"
              />
            </ElFormItem>
          </div>
        </div>

        <!-- 卡片 3：其他信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.user.sectionOtherInfo") }}
          </div>
          <div class="mb-4 flex flex-col gap-4">
            <ElFormItem :label="$t('pages.user.table.gender')" prop="gender" class="!mb-0">
              <div
                class="inline-flex flex-wrap gap-0.5 rounded-lg border border-slate-200 bg-slate-100 p-0.5 dark:border-[#263349] dark:bg-[#131c2e]"
              >
                <button
                  v-for="item in genderList"
                  :key="item.value"
                  type="button"
                  :class="[
                    'cursor-pointer rounded-md px-3 py-1 text-xs font-medium transition-colors',
                    formData.gender === item.value
                      ? 'bg-white text-slate-900 shadow-sm dark:bg-[#24344d] dark:text-slate-100'
                      : 'text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200',
                  ]"
                  @click="formData.gender = item.value"
                >
                  {{ item.label }}
                </button>
              </div>
            </ElFormItem>

            <ElFormItem :label="$t('common.table.status')" prop="status" class="!mb-0">
              <div
                class="grid w-full grid-cols-6 gap-0.5 rounded-lg border border-slate-200 bg-slate-100 p-0.5 dark:border-[#263349] dark:bg-[#131c2e]"
              >
                <button
                  v-for="item in userStatusList"
                  :key="item.value"
                  type="button"
                  :class="[
                    'cursor-pointer rounded-md px-2 py-1 text-xs font-medium transition-colors',
                    formData.status === item.value
                      ? 'bg-white text-slate-900 shadow-sm dark:bg-[#24344d] dark:text-slate-100'
                      : 'text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200',
                  ]"
                  @click="formData.status = item.value"
                >
                  {{ item.label }}
                </button>
              </div>
            </ElFormItem>
          </div>

          <ElFormItem :label="$t('common.table.remark')" prop="remark" class="!mb-0">
            <ElInput
              v-model="formData.remark"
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
import { computed, reactive, ref } from "vue";
import { ElMessage } from "element-plus";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

import {
  genderList,
  userStatusList,
  useCreateUser,
  useUpdateUser,
  fetchListRoles,
  fetchListOrgUnits,
  fetchListPositions,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";
import { isFieldHidden as isFieldHiddenBase } from "@go-wind/admin-element";
import { useAccessStore } from '@go-wind/admin-element';

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createUser } = useCreateUser();
const { mutateAsync: updateUser } = useUpdateUser();

// 字段权限：被隐藏的 User 字段不渲染、不提交（后端响应/写入两侧还会再兜底裁剪）
const accessStore = useAccessStore();
function isFieldHidden(field: string): boolean {
  return isFieldHiddenBase(accessStore.hiddenFields, "User", field);
}

const visible = ref(false);
const submitLoading = ref(false);
const pageLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<string>();
const formRef = ref();
const pwdVisible = ref(false);

// 表单数据
const formData = reactive({
  username: "",
  password: "",
  roleIds: [] as number[],
  orgUnitIds: [] as number[],
  positionIds: [] as number[],
  gender: "SECRET",
  nickname: "",
  realname: "",
  email: "",
  mobile: "",
  status: "NORMAL",
  remark: "",
});

// 表单验证规则
const formRules = {
  username: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  password: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  nickname: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  email: [
    { required: true, message: $t("common.validation.required"), trigger: "blur" },
    { type: "email", message: $t("common.validation.email"), trigger: "blur" },
  ],
  gender: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
  status: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
};

// 标题
const title = computed(() =>
  isCreate.value
    ? $t("common.modal.create", { moduleName: $t("pages.user.moduleName") })
    : $t("common.modal.update", { moduleName: $t("pages.user.moduleName") })
);

// 树形数据
const roleTreeData = ref<any[]>([]);
const orgUnitTreeData = ref<any[]>([]);
const positionTreeData = ref<any[]>([]);

// 加载角色树
async function loadRoleTree() {
  try {
    const result = await fetchListRoles(
      new PaginationQuery({ formValues: { status: "ON", type__not: "TEMPLATE" } })
    );
    roleTreeData.value = result.items || [];
  } catch (error) {
    console.error("Failed to load role tree:", error);
  }
}

// 加载组织树
async function loadOrgUnitTree() {
  try {
    const result = await fetchListOrgUnits(new PaginationQuery({ formValues: { status: "ON" } }));
    orgUnitTreeData.value = result.items || [];
  } catch (error) {
    console.error("Failed to load org unit tree:", error);
  }
}

// 加载职位树
async function loadPositionTree() {
  try {
    const result = await fetchListPositions(new PaginationQuery({ formValues: { status: "ON" } }));
    positionTreeData.value = result.items || [];
  } catch (error) {
    console.error("Failed to load position tree:", error);
  }
}

// 组织单元变化
function handleOrgUnitChange(value: any) {
  if (!value || value.length === 0) {
    formData.positionIds = [];
  }
}

// 重置表单
function resetForm() {
  Object.assign(formData, {
    username: "",
    password: "",
    roleIds: [],
    orgUnitIds: [],
    positionIds: [],
    gender: "SECRET",
    nickname: "",
    realname: "",
    email: "",
    mobile: "",
    status: "NORMAL",
    remark: "",
  });
  formRef.value?.clearValidate();
}

// 打开抽屉
// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const guard = useDrawerCloseGuard(() => ({ ...formData }));

async function open(data?: { create: boolean; row?: any }) {
  visible.value = true;
  isCreate.value = data?.create ?? true;
  currentId.value = data?.row?.id;

  // 重置表单
  resetForm();

  // 加载树形数据（显示加载状态）
  pageLoading.value = true;
  try {
    await Promise.all([loadRoleTree(), loadOrgUnitTree(), loadPositionTree()]);

    // 编辑时填充数据
    if (data?.row && !isCreate.value) {
      Object.assign(formData, {
        username: data.row.username || "",
        password: "",
        roleIds: data.row.roleIds || [],
        orgUnitIds: data.row.orgUnitIds || [],
        positionIds: data.row.positionIds || [],
        gender: data.row.gender || "SECRET",
        nickname: data.row.nickname || "",
        realname: data.row.realname || "",
        email: data.row.email || "",
        mobile: data.row.mobile || "",
        status: data.row.status || "NORMAL",
        remark: data.row.remark || "",
      });
    }
  } finally {
    pageLoading.value = false;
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

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const submitData = {
      ...formData,
      password: isCreate.value ? formData.password : undefined,
    };

    // 被字段权限隐藏的字段整项剔除，避免把空值当成显式清空提交
    for (const key of accessStore.hiddenFields) {
      const dotIndex = key.indexOf(".");
      if (dotIndex > 0 && key.slice(0, dotIndex) === "User") {
        delete (submitData as any)[key.slice(dotIndex + 1)];
      }
    }

    if (isCreate.value) {
      await createUser({ data: submitData as any, password: formData.password });
      ElMessage.success($t("common.notification.create_success"));
    } else {
      await updateUser({ id: currentId.value!, values: submitData });
      ElMessage.success($t("common.notification.update_success"));
    }

    handleClose();
    emit("success");
  } catch (error) {
    if (error !== false) {
      console.error("Failed to submit user form:", error);
      ElMessage.error(
        isCreate.value
          ? $t("common.notification.create_failed")
          : $t("common.notification.update_failed")
      );
    }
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

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style>
