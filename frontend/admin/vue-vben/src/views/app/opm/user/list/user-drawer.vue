<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm, z } from '#/adapter/form';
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
import {
  type identityservicev1_OrgUnit as OrgUnit,
  type identityservicev1_Position as Position,
} from '#/api';
import { useAccessStore } from '@vben/stores';
import { parseResourceHiddenFields } from '#/utils';

import { useUserViewStore } from './user-view.state';

const { mutateAsync: createUser } = useCreateUser();
const { mutateAsync: updateUser } = useUpdateUser();
const userViewStore = useUserViewStore();

// 字段权限：被隐藏的 User 字段不渲染、不提交（后端响应/写入两侧还会再兜底裁剪）。
// 隐藏集仅随登录聚合，setup 时取一次快照即可。
const userHiddenFields = parseResourceHiddenFields(
  useAccessStore().hiddenFields,
  'User',
);

const data = ref();

const orgUnitList = ref<OrgUnit[]>([]);
const positionList = ref<Position[]>([]);

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.user.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.user.moduleName') }),
);
// const isCreate = computed(() => data.value?.create);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  // 所有表单项共用，可单独在表单内覆盖
  commonConfig: {
    // 所有表单项
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'Input',
      fieldName: 'username',
      label: $t('page.user.table.username'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: z.string().min(1, { message: $t('ui.formRules.required') }),
      dependencies: {
        disabled: () => !data.value?.create,
        triggerFields: ['username'],
      },
    },
    {
      component: 'VbenInputPassword',
      fieldName: 'password',
      label: $t('page.user.table.password'),
      componentProps: {
        passwordStrength: true,
        placeholder: $t('ui.placeholder.input'),
      },
      // rules: 'required',
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'roleIds',
      label: $t('page.user.form.role'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        showSearch: true,
        multiple: true,
        treeDefaultExpandAll: false,
        allowClear: true,
        loadingSlot: 'suffixIcon',
        childrenField: 'children',
        labelField: 'name',
        valueField: 'id',
        treeNodeFilterProp: 'label',
        api: async () => {
          const result = await fetchListRoles(
            new PaginationQuery({
              formValues: {
                status: 'ON',
                tenant_id: userViewStore.currentTenantId ?? '',
                type__not: 'TEMPLATE',
              },
            }),
          );

          return result.items;
        },
      },
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'orgUnitIds',
      label: $t('page.user.form.orgUnit'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        numberToString: true,
        showSearch: true,
        multiple: true,
        treeDefaultExpandAll: true,
        allowClear: true,
        childrenField: 'children',
        labelField: 'name',
        valueField: 'id',
        treeNodeFilterProp: 'label',
        api: async () => {
          const result = await fetchListOrgUnits(
            new PaginationQuery({
              formValues: {
                status: 'ON',
                tenant_id: userViewStore.currentTenantId ?? '',
              },
            }),
          );
          orgUnitList.value = result.items ?? [];
          return result.items;
        },
        onChange: async (orgUnitId: any) => {

          if (!orgUnitId) {
            await baseFormApi.setValues(
              {
                orgUnitId: undefined,
                positionId: undefined,
              },
              false,
            );
          }
        },
      },
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'positionIds',
      label: $t('page.user.form.position'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        showSearch: true,
        allowClear: true,
        multiple: true,
        api: async () => {
          const result = await fetchListPositions(
            new PaginationQuery({
              formValues: { status: 'ON' },
            }),
          );
          positionList.value = result.items ?? [];
          return result.items;
        },
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        afterFetch: (data: { name: string; path: string }[]) => {
          return data.map((item: Position) => ({
            label: item.name,
            value: item.id,
          }));
        },
      },
    },

    {
      component: 'Select',
      fieldName: 'gender',
      label: $t('page.user.table.gender'),
      defaultValue: 'SECRET',
      componentProps: {
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
        options: genderList,
        placeholder: $t('ui.placeholder.select'),
      },
    },

    {
      component: 'Input',
      fieldName: 'nickname',
      label: $t('page.user.table.nickname'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Input',
      fieldName: 'realname',
      label: $t('page.user.table.realname'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'email',
      label: $t('page.user.table.email'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
      dependencies: {
        show: () => !userHiddenFields.has('email'),
        // vben 的依赖 watch 对空 triggerFields 直接跳过（不执行 show），
        // 必须给一个恒存在的触发字段；隐藏集本身按会话不变。
        triggerFields: ['username'],
      },
    },
    {
      component: 'Input',
      fieldName: 'mobile',
      label: $t('page.user.table.mobile'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      dependencies: {
        show: () => !userHiddenFields.has('mobile'),
        triggerFields: ['username'],
      },
    },

    {
      component: 'RadioGroup',
      fieldName: 'status',
      label: $t('ui.table.status'),
      defaultValue: 'NORMAL',
      rules: 'selectRequired',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        class: 'flex flex-wrap', // 如果选项过多，可以添加class来自动折叠
        options: userStatusList,
      },
    },

    {
      component: 'Textarea',
      fieldName: 'remark',
      label: $t('ui.table.remark'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ],
});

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
      // proto CreateUserRequest.password 是顶层字段，放在 data 里会被后端当成未设置。
      // 注意 rest 变量不能叫 data，会遮蔽外层抽屉的 data ref
      const { password, ...userData } = values;
      // 被字段权限隐藏的字段整项剔除，避免把空值当成显式清空提交
      for (const entry of userHiddenFields) {
        delete (userData as any)[entry];
        delete (values as any)[entry];
      }
      await (data.value?.create
        ? createUser({ data: userData, password })
        : updateUser({ id: data.value.row.id, values }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      closeGuard.markClean();
    } catch (error) {
      console.error('Failed to save user:', error);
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

      // 为表单赋值
      if (data.value.row !== undefined) {
        if (data.value?.row?.orgUnitId !== undefined) {
          data.value.row.orgUnitId = data.value?.row?.orgUnitId.toString();
        }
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
</script>

<template>
  <Drawer :title="getTitle">
    <BaseForm />
  </Drawer>
</template>
