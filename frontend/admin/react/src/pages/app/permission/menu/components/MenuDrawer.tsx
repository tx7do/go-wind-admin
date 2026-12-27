import React, { useEffect, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormSelect,
  ProFormRadio,
  ProFormDigit,
  ProFormTreeSelect,
  ProFormDependency,
} from '@ant-design/pro-components';
import { App, Checkbox, Form } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { permissionservicev1_Menu as Menu } from '@/api/generated/admin/service/v1';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import IconPicker from '@/components/common/IconPicker';
import { useCreateMenu, useUpdateMenu, fetchListMenus } from '@/api/hooks/menu';
import { PaginationQuery } from '@go-wind/admin-react';
import {
  getMenuTypeOptions,
  getStatusOptions,
  isButton,
  isCatalog,
  isEmbedded,
  isMenu,
  normalizeAuthority,
} from '../constants';

interface MenuDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Menu;
  onClose: () => void;
  onSuccess: () => void;
}

interface SwitchOption {
  name: string;
  label: string;
  visible: (type: string) => boolean;
}

/**
 * 菜单编辑/创建抽屉组件
 */
const MenuDrawer: React.FC<MenuDrawerProps> = ({ open, mode, data, onClose, onSuccess }) => {
  const { t } = useTranslation('menu');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  const switchOptions: SwitchOption[] = [
    { name: 'meta.keepAlive', label: t('keepAlive'), visible: (type) => isMenu(type) },
    {
      name: 'meta.affixTab',
      label: t('affixTab'),
      visible: (type) => isMenu(type) || isEmbedded(type),
    },
    { name: 'meta.hideInMenu', label: t('hideInMenu'), visible: (type) => !isButton(type) },
    {
      name: 'meta.hideChildrenInMenu',
      label: t('hideChildrenInMenu'),
      visible: (type) => isCatalog(type) || isMenu(type),
    },
    {
      name: 'meta.hideInBreadcrumb',
      label: t('hideInBreadcrumb'),
      visible: (type) => !isButton(type) && type !== 'LINK',
    },
    {
      name: 'meta.hideInTab',
      label: t('hideInTab'),
      visible: (type) => !isButton(type) && type !== 'LINK',
    },
  ];

  // 创建菜单
  const createMutation = useCreateMenu({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listMenus'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新菜单
  const updateMutation = useUpdateMenu({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listMenus'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  // 编辑模式时填充表单
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      const meta = (data as any).meta || {};
      const formValues: Record<string, any> = {
        type: data.type || 'MENU',
        status: data.status || 'ON',
        path: data.path || '',
        component: data.component || '',
        parentId: data.parentId || undefined,
        'meta.title': meta.title || '',
        'meta.order': meta.order || 0,
        'meta.icon': meta.icon || '',
        'meta.authority': normalizeAuthority(meta.authority),
        'meta.keepAlive': meta.keepAlive || false,
        'meta.affixTab': meta.affixTab || false,
        'meta.hideInMenu': meta.hideInMenu || false,
        'meta.hideChildrenInMenu': meta.hideChildrenInMenu || false,
        'meta.hideInBreadcrumb': meta.hideInBreadcrumb || false,
        'meta.hideInTab': meta.hideInTab || false,
      };
      setTimeout(() => {
        formRef.current?.setFieldsValue(formValues);
      }, 0);
    }
  }, [open, mode, data]);

  // 构建菜单树（用于父级菜单选择）
  const buildMenuTree = (items: any[], parentId: number | string | undefined): any[] => {
    return items
      .filter((item) => item.parentId === parentId)
      .map((item) => ({
        title: item.meta?.title || item.path || '',
        value: item.id,
        key: item.id,
        children: buildMenuTree(items, item.id),
      }));
  };

  // 加载菜单树数据
  const fetchMenuTree = async () => {
    try {
      const query = new PaginationQuery({
        paging: { page: 1, pageSize: 1000 },
        formValues: { status: 'ON' },
      });
      const response = await fetchListMenus(query);
      const items = response.items || [];
      return buildMenuTree(items, undefined);
    } catch (err) {
      console.error('Failed to load menu tree:', err);
      return [];
    }
  };

  // 提交表单
  const handleSubmit = async (values: any) => {
    setConfirmLoading(true);

    try {
      const payload: Record<string, any> = {
        type: values.type,
        status: values.status,
        path: values.path,
        component: values.component,
        parentId: values.parentId || 0,
        meta: {
          title: values['meta.title'],
          order: values['meta.order'] || 0,
          icon: values['meta.icon'] || '',
          authority: values['meta.authority'] || [],
          keepAlive: values['meta.keepAlive'] || false,
          affixTab: values['meta.affixTab'] || false,
          hideInMenu: values['meta.hideInMenu'] || false,
          hideChildrenInMenu: values['meta.hideChildrenInMenu'] || false,
          hideInBreadcrumb: values['meta.hideInBreadcrumb'] || false,
          hideInTab: values['meta.hideInTab'] || false,
        },
      };

      if (mode === 'create') {
        await createMutation.mutateAsync({ data: payload as any });
      } else if (data?.id) {
        // updateMask 必须给出 meta.xxx 点路径：后端 menu_repo 只从带 "meta." 前缀的
        // 掩码路径里提取 meta 子字段（metaPaths），裸 "meta" 会让 meta 整体静默不更新
        await updateMutation.mutateAsync({
          id: data.id,
          values: payload,
          updateMask: [
            'type',
            'status',
            'path',
            'component',
            'parentId',
            'meta.title',
            'meta.order',
            'meta.icon',
            'meta.authority',
            'meta.keepAlive',
            'meta.affixTab',
            'meta.hideInMenu',
            'meta.hideChildrenInMenu',
            'meta.hideInBreadcrumb',
            'meta.hideInTab',
          ],
        });
      }
    } catch (err) {
      console.error('Submit menu failed:', err);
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
      drawerProps={{
        destroyOnHidden: true,
        onClose: guardClose,
        size: 740,
      }}
      initialValues={{
        type: 'MENU',
        status: 'ON',
        component: 'BasicLayout',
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
      layout="vertical"
    >
      {/* 基础信息卡片 */}
      <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 p-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50">
        {/* 菜单类型通栏 */}
        <ProFormRadio.Group
          name="type"
          label={t('type')}
          options={getMenuTypeOptions(t)}
          fieldProps={{
            optionType: 'button',
            buttonStyle: 'solid',
          }}
        />

        {/* 2 列紧凑字段网格 */}
        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ProFormText
            name="meta.title"
            label={t('menuTitle')}
            placeholder={t('menuTitlePlaceholder')}
            rules={[{ required: true, message: t('requiredTitle') }]}
            fieldProps={{ allowClear: true }}
          />

          <ProFormTreeSelect
            name="parentId"
            label={t('parentId')}
            placeholder={t('parentIdPlaceholder')}
            request={fetchMenuTree}
            fieldProps={{
              showSearch: true,
              treeDefaultExpandAll: true,
              allowClear: true,
              treeNodeFilterProp: 'title',
              placeholder: t('parentIdPlaceholder'),
            }}
          />

          <ProFormDigit
            name="meta.order"
            label={t('order')}
            placeholder={t('orderPlaceholder')}
            fieldProps={{
              precision: 0,
              min: 0,
              className: 'w-full',
            }}
          />

          <ProFormDependency name={['type']}>
            {({ type }) => {
              if (isButton(type)) return null;
              return (
                <Form.Item name="meta.icon" label={t('icon')}>
                  <IconPicker
                    placeholder={t('iconPlaceholder')}
                    searchPlaceholder={t('iconSearchPlaceholder')}
                  />
                </Form.Item>
              );
            }}
          </ProFormDependency>

          <ProFormDependency name={['type']}>
            {({ type }) => {
              if (isButton(type)) return null;
              return (
                <ProFormText
                  name="path"
                  label={t('path')}
                  placeholder={t('pathPlaceholder')}
                  rules={[{ required: true, message: t('requiredPath') }]}
                  fieldProps={{ allowClear: true }}
                />
              );
            }}
          </ProFormDependency>

          <ProFormDependency name={['type']}>
            {({ type }) => {
              if (!isMenu(type)) return null;
              return (
                <ProFormText
                  name="component"
                  label={t('component')}
                  placeholder={t('componentPlaceholder')}
                  rules={[{ required: true, message: t('requiredComponent') }]}
                  fieldProps={{ allowClear: true }}
                />
              );
            }}
          </ProFormDependency>

          <ProFormDependency name={['type']}>
            {({ type }) => {
              if (isCatalog(type)) return null;
              return (
                <ProFormSelect
                  name="meta.authority"
                  label={t('authority')}
                  placeholder={t('authorityPlaceholder')}
                  mode="tags"
                  fieldProps={{ tokenSeparators: [','] }}
                />
              );
            }}
          </ProFormDependency>

          <ProFormRadio.Group
            name="status"
            label={t('status')}
            options={getStatusOptions(t)}
            rules={[{ required: true }]}
            fieldProps={{
              optionType: 'button',
              buttonStyle: 'solid',
            }}
          />
        </div>
      </div>

      {/* 高级设置：3 列卡片式开关网格 */}
      <ProFormDependency
        name={[
          'type',
          'meta.keepAlive',
          'meta.affixTab',
          'meta.hideInMenu',
          'meta.hideChildrenInMenu',
          'meta.hideInBreadcrumb',
          'meta.hideInTab',
        ]}
      >
        {(values) => {
          const type = values.type;
          const visibleOptions = switchOptions.filter((opt) => opt.visible(type));
          if (visibleOptions.length === 0) return null;
          const checkedCount = visibleOptions.filter((opt) => Boolean(values[opt.name])).length;

          return (
            <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
              <div className="mb-3 flex items-center justify-between">
                <span className="text-sm font-medium text-slate-800 dark:text-slate-100">
                  {t('advancedSettings')}
                </span>
                <span className="rounded-full bg-slate-200/80 px-2 py-0.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300">
                  {checkedCount}/{visibleOptions.length}
                </span>
              </div>

              <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2 md:grid-cols-3">
                {visibleOptions.map((opt) => {
                  const isChecked = Boolean(values[opt.name]);
                  return (
                    <label
                      key={opt.name}
                      className={`flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2.5 transition-colors select-none ${
                        isChecked
                          ? 'border-blue-500/60 bg-blue-50/80 dark:border-blue-500/60 dark:bg-blue-500/15'
                          : 'border-slate-200 bg-white hover:border-slate-300 dark:border-[#2a3950] dark:bg-[#1a2436] dark:hover:border-[#3b4f6e]'
                      }`}
                    >
                      <Form.Item name={opt.name} valuePropName="checked" noStyle>
                        <Checkbox />
                      </Form.Item>
                      <span className="text-[13px] leading-none text-slate-700 dark:text-slate-200">
                        {opt.label}
                      </span>
                    </label>
                  );
                })}
              </div>
            </div>
          );
        }}
      </ProFormDependency>
    </DrawerForm>
  );
};

export default MenuDrawer;
