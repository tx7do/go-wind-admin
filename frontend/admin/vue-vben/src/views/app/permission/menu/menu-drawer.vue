<script lang="ts" setup>
import type { ChangeEvent } from 'ant-design-vue/es/_util/EventInterface';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t, $te } from '@vben/locales';

import lucide from '@iconify/json/json/lucide.json';
import { addCollection } from '@iconify/vue';
import { Checkbox, notification } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  buildMenuTree,
  fetchListMenus,
  isButton,
  isCatalog,
  isMenu,
  menuTypeList,
  PaginationQuery,
  statusList,
  useCreateMenu,
  useUpdateMenu,
} from '#/api';

type MetaSwitchKey =
  | 'affixTab'
  | 'hideChildrenInMenu'
  | 'hideInBreadcrumb'
  | 'hideInMenu'
  | 'hideInTab'
  | 'keepAlive';

const { mutateAsync: createMenu } = useCreateMenu();
const { mutateAsync: updateMenu } = useUpdateMenu();

addCollection(lucide);

const data = ref();
const currentType = ref<string>('MENU');

const titleSuffix = reactive({ title: '' });
const metaSwitches = reactive<Record<MetaSwitchKey, boolean>>({
  keepAlive: false,
  affixTab: false,
  hideInMenu: false,
  hideChildrenInMenu: false,
  hideInBreadcrumb: false,
  hideInTab: false,
});

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.menu.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.menu.moduleName') }),
);

const visibleSwitchOptions = computed<Array<{ key: MetaSwitchKey; label: string }>>(() => {
  const type = currentType.value;
  const all: Array<{ key: MetaSwitchKey; label: string; show: boolean }> = [
    { key: 'keepAlive', label: $t('page.menu.keepAlive'), show: type === 'MENU' },
    {
      key: 'affixTab',
      label: $t('page.menu.affixTab'),
      show: ['EMBEDDED', 'MENU'].includes(type),
    },
    { key: 'hideInMenu', label: $t('page.menu.hideInMenu'), show: type !== 'BUTTON' },
    {
      key: 'hideChildrenInMenu',
      label: $t('page.menu.hideChildrenInMenu'),
      show: ['CATALOG', 'MENU'].includes(type),
    },
    {
      key: 'hideInBreadcrumb',
      label: $t('page.menu.hideInBreadcrumb'),
      show: !['BUTTON', 'LINK'].includes(type),
    },
    {
      key: 'hideInTab',
      label: $t('page.menu.hideInTab'),
      show: !['BUTTON', 'LINK'].includes(type),
    },
  ];
  return all.filter((item) => item.show).map(({ key, label }) => ({ key, label }));
});

const checkedSwitchCount = computed(
  () => visibleSwitchOptions.value.filter((opt) => metaSwitches[opt.key]).length,
);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  layout: 'vertical',
  commonConfig: {
    formItemClass: 'col-span-2 md:col-span-1',
  },
  wrapperClass: 'grid-cols-2 gap-x-4',
  schema: [
    {
      component: 'RadioGroup',
      fieldName: 'type',
      label: $t('page.menu.type'),
      defaultValue: 'MENU',
      formItemClass: 'col-span-2 md:col-span-2',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        options: menuTypeList,
        onChange: (e: any) => {
          currentType.value = e?.target?.value ?? e ?? 'MENU';
        },
      },
    },
    {
      component: 'Input',
      fieldName: 'meta.title',
      label: $t('page.menu.title'),
      rules: 'required',
      componentProps() {
        return {
          placeholder: $t('ui.placeholder.input'),
          allowClear: true,
          addonAfter: titleSuffix.title,
          onChange({ target: { value } }: ChangeEvent) {
            titleSuffix.title = value && $te(value) ? $t(value) : '';
          },
        };
      },
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'parentId',
      label: $t('page.menu.parentId'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        class: 'w-full',
        showSearch: true,
        treeDefaultExpandAll: true,
        numberToString: true,
        allowClear: true,
        childrenField: 'children',
        labelField: 'meta.title',
        valueField: 'id',
        treeNodeFilterProp: 'label',
        api: async () => {
          const fieldValue = baseFormApi.form.values;
          const result = await fetchListMenus(
            new PaginationQuery({
              formValues: {
                parentId: fieldValue.parentId,
                status: 'ON',
              },
            }),
          );
          return result.items;
        },
        afterFetch: (data: any) => buildMenuTree(data),
      },
    },
    {
      component: 'InputNumber',
      fieldName: 'meta.order',
      label: $t('page.menu.order'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        class: 'w-full',
        min: 0,
      },
    },
    {
      component: 'IconPicker',
      fieldName: 'meta.icon',
      label: $t('page.menu.icon'),
      componentProps: {
        prefix: 'lucide',
      },
      dependencies: {
        show: (values) => !isButton(values.type),
        triggerFields: ['type'],
      },
    },
    {
      component: 'Input',
      fieldName: 'path',
      label: $t('page.menu.path'),
      rules: 'required',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      dependencies: {
        show: (values) => !isButton(values.type),
        triggerFields: ['type'],
      },
    },
    {
      component: 'Input',
      fieldName: 'component',
      label: $t('page.menu.component'),
      defaultValue: 'BasicLayout',
      rules: 'required',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      dependencies: {
        show: (values) => isMenu(values.type),
        triggerFields: ['type'],
      },
    },
    {
      component: 'Select',
      fieldName: 'meta.authority',
      label: $t('page.menu.authority'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
        mode: 'tags',
        tokenSeparators: [','],
        class: 'w-full',
      },
      dependencies: {
        show: (values) => !isCatalog(values.type),
        triggerFields: ['type'],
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
    const finalValues: Record<string, any> = {
      ...values,
      meta: {
        ...(values.meta || {}),
        keepAlive: metaSwitches.keepAlive,
        affixTab: metaSwitches.affixTab,
        hideInMenu: metaSwitches.hideInMenu,
        hideChildrenInMenu: metaSwitches.hideChildrenInMenu,
        hideInBreadcrumb: metaSwitches.hideInBreadcrumb,
        hideInTab: metaSwitches.hideInTab,
      },
    };
    if (!finalValues.parentId) {
      delete finalValues.parentId;
    }

    try {
      await (data.value?.create
        ? createMenu(finalValues)
        : updateMenu({ id: data.value.row.id, values: finalValues }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      closeGuard.markClean();
    } catch (err) {
      console.error('Submit menu failed:', err);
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
      const row = data.value?.row;
      currentType.value = row?.type ?? 'MENU';
      const meta = row?.meta ?? {};
      metaSwitches.keepAlive = Boolean(meta.keepAlive);
      metaSwitches.affixTab = Boolean(meta.affixTab);
      metaSwitches.hideInMenu = Boolean(meta.hideInMenu);
      metaSwitches.hideChildrenInMenu = Boolean(meta.hideChildrenInMenu);
      metaSwitches.hideInBreadcrumb = Boolean(meta.hideInBreadcrumb);
      metaSwitches.hideInTab = Boolean(meta.hideInTab);

      titleSuffix.title = meta.title ? $t(meta.title) : '';

      await baseFormApi.setValues(row);
      await closeGuard.syncBaseline();

      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ loading });
}
</script>

<template>
  <Drawer :title="getTitle" class="w-[740px]">
    <!-- 基础信息卡片 -->
    <div
      class="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 px-4 pt-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50"
    >
      <BaseForm />
    </div>

    <!-- 高级设置：3 列卡片式开关网格 -->
    <div
      v-if="visibleSwitchOptions.length > 0"
      class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
    >
      <div class="mb-3 flex items-center justify-between">
        <span class="text-sm font-medium text-foreground">
          {{ $t('page.menu.advancedSettings') }}
        </span>
        <span
          class="rounded-full bg-slate-200/80 px-2 py-0.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300"
        >
          {{ checkedSwitchCount }}/{{ visibleSwitchOptions.length }}
        </span>
      </div>

      <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 md:grid-cols-3">
        <label
          v-for="opt in visibleSwitchOptions"
          :key="opt.key"
          class="flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2.5 transition-colors select-none"
          :class="
            metaSwitches[opt.key]
              ? 'border-blue-500/60 bg-blue-50/80 dark:border-blue-500/60 dark:bg-blue-500/15'
              : 'border-slate-200 bg-white hover:border-slate-300 dark:border-[#2a3950] dark:bg-[#1a2436] dark:hover:border-[#3b4f6e]'
          "
        >
          <Checkbox v-model:checked="metaSwitches[opt.key]" />
          <span class="text-[13px] leading-none text-foreground">
            {{ opt.label }}
          </span>
        </label>
      </div>
    </div>
  </Drawer>
</template>
