import { useRef, useState, useEffect, useMemo } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormTextArea,
  ProFormRadio,
  ProFormSelect,
  ProFormTreeSelect,
  ProFormDependency,
} from '@ant-design/pro-components';
import {
  App,
  Button,
  Checkbox,
  Empty,
  Input,
  Spin,
  Tabs,
  Tooltip,
  Tree,
} from 'antd';
import {
  NodeExpandOutlined,
  NodeCollapseOutlined,
  CheckSquareOutlined,
  BorderOutlined,
  SearchOutlined,
  SafetyCertificateOutlined,
  EyeInvisibleOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { permissionservicev1_Role as Role } from '@/api/generated/admin/service/v1';
import { useCreateRole, useUpdateRole, fetchGetRole, fetchListRoles } from '@/api/hooks/role';
import { fetchListPermissionGroups } from '@/api/hooks/permission-group';
import { fetchListPermissions } from '@/api/hooks/permission';
import { fetchListOrgUnits } from '@/api/hooks/org-unit';
import { PaginationQuery } from '@go-wind/admin-react';
import {
  getStatusOptions,
  getDataScopeOptions,
  buildPermissionTree,
  extractLeafIds,
  buildOrgUnitTree,
  filterPermissionsByCap,
  collectSelfAndDescendantIds,
  buildRoleTreeOptions,
  ROLE_FIELD_RESOURCES,
} from '../constants';
import AiGenerateButton from '@/components/common/AiGenerateButton';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { useUserStore } from '@go-wind/admin-react';

interface RoleDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Role;
  onClose: () => void;
  onSuccess: () => void;
}

const RESERVED_ROLE_CODE_PATTERN = /^(platform:|template:)/;
const isReservedRoleCode = (v: string) =>
  RESERVED_ROLE_CODE_PATTERN.test(v) || v === 'tenant:manager';

const collectAllKeys = (nodes: any[]): React.Key[] => {
  const keys: React.Key[] = [];
  const walk = (list: any[]) => {
    list.forEach((n) => {
      keys.push(n.key);
      if (n.children?.length) walk(n.children);
    });
  };
  walk(nodes);
  return keys;
};

const collectLeafKeys = (nodes: any[]): string[] => {
  const keys: string[] = [];
  const walk = (list: any[]) => {
    list.forEach((n) => {
      if (n.children?.length) {
        walk(n.children);
      } else if (n.key != null) {
        keys.push(String(n.key));
      }
    });
  };
  walk(nodes);
  return keys;
};

const filterTree = (
  nodes: any[],
  keyword: string,
  onlySelected: boolean,
  selectedSet: Set<string>,
): any[] => {
  const q = keyword.trim().toLowerCase();
  if (!q && !onlySelected) return nodes;

  const walk = (list: any[]): any[] => {
    const out: any[] = [];
    for (const node of list) {
      const key = String(node.key ?? '');
      const title = String(node.title ?? '').toLowerCase();
      const children = node.children?.length ? walk(node.children) : [];
      const matchKeyword = !q || title.includes(q);
      const matchSelected = !onlySelected || selectedSet.has(key);

      if ((matchKeyword && matchSelected) || children.length > 0) {
        out.push({
          ...node,
          ...(node.children?.length
            ? { children: children.length > 0 ? children : node.children }
            : {}),
        });
      }
    }
    return out;
  };
  return walk(nodes);
};

const mergeFilteredCheck = (
  prevKeys: string[],
  nextVisibleChecked: string[],
  visibleTree: any[],
): string[] => {
  const visibleAll = new Set(collectAllKeys(visibleTree).map(String));
  const preserved = prevKeys.filter((k) => !visibleAll.has(k));
  return Array.from(new Set([...preserved, ...nextVisibleChecked]));
};

/**
 * 角色编辑/创建抽屉组件
 */
const RoleDrawer: React.FC<RoleDrawerProps> = ({ open, mode, data, onClose, onSuccess }) => {
  const { t } = useTranslation('role');
  const formRef = useRef<ProFormInstance>(null);
  const isPlatformAdmin =
    useUserStore((s) => s.userRoles?.includes('platform:admin')) ?? false;

  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message, modal } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [activeTab, setActiveTab] = useState<'permissions' | 'fields'>('permissions');

  const [treeData, setTreeData] = useState<any[]>([]);
  const [checkedKeys, setCheckedKeys] = useState<string[]>([]);
  const [expandedKeys, setExpandedKeys] = useState<React.Key[]>([]);
  const [treeLoading, setTreeLoading] = useState(false);
  const [permSearch, setPermSearch] = useState('');
  const [permOnlySelected, setPermOnlySelected] = useState(false);

  const [unitTreeData, setUnitTreeData] = useState<any[]>([]);
  const [unitCheckedKeys, setUnitCheckedKeys] = useState<string[]>([]);
  const [unitTreeVersion, setUnitTreeVersion] = useState(0);

  const [hiddenByResource, setHiddenByResource] = useState<Record<string, string[]>>({});
  const [roleTreeData, setRoleTreeData] = useState<any[]>([]);
  const [selectedParentId, setSelectedParentId] = useState('0');
  const [permCapIds, setPermCapIds] = useState<string[] | null>(null);
  const treeSourceRef = useRef<{ groups: any[]; permissions: any[] } | null>(null);

  const rebuildTree = async (parentId: string | null): Promise<string[] | null> => {
    const src = treeSourceRef.current;
    if (!src) return null;
    let cap: string[] | null = null;
    if (parentId && parentId !== '0') {
      try {
        const parent = await fetchGetRole({ id: parentId });
        cap = ((parent as any)?.permissions || [])
          .map((v: any) => String(v))
          .filter((v: any) => v !== '');
      } catch (error) {
        console.error('加载父角色权限上限失败:', error);
      }
    }
    setPermCapIds(cap);
    const filtered = filterPermissionsByCap(src.groups, src.permissions, cap);
    let nextTree: any[];
    if (filtered.groups.length === 0 && filtered.permissions.length > 0) {
      nextTree = filtered.permissions.map((p) => ({
        key: String(p.id),
        title: p.name || p.code || String(p.id),
      }));
    } else {
      nextTree = buildPermissionTree(filtered.groups, filtered.permissions);
    }
    setTreeData(nextTree);
    setExpandedKeys(collectAllKeys(nextTree));
    return cap;
  };

  const handleParentChange = async (pid: string) => {
    const normalized = pid && pid !== '0' ? pid : '0';
    setSelectedParentId(normalized);
    formRef.current?.setFieldValue('parentId', normalized === '0' ? undefined : normalized);
    const cap = await rebuildTree(normalized === '0' ? null : normalized);
    if (normalized !== '0' && cap) {
      setCheckedKeys((prev) => prev.filter((k) => cap!.includes(k)));
    }
  };

  useEffect(() => {
    if (open) {
      setActiveTab('permissions');
      setPermSearch('');
      setPermOnlySelected(false);
      setTreeLoading(true);
      Promise.all([
        fetchListPermissionGroups(new PaginationQuery({ formValues: { status: 'ON' } })),
        fetchListPermissions(new PaginationQuery({ formValues: { status: 'ON' } })),
        fetchListRoles(
          new PaginationQuery({ paging: { page: 1, pageSize: 1000 }, formValues: { status: 'ON' } }),
        ),
      ])
        .then(async ([groupRes, permRes, roleRes]) => {
          treeSourceRef.current = {
            groups: groupRes?.items || [],
            permissions: permRes?.items || [],
          };
          setRoleTreeData(
            buildRoleTreeOptions(
              roleRes?.items || [],
              collectSelfAndDescendantIds(roleRes?.items || [], data?.id),
            ),
          );
          const pid =
            mode === 'edit' && data?.parentId && String(data.parentId) !== '0'
              ? String(data.parentId)
              : null;
          await rebuildTree(pid);
        })
        .catch((error) => {
          console.error('加载权限树数据失败:', error);
          setTreeData([]);
        })
        .finally(() => setTreeLoading(false));
    } else {
      treeSourceRef.current = null;
      setPermCapIds(null);
      setSelectedParentId('0');
      setTreeData([]);
      setCheckedKeys([]);
      setExpandedKeys([]);
      setRoleTreeData([]);
      setUnitTreeData([]);
      setUnitCheckedKeys([]);
      setHiddenByResource({});
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  useEffect(() => {
    if (open) {
      fetchListOrgUnits(new PaginationQuery({ formValues: { status: 'ON' } }))
        .then((res) => {
          setUnitTreeData(buildOrgUnitTree((res?.items || []) as any[]));
          setUnitTreeVersion((v) => v + 1);
        })
        .catch((err) => {
          console.error('加载组织单元树失败:', err);
          setUnitTreeData([]);
        });
    }
  }, [open]);

  useEffect(() => {
    if (open && mode === 'edit' && data) {
      const normalizedPid =
        data.parentId && String(data.parentId) !== '0' ? String(data.parentId) : '0';
      setSelectedParentId(normalizedPid);
      setTimeout(() => {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          code: data.code || '',
          sortOrder: (data as any).sortOrder ?? 1,
          status: data.status || 'ON',
          dataScope: data.dataScope || 'ALL',
          homePath: (data as any).homePath || '',
          parentId: normalizedPid === '0' ? undefined : normalizedPid,
          description: (data as any).description || '',
        });
      }, 0);
      const perms = (data as any).permissions;
      if (Array.isArray(perms)) {
        setCheckedKeys(perms.map((v: any) => String(v)).filter((v: string) => v !== ''));
      }
      if (data.dataScope === 'SELECTED_UNITS') {
        const units = (data as any).orgUnits;
        if (Array.isArray(units)) {
          setUnitCheckedKeys(units.map((v: any) => String(v)).filter((v: string) => v !== ''));
        }
      }
      const byResource: Record<string, string[]> = {};
      if (Array.isArray((data as any).fieldPermissions)) {
        for (const e of (data as any).fieldPermissions) {
          if (e?.resource && Array.isArray(e.hiddenFields)) {
            byResource[e.resource] = e.hiddenFields.filter((v: any) => typeof v === 'string');
          }
        }
      }
      setHiddenByResource(byResource);
    }
  }, [open, mode, data]);

  const leafKeys = useMemo(() => collectLeafKeys(treeData), [treeData]);
  const checkedSet = useMemo(() => new Set(checkedKeys), [checkedKeys]);
  const selectedPermCount = useMemo(
    () => leafKeys.filter((k) => checkedSet.has(k)).length,
    [leafKeys, checkedSet],
  );
  const totalHiddenFields = useMemo(
    () =>
      Object.values(hiddenByResource).reduce((acc, list) => acc + (list?.length || 0), 0),
    [hiddenByResource],
  );

  const isPermFiltered = permSearch.trim() !== '' || permOnlySelected;
  const filteredPermTree = useMemo(
    () => filterTree(treeData, permSearch, permOnlySelected, checkedSet),
    [treeData, permSearch, permOnlySelected, checkedSet],
  );

  useEffect(() => {
    if (isPermFiltered) {
      setExpandedKeys(collectAllKeys(filteredPermTree));
    }
  }, [isPermFiltered, filteredPermTree]);

  const renderPermTitle = (node: any) => {
    if (node.children?.length) {
      const childLeafIds = collectLeafKeys(node.children);
      const checkedInGroup = childLeafIds.filter((id) => checkedSet.has(id)).length;
      return (
        <span className="inline-flex items-center gap-2">
          <span className="font-medium text-slate-800 dark:text-slate-100">{node.title}</span>
          <span
            className={`rounded-full px-1.5 text-[11px] leading-4 ${
              checkedInGroup > 0
                ? 'bg-blue-500/15 text-blue-600 dark:text-blue-400'
                : 'bg-slate-200/70 text-slate-500 dark:bg-slate-700/60 dark:text-slate-400'
            }`}
          >
            {checkedInGroup > 0 ? `${checkedInGroup}/${childLeafIds.length}` : childLeafIds.length}
          </span>
        </span>
      );
    }
    return <span className="text-slate-700 dark:text-slate-200">{node.title}</span>;
  };

  const toggleHiddenField = (resource: string, field: string, checked: boolean) => {
    setHiddenByResource((prev) => {
      const current = new Set(prev[resource] ?? []);
      if (checked) {
        current.add(field);
      } else {
        current.delete(field);
      }
      return { ...prev, [resource]: Array.from(current) };
    });
  };

  const createMutation = useCreateRole({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listRoles'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateRole({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listRoles'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const handleSubmit = async (values: any) => {
    const submittedPerms = extractLeafIds(checkedKeys, treeData);
    const storedPerms: string[] = Array.isArray((data as any)?.permissions)
      ? (data as any).permissions.map((v: any) => String(v)).filter((v: string) => v !== '')
      : [];
    const outOfCap = permCapIds
      ? storedPerms.filter((id) => !permCapIds!.includes(id))
      : [];

    const doSubmit = async () => {
      setConfirmLoading(true);
      try {
        const payload = {
          ...values,
          permissions: submittedPerms,
          ...(isPlatformAdmin
            ? {}
            : mode === 'create'
              ? { code: `r-${Date.now().toString(36)}` }
              : { code: undefined }),
          parentId: selectedParentId || '0',
        };

        if (values.dataScope === 'SELECTED_UNITS') {
          payload.orgUnits = unitCheckedKeys;
        }

        payload.fieldPermissions = ROLE_FIELD_RESOURCES.map(({ resource }) => ({
          resource,
          hiddenFields: hiddenByResource[resource] ?? [],
        })).filter((e: any) => e.hiddenFields.length > 0);

        if (mode === 'create') {
          await createMutation.mutateAsync({ data: payload });
        } else if (data?.id) {
          await updateMutation.mutateAsync({ id: data.id, values: payload });
        }
      } catch (err) {
        console.error('Submit role failed:', err);
        return false;
      } finally {
        setConfirmLoading(false);
      }
    };

    if (outOfCap.length > 0) {
      modal.confirm({
        title: t('permTrimConfirmTitle'),
        content: t('permTrimConfirmContent', { count: outOfCap.length }),
        okText: t('common:button.submit'),
        cancelText: t('common:button.cancel'),
        onOk: doSubmit,
      });
      return;
    }
    await doSubmit();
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
        dataScope: 'ALL',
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
      {/* 基础信息卡片：2 列紧凑网格 */}
      <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 p-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50">
        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ProFormText
            name="name"
            label={t('name')}
            placeholder={t('namePlaceholder')}
            rules={[{ required: true, message: t('requiredName') }]}
            fieldProps={{ allowClear: true }}
          />

          {isPlatformAdmin && (
            <ProFormText
              name="code"
              label={t('code')}
              placeholder={t('codePlaceholder')}
              rules={[
                { required: true, message: t('requiredCode') },
                {
                  validator: (_, value: string) =>
                    !value || !isReservedRoleCode(value) || data?.code === value
                      ? Promise.resolve()
                      : Promise.reject(new Error(t('reservedCode'))),
                },
              ]}
              fieldProps={{ allowClear: true }}
            />
          )}

          <ProFormDigit
            name="sortOrder"
            label={t('sortOrder')}
            placeholder={t('sortOrderPlaceholder')}
            rules={[{ required: true }]}
            fieldProps={{ precision: 0, min: 0, className: 'w-full' }}
          />

          <ProFormRadio.Group
            name="status"
            label={t('status')}
            rules={[{ required: true, message: t('requiredStatus') }]}
            options={getStatusOptions(t)}
            fieldProps={{ optionType: 'button', buttonStyle: 'solid' }}
          />

          <ProFormSelect
            name="dataScope"
            label={t('dataScope')}
            placeholder={t('dataScopePlaceholder')}
            options={getDataScopeOptions(t)}
            rules={[{ required: true, message: t('requiredDataScope') }]}
            fieldProps={{ allowClear: false }}
          />

          <ProFormText
            name="homePath"
            label={t('homePath')}
            placeholder={t('homePathPlaceholder')}
            fieldProps={{ allowClear: true }}
          />

          <ProFormTreeSelect
            name="parentId"
            label={t('parentId')}
            placeholder={t('parentIdPlaceholder')}
            fieldProps={{
              showSearch: true,
              treeDefaultExpandAll: true,
              treeNodeFilterProp: 'title',
              allowClear: true,
              treeData: roleTreeData,
              onChange: (value: any) => {
                handleParentChange(value == null ? '' : String(value));
              },
            }}
          />
        </div>

        <ProFormTextArea
          name="description"
          label={
            <span className="inline-flex items-center gap-2">
              {t('description')}
              <AiGenerateButton
                scene="DESCRIPTION"
                size="small"
                onGenerate={(content) => {
                  formRef.current?.setFieldValue('description', content);
                }}
              />
            </span>
          }
          placeholder={t('descriptionPlaceholder')}
          fieldProps={{ allowClear: true, rows: 2 }}
        />
      </div>

      {/* 自定义数据范围：指定部门 */}
      <ProFormDependency name={['dataScope']}>
        {({ dataScope }) =>
          dataScope === 'SELECTED_UNITS' ? (
            <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
              <div className="mb-2 flex items-center justify-between">
                <span className="text-sm font-medium text-slate-800 dark:text-slate-100">
                  {t('orgUnits')}
                </span>
                <span className="rounded-full bg-slate-200/80 px-2 py-0.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300">
                  {unitCheckedKeys.length}
                </span>
              </div>
              {unitTreeData.length > 0 ? (
                <div className="rounded-lg border border-slate-200 bg-white p-2 dark:border-[#263349] dark:bg-[#111827]">
                  <Tree
                    checkable
                    blockNode
                    checkedKeys={unitCheckedKeys}
                    onCheck={(checked) => setUnitCheckedKeys(checked as string[])}
                    treeData={unitTreeData}
                    defaultExpandAll
                    key={unitTreeVersion}
                    className="max-h-60 overflow-auto"
                  />
                </div>
              ) : (
                <div className="rounded-lg border border-dashed border-slate-300 py-4 text-center text-sm text-slate-400 dark:border-[#263349]">
                  {t('noOrgUnitData')}
                </div>
              )}
            </div>
          ) : null
        }
      </ProFormDependency>

      {/* 权限配置 / 字段权限：Tabs 切换 */}
      <Tabs
        activeKey={activeTab}
        onChange={(k) => setActiveTab(k as 'permissions' | 'fields')}
        items={[
          {
            key: 'permissions',
            label: (
              <span className="inline-flex items-center gap-1.5">
                <SafetyCertificateOutlined />
                <span>{t('permissions')}</span>
                <span className="rounded-full bg-slate-200/80 px-1.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300">
                  {selectedPermCount}/{leafKeys.length}
                </span>
              </span>
            ),
            children: (
              <Spin spinning={treeLoading}>
                {permCapIds != null && (
                  <p className="mb-2 text-xs text-slate-500 dark:text-slate-400">
                    {t('permCapHint')}
                  </p>
                )}
                <div className="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]">
                  <div className="flex flex-wrap items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]">
                    <Input
                      size="small"
                      allowClear
                      prefix={<SearchOutlined className="text-slate-400" />}
                      placeholder={t('searchPermPlaceholder')}
                      value={permSearch}
                      onChange={(e) => setPermSearch(e.target.value)}
                      className="min-w-[180px] flex-1"
                    />
                    <Button
                      size="small"
                      type={permOnlySelected ? 'primary' : 'default'}
                      ghost={permOnlySelected}
                      onClick={() => setPermOnlySelected((v) => !v)}
                    >
                      {t('onlySelected', { count: selectedPermCount })}
                    </Button>
                    <div className="flex items-center gap-0.5 border-l border-slate-200 pl-2 dark:border-[#263349]">
                      <Tooltip title={t('expandAll')}>
                        <Button
                          type="text"
                          size="small"
                          icon={<NodeExpandOutlined />}
                          onClick={() => setExpandedKeys(collectAllKeys(filteredPermTree))}
                        />
                      </Tooltip>
                      <Tooltip title={t('collapseAll')}>
                        <Button
                          type="text"
                          size="small"
                          icon={<NodeCollapseOutlined />}
                          onClick={() => setExpandedKeys([])}
                        />
                      </Tooltip>
                      <Tooltip title={t('selectAll')}>
                        <Button
                          type="text"
                          size="small"
                          icon={<CheckSquareOutlined />}
                          onClick={() => setCheckedKeys(leafKeys)}
                        />
                      </Tooltip>
                      <Tooltip title={t('clearAll')}>
                        <Button
                          type="text"
                          size="small"
                          icon={<BorderOutlined />}
                          onClick={() => setCheckedKeys([])}
                        />
                      </Tooltip>
                    </div>
                  </div>
                  <div className="max-h-[calc(100vh-440px)] min-h-[260px] overflow-auto p-2">
                    {filteredPermTree.length > 0 ? (
                      <Tree
                        checkable
                        blockNode
                        checkedKeys={checkedKeys}
                        onCheck={(checked) => {
                          const next = (Array.isArray(checked) ? checked : checked.checked).map(
                            String,
                          );
                          if (isPermFiltered) {
                            setCheckedKeys((prev) =>
                              mergeFilteredCheck(prev, next, filteredPermTree),
                            );
                          } else {
                            setCheckedKeys(next);
                          }
                        }}
                        expandedKeys={expandedKeys}
                        onExpand={(keys) => setExpandedKeys(keys as React.Key[])}
                        treeData={filteredPermTree}
                        titleRender={renderPermTitle}
                      />
                    ) : (
                      <Empty
                        image={Empty.PRESENTED_IMAGE_SIMPLE}
                        description={treeLoading ? '' : t('noMatchingPermissions', { defaultValue: 'No matching permissions' })}
                        className="my-10"
                      />
                    )}
                  </div>
                </div>
              </Spin>
            ),
          },
          {
            key: 'fields',
            label: (
              <span className="inline-flex items-center gap-1.5">
                <EyeInvisibleOutlined />
                <span>{t('fieldPerm.title')}</span>
                <span className="rounded-full bg-slate-200/80 px-1.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300">
                  {totalHiddenFields}
                </span>
              </span>
            ),
            children: (
              <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
                <p className="mb-3 text-xs text-slate-500 dark:text-slate-400">
                  {t('fieldPerm.hint')}
                </p>
                <div className="flex flex-col gap-4">
                  {ROLE_FIELD_RESOURCES.map(({ resource, options }) => {
                    const opts = options(t);
                    const selected = new Set(hiddenByResource[resource] ?? []);
                    return (
                      <div key={resource}>
                        <div className="mb-2 flex items-center justify-between">
                          <span className="text-xs font-semibold text-slate-700 dark:text-slate-200">
                            {resource}
                          </span>
                          <span className="text-[11px] text-slate-500 dark:text-slate-400">
                            {selected.size}/{opts.length}
                          </span>
                        </div>
                        <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2 md:grid-cols-3">
                          {opts.map((opt) => {
                            const isChecked = selected.has(opt.value);
                            return (
                              <label
                                key={opt.value}
                                className={`flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2.5 transition-colors select-none ${
                                  isChecked
                                    ? 'border-blue-500/60 bg-blue-50/80 dark:border-blue-500/60 dark:bg-blue-500/15'
                                    : 'border-slate-200 bg-white hover:border-slate-300 dark:border-[#2a3950] dark:bg-[#1a2436] dark:hover:border-[#3b4f6e]'
                                }`}
                              >
                                <Checkbox
                                  checked={isChecked}
                                  onChange={(e) =>
                                    toggleHiddenField(resource, opt.value, e.target.checked)
                                  }
                                />
                                <span className="text-[13px] leading-none text-slate-700 dark:text-slate-200">
                                  {opt.label}
                                </span>
                              </label>
                            );
                          })}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
            ),
          },
        ]}
      />
    </DrawerForm>
  );
};

export default RoleDrawer;
