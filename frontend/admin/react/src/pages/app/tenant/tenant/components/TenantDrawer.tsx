import React, { useEffect, useRef, useState } from 'react';
import { DrawerForm, ProFormText, ProFormSelect, ProFormTextArea, ProFormDateTimePicker } from '@ant-design/pro-components';
import type { ProFormInstance } from '@ant-design/pro-components';
import { Button, message, Popconfirm, Progress, Tag } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { useUpdateTenant, useCreateTenantWithAdminUser, useGetTenantUsage, useCleanupTenantData } from '@/api/hooks/tenant';
import { toProtoTimestamp } from '@/utils/datetime';
import { fetchListPlans } from '@/api/hooks/plan';
import { PaginationQuery } from '@go-wind/admin-react';
import type {
  identityservicev1_Tenant,
  identityservicev1_Tenant_Type,
  identityservicev1_Tenant_Status,
  identityservicev1_Tenant_AuditStatus,
} from '@/api/generated/admin/service/v1';
import {
  getTenantTypeOptions,
  getAuditStatusOptions,
  getTenantStatusOptions,
  SELECT_FILTER_PROPS,
} from '../constants';

interface TenantDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: identityservicev1_Tenant;
  onClose: () => void;
  onSuccess: () => void;
}

function formatBytes(bytes: number | string | undefined): string {
  const value = Number(bytes ?? 0);
  if (!Number.isFinite(value) || value <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const idx = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1);
  const num = value / Math.pow(1024, idx);
  return `${num >= 10 || idx === 0 ? num.toFixed(0) : num.toFixed(1)} ${units[idx]}`;
}

/**
 * 租户编辑/创建 Drawer 组件（垂直分组布局 + 3 列 KPI 用量卡 + 危险操作区）
 */
const TenantDrawer: React.FC<TenantDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('tenant');
  const queryClient = useQueryClient();
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);

  const updateMutation = useUpdateTenant();
  const createMutation = useCreateTenantWithAdminUser();

  // 编辑模式下加载租户用量与配额对比数据。
  const usageQuery = useGetTenantUsage(
    { id: data?.id },
    { enabled: open && mode === 'edit' && !!data?.id },
  );
  const cleanupMutation = useCleanupTenantData();

  // 套餐下拉数据
  const [planOptions, setPlanOptions] = useState<{ label: string; value: string }[]>([]);

  // 打开抽屉时加载套餐目录下拉
  useEffect(() => {
    if (open) {
      fetchListPlans(new PaginationQuery({ formValues: {} }))
        .then((res) => {
          const options = (res.items || []).map((item: any) => ({
            label: item.name,
            value: item.id,
          }));
          setPlanOptions(options);
        })
        .catch(() => setPlanOptions([]));
    }
  }, [open]);

  // 当 Drawer 打开时，设置表单初始值
  useEffect(() => {
    if (open) {
      setTimeout(() => {
        if (mode === 'edit' && data && formRef.current) {
          formRef.current.setFieldsValue({
            name: data.name,
            code: data.code,
            tenantType: data.type,
            auditStatus: data.auditStatus,
            status: data.status,
            planId: data.planId,
            expiredAt: data.expiredAt,
            remark: data.remark,
          });
        } else if (formRef.current) {
          // 创建模式下的默认值
          formRef.current.setFieldsValue({
            tenantType: 'PAID',
            auditStatus: 'APPROVED',
            status: 'ON',
          });
        }
      }, 0);
    }
  }, [open, mode, data]);

  // 提交处理
  const handleSubmit = async (values: any) => {
    try {
      if (mode === 'create') {
        // 检查密码和确认密码是否一致
        if (values.password !== values.passwordConfirm) {
          message.error(t('passwordMismatch'));
          return false;
        }

        // 创建租户及管理员用户
        await createMutation.mutateAsync({
          tenant: {
            name: values.name,
            code: values.code,
            type: values.tenantType as identityservicev1_Tenant_Type,
            auditStatus: values.auditStatus as identityservicev1_Tenant_AuditStatus,
            status: values.status as identityservicev1_Tenant_Status,
            planId: values.planId,
            expiredAt: toProtoTimestamp(values.expiredAt),
            remark: values.remark,
          },
          user: {
            username: values.username,
            mobile: values.mobile,
            email: values.email,
            orgUnitIds: undefined,
            orgUnitNames: undefined,
            positionIds: undefined,
            positionNames: undefined,
            roleIds: undefined,
            roles: undefined,
            roleNames: undefined,
          },
          password: values.password,
        });
        message.success(t('createSuccess'));
      } else {
        // 更新租户
        if (!data?.id) {
          message.error(t('tenantIdMissing'));
          return false;
        }
        await updateMutation.mutateAsync({
          id: data.id,
          values: {
            name: values.name,
            code: values.code,
            type: values.tenantType as identityservicev1_Tenant_Type,
            auditStatus: values.auditStatus as identityservicev1_Tenant_AuditStatus,
            status: values.status as identityservicev1_Tenant_Status,
            planId: values.planId,
            expiredAt: toProtoTimestamp(values.expiredAt),
            remark: values.remark,
          },
        });
        message.success(t('updateSuccess'));
      }

      // 刷新列表
      queryClient.invalidateQueries({ queryKey: ['listTenants'] });

      // 重置表单并关闭
      formRef.current?.resetFields();
      onSuccess();
      onClose();

      return true;
    } catch (error: any) {
      message.error(error.message || (mode === 'create' ? t('createFailed') : t('updateFailed')));
      return false;
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onValuesChange={handleValuesChange}
      initialValues={{
        tenantType: 'PAID',
        auditStatus: 'APPROVED',
        status: 'ON',
      }}
      onFinish={handleSubmit}
      submitter={{
        render: (_, dom) => [
          <Button key="reset" onClick={() => formRef.current?.resetFields()}>
            {t('reset')}
          </Button>,
          ...dom,
        ],
      }}
      drawerProps={{
        destroyOnHidden: true,
        onClose: guardClose,
        size: 620,
      }}
      layout="vertical"
    >
      {/* 分组 1：基本信息 */}
      <div className="mb-5">
        <div
          className="mb-3 pb-2 text-xs font-semibold tracking-wider uppercase"
          style={{
            color: 'var(--gowind-secondary-text)',
            borderBottom: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          {t('name')} &amp; {t('status')}
        </div>

        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ProFormText
            name="name"
            label={t('name')}
            placeholder={t('namePlaceholder')}
            rules={[
              { required: true, message: t('requiredName') },
              { max: 50, message: t('maxChars', { max: 50 }) },
            ]}
            fieldProps={{ allowClear: true }}
          />

          <ProFormText
            name="code"
            label={t('code')}
            placeholder={t('codePlaceholder')}
            rules={[
              { required: true, message: t('requiredCode') },
              { max: 50, message: t('maxChars', { max: 50 }) },
            ]}
            fieldProps={{ allowClear: true }}
          />
        </div>

        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-3">
          <ProFormSelect
            name="tenantType"
            label={t('tenantType')}
            placeholder={t('tenantTypePlaceholder')}
            options={getTenantTypeOptions(t)}
            rules={[{ required: true, message: t('requiredType') }]}
            fieldProps={SELECT_FILTER_PROPS}
          />

          <ProFormSelect
            name="auditStatus"
            label={t('auditStatus')}
            placeholder={t('auditStatusPlaceholder')}
            options={getAuditStatusOptions(t)}
            rules={[{ required: true, message: t('requiredAuditStatus') }]}
            fieldProps={SELECT_FILTER_PROPS}
          />

          <ProFormSelect
            name="status"
            label={t('status')}
            placeholder={t('statusPlaceholder')}
            options={getTenantStatusOptions(t)}
            rules={[{ required: true, message: t('requiredStatus') }]}
            fieldProps={SELECT_FILTER_PROPS}
          />
        </div>

        <ProFormTextArea
          name="remark"
          label={t('remark')}
          placeholder={t('remarkPlaceholder')}
          fieldProps={{
            rows: 2,
            allowClear: true,
            maxLength: 500,
            showCount: true,
          }}
        />
      </div>

      {/* 分组 2：订阅配置 */}
      <div className="mb-5">
        <div
          className="mb-3 pb-2 text-xs font-semibold tracking-wider uppercase"
          style={{
            color: 'var(--gowind-secondary-text)',
            borderBottom: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          {t('subscriptionPlan')}
        </div>

        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ProFormSelect
            name="planId"
            label={t('subscriptionPlan')}
            placeholder={t('subscriptionPlanPlaceholder')}
            options={planOptions}
            fieldProps={SELECT_FILTER_PROPS}
          />

          <ProFormDateTimePicker
            name="expiredAt"
            label={t('expiredAt')}
            placeholder={t('expiredAtPlaceholder')}
            fieldProps={{ allowClear: true, showTime: true, style: { width: '100%' } }}
          />
        </div>
      </div>

      {/* 分组 3：用量与配额 + 危险操作（编辑模式） */}
      {mode === 'edit' && usageQuery.data && (
        <>
          <div className="mb-5">
            <div
              className="mb-3 flex items-center justify-between pb-2"
              style={{ borderBottom: '1px solid var(--ant-color-border-secondary)' }}
            >
              <span
                className="text-xs font-semibold tracking-wider uppercase"
                style={{ color: 'var(--gowind-secondary-text)' }}
              >
                {t('usageSection')}
              </span>
              <Tag variant="filled" color="blue" className="!m-0 !rounded-full !text-[11px]">
                {usageQuery.data.planName ?? t('usageNoPlan')}
              </Tag>
            </div>

            <div className="grid grid-cols-3 gap-3">
              {[
                { label: t('usageUserCount'), value: Number(usageQuery.data.userCount ?? 0).toLocaleString() },
                { label: t('usageStorage'), value: formatBytes(usageQuery.data.storageUsedBytes) },
                { label: t('usageApiCalls'), value: Number(usageQuery.data.apiCallCount ?? 0).toLocaleString() },
              ].map((kpi) => (
                <div
                  key={kpi.label}
                  className="rounded-xl px-3.5 py-3"
                  style={{
                    background: 'var(--ant-color-fill-quaternary)',
                    border: '1px solid var(--ant-color-border-secondary)',
                  }}
                >
                  <div className="text-xs" style={{ color: 'var(--gowind-secondary-text)' }}>
                    {kpi.label}
                  </div>
                  <div className="mt-1 font-mono text-lg font-semibold tabular-nums text-[color:var(--ant-color-text)]">
                    {kpi.value}
                  </div>
                </div>
              ))}
            </div>

            {usageQuery.data.quotas && usageQuery.data.quotas.length > 0 && (
              <div className="mt-4 flex flex-col gap-3">
                {usageQuery.data.quotas.map((q, idx) => {
                  let label = q.quotaType?.toString() ?? '';
                  let current = 0;
                  const limit = Number(q.quotaValue ?? 0);
                  const isStorage = q.quotaType === 'STORAGE';
                  if (q.quotaType === 'USER_LIMIT') {
                    label = t('usageUserCount');
                    current = Number(usageQuery.data.userCount ?? 0);
                  } else if (isStorage) {
                    label = t('usageStorage');
                    current = Number(usageQuery.data.storageUsedBytes ?? 0);
                  } else if (q.quotaType === 'API_CALL') {
                    label = t('usageApiCalls');
                    current = Number(usageQuery.data.apiCallCount ?? 0);
                  }
                  const pct = limit > 0 ? Math.min(100, Math.round((current / limit) * 100)) : 0;
                  const status = pct >= 95 ? 'exception' : pct >= 80 ? 'active' : 'normal';
                  return (
                    <div
                      key={idx}
                      className="rounded-xl px-3 py-2.5"
                      style={{
                        background: 'var(--ant-color-fill-quaternary)',
                        border: '1px solid var(--ant-color-border-secondary)',
                      }}
                    >
                      <div className="mb-1.5 flex items-center justify-between text-xs">
                        <span className="font-medium text-[color:var(--ant-color-text)]">{label}</span>
                        <span className="font-mono tabular-nums" style={{ color: 'var(--gowind-secondary-text)' }}>
                          {isStorage ? formatBytes(current) : current.toLocaleString()}
                          <span className="mx-1 opacity-50">/</span>
                          {isStorage ? formatBytes(limit) : limit.toLocaleString()}
                        </span>
                      </div>
                      <Progress percent={pct} size="small" status={status} />
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          <div
            className="flex items-center justify-between gap-3 rounded-xl px-3.5 py-3"
            style={{
              border: '1px solid color-mix(in srgb, var(--ant-color-error) 35%, transparent)',
              background: 'color-mix(in srgb, var(--ant-color-error) 6%, transparent)',
            }}
          >
            <div className="min-w-0 flex-1">
              <div className="text-xs font-semibold text-[color:var(--ant-color-error)]">
                {t('cleanupData')}
              </div>
              <div className="mt-0.5 text-xs" style={{ color: 'var(--gowind-secondary-text)' }}>
                {t('cleanupConfirmDesc')}
              </div>
            </div>
            <Popconfirm
              title={t('cleanupConfirmTitle')}
              description={t('cleanupConfirmDesc')}
              okText={t('common:button.confirm')}
              okButtonProps={{ danger: true }}
              cancelText={t('common:button.cancel')}
              onConfirm={async () => {
                try {
                  await cleanupMutation.mutateAsync({ id: data?.id });
                  message.success(t('cleanupSuccess'));
                  queryClient.invalidateQueries({ queryKey: ['listTenants'] });
                  onClose();
                } catch (err: any) {
                  message.error(err?.message || t('cleanupFailed'));
                }
              }}
            >
              <Button danger size="small" loading={cleanupMutation.isPending} className="shrink-0">
                {t('cleanupData')}
              </Button>
            </Popconfirm>
          </div>
        </>
      )}

      {/* 分组 4：管理员账号配置（创建模式） */}
      {mode === 'create' && (
        <div>
          <div
            className="mb-3 pb-2 text-xs font-semibold tracking-wider uppercase"
            style={{
              color: 'var(--gowind-secondary-text)',
              borderBottom: '1px solid var(--ant-color-border-secondary)',
            }}
          >
            {t('adminSection')}
          </div>

          <ProFormText
            name="username"
            label={t('adminUsernameLabel')}
            placeholder={t('adminUsernamePlaceholder')}
            rules={[
              { required: true, message: t('requiredAdminUsername') },
              { max: 50, message: t('maxChars', { max: 50 }) },
            ]}
            fieldProps={{ allowClear: true }}
          />

          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText.Password
              name="password"
              label={t('password')}
              placeholder={t('passwordPlaceholder')}
              rules={[
                { required: true, message: t('requiredPassword') },
                { min: 6, message: t('passwordMin', { min: 6 }) },
              ]}
              fieldProps={{ allowClear: true }}
            />

            <ProFormText.Password
              name="passwordConfirm"
              label={t('passwordConfirm')}
              placeholder={t('passwordConfirmPlaceholder')}
              rules={[
                { required: true, message: t('requiredPasswordConfirm') },
                { min: 6, message: t('passwordMin', { min: 6 }) },
                {
                  validator: async (_, value) => {
                    const password = formRef.current?.getFieldValue('password');
                    if (value && password !== value) {
                      return Promise.reject(new Error(t('passwordMismatch')));
                    }
                    return Promise.resolve();
                  },
                },
              ]}
              fieldProps={{ allowClear: true }}
            />
          </div>

          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText
              name="mobile"
              label={t('mobile')}
              placeholder={t('mobilePlaceholder')}
              rules={[
                { required: true, message: t('requiredMobile') },
                { pattern: /^1[3-9]\d{9}$/, message: t('mobileInvalid') },
              ]}
              fieldProps={{ allowClear: true }}
            />

            <ProFormText
              name="email"
              label={t('email')}
              placeholder={t('emailPlaceholder')}
              rules={[
                { required: true, message: t('requiredEmail') },
                { type: 'email', message: t('emailInvalid') },
              ]}
              fieldProps={{ allowClear: true }}
            />
          </div>
        </div>
      )}
    </DrawerForm>
  );
};

export default TenantDrawer;
