import { useEffect, useRef } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormDependency,
  ProFormDigit,
  ProFormSwitch,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App, Form, Segmented } from 'antd';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import type { aiservicev1_AiProvider as AiProvider } from '@/api/generated/admin/service/v1';
import { useCreateAiProvider, useUpdateAiProvider } from '@/api/hooks/ai-provider';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';

interface AiProviderDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: AiProvider;
  onClose: () => void;
  onSuccess: () => void;
}

export default function AiProviderDrawer({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}: AiProviderDrawerProps) {
  const { t } = useTranslation('aiProvider');
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const formRef = useRef<ProFormInstance>(null);

  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);

  const createMutation = useCreateAiProvider();
  const updateMutation = useUpdateAiProvider();

  useEffect(() => {
    if (!open) return;
    const timer = setTimeout(() => {
      if (mode === 'edit' && data) {
        formRef.current?.setFieldsValue({
          name: data.name,
          modelType: data.modelType ?? 'CLOUD',
          modelName: data.modelName,
          baseUrl: data.baseUrl,
          organization: data.organization,
          localHost: data.localHost,
          localPort: data.localPort,
          timeoutSeconds: data.timeoutSeconds,
          systemPrompt: data.systemPrompt,
          isDefault: !!data.isDefault,
          remark: data.remark,
          isEnabled: data.isEnabled ?? true,
          apiKey: undefined,
        });
      } else {
        formRef.current?.resetFields();
        formRef.current?.setFieldsValue({
          modelType: 'CLOUD',
          isDefault: false,
          isEnabled: true,
        });
      }
    }, 0);
    return () => clearTimeout(timer);
  }, [open, mode, data]);

  const handleSubmit = async (values: Record<string, any>) => {
    try {
      if (mode === 'create') {
        await createMutation.mutateAsync({ data: values as any });
        message.success(t('createSuccess'));
      } else {
        const payload: Record<string, any> = { ...values };
        if (!payload.apiKey) {
          delete payload.apiKey;
        }
        await updateMutation.mutateAsync({ id: data!.id!, values: payload });
        message.success(t('updateSuccess'));
      }
      queryClient.invalidateQueries({ queryKey: ['listAiProviders'] });
      onSuccess();
      onClose();
      return true;
    } catch (error) {
      console.error('save ai provider failed:', error);
      message.error((error as Error).message || t('fetchFailed'));
      return false;
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={
        mode === 'create'
          ? t('common:modal.create', { moduleName: t('moduleName') })
          : t('common:modal.update', { moduleName: t('moduleName') })
      }
      open={open}
      onValuesChange={handleValuesChange}
      onFinish={handleSubmit}
      submitter={{
        submitButtonProps: { loading: createMutation.isPending || updateMutation.isPending },
        resetButtonProps: { onClick: guardClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 680 }}
      layout="vertical"
    >
      {/* 基础信息 */}
      <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {t('sectionBasic')}
        </div>
        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ProFormText
            name="name"
            label={t('name')}
            rules={[{ required: true, message: t('requiredName') }]}
            placeholder={t('namePlaceholder')}
          />
          <Form.Item name="modelType" label={t('modelType')} rules={[{ required: true }]}>
            <Segmented
              block
              options={[
                { label: t('modelTypeCloud'), value: 'CLOUD' },
                { label: t('modelTypeLocal'), value: 'LOCAL' },
              ]}
            />
          </Form.Item>
        </div>

        <ProFormDependency name={['modelType']}>
          {({ modelType }) =>
            modelType === 'LOCAL' ? (
              <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
                <ProFormText
                  name="modelName"
                  label={t('modelName')}
                  rules={[{ required: true, message: t('requiredModelName') }]}
                  fieldProps={{ className: 'font-mono' }}
                  placeholder={t('modelNamePlaceholder')}
                />
                <div className="grid grid-cols-3 gap-x-3">
                  <div className="col-span-2">
                    <ProFormText
                      name="localHost"
                      label={t('localHost')}
                      fieldProps={{ className: 'font-mono' }}
                      placeholder={t('localHostPlaceholder')}
                    />
                  </div>
                  <ProFormDigit
                    name="localPort"
                    label={t('localPort')}
                    min={1}
                    max={65535}
                    fieldProps={{ precision: 0, className: 'w-full font-mono' }}
                    placeholder={t('localPortPlaceholder')}
                  />
                </div>
              </div>
            ) : (
              <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
                <ProFormText
                  name="modelName"
                  label={t('modelName')}
                  rules={[{ required: true, message: t('requiredModelName') }]}
                  fieldProps={{ className: 'font-mono' }}
                  placeholder={t('modelNamePlaceholder')}
                />
                <ProFormText
                  name="baseUrl"
                  label={t('baseUrl')}
                  rules={[{ required: true, message: t('requiredBaseUrl') }]}
                  fieldProps={{ className: 'font-mono' }}
                  placeholder={t('baseUrlPlaceholder')}
                />
              </div>
            )
          }
        </ProFormDependency>
      </div>

      {/* 认证与高级配置 */}
      <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {t('sectionAuth')}
        </div>
        <ProFormDependency name={['modelType']}>
          {({ modelType }) =>
            modelType === 'CLOUD' ? (
              <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
                <ProFormText
                  name="organization"
                  label={t('organization')}
                  fieldProps={{ className: 'font-mono' }}
                />
                <ProFormDigit
                  name="timeoutSeconds"
                  label={t('timeoutSeconds')}
                  min={1}
                  max={600}
                  fieldProps={{ precision: 0, className: 'w-full font-mono' }}
                />
                <div className="sm:col-span-2">
                  <ProFormText.Password
                    name="apiKey"
                    label={t('apiKey')}
                    placeholder={
                      mode === 'edit' ? t('apiKeyKeepExisting') : t('apiKeyPlaceholder')
                    }
                    extra={
                      mode === 'edit' && data?.apiKeyHint ? (
                        <span className="mt-1 inline-block rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-400">
                          {data.apiKeyHint}
                        </span>
                      ) : undefined
                    }
                  />
                </div>
              </div>
            ) : (
              <ProFormDigit
                name="timeoutSeconds"
                label={t('timeoutSeconds')}
                min={1}
                max={600}
                fieldProps={{ precision: 0, className: 'w-full font-mono' }}
              />
            )
          }
        </ProFormDependency>
        <ProFormTextArea
          name="systemPrompt"
          label={t('systemPrompt')}
          placeholder={t('systemPromptPlaceholder')}
          fieldProps={{ autoSize: { minRows: 3, maxRows: 6 }, style: { resize: 'none' } }}
        />
      </div>

      {/* 状态与备注 */}
      <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {t('sectionStatus')}
        </div>
        <div className="grid grid-cols-2 gap-x-4">
          <ProFormSwitch
            name="isDefault"
            label={t('isDefault')}
            tooltip={t('isDefaultTooltip')}
          />
          <ProFormSwitch name="isEnabled" label={t('isEnabled')} />
        </div>
        <ProFormTextArea
          name="remark"
          label={t('remark')}
          fieldProps={{ autoSize: { minRows: 2, maxRows: 4 }, style: { resize: 'none' } }}
        />
      </div>
    </DrawerForm>
  );
}
