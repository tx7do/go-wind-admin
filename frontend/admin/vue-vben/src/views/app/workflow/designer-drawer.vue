<template>
  <a-drawer
    :open="!!def"
    :title="`${$t('page.workflow.designerTitle')} · ${def?.code ?? ''} v${def?.version ?? '?'}`"
    width="92%"
    destroy-on-close
    @close="emit('close')"
  >
    <div v-if="def" class="designer-body">
      <FlowDesigner ref="designerRef" :document="initialDoc" height="100%" />
    </div>
    <template #footer>
      <div class="designer-footer">
        <span class="draft-hint">{{ $t('page.workflow.draftEditableHint') }}</span>
        <a-button type="primary" :loading="saving" @click="save">
          {{ $t('page.workflow.save') }}
        </a-button>
      </div>
    </template>
  </a-drawer>
</template>

<script setup lang="ts">
/**
 * 设计器抽屉（M3 vben 移植，react/ele 同构）：FlowDesigner document 加载 +
 * getDocument(code) → UpdateWorkflowDefinition nodeConfig（仅 DRAFT 可编辑，
 * 服务端强校验）。
 *
 * 空草稿兜底：FlowDesigner 对 xml/document 双缺省不创建实例，getDocument 会
 * 报 "no definitions loaded"——nodeConfig 空/坏 JSON 时给一棵 emptyTree 初始
 * 审批树（react/ele 同款兜底，新建草稿的第一笔保存必须可用）。
 */
import { computed, ref } from 'vue';

import { Drawer as ADrawer, Button as AButton, message } from 'ant-design-vue';

import { FlowDesigner } from '@go-wind/flow-designer-vue';
import "@go-wind/flow-designer-vue/style.css";
import type { DesignerDocument } from '@go-wind/flow-designer-core';
import { emptyTree, treeToDocument } from '@go-wind/flow-designer-core';

import { apiClient } from '#/api/client';
import { $t } from '#/locales';

export interface DesignerDef {
  id?: number;
  code?: string;
  version?: number;
  nodeConfig?: string;
}

const props = defineProps<{ def?: DesignerDef }>();
const emit = defineEmits<{ close: []; saved: [] }>();

const designerRef = ref<InstanceType<typeof FlowDesigner>>();
const saving = ref(false);

const initialDoc = computed<DesignerDocument | undefined>(() => {
  const cfg = props.def?.nodeConfig;
  if (cfg) {
    try {
      return JSON.parse(cfg) as DesignerDocument;
    } catch {
      // 坏 JSON 落到空白树兜底（原始内容仍在服务端，保存覆盖前不会丢）
    }
  }
  return treeToDocument(emptyTree(props.def?.code ?? 'draft', props.def?.code));
});

async function save() {
  if (!props.def) return;
  saving.value = true;
  try {
    const doc = await designerRef.value?.getDocument(props.def.code ?? '');
    await apiClient.workflowService.UpdateWorkflowDefinition({
      id: String(props.def.id ?? ''),
      data: { nodeConfig: JSON.stringify(doc) },
      updateMask: 'nodeConfig',
    });
    message.success($t('page.workflow.saved'));
    emit('saved');
  } catch (err: any) {
    console.error('save workflow design failed', err);
    message.error(err?.message || $t('page.workflow.saveFailed'));
  } finally {
    saving.value = false;
  }
}
</script>

<style scoped>
.designer-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  height: 100%;
}

.designer-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
}

.draft-hint {
  color: var(--foreground);
  opacity: 0.6;
  font-size: 12px;
}
</style>
