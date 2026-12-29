<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { Button as AButton, Checkbox as ACheckbox, CheckboxGroup as ACheckboxGroup, notification, Tag as ATag } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  planExpiryPolicyList,
  planVersionList,
  planModuleList,
  useCreatePlan,
  useUpdatePlan,
  useCreatePlanModule,
  useDeletePlanModule,
  fetchListPlanModules,
  fetchBusinessModules,
} from '#/api';
import { PaginationQuery } from '@go-wind/admin-core';

const { mutateAsync: createPlan } = useCreatePlan();
const { mutateAsync: updatePlan } = useUpdatePlan();
const { mutateAsync: createModuleMut } = useCreatePlanModule();
const { mutateAsync: deleteModuleMut } = useDeletePlanModule();

const existingModules = ref<string[]>([]);

const data = ref();

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.plan.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.plan.moduleName') }),
);
// const isCreate = computed(() => data.value?.create);

const selectedModulesState = ref<string[]>([]);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  layout: 'vertical',
  wrapperClass: 'grid-cols-1 sm:grid-cols-2 gap-x-4',
  // 所有表单项共用，可单独在表单内覆盖
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.plan.name'),
      formItemClass: 'sm:col-span-2',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Select',
      fieldName: 'version',
      label: $t('page.plan.version'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: planVersionList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
      rules: 'selectRequired',
    },
    {
      component: 'Select',
      fieldName: 'expiryPolicy',
      label: $t('page.plan.expiryPolicy'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: planExpiryPolicyList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
      rules: 'selectRequired',
    },
    {
      component: 'InputNumber',
      fieldName: 'dataRetentionDays',
      label: $t('page.plan.dataRetentionDays'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
        min: 0,
        addonAfter: $t('page.plan.daysUnit'),
      },
    },
    {
      component: 'Select',
      fieldName: 'moduleWhitelist',
      label: $t('page.plan.moduleWhitelist'),
      formItemClass: 'sm:col-span-2',
      hideLabel: true,
      componentProps: {},
    },
    {
      component: 'Textarea',
      fieldName: 'description',
      label: $t('ui.table.description'),
      formItemClass: 'sm:col-span-2',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
        autoSize: { minRows: 2, maxRows: 4 },
      },
    },
    {
      component: 'Textarea',
      fieldName: 'remark',
      label: $t('ui.table.remark'),
      formItemClass: 'sm:col-span-2',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
        autoSize: { minRows: 2, maxRows: 4 },
      },
    },
  ],
});

function updateModules(next: string[]) {
  selectedModulesState.value = next;
  void baseFormApi.setFieldValue('moduleWhitelist', next);
}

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

    // 剥离模块白名单字段，不传入套餐主体 CRUD。
    const { moduleWhitelist, ...planValues } = values;
    const selectedModules: string[] = Array.isArray(moduleWhitelist)
      ? moduleWhitelist
      : [];


    try {
      // useCreatePlan 内部已包 { data: {...} }，这里再包一层会让后端解析出空 Plan
      await (data.value?.create
        ? createPlan({ ...planValues })
        : updatePlan({ id: data.value.row.id, values: planValues }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      closeGuard.markClean();

      // 编辑模式下同步模块白名单 diff
      if (!data.value?.create && data.value.row?.id) {
        const planId = data.value.row.id;
        const toAdd = selectedModules.filter(
          (m) => !existingModules.value.includes(m),
        );
        const toRemove = existingModules.value.filter(
          (m) => !selectedModules.includes(m),
        );

        // 查找已有模块记录以获取删除所需的 ID
        let existingItems: any[] = [];
        try {
          const resp = await fetchListPlanModules(
            new PaginationQuery({
              paging: { page: 1, pageSize: 999 },
              formValues: { plan_id: planId },
            }),
          );
          existingItems = resp?.items || [];
        } catch (error) {
          console.error('Failed to list existing plan modules:', error);
          existingItems = [];
        }

        for (const mod of toAdd) {
          await createModuleMut({ planId: planId, moduleCode: mod } as any);
        }
        for (const mod of toRemove) {
          // eslint-disable-next-line @typescript-eslint/no-explicit-any
          const item = existingItems.find(
            (it: any) => (it?.moduleCode ?? it?.module) === mod,
          );
          if (item?.id) {
            await deleteModuleMut({ id: item.id } as any);
          }
        }
      }
    } catch (error) {
      console.error('Failed to save plan:', error);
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
      // 业务模块注册表（套餐白名单下拉数据源，issue #29）
      void fetchBusinessModules();
      // 获取传入的数据
      data.value = drawerApi.getData<Record<string, any>>();

      // 为表单赋值
      if (data.value.row !== undefined) {
        await baseFormApi.setValues(data.value?.row);

        // 加载该套餐已有的模块白名单（回填 moduleWhitelist 后再记基线）
        try {
          await fetchListPlanModules(
            new PaginationQuery({
              paging: { page: 1, pageSize: 999 },
              formValues: { plan_id: data.value.row.id },
            }),
          ).then(async (resp: any) => {
            const names: string[] = [];
            if (resp?.items) {
              for (const item of resp.items) {
                // eslint-disable-next-line @typescript-eslint/no-explicit-any
                const mod = (item as any)?.moduleCode ?? (item as any)?.module;
                if (typeof mod === 'string' && mod.length > 0) {
                  names.push(mod);
                }
              }
            }
            existingModules.value = names;
            selectedModulesState.value = [...names];
            await baseFormApi.setValues({ moduleWhitelist: [...names] });
            await closeGuard.syncBaseline();
          });
        } catch (error) {
          console.error('Failed to load plan module whitelist:', error);
          existingModules.value = [];
          selectedModulesState.value = [];
          await closeGuard.syncBaseline();
        }
      } else {
        existingModules.value = [];
        selectedModulesState.value = [];
        await closeGuard.syncBaseline();
      }

      setLoading(false);

    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer :title="getTitle" placement="left" class="w-full max-w-[640px]">
    <BaseForm class="mx-0">
      <template #moduleWhitelist>
        <div class="w-full">
          <div class="mb-2.5 flex items-center justify-between border-b border-border pb-2">
            <div class="flex items-center gap-2">
              <span class="text-xs font-semibold tracking-wider text-muted-foreground uppercase">
                {{ $t('page.plan.sectionModules') }}
              </span>
              <ATag color="blue" :bordered="false" class="!m-0 !rounded-full !text-[11px]">
                {{
                  $t('page.plan.selectedCount', {
                    selected: selectedModulesState.length,
                    total: planModuleList.length,
                  })
                }}
              </ATag>
            </div>
            <div class="flex items-center gap-1">
              <AButton
                type="link"
                size="small"
                class="!h-auto !px-1.5 !py-0 !text-xs"
                @click="updateModules(planModuleList.map((m) => m.value))"
              >
                {{ $t('page.plan.selectAll') }}
              </AButton>
              <AButton
                type="link"
                size="small"
                class="!h-auto !px-1.5 !py-0 !text-xs"
                @click="updateModules([])"
              >
                {{ $t('page.plan.clearAll') }}
              </AButton>
            </div>
          </div>
          <ACheckboxGroup
            :value="selectedModulesState"
            class="grid w-full grid-cols-2 gap-2 sm:grid-cols-3"
            @change="(val: any) => updateModules(val as string[])"
          >
            <label
              v-for="item in planModuleList"
              :key="item.value"
              class="flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-xs transition-colors"
              :class="
                selectedModulesState.includes(item.value)
                  ? 'border-primary/50 bg-primary/10 text-foreground dark:border-primary/60 dark:bg-primary/15 dark:text-[#f8fafc]'
                  : 'border-slate-200 bg-slate-50/70 text-slate-600 hover:border-primary/35 dark:border-[#263349] dark:bg-[#161f30] dark:text-[#94a3b8] dark:hover:border-[#3b4c66]'
              "
            >
              <ACheckbox :value="item.value" />
              <span class="truncate font-medium">{{ item.label }}</span>
            </label>
          </ACheckboxGroup>
        </div>
      </template>
    </BaseForm>
  </Drawer>
</template>
