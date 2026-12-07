<template>
  <ElDrawer
    :model-value="!!def"
    :title="`${$t('pages.workflow.designerTitle')} · ${def?.code ?? ''} v${def?.version ?? '?'}`"
    size="92%"
    destroy-on-close
    @close="emit('close')"
  >
    <div v-if="def" class="designer-body">
      <FlowDesigner ref="designerRef" :document="initialDoc" height="100%" />
    </div>
    <template #footer>
      <div class="designer-footer">
        <span class="draft-hint">{{ $t("pages.workflow.draftEditableHint") }}</span>
        <ElButton type="primary" :loading="saving" @click="save">
          {{ $t("pages.workflow.save") }}
        </ElButton>
      </div>
    </template>
  </ElDrawer>
</template>

<script setup lang="ts">
/**
 * 设计器抽屉（M3 ele 移植，react 同构）：FlowDesigner document 加载 +
 * getDocument(code) → UpdateWorkflowDefinition nodeConfig（仅 DRAFT 可编辑，
 * 服务端强校验）。
 *
 * 空草稿兜底：FlowDesigner 对 xml/document 双缺省不创建实例，getDocument 会
 * 报 "no definitions loaded"——nodeConfig 空/坏 JSON 时给一棵 emptyTree 初始
 * 审批树（react 同款兜底，新建草稿的第一笔保存必须可用）。
 */
import { computed, ref } from "vue";
import { ElButton, ElDrawer, ElMessage } from "element-plus";
import { FlowDesigner } from "@go-wind/flow-designer-vue";
import "@go-wind/flow-designer-vue/style.css";
import type { DesignerDocument } from "@go-wind/flow-designer-core";
import { emptyTree, treeToDocument } from "@go-wind/flow-designer-core";
import { $t } from "@go-wind/admin-element";
import { apiClient } from "@/api/client";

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
  return treeToDocument(emptyTree(props.def?.code ?? "draft", props.def?.code));
});

async function save() {
  if (!props.def) return;
  saving.value = true;
  try {
    const doc = await designerRef.value?.getDocument(props.def.code ?? "");
    await apiClient.workflowService.UpdateWorkflowDefinition({
      id: String(props.def.id ?? ""),
      data: { nodeConfig: JSON.stringify(doc) },
      updateMask: "nodeConfig",
    });
    ElMessage.success($t("pages.workflow.saved"));
    emit("saved");
  } catch (err: any) {
    // 原始错误必须留在控制台：抽屉内只有归一化文案
    console.error("save workflow design failed", err);
    ElMessage.error(err?.message || $t("pages.workflow.saveFailed"));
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
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
</style>
