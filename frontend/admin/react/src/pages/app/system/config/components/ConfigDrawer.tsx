import { useEffect, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormSelect,
  ProFormSwitch,
} from '@ant-design/pro-components';
import { App } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { configservicev1_Config as Config } from '@/api/generated/admin/service/v1';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { useCreateConfig, useUpdateConfig } from '@/api/hooks/config';
import { getValueTypeOptions } from '../constants';

interface ConfigDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Config;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 参数编辑/创建抽屉组件
 */
const ConfigDrawer: React.FC<ConfigDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('config');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  // 每次打开抽屉显式回填/重置，避免 initialValues 动态变化触发 ProForm 提示
  useEffect(() => {
    if (!open) return;
    const timer = window.setTimeout(() => {
      if (mode === 'edit' && data) {
        formRef.current?.setFieldsValue({
          name: data.name ?? '',
          key: data.key ?? '',
          value: data.value ?? '',
          valueType: data.valueType ?? 'STRING',
          isBuiltIn: Boolean(data.isBuiltIn),
        });
      } else {
        formRef.current?.setFieldsValue({
          name: '',
          key: '',
          value: '',
          valueType: 'STRING',
          isBuiltIn: false,
        });
      }
    }, 0);
    return () => window.clearTimeout(timer);
  }, [open, mode, data]);

  // 创建参数
  const createMutation = useCreateConfig({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listConfigs'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新参数
  const updateMutation = useUpdateConfig({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listConfigs'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  // 提交表单
  const handleSubmit = async (values: any) => {
    setConfirmLoading(true);

    try {
      const payload = {
        ...values,
        valueType: values.valueType ?? 'STRING',
        isBuiltIn: values.isBuiltIn ?? false,
      };

      if (mode === 'create') {
        await createMutation.mutateAsync({ data: payload });
      } else if (data?.id) {
        await updateMutation.mutateAsync({ id: data.id, values: payload });
      }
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
      initialValues={{
        valueType: 'STRING',
        isBuiltIn: false,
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
        resetButtonProps: {
          onClick: guardClose,
        },
      }}
      drawerProps={{
        destroyOnHidden: true,
        onClose: guardClose,
        size: 640,
      }}
      layout="vertical"
    >
      <div className="space-y-4">
        {/* 基本信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <ProFormText
            name="name"
            label={t('name')}
            placeholder={t('namePlaceholder')}
            rules={[{ required: true, message: t('requiredName') }]}
            fieldProps={{ allowClear: true }}
          />
          <ProFormText
            name="key"
            label={t('key')}
            placeholder={t('keyPlaceholder')}
            rules={[{ required: true, message: t('requiredKey') }]}
            fieldProps={{ allowClear: true, className: 'font-mono' }}
            extra="e.g. sys.login.captchaEnabled"
            formItemProps={{ className: '!mb-0' }}
          />
        </div>

        {/* 参数值与类型 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ProFormSelect
              name="valueType"
              label={t('valueType')}
              options={getValueTypeOptions(t)}
              fieldProps={{ allowClear: false }}
            />
            <ProFormSwitch name="isBuiltIn" label={t('isBuiltIn')} />
          </div>
          <ProFormText
            name="value"
            label={t('value')}
            placeholder={t('valuePlaceholder')}
            rules={[{ required: true, message: t('requiredValue') }]}
            fieldProps={{ allowClear: true, className: 'font-mono' }}
            formItemProps={{ className: '!mb-0' }}
          />
        </div>
      </div>
    </DrawerForm>
  );
};

export default ConfigDrawer;
