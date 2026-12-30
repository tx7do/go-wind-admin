import { useRef, useState, useEffect } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormTextArea,
  ProFormSelect,
} from '@ant-design/pro-components';
import { App, TreeSelect, Form, Segmented, Switch } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { identityservicev1_OrgUnit as OrgUnit } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@go-wind/admin-react';
import { useCreateOrgUnit, useUpdateOrgUnit, fetchListOrgUnits } from '@/api/hooks/org-unit';
import { fetchListUsers } from '@/api/hooks/user';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { getStatusOptions, getOrgTypeOptions } from '../constants';

interface OrgDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: OrgUnit;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 组织架构编辑/创建抽屉组件
 */
const OrgDrawer: React.FC<OrgDrawerProps> = ({ open, mode, data, onClose, onSuccess }) => {
  const { t } = useTranslation('org-unit');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [parentTreeData, setParentTreeData] = useState<any[]>([]);
  const [leaderOptions, setLeaderOptions] = useState<{ label: string; value: number }[]>([]);

  // 加载上级组织树和用户列表
  useEffect(() => {
    if (open) {
      fetchListOrgUnits(new PaginationQuery({ formValues: { status: 'ON' } }))
        .then((res) => {
          const items = res?.items || [];
          const treeData = buildOrgTreeSelect(items as any[], data?.id);
          setParentTreeData(treeData);
        })
        .catch((error) => {
          console.error('Failed to fetch org units for OrgDrawer:', error);
          setParentTreeData([]);
        });

      fetchListUsers(new PaginationQuery({}))
        .then((res) => {
          const items = res?.items || [];
          setLeaderOptions(
            items.map((u: any) => ({
              label: u.nickname || u.username || String(u.id),
              value: u.id as number,
            })),
          );
        })
        .catch((error) => {
          console.error('Failed to fetch users for OrgDrawer:', error);
          setLeaderOptions([]);
        });
    }
  }, [open, data?.id]);

  // 编辑模式填充表单
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      setTimeout(() => {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          code: data.code || '',
          parentId: (data as any).parentId || undefined,
          leaderId: (data as any).leaderId || undefined,
          type: data.type || undefined,
          sortOrder: (data as any).sortOrder ?? 1,
          status: data.status || 'ON',
          isLegalEntity: (data as any).isLegalEntity ?? false,
          registrationNumber: (data as any).registrationNumber || '',
          taxId: (data as any).taxId || '',
          address: (data as any).address || '',
          description: (data as any).description || '',
          remark: (data as any).remark || '',
        });
      }, 0);
    }
  }, [open, mode, data]);

  const createMutation = useCreateOrgUnit({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listOrgUnits'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateOrgUnit({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listOrgUnits'] });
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
        sortOrder: 1,
        status: 'ON',
        isLegalEntity: false,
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
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 640 }}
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

            <Form.Item name="parentId" label={t('parentId')}>
              <TreeSelect
                showSearch
                allowClear
                treeDefaultExpandAll
                placeholder={t('parentIdPlaceholder')}
                treeData={parentTreeData}
              />
            </Form.Item>

            <ProFormSelect
              name="leaderId"
              label={t('leaderId')}
              placeholder={t('leaderIdPlaceholder')}
              options={leaderOptions}
              fieldProps={{
                showSearch: true,
                allowClear: true,
                filterOption: (input: string, option: any) =>
                  (option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
              }}
            />

            <ProFormSelect
              name="type"
              label={t('type')}
              placeholder={t('typePlaceholder')}
              options={getOrgTypeOptions(t)}
              rules={[{ required: true, message: t('requiredType') }]}
              fieldProps={{
                showSearch: true,
                allowClear: true,
                filterOption: (input: string, option: any) =>
                  (option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
              }}
            />

            <ProFormDigit
              name="sortOrder"
              label={t('sortOrder')}
              placeholder={t('sortOrderPlaceholder')}
              rules={[{ required: true }]}
              fieldProps={{ precision: 0, min: 0, style: { width: '100%' }, className: 'font-mono tabular-nums' }}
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

        {/* 卡片 2：工商信息（标题栏右侧放法人实体开关） */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]">
            <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
              {t('sectionBusinessInfo')}
            </span>
            <div className="flex items-center gap-2">
              <span className="text-xs text-slate-500 dark:text-slate-400">
                {t('isLegalEntity')}
              </span>
              <Form.Item name="isLegalEntity" valuePropName="checked" className="!mb-0">
                <Switch size="small" />
              </Form.Item>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText
              name="registrationNumber"
              label={t('registrationNumber')}
              placeholder={t('registrationNumberPlaceholder')}
              fieldProps={{ allowClear: true, className: 'font-mono' }}
            />

            <ProFormText
              name="taxId"
              label={t('taxId')}
              placeholder={t('taxIdPlaceholder')}
              fieldProps={{ allowClear: true, className: 'font-mono' }}
            />
          </div>

          <ProFormText
            name="address"
            label={t('address')}
            placeholder={t('addressPlaceholder')}
            fieldProps={{ allowClear: true }}
            formItemProps={{ className: '!mb-0' }}
          />
        </div>

        {/* 卡片 3：描述与备注 */}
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

/**
 * 将 API 返回的树形组织数据转为 TreeSelect 格式，
 * 并排除当前编辑节点及其子节点，防止循环引用
 */
function buildOrgTreeSelect(items: any[], excludeId?: number | string): any[] {
  const result: any[] = [];

  for (const item of items) {
    if (excludeId && item.id === Number(excludeId)) continue;

    const node: any = {
      id: item.id,
      key: item.id,
      value: item.id,
      title: item.name || String(item.id),
      label: item.name || String(item.id),
    };

    if (item.children && item.children.length > 0) {
      const children = buildOrgTreeSelect(item.children, excludeId);
      if (children.length > 0) {
        node.children = children;
      }
    }

    result.push(node);
  }

  return result;
}

export default OrgDrawer;
