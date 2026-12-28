import { useEffect, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormSelect,
  ProFormRadio,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { authenticationservicev1_LoginPolicy as LoginPolicy } from '@/api/generated/admin/service/v1';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { useCreateLoginPolicy, useUpdateLoginPolicy } from '@/api/hooks/login-policy';
import { getPolicyTypeOptions, getPolicyMethodOptions } from '../constants';

interface LoginPolicyDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: LoginPolicy;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 登录策略编辑/创建抽屉组件
 */
const LoginPolicyDrawer: React.FC<LoginPolicyDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('login-policy');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  useEffect(() => {
    if (!open) return;
    if (mode === 'edit' && data) {
      formRef.current?.setFieldsValue(data);
    } else {
      formRef.current?.resetFields();
    }
  }, [open, mode, data]);

  // 创建策略
  const createMutation = useCreateLoginPolicy({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listLoginPolicies'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新策略
  const updateMutation = useUpdateLoginPolicy({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listLoginPolicies'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  // 提交表单
  const handleSubmit = async (values: any) => {
    setConfirmLoading(true);

    try {
      // target_id 是 proto uint32：留空不传，避免空串/undefined 触发 protojson 400
      const payload: any = { ...values };
      if (payload.targetId === undefined || payload.targetId === null) {
        delete payload.targetId;
      }
      if (mode === 'create') {
        await createMutation.mutateAsync(payload);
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
        {/* 策略规则 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ProFormRadio.Group
              name="type"
              label={t('type')}
              options={getPolicyTypeOptions(t)}
              rules={[{ required: true, message: t('requiredType') }]}
              fieldProps={{ optionType: 'button', buttonStyle: 'solid' }}
            />

            <ProFormSelect
              name="method"
              label={t('method')}
              placeholder={t('methodPlaceholder')}
              options={getPolicyMethodOptions(t)}
              rules={[{ required: true, message: t('requiredMethod') }]}
              fieldProps={{
                showSearch: true,
                filterOption: (input: string, option: any) =>
                  (option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
              }}
            />

            <ProFormText
              name="value"
              label={t('value')}
              placeholder={t('valuePlaceholder')}
              rules={[{ required: true, message: t('requiredValue') }]}
              fieldProps={{ allowClear: true, className: 'font-mono' }}
            />

            {/* proto 中 target_id 是 uint32（目标用户ID）；IP/地区类策略应留空，限制内容填"策略值" */}
            <ProFormDigit
              name="targetId"
              label={t('targetId')}
              placeholder={t('targetIdPlaceholder')}
              fieldProps={{
                precision: 0,
                min: 0,
                style: { width: '100%' },
              }}
            />
          </div>
        </div>

        {/* 原因说明 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <ProFormTextArea
            name="reason"
            label={t('reason')}
            placeholder={t('reasonPlaceholder')}
            fieldProps={{ allowClear: true, rows: 3 }}
            formItemProps={{ className: '!mb-0' }}
          />
        </div>
      </div>
    </DrawerForm>
  );
};

export default LoginPolicyDrawer;
