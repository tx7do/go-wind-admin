import { useRef, useState, useEffect } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App, Form, Segmented } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { internal_messageservicev1_InternalMessageCategory as Category } from '@/api/generated/admin/service/v1';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { useCreateMessageCategory, useUpdateMessageCategory } from '@/api/hooks/internal-message';

interface CategoryDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Category;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 消息分类编辑/创建抽屉组件
 */
const CategoryDrawer: React.FC<CategoryDrawerProps> = ({ open, mode, data, onClose, onSuccess }) => {
  const { t } = useTranslation('message-category');
  const formRef = useRef<ProFormInstance>(null);

  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  useEffect(() => {
    if (open && mode === 'edit' && data) {
      setTimeout(() => {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          code: data.code || '',
          sortOrder: (data as any).sortOrder ?? 1,
          isEnabled: data.isEnabled ?? true,
          remark: (data as any).remark || '',
        });
      }, 0);
    }
  }, [open, mode, data]);

  const createMutation = useCreateMessageCategory({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listMessageCategories'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateMessageCategory({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listMessageCategories'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const handleSubmit = async (values: any) => {
    setConfirmLoading(true);
    try {
      // InternalMessageCategory proto 没有 remark 字段，残留会进 updateMask 触发 500
      const payload: any = { ...values };
      delete payload.remark;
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
      <div className="space-y-4">
        {/* 卡片 1：基础信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionBasicInfo')}
          </div>

          <ProFormText
            name="name"
            label={t('name')}
            placeholder={t('namePlaceholder')}
            rules={[{ required: true, message: t('requiredName') }]}
            fieldProps={{ allowClear: true }}
          />

          <ProFormText
            name="code"
            label={t('code')}
            placeholder={t('codePlaceholder')}
            rules={[{ required: true, message: t('requiredCode') }]}
            fieldProps={{ allowClear: true, className: 'font-mono' }}
          />

          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormDigit
              name="sortOrder"
              label={t('sortOrder')}
              placeholder={t('sortOrderPlaceholder')}
              fieldProps={{
                precision: 0,
                min: 0,
                style: { width: '100%' },
                className: 'font-mono tabular-nums',
              }}
              formItemProps={{ className: '!mb-0' }}
            />

            <Form.Item
              name="isEnabled"
              label={t('isEnabled')}
              rules={[{ required: true }]}
              className="!mb-0"
            >
              <Segmented
                options={[
                  { label: t('yes'), value: true },
                  { label: t('no'), value: false },
                ]}
              />
            </Form.Item>
          </div>
        </div>

        {/* 卡片 2：备注 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionRemark')}
          </div>

          <ProFormTextArea
            name="remark"
            label={t('remark')}
            placeholder={t('remarkPlaceholder')}
            fieldProps={{ allowClear: true, rows: 2 }}
            formItemProps={{ className: '!mb-0' }}
          />
        </div>
      </div>
    </DrawerForm>
  );
};

export default CategoryDrawer;
