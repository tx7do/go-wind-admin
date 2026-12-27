<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { Form, FormItem, Input, message, Modal, Switch, Textarea } from 'ant-design-vue';

import { createAiAgentApp, updateAiAgentApp } from '#/api';

const emit = defineEmits<{ success: [] }>();

const create = ref(true);
const row = ref<any>({});
// 标题按模式区分：创建 Agent 编排 / 更新 Agent 编排（对齐三端抽屉标题口径）
const title = computed(() =>
  create.value
    ? $t('ui.modal.create', { moduleName: $t('page.aiAgent.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.aiAgent.moduleName') }),
);
const form = ref<Record<string, any>>({
  name: '',
  description: '',
  graph: '',
  enabled: true,
});
let baselineSnapshot: string | null = null;

function snapshotForm() {
  return JSON.stringify(form.value);
}

const [Drawer, drawerApi] = useVbenDrawer({
  class: 'w-[640px]',
  async onBeforeClose(): Promise<boolean> {
    if (baselineSnapshot === null || snapshotForm() === baselineSnapshot) {
      return true;
    }
    return new Promise<boolean>((resolve) => {
      Modal.confirm({
        title: $t('ui.drawer.unsavedMessage'),
        okText: $t('ui.drawer.discardButton'),
        cancelText: $t('common.cancel'),
        onOk: () => {
          baselineSnapshot = null;
          resolve(true);
        },
        onCancel: () => resolve(false),
      });
    });
  },
  onOpenChange(isOpen) {
    if (!isOpen) return;
    const data = drawerApi.getData<{ create: boolean; row?: any }>() ?? { create: true, row: {} };
    create.value = data.create;
    row.value = data.row ?? {};
    form.value = {
      name: row.value.name || '',
      description: row.value.description || '',
      graph: row.value.graph || '',
      enabled: !!row.value.enabled,
    };
    baselineSnapshot = snapshotForm();
  },
  onConfirm: async () => {
    if (!form.value.name) {
      message.error($t('page.aiAgent.requiredName'));
      return;
    }
    if (form.value.graph) {
      try {
        JSON.parse(form.value.graph);
      } catch {
        // 用户输入非合法 JSON，已通过 message 提示
        message.error($t('page.aiAgent.graphInvalid'));
        return;
      }
    }
    drawerApi.setState({ loading: true });
    try {
      const data = create.value
        ? await createAiAgentApp({ ...form.value })
        : await updateAiAgentApp(row.value.id, { ...form.value }, 'name,description,graph,enabled');
      if (data) {
        message.success(
          create.value
            ? $t('ui.notification.create_success')
            : $t('ui.notification.update_success'),
        );
        baselineSnapshot = null;
        drawerApi.close();
        emit('success');
      }
    } catch (error: any) {
      console.error('[ai-agent] save failed', error);
      message.error(error?.message || $t('page.aiAgent.saveFailed'));
    } finally {
      drawerApi.setState({ loading: false });
    }
  },
});


</script>

<template>
  <Drawer class="w-[640px]" :title="title">
    <Form layout="vertical">
      <div class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {{ $t('page.aiAgent.sectionBasic') }}
        </div>
        <FormItem :label="$t('page.aiAgent.name')" required>
          <Input v-model:value="form.name" />
        </FormItem>
        <FormItem :label="$t('page.aiAgent.description')">
          <Textarea
            v-model:value="form.description"
            :auto-size="{ minRows: 2, maxRows: 5 }"
            style="resize: none"
          />
        </FormItem>
        <FormItem
          :label="$t('page.aiAgent.graph')"
          :help="$t('page.aiAgent.graphHint')"
        >
          <Textarea
            v-model:value="form.graph"
            :rows="10"
            :placeholder="$t('page.aiAgent.graphPlaceholder')"
            class="font-mono"
          />
        </FormItem>
      </div>

      <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
          {{ $t('page.aiAgent.sectionStatus') }}
        </div>
        <FormItem :label="$t('page.aiAgent.enabled')">
          <Switch v-model:checked="form.enabled" />
        </FormItem>
      </div>
    </Form>
  </Drawer>
</template>
