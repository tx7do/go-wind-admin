import { useEffect, useMemo, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormDigit,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App, Button, Checkbox, Form, Tag } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import {
  useCreatePlan,
  useCreatePlanModule,
  useDeletePlanModule,
  useListBusinessModules,
  useListPlanModules,
  useUpdatePlan,
} from '@/api/hooks/plan';
import { PaginationQuery } from '@go-wind/admin-react';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import {
  getExpiryPolicyOptions,
  getModuleOptions,
  getPlanVersionOptions,
  SELECT_FILTER_PROPS,
} from '../constants';

// 将后端 PlanModule 列表映射为前端多选值（字符串模块名）。
function extractModuleNames(items: any[] | undefined): string[] {
  const names: string[] = [];
  if (items) {
    for (const item of items) {
      const mod = (item as any)?.moduleCode ?? (item as any)?.module;
      if (typeof mod === 'string' && mod.length > 0) {
        names.push(mod);
      }
    }
  }
  return names;
}

interface PlanDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: any;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 套餐目录编辑/创建抽屉组件（垂直分组布局 + 网格模块勾选卡片）
 */
const PlanDrawer: React.FC<PlanDrawerProps> = ({
  open,
  mode,
  data,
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

  const { data: businessModulesData } = useListBusinessModules({ enabled: open });
  const moduleOptions = useMemo(
    () => getModuleOptions(t, businessModulesData?.items),
    [t, businessModulesData],
  );
  const allModuleValues = useMemo(() => moduleOptions.map((m) => m.value), [moduleOptions]);

  // 编辑模式下加载套餐的模块白名单
  const moduleIdQuery = new PaginationQuery({
    paging: { page: 1, pageSize: 999 },
    formValues: mode === 'edit' && data?.id ? { plan_id: data.id } : {},
  });
  const { data: planModuleData } = useListPlanModules(moduleIdQuery, {
    enabled: open && mode === 'edit' && !!data?.id,
  });
  const existingModules = extractModuleNames(planModuleData?.items);

  // 实时跟踪已选模块（用于右上角计数 + 卡片高亮）
  const [selectedModulesState, setSelectedModulesState] = useState<string[]>([]);

  useEffect(() => {
    if (open && mode === 'edit' && data) {
      setSelectedModulesState(existingModules);
      setTimeout(() => {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          version: data.version,
          expiryPolicy: data.expiryPolicy,
          dataRetentionDays: data.dataRetentionDays,
          description: data.description || '',
          remark: data.remark || '',
          moduleWhitelist: existingModules,
        });
      }, 0);
    } else if (open && mode === 'create') {
      setSelectedModulesState([]);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, mode, data, planModuleData]);

  const updateModules = (next: string[]) => {
    setSelectedModulesState(next);
    formRef.current?.setFieldValue('moduleWhitelist', next);
    handleValuesChange();
  };

  // 创建 mutation
  const createMutation = useCreatePlan({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listPlans'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新 mutation
  const updateMutation = useUpdatePlan({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listPlans'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const createModuleMutation = useCreatePlanModule({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['listPlanModules'] });
    },
  });
  const deleteModuleMutation = useDeletePlanModule({
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['listPlanModules'] });
    },
  });

  const handleSubmit = async (values: Record<string, any>) => {
    try {
      setConfirmLoading(true);
      const { moduleWhitelist, ...planValues } = values;
      const selectedModules: string[] = Array.isArray(moduleWhitelist) ? moduleWhitelist : [];

      if (mode === 'edit' && data?.id) {
        await updateMutation.mutateAsync({ id: data.id, values: planValues });
      } else {
        await createMutation.mutateAsync({ data: planValues });
      }

      if (mode === 'edit' && data?.id) {
        const toAdd = selectedModules.filter((m) => !existingModules.includes(m));
        const toRemove = existingModules.filter((m) => !selectedModules.includes(m));

        for (const mod of toAdd) {
          await createModuleMutation.mutateAsync({
            data: { planId: data.id, moduleCode: mod },
          } as any);
        }
        for (const mod of toRemove) {
          const item = planModuleData?.items?.find(
            (it: any) => (it?.moduleCode ?? it?.module) === mod,
          );
          if (item?.id) {
            await deleteModuleMutation.mutateAsync({ id: item.id } as any);
          }
        }
      }

      return true;
    } catch (error) {
      console.error('Failed to submit plan form:', error);
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onValuesChange={handleValuesChange}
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
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 620, placement: 'left' }}
      layout="vertical"
    >
      {/* 分组 1：基础配置 */}
      <div className="mb-5">
        <div
          className="mb-3 pb-2 text-xs font-semibold tracking-wider uppercase"
          style={{
            color: 'var(--gowind-secondary-text)',
            borderBottom: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          {t('sectionBasic')}
        </div>

        <ProFormText
          name="name"
          label={t('name')}
          placeholder={t('namePlaceholder')}
          rules={[{ required: true, message: t('requiredName') }]}
          fieldProps={{ allowClear: true }}
        />

        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ProFormSelect
            name="version"
            label={t('versionLabel')}
            placeholder={t('versionPlaceholder')}
            options={getPlanVersionOptions(t)}
            rules={[{ required: true, message: t('requiredVersion') }]}
            fieldProps={SELECT_FILTER_PROPS}
          />

          <ProFormSelect
            name="expiryPolicy"
            label={t('expiryPolicyLabel')}
            placeholder={t('expiryPolicyPlaceholder')}
            options={getExpiryPolicyOptions(t)}
            rules={[{ required: true, message: t('requiredExpiryPolicy') }]}
            fieldProps={SELECT_FILTER_PROPS}
          />
        </div>

        <ProFormDigit
          name="dataRetentionDays"
          label={t('dataRetentionDays')}
          placeholder={t('dataRetentionDaysPlaceholder')}
          fieldProps={{
            precision: 0,
            min: 0,
            style: { width: '50%' },
            suffix: <span className="text-xs text-[color:var(--gowind-secondary-text)]">{t('daysUnit')}</span>,
          }}
        />
      </div>

      {/* 分组 2：模块白名单（网格卡片勾选 + 全选/清空） */}
      <div className="mb-5">
        <div
          className="mb-3 flex items-center justify-between pb-2"
          style={{ borderBottom: '1px solid var(--ant-color-border-secondary)' }}
        >
          <div className="flex items-center gap-2">
            <span
              className="text-xs font-semibold tracking-wider uppercase"
              style={{ color: 'var(--gowind-secondary-text)' }}
            >
              {t('sectionModules')}
            </span>
            <Tag variant="filled" color="blue" className="!m-0 !rounded-full !text-[11px]">
              {t('selectedCount', {
                selected: selectedModulesState.length,
                total: allModuleValues.length,
              })}
            </Tag>
          </div>
          <div className="flex items-center gap-1">
            <Button
              type="link"
              size="small"
              className="!h-auto !px-1.5 !py-0 !text-xs"
              onClick={() => updateModules(allModuleValues)}
            >
              {t('selectAll')}
            </Button>
            <Button
              type="link"
              size="small"
              className="!h-auto !px-1.5 !py-0 !text-xs"
              onClick={() => updateModules([])}
            >
              {t('clearAll')}
            </Button>
          </div>
        </div>

        <Form.Item name="moduleWhitelist" className="!mb-0">
          <Checkbox.Group
            className="!grid w-full grid-cols-2 gap-2 sm:grid-cols-3"
            value={selectedModulesState}
            onChange={(checked) => updateModules(checked as string[])}
          >
            {moduleOptions.map((opt) => {
              const checked = selectedModulesState.includes(opt.value);
              return (
                <label
                  key={opt.value}
                  className={
                    'flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-xs transition-colors ' +
                    (checked
                      ? 'border-blue-500/50 bg-blue-500/10 text-[color:var(--ant-color-text)] dark:border-blue-500/60 dark:bg-blue-500/15 dark:text-[#f8fafc]'
                      : 'border-slate-200 bg-slate-50/70 text-slate-600 hover:border-blue-400/50 dark:border-[#263349] dark:bg-[#161f30] dark:text-[#cbd5e1] dark:hover:border-[#3b4c66]')
                  }
                >
                  <Checkbox value={opt.value} />
                  <span className="truncate font-medium">{opt.label}</span>
                </label>
              );
            })}
          </Checkbox.Group>
        </Form.Item>
      </div>

      {/* 分组 3：说明与备注 */}
      <div>
        <div
          className="mb-3 pb-2 text-xs font-semibold tracking-wider uppercase"
          style={{
            color: 'var(--gowind-secondary-text)',
            borderBottom: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          {t('sectionOther')}
        </div>

        <ProFormTextArea
          name="description"
          label={t('description')}
          placeholder={t('descriptionPlaceholder')}
          fieldProps={{ allowClear: true, autoSize: { minRows: 2, maxRows: 4 } }}
        />

        <ProFormTextArea
          name="remark"
          label={t('remark')}
          placeholder={t('remarkPlaceholder')}
          fieldProps={{ allowClear: true, autoSize: { minRows: 2, maxRows: 4 } }}
        />
      </div>
    </DrawerForm>
  );
};

export default PlanDrawer;
