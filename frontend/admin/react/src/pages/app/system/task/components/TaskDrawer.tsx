import { useRef, useState, useEffect } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormSelect,
  ProFormTextArea,
  ProFormDigit,
  ProFormDateTimePicker,
  ProFormRadio,
  ProFormDependency,
} from '@ant-design/pro-components';
import { App, Button } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { taskservicev1_Task as Task } from '@/api/generated/admin/service/v1';
import { useCreateTask, useUpdateTask, fetchListTaskTypeNames } from '@/api/hooks/task';
import { toProtoTimestamp } from '@/utils/datetime';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import JsonHighlight from '@/components/common/JsonHighlight';
import { describeCronSpec, getTaskTypeOptions } from '../constants';

interface TaskDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Task;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 任务编辑/创建抽屉组件
 */
const TaskDrawer: React.FC<TaskDrawerProps> = ({ open, mode, data, onClose, onSuccess }) => {
  const { t } = useTranslation('task');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [typeNameOptions, setTypeNameOptions] = useState<{ label: string; value: string }[]>([]);

  // 加载类型名称列表
  useEffect(() => {
    if (open) {
      fetchListTaskTypeNames()
        .then((res) => {
          const names = res?.typeNames || [];
          setTypeNameOptions(names.map((n: string) => ({ label: n, value: n })));
        })
        .catch((error) => {
          console.error('Failed to fetch task type names:', error);
          setTypeNameOptions([]);
        });
    }
  }, [open]);

  // 编辑模式填充表单
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      const taskOptions = (data as any).taskOptions || {};
      setTimeout(() => {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          type: data.type || 'PERIODIC',
          typeName: data.typeName || '',
          taskPayload: data.taskPayload || '',
          cronSpec: data.cronSpec || '',
          enable: data.enable ?? true,
          remark: data.remark || '',
          'taskOptions.maxRetry': taskOptions.maxRetry ?? 3,
          'taskOptions.timeout': taskOptions.timeout,
          'taskOptions.deadline': taskOptions.deadline,
          'taskOptions.processIn': taskOptions.processIn,
          'taskOptions.processAt': taskOptions.processAt,
        });
      }, 0);
    }
  }, [open, mode, data]);

  const createMutation = useCreateTask({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listTasks'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateTask({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listTasks'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const handleSubmit = async (values: any) => {
    setConfirmLoading(true);
    try {
      // 聚合 taskOptions 嵌套字段
      const payload = {
        name: values.name || '',
        type: values.type,
        typeName: values.typeName,
        taskPayload: values.taskPayload || '',
        cronSpec: values.cronSpec || '',
        enable: values.enable ?? true,
        remark: values.remark || '',
        taskOptions: {
          maxRetry: values['taskOptions.maxRetry'] ?? 3,
          timeout: values['taskOptions.timeout'],
          deadline: toProtoTimestamp(values['taskOptions.deadline']),
          processIn: toProtoTimestamp(values['taskOptions.processIn']),
          processAt: toProtoTimestamp(values['taskOptions.processAt']),
        },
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

  const handleFormatPayload = () => {
    const raw = formRef.current?.getFieldValue('taskPayload');
    if (!raw || typeof raw !== 'string' || !raw.trim()) return;
    try {
      const formatted = JSON.stringify(JSON.parse(raw), null, 2);
      formRef.current?.setFieldValue('taskPayload', formatted);
    } catch {
      // 用户输入尚未构成合法 JSON 时提示即可
      message.warning(t('invalidJsonPayload'));
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onValuesChange={handleValuesChange}
      initialValues={{
        type: 'PERIODIC',
        enable: true,
        'taskOptions.maxRetry': 3,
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
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 740 }}
      layout="vertical"
    >
      <div className="space-y-4">
        {/* 基本信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ProFormText
              name="name"
              label={t('name')}
              placeholder={t('namePlaceholder')}
              fieldProps={{ allowClear: true, maxLength: 100 }}
            />
            <ProFormRadio.Group
              name="enable"
              label={t('enable')}
              rules={[{ required: true }]}
              options={[
                { label: t('enableMap.true'), value: true },
                { label: t('enableMap.false'), value: false },
              ]}
              fieldProps={{ optionType: 'button', buttonStyle: 'solid' }}
            />
            <ProFormSelect
              name="type"
              label={t('type')}
              placeholder={t('typePlaceholder')}
              options={getTaskTypeOptions(t)}
              rules={[{ required: true, message: t('requiredType') }]}
              fieldProps={{
                showSearch: true,
                filterOption: (input: string, option: any) =>
                  (option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
              }}
            />
            <ProFormSelect
              name="typeName"
              label={t('typeName')}
              placeholder={t('typeNamePlaceholder')}
              options={typeNameOptions}
              rules={[{ required: true, message: t('requiredTypeName') }]}
              fieldProps={{
                showSearch: true,
                className: 'font-mono',
                filterOption: (input: string, option: any) =>
                  (option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
              }}
            />
          </div>
        </div>

        {/* 调度与重试 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ProFormDependency name={['type', 'cronSpec']}>
              {({ type, cronSpec }) => {
                if (type !== 'PERIODIC') return null;
                const desc = describeCronSpec(cronSpec, t);
                return (
                  <ProFormText
                    name="cronSpec"
                    label={t('cronSpec')}
                    placeholder={t('cronSpecPlaceholder')}
                    extra={desc ? <span className="text-xs text-slate-500 dark:text-slate-400">{desc}</span> : undefined}
                    fieldProps={{ allowClear: true, className: 'font-mono' }}
                  />
                );
              }}
            </ProFormDependency>

            <ProFormDigit
              name="taskOptions.maxRetry"
              label={t('taskOptionsMaxRetry')}
              fieldProps={{ precision: 0, min: 0, style: { width: '100%' } }}
            />

            <ProFormDependency name={['type']}>
              {({ type }) =>
                ['DELAY', 'WAIT_RESULT'].includes(type) ? (
                  <ProFormDigit
                    name="taskOptions.timeout"
                    label={t('taskOptionsTimeout')}
                    fieldProps={{ precision: 0, min: 0, style: { width: '100%' } }}
                  />
                ) : null
              }
            </ProFormDependency>

            <ProFormDependency name={['type']}>
              {({ type }) =>
                type === 'DELAY' ? (
                  <>
                    <ProFormDateTimePicker
                      name="taskOptions.deadline"
                      label={t('taskOptionsDeadline')}
                      fieldProps={{ allowClear: true, showTime: true, style: { width: '100%' } }}
                    />
                    <ProFormDateTimePicker
                      name="taskOptions.processIn"
                      label={t('taskOptionsProcessIn')}
                      fieldProps={{ allowClear: true, showTime: true, style: { width: '100%' } }}
                    />
                    <ProFormDateTimePicker
                      name="taskOptions.processAt"
                      label={t('taskOptionsProcessAt')}
                      fieldProps={{ allowClear: true, showTime: true, style: { width: '100%' } }}
                    />
                  </>
                ) : null
              }
            </ProFormDependency>
          </div>
        </div>

        {/* 任务载荷与备注 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <ProFormTextArea
            name="taskPayload"
            label={
              <span className="inline-flex items-center gap-2">
                <span>{t('taskPayload')}</span>
                <Button
                  type="link"
                  size="small"
                  className="!h-auto !p-0 text-xs"
                  onClick={handleFormatPayload}
                >
                  {t('formatJson')}
                </Button>
              </span>
            }
            placeholder={t('taskPayloadPlaceholder')}
            fieldProps={{ allowClear: true, rows: 4, className: 'font-mono text-xs' }}
          />
          <ProFormDependency name={['taskPayload']}>
            {({ taskPayload }) =>
              taskPayload && String(taskPayload).trim() ? (
                <div className="-mt-2 mb-4 rounded-md border border-slate-200/80 bg-white/80 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]">
                  <div className="mb-1 text-[11px] text-slate-400">{t('preview')}</div>
                  <JsonHighlight
                    value={String(taskPayload)}
                    className="m-0 max-h-40 overflow-auto whitespace-pre-wrap break-all font-mono text-xs leading-relaxed"
                  />
                </div>
              ) : null
            }
          </ProFormDependency>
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

export default TaskDrawer;
