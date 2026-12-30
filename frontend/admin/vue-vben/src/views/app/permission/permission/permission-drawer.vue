<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { notification, Tabs, TabPane } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  buildMenuTree,
  buildPermissionGroupTree,
  fetchListApis,
  fetchListMenus,
  fetchListPermissionGroups,
  PaginationQuery,
  statusList,
  useCreatePermission,
  useUpdatePermission,
} from '#/api';
import { deepClone, extractLeafIds, filterIds } from '#/utils';

import PermissionCheckTree from './permission-check-tree.vue';

const { mutateAsync: createPermission } = useCreatePermission();
const { mutateAsync: updatePermission } = useUpdatePermission();

const data = ref();
const activeTab = ref<'apis' | 'menus'>('menus');

const menuTreeData = ref<any[]>([]);
const menuTreeLoading = ref(false);
const menuIds = ref<any[]>([]);
const menuTreeRef = ref<InstanceType<typeof PermissionCheckTree>>();

const apiTreeData = ref<any[]>([]);
const apiTreeLoading = ref(false);
const apiIds = ref<any[]>([]);
const apiTreeRef = ref<InstanceType<typeof PermissionCheckTree>>();

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.permission.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.permission.moduleName') }),
);

function collectAllKeys(nodes: any[]): string[] {
  const keys: string[] = [];
  const walk = (list: any[]) => {
    for (const node of list) {
      keys.push(String(node.key));
      if (node.children?.length) walk(node.children);
    }
  };
  walk(nodes);
  return keys;
}

function collectLeafKeys(nodes: any[]): string[] {
  const keys: string[] = [];
  const walk = (list: any[]) => {
    for (const node of list) {
      if (node.children?.length) {
        walk(node.children);
      } else if (node.key != null) {
        keys.push(String(node.key));
      }
    }
  };
  walk(nodes);
  return keys;
}

const menuAllKeys = computed(() => collectAllKeys(menuTreeData.value));
const apiLeafKeys = computed(() => collectLeafKeys(apiTreeData.value));
const menuSelectedCount = computed(() => {
  const set = new Set((menuIds.value ?? []).map(String));
  return menuAllKeys.value.filter((k) => set.has(k)).length;
});
const apiSelectedCount = computed(() => {
  const set = new Set((apiIds.value ?? []).map(String));
  return apiLeafKeys.value.filter((k) => set.has(k)).length;
});

function menuTitle(raw: string): string {
  if (!raw) return '';
  const translated = $t(raw);
  return translated && translated !== raw ? translated : raw;
}

function toMenuCheckTree(menus: any[]): any[] {
  return (menus ?? []).map((menu) => ({
    key: menu.id,
    title: menuTitle(menu.meta?.title || menu.name || ''),
    ...(Array.isArray(menu.children) && menu.children.length > 0
      ? { children: toMenuCheckTree(menu.children) }
      : {}),
  }));
}

function toApiCheckTree(apis: any[]): any[] {
  const moduleMap = new Map<string, any[]>();
  for (const item of apis ?? []) {
    if (!item) continue;
    const mod = item.module || $t('page.permissionGroup.moduleOther');
    if (!moduleMap.has(mod)) {
      moduleMap.set(mod, []);
    }
    const method = String(item.method || '').toUpperCase();
    const path = String(item.path || '');
    const description = String(item.description || item.name || '');
    const title = [method, path].filter(Boolean).join(' ');
    moduleMap.get(mod)!.push({
      key: item.id,
      title: description ? `${title} - ${description}` : title,
      apiMeta: { method, path, description },
    });
  }
  return [...moduleMap.entries()].map(([mod, children]) => ({
    key: `module_${mod}`,
    title: mod,
    apiMeta: { isModule: true, module: mod, count: children.length },
    children,
  }));
}

async function loadMenuTree() {
  menuTreeLoading.value = true;
  try {
    const res = await fetchListMenus(
      new PaginationQuery({ formValues: { status: 'ON' } }),
    );
    menuTreeData.value = toMenuCheckTree(buildMenuTree(res.items ?? []));
  } catch (error) {
    console.error('load menu tree failed', error);
    menuTreeData.value = [];
  } finally {
    menuTreeLoading.value = false;
  }
}

async function loadApiTree() {
  apiTreeLoading.value = true;
  try {
    const res = await fetchListApis(new PaginationQuery({}));
    apiTreeData.value = toApiCheckTree(res.items ?? []);
  } catch (error) {
    console.error('load api tree failed', error);
    apiTreeData.value = [];
  } finally {
    apiTreeLoading.value = false;
  }
}

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  layout: 'vertical',
  wrapperClass: 'grid-cols-1 sm:grid-cols-2 gap-x-4',
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.permission.name'),
      rules: 'required',
      componentProps() {
        return {
          placeholder: $t('ui.placeholder.input'),
          allowClear: true,
        };
      },
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.permission.code'),
      rules: 'required',
      componentProps() {
        return {
          placeholder: $t('ui.placeholder.input'),
          allowClear: true,
        };
      },
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'groupId',
      label: $t('page.permission.groupId'),
      rules: 'selectRequired',
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        class: 'w-full',
        showSearch: true,
        treeDefaultExpandAll: true,
        numberToString: false,
        allowClear: true,
        childrenField: 'children',
        labelField: 'name',
        valueField: 'id',
        treeNodeFilterProp: 'label',
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        afterFetch: (data: any) => buildPermissionGroupTree(data),
        api: async () => {
          const fieldValue = baseFormApi.form.values;
          const result = await fetchListPermissionGroups(
            new PaginationQuery({
              formValues: {
                parentId: fieldValue.groupId,
                status: 'ON',
              },
            }),
          );
          return result.items;
        },
      },
    },
    {
      component: 'RadioGroup',
      fieldName: 'status',
      defaultValue: 'ON',
      label: $t('ui.table.status'),
      rules: 'selectRequired',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        class: 'flex flex-wrap',
        options: statusList,
      },
    },
  ],
});

const closeGuard = useFormCloseGuard(baseFormApi);

const [Drawer, drawerApi] = useVbenDrawer({
  onBeforeClose: () => closeGuard.onBeforeClose(),
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }

    setLoading(true);

    const values = await baseFormApi.getValues();
    // @ts-ignore JSON.stringify
    const finalValues = deepClone(values);

    finalValues.menuIds = extractLeafIds(
      Array.isArray(menuIds.value) ? menuIds.value : [],
      menuTreeData.value,
    );
    finalValues.apiIds = filterIds(
      Array.isArray(apiIds.value) ? apiIds.value : [],
    );

    try {
      await (data.value?.create
        ? createPermission(finalValues)
        : updatePermission({ id: data.value.row.id, values: finalValues }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      closeGuard.markClean();
    } catch (err) {
      console.error('Submit permission failed:', err);
      notification.error({
        message: data.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      drawerApi.close();
      setLoading(false);
    }
  },

  async onOpenChange(isOpen) {
    if (isOpen) {
      data.value = drawerApi.getData<Record<string, any>>();
      activeTab.value = 'menus';
      menuTreeRef.value?.resetFilters?.();
      apiTreeRef.value?.resetFilters?.();

      await baseFormApi.setValues(data.value?.row);
      menuIds.value = Array.isArray(data.value?.row?.menuIds)
        ? data.value.row.menuIds.map(String)
        : [];
      apiIds.value = Array.isArray(data.value?.row?.apiIds)
        ? data.value.row.apiIds.map(String)
        : [];
      await closeGuard.syncBaseline();

      loadMenuTree();
      loadApiTree();

      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ loading });
}
</script>

<template>
  <Drawer class="w-[740px]" :title="getTitle">
    <!-- 基础信息：2×2 紧凑卡片 -->
    <div
      class="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 px-4 pt-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50"
    >
      <BaseForm />
    </div>

    <!-- 权限绑定：Tabs 切换，避免双嵌套滚动条 -->
    <Tabs v-model:active-key="activeTab">
      <TabPane key="menus">
        <template #tab>
          <span class="inline-flex items-center gap-1.5">
            <span>{{ $t('page.permission.menuIds') }}</span>
            <span class="rounded-full bg-muted px-1.5 text-[11px] leading-4 text-muted-foreground">
              {{ menuSelectedCount }}/{{ menuAllKeys.length }}
            </span>
          </span>
        </template>
        <PermissionCheckTree
          ref="menuTreeRef"
          v-model="menuIds"
          :empty-text="$t('page.permission.menuIdsPlaceholder')"
          :loading="menuTreeLoading"
          :search-placeholder="$t('page.permission.searchMenuPlaceholder')"
          :tree-data="menuTreeData"
        />
      </TabPane>

      <TabPane key="apis">
        <template #tab>
          <span class="inline-flex items-center gap-1.5">
            <span>{{ $t('page.permission.apiIds') }}</span>
            <span class="rounded-full bg-muted px-1.5 text-[11px] leading-4 text-muted-foreground">
              {{ apiSelectedCount }}/{{ apiLeafKeys.length }}
            </span>
          </span>
        </template>
        <PermissionCheckTree
          ref="apiTreeRef"
          v-model="apiIds"
          :empty-text="$t('page.permission.apiIdsPlaceholder')"
          :loading="apiTreeLoading"
          :search-placeholder="$t('page.permission.searchApiPlaceholder')"
          :tree-data="apiTreeData"
        />
      </TabPane>
    </Tabs>
  </Drawer>
</template>
