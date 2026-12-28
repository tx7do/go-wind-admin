<template>
  <div
    ref="rootRef"
    class="wf-studio"
    :class="{ 'wf-studio--panel-collapsed': panelCollapsed }"
  >
    <!-- 单行 52px Studio 顶栏 -->
    <div class="wf-studio__topbar">
      <div class="wf-studio__topbar-left">
        <ElTooltip :content="$t('pages.workflow.backToList')" placement="bottom">
          <ElButton text circle @click="router.push('/workflow/approval-center')">
            <ElIcon><ArrowLeft /></ElIcon>
          </ElButton>
        </ElTooltip>
        <span class="wf-studio__topbar-divider" />
        <span class="wf-studio__title">
          {{ def ? `${def.code ?? ""}` : $t("pages.workflow.designerTitle") }}
        </span>
        <template v-if="def">
          <ElTag size="small" type="info" class="!font-mono">
            v{{ def.version ?? "?" }}
          </ElTag>
          <ElTag
            size="small"
            effect="light"
            :type="
              def.definitionStatus === 'ENABLED'
                ? 'success'
                : def.definitionStatus === 'DISABLED'
                  ? 'danger'
                  : 'info'
            "
          >
            {{
              def.definitionStatus === "ENABLED"
                ? $t("pages.workflow.defEnabled")
                : def.definitionStatus === "DISABLED"
                  ? $t("pages.workflow.defDisabled")
                  : $t("pages.workflow.defDraft")
            }}
          </ElTag>
          <ElTooltip
            :content="isDraft ? $t('pages.workflow.draftEditableHint') : $t('pages.workflow.readOnlyHint')"
            placement="bottom"
          >
            <ElIcon class="cursor-help text-[color:var(--el-text-color-secondary)]">
              <InfoFilled />
            </ElIcon>
          </ElTooltip>
        </template>
      </div>

      <div class="wf-studio__topbar-center">
        <ElSegmented
          size="small"
          :model-value="mode"
          :options="modeOptions"
          @change="(v: any) => switchMode(v as DesignerMode)"
        />
        <ElTooltip v-if="treeLocked" :content="treeLocked" placement="bottom">
          <ElIcon class="text-[color:var(--el-color-warning)]">
            <InfoFilled />
          </ElIcon>
        </ElTooltip>
      </div>

      <div class="wf-studio__topbar-right">
        <ElTooltip
          v-if="mode === 'canvas'"
          :content="$t('pages.workflow.togglePanel')"
          placement="bottom"
        >
          <ElButton
            :type="panelCollapsed ? 'default' : undefined"
            :text="!panelCollapsed"
            circle
            @click="panelCollapsed = !panelCollapsed"
          >
            <ElIcon><Operation /></ElIcon>
          </ElButton>
        </ElTooltip>
        <ElTooltip
          :content="isFullscreen ? $t('pages.workflow.exitFullscreen') : $t('pages.workflow.fullscreen')"
          placement="bottom"
        >
          <ElButton text circle @click="toggleFullscreen">
            <SvgIcon :icon="isFullscreen ? 'fullscreen-exit' : 'fullscreen'" />
          </ElButton>
        </ElTooltip>
        <ElButton
          type="primary"
          size="small"
          :loading="saving"
          :disabled="!def || !isDraft"
          @click="save"
        >
          <ElIcon class="mr-1"><DocumentChecked /></ElIcon>
          {{ $t("pages.workflow.save") }}
        </ElButton>
      </div>
    </div>

    <!-- 全高画布主体 -->
    <div v-loading="loading" class="wf-studio__body">
      <div v-if="!loading && (!def || !doc)" class="flex h-full items-center justify-center">
        <ElEmpty
          :description="idParam ? $t('pages.workflow.loadFailed') : $t('pages.workflow.invalidId')"
        />
      </div>
      <FlowDesigner
        v-else-if="!loading && def && doc && mode === 'canvas'"
        ref="designerRef"
        :document="doc"
        :theme="isDark ? 'dark' : 'light'"
        height="100%"
      />
      <ApprovalTree
        v-else-if="!loading && def && doc"
        ref="treeRef"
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
 * 流程设计器独立全屏工作室页（/workflow/designer?id=<id>，vue-element 端）。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ElButton,
  ElEmpty,
  ElIcon,
  ElMessage,
  ElSegmented,
  ElTag,
  ElTooltip,
} from "element-plus";
import {
  ArrowLeft,
  DocumentChecked,
  InfoFilled,
  Operation,
} from "@element-plus/icons-vue";
import { useFullscreen } from "@vueuse/core";
import { ApprovalTree, FlowDesigner } from "@go-wind/flow-designer-vue";
import "@go-wind/flow-designer-vue/style.css";
import "./studio.css";
import type { DesignerDocument } from "@go-wind/flow-designer-core";
import { emptyTree, treeToDocument } from "@go-wind/flow-designer-core";
import { $t } from "@go-wind/admin-element";
import { apiClient } from "@/api/client";
import SvgIcon from "@/components/SvgIcon/index.vue";

defineOptions({ name: "WorkflowDesignerPage" });

interface WorkflowDefinitionDetail {
  id?: string | number;
  code?: string;
  version?: number;
  nodeConfig?: string;
  definitionStatus?: "DRAFT" | "ENABLED" | "DISABLED";
  remark?: string;
}

type DesignerMode = "canvas" | "tree";

const route = useRoute();
const router = useRouter();
// 只读跟随宿主 <html class="dark">，禁止使用 VueUse useDark()（会按 OS 深色偏好反写并污染全局主题）
const isDark = ref(
  typeof document !== "undefined" && document.documentElement.classList.contains("dark"),
);
let darkObserver: MutationObserver | null = null;
onMounted(() => {
  const syncDark = () => {
    isDark.value = document.documentElement.classList.contains("dark");
  };
  syncDark();
  darkObserver = new MutationObserver(syncDark);
  darkObserver.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
});
onBeforeUnmount(() => {
  darkObserver?.disconnect();
  darkObserver = null;
});
const rootRef = ref<HTMLElement | null>(null);
const { isFullscreen, toggle: toggleFs } = useFullscreen(rootRef);

const designerRef = ref<InstanceType<typeof FlowDesigner>>();
const treeRef = ref<InstanceType<typeof ApprovalTree>>();

const idParam = computed(() => {
  const id = route.query.id;
  return typeof id === "string" && id !== "" ? id : undefined;
});

const loading = ref(true);
const saving = ref(false);
const def = ref<WorkflowDefinitionDetail | null>(null);
const doc = ref<DesignerDocument | null>(null);
const mode = ref<DesignerMode>("canvas");
const treeLocked = ref<string | null>(null);
const panelCollapsed = ref(false);

const isDraft = computed(() => def.value?.definitionStatus === "DRAFT");
const modeOptions = computed(() => [
  { label: $t("pages.workflow.modeCanvas"), value: "canvas" },
  { label: $t("pages.workflow.modeTree"), value: "tree", disabled: !!treeLocked.value },
]);

function toggleFullscreen() {
  if (!rootRef.value) return;
  if (!isFullscreen.value) {
    rootRef.value.style.background = getComputedStyle(document.documentElement).backgroundColor;
  } else {
    rootRef.value.style.background = "";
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
  mode.value = "canvas";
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
      ElMessage.error($t("pages.workflow.loadFailed"));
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
    doc.value = treeToDocument(emptyTree(found.code ?? "draft", found.code));
  } catch (err: any) {
    if (token !== loadToken) return;
    console.error("load workflow definition failed", err);
    ElMessage.error(err?.message || $t("pages.workflow.loadFailed"));
    def.value = null;
  } finally {
    if (token === loadToken) loading.value = false;
  }
}

watch(idParam, () => void loadDefinition(), { immediate: true });

async function switchMode(next: DesignerMode) {
  if (next === mode.value) return;
  if (next === "tree") {
    try {
      const d = await designerRef.value?.getDocument(def.value?.code ?? "");
      if (d) doc.value = d;
    } catch (err: any) {
      console.error("export canvas document failed", err);
      ElMessage.error(err?.message || $t("pages.workflow.saveFailed"));
      return;
    }
  } else {
    treeLocked.value = null;
  }
  mode.value = next;
}

function onTreeUnsupported(reason: string) {
  ElMessage.warning(reason);
  treeLocked.value = reason;
  mode.value = "canvas";
}

async function save() {
  if (!def.value?.id) return;
  saving.value = true;
  try {
    const docOut =
      mode.value === "canvas"
        ? await designerRef.value?.getDocument(def.value.code ?? "")
        : doc.value;
    await apiClient.workflowService.UpdateWorkflowDefinition({
      id: String(def.value.id),
      data: { nodeConfig: JSON.stringify(docOut) },
      updateMask: "nodeConfig",
    });
    ElMessage.success($t("pages.workflow.saved"));
  } catch (err: any) {
    console.error("save workflow design failed", err);
    ElMessage.error(err?.message || $t("pages.workflow.saveFailed"));
  } finally {
    saving.value = false;
  }
}
</script>
