<script lang="ts" setup>
import type { FormInstance } from 'ant-design-vue';
import type { Rule } from 'ant-design-vue/es/form';

import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { useAccessStore } from '@vben/stores';

import {
  Form,
  FormItem,
  Input,
  InputPassword,
  Modal,
  notification,
  Segmented,
  Select,
  Textarea,
  TreeSelect,
} from 'ant-design-vue';

import {
  fetchListOrgUnits,
  fetchListPositions,
  fetchListRoles,
  genderList,
  PaginationQuery,
  useCreateUser,
  userStatusList,
  useUpdateUser,
} from '#/api';
import { type identityservicev1_Position as Position } from '#/api';
import { parseResourceHiddenFields } from '#/utils';

import { useUserViewStore } from './user-view.state';

interface FormState {
  email: string;
  gender: string;
  mobile: string;
  nickname: string;
  orgUnitIds: (number | string)[];
  password: string;
  positionIds: (number | string)[];
  realname: string;
  remark: string;
  roleIds: (number | string)[];
  status: string;
  username: string;
}

const { mutateAsync: createUser } = useCreateUser();
const { mutateAsync: updateUser } = useUpdateUser();
const userViewStore = useUserViewStore();

// 字段权限：被隐藏的 User 字段不渲染、不提交（后端响应/写入两侧还会再兜底裁剪）。
// 隐藏集仅随登录聚合，setup 时取一次快照即可。
const userHiddenFields = parseResourceHiddenFields(
  useAccessStore().hiddenFields,
  'User',
);

const data = ref<{ create?: boolean; row?: any }>();
const formRef = ref<FormInstance>();

const roleTreeData = ref<any[]>([]);
const orgUnitTreeData = ref<any[]>([]);
const positionOptions = ref<{ label: string; value: number | string }[]>([]);

const defaultState = (): FormState => ({
  username: '',
  password: '',
  nickname: '',
  realname: '',
  email: '',
  mobile: '',
  roleIds: [],
  orgUnitIds: [],
  positionIds: [],
  gender: 'SECRET',
  status: 'NORMAL',
  remark: '',
});

const formState = reactive<FormState>(defaultState());

const rules = computed<Record<string, Rule[]>>(() => {
  const result: Record<string, Rule[]> = {
    username: [{ required: true, message: $t('ui.formRules.required') }],
    nickname: [{ required: true, message: $t('ui.formRules.required') }],
    status: [{ required: true, message: $t('ui.formRules.selectRequired') }],
  };
  if (!userHiddenFields.has('email')) {
    result.email = [{ required: true, message: $t('ui.formRules.required') }];
  }
  return result;
});

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.user.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.user.moduleName') }),
);

const filterOption = (input: string, option: any) =>
  String(option?.label ?? '')
    .toLowerCase()
    .includes(input.toLowerCase());

function buildTreeSelect(items: any[]): any[] {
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
      node.children = buildTreeSelect(item.children);
    }
    result.push(node);
  }
  return result;
}

async function loadOptions() {
  const tenantId = userViewStore.currentTenantId ?? '';

  try {
    const result = await fetchListRoles(
      new PaginationQuery({
        formValues: {
          status: 'ON',
          tenant_id: tenantId,
          type__not: 'TEMPLATE',
        },
      }),
    );
    roleTreeData.value = buildTreeSelect(result.items ?? []);
  } catch (error) {
    console.error('Failed to fetch roles for UserDrawer:', error);
    roleTreeData.value = [];
  }

  try {
    const result = await fetchListOrgUnits(
      new PaginationQuery({
        formValues: {
          status: 'ON',
          tenant_id: tenantId,
        },
      }),
    );
    orgUnitTreeData.value = buildTreeSelect(result.items ?? []);
  } catch (error) {
    console.error('Failed to fetch org units for UserDrawer:', error);
    orgUnitTreeData.value = [];
  }

  try {
    const result = await fetchListPositions(
      new PaginationQuery({
        formValues: { status: 'ON' },
      }),
    );
    positionOptions.value = (result.items ?? []).map((item: Position) => ({
      label: item.name || String(item.id),
      value: item.id ?? '',
    }));
  } catch (error) {
    console.error('Failed to fetch positions for UserDrawer:', error);
    positionOptions.value = [];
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
      console.error('Failed to validate user form:', error);
      return;
    }

    setLoading(true);

    const values: Record<string, any> = { ...formState };

    try {
      // proto CreateUserRequest.password 是顶层字段，放在 data 里会被后端当成未设置。
      const { password, ...userData } = values;
      if (!data.value?.create && !password) {
        delete values.password;
      }
      // 被字段权限隐藏的字段整项剔除，避免把空值当成显式清空提交
      for (const entry of userHiddenFields) {
        delete userData[entry];
        delete values[entry];
      }
      await (data.value?.create
        ? createUser({ data: userData, password: password || undefined })
        : updateUser({ id: data.value?.row?.id, values }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      markClean();
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save user:', error);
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
          username: row.username || '',
          password: '',
          nickname: row.nickname || '',
          realname: row.realname || '',
          email: row.email || '',
          mobile: row.mobile || '',
          roleIds: Array.isArray(row.roleIds) ? [...row.roleIds] : [],
          orgUnitIds: Array.isArray(row.orgUnitIds) ? [...row.orgUnitIds] : [],
          positionIds: Array.isArray(row.positionIds) ? [...row.positionIds] : [],
          gender: row.gender || 'SECRET',
          status: row.status || 'NORMAL',
          remark: row.remark || '',
        });
      } else {
        Object.assign(formState, defaultState());
      }

      syncBaseline();
      setLoading(false);
      await loadOptions();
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
        <!-- 卡片 1：账号信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.user.sectionAccountInfo') }}
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <FormItem name="username" :label="$t('page.user.table.username')">
              <Input
                v-model:value="formState.username"
                allow-clear
                class="font-mono"
                :disabled="!data?.create"
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="password" :label="$t('page.user.table.password')">
              <InputPassword
                v-model:value="formState.password"
                allow-clear
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="nickname" :label="$t('page.user.table.nickname')">
              <Input
                v-model:value="formState.nickname"
                allow-clear
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem name="realname" :label="$t('page.user.table.realname')">
              <Input
                v-model:value="formState.realname"
                allow-clear
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem
              v-if="!userHiddenFields.has('email')"
              name="email"
              :label="$t('page.user.table.email')"
              class="!mb-0"
            >
              <Input
                v-model:value="formState.email"
                allow-clear
                class="font-mono"
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>

            <FormItem
              v-if="!userHiddenFields.has('mobile')"
              name="mobile"
              :label="$t('page.user.table.mobile')"
              class="!mb-0"
            >
              <Input
                v-model:value="formState.mobile"
                allow-clear
                class="font-mono tabular-nums"
                :placeholder="$t('ui.placeholder.input')"
              />
            </FormItem>
          </div>
        </div>

        <!-- 卡片 2：归属与权限 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.user.sectionAffiliationPerm') }}
          </div>
          <FormItem name="roleIds" :label="$t('page.user.form.role')">
            <TreeSelect
              v-model:value="formState.roleIds"
              allow-clear
              multiple
              show-search
              :tree-default-expand-all="false"
              tree-node-filter-prop="label"
              :placeholder="$t('ui.placeholder.select')"
              :tree-data="roleTreeData"
            />
          </FormItem>

          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <FormItem
              name="orgUnitIds"
              :label="$t('page.user.form.orgUnit')"
              class="!mb-0"
            >
              <TreeSelect
                v-model:value="formState.orgUnitIds"
                allow-clear
                multiple
                show-search
                tree-default-expand-all
                tree-node-filter-prop="label"
                :placeholder="$t('ui.placeholder.select')"
                :tree-data="orgUnitTreeData"
              />
            </FormItem>

            <FormItem
              name="positionIds"
              :label="$t('page.user.form.position')"
              class="!mb-0"
            >
              <Select
                v-model:value="formState.positionIds"
                allow-clear
                mode="multiple"
                show-search
                :filter-option="filterOption"
                :options="positionOptions"
                :placeholder="$t('ui.placeholder.select')"
              />
            </FormItem>
          </div>
        </div>

        <!-- 卡片 3：其他信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold uppercase tracking-wider text-slate-500 dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t('page.user.sectionOtherInfo') }}
          </div>
          <div class="mb-4 space-y-4">
            <FormItem
              name="gender"
              :label="$t('page.user.table.gender')"
              class="!mb-0"
            >
              <Segmented v-model:value="formState.gender" :options="genderList" />
            </FormItem>

            <FormItem
              name="status"
              :label="$t('ui.table.status')"
              class="!mb-0"
            >
              <Segmented
                v-model:value="formState.status"
                block
                :options="userStatusList"
              />
            </FormItem>
          </div>

          <FormItem
            name="remark"
            :label="$t('ui.table.remark')"
            class="!mb-0"
          >
            <Textarea
              v-model:value="formState.remark"
              allow-clear
              :rows="3"
              :placeholder="$t('ui.placeholder.input')"
            />
          </FormItem>
        </div>
      </div>
    </Form>
  </Drawer>
</template>
