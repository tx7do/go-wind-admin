<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import dayjs from 'dayjs';

import {
  Button,
  Popconfirm,
  Progress,
  Tag,
  notification,
} from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  fetchListPlans,
  fetchTenantUsage,
  PaginationQuery,
  tenantAuditStatusList,
  tenantStatusList,
  tenantTypeList,
  useCreateTenantWithAdminUser,
  useTenantExists,
  useUpdateTenant,
  useCleanupTenantData,
} from '#/api';

const { mutateAsync: doCreateTenant } = useCreateTenantWithAdminUser();
const { mutateAsync: doUpdateTenant } = useUpdateTenant();
const { mutateAsync: tenantExists } = useTenantExists();
const { mutateAsync: cleanupMut } = useCleanupTenantData();

const data = ref();
const usageData = ref<any>(null);
const cleanupLoading = ref(false);

// 辅助函数：兼容字符串枚举（protojson）与数字枚举（旧版）
function normalizeQuotaType(qt: any): 'USER_LIMIT' | 'STORAGE' | 'API_CALL' | '' {
  if (qt === 'USER_LIMIT' || qt === 1) return 'USER_LIMIT';
  if (qt === 'STORAGE' || qt === 2) return 'STORAGE';
  if (qt === 'API_CALL' || qt === 3) return 'API_CALL';
  return '';
}
function formatBytes(bytes: number | string | undefined): string {
  const value = Number(bytes ?? 0);
  if (!Number.isFinite(value) || value <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const idx = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1);
  const num = value / Math.pow(1024, idx);
  return `${num >= 10 || idx === 0 ? num.toFixed(0) : num.toFixed(1)} ${units[idx]}`;
}
function getQuotaLabel(qt: any): string {
  const key = normalizeQuotaType(qt);
  if (key === 'USER_LIMIT') return $t('page.tenant.usageUserCount');
  if (key === 'STORAGE') return $t('page.tenant.usageStorage');
  if (key === 'API_CALL') return $t('page.tenant.usageApiCalls');
  return $t('page.tenant.quotaType');
}
function getQuotaCurrent(qt: any): number {
  const ud = usageData.value as any;
  if (!ud) return 0;
  const key = normalizeQuotaType(qt);
  if (key === 'USER_LIMIT') return Number(ud.userCount ?? 0);
  if (key === 'STORAGE') return Number(ud.storageUsedBytes ?? 0);
  if (key === 'API_CALL') return Number(ud.apiCallCount ?? 0);
  return 0;
}
function formatQuotaValue(qt: any, val: number | string): string {
  if (normalizeQuotaType(qt) === 'STORAGE') return formatBytes(val);
  return Number(val ?? 0).toLocaleString();
}
function getQuotaPercent(qt: any, limit: number | string): number {
  const current = getQuotaCurrent(qt);
  const numLimit = Number(limit ?? 0);
  if (numLimit <= 0) return 0;
  return Math.min(100, Math.round((current / numLimit) * 100));
}
function getQuotaStatus(qt: any, limit: number | string): 'normal' | 'active' | 'exception' {
  const pct = getQuotaPercent(qt, limit);
  if (pct >= 95) return 'exception';
  if (pct >= 80) return 'active';
  return 'normal';
}

async function handleCleanup() {
  // eslint-disable-next-line @typescript-messages/no-explicit-any
  const rowId = (data.value?.row as any)?.id;
  if (!rowId) return;
  try {
    cleanupLoading.value = true;
    await cleanupMut({ id: rowId });
    notification.success({ message: $t('page.tenant.cleanupSuccess') });
    drawerApi.close();
  } catch (err: any) {
    notification.error({
      message: err?.message || $t('page.tenant.cleanupFailed'),
    });
  } finally {
    cleanupLoading.value = false;
  }
}

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.tenant.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.tenant.moduleName') }),
);
// const isCreate = computed(() => data.value?.create);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  layout: 'vertical',
  wrapperClass: 'grid-cols-1 sm:grid-cols-6 gap-x-4',
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.tenant.name'),
      formItemClass: 'sm:col-span-3',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.tenant.code'),
      formItemClass: 'sm:col-span-3',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.tenant.type'),
      formItemClass: 'sm:col-span-2',
      defaultValue: 'PAID',
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: tenantTypeList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
      rules: 'selectRequired',
    },
    {
      component: 'Select',
      fieldName: 'auditStatus',
      label: $t('page.tenant.auditStatus'),
      formItemClass: 'sm:col-span-2',
      defaultValue: 'APPROVED',
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: tenantAuditStatusList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
      rules: 'selectRequired',
    },
    {
      component: 'Select',
      fieldName: 'status',
      formItemClass: 'sm:col-span-2',
      defaultValue: 'ON',
      label: $t('ui.table.status'),
      rules: 'selectRequired',
      componentProps: {
        options: tenantStatusList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Textarea',
      fieldName: 'remark',
      label: $t('ui.table.remark'),
      formItemClass: 'sm:col-span-6',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
        autoSize: { minRows: 2, maxRows: 4 },
      },
    },

    {
      component: 'ApiSelect',
      fieldName: 'planId',
      label: $t('page.tenant.subscriptionPlan'),
      formItemClass: 'sm:col-span-3',
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        showSearch: true,
        allowClear: true,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        labelField: 'name',
        valueField: 'id',
        api: async () => {
          const result = await fetchListPlans(
            new PaginationQuery({
              formValues: {},
            }),
          );
          return result.items;
        },
      },
    },

    {
      component: 'DatePicker',
      fieldName: 'expiredAt',
      label: $t('page.tenant.expiredAt'),
      formItemClass: 'sm:col-span-3',
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
      },
    },

    {
      component: 'Divider',
      fieldName: 'divider1',
      formItemClass: 'sm:col-span-6',
      hideLabel: true,
      dependencies: {
        show: (_values) => {
          return data.value?.create;
        },
        triggerFields: ['type'],
      },
      renderComponentContent() {
        return {
          default: () => $t('page.tenant.adminSetting'),
        };
      },
    },

    {
      component: 'Input',
      fieldName: 'user.username',
      label: $t('page.tenant.adminUserName'),
      formItemClass: 'sm:col-span-6',
      rules: 'required',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      dependencies: {
        show: (_values) => {
          return data.value?.create;
        },
        triggerFields: ['type'],
      },
    },

    {
      component: 'VbenInputPassword',
      fieldName: 'password',
      label: $t('page.tenant.adminPassword'),
      formItemClass: 'sm:col-span-3',
      rules: 'required',
      componentProps: {
        passwordStrength: true,
        placeholder: $t('ui.placeholder.input'),
      },
      dependencies: {
        show: (_values) => {
          return data.value?.create;
        },
        triggerFields: ['type'],
      },
    },

    {
      component: 'VbenInputPassword',
      fieldName: 'passwordConfirm',
      label: $t('page.tenant.adminPasswordConfirm'),
      formItemClass: 'sm:col-span-3',
      rules: 'required',
      componentProps: {
        passwordStrength: true,
        placeholder: $t('ui.placeholder.input'),
      },
      dependencies: {
        show: (_values) => {
          return data.value?.create;
        },
        triggerFields: ['type'],
      },
    },

    {
      component: 'Input',
      fieldName: 'user.mobile',
      label: $t('page.tenant.adminMobile'),
      formItemClass: 'sm:col-span-3',
      rules: 'required',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      dependencies: {
        show: (_values) => {
          return data.value?.create;
        },
        triggerFields: ['type'],
      },
    },

    {
      component: 'Input',
      fieldName: 'user.email',
      label: $t('page.tenant.adminEmail'),
      formItemClass: 'sm:col-span-3',
      rules: 'required',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      dependencies: {
        show: (_values) => {
          return data.value?.create;
        },
        triggerFields: ['type'],
      },
    },
  ],
});

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const closeGuard = useFormCloseGuard(baseFormApi);

const [Drawer, drawerApi] = useVbenDrawer({
  onBeforeClose: () => closeGuard.onBeforeClose(),
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {

    // 校验输入的数据
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }

    setLoading(true);

    // 获取表单数据
    const values = await baseFormApi.getValues();


    await (data.value?.create
      ? createTenantWithAdminUser(values)
      : updateTenant(values));
  },

  async onOpenChange(isOpen: boolean) {
    if (isOpen) {
      // 获取传入的数据
      data.value = drawerApi.getData<Record<string, any>>();

      // 为表单赋值
      await baseFormApi.setValues(data.value?.row);
      await closeGuard.syncBaseline();

      // 编辑模式下加载该租户的用量与配额对比数据
      // eslint-disable-next-line @typescript-messages/no-explicit-any
      const rowId = (data.value?.row as any)?.id;
      if (!data.value?.create && rowId) {
        fetchTenantUsage({ id: rowId } as any)
          .then((res: any) => {
            usageData.value = res ?? null;
          })
          .catch(() => {
            usageData.value = null;
          });
      } else {
        usageData.value = null;
      }

      setLoading(false);

    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}

// async function createTenant(values: any) {
//
//   try {
//     await tenantStore.createTenant(values);
//
//     notification.success({
//       message: $t('ui.notification.create_success'),
//     });
//   } catch {
//     notification.error({
//       message: $t('ui.notification.create_failed'),
//     });
//   } finally {
//     // 关闭窗口
//     drawerApi.close();
//     setLoading(false);
//   }
// }

async function createTenantWithAdminUser(values: any) {

  // 检查密码和确认密码是否一致
  if (values.password !== values.passwordConfirm) {
    notification.error({
      message: $t('ui.notification.password_mismatch'),
    });
    setLoading(false);
    return;
  }

  // 检查租户编码是否存在
  try {
    await tenantExists({ code: values.code, name: values.name });
  } catch (error) {
    console.error('Failed to check tenant existence:', error);
    notification.error({
      message: $t('page.tenant.tenant_code_exists'),
    });
    setLoading(false);
    return;
  }

  try {
    await doCreateTenant({
      tenant: {
        name: values.name,
        code: values.code,
        type: values.type,
        auditStatus: values.auditStatus,
        status: values.status,
        remark: values.remark,
        // proto Timestamp 只接受 RFC3339；DatePicker 值为 dayjs，需显式转 ISO 串
        expiredAt: values.expiredAt
          ? dayjs(values.expiredAt).toISOString()
          : undefined,
        planId: values.planId || undefined,
      },
      user: values.user,
      password: values.password,
    });

    notification.success({
      message: $t('ui.notification.create_success'),
    });
    closeGuard.markClean();
  } catch (error) {
    console.error('Failed to create tenant with admin user:', error);
    notification.error({
      message: $t('ui.notification.create_failed'),
    });
  } finally {
    // 关闭窗口
    drawerApi.close();
    setLoading(false);
  }
}

async function updateTenant(values: any) {

  try {
    // 仅透传有效的 Tenant 字段，剔除 divider1/user/password 等纯 UI 或子对象字段，
    // 避免其进入 updateMask 导致后端 field mask 校验失败
    await doUpdateTenant({
      id: data.value.row.id,
      values: {
        name: values.name,
        code: values.code,
        type: values.type,
        auditStatus: values.auditStatus,
        status: values.status,
        remark: values.remark,
        // proto 字段为 plan_id（json_name: planId），与表单字段同名直取
        planId: values.planId || undefined,
        // proto Timestamp 只接受 RFC3339；未动过时是服务端 RFC3339 串，动过则是 dayjs
        expiredAt: values.expiredAt
          ? dayjs(values.expiredAt).toISOString()
          : undefined,
      },
    });

    notification.success({
      message: $t('ui.notification.update_success'),
    });
    closeGuard.markClean();
  } catch (error) {
    console.error('Failed to update tenant:', error);
    notification.error({
      message: $t('ui.notification.update_failed'),
    });
  } finally {
    // 关闭窗口
    drawerApi.close();
    setLoading(false);
  }
}
</script>

<template>
  <Drawer :title="getTitle" class="w-full max-w-[640px]">
    <BaseForm />
    <template v-if="!data?.create && usageData">
      <div class="mt-5 mb-5">
        <div class="mb-3 flex items-center justify-between border-b border-border pb-2">
          <span class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
            {{ $t('page.tenant.usageSection') }}
          </span>
          <Tag color="blue" :bordered="false" class="!m-0 !rounded-full !text-[11px]">
            {{ usageData.planName ?? $t('page.tenant.usageNoPlan') }}
          </Tag>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div class="rounded-xl border border-border bg-muted/40 px-3.5 py-3">
            <div class="text-xs text-muted-foreground">{{ $t('page.tenant.usageUserCount') }}</div>
            <div class="mt-1 font-mono text-lg font-semibold tabular-nums text-foreground">
              {{ Number(usageData.userCount ?? 0).toLocaleString() }}
            </div>
          </div>
          <div class="rounded-xl border border-border bg-muted/40 px-3.5 py-3">
            <div class="text-xs text-muted-foreground">{{ $t('page.tenant.usageStorage') }}</div>
            <div class="mt-1 font-mono text-lg font-semibold tabular-nums text-foreground">
              {{ formatBytes(usageData.storageUsedBytes) }}
            </div>
          </div>
          <div class="rounded-xl border border-border bg-muted/40 px-3.5 py-3">
            <div class="text-xs text-muted-foreground">{{ $t('page.tenant.usageApiCalls') }}</div>
            <div class="mt-1 font-mono text-lg font-semibold tabular-nums text-foreground">
              {{ Number(usageData.apiCallCount ?? 0).toLocaleString() }}
            </div>
          </div>
        </div>

        <div v-if="usageData.quotas && usageData.quotas.length" class="mt-4 flex flex-col gap-3">
          <div
            v-for="(q, idx) in usageData.quotas"
            :key="idx"
            class="rounded-xl border border-border bg-muted/40 px-3 py-2.5"
          >
            <div class="mb-1.5 flex items-center justify-between text-xs">
              <span class="font-medium text-foreground">{{ getQuotaLabel(q.quotaType) }}</span>
              <span class="font-mono tabular-nums text-muted-foreground">
                {{ formatQuotaValue(q.quotaType, getQuotaCurrent(q.quotaType)) }}
                <span class="mx-1 opacity-50">/</span>
                {{ formatQuotaValue(q.quotaType, q.quotaValue ?? 0) }}
              </span>
            </div>
            <Progress
              :percent="getQuotaPercent(q.quotaType, q.quotaValue ?? 0)"
              :status="getQuotaStatus(q.quotaType, q.quotaValue ?? 0)"
              size="small"
            />
          </div>
        </div>
      </div>

      <div class="flex items-center justify-between gap-3 rounded-xl border border-destructive/35 bg-destructive/5 px-3.5 py-3">
        <div class="min-w-0 flex-1">
          <div class="text-xs font-semibold text-destructive">
            {{ $t('page.tenant.cleanupData') }}
          </div>
          <div class="mt-0.5 text-xs text-muted-foreground">
            {{ $t('page.tenant.cleanupConfirmDesc') }}
          </div>
        </div>
        <Popconfirm
          :title="$t('page.tenant.cleanupConfirmTitle')"
          :description="$t('page.tenant.cleanupConfirmDesc')"
          ok-type="danger"
          @confirm="handleCleanup"
        >
          <Button danger size="small" :loading="cleanupLoading" class="shrink-0">
            {{ $t('page.tenant.cleanupData') }}
          </Button>
        </Popconfirm>
      </div>
    </template>
  </Drawer>
</template>
