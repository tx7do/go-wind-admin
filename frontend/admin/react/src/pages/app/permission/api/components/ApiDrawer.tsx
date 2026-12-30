import { useEffect, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import { DrawerForm, ProFormText, ProFormSelect } from '@ant-design/pro-components';
import { App } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { permissionservicev1_Api as Api } from '@/api/generated/admin/service/v1';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { useCreateApi, useUpdateApi } from '@/api/hooks/api';

import { METHOD_LIST } from '@/config/constants';

interface ApiDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Api;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * API 编辑/创建抽屉组件
 */
const ApiDrawer: React.FC<ApiDrawerProps> = ({ open, mode, data, onClose, onSuccess }) => {
  const { t } = useTranslation('api');
  const formRef = useRef<ProFormInstance>(null);

  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  useEffect(() => {
    if (!open) return;
    setTimeout(() => {
      if (mode === 'edit' && data) {
        formRef.current?.setFieldsValue({
          method: data.method,
          path: data.path,
          description: data.description,
          module: data.module,
          moduleDescription: data.moduleDescription,
        });
      } else {
        formRef.current?.resetFields();
      }
    }, 0);
  }, [open, mode, data]);

  const createMutation = useCreateApi({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listApis'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateApi({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listApis'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const handleSubmit = async (values: any) => {
    setConfirmLoading(true);
    try {
      if (mode === 'create') {
        await createMutation.mutateAsync({ data: values });
      } else if (data?.id) {
        await updateMutation.mutateAsync({ id: data.id, values });
      }
    } finally {
      setConfirmLoading(false);
    }
  };

  return (
    <DrawerForm<Api>
      formRef={formRef}
      open={open}
      onValuesChange={handleValuesChange}
      title={mode === 'create' ? t('create') : t('edit')}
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
        size: 560,
      }}
      layout="vertical"
    >
      <div className="space-y-4">
        {/* 卡片 1：接口定义 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionApiDef')}
          </div>

          <ProFormSelect
            name="method"
            label={t('method')}
            placeholder={t('methodPlaceholder')}
            options={METHOD_LIST}
            rules={[{ required: true, message: t('requiredMethod') }]}
            fieldProps={{
              showSearch: true,
              filterOption: (input, option) =>
                (option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
            }}
          />

          <ProFormText
            name="path"
            label={t('path')}
            placeholder={t('pathPlaceholder')}
            rules={[
              { required: true, message: t('requiredPath') },
              { max: 500, message: t('maxChars', { max: 500 }) },
            ]}
            fieldProps={{ allowClear: true, className: 'font-mono' }}
          />

          <ProFormText
            name="description"
            label={t('description')}
            placeholder={t('descriptionPlaceholder')}
            rules={[{ required: false }, { max: 200, message: t('maxChars', { max: 200 }) }]}
            fieldProps={{ allowClear: true }}
            formItemProps={{ className: '!mb-0' }}
          />
        </div>

        {/* 卡片 2：所属模块 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionModule')}
          </div>

          <ProFormText
            name="module"
            label={t('module')}
            placeholder={t('modulePlaceholder')}
            rules={[{ required: false }, { max: 100, message: t('maxChars', { max: 100 }) }]}
            fieldProps={{ allowClear: true, className: 'font-mono' }}
          />

          <ProFormText
            name="moduleDescription"
            label={t('moduleDescription')}
            placeholder={t('moduleDescriptionPlaceholder')}
            rules={[{ required: false }, { max: 200, message: t('maxChars', { max: 200 }) }]}
            fieldProps={{ allowClear: true }}
            formItemProps={{ className: '!mb-0' }}
          />
        </div>
      </div>
    </DrawerForm>
  );
};

export default ApiDrawer;
