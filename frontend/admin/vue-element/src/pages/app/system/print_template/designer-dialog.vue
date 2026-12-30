<template>
  <ProModal
    v-model:visible="visible"
    :close-guard="closeGuard"
    :title="title"
    :config="{
      component: 'drawer',
      drawer: { size: '100%', bodyClass: 'print-designer-drawer-body' },
    }"
  >
    <div class="flex min-h-0 flex-1 flex-col">
      <!-- 顶部单行摘要条（编辑态默认折叠表单，释放画布高度） -->
      <div class="mb-2.5 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-slate-200 bg-slate-50/70 px-3.5 py-2 dark:border-[#263349] dark:bg-[#161f30]/70">
        <div class="flex min-w-0 flex-wrap items-center gap-2 text-xs">
          <span class="truncate text-sm font-medium text-slate-800 dark:text-slate-100">
            {{ formData.name || title }}
          </span>
          <span
            v-if="formData.code"
            class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-600 dark:text-slate-300"
          >
            {{ formData.code }}
          </span>
          <span
            v-if="formData.paperSize"
            class="rounded bg-blue-500/10 px-1.5 py-0.5 font-mono text-xs text-blue-600 dark:text-blue-400"
          >
            {{ formData.paperSize }} · {{ formData.orientation === 'landscape' ? $t('pages.printTemplate.landscape') : $t('pages.printTemplate.portrait') }}
          </span>
          <span
            v-if="formData.resourceKey"
            class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-500 dark:text-slate-400"
          >
            {{ formData.resourceKey }}
          </span>
          <ElTag :type="formData.isEnabled ? 'success' : 'info'" size="small" class="!m-0">
            {{ formData.isEnabled ? $t('pages.printTemplate.enabledTag') : $t('pages.printTemplate.disabledTag') }}
          </ElTag>
        </div>
        <ElButton size="small" @click="metaExpanded = !metaExpanded">
          <ElIcon class="mr-1"><Setting /></ElIcon>
          <span>{{ metaExpanded ? $t('pages.print_template.collapseSettings') : $t('pages.print_template.templateSettings') }}</span>
          <ElIcon class="ml-1 text-[10px]">
            <ArrowUp v-if="metaExpanded" />
            <ArrowDown v-else />
          </ElIcon>
        </ElButton>
      </div>

      <!-- 可折叠元信息表单（v-show 保持挂载，确保收起时仍可校验与取值） -->
      <div
        v-show="metaExpanded"
        class="mb-3 rounded-lg border border-slate-200 bg-slate-50/50 px-4 pt-3 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <ElForm
          ref="formRef"
          :model="formData"
          :rules="formRules"
          label-width="110px"
          class="designer-form"
        >
          <ElRow :gutter="16">
            <ElCol :span="6">
              <ElFormItem :label="$t('pages.printTemplate.name')" prop="name">
                <ElInput v-model="formData.name" :placeholder="$t('common.placeholder.input')" clearable />
              </ElFormItem>
            </ElCol>
            <ElCol :span="6">
              <ElFormItem :label="$t('pages.printTemplate.code')" prop="code">
                <ElInput
                  v-model="formData.code"
                  placeholder="biz.order.a4"
                  :disabled="mode === 'edit'"
                  class="font-mono"
                  clearable
                />
              </ElFormItem>
            </ElCol>
            <ElCol :span="4">
              <ElFormItem :label="$t('pages.printTemplate.paperSize')" prop="paperSize">
                <ElSelect v-model="formData.paperSize">
                  <ElOption v-for="p in PAPER_SIZES" :key="p" :label="p" :value="p" />
                </ElSelect>
              </ElFormItem>
            </ElCol>
            <ElCol :span="4">
              <ElFormItem :label="$t('pages.printTemplate.orientation')" prop="orientation">
                <ElSelect v-model="formData.orientation">
                  <ElOption :label="$t('pages.printTemplate.portrait')" value="portrait" />
                  <ElOption :label="$t('pages.printTemplate.landscape')" value="landscape" />
                </ElSelect>
              </ElFormItem>
            </ElCol>
            <ElCol :span="2">
              <ElFormItem :label="$t('pages.printTemplate.isEnabled')" prop="isEnabled">
                <ElSwitch v-model="formData.isEnabled" />
              </ElFormItem>
            </ElCol>
            <ElCol :span="2">
              <ElFormItem :label="$t('pages.printTemplate.sortOrder')" prop="sortOrder">
                <ElInputNumber v-model="formData.sortOrder" :min="0" style="width: 100%" controls-position="right" />
              </ElFormItem>
            </ElCol>
          </ElRow>
          <ElRow :gutter="16">
            <ElCol :span="12">
              <ElFormItem :label="$t('pages.printTemplate.resourceKey')" prop="resourceKey">
                <ElInput v-model="formData.resourceKey" placeholder="system/user" class="font-mono" clearable />
              </ElFormItem>
            </ElCol>
            <ElCol :span="12">
              <ElFormItem :label="$t('pages.printTemplate.sampleData')" prop="sampleData">
                <ElInput
                  v-model="formData.sampleData"
                  type="textarea"
                  :autosize="{ minRows: 1, maxRows: 4 }"
                  class="font-mono text-xs"
                  :placeholder='`{"order":{"no":"SO-001","items":[{"sku":"A1","qty":2}]}}`'
                />
              </ElFormItem>
            </ElCol>
          </ElRow>
        </ElForm>
      </div>

      <!-- 画布容器：自动撑满剩余高度，任何指针交互视为脏 -->
      <div
        class="designer-host min-h-[420px] flex-1 overflow-hidden rounded-lg border border-slate-200 dark:border-[#263349]"
        @pointerdown.capture="markDirty"
        @keydown.capture="markDirty"
      >
        <!-- 勿加 display: block：Vue 会将 style 落到根元素 .designer-container 上，覆盖其 display: flex; flex-direction: column，导致 .canvas-area 高度失控无法上下滚动 -->
        <PrintDesigner
          ref="canvasRef"
          is-edit
          :show-help="false"
          :initial-template="initialTemplate"
          :fields="fields"
          style="height: 100%"
        />
      </div>
    </div>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="requestClose">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton :loading="previewLoading" @click="handlePreview">
          {{ $t("pages.printTemplate.preview") }}
        </ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSave">
          {{ $t("common.button.save") }}
        </ElButton>
      </div>
    </template>
  </ProModal>

  <!-- 打印预览 -->
  <ElDialog v-model="previewVisible" :title="$t('pages.printTemplate.previewTitle')" width="82%">
    <div class="preview-body">
      <div v-if="previewLoading" class="preview-loading">{{ $t("pages.printTemplate.rendering") }}</div>
      <iframe ref="previewFrameRef" title="print-preview" class="preview-frame" />
    </div>
    <template #footer>
      <ElButton @click="previewVisible = false">{{ $t("common.button.close") }}</ElButton>
      <ElButton type="primary" @click="handlePreviewPrint">
        {{ $t("pages.printTemplate.print") }}
      </ElButton>
    </template>
  </ElDialog>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from "vue";
import {
  ElButton,
  ElCol,
  ElDialog,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElInputNumber,
  ElMessage,
  ElMessageBox,
  ElOption,
  ElRow,
  ElSelect,
  ElSwitch,
  ElTag,
} from "element-plus";
import { ArrowDown, ArrowUp, Setting } from "@element-plus/icons-vue";
// go-wind-print 设计器画布（Vue3 组件，无 UI 库依赖）；样式全局引一次
import { PrintDesigner, createDefaultTemplate } from "@go-wind/print-canvas";
import "@go-wind/print-canvas/style.css";
import type {
  MultiPageTemplateData,
  PrintBusinessField,
  TemplateData,
} from "@go-wind/print-core/designer";
import { renderHtmlPages, browserCodeRenderer } from "@go-wind/print-core/browser";

import ProModal from "@/components/Pro/ProModal/index.vue";
import {
  useCreatePrintTemplate,
  useUpdatePrintTemplate,
} from "@/api/composables/print_template";
import { $t } from "@go-wind/admin-element";

const PAPER_SIZES = ["A4", "A3", "A5", "Letter", "Legal"];

const emit = defineEmits<{ success: [] }>();

const { mutateAsync: createTemplate } = useCreatePrintTemplate();
const { mutateAsync: updateTemplate } = useUpdatePrintTemplate();

const visible = ref(false);
// ai = AI 生成确认态（画布注入 AI 产物 payload，保存走新建；与 create 同为新建语义）
const mode = ref<"create" | "edit" | "copy" | "ai">("create");
const currentRow = ref<any>(null);
const formRef = ref();
const canvasRef = ref<any>(null);
const submitLoading = ref(false);
const previewLoading = ref(false);
const previewVisible = ref(false);
const previewFrameRef = ref<HTMLIFrameElement | null>(null);
const dirty = ref(false);
const metaExpanded = ref(true);

const formData = ref({
  name: "",
  code: "",
  resourceKey: "",
  paperSize: "A4",
  orientation: "portrait",
  isEnabled: true,
  sortOrder: 100,
  sampleData: "",
});

const initialTemplate = ref<TemplateData | MultiPageTemplateData | undefined>(
  createDefaultTemplate() as any
);
const fields = ref<PrintBusinessField[]>([]);
const formRules = {
  name: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  code: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
};

const title = computed(() =>
  mode.value === "create"
    ? $t("pages.printTemplate.createTitle")
    : mode.value === "copy"
      ? $t("pages.printTemplate.copyTitle")
      : mode.value === "ai"
        ? $t("pages.printTemplate.aiGenerateTitle")
        : $t("pages.printTemplate.editTitle")
);

function markDirty() {
  dirty.value = true;
}

async function closeGuard(): Promise<boolean> {
  if (!dirty.value) return true;
  try {
    await ElMessageBox.confirm(
      $t("common.drawer.unsavedMessage"),
      $t("common.button.confirm"),
      { type: "warning", confirmButtonText: $t("common.drawer.discardButton") }
    );
    dirty.value = false;
    return true;
  } catch {
    // 用户取消确认框，保持当前设计器打开
    return false;
  }
}

function requestClose() {
  closeGuard().then((allow) => allow && (visible.value = false));
}

/** 示例数据 JSON → 字段面板（对象拍平点路径，数组记 list 并派生 items[].xxx） */
function fieldsFromSample(data: Record<string, unknown>): PrintBusinessField[] {
  const out: PrintBusinessField[] = [];
  let order = 0;
  const push = (key: string, label: string, fieldType: string) => {
    out.push({ fieldKey: key, fieldLabel: label, fieldType, sortOrder: ++order });
  };
  const walk = (obj: Record<string, unknown>, prefix: string) => {
    Object.entries(obj || {}).forEach(([k, v]) => {
      const key = prefix ? `${prefix}.${k}` : k;
      if (Array.isArray(v)) {
        push(key, k, "list");
        v.forEach((item) => {
          if (item && typeof item === "object" && !Array.isArray(item)) {
            walk(item as Record<string, unknown>, `${key}[]`);
          }
        });
      } else if (v && typeof v === "object") {
        walk(v as Record<string, unknown>, key);
      } else {
        push(key, k, typeof v === "number" ? "number" : "text");
      }
    });
  };
  walk(data, "");
  return out;
}

function parseSample(text?: string): Record<string, unknown> {
  if (!text || !text.trim()) return {};
  try {
    const v = JSON.parse(text);
    return v && typeof v === "object" && !Array.isArray(v) ? v : {};
  } catch {
    // 非合法 JSON 示例数据兜底为空对象
    return {};
  }
}

// 示例数据变化 → 重派生字段面板
watch(
  () => formData.value.sampleData,
  (text) => {
    fields.value = fieldsFromSample(parseSample(text));
  }
);

// —— 暗色主题：画布亮色值定义在 .designer-container 上（scoped），宿主注入 !important 覆盖块。
// 与钉死的 1.3.11 类名耦合；fork 内核应加正式 data-theme 块替代（docs/print_template.md）。
const DARK_CSS =
  ".designer-container{--pd-bg:#0b0f19!important;--pd-surface:#111827!important;--pd-sidebar:#111827!important;--pd-sidebar-hover:#1f2937!important;--pd-field-bg:#0d1420!important;--pd-input-bg:#0d1420!important;--pd-hover-tint:rgba(255,255,255,.06)!important;--pd-canvas-bg:#0a0e17!important;--pd-text:#e6e8ef!important;--pd-text-regular:#d1d5db!important;--pd-text-muted:#9aa3b2!important;--pd-text-faint:#6b7280!important;--pd-border:#2a3444!important;--pd-border-soft:#232c3a!important;--pd-accent:#4a8dff!important;--pd-accent-soft:rgba(74,141,255,.16)!important;--pd-accent-2:#7c9dff!important;--pd-accent-secondary:#7c9dff!important;--pd-ruler-bg:#0d1420!important;--pd-ruler:#2a3444!important;--pd-ruler-cursor:#f87171!important;--pd-paper:#ffffff!important;--pd-shadow-paper:rgba(0,0,0,.55)!important;--pd-scrollbar-thumb:#2a3444!important;--pd-scrollbar-thumb-hover:#3a4557!important;--pd-menu-text:#e6e8ef!important;--pd-menu-muted:#9aa3b2!important;--pd-menu-hover:#1f2937!important;--pd-menu-divider:#232c3a!important;--pd-menu-disabled:#4b5563!important;--pd-menu-border:#232c3a!important;--pd-shadow-sm:0 1px 2px rgba(0,0,0,.5)!important;--pd-shadow-md:0 4px 12px rgba(0,0,0,.5)!important;--pd-danger:#f87171!important;--pd-danger-bg:rgba(239,68,68,.12)!important;--pd-danger-border:rgba(239,68,68,.35)!important;--pd-help-field-bg:rgba(56,189,248,.10)!important;--pd-help-field-line:rgba(56,189,248,.28)!important;--pd-help-field-ink:#7dd3fc!important;--pd-help-function-bg:rgba(52,211,153,.10)!important;--pd-help-function-line:rgba(52,211,153,.28)!important;--pd-help-function-ink:#6ee7b7!important;--pd-help-variable-bg:rgba(251,191,36,.10)!important;--pd-help-variable-line:rgba(251,191,36,.28)!important;--pd-help-variable-ink:#fcd34d!important;--pd-help-conditional-bg:rgba(244,114,182,.10)!important;--pd-help-conditional-line:rgba(244,114,182,.28)!important;--pd-help-conditional-ink:#f9a8d4!important}.designer-container .ee-textarea{background:#0d1420!important;color:#e6e8ef!important;border-color:#2a3444!important;resize:none!important}.designer-container .ee-textarea:focus{border-color:#4a8dff!important}.designer-container .ee-help-card-content{color:#cbd5e1!important}";

function syncDarkStyle() {
  const id = "pd-host-dark-theme";
  let style = document.getElementById(id);
  const isDark = document.documentElement.classList.contains("dark");
  if (isDark && !style) {
    style = document.createElement("style");
    style.id = id;
    style.textContent = DARK_CSS;
    document.head.appendChild(style);
  } else if (!isDark && style) {
    style.remove();
  }
}

let classObserver: MutationObserver | null = null;
watch(visible, (v) => {
  dirty.value = false;
  if (v) {
    metaExpanded.value = mode.value !== "edit";
    syncDarkStyle();
    classObserver = new MutationObserver(syncDarkStyle);
    classObserver.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
    // 等画布挂载后注入初始模板
    window.setTimeout(() => {
      initialTemplate.value =
        mode.value === "create"
          ? (createDefaultTemplate() as any)
          : safeParse((currentRow.value?.payload || "") as string);
      formData.value = {
        name: mode.value === "copy"
          ? `${currentRow.value?.name || ""} ` + $t("pages.printTemplate.copySuffix")
          // ai-generate：预填名来自 AI 弹窗（描述首行），无行数据时兜底空串
          : currentRow.value?.name || "",
        code: mode.value === "copy" ? "" : currentRow.value?.code || "",
        resourceKey: currentRow.value?.resourceKey || "",
        paperSize: currentRow.value?.paperSize || "A4",
        orientation: currentRow.value?.orientation || "portrait",
        // ai-generate 新建：启用与排序走默认（其余模式保留行值）
        isEnabled: mode.value === "ai" ? true : currentRow.value?.isEnabled ?? true,
        sortOrder: mode.value === "ai" ? 100 : currentRow.value?.sortOrder ?? 100,
        sampleData: "",
      };
      fields.value = [];
    }, 120);
  } else {
    classObserver?.disconnect();
    classObserver = null;
  }
});

function safeParse(text: string): TemplateData | MultiPageTemplateData {
  try {
    return JSON.parse(text);
  } catch {
    // 损坏的模板 JSON 兜底为默认空白模板
    return createDefaultTemplate() as any;
  }
}

function currentTemplateJson(): string | null {
  try {
    // 注意：Vue 画布的 getTemplateJson() 返回对象（单页裸 TemplateData，多页 {version,pages}），
    // 与 react CE（字符串）不同——统一归一化成字符串再进 payload
    const raw = canvasRef.value?.getTemplateJson();
    if (raw === null || raw === undefined) return null;
    return typeof raw === "string" ? raw : JSON.stringify(raw);
  } catch (error) {
    console.error("读取打印模板 JSON 失败", error);
    return null;
  }
}

async function handlePreview() {
  const json = currentTemplateJson();
  if (!json) {
    ElMessage.warning($t("pages.printTemplate.designerNotReady"));
    return;
  }
  previewVisible.value = true;
  previewLoading.value = true;
  try {
    const result = await renderHtmlPages(
      JSON.parse(json),
      parseSample(formData.value.sampleData),
      window.location.origin,
      browserCodeRenderer
    );
    window.setTimeout(() => {
      const doc = previewFrameRef.value?.contentWindow?.document;
      if (doc) {
        doc.open();
        doc.write(result.html);
        doc.close();
      }
      previewLoading.value = false;
    }, 80);
  } catch (e) {
    previewLoading.value = false;
    ElMessage.error((e as Error).message || $t("pages.printTemplate.renderFailed"));
  }
}

function handlePreviewPrint() {
  previewFrameRef.value?.contentWindow?.print();
}

async function handleSave() {
  await formRef.value?.validate();
  const json = currentTemplateJson();
  if (!json) {
    ElMessage.warning($t("pages.printTemplate.designerNotReady"));
    return;
  }
  let redundant: any = {};
  try {
    const tpl = JSON.parse(json);
    redundant = { paperSize: tpl.paperSize, orientation: tpl.orientation };
  } catch {
    /* 保底走表单值 */
  }
  const values: Record<string, any> = {
    name: formData.value.name,
    code: formData.value.code,
    resourceKey: formData.value.resourceKey || "",
    payload: json,
    paperSize: redundant.paperSize || formData.value.paperSize,
    orientation: redundant.orientation || formData.value.orientation,
    isEnabled: formData.value.isEnabled,
    sortOrder: formData.value.sortOrder,
  };

  submitLoading.value = true;
  try {
    if (mode.value === "edit" && currentRow.value?.id) {
      await updateTemplate({ id: currentRow.value.id, values });
      ElMessage.success($t("pages.printTemplate.updateSuccess"));
    } else {
      await createTemplate({ data: { ...values, isBuiltIn: false } as any });
      ElMessage.success($t("pages.printTemplate.createSuccess"));
    }
    dirty.value = false;
    visible.value = false;
    emit("success");
  } finally {
    submitLoading.value = false;
  }
}

/** 打开设计器（create / edit / copy / ai 四态；copy/ai 预填并在保存时走新建） */
function open(data?: { create?: boolean; row?: any; copy?: boolean; ai?: boolean }) {
  if (data?.ai && data.row) {
    mode.value = "ai";
    currentRow.value = data.row;
  } else if (data?.copy && data.row) {
    mode.value = "copy";
    currentRow.value = data.row;
  } else if (!data?.create && data?.row) {
    mode.value = "edit";
    currentRow.value = data.row;
  } else {
    mode.value = "create";
    currentRow.value = null;
  }
  metaExpanded.value = mode.value !== "edit";
  visible.value = true;
}

defineExpose({ open });
</script>

<style lang="scss">
.print-designer-drawer-body {
  display: flex;
  flex-direction: column;
  overflow: auto;
  padding: 12px 16px;

  > div {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }
}
</style>

<style lang="scss" scoped>
.designer-form {
  padding-right: 10px;
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.preview-body {
  height: 68vh;
  background: var(--el-fill-color-light);
  overflow: auto;
}

.preview-loading {
  padding: 24px;
}

.preview-frame {
  width: 100%;
  height: 68vh;
  border: none;
}
</style>
