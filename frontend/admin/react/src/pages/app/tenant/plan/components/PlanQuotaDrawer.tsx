import { useRef, useState, useEffect, useMemo } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormSelect,
} from '@ant-design/pro-components';
import { App, Form, InputNumber, Tag } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { PaginationQuery } from '@go-wind/admin-react';
import { useCreatePlanQuota, useUpdatePlanQuota, fetchListPlans } from '@/api/hooks/plan';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { getPlanVersionMap, getQuotaTypeOptions, SELECT_FILTER_PROPS } from '../constants';

interface PlanQuotaDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: any;
  planId: number;
  plan?: any | null;
  onClose: () => void;
  onSuccess: () => void;
}

const STORAGE_PRESETS = [
  { label: '1 GB', value: 1024 ** 3 },
  { label: '10 GB', value: 10 * 1024 ** 3 },
  { label: '100 GB', value: 100 * 1024 ** 3 },
  { label: '1 TB', value: 1024 ** 4 },
];

/** 将字节配额格式化为易读单位 */
function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return String(bytes);
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(units.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  const val = bytes / Math.pow(1024, i);
  return `${val % 1 === 0 ? val : val.toFixed(2)} ${units[i]}`;
}

/**
 * 套餐配额编辑/创建抽屉组件
 */
const PlanQuotaDrawer: React.FC<PlanQuotaDrawerProps> = ({
  open,
  mode,
  data,
  planId,
  plan,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('plan');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [fallbackPlan, setFallbackPlan] = useState<any | null>(null);
  const [quotaType, setQuotaType] = useState<string | undefined>(undefined);
  const [quotaValue, setQuotaValue] = useState<number | null>(null);

  const versionMap = useMemo(() => getPlanVersionMap(t), [t]);
  const quotaTypeOptions = useMemo(() => getQuotaTypeOptions(t), [t]);

  const activePlan = plan && Number(plan.id) === Number(planId) ? plan : fallbackPlan;

  // 若父组件未传入完整 plan 对象，则按 planId 补查
  useEffect(() => {
    if (!open || !planId || (plan && Number(plan.id) === Number(planId))) return;
    fetchListPlans(new PaginationQuery({ formValues: {} }))
      .then((res) => {
        const matched = (res.items || []).find((item: any) => Number(item.id) === Number(planId));
        setFallbackPlan(matched ?? null);
      })
      .catch((error) => {
        console.error('Failed to fetch plans for PlanQuotaDrawer:', error);
        setFallbackPlan(null);
      });
  }, [open, planId, plan]);

  // 同步打开时的表单与辅助预览状态
  useEffect(() => {
    if (!open) {
      setQuotaType(undefined);
      setQuotaValue(null);
      return;
    }

    if (mode === 'edit' && data) {
      const nextVal = data.quotaValue !== undefined && data.quotaValue !== null ? Number(data.quotaValue) : null;
      setQuotaType(data.quotaType);
      setQuotaValue(Number.isFinite(nextVal) ? nextVal : null);

      let cancelled = false;
      let attempts = 0;
      const applyValues = () => {
        if (cancelled) return;
        const form = formRef.current;
        if (form) {
          form.setFieldsValue({
            planId: data.planId || planId,
            quotaType: data.quotaType,
            quotaValue: nextVal,
          });
          return;
        }
        if (attempts++ < 30) {
          requestAnimationFrame(applyValues);
        }
      };
      requestAnimationFrame(applyValues);
      return () => {
        cancelled = true;
      };
    }

    setQuotaType(undefined);
    setQuotaValue(null);
  }, [open, mode, data, planId]);

  // 创建 mutation
  const createMutation = useCreatePlanQuota({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listPlanQuotas'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新 mutation
  const updateMutation = useUpdatePlanQuota({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listPlanQuotas'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  // 提交表单
  const handleSubmit = async (values: Record<string, any>) => {
    try {
      setConfirmLoading(true);
      const payload = {
        ...values,
        planId: values.planId ?? planId,
      };
      if (mode === 'edit' && data?.id) {
        await updateMutation.mutateAsync({ id: data.id, values: payload });
      } else {
        await createMutation.mutateAsync({ data: payload });
      }
      return true;
    } catch (error) {
      console.error('Failed to submit plan quota form:', error);
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

  const handleApplyPreset = (val: number) => {
    setQuotaValue(val);
    formRef.current?.setFieldValue('quotaValue', val);
    handleValuesChange();
  };

  const versionInfo = activePlan?.version
    ? (versionMap as Record<string, { text: string; color: string }>)[activePlan.version]
    : null;

  const valueHint = useMemo(() => {
    if (!quotaType) return null;
    if (quotaType === 'STORAGE') {
      return quotaValue !== null && Number.isFinite(quotaValue) && quotaValue >= 0
        ? `= ${formatBytes(quotaValue)}（${quotaValue.toLocaleString()} Bytes）`
        : t('quotaUnitBytes');
    }
    if (quotaType === 'USER_LIMIT') return t('quotaUnitUsers');
    if (quotaType === 'API_CALL') return t('quotaUnitCalls');
    if (quotaType === 'AI_TOKENS') return t('quotaUnitTokens');
    return null;
  }, [quotaType, quotaValue]);

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('quotaCreate') : t('quotaEdit')}
      open={open}
      onValuesChange={(changed, all) => {
        if ('quotaType' in changed) setQuotaType(all.quotaType);
        if ('quotaValue' in changed) setQuotaValue(all.quotaValue ?? null);
        handleValuesChange();
      }}
      initialValues={{
        planId,
      }}
      onFinish={handleSubmit}
      submitter={{
        searchConfig: {
          submitText: t('common:button.submit'),
          resetText: t('common:button.cancel'),
        },
        submitButtonProps: {
          loading: confirmLoading || createMutation.isPending || updateMutation.isPending,
        },
        resetButtonProps: { onClick: guardClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 560 }}
      layout="vertical"
    >
      {/* 隐藏表单字段，确保提交时携带 planId */}
      <Form.Item name="planId" hidden rules={[{ required: true, message: t('requiredPlanId') }]}>
        <input type="hidden" />
      </Form.Item>

      <div className="space-y-4">
        {/* 所属套餐上下文栏 */}
        <div className="flex items-center justify-between rounded-lg border border-slate-200 bg-slate-50/70 px-4 py-3 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <span className="text-xs font-medium text-slate-500 dark:text-slate-400">
            {t('planId')}
          </span>
          <div className="flex items-center gap-2">
            <span className="text-sm font-semibold text-slate-900 dark:text-slate-100">
              {activePlan?.name ?? `#${planId ?? '-'}`}
            </span>
            {versionInfo && (
              <Tag color={versionInfo.color} className="m-0">
                {versionInfo.text}
              </Tag>
            )}
          </div>
        </div>

        {/* 配额配置卡片 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <ProFormSelect
            name="quotaType"
            label={t('quotaTypeLabel')}
            placeholder={t('quotaTypePlaceholder')}
            options={quotaTypeOptions}
            rules={[{ required: true, message: t('requiredQuotaType') }]}
            fieldProps={SELECT_FILTER_PROPS}
          />

          <Form.Item
            name="quotaValue"
            label={t('quotaValue')}
            className="mb-0"
          >
            <InputNumber
              style={{ width: '100%' }}
              className="font-mono tabular-nums"
              precision={0}
              min={0}
              placeholder={t('quotaValuePlaceholder')}
              onChange={(val) => setQuotaValue(typeof val === 'number' ? val : null)}
            />
          </Form.Item>

          {valueHint && (
            <div className="mt-2 font-mono text-xs tabular-nums text-slate-500 dark:text-slate-400">
              {valueHint}
            </div>
          )}

          {quotaType === 'STORAGE' && (
            <div className="mt-2.5 flex flex-wrap gap-1.5">
              {STORAGE_PRESETS.map((preset) => {
                const active = quotaValue === preset.value;
                return (
                  <button
                    key={preset.label}
                    type="button"
                    onClick={() => handleApplyPreset(preset.value)}
                    className={
                      active
                        ? 'cursor-pointer rounded-md border border-blue-500/60 bg-blue-500/15 px-2.5 py-1 font-mono text-xs font-medium text-blue-600 transition-colors dark:text-blue-300'
                        : 'cursor-pointer rounded-md border border-slate-200 bg-white px-2.5 py-1 font-mono text-xs text-slate-600 transition-colors hover:border-blue-400 hover:text-blue-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300 dark:hover:border-blue-500/60 dark:hover:text-blue-300'
                    }
                  >
                    {preset.label}
                  </button>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </DrawerForm>
  );
};

export default PlanQuotaDrawer;
