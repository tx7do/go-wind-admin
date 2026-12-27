<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
    :close-guard="guard.allowClose"
  >
    <ElForm ref="formRef" :model="formData" :rules="formRules" label-position="top">
      <!-- 分组 1：基本信息 -->
      <div class="mb-5">
        <div class="tenant-section-header">
          <span class="tenant-section-title">{{ $t("pages.tenant.name") }} &amp; {{ $t("common.table.status") }}</span>
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.tenant.name')" prop="name" required>
            <ElInput v-model="formData.name" :placeholder="$t('common.placeholder.input')" clearable />
          </ElFormItem>

          <ElFormItem :label="$t('pages.tenant.code')" prop="code" required>
            <ElInput v-model="formData.code" :placeholder="$t('common.placeholder.input')" clearable />
          </ElFormItem>
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-3">
          <ElFormItem :label="$t('pages.tenant.type')" prop="type" required>
            <ElSelect
              v-model="formData.type"
              :placeholder="$t('common.placeholder.select')"
              filterable
              class="w-full"
            >
              <ElOption
                v-for="item in tenantTypeList"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
            </ElSelect>
          </ElFormItem>

          <ElFormItem :label="$t('pages.tenant.auditStatus')" prop="auditStatus" required>
            <ElSelect
              v-model="formData.auditStatus"
              :placeholder="$t('common.placeholder.select')"
              filterable
              class="w-full"
            >
              <ElOption
                v-for="item in tenantAuditStatusList"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
            </ElSelect>
          </ElFormItem>

          <ElFormItem :label="$t('common.table.status')" prop="status" required>
            <ElSelect
              v-model="formData.status"
              :placeholder="$t('common.placeholder.select')"
              filterable
              class="w-full"
            >
              <ElOption
                v-for="item in tenantStatusList"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
            </ElSelect>
          </ElFormItem>
        </div>

        <ElFormItem :label="$t('common.table.remark')">
          <ElInput
            v-model="formData.remark"
            type="textarea"
            :rows="2"
            :placeholder="$t('common.placeholder.input')"
          />
        </ElFormItem>
      </div>

      <!-- 分组 2：订阅配置 -->
      <div class="mb-5">
        <div class="tenant-section-header">
          <span class="tenant-section-title">{{ $t("pages.tenant.subscriptionPlan") }}</span>
        </div>

        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.tenant.subscriptionPlan')" prop="subscriptionPlan">
            <ElSelect
              v-model="formData.subscriptionPlan"
              :placeholder="$t('common.placeholder.select')"
              filterable
              clearable
              class="w-full"
            >
              <ElOption
                v-for="item in planOptions"
                :key="item.id"
                :label="item.name"
                :value="item.id"
              />
            </ElSelect>
          </ElFormItem>

          <ElFormItem :label="$t('pages.tenant.expiredAt')" prop="expiredAt">
            <ElDatePicker
              v-model="formData.expiredAt"
              type="datetime"
              :placeholder="$t('common.placeholder.select')"
              class="w-full"
            />
          </ElFormItem>
        </div>
      </div>

      <!-- 分组 3：用量与配额（编辑模式） -->
      <template v-if="!isCreate && usageData">
        <div class="mb-5">
          <div class="tenant-section-header justify-between">
            <span class="tenant-section-title">{{ $t("pages.tenant.usageSection") }}</span>
            <ElTag size="small" round type="primary" effect="light">
              {{ usageData.planName ?? $t("pages.tenant.usageNoPlan") }}
            </ElTag>
          </div>

          <div class="grid grid-cols-3 gap-3">
            <div class="tenant-kpi-card">
              <div class="tenant-kpi-label">{{ $t("pages.tenant.usageUserCount") }}</div>
              <div class="tenant-kpi-value">{{ Number(usageData.userCount ?? 0).toLocaleString() }}</div>
            </div>
            <div class="tenant-kpi-card">
              <div class="tenant-kpi-label">{{ $t("pages.tenant.usageStorage") }}</div>
              <div class="tenant-kpi-value">{{ formatBytes(usageData.storageUsedBytes ?? 0) }}</div>
            </div>
            <div class="tenant-kpi-card">
              <div class="tenant-kpi-label">{{ $t("pages.tenant.usageApiCalls") }}</div>
              <div class="tenant-kpi-value">{{ Number(usageData.apiCallCount ?? 0).toLocaleString() }}</div>
            </div>
          </div>

          <div v-if="usageData.quotas && usageData.quotas.length" class="mt-4 flex flex-col gap-3">
            <div v-for="(q, idx) in usageData.quotas" :key="idx" class="tenant-quota-item">
              <div class="mb-1.5 flex items-center justify-between text-xs">
                <span class="font-medium text-[color:var(--el-text-color-primary)]">
                  {{ getQuotaLabel(q.quotaType) }}
                </span>
                <span class="font-mono tabular-nums text-[color:var(--el-text-color-secondary)]">
                  {{ formatQuotaValue(q.quotaType, getQuotaCurrent(q.quotaType)) }}
                  <span class="mx-1 opacity-50">/</span>
                  {{ formatQuotaValue(q.quotaType, q.quotaValue ?? 0) }}
                </span>
              </div>
              <ElProgress
                :percentage="getQuotaPercent(q.quotaType, q.quotaValue ?? 0)"
                :status="getQuotaStatus(q.quotaType, q.quotaValue ?? 0)"
                :stroke-width="6"
              />
            </div>
          </div>
        </div>

        <!-- 危险操作区 -->
        <div class="tenant-danger-box">
          <div class="min-w-0 flex-1">
            <div class="text-xs font-semibold text-[color:var(--el-color-danger)]">
              {{ $t("pages.tenant.cleanupData") }}
            </div>
            <div class="mt-0.5 text-xs text-[color:var(--el-text-color-secondary)]">
              {{ $t("pages.tenant.cleanupConfirmDesc") }}
            </div>
          </div>
          <ElPopconfirm
            :title="$t('pages.tenant.cleanupConfirmTitle')"
            confirm-button-type="danger"
            @confirm="handleCleanup"
          >
            <template #reference>
              <ElButton type="danger" plain size="small" :loading="cleanupLoading" class="shrink-0">
                {{ $t("pages.tenant.cleanupData") }}
              </ElButton>
            </template>
          </ElPopconfirm>
        </div>
      </template>

      <!-- 管理员设置（仅创建时显示） -->
      <ElDivider v-if="isCreate">{{ $t("pages.tenant.adminSetting") }}</ElDivider>

      <ElFormItem
        v-if="isCreate"
        :label="$t('pages.tenant.adminUserName')"
        prop="user.username"
        required
      >
        <ElInput
          v-model="formData.user.username"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem
        v-if="isCreate"
        :label="$t('pages.tenant.adminPassword')"
        prop="password"
        required
      >
        <ElInput
          v-model="formData.password"
          :type="adminPwdVisible ? 'text' : 'password'"
          :placeholder="$t('common.placeholder.input')"
        >
          <template #suffix>
            <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
            <PasswordToggle v-model="adminPwdVisible" />
          </template>
        </ElInput>
      </ElFormItem>

      <ElFormItem
        v-if="isCreate"
        :label="$t('pages.tenant.adminPasswordConfirm')"
        prop="passwordConfirm"
        required
      >
        <ElInput
          v-model="formData.passwordConfirm"
          :type="adminPwdConfirmVisible ? 'text' : 'password'"
          :placeholder="$t('common.placeholder.input')"
        >
          <template #suffix>
            <PasswordToggle v-model="adminPwdConfirmVisible" />
          </template>
        </ElInput>
      </ElFormItem>

      <ElFormItem
        v-if="isCreate"
        :label="$t('pages.tenant.adminMobile')"
        prop="user.mobile"
        required
      >
        <ElInput
          v-model="formData.user.mobile"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>

      <ElFormItem v-if="isCreate" :label="$t('pages.tenant.adminEmail')" prop="user.email" required>
        <ElInput
          v-model="formData.user.email"
          :placeholder="$t('common.placeholder.input')"
          clearable
        />
      </ElFormItem>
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
import { computed, ref, watch } from "vue";

import { ElMessage } from "element-plus";
import type { FormInstance, FormRules } from "element-plus";

import {
  tenantAuditStatusList,
  tenantStatusList,
  tenantTypeList,
  useCreateTenantWithAdminUser,
  useUpdateTenant,
  fetchTenantUsage,
  useCleanupTenantData,
  fetchListTenants,
  fetchListPlans,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import type { identityservicev1_Plan as Plan } from "@/api/generated/admin/service/v1";
import type { identityservicev1_Tenant as Tenant } from "@/api/generated/admin/service/v1";
import { $t } from "@go-wind/admin-element";
import { DRAWER_WIDTH } from "@/constants";
import { injectProModalApi } from "@/components/Pro";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

// 通过 inject 获取列表页传入的 modalApi
const modalApi = injectProModalApi();

// 注意：不能使用 modalApi.getData()，其内部对 toRaw(store).sharedData 取值会丢失响应式，
// 导致多次 open（新增↔编辑切换、编辑不同租户）时 data/isCreate 停留在首次快照，造成串数据。
// 这里直接读取响应式的 store.sharedData。
const data = computed(() => modalApi.store.sharedData as { create?: boolean; row?: Tenant });
const isCreate = computed(() => !!data.value.create);

// 管理员密码字段的明文开关（PasswordToggle 眼睛，见模板注释）
const adminPwdVisible = ref(false);
const adminPwdConfirmVisible = ref(false);

const visible = computed({
  get: () => modalApi.store.isOpen,
  set: (v) => {
    if (!v) modalApi.close();
  },
});

const { mutateAsync: createTenantWithAdminUserMut } = useCreateTenantWithAdminUser();
const { mutateAsync: updateTenantMut } = useUpdateTenant();

// 编辑模式下按需加载租户用量数据（usageData）。
// 不在 setup 顶层发起请求：仅当抽屉打开且选中真实租户行时，用 fetchTenantUsage 命令式拉取，
// 避免 row.id 为空时以 id=0 发请求触发 400。与 vue-vben 实现保持一致。
const usageData = ref<any>(null);
const cleanupLoading = ref(false);
const { mutateAsync: cleanupMut } = useCleanupTenantData();

// 辅助函数：兼容字符串枚举（protojson）与数字枚举（旧版）
function normalizeQuotaType(qt: any): "USER_LIMIT" | "STORAGE" | "API_CALL" | "" {
  if (qt === "USER_LIMIT" || qt === 1) return "USER_LIMIT";
  if (qt === "STORAGE" || qt === 2) return "STORAGE";
  if (qt === "API_CALL" || qt === 3) return "API_CALL";
  return "";
}
function formatBytes(bytes: number | string): string {
  const value = Number(bytes ?? 0);
  if (!Number.isFinite(value) || value <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  const idx = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1);
  const num = value / Math.pow(1024, idx);
  return `${num >= 10 || idx === 0 ? num.toFixed(0) : num.toFixed(1)} ${units[idx]}`;
}
function getQuotaLabel(qt: any): string {
  const key = normalizeQuotaType(qt);
  if (key === "USER_LIMIT") return $t("pages.tenant.usageUserCount");
  if (key === "STORAGE") return $t("pages.tenant.usageStorage");
  if (key === "API_CALL") return $t("pages.tenant.usageApiCalls");
  return $t("pages.tenant.quotaType");
}
function getQuotaCurrent(qt: any): number {
  const ud = usageData.value as any;
  if (!ud) return 0;
  const key = normalizeQuotaType(qt);
  if (key === "USER_LIMIT") return Number(ud.userCount ?? 0);
  if (key === "STORAGE") return Number(ud.storageUsedBytes ?? 0);
  if (key === "API_CALL") return Number(ud.apiCallCount ?? 0);
  return 0;
}
function formatQuotaValue(qt: any, val: number | string): string {
  if (normalizeQuotaType(qt) === "STORAGE") return formatBytes(val);
  return Number(val ?? 0).toLocaleString();
}
function getQuotaPercent(qt: any, limit: number | string): number {
  const current = getQuotaCurrent(qt);
  const numLimit = Number(limit ?? 0);
  if (numLimit <= 0) return 0;
  return Math.min(100, Math.round((current / numLimit) * 100));
}
function getQuotaStatus(qt: any, limit: number | string): "" | "warning" | "exception" {
  const pct = getQuotaPercent(qt, limit);
  if (pct >= 95) return "exception";
  if (pct >= 80) return "warning";
  return "";
}

async function handleCleanup() {
  if (!data.value.row?.id) return;
  try {
    cleanupLoading.value = true;
    await cleanupMut({ id: data.value.row.id });
    ElMessage.success($t("pages.tenant.cleanupSuccess"));
    modalApi.close();
  } catch (err: any) {
    ElMessage.error(err?.message || $t("pages.tenant.cleanupFailed"));
  } finally {
    cleanupLoading.value = false;
  }
}

// 加载状态
const loading = ref(false);

// 套餐下拉选项（订阅套餐）
const planOptions = ref<(Plan & { id: string; name?: string })[]>([]);

// 表单数据
const formData = ref({
  name: "",
  code: "",
  type: "PAID",
  auditStatus: "APPROVED",
  status: "ON",
  remark: "",
  subscriptionPlan: undefined as string | undefined,
  expiredAt: "" as string,
  user: {
    username: "",
    mobile: "",
    email: "",
  },
  password: "",
  passwordConfirm: "",
});

const formRef = ref<FormInstance>();

// 表单校验规则（补齐 required + 格式校验，与 React 版对齐）
const formRules: FormRules = {
  name: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  code: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  type: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
  auditStatus: [
    { required: true, message: $t("common.validation.selectRequired"), trigger: "change" },
  ],
  status: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
  "user.username": [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  "user.mobile": [
    { required: true, message: $t("common.validation.required"), trigger: "blur" },
    {
      pattern: /^1[3-9]\d{9}$/,
      message: $t("common.validation.phoneFormat"),
      trigger: "blur",
    },
  ],
  "user.email": [
    { required: true, message: $t("common.validation.required"), trigger: "blur" },
    { type: "email", message: $t("common.validation.email"), trigger: "blur" },
  ],
  password: [
    { required: true, message: $t("common.validation.required"), trigger: "blur" },
    { min: 6, message: $t("common.validation.passwordMin"), trigger: "blur" },
  ],
  passwordConfirm: [
    { required: true, message: $t("common.validation.required"), trigger: "blur" },
    { min: 6, message: $t("common.validation.passwordMin"), trigger: "blur" },
  ],
};

// 弹窗标题
const title = computed(() =>
  isCreate.value
    ? $t("common.modal.create", { moduleName: $t("pages.tenant.moduleName") })
    : $t("common.modal.update", { moduleName: $t("pages.tenant.moduleName") })
);

// 监听弹窗打开/关闭
// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const guard = useDrawerCloseGuard(() => ({ ...formData.value }));

watch(visible, async (val) => {
  if (val) {
    if (!isCreate.value && data.value.row) {
      // 编辑模式
      const row = data.value.row;
      formData.value = {
        name: row.name || "",
        code: row.code || "",
        type: row.type || "PAID",
        auditStatus: row.auditStatus || "APPROVED",
        status: row.status || "ON",
        remark: row.remark || "",
        subscriptionPlan: row.planId,
        expiredAt: "",
        user: {
          username: "",
          mobile: "",
          email: "",
        },
        password: "",
        passwordConfirm: "",
      };

      // 加载该租户的用量与配额对比数据
      // 仅当存在真实租户 ID 时按需拉取，避免 id=0 触发 400
      const rowId = data.value.row?.id;
      if (rowId) {
        try {
          const res = await fetchTenantUsage({ id: rowId });
          usageData.value = res ?? null;
        } catch (error) {
          console.error("加载租户用量失败", error);
          usageData.value = null;
        }
      } else {
        usageData.value = null;
      }
    } else {
      // 创建模式
      resetForm();
      usageData.value = null;
    }

    // 加载套餐下拉选项（订阅套餐）
    try {
      const res = await fetchListPlans(new PaginationQuery({ paging: { page: 1, pageSize: 100 } }));
      planOptions.value = (res.items || []) as (Plan & { id: string; name?: string })[];
    } catch (err) {
      console.error("Failed to load plan options:", err);
      planOptions.value = [];
    }

    // 填充完成后记录基线快照（回填不算脏）
    guard.syncBaseline();
  } else {
    // ProModal 关闭时自动重置表单
    resetForm();
  }
});

// 重置表单
const resetForm = () => {
  formData.value = {
    name: "",
    code: "",
    type: "PAID",
    auditStatus: "APPROVED",
    status: "ON",
    remark: "",
    subscriptionPlan: undefined,
    expiredAt: "",
    user: {
      username: "",
      mobile: "",
      email: "",
    },
    password: "",
    passwordConfirm: "",
  };
};

// 关闭弹窗
const handleClose = () => {
  modalApi.close();
  resetForm();
};

// 提交表单
const handleSubmit = async () => {
  try {
    loading.value = true;

    // 表单校验（required + 手机/邮箱格式 + 密码长度，由 formRules 驱动）
    if (!formRef.value) return;
    await formRef.value.validate();

    if (isCreate.value) {
      await createTenantWithAdminUser();
    } else {
      await updateTenant();
    }

    // 成功回调
    modalApi.close();
  } catch (error) {
    console.error("Submit error:", error);
  } finally {
    loading.value = false;
  }
};

// 创建租户和管理员用户
async function createTenantWithAdminUser() {
  // 检查密码和确认密码是否一致
  if (formData.value.password !== formData.value.passwordConfirm) {
    ElMessage.error($t("common.notification.password_mismatch"));
    return;
  }

  // 检查租户编码是否存在
  try {
    const result = await fetchListTenants(
      new PaginationQuery({ formValues: { code: formData.value.code } })
    );
    if (result.items && result.items.length > 0) {
      // 查询成功且存在重复，提示编码已存在
      ElMessage.error($t("pages.tenant.tenant_code_exists"));
      return;
    }
  } catch (error) {
    // 查询本身失败（网络/500 等），不能误判为编码已存在
    console.error("校验租户编码唯一性失败", error);
    ElMessage.error($t("common.operationFailed"));
    return;
  }

  await createTenantWithAdminUserMut({
    tenant: {
      name: formData.value.name,
      code: formData.value.code,
      type: formData.value.type as any,
      auditStatus: formData.value.auditStatus as any,
      status: formData.value.status as any,
      remark: formData.value.remark,
      // proto Timestamp 只接受 RFC3339；Date 经 toJSON 序列化即为 ISO 串
      expiredAt: formData.value.expiredAt || undefined,
      planId: formData.value.subscriptionPlan || undefined,
    },
    user: formData.value.user as any,
    password: formData.value.password,
  });

  ElMessage.success($t("common.notification.create_success"));
}

// 更新租户
async function updateTenant() {
  if (!data.value.row?.id) {
    ElMessage.error($t("common.notification.update_failed"));
    return;
  }

  await updateTenantMut({
    id: data.value.row!.id,
    values: {
      name: formData.value.name,
      code: formData.value.code,
      type: formData.value.type,
      auditStatus: formData.value.auditStatus,
      status: formData.value.status,
      remark: formData.value.remark,
      planId: formData.value.subscriptionPlan,
      // proto Timestamp 只接受 RFC3339；空串会触发 protojson 400
      expiredAt: formData.value.expiredAt || undefined,
    },
  });

  ElMessage.success($t("common.notification.update_success"));
}
</script>

<style scoped>
.drawer-footer {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}

.tenant-section-header {
  display: flex;
  align-items: center;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.tenant-section-title {
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: var(--el-text-color-secondary);
}

.tenant-kpi-card {
  padding: 12px 14px;
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
  border: 1px solid var(--el-border-color-lighter);
}

.tenant-kpi-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.tenant-kpi-value {
  margin-top: 4px;
  font-size: 18px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-primary);
}

.tenant-quota-item {
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
  border: 1px solid var(--el-border-color-lighter);
}

.tenant-danger-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid color-mix(in srgb, var(--el-color-danger) 35%, transparent);
  background: color-mix(in srgb, var(--el-color-danger) 6%, transparent);
}
</style>
