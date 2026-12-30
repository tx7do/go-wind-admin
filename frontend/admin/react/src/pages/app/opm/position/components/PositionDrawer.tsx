import { useRef, useState, useEffect } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormTextArea,
  ProFormSelect,
} from '@ant-design/pro-components';
import { App, TreeSelect, Form, Segmented } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { identityservicev1_Position as Position } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { useCreatePosition, useUpdatePosition } from '@/api/hooks/position';
import { fetchListOrgUnits } from '@/api/hooks/org-unit';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { getStatusOptions, getPositionTypeOptions, buildOrgTreeData } from '../constants';

interface PositionDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Position;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 职位编辑/创建抽屉组件
 */
const PositionDrawer: React.FC<PositionDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('position');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [orgTreeData, setOrgTreeData] = useState<any[]>([]);

  // 加载组织树
  useEffect(() => {
    if (open) {
      fetchListOrgUnits(new PaginationQuery({ formValues: { status: 'ON' } }))
        .then((res) => {
          const items = res?.items || [];
          setOrgTreeData(buildOrgTreeData(items as any[]));
        })
        .catch((error) => {
          console.error('Failed to fetch org units for PositionDrawer:', error);
          setOrgTreeData([]);
        });
    }
  }, [open]);

  // 编辑模式填充表单
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      setTimeout(() => {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          code: data.code || '',
          type: data.type || 'REGULAR',
          orgUnitId: (data as any).orgUnitId || undefined,
          headcount: (data as any).headcount ?? 1,
          sortOrder: (data as any).sortOrder ?? 1,
          status: data.status || 'ON',
          description: (data as any).description || '',
          remark: (data as any).remark || '',
        });
      }, 0);
    }
  }, [open, mode, data]);

  const createMutation = useCreatePosition({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listPositions'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdatePosition({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listPositions'] });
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
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onValuesChange={handleValuesChange}
      initialValues={{
        type: 'REGULAR',
        headcount: 1,
        sortOrder: 1,
        status: 'ON',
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
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 600 }}
      layout="vertical"
    >
      <div className="space-y-4">
        {/* 卡片 1：基础信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionBasicInfo')}
          </div>
          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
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

            <ProFormSelect
              name="type"
              label={t('type')}
              placeholder={t('typePlaceholder')}
              options={getPositionTypeOptions(t)}
              rules={[{ required: true, message: t('requiredType') }]}
              fieldProps={{
                showSearch: true,
                allowClear: true,
                filterOption: (input: string, option: any) =>
                  (option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
              }}
            />

            <Form.Item
              name="orgUnitId"
              label={t('orgUnit')}
              rules={[{ required: true, message: t('requiredOrgUnit') }]}
            >
              <TreeSelect
                showSearch
                allowClear
                treeDefaultExpandAll
                placeholder={t('orgUnitPlaceholder')}
                treeData={orgTreeData}
              />
            </Form.Item>

            <ProFormDigit
              name="headcount"
              label={t('headcount')}
              placeholder={t('headcountPlaceholder')}
              rules={[{ required: true }]}
              fieldProps={{
                precision: 0,
                min: 0,
                style: { width: '100%' },
                className: 'font-mono tabular-nums',
              }}
            />

            <ProFormDigit
              name="sortOrder"
              label={t('sortOrder')}
              placeholder={t('sortOrderPlaceholder')}
              rules={[{ required: true }]}
              fieldProps={{
                precision: 0,
                min: 0,
                style: { width: '100%' },
                className: 'font-mono tabular-nums',
              }}
            />
          </div>

          <Form.Item
            name="status"
            label={t('status')}
            rules={[{ required: true }]}
            className="!mb-0"
          >
            <Segmented options={getStatusOptions(t)} />
          </Form.Item>
        </div>

        {/* 卡片 2：描述与备注 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionDescriptionRemark')}
          </div>

          <ProFormTextArea
            name="description"
            label={t('description')}
            placeholder={t('descriptionPlaceholder')}
            fieldProps={{ allowClear: true, rows: 2 }}
          />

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

export default PositionDrawer;
