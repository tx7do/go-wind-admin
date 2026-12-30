<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message, Modal } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import { PaginationQuery, createAiKnowledgeBase, fetchListAiProviders, updateAiKnowledgeBase } from '#/api';

const emit = defineEmits<{ success: [] }>();

const data = ref<{ create?: boolean; row?: any }>({});
const providerOptions = ref<{ label: string; value: number }[]>([]);

const [BasicForm, basicFormApi] = useVbenForm({
  layout: 'vertical',
  showDefaultActions: false,
  commonConfig: { componentProps: { class: 'w-full' } },
  schema: [
    {
      fieldName: 'name',
      label: $t('page.aiKnowledge.name'),
      component: 'Input',
      rules: 'required',
      componentProps: { placeholder: $t('ui.placeholder.input') },
    },
    {
      fieldName: 'description',
      label: $t('page.aiKnowledge.description'),
      component: 'Textarea',
      componentProps: {
        autoSize: { minRows: 2, maxRows: 5 },
        style: { resize: 'none' },
      },
    },
  ],
});

const [ModelForm, modelFormApi] = useVbenForm({
  layout: 'vertical',
  showDefaultActions: false,
  commonConfig: { componentProps: { class: 'w-full' } },
  schema: [
    {
      fieldName: 'providerId',
      label: $t('page.aiKnowledge.provider'),
      component: 'Select',
      rules: 'selectRequired',
      componentProps: {
        options: providerOptions,
        placeholder: $t('page.aiKnowledge.provider'),
        showSearch: true,
      },
    },
    {
      fieldName: 'embeddingModel',
      label: $t('page.aiKnowledge.embeddingModel'),
      component: 'Input',
      rules: 'required',
      componentProps: {
        class: 'w-full font-mono',
        placeholder: 'text-embedding-3-small / bge-m3',
      },
    },
  ],
});

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.aiKnowledge.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.aiKnowledge.moduleName') }),
);

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
let baseline: string | null = null;

async function syncBaseline() {
  baseline = JSON.stringify([await basicFormApi.getValues(), await modelFormApi.getValues()]);
}

function markClean() {
  baseline = null;
}

async function onBeforeClose(): Promise<boolean> {
  if (baseline === null) return true;
  const current = JSON.stringify([await basicFormApi.getValues(), await modelFormApi.getValues()]);
  if (current === baseline) return true;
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
  onBeforeClose,
  class: 'w-[640px]',
  onConfirm: async () => {
    const [basicRes, modelRes] = await Promise.all([
      basicFormApi.validate(),
      modelFormApi.validate(),
    ]);
    if (!basicRes.valid || !modelRes.valid) return;
    const values = {
      ...(await basicFormApi.getValues()),
      ...(await modelFormApi.getValues()),
    } as Record<string, any>;
    try {
      drawerApi.setState({ loading: true });
      if (data.value?.create) {
        await createAiKnowledgeBase(values);
        message.success($t('ui.notification.create_success'));
      } else {
        await updateAiKnowledgeBase(data.value?.row?.id, values);
        message.success($t('ui.notification.update_success'));
        markClean();
      }
      emit('success');
      drawerApi.close();
    } catch (error) {
      console.error('save ai knowledge base failed:', error);
      message.error(error instanceof Error ? error.message : $t('page.aiKnowledge.saveFailed'));
    } finally {
      drawerApi.setState({ loading: false });
    }
  },
  onCancel: () => drawerApi.close(),
  async onOpenChange(isOpen) {
    if (isOpen) {
      data.value = drawerApi.getData<{ create?: boolean; row?: any }>() ?? {};
      const row = data.value?.row ?? {};
      await Promise.all([
        basicFormApi.setValues({ name: row.name, description: row.description }),
        modelFormApi.setValues({ providerId: row.providerId, embeddingModel: row.embeddingModel }),
      ]);
      await syncBaseline();
      // provider 下拉（启用项）；失败不阻断抽屉打开
      fetchListAiProviders(new PaginationQuery({ paging: { page: 1, pageSize: 100 } }))
        .then((res) => {
          providerOptions.value = ((res.items || []) as any[]).map((p) => ({
            label: `${p.name || ''} / ${p.modelName || ''}`,
            value: p.id,
          }));
        })
        .catch((error) => console.error('fetch providers for knowledge drawer failed:', error));
    }
  },
});
</script>

<template>
  <Drawer class="w-[640px]" :title="getTitle">
    <div class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
      <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
        {{ $t('page.aiKnowledge.sectionBasic') }}
      </div>
      <BasicForm />
    </div>

    <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
      <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
        {{ $t('page.aiKnowledge.sectionModel') }}
      </div>
      <ModelForm />
    </div>
  </Drawer>
</template>
