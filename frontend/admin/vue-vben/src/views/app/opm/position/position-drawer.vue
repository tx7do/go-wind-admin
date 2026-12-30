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
  Textarea,
  TreeSelect,
} from 'ant-design-vue';

import {
  fetchListOrgUnits,
  PaginationQuery,
  positionTypeList,
  statusList,
  useCreatePosition,
  useUpdatePosition,
} from '#/api';

interface FormState {
  code: string;
  description: string;
  headcount: number;
  name: string;
  orgUnitId?: number | string;
  remark: string;
  sortOrder: number;
  status: string;
  type?: string;
}

const { mutateAsync: createPosition } = useCreatePosition();
const { mutateAsync: updatePosition } = useUpdatePosition();

const data = ref<{ create?: boolean; row?: any }>();
const formRef = ref<FormInstance>();
const orgTreeData = ref<any[]>([]);

const defaultState = (): FormState => ({
  name: '',
  code: '',
  type: 'REGULAR',
  orgUnitId: undefined,
  headcount: 1,
  sortOrder: 1,
  status: 'ON',
  description: '',
  remark: '',
});

const formState = reactive<FormState>(defaultState());

const rules = computed<Record<string, Rule[]>>(() => ({
  name: [{ required: true, message: $t('ui.formRules.required') }],
  code: [{ required: true, message: $t('ui.formRules.required') }],
  type: [{ required: true, message: $t('ui.formRules.selectRequired') }],
  orgUnitId: [{ required: true, message: $t('ui.formRules.selectRequired') }],
  headcount: [{ required: true, message: $t('ui.formRules.required') }],
  sortOrder: [{ required: true, message: $t('ui.formRules.required') }],
  status: [{ required: true, message: $t('ui.formRules.selectRequired') }],
}));

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.position.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.position.moduleName') }),
);

const filterOption = (input: string, option: any) =>
  String(option?.label ?? '')
    .toLowerCase()
    .includes(input.toLowerCase());

function buildOrgTreeSelect(items: any[]): any[] {
  const result: any[] = [];
  for (const item of items) {
    const node: any = {
      id: item.id,
      key: item.id,
      value: item.id,
      title: item.name || String(item.id),
      label: item.name || String(item.id),
    };
    if (item.children && item.children.length > 0) {
      const children = buildOrgTreeSelect(item.children);
      if (children.length > 0) {
        node.children = children;
      }
    }
    result.push(node);
  }
  return result;
}

async function loadOrgTree() {
  try {
    const result = await fetchListOrgUnits(
      new PaginationQuery({
        formValues: { status: 'ON' },
      }),
    );
    orgTreeData.value = buildOrgTreeSelect(result.items ?? []);
  } catch (error) {
    console.error('Failed to fetch org units for PositionDrawer:', error);
    orgTreeData.value = [];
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
  class: 'w-[600px]',
  onBeforeClose,
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    try {
      await formRef.value?.validate();
    } catch (error) {
      console.error('Failed to validate position form:', error);
      return;
    }

    setLoading(true);
    const values = { ...formState };

    try {
      await (data.value?.create
        ? createPosition(values)
        : updatePosition({ id: data.value?.row?.id, values }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      markClean();
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save position:', error);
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
          type: row.type || 'REGULAR',
          orgUnitId: row.orgUnitId ?? undefined,
          headcount: row.headcount ?? 1,
          sortOrder: row.sortOrder ?? 1,
          status: row.status || 'ON',
          description: row.description || '',
          remark: row.remark || '',
        });
      } else {
        Object.assign(formState, defaultState());
      }

      syncBaseline();
      setLoading(false);
      await loadOrgTree();
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer class="w-[600px]" :title="getTitle">
    <Form ref="formRef" :model="formState" :rules="rules" layout="vertical">
      <div class="space-y-4">
        <!-- 卡片 1：基础信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.position.sectionBasicInfo') }}
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <FormItem name="name" :label="$t('page.position.name')">
              <Input
                v-model:value="formState.name"
                allow-clear
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="code" :label="$t('page.position.code')">
              <Input
                v-model:value="formState.code"
                allow-clear
                class="font-mono"
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="type" :label="$t('page.position.type')">
              <Select
                v-model:value="formState.type"
                allow-clear
                show-search
                :filter-option="filterOption"
                :options="positionTypeList"
                :placeholder="$t('ui.placeholder.select')"
              />
            </FormItem>

            <FormItem name="orgUnitId" :label="$t('page.position.orgUnit')">
              <TreeSelect
                v-model:value="formState.orgUnitId"
                allow-clear
                show-search
                tree-default-expand-all
                tree-node-filter-prop="label"
                :placeholder="$t('ui.placeholder.select')"
                :tree-data="orgTreeData"
              />
            </FormItem>

            <FormItem name="headcount" :label="$t('page.position.headcount')">
              <InputNumber
                v-model:value="formState.headcount"
                :min="0"
                :precision="0"
                class="w-full font-mono tabular-nums"
                :placeholder="$t('ui.placeholder.input')"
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
          </div>

          <FormItem name="status" :label="$t('ui.table.status')" class="!mb-0">
            <Segmented
              v-model:value="formState.status"
              :options="statusList"
            />
          </FormItem>
        </div>

        <!-- 卡片 2：描述与备注 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.position.sectionDescriptionRemark') }}
          </div>
          <FormItem name="description" :label="$t('page.position.description')">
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
