<script lang="ts" setup>
import type { FormInstance } from 'ant-design-vue';
import type { Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import {
  Form,
  FormItem,
  Input,
  InputNumber,
  Modal,
  notification,
  Segmented,
  Select,
  Switch,
  Textarea,
  TreeSelect,
} from 'ant-design-vue';

import {
  fetchListOrgUnits,
  fetchListUsers,
  orgUnitStatusList,
  orgUnitTypeList,
  PaginationQuery,
  useCreateOrgUnit,
  useUpdateOrgUnit,
} from '#/api';

interface FormState {
  address: string;
  code: string;
  description: string;
  isLegalEntity: boolean;
  leaderId?: number | string;
  name: string;
  parentId?: number | string;
  registrationNumber: string;
  remark: string;
  sortOrder: number;
  status: string;
  taxId: string;
  type?: string;
}

const { mutateAsync: createOrgUnit } = useCreateOrgUnit();
const { mutateAsync: updateOrgUnit } = useUpdateOrgUnit();

const data = ref<{ create?: boolean; row?: any }>();
const formRef = ref<FormInstance>();
const parentTreeData = ref<any[]>([]);
const leaderOptions = ref<{ label: string; value: number | string }[]>([]);

const defaultState = (): FormState => ({
  name: '',
  code: '',
  parentId: undefined,
  leaderId: undefined,
  type: undefined,
  sortOrder: 1,
  status: 'ON',
  isLegalEntity: false,
  registrationNumber: '',
  taxId: '',
  address: '',
  description: '',
  remark: '',
});

const formState = reactive<FormState>(defaultState());

const rules = computed<Record<string, Rule[]>>(() => ({
  name: [{ required: true, message: $t('ui.formRules.required') }],
  code: [{ required: true, message: $t('ui.formRules.required') }],
  type: [{ required: true, message: $t('ui.formRules.selectRequired') }],
  sortOrder: [{ required: true, message: $t('ui.formRules.required') }],
  status: [{ required: true, message: $t('ui.formRules.selectRequired') }],
}));

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.orgUnit.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.orgUnit.moduleName') }),
);

const filterOption = (input: string, option: any) =>
  String(option?.label ?? '')
    .toLowerCase()
    .includes(input.toLowerCase());

function buildOrgTreeSelect(items: any[], excludeId?: number | string): any[] {
  const result: any[] = [];
  for (const item of items) {
    if (excludeId !== undefined && String(item.id) === String(excludeId)) {
      continue;
    }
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

async function loadOptions(excludeId?: number | string) {
  try {
    const result = await fetchListOrgUnits(
      new PaginationQuery({
        formValues: { status: 'ON' },
      }),
    );
    parentTreeData.value = buildOrgTreeSelect(result.items ?? [], excludeId);
  } catch (error) {
    console.error('Failed to fetch org units for OrgDrawer:', error);
    parentTreeData.value = [];
  }

  try {
    const result = await fetchListUsers(new PaginationQuery({}));
    leaderOptions.value = (result.items ?? []).map((item: any) => ({
      label: item.nickname || item.username || String(item.id),
      value: item.id,
    }));
  } catch (error) {
    console.error('Failed to fetch users for OrgDrawer:', error);
    leaderOptions.value = [];
  }
}

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
let baseline: string | null = null;

function syncBaseline() {
  baseline = JSON.stringify(formState);
}

function markClean() {
  baseline = null;
}

async function onBeforeClose(): Promise<boolean> {
  if (baseline === null) return true;
  if (JSON.stringify(formState) === baseline) return true;
  return new Promise<boolean>((resolve) => {
    Modal.confirm({
      title: $t('ui.drawer.unsavedMessage'),
      okText: $t('ui.drawer.discardButton'),
      cancelText: $t('common.cancel'),
      onOk: () => {
        baseline = null;
        resolve(true);
      },
      onCancel: () => resolve(false),
    });
  });
}

const [Drawer, drawerApi] = useVbenDrawer({
  class: 'w-[640px]',
  onBeforeClose,
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    try {
      await formRef.value?.validate();
    } catch (error) {
      console.error('Failed to validate org unit form:', error);
      return;
    }

    setLoading(true);
    const values = { ...formState };

    try {
      await (data.value?.create
        ? createOrgUnit(values)
        : updateOrgUnit({ id: data.value?.row?.id, values }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      markClean();
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save org unit:', error);
      notification.error({
        message: data.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      setLoading(false);
    }
  },

  async onOpenChange(isOpen: boolean) {
    if (isOpen) {
      data.value = drawerApi.getData<Record<string, any>>();
      formRef.value?.clearValidate();

      const row = data.value?.row;
      if (!data.value?.create && row) {
        Object.assign(formState, defaultState(), {
          name: row.name || '',
          code: row.code || '',
          parentId: row.parentId ?? undefined,
          leaderId: row.leaderId ?? undefined,
          type: row.type ?? undefined,
          sortOrder: row.sortOrder ?? 1,
          status: row.status || 'ON',
          isLegalEntity: row.isLegalEntity ?? false,
          registrationNumber: row.registrationNumber || '',
          taxId: row.taxId || '',
          address: row.address || '',
          description: row.description || '',
          remark: row.remark || '',
        });
      } else {
        Object.assign(formState, defaultState());
      }

      syncBaseline();
      setLoading(false);
      await loadOptions(row?.id);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer class="w-[640px]" :title="getTitle">
    <Form ref="formRef" :model="formState" :rules="rules" layout="vertical">
      <div class="space-y-4">
        <!-- 卡片 1：基础信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.orgUnit.sectionBasicInfo') }}
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <FormItem name="name" :label="$t('page.orgUnit.name')">
              <Input
                v-model:value="formState.name"
                allow-clear
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="code" :label="$t('page.orgUnit.code')">
              <Input
                v-model:value="formState.code"
                allow-clear
                class="font-mono"
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="parentId" :label="$t('page.orgUnit.parentId')">
              <TreeSelect
                v-model:value="formState.parentId"
                allow-clear
                show-search
                tree-default-expand-all
                tree-node-filter-prop="label"
                :placeholder="$t('ui.placeholder.select')"
                :tree-data="parentTreeData"
              />
            </FormItem>

            <FormItem name="leaderId" :label="$t('page.orgUnit.leaderId')">
              <Select
                v-model:value="formState.leaderId"
                allow-clear
                show-search
                :filter-option="filterOption"
                :options="leaderOptions"
                :placeholder="$t('ui.placeholder.select')"
              />
            </FormItem>

            <FormItem name="type" :label="$t('page.orgUnit.type')">
              <Select
                v-model:value="formState.type"
                allow-clear
                show-search
                :filter-option="filterOption"
                :options="orgUnitTypeList"
                :placeholder="$t('ui.placeholder.select')"
              />
            </FormItem>

            <FormItem name="sortOrder" :label="$t('ui.table.sortOrder')">
              <InputNumber
                v-model:value="formState.sortOrder"
                :min="0"
                :precision="0"
                class="w-full font-mono tabular-nums"
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="status" :label="$t('ui.table.status')" class="!mb-0">
              <Segmented
                v-model:value="formState.status"
                block
                :options="orgUnitStatusList"
              />
            </FormItem>
          </div>
        </div>

        <!-- 卡片 2：工商信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]"
          >
            <span
              class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400"
            >
              {{ $t('page.orgUnit.sectionBusinessInfo') }}
            </span>
            <div class="flex items-center gap-2">
              <span class="text-xs text-slate-500 dark:text-slate-400">
                {{ $t('page.orgUnit.isLegalEntity') }}
              </span>
              <Switch v-model:checked="formState.isLegalEntity" size="small" />
            </div>
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <FormItem
              name="registrationNumber"
              :label="$t('page.orgUnit.registrationNumber')"
            >
              <Input
                v-model:value="formState.registrationNumber"
                allow-clear
                class="font-mono"
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="taxId" :label="$t('page.orgUnit.taxId')">
              <Input
                v-model:value="formState.taxId"
                allow-clear
                class="font-mono"
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>
          </div>

          <FormItem
            name="address"
            :label="$t('page.orgUnit.address')"
            class="!mb-0"
          >
            <Input
              v-model:value="formState.address"
              allow-clear
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>
        </div>

        <!-- 卡片 3：描述与备注 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.orgUnit.sectionDescriptionRemark') }}
          </div>
          <FormItem name="description" :label="$t('page.orgUnit.description')">
            <Textarea
              v-model:value="formState.description"
              allow-clear
              :rows="2"
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>

          <FormItem name="remark" :label="$t('ui.table.remark')" class="!mb-0">
            <Textarea
              v-model:value="formState.remark"
              allow-clear
              :rows="2"
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>
        </div>
      </div>
    </Form>
  </Drawer>
</template>
