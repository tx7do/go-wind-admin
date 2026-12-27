import { useEffect, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormSwitch,
} from '@ant-design/pro-components';
import { App } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { dictservicev1_Language as Language } from '@/api/generated/admin/service/v1';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { useCreateLanguage, useUpdateLanguage } from '@/api/hooks/language';

interface LanguageDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Language;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 语言编辑/创建抽屉组件
 */
const LanguageDrawer: React.FC<LanguageDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('language');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  // 每次打开抽屉时显式回填/重置，避免 initialValues 动态变化触发 ProForm 提示
  useEffect(() => {
    if (!open) return;
    const timer = window.setTimeout(() => {
      if (mode === 'edit' && data) {
        formRef.current?.setFieldsValue({
          languageName: data.languageName ?? '',
          languageCode: data.languageCode ?? '',
          nativeName: data.nativeName ?? '',
          sortOrder: data.sortOrder ?? 0,
          isEnabled: data.isEnabled ?? true,
          isDefault: data.isDefault ?? false,
        });
      } else {
        formRef.current?.setFieldsValue({
          languageName: '',
          languageCode: '',
          nativeName: '',
          sortOrder: 1,
          isEnabled: true,
          isDefault: false,
        });
      }
    }, 0);
    return () => window.clearTimeout(timer);
  }, [open, mode, data]);

  // 创建语言
  const createMutation = useCreateLanguage({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listLanguages'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新语言
  const updateMutation = useUpdateLanguage({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listLanguages'] });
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
        isEnabled: values.isEnabled ?? true,
        isDefault: values.isDefault ?? false,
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
        sortOrder: 1,
        isEnabled: true,
        isDefault: false,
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
        size: 600,
      }}
      layout="vertical"
    >
      <div className="space-y-4">
        {/* 基本信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ProFormText
              name="languageName"
              label={t('languageName')}
              placeholder={t('languageNamePlaceholder')}
              rules={[{ required: true, message: t('requiredLanguageName') }]}
              fieldProps={{ allowClear: true }}
            />

            <ProFormText
              name="languageCode"
              label={t('languageCode')}
              placeholder={t('languageCodePlaceholder')}
              rules={[{ required: true, message: t('requiredLanguageCode') }]}
              fieldProps={{ allowClear: true, className: 'font-mono' }}
            />

            <ProFormText
              name="nativeName"
              label={t('nativeName')}
              placeholder={t('nativeNamePlaceholder')}
              rules={[{ required: true, message: t('requiredNativeName') }]}
              fieldProps={{ allowClear: true }}
              formItemProps={{ className: 'md:!mb-0' }}
            />

            <ProFormDigit
              name="sortOrder"
              label={t('sortOrder')}
              placeholder={t('sortOrderPlaceholder')}
              fieldProps={{
                precision: 0,
                min: 0,
                style: { width: '100%' },
              }}
              formItemProps={{ className: '!mb-0' }}
            />
          </div>
        </div>

        {/* 状态设置 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ProFormSwitch
              name="isEnabled"
              label={t('isEnabled')}
              formItemProps={{ className: 'md:!mb-0' }}
            />

            <ProFormSwitch
              name="isDefault"
              label={t('isDefault')}
              formItemProps={{ className: '!mb-0' }}
            />
          </div>
        </div>
      </div>
    </DrawerForm>
  );
};

export default LanguageDrawer;
