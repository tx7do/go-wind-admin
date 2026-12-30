<script lang="ts" setup>
import { computed, ref, watch } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { Button, Modal, notification, Tag } from 'ant-design-vue';
import { ChevronDown, ChevronUp, Settings } from 'lucide-vue-next';

import { useVbenForm } from '#/adapter/form';
import DOMPurify from 'dompurify';
import {
  useCreatePrintTemplate,
  useUpdatePrintTemplate,
} from '#/api/composables/print_template';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';

// go-wind-print 设计器画布（Vue3 组件，无 UI 库依赖）；样式全局引一次
import { PrintDesigner, createDefaultTemplate } from '@go-wind/print-canvas';
import '@go-wind/print-canvas/style.css';
import type {
  MultiPageTemplateData,
  PrintBusinessField,
  TemplateData,
} from '@go-wind/print-core/designer';
import { renderHtmlPages, browserCodeRenderer } from '@go-wind/print-core/browser';

const { mutateAsync: createTemplate } = useCreatePrintTemplate();
const { mutateAsync: updateTemplate } = useUpdatePrintTemplate();

const emit = defineEmits<{ success: [] }>();

const data = ref();

// ai = AI 生成确认态（画布注入 AI 产物 payload，保存走新建；与 create 同为新建语义）
const mode = ref<'create' | 'edit' | 'copy' | 'ai'>('create');
const canvasRef = ref<any>(null);
const canvasDirty = ref(false);
const metaExpanded = ref(false);
const metaSummary = ref<Record<string, any>>({
  name: '',
  code: '',
  paperSize: 'A4',
  orientation: 'portrait',
  resourceKey: '',
  isEnabled: true,
});
const previewVisible = ref(false);
const previewLoading = ref(false);
const previewFrameRef = ref<HTMLIFrameElement | null>(null);
const initialTemplate = ref<TemplateData | MultiPageTemplateData | undefined>(
  createDefaultTemplate() as any,
);
const fields = ref<PrintBusinessField[]>([]);
const sampleText = ref('');

const moduleName = computed(() => $t('page.printTemplate.moduleName'));

const getTitle = computed(() =>
  mode.value === 'ai'
    ? $t('page.printTemplate.aiGenerateTitle')
    : mode.value === 'edit'
      ? $t('ui.modal.update', { moduleName: moduleName.value })
      : $t('ui.modal.create', { moduleName: moduleName.value }),
);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  handleValuesChange: (values) => {
    metaSummary.value = { ...metaSummary.value, ...values };
  },
  commonConfig: {
    componentProps: {
      class: 'w-[96%]',
    },
  },
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.printTemplate.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.printTemplate.code'),
      componentProps: {
        placeholder: 'biz.order.a4',
        allowClear: true,
        class: 'w-[96%] font-mono',
      },
      rules: 'required',
    },
    {
      component: 'Select',
      fieldName: 'paperSize',
      label: $t('page.printTemplate.paperSize'),
      defaultValue: 'A4',
      componentProps: {
        options: ['A4', 'A3', 'A5', 'Letter', 'Legal'].map((v) => ({ value: v, label: v })),
      },
    },
    {
      component: 'Select',
      fieldName: 'orientation',
      label: $t('page.printTemplate.orientation'),
      defaultValue: 'portrait',
      componentProps: {
        options: [
          { value: 'portrait', label: $t('page.printTemplate.portrait') },
          { value: 'landscape', label: $t('page.printTemplate.landscape') },
        ],
      },
    },
    {
      component: 'Switch',
      fieldName: 'isEnabled',
      label: $t('page.printTemplate.isEnabled'),
      defaultValue: true,
      componentProps: { class: 'w-auto' },
    },
    {
      component: 'InputNumber',
      fieldName: 'sortOrder',
      label: $t('page.printTemplate.sortOrder'),
      defaultValue: 100,
      componentProps: { class: 'w-auto', min: 0 },
    },
    {
      component: 'Input',
      fieldName: 'resourceKey',
      label: $t('page.printTemplate.resourceKey'),
      componentProps: {
        placeholder: 'system/user',
        allowClear: true,
        class: 'w-[96%] font-mono',
      },
    },
    {
      component: 'Textarea',
      fieldName: 'sampleData',
      label: $t('page.printTemplate.sampleData'),
      formItemClass: 'col-span-2',
      componentProps: {
        autoSize: { minRows: 1, maxRows: 4 },
        class: 'w-[96%] font-mono text-xs',
        placeholder: '{"order":{"no":"SO-001","items":[{"sku":"A1","qty":2}]}}',
      },
    },
  ],
});

// 关闭守卫：表单脏走基线对比；画布脏单独确认（docs/form_drawer_close_guard.md）
const closeGuard = useFormCloseGuard(baseFormApi);

async function onBeforeClose() {
  if (canvasDirty.value) {
    return new Promise<boolean>((resolve) => {
      Modal.confirm({
        title: $t('ui.drawer.unsavedMessage'),
        okText: $t('ui.drawer.discardButton'),
        cancelText: $t('common.cancel'),
        onOk: () => {
          canvasDirty.value = false;
          resolve(true);
        },
        onCancel: () => resolve(false),
      });
    });
  }
  return closeGuard.onBeforeClose();
}

// 示例数据变化 → 重派生字段面板
watch(sampleText, (text) => {
  fields.value = fieldsFromSample(parseSample(text));
});

// —— 暗色主题：画布亮色值定义在 .designer-container 上（scoped），注入 !important 覆盖块。
// 与钉死的 1.3.11 类名耦合；fork 内核应加正式 data-theme 块替代（docs/print_template.md）。
const DARK_CSS =
  '.designer-container{--pd-bg:#0b0f19!important;--pd-surface:#111827!important;--pd-sidebar:#111827!important;--pd-sidebar-hover:#1f2937!important;--pd-field-bg:#0d1420!important;--pd-input-bg:#0d1420!important;--pd-hover-tint:rgba(255,255,255,.06)!important;--pd-canvas-bg:#0a0e17!important;--pd-text:#e6e8ef!important;--pd-text-regular:#d1d5db!important;--pd-text-muted:#9aa3b2!important;--pd-text-faint:#6b7280!important;--pd-border:#2a3444!important;--pd-border-soft:#232c3a!important;--pd-accent:#4a8dff!important;--pd-accent-soft:rgba(74,141,255,.16)!important;--pd-accent-2:#7c9dff!important;--pd-accent-secondary:#7c9dff!important;--pd-ruler-bg:#0d1420!important;--pd-ruler:#2a3444!important;--pd-ruler-cursor:#f87171!important;--pd-paper:#ffffff!important;--pd-shadow-paper:rgba(0,0,0,.55)!important;--pd-scrollbar-thumb:#2a3444!important;--pd-scrollbar-thumb-hover:#3a4557!important;--pd-menu-text:#e6e8ef!important;--pd-menu-muted:#9aa3b2!important;--pd-menu-hover:#1f2937!important;--pd-menu-divider:#232c3a!important;--pd-menu-disabled:#4b5563!important;--pd-menu-border:#232c3a!important;--pd-shadow-sm:0 1px 2px rgba(0,0,0,.5)!important;--pd-shadow-md:0 4px 12px rgba(0,0,0,.5)!important;--pd-danger:#f87171!important;--pd-danger-bg:rgba(239,68,68,.12)!important;--pd-danger-border:rgba(239,68,68,.35)!important;--pd-help-field-bg:rgba(56,189,248,.10)!important;--pd-help-field-line:rgba(56,189,248,.28)!important;--pd-help-field-ink:#7dd3fc!important;--pd-help-function-bg:rgba(52,211,153,.10)!important;--pd-help-function-line:rgba(52,211,153,.28)!important;--pd-help-function-ink:#6ee7b7!important;--pd-help-variable-bg:rgba(251,191,36,.10)!important;--pd-help-variable-line:rgba(251,191,36,.28)!important;--pd-help-variable-ink:#fcd34d!important;--pd-help-conditional-bg:rgba(244,114,182,.10)!important;--pd-help-conditional-line:rgba(244,114,182,.28)!important;--pd-help-conditional-ink:#f9a8d4!important}.designer-container .ee-textarea{background:#0d1420!important;color:#e6e8ef!important;border-color:#2a3444!important;resize:none!important}.designer-container .ee-textarea:focus{border-color:#4a8dff!important}.designer-container .ee-help-card-content{color:#cbd5e1!important}.designer-container .pd-dialog-header strong{color:#e6e8ef!important}';

function syncDarkStyle() {
  const id = 'pd-host-dark-theme';
  let style = document.getElementById(id);
  const isDark = document.documentElement.classList.contains('dark');
  if (isDark && !style) {
    style = document.createElement('style');
    style.id = id;
    style.textContent = DARK_CSS;
    document.head.appendChild(style);
  } else if (!isDark && style) {
    style.remove();
  }
}

let classObserver: MutationObserver | null = null;

function fieldsFromSample(
  data: Record<string, unknown>,
): PrintBusinessField[] {
  const out: PrintBusinessField[] = [];
  let order = 0;
  const push = (key: string, label: string, fieldType: string) => {
    out.push({ fieldKey: key, fieldLabel: label, fieldType, sortOrder: ++order });
  };
  const walk = (obj: Record<string, unknown>, prefix: string) => {
    Object.entries(obj || {}).forEach(([k, v]) => {
      const key = prefix ? `${prefix}.${k}` : k;
      if (Array.isArray(v)) {
        push(key, k, 'list');
        v.forEach((item) => {
          if (item && typeof item === 'object' && !Array.isArray(item)) {
            walk(item as Record<string, unknown>, `${key}[]`);
          }
        });
      } else if (v && typeof v === 'object') {
        walk(v as Record<string, unknown>, key);
      } else {
        push(key, k, typeof v === 'number' ? 'number' : 'text');
      }
    });
  };
  walk(data, '');
  return out;
}

function parseSample(text?: string): Record<string, unknown> {
  if (!text || !text.trim()) return {};
  try {
    const v = JSON.parse(text);
    return v && typeof v === 'object' && !Array.isArray(v) ? v : {};
  } catch {
    // 示例数据非合法 JSON 时按空对象处理
    return {};
  }
}

function safeParseTemplate(text: string): TemplateData | MultiPageTemplateData {
  try {
    return JSON.parse(text);
  } catch {
    // 模板 JSON 解析失败时回退默认模板
    return createDefaultTemplate() as any;
  }
}

const [Drawer, drawerApi] = useVbenDrawer({
  class: 'w-[96%]',
  contentClass: 'flex flex-col overflow-y-auto',
  confirmText: $t('common.save') || $t('common.button.save'),
  cancelText: $t('common.cancel') || $t('common.button.cancel'),
  onBeforeClose: () => onBeforeClose(),
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }
    const json = currentTemplateJson();
    if (!json) {
      notification.warning({ message: $t('page.printTemplate.designerNotReady') });
      return;
    }

    setLoading(true);

    const values = await baseFormApi.getValues();
    let redundant: any = {};
    try {
      const tpl = JSON.parse(json);
      redundant = { paperSize: tpl.paperSize, orientation: tpl.orientation };
    } catch {
      // 保底走表单值
    }
    const payloadValues: Record<string, any> = {
      ...values,
      payload: json,
      paperSize: redundant.paperSize || values.paperSize,
      orientation: redundant.orientation || values.orientation,
      resourceKey: values.resourceKey || '',
    };

    try {
      if (mode.value === 'edit' && data.value?.row?.id) {
        await updateTemplate({ id: data.value.row.id, values: payloadValues });
        notification.success({ message: $t('ui.notification.update_success') });
      } else {
        await createTemplate({ data: { ...payloadValues, isBuiltIn: false } as any });
        notification.success({ message: $t('ui.notification.create_success') });
      }
      closeGuard.markClean();
      canvasDirty.value = false;
      drawerApi.close();
    } catch (error) {
      console.error('save print template failed:', error);
      notification.error({
        message:
          mode.value === 'edit'
            ? $t('ui.notification.update_failed')
            : $t('ui.notification.create_failed'),
      });
    } finally {
      setLoading(false);
    }
  },

  async onOpenChange(isOpen) {
    if (isOpen) {
      data.value = drawerApi.getData<Record<string, any>>();
      mode.value = data.value?.ai
        ? 'ai'
        : data.value?.copy
          ? 'copy'
          : data.value?.create
            ? 'create'
            : 'edit';
      metaExpanded.value = mode.value !== 'edit';
      canvasDirty.value = false;

      syncDarkStyle();
      if (!classObserver) {
        classObserver = new MutationObserver(syncDarkStyle);
        classObserver.observe(document.documentElement, {
          attributes: true,
          attributeFilter: ['class'],
        });
      }

      const row = data.value?.row;
      const initialValues = {
        name: mode.value === 'copy' ? `${row?.name || ''} ` + $t('page.printTemplate.copySuffix') : row?.name ?? '',
        code: mode.value === 'copy' ? '' : row?.code ?? '',
        paperSize: row?.paperSize ?? 'A4',
        orientation: row?.orientation ?? 'portrait',
        // ai-generate 新建：启用与排序走默认（其余模式保留行值）
        isEnabled: mode.value === 'ai' ? true : row?.isEnabled ?? true,
        sortOrder: mode.value === 'ai' ? 100 : row?.sortOrder ?? 100,
        resourceKey: row?.resourceKey ?? '',
        sampleData: '',
      };
      metaSummary.value = { ...initialValues };
      await baseFormApi.setValues(initialValues);
      sampleText.value = '';
      fields.value = [];
      initialTemplate.value =
        mode.value === 'create'
          ? (createDefaultTemplate() as any)
          : safeParseTemplate((row?.payload || '') as string);

      await closeGuard.syncBaseline();
      setLoading(false);
    } else {
      classObserver?.disconnect();
      classObserver = null;
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ loading });
}

/** 打开设计器（create / edit / copy / ai 四态）；页面持 ref 直接调用，不再走 connectedComponent 双实例 */
function open(options: { create?: boolean; copy?: boolean; ai?: boolean; row?: any }) {
  mode.value = options?.ai
    ? 'ai'
    : options?.copy
      ? 'copy'
      : options?.create
        ? 'create'
        : 'edit';
  metaExpanded.value = mode.value !== 'edit';
  drawerApi.setData({
    create: !!options?.create,
    copy: !!options?.copy,
    ai: !!options?.ai,
    row: options?.row,
  });
  drawerApi.open();
}

defineExpose({ open });

function markCanvasDirty() {
  canvasDirty.value = true;
}

function currentTemplateJson(): string | null {
  try {
    // 注意：Vue 画布的 getTemplateJson() 返回对象（单页裸 TemplateData，多页 {version,pages}），
    // 与 react CE（字符串）不同——统一归一化成字符串再进 payload
    const raw = canvasRef.value?.getTemplateJson();
    if (raw === null || raw === undefined) return null;
    return typeof raw === 'string' ? raw : JSON.stringify(raw);
  } catch {
    // 画布实例未就绪或序列化失败时返回 null
    return null;
  }
}

async function handlePreview() {
  const json = currentTemplateJson();
  if (!json) {
    notification.warning({ message: $t('page.printTemplate.designerNotReady') });
    return;
  }
  previewVisible.value = true;
  previewLoading.value = true;
  try {
    const result = await renderHtmlPages(
      JSON.parse(json),
      parseSample(sampleText.value),
      window.location.origin,
      browserCodeRenderer,
    );
    window.setTimeout(() => {
      const doc = previewFrameRef.value?.contentWindow?.document;
      if (doc) {
        doc.open();
        doc.write(DOMPurify.sanitize(result.html));
        doc.close();
      }
      previewLoading.value = false;
    }, 80);
  } catch (e) {
    previewLoading.value = false;
    notification.error({ message: (e as Error).message || $t('page.printTemplate.renderFailed') });
  }
}

function handlePreviewPrint() {
  previewFrameRef.value?.contentWindow?.print();
}

/** 内容区保存（不依赖框架 footer 接线）；成功后先清脏再关，触发 onBeforeClose 直通 */
const submitLoading = ref(false);

async function handleSave() {
  const validate = await baseFormApi.validate();
  if (!validate.valid) {
    return;
  }
  const json = currentTemplateJson();
  if (!json) {
    notification.warning({ message: $t('page.printTemplate.designerNotReady') });
    return;
  }

  submitLoading.value = true;
  try {
    const values = await baseFormApi.getValues();
    let redundant: any = {};
    try {
      const tpl = JSON.parse(json);
      redundant = { paperSize: tpl.paperSize, orientation: tpl.orientation };
    } catch {
      // 保底走表单值
    }
    const payloadValues: Record<string, any> = {
      ...values,
      payload: json,
      paperSize: redundant.paperSize || values.paperSize,
      orientation: redundant.orientation || values.orientation,
      resourceKey: values.resourceKey || '',
    };

    if (mode.value === 'edit' && data.value?.row?.id) {
      await updateTemplate({ id: data.value.row.id, values: payloadValues });
      notification.success({ message: $t('ui.notification.update_success') });
    } else {
      await createTemplate({ data: { ...payloadValues, isBuiltIn: false } as any });
      notification.success({ message: $t('ui.notification.create_success') });
    }
    closeGuard.markClean();
    canvasDirty.value = false;
    emit('success');
    drawerApi.close();
  } catch (error) {
    console.error('save print template failed:', error);
    notification.error({
      message:
        mode.value === 'edit'
          ? $t('ui.notification.update_failed')
          : $t('ui.notification.create_failed'),
    });
  } finally {
    submitLoading.value = false;
  }
}
</script>

<template>
  <Drawer :title="getTitle">
    <div class="flex min-h-0 flex-1 min-w-0 max-w-full flex-col gap-2.5 overflow-x-hidden">
      <!-- 顶部单行摘要条（编辑态默认折叠表单，释放画布高度） -->
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-slate-200 bg-slate-50/70 px-3.5 py-2 dark:border-[#263349] dark:bg-[#161f30]/70">
        <div class="flex min-w-0 flex-wrap items-center gap-2 text-xs">
          <span class="truncate text-sm font-medium text-slate-800 dark:text-slate-100">
            {{ metaSummary.name || getTitle }}
          </span>
          <span
            v-if="metaSummary.code"
            class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-600 dark:text-slate-300"
          >
            {{ metaSummary.code }}
          </span>
          <span
            v-if="metaSummary.paperSize"
            class="rounded bg-blue-500/10 px-1.5 py-0.5 font-mono text-xs text-blue-600 dark:text-blue-400"
          >
            {{ metaSummary.paperSize }} ·
            {{
              metaSummary.orientation === 'landscape'
                ? $t('page.printTemplate.landscape')
                : $t('page.printTemplate.portrait')
            }}
          </span>
          <span
            v-if="metaSummary.resourceKey"
            class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-500 dark:text-slate-400"
          >
            {{ metaSummary.resourceKey }}
          </span>
          <Tag
            v-if="metaSummary.isEnabled !== undefined"
            :color="metaSummary.isEnabled ? 'success' : 'default'"
            class="!m-0 text-[11px]"
          >
            {{
              metaSummary.isEnabled
                ? $t('page.printTemplate.enabledTag')
                : $t('page.printTemplate.disabledTag')
            }}
          </Tag>
        </div>
        <Button
          size="small"
          class="inline-flex items-center gap-1"
          @click="metaExpanded = !metaExpanded"
        >
          <template #icon>
            <Settings class="size-3.5" />
          </template>
          <span>{{ metaExpanded ? $t('page.printTemplate.collapseSettings') : $t('page.printTemplate.templateSettings') }}</span>
          <ChevronUp v-if="metaExpanded" class="ml-0.5 size-3" />
          <ChevronDown v-else class="ml-0.5 size-3" />
        </Button>
      </div>

      <!-- 可折叠元信息表单（保持挂载，确保收起时仍可校验与取值） -->
      <div
        v-show="metaExpanded"
        class="rounded-lg border border-slate-200 bg-slate-50/50 px-4 pt-3 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <BaseForm />
      </div>

      <div class="flex items-center gap-2">
        <Button @click="handlePreview">{{ $t('page.printTemplate.preview') }}</Button>
        <Button type="primary" :loading="submitLoading" @click="handleSave">
          {{ $t('common.save') }}
        </Button>
      </div>
      <div
        class="min-h-[420px] flex-1 overflow-hidden rounded-lg border border-slate-200 dark:border-[#263349]"
        @pointerdown.capture="markCanvasDirty"
        @keydown.capture="markCanvasDirty"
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

    <!-- 打印预览：放在 Drawer 内部保持单根（vben connectedComponent 对多根组件的绑定会错乱） -->
    <Modal v-model:open="previewVisible" :title="$t('page.printTemplate.previewTitle')" width="82%">
      <div class="preview-body">
        <div v-if="previewLoading" class="preview-loading">{{ $t('page.printTemplate.rendering') }}</div>
        <iframe ref="previewFrameRef" title="print-preview" class="preview-frame" />
      </div>
      <template #footer>
        <Button @click="previewVisible = false">{{ $t('common.close') }}</Button>
        <Button type="primary" @click="handlePreviewPrint">
          {{ $t('page.printTemplate.print') }}
        </Button>
      </template>
    </Modal>
  </Drawer>
</template>

<style scoped>
.preview-body {
  height: 68vh;
  /* 同 PrintTemplatePrint：预览底走 --background-deep，暗色跟随 */
  background: hsl(var(--background-deep));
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
