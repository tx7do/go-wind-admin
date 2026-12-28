<script lang="ts" setup>
import { ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import { useEditUserPassword } from '#/api';

const data = ref<{ userId?: string }>();

const { mutateAsync: editUserPassword } = useEditUserPassword();

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  layout: 'vertical',
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'VbenInputPassword',
      fieldName: 'new_password',
      label: $t('page.user.form.newPassword'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
      },
      rules: 'required',
    },
    {
      component: 'VbenInputPassword',
      fieldName: 'confirm_password',
      label: $t('page.user.form.confirmPassword'),
      formItemClass: 'mb-0',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
      },
      rules: 'required',
    },
  ],
});

const [Modal, modalApi] = useVbenModal({
  class: 'w-[460px]',
  onCancel() {
    modalApi.close();
  },

  async onConfirm() {
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }

    const values = await baseFormApi.getValues();

    if (values.new_password !== values.confirm_password) {
      notification.error({
        message: $t('ui.notification.password_mismatch'),
      });
      return;
    }

    setLoading(true);
    try {
      await editUserPassword({
        userId: data.value?.userId!,
        newPassword: values.new_password,
      });

      notification.success({
        message: $t('ui.notification.update_status_success'),
      });
      modalApi.close();
    } catch (error) {
      console.error('Failed to update user password:', error);
      notification.error({
        message: $t('ui.notification.update_status_failed'),
      });
    } finally {
      setLoading(false);
    }
  },

  async onOpenChange(isOpen: boolean) {
    if (isOpen) {
      data.value = modalApi.getData<{ userId?: string }>();
      await baseFormApi.resetForm();
      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  modalApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Modal :title="$t('page.user.button.editPassword')">
    <BaseForm class="pt-1" />
  </Modal>
</template>
