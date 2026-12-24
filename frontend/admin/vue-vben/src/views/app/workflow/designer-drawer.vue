<template>
  <a-drawer
    :open="!!def"
    :title="`${$t('page.workflow.designerTitle')} · ${def?.code ?? ''} v${def?.version ?? '?'}`"
    width="92%"
    destroy-on-close
    @close="requestClose"
  >
    <div v-if="def" class="designer-body">
      <div class="designer-mode-bar">
        <a-segmented
          :value="mode"
          :options="modeOptions"
          @change="(v: any) => switchMode(v as DesignerMode)"
        />
        <span v-if="treeLocked" class="tree-locked-hint">{{ treeLocked }}</span>
      </div>
      <!-- gwf-designer 根节点无内置高度：height="100%" 对 auto 父级塌陷，
           scoped 样式把画布容器首个子元素（组件根）撑到全高 -->
      <div
        data-gwf-canvas
        class="designer-fill"
        style="flex: 1; min-height: 480px"
        @pointerdown.capture="dirty = true"
        @keydown.capture="dirty = true"
      >
        <FlowDesigner v-if="mode === 'canvas'" ref="designerRef" :document="doc" height="100%" />
        <ApprovalTree
          v-else
          :document="doc"
          @change="onTreeChange"
          @unsupported="onTreeUnsupported"
        />
      </div>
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
 * 设计器抽屉（M3 vben 移植，react/ele 同构）：「画布 / 审批树」双视图——
 * ApprovalTree 与 FlowDesigner 共享同一 DesignerDocument，切换即换渲染器，
 * 保存链路完全复用（getDocument → UpdateWorkflowDefinition nodeConfig，
 * 仅 DRAFT 可编辑，服务端强校验）。
 *
 * 视图切换语义（react/ele 同款）：
 * - 画布→树：先 getDocument 取画布当前文档再卸载画布；
 * - 树→画布：树编辑经 change 事件持续回写 doc，画布以该文档重挂；
 * - 树表达不了的复杂拓扑：unsupported 事件提示原因并自动退回画布 + 禁树
 *   选项（回到画布时重置）。
 *
 * 空草稿兜底：FlowDesigner 对 xml/document 双缺省不创建实例，getDocument 会
 * 报 "no definitions loaded"——nodeConfig 空/坏 JSON 时给一棵 emptyTree 初始
 * 审批树（新建草稿的第一笔保存必须可用）。
 */
import { computed, ref, watch } from 'vue';

import {
  Drawer as ADrawer,
  Button as AButton,
  Modal,
  Segmented as ASegmented,
  message,
} from 'ant-design-vue';

import { ApprovalTree, FlowDesigner } from '@go-wind/flow-designer-vue';
import '@go-wind/flow-designer-vue/style.css';
import type { DesignerDocument } from '@go-wind/flow-designer-core';
import { emptyTree, treeToDocument } from '@go-wind/flow-designer-core';

import { apiClient } from '#/api/client';
import { $t } from '#/locales';
import { getImpersonatedTenant } from '#/utils/tenant-impersonate';

export interface DesignerDef {
  id?: number;
  code?: string;
  version?: number;
  nodeConfig?: string;
}

type DesignerMode = 'canvas' | 'tree';

const props = defineProps<{ def?: DesignerDef }>();
const emit = defineEmits<{ close: []; saved: [] }>();

const designerRef = ref<InstanceType<typeof FlowDesigner>>();
const saving = ref(false);
const dirty = ref(false);

function initialDoc(): DesignerDocument {
  const cfg = props.def?.nodeConfig;
  if (cfg) {
    try {
      return JSON.parse(cfg) as DesignerDocument;
    } catch {
      // 坏 JSON 落到空白树兜底（原始内容仍在服务端，保存覆盖前不会丢）
    }
  }
  return treeToDocument(emptyTree(props.def?.code ?? 'draft', props.def?.code));
}

const doc = ref<DesignerDocument>(initialDoc());
const mode = ref<DesignerMode>('canvas');
const treeLocked = ref<string | null>(null);

watch(
  () => props.def,
  () => {
    dirty.value = false;
    doc.value = initialDoc();
    mode.value = 'canvas';
    treeLocked.value = null;
  },
);

function onTreeChange(next: DesignerDocument) {
  doc.value = next;
  dirty.value = true;
}

function requestClose() {
  if (!dirty.value) {
    emit('close');
    return;
  }
  Modal.confirm({
    title: $t('ui.drawer.unsavedMessage'),
    okText: $t('ui.drawer.discardButton'),
    cancelText: $t('common.cancel'),
    onOk: () => {
      dirty.value = false;
      emit('close');
    },
  });
}
// 代租户态读取一次即可（切租户走整页重载）
getImpersonatedTenant();

const modeOptions = computed(() => [
  { label: $t('page.workflow.modeCanvas'), value: 'canvas' },
  { label: $t('page.workflow.modeTree'), value: 'tree', disabled: !!treeLocked.value },
]);

async function switchMode(next: DesignerMode) {
  if (next === mode.value) return;
  if (next === 'tree') {
    // 画布→树：先取画布当前文档再卸载画布（卸载后 getDocument 不可用）
    try {
      const d = await designerRef.value?.getDocument(props.def?.code ?? '');
      if (d) doc.value = d;
    } catch (err: any) {
      console.error('export canvas document failed', err);
      message.error(err?.message || $t('page.workflow.saveFailed'));
      return;
    }
  } else {
    // 树→画布：回到画布时重置树锁定（画布侧改动后文档可能重新可树化）
    treeLocked.value = null;
  }
  mode.value = next;
}

function onTreeUnsupported(reason: string) {
  message.warning(reason);
  treeLocked.value = reason;
  mode.value = 'canvas';
}

async function save() {
  if (!props.def) return;
  saving.value = true;
  try {
    // 画布模式走 getDocument(code)（画布内部文档最准）；树模式取树文档
    const docOut =
      mode.value === 'canvas'
        ? await designerRef.value?.getDocument(props.def.code ?? '')
        : doc.value;
    await apiClient.workflowService.UpdateWorkflowDefinition({
      id: String(props.def.id ?? ''),
      data: { nodeConfig: JSON.stringify(docOut) },
      updateMask: 'nodeConfig',
    });
    message.success($t('page.workflow.saved'));
    dirty.value = false;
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
.designer-fill > * {
  height: 100%;
}

.designer-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  height: 100%;
}

.designer-mode-bar {
  display: flex;
  align-items: center;
  gap: 8px;
}

.tree-locked-hint {
  color: hsl(var(--muted-foreground));
  font-size: 12px;
}

.designer-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
}

.draft-hint {
  color: hsl(var(--muted-foreground));
  font-size: 12px;
}
</style>
