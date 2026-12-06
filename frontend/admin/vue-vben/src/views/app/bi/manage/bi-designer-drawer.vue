<script lang="ts" setup>
/**
 * BI 设计器抽屉（vben 端）：上部基础信息（vben Form）+ 下部 @go-wind/bi-vue 画布。
 * edit 态载入行 payload；保存整份覆盖 schema，edit 走 version 乐观锁（409 提示刷新）。
 * 与 ele 端 designer-dialog.vue 同协议：open({ row? }) → success。
 */
import type { VbenFormProps } from '@vben/common-ui';

import { computed, ref, watch } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { Modal, notification } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  useCreateBiDashboard,
  useUpdateBiDashboard,
} from '#/api/composables/bi_dashboard';

import { BiDesigner, provideBiEnv } from '@go-wind/bi-vue';
import '@go-wind/bi-vue/style.css';
import type { BiDashboardSchema } from '@go-wind/bi-core';
import { biResolvers } from '../bi-resolvers';
import { captureBiThumbnail, uploadBiThumbnail } from '../bi-thumbnail';

// env 注入：抽屉画布预览 api 型数据集（provideBiEnv 只在 setup 期生效）
provideBiEnv({ resolvers: biResolvers });

const emit = defineEmits<{ success: [] }>();

const { mutateAsync: createDashboard } = useCreateBiDashboard();
const { mutateAsync: updateDashboard } = useUpdateBiDashboard();

const data = ref();

// 设计器宿主容器：保存前从画布组合缩略图用（.bi-designer__canvas 在包内）
const designerHostRef = ref<HTMLElement | null>(null);

const mode = ref<'create' | 'edit'>('create');
const schemaRef = ref<BiDashboardSchema | null>(null);
const canvasDirty = ref(false);
const initialSchema = ref<Partial<BiDashboardSchema> | undefined>(undefined);

const formOptions: VbenFormProps = {
  showDefaultActions: false,
  commonConfig: {
    componentProps: { class: 'w-auto' },
  },
  wrapperClass: 'grid grid-cols-4 gap-x-4',
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.bi.name'),
      rules: 'required',
      componentProps: { placeholder: $t('ui.placeholder.input'), allowClear: true },
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.bi.code'),
      rules: 'required',
      componentProps: { placeholder: 'biz.sales.board', allowClear: true },
    },
    {
      component: 'Input',
      fieldName: 'remark',
      label: $t('page.bi.remark'),
      formItemClass: 'col-span-2',
      componentProps: { allowClear: true },
    },
    {
      component: 'Switch',
      fieldName: 'isEnabled',
      label: $t('page.bi.isEnabled'),
      defaultValue: true,
      componentProps: { class: 'w-auto' },
    },
    {
      component: 'Switch',
      fieldName: 'isPublic',
      label: $t('page.bi.isPublic'),
      defaultValue: false,
      componentProps: { class: 'w-auto' },
    },
  ],
};

const [BaseForm, baseFormApi] = useVbenForm(formOptions);

const title = computed(() =>
  mode.value === 'edit' ? $t('page.bi.editTitle') : $t('page.bi.createTitle'),
);

/** 画布 key：换行编辑时强制重挂载（initialSchema 是挂载快照，不回灌） */
const canvasKey = computed(() => `${mode.value}-${data.value?.row?.id ?? 'new'}`);

watch(
  () => data.value,
  (val) => {
    initialSchema.value = undefined;
    schemaRef.value = null;
    const row = val?.row;
    if (row?.payload) {
      try {
        initialSchema.value = JSON.parse(row.payload);
      } catch (error) {
        // 脏 payload 不阻塞打开：记原始错误，按空白画布编辑
        console.error('[bi-designer] payload 解析失败，按空白画布打开', error);
      }
    }
  },
);

function handleSchemaChange(schema: BiDashboardSchema) {
  schemaRef.value = schema;
  canvasDirty.value = true;
}

const [Drawer, drawerApi] = useVbenDrawer({
  confirmText: $t('common.save') || $t('common.button.save'),
  cancelText: $t('common.cancel') || $t('common.button.cancel'),
  onBeforeClose() {
    // 关闭守卫（docs/form_drawer_close_guard.md）：无脏数据直通；脏数据弹确认，
    // 放弃才关。此前脏时恒 return false 且无出口——编辑过一次抽屉就永远关不上。
    if (!canvasDirty.value) return true;
    return new Promise<boolean>((resolve) => {
      Modal.confirm({
        title: $t('ui.drawer.unsavedMessage'),
        okText: $t('ui.drawer.discardButton'),
        cancelText: $t('ui.button.cancel'),
        onOk: () => {
          canvasDirty.value = false;
          resolve(true);
        },
        onCancel: () => resolve(false),
      });
    });
  },
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }
    const schema = schemaRef.value;
    if (!schema) {
      notification.warning({ message: $t('page.bi.designerNotReady') });
      return;
    }
    const payload = JSON.stringify(schema);
    const chartCount = schema.charts?.length ?? 0;
    const themeKey = schema.theme?.key ?? '';

    // 保存前顺手刷新缩略图（画布 → PNG → 上传 → 稳定路径）。缩略图是辅助
    // 数据：上传失败不阻断保存，console.error 留痕。
    let thumbnail: string | undefined;
    try {
      const dataUrl = captureBiThumbnail(designerHostRef.value);
      thumbnail = dataUrl ? (await uploadBiThumbnail(dataUrl)) ?? undefined : undefined;
    } catch (thumbError) {
      console.error('[bi-designer-drawer] 上传缩略图失败（不阻断保存）', thumbError);
    }

    drawerApi.setState({ loading: true });

    const values = await baseFormApi.getValues();

    try {
      if (mode.value === 'edit' && data.value?.row?.id) {
        await updateDashboard({
          id: data.value.row.id,
          values: {
            ...values,
            // 乐观锁：回传打开时读到的版本，冲突时后端 409
            version: data.value.row.version ?? 1,
            payload,
            chartCount,
            themeKey,
            ...(thumbnail ? { thumbnail } : {}),
          },
        });
        notification.success({ message: $t('ui.notification.update_success') });
      } else {
        await createDashboard({
          data: {
            ...values,
            kind: 'DASHBOARD',
            payload,
            chartCount,
            themeKey,
            isBuiltIn: false,
            sortOrder: 100,
            ...(thumbnail ? { thumbnail } : {}),
          } as any,
        });
        notification.success({ message: $t('ui.notification.create_success') });
      }
      canvasDirty.value = false;
      emit('success');
    } catch (error) {
      console.error('save bi dashboard failed:', error);
      const msg = String((error as Error)?.message || '');
      notification.error({
        message: msg.includes('modified by another session')
          ? $t('page.bi.saveConflict')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      drawerApi.close();
      drawerApi.setState({ loading: false });
    }
  },

  async onOpenChange(isOpen) {
    if (isOpen) {
      data.value = drawerApi.getData<Record<string, any>>();
      mode.value = data.value?.create ? 'create' : 'edit';
      canvasDirty.value = false;

      const row = data.value?.row;
      await baseFormApi.setValues({
        name: row?.name ?? '',
        code: row?.code ?? '',
        remark: row?.remark ?? '',
        isEnabled: row?.isEnabled ?? true,
        isPublic: row?.isPublic ?? false,
      });
      drawerApi.setState({ loading: false });
    }
  },
});

/** 打开设计器（create / edit 两态）；页面持 ref 直接调用 */
function open(options: { create?: boolean; row?: any }) {
  mode.value = options?.create ? 'create' : 'edit';
  drawerApi.setData({
    create: !!options?.create,
    row: options?.row,
  });
  drawerApi.open();
}

defineExpose({ open });
</script>

<template>
  <Drawer :title="title" class="w-full flex flex-col">
    <div class="flex h-full flex-col gap-2">
      <BaseForm />
      <!-- 画布容器：任何指针/键盘交互视为脏 -->
      <!-- flex:1 吃满抽屉剩余高度（表单收缩、画布撑满），不再用 calc 魔法数 -->
      <div
        ref="designerHostRef"
        class="min-h-0 flex-1"
        @pointerdown.capture="canvasDirty = true"
        @keydown.capture="canvasDirty = true"
      >
        <!-- 不能写 display:block：会压过组件 scoped 的 display:flex，
             内部 __body flex:1 失效 → 画布塌成内容高、无法滚动、抽屉里不撑满 -->
        <BiDesigner
          :key="canvasKey"
          :demo="mode === 'create'"
          :initial-schema="initialSchema"
          style="height: 100%"
          @change="handleSchemaChange"
          />

      </div>
    </div>
  </Drawer>
</template>
