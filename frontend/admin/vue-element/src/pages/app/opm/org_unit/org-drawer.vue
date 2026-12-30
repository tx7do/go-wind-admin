<template>
  <ProModal
    v-model:visible="drawer.visible.value"
    :close-guard="drawer.closeGuard"
    :title="drawer.title.value"
    :loading="drawer.pageLoading.value"
    :config="{
      component: 'drawer',
      drawer: { size: '640px' },
    }"
  >
    <ElForm
      ref="formRef"
      :model="drawer.formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <div class="space-y-4">
        <!-- 卡片 1：基础信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("common.section.basic") }}
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ElFormItem :label="$t('pages.org_unit.name')" prop="name">
              <ElInput
                v-model="drawer.formData.name"
                :placeholder="$t('common.placeholder.input')"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.org_unit.code')" prop="code">
              <ElInput
                v-model="drawer.formData.code"
                :placeholder="$t('common.placeholder.input')"
                class="font-mono"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.org_unit.parentId')" prop="parentId">
              <ElTreeSelect
                v-model="drawer.formData.parentId"
                :data="orgUnitTreeData"
                node-key="id"
                check-strictly
                :render-after-expand="false"
                default-expand-all
                filterable
                clearable
                :props="{ label: 'name', value: 'id', children: 'children' } as any"
                :placeholder="$t('common.placeholder.select')"
                class="w-full"
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.org_unit.leaderId')" prop="leaderId">
              <ElSelect
                v-model="drawer.formData.leaderId"
                :placeholder="$t('common.placeholder.select')"
                filterable
                clearable
                class="w-full"
              >
                <ElOption
                  v-for="user in userList"
                  :key="user.id"
                  :label="user.nickname"
                  :value="user.id"
                />
              </ElSelect>
            </ElFormItem>

            <ElFormItem :label="$t('pages.org_unit.type')" prop="type">
              <ElSelect
                v-model="drawer.formData.type"
                :placeholder="$t('common.placeholder.select')"
                filterable
                clearable
                class="w-full"
              >
                <ElOption
                  v-for="item in orgUnitTypeList"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </ElSelect>
            </ElFormItem>

            <ElFormItem :label="$t('common.table.sortOrder')" prop="sortOrder">
              <ElInputNumber
                v-model="drawer.formData.sortOrder"
                :min="0"
                :precision="0"
                :placeholder="$t('common.placeholder.input')"
                class="!w-full font-mono tabular-nums"
              />
            </ElFormItem>

            <ElFormItem :label="$t('common.table.status')" prop="status" class="!mb-0">
              <div
                class="inline-grid grid-cols-2 rounded-lg border border-slate-200 bg-slate-100 p-0.5 dark:border-[#263349] dark:bg-[#131c2e]"
              >
                <button
                  v-for="item in orgUnitStatusList"
                  :key="item.value"
                  type="button"
                  :class="[
                    'cursor-pointer rounded-md px-3 py-1 text-xs font-medium transition-colors',
                    drawer.formData.status === item.value
                      ? 'bg-white text-slate-900 shadow-sm dark:bg-[#24344d] dark:text-slate-100'
                      : 'text-slate-500 hover:text-slate-700 dark:text-slate-400 dark:hover:text-slate-200',
                  ]"
                  @click="drawer.formData.status = item.value"
                >
                  {{ item.label }}
                </button>
              </div>
            </ElFormItem>
          </div>
        </div>

        <!-- 卡片 2：{{ $t("pages.org_unit.sectionBusinessInfo") }} -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 flex items-center justify-between gap-2 border-b border-slate-200 pb-2 dark:border-[#243247]"
          >
            <span
              class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400"
            >
              {{ $t("pages.org_unit.sectionBusinessInfo") }}
            </span>
            <div class="flex items-center gap-2">
              <span class="text-xs text-slate-500 dark:text-slate-400">
                {{ $t("pages.org_unit.isLegalEntity") }}
              </span>
              <ElSwitch v-model="drawer.formData.isLegalEntity" size="small" />
            </div>
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ElFormItem
              :label="$t('pages.org_unit.registrationNumber')"
              prop="registrationNumber"
            >
              <ElInput
                v-model="drawer.formData.registrationNumber"
                :placeholder="$t('common.placeholder.input')"
                class="font-mono"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.org_unit.taxId')" prop="taxId">
              <ElInput
                v-model="drawer.formData.taxId"
                :placeholder="$t('common.placeholder.input')"
                class="font-mono"
                clearable
              />
            </ElFormItem>
          </div>

          <ElFormItem :label="$t('pages.org_unit.address')" prop="address" class="!mb-0">
            <ElInput
              v-model="drawer.formData.address"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>
        </div>

        <!-- 卡片 3：{{ $t("pages.org_unit.sectionDescriptionRemark") }} -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.org_unit.sectionDescriptionRemark") }}
          </div>
          <ElFormItem :label="$t('pages.org_unit.description')" prop="description">
            <ElInput
              v-model="drawer.formData.description"
              type="textarea"
              :rows="2"
              clearable
              :placeholder="$t('common.placeholder.input')"
            />
          </ElFormItem>

          <ElFormItem :label="$t('common.table.remark')" prop="remark" class="!mb-0">
            <ElInput
              v-model="drawer.formData.remark"
              type="textarea"
              :rows="2"
              clearable
              :placeholder="$t('common.placeholder.input')"
            />
          </ElFormItem>
        </div>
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
</template>

<script lang="ts" setup>
import { ref } from "vue";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerForm } from "@/components/Pro/composables/useDrawerForm";

import {
  fetchListOrgUnits,
  useCreateOrgUnit,
  useUpdateOrgUnit,
  fetchListUsers,
  orgUnitTypeList,
  orgUnitStatusList,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createOrgUnit } = useCreateOrgUnit();
const { mutateAsync: updateOrgUnit } = useUpdateOrgUnit();

const formRef = ref();
const orgUnitTreeData = ref<any[]>([]);
const userList = ref<any[]>([]);

const drawer = useDrawerForm({
  moduleKey: "pages.org_unit.moduleName",
  defaults: {
    name: "",
    code: "",
    parentId: undefined as number | undefined,
    leaderId: undefined as number | undefined,
    type: "",
    sortOrder: 1,
    status: "ON",
    isLegalEntity: false,
    registrationNumber: "",
    taxId: "",
    address: "",
    description: "",
    remark: "",
  },
  createFn: createOrgUnit,
  updateFn: (id, values) => updateOrgUnit({ id, values }),
  asyncSetup: async () => {
    try {
      const [orgResult, userResult] = await Promise.all([
        fetchListOrgUnits(new PaginationQuery({ formValues: { status: "ON" } })),
        fetchListUsers(new PaginationQuery({})),
      ]);
      orgUnitTreeData.value = orgResult.items || [];
      userList.value = userResult.items || [];
    } catch (error) {
      console.error("Failed to fetch options for OrgDrawer:", error);
      throw error;
    }
  },
});

// 表单验证规则
const formRules = {
  name: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  code: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  type: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
  sortOrder: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  status: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
};

// 包装 open：编辑模式下显式回填表单声明字段（避免 useDrawerForm 默认不回填导致编辑态空白）
function open(data?: { create?: boolean; row?: any }) {
  drawer.open(data, (row: any) => {
    if (!row) return;
    // 仅回填 defaults 声明的字段，不拷贝 id/createdAt 等不可变字段
    drawer.formData.name = row.name ?? "";
    drawer.formData.code = row.code ?? "";
    drawer.formData.parentId = row.parentId ?? undefined;
    drawer.formData.leaderId = row.leaderId ?? undefined;
    drawer.formData.type = row.type ?? "";
    drawer.formData.sortOrder = row.sortOrder ?? 1;
    drawer.formData.status = row.status ?? "ON";
    drawer.formData.isLegalEntity = !!row.isLegalEntity;
    drawer.formData.registrationNumber = row.registrationNumber ?? "";
    drawer.formData.taxId = row.taxId ?? "";
    drawer.formData.address = row.address ?? "";
    drawer.formData.description = row.description ?? "";
    drawer.formData.remark = row.remark ?? "";
  });
}

// 暴露方法给父组件
defineExpose({ open });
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
