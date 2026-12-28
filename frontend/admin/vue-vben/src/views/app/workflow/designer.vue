<template>
  <div
    ref="rootRef"
    class="wf-studio"
    :class="{ 'wf-studio--panel-collapsed': panelCollapsed }"
  >
    <!-- 单行 52px Studio 顶栏 -->
    <div class="wf-studio__topbar">
      <div class="wf-studio__topbar-left">
        <VbenTooltip side="bottom">
          <template #trigger>
            <VbenIconButton @click="router.push('/workflow/approval-center')">
              <svg class="text-foreground size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="m12 19-7-7 7-7" />
                <path d="M19 12H5" />
              </svg>
            </VbenIconButton>
          </template>
          {{ $t('page.workflow.backToList') }}
        </VbenTooltip>
        <span class="wf-studio__topbar-divider" />
        <span class="wf-studio__title">
          {{ def ? `${def.code ?? ''}` : $t('page.workflow.designerTitle') }}
        </span>
        <template v-if="def">
          <a-tag class="!m-0 !rounded-md !font-mono !text-xs">
            v{{ def.version ?? '?' }}
          </a-tag>
          <a-tag
            :color="
              def.definitionStatus === 'ENABLED'
                ? 'green'
                : def.definitionStatus === 'DISABLED'
                  ? 'red'
                  : 'default'
            "
            :bordered="false"
            class="!m-0 !rounded-md !text-xs"
          >
            {{
              def.definitionStatus === 'ENABLED'
                ? $t('page.workflow.defEnabled')
                : def.definitionStatus === 'DISABLED'
                  ? $t('page.workflow.defDisabled')
                  : $t('page.workflow.defDraft')
            }}
          </a-tag>
          <VbenTooltip side="bottom">
            <template #trigger>
              <svg class="text-muted-foreground size-3.5 cursor-help" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <circle cx="12" cy="12" r="10" />
                <path d="M12 16v-4" />
                <path d="M12 8h.01" />
              </svg>
            </template>
            {{ isDraft ? $t('page.workflow.draftEditableHint') : $t('page.workflow.readOnlyHint') }}
          </VbenTooltip>
        </template>
      </div>

      <div class="wf-studio__topbar-center">
        <ASegmented
          size="small"
          :value="mode"
          :options="modeOptions"
          @change="(v: any) => switchMode(v as DesignerMode)"
        />
        <VbenTooltip v-if="treeLocked" side="bottom">
          <template #trigger>
            <svg class="size-3.5 text-amber-500" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="10" />
              <path d="M12 16v-4" />
              <path d="M12 8h.01" />
            </svg>
          </template>
          {{ treeLocked }}
        </VbenTooltip>
      </div>

      <div class="wf-studio__topbar-right">
        <VbenTooltip v-if="mode === 'canvas'" side="bottom">
          <template #trigger>
            <VbenIconButton
              :class="{ 'bg-accent': panelCollapsed }"
              @click="panelCollapsed = !panelCollapsed"
            >
              <svg class="text-foreground size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <rect width="18" height="18" x="3" y="3" rx="2" />
                <path d="M15 3v18" />
              </svg>
            </VbenIconButton>
          </template>
          {{ $t('page.workflow.togglePanel') }}
        </VbenTooltip>
        <VbenTooltip side="bottom">
          <template #trigger>
            <VbenIconButton @click="toggleFullscreen">
              <svg
                v-if="isFullscreen"
                class="text-foreground size-4"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M8 3v3a2 2 0 0 1-2 2H3" />
                <path d="M21 8h-3a2 2 0 0 1-2-2V3" />
                <path d="M3 16v3a2 2 0 0 0 2 2h3" />
                <path d="M16 21h3a2 2 0 0 0 2-2v-3" />
              </svg>
              <Maximize v-else class="text-foreground size-4" />
            </VbenIconButton>
          </template>
          {{ isFullscreen ? $t('page.workflow.exitFullscreen') : $t('page.workflow.fullscreen') }}
        </VbenTooltip>
        <a-button
          type="primary"
          size="small"
          :loading="saving"
          :disabled="!def || !isDraft"
          @click="save"
        >
          {{ $t('page.workflow.save') }}
        </a-button>
      </div>
    </div>

    <!-- 全高画布主体 -->
    <div class="wf-studio__body">
      <div v-if="loading" class="flex h-full items-center justify-center">
        <Spin size="large" />
      </div>
      <div v-else-if="!def || !doc" class="flex h-full items-center justify-center">
        <Empty
          :description="idParam ? $t('page.workflow.loadFailed') : $t('page.workflow.invalidId')"
        />
      </div>
      <FlowDesigner
        v-else-if="mode === 'canvas'"
        ref="designerRef"
        :document="doc"
        :theme="isDark ? 'dark' : 'light'"
        height="100%"
      />
      <ApprovalTree
        v-else
        :document="doc"
        :theme="isDark ? 'dark' : 'light'"
        height="100%"
        @change="doc = $event"
        @unsupported="onTreeUnsupported"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * 流程设计器独立全屏工作室页（/workflow/designer?id=<id>，vue-vben 端）。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useFullscreen } from '@vueuse/core';

import {
  Empty,
  Segmented as ASegmented,
  Spin,
  message,
} from 'ant-design-vue';

import { Maximize } from '@vben/icons';
import { VbenIconButton, VbenTooltip } from '@vben-core/shadcn-ui';
import { ApprovalTree, FlowDesigner } from '@go-wind/flow-designer-vue';
import '@go-wind/flow-designer-vue/style.css';
import './studio.css';
import type { DesignerDocument } from '@go-wind/flow-designer-core';
import { emptyTree, treeToDocument } from '@go-wind/flow-designer-core';

import { apiClient } from '#/api/client';
import { $t } from '#/locales';

defineOptions({ name: 'WorkflowDesignerPage' });

interface WorkflowDefinitionDetail {
  id?: string | number;
  code?: string;
  version?: number;
  nodeConfig?: string;
  definitionStatus?: 'DRAFT' | 'ENABLED' | 'DISABLED';
  remark?: string;
}

type DesignerMode = 'canvas' | 'tree';

const route = useRoute();
const router = useRouter();
// 只读跟随宿主 <html class="dark">，禁止使用 VueUse useDark()（会按 OS 深色偏好反写并污染全局主题）
const isDark = ref(
  typeof document !== 'undefined' && document.documentElement.classList.contains('dark'),
);
let darkObserver: MutationObserver | null = null;
onMounted(() => {
  const syncDark = () => {
    isDark.value = document.documentElement.classList.contains('dark');
  };
  syncDark();
  darkObserver = new MutationObserver(syncDark);
  darkObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] });
});
onBeforeUnmount(() => {
  darkObserver?.disconnect();
  darkObserver = null;
});
const rootRef = ref<HTMLElement | null>(null);
const { isFullscreen, toggle: toggleFs } = useFullscreen(rootRef);

const designerRef = ref<InstanceType<typeof FlowDesigner>>();

const idParam = computed(() => {
  const id = route.query.id;
  return typeof id === 'string' && id !== '' ? id : undefined;
});

const loading = ref(true);
const saving = ref(false);
const def = ref<WorkflowDefinitionDetail | null>(null);
const doc = ref<DesignerDocument | null>(null);
const mode = ref<DesignerMode>('canvas');
const treeLocked = ref<string | null>(null);
const panelCollapsed = ref(false);

const isDraft = computed(() => def.value?.definitionStatus === 'DRAFT');
const modeOptions = computed(() => [
  { label: $t('page.workflow.modeCanvas'), value: 'canvas' },
  { label: $t('page.workflow.modeTree'), value: 'tree', disabled: !!treeLocked.value },
]);

function toggleFullscreen() {
  if (!rootRef.value) return;
  if (!isFullscreen.value) {
    rootRef.value.style.background = getComputedStyle(document.documentElement).backgroundColor;
  } else {
    rootRef.value.style.background = '';
  }
  void toggleFs();
}

let loadToken = 0;

async function loadDefinition() {
  const token = ++loadToken;
  const id = idParam.value;
  if (!id) {
    loading.value = false;
    def.value = null;
    doc.value = null;
    return;
  }
  loading.value = true;
  treeLocked.value = null;
  mode.value = 'canvas';
  try {
    const res = await apiClient.workflowService.ListWorkflowDefinition({
      page: 1,
      pageSize: 200,
      sorting: [],
    });
    if (token !== loadToken) return;
    const found = (res.items ?? []).find(
      (item: WorkflowDefinitionDetail) => String(item.id) === String(id),
    ) as WorkflowDefinitionDetail | undefined;
    if (!found) {
      def.value = null;
      doc.value = null;
      message.error($t('page.workflow.loadFailed'));
      return;
    }
    def.value = found;
    if (found.nodeConfig) {
      try {
        doc.value = JSON.parse(found.nodeConfig) as DesignerDocument;
        return;
      } catch {
        // 坏 JSON 兜底为空白审批树
      }
    }
    doc.value = treeToDocument(emptyTree(found.code ?? 'draft', found.code));
  } catch (err: any) {
    if (token !== loadToken) return;
    console.error('load workflow definition failed', err);
    message.error(err?.message || $t('page.workflow.loadFailed'));
    def.value = null;
  } finally {
    if (token === loadToken) loading.value = false;
  }
}

watch(idParam, () => void loadDefinition(), { immediate: true });

async function switchMode(next: DesignerMode) {
  if (next === mode.value) return;
  if (next === 'tree') {
    try {
      const d = await designerRef.value?.getDocument(def.value?.code ?? '');
      if (d) doc.value = d;
    } catch (err: any) {
      console.error('export canvas document failed', err);
      message.error(err?.message || $t('page.workflow.saveFailed'));
      return;
    }
  } else {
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
  if (!def.value?.id) return;
  saving.value = true;
  try {
    const docOut =
      mode.value === 'canvas'
        ? await designerRef.value?.getDocument(def.value.code ?? '')
        : doc.value;
    await apiClient.workflowService.UpdateWorkflowDefinition({
      id: String(def.value.id),
      data: { nodeConfig: JSON.stringify(docOut) },
      updateMask: 'nodeConfig',
    });
    message.success($t('page.workflow.saved'));
  } catch (err: any) {
    console.error('save workflow design failed', err);
    message.error(err?.message || $t('page.workflow.saveFailed'));
  } finally {
    saving.value = false;
  }
}
</script>
