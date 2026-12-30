<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type {
  dictservicev1_DictEntryI18n as DictEntryI18n,
  dictservicev1_DictType as DictType,
} from '#/api';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm, z } from '#/adapter/form';
import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  enableBoolList,
  fetchListDictTypes,
  PaginationQuery,
  useCreateDictEntry,
  useUpdateDictEntry,
} from '#/api';
import { useDictViewStore } from '#/views/app/system/dict/dict-view.state';

const { mutateAsync: createDictEntry } = useCreateDictEntry();
const { mutateAsync: updateDictEntry } = useUpdateDictEntry();
const dictViewStore = useDictViewStore();

const data = ref();

// 创建态暂存的 i18n 行：此时条目尚未落库无 id，不能像编辑态那样逐行
// updateDictEntry，确认时随 createDictEntry 一并提交。
const pendingI18n = ref<Record<string, DictEntryI18n>>({});
const i18nTotalCount = ref(0);
const i18nFilledCount = ref(0);

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.dict.dictEntry') })
    : $t('ui.modal.update', { moduleName: $t('page.dict.dictEntry') }),
);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  layout: 'vertical',
  wrapperClass: 'grid-cols-1 sm:grid-cols-6 gap-x-4',
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'ApiSelect',
      fieldName: 'typeId',
      label: $t('page.dict.typeId'),
      rules: 'required',
      defaultValue: dictViewStore.currentTypeId,
      formItemClass: 'sm:col-span-3',
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        showSearch: true,
        allowClear: false,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        afterFetch: (data: DictType[]) => {
          return data.map((item: DictType) => ({
            label: item.typeName,
            value: item.id,
          }));
        },
        api: async () => {
          const result = await fetchListDictTypes(
            new PaginationQuery({
              formValues: {
                is_enabled: true,
              },
            }),
          );
          return result.items;
        },
      },
    },
    {
      component: 'Input',
      fieldName: 'entryValue',
      label: $t('page.dict.entryValue'),
      formItemClass: 'sm:col-span-3',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: z.string().min(1, { message: $t('ui.formRules.required') }),
    },
    {
      component: 'InputNumber',
      fieldName: 'numericValue',
      label: $t('page.dict.numericValue'),
      formItemClass: 'sm:col-span-2',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'InputNumber',
      fieldName: 'sortOrder',
      defaultValue: 1,
      label: $t('ui.table.sortOrder'),
      formItemClass: 'sm:col-span-2',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'RadioGroup',
      fieldName: 'isEnabled',
      label: $t('ui.table.status'),
      defaultValue: true,
      rules: 'selectRequired',
      formItemClass: 'sm:col-span-2',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        class: 'flex flex-wrap',
        options: enableBoolList,
      },
    },
  ],
});

const gridOptions: VxeGridProps<DictEntryI18n> = {
  stripe: false,
  toolbarConfig: {
    enabled: false,
  },
  exportConfig: {},
  pagerConfig: {
    enabled: false,
  },
  rowConfig: {
    isHover: true,
    isCurrent: true,
  },
  editConfig: {
    mode: 'row',
    trigger: 'click',
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const gridData = [];
        const language = await dictViewStore.fetchLanguageList(
          page.currentPage,
          page.pageSize,
          formValues,
        );

        const i18nMap = (data.value?.row?.i18n ?? {}) as Record<
          string,
          { description?: string; entryLabel?: string }
        >;

        for (const lang of language.items || []) {
          const languageCode = lang.languageCode || '';
          if (languageCode === '') {
            continue;
          }

          gridData.push({
            languageCode,
            languageName: lang.nativeName,
            entryLabel: i18nMap[languageCode]?.entryLabel ?? '',
            description: i18nMap[languageCode]?.description ?? '',
          });
        }

        i18nTotalCount.value = gridData.length;
        i18nFilledCount.value = gridData.filter(
          (r) => (r.entryLabel || '').trim() !== '' || (r.description || '').trim() !== '',
        ).length;

        return { items: gridData, total: gridData.length };
      },
    },
  },

  columns: [
    {
      title: $t('page.dict.languageCode'),
      field: 'languageCode',
      fixed: 'left',
      width: 85,
    },
    {
      title: $t('page.dict.languageName'),
      field: 'languageName',
      width: 85,
    },
    {
      title: $t('page.dict.entryLabel'),
      field: 'entryLabel',
      editRender: { name: 'input' },
    },
    {
      title: $t('ui.table.description'),
      field: 'description',
      editRender: { name: 'input' },
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 140,
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions });

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const closeGuard = useFormCloseGuard(baseFormApi);

const [Drawer, drawerApi] = useVbenDrawer({
  onBeforeClose: () => closeGuard.onBeforeClose(),
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {

    // 校验输入的数据
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }

    // 加载条设置为加载状态
    setLoading(true);

    // 获取表单数据
    const values = await baseFormApi.getValues();


    try {
      await (data.value?.create
        ? createDictEntry({ ...values, i18n: pendingI18n.value })
        : updateDictEntry({ id: data.value.row.id, values }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      closeGuard.markClean();
    } catch (error) {
      console.error('Failed to save dict entry:', error);
      notification.error({
        message: data.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      // 关闭窗口
      drawerApi.close();
      setLoading(false);
    }
  },

  async onOpenChange(isOpen: boolean) {
    if (isOpen) {
      // 获取传入的数据
      data.value = drawerApi.getData<Record<string, any>>();

      pendingI18n.value = {};

      // 为表单赋值
      if (data.value.row === undefined) {
        baseFormApi.setValues({ typeId: dictViewStore.currentTypeId });
      } else {
        data.value.row.typeId = dictViewStore.currentTypeId;
        await baseFormApi.setValues(data.value?.row);
      }
      await closeGuard.syncBaseline();

      setLoading(false);

    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}

function hasEditStatus(row: DictEntryI18n) {
  return gridApi.grid?.isEditByRow(row);
}

function editRowEvent(row: DictEntryI18n) {
  gridApi.grid?.setEditRow(row);
}

async function saveRowEvent(row: DictEntryI18n) {
  await gridApi.grid?.clearEdit();

  if (row.languageCode === undefined) {
    return;
  }

  const i18nItem: DictEntryI18n = {
    languageCode: row.languageCode,
    entryLabel: row.entryLabel,
    description: row.description,
  };

  // 创建态：条目尚无 id，只暂存，随确认时的 createDictEntry 一并提交。
  if (data.value?.create) {
    pendingI18n.value[row.languageCode] = i18nItem;
    return;
  }

  data.value.row.i18n[row.languageCode] = i18nItem;

  gridApi.setLoading(true);

  try {
    const values = await baseFormApi.getValues();
    await updateDictEntry({
      id: data.value.row.id,
      values: {
        ...values,
        i18n: data.value.row.i18n,
      },
    });

    notification.success({
      message: $t('ui.notification.save_success'),
    });
  } catch (error) {
    console.error('Failed to save dict entry i18n:', error);
    notification.error({
      message: $t('ui.notification.update_failed'),
    });
    return;
  } finally {
    gridApi.setLoading(false);
    await gridApi.reload();
  }
}

const cancelRowEvent = (_row: DictEntryI18n) => {
  gridApi.grid?.clearEdit();
};
</script>

<template>
  <Drawer :title="getTitle" class="w-[740px]">
    <!-- 基础信息卡片 -->
    <div
      class="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 px-4 pt-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50"
    >
      <BaseForm />
    </div>

    <!-- 多语言配置卡片 -->
    <div
      class="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
    >
      <div
        class="flex items-center justify-between border-b border-slate-200 bg-slate-50/80 px-4 py-2.5 dark:border-[#263349] dark:bg-[#161f30]"
      >
        <span class="text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.dict.i18nConfig') }}
        </span>
        <span
          class="rounded-full px-2 py-0.5 text-[11px] leading-4"
          :class="
            i18nFilledCount > 0
              ? 'bg-blue-500/15 text-blue-600 dark:text-blue-400'
              : 'bg-slate-200/80 text-slate-500 dark:bg-slate-700/70 dark:text-slate-300'
          "
        >
          {{ $t('page.dict.filledProgress', { filled: i18nFilledCount, total: i18nTotalCount }) }}
        </span>
      </div>
      <Grid>
        <template #action="{ row }">
          <template v-if="hasEditStatus(row)">
            <a-button type="link" @click="saveRowEvent(row)">
              {{ $t('ui.button.save') }}
            </a-button>
            <a-button type="link" @click="cancelRowEvent(row)">
              {{ $t('ui.button.cancel') }}
            </a-button>
          </template>
          <template v-else>
            <a-button type="link" @click="editRowEvent(row)">
              {{ $t('ui.button.edit') }}
            </a-button>
          </template>
        </template>
      </Grid>
    </div>
  </Drawer>
</template>
