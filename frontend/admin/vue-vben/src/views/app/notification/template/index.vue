<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type {
  notificationservicev1_NotificationTemplate as NotificationTemplate,
} from '#/api';

import { computed, h, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import {
  LucideCheck,
  LucideCopy,
  LucideEye,
  LucideFilePenLine,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';
import { $t } from '@vben/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';

import { Alert, message, notification, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  fetchListNotificationTemplates,
  NOTIFICATION_TEMPLATE_UPDATE_MASK,
  PaginationQuery,
  useCreateNotificationTemplate,
  useDeleteNotificationTemplate,
  useRenderNotificationTemplate,
  useUpdateNotificationTemplate,
} from '#/api';
import JsonHighlight from '#/views/app/system/task/json-highlight.vue';

/**
 * 通知模板管理（可复用的标题/正文占位模板，{{var}} 占位符）。
 *
 * 发送方以 template_code 引用（SendDirect 的 templateCode/templateVars），
 * 渲染发生在落台账之前。「预览」用给的变量集走服务端 Render，
 * 看到的字节即发送字节。建后 code 不可改（引用锚，改码等于让引用悬空）。
 */

const { mutateAsync: createTemplate } = useCreateNotificationTemplate();
const { mutateAsync: updateTemplate } = useUpdateNotificationTemplate();
const { mutateAsync: deleteTemplate } = useDeleteNotificationTemplate();
const { mutateAsync: renderTemplate } = useRenderNotificationTemplate();

/** 从标题+正文模板中提取去重后的 {{var}} 变量名 */
function extractTemplateVars(...texts: (string | undefined)[]): string[] {
  const seen = new Set<string>();
  const vars: string[] = [];
  for (const text of texts) {
    if (!text) continue;
    const matches = text.matchAll(/\{\{\s*([^}\s]+)\s*\}\}/g);
    for (const m of matches) {
      const name = m[1];
      if (name && !seen.has(name)) {
        seen.add(name);
        vars.push(name);
      }
    }
  }
  return vars;
}

/** 零 XSS 模板变量拆段，供模板声明式渲染蓝色等宽 pill */
function splitTemplateVars(text?: string): Array<{ isVar: boolean; text: string }> {
  if (!text) return [];
  return text.split(/(\{\{[^}]+\}\})/g).filter(Boolean).map((part) => ({
    isVar: part.startsWith('{{') && part.endsWith('}}'),
    text: part,
  }));
}

const formOptions = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.notificationTemplate.name'),
      componentProps: { placeholder: $t('ui.placeholder.input'), allowClear: true },
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.notificationTemplate.code'),
      componentProps: { placeholder: $t('ui.placeholder.input'), allowClear: true },
    },
    {
      component: 'Input',
      fieldName: 'titleTemplate',
      label: $t('page.notificationTemplate.titleTemplate'),
      componentProps: { placeholder: $t('ui.placeholder.input'), allowClear: true },
    },
    {
      component: 'Select',
      fieldName: 'isEnabled',
      label: $t('page.notificationTemplate.isEnabled'),
      componentProps: {
        allowClear: true,
        options: [
          { label: $t('page.notificationTemplate.enabledOn'), value: true },
          { label: $t('page.notificationTemplate.enabledOff'), value: false },
        ],
        placeholder: $t('ui.placeholder.select'),
      },
    },
  ],
};

const gridOptions: VxeGridProps<NotificationTemplate> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: { isHover: true, keyField: 'id' },
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const values = (formValues ?? {}) as Record<string, any>;
        return fetchListNotificationTemplates(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues: {
              code: values.code,
              name: values.name,
              titleTemplate: values.titleTemplate,
              isEnabled: values.isEnabled,
            },
          }),
        );
      },
    },
  },
  columns: [
    { title: $t('page.notificationTemplate.name'), field: 'name', minWidth: 150 },
    {
      title: $t('page.notificationTemplate.code'),
      field: 'code',
      slots: { default: 'code' },
      width: 190,
    },
    {
      title: $t('page.notificationTemplate.titleTemplate'),
      field: 'titleTemplate',
      minWidth: 220,
      slots: { default: 'titleTemplate' },
      showOverflow: 'tooltip',
    },
    {
      title: $t('page.notificationTemplate.contentTemplate'),
      field: 'contentTemplate',
      minWidth: 280,
      slots: { default: 'contentTemplate' },
      showOverflow: 'tooltip',
    },
    {
      title: $t('page.notificationTemplate.isEnabled'),
      field: 'isEnabled',
      slots: { default: 'isEnabled' },
      width: 90,
    },
    {
      title: $t('page.notificationTemplate.updatedAt'),
      field: 'updatedAt',
      slots: { default: 'updatedAt' },
      width: 168,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 250,
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

// ============ 复制编码 ============
const copiedCodeKey = ref<string>();
let copiedTimer: ReturnType<typeof setTimeout> | undefined;

async function copyCode(key: string | undefined, code: string) {
  try {
    await navigator.clipboard.writeText(code);
    copiedCodeKey.value = key;
    if (copiedTimer) clearTimeout(copiedTimer);
    copiedTimer = setTimeout(() => {
      if (copiedCodeKey.value === key) copiedCodeKey.value = undefined;
    }, 1500);
  } catch (error) {
    console.error('[notification-template] copy code failed', error);
  }
}

// ============ 创建/编辑 ============
const editOpen = ref(false);
const editMode = ref<'create' | 'edit'>('create');
const editSaving = ref(false);
const editingId = ref<string>();

const form = reactive({
  code: '',
  contentTemplate: '',
  isEnabled: true,
  name: '',
  remark: '',
  titleTemplate: '',
});

function resetForm() {
  form.name = '';
  form.code = '';
  form.titleTemplate = '';
  form.contentTemplate = '';
  form.isEnabled = true;
  form.remark = '';
}

function openCreate() {
  editMode.value = 'create';
  editingId.value = undefined;
  resetForm();
  editOpen.value = true;
}

function openEdit(row: NotificationTemplate) {
  editMode.value = 'edit';
  editingId.value = row.id;
  form.name = row.name || '';
  form.code = row.code || '';
  form.titleTemplate = row.titleTemplate || '';
  form.contentTemplate = row.contentTemplate || '';
  form.isEnabled = !!row.isEnabled;
  form.remark = row.remark || '';
  editOpen.value = true;
}

async function handleSave() {
  if (!form.name) {
    message.error($t('page.notificationTemplate.requiredName'));
    return;
  }
  if (!form.code) {
    message.error($t('page.notificationTemplate.requiredCode'));
    return;
  }
  if (!form.titleTemplate) {
    message.error($t('page.notificationTemplate.requiredTitleTemplate'));
    return;
  }
  if (!form.contentTemplate) {
    message.error($t('page.notificationTemplate.requiredContentTemplate'));
    return;
  }

  editSaving.value = true;
  try {
    // CRUD 的请求体必须包 data；掩码固定列（NOTIFICATION_TEMPLATE_UPDATE_MASK），code 不在其中
    const data = {
      code: form.code,
      contentTemplate: form.contentTemplate,
      isEnabled: form.isEnabled,
      name: form.name,
      remark: form.remark,
      titleTemplate: form.titleTemplate,
    };
    if (editMode.value === 'create') {
      await createTemplate({ data });
      message.success($t('page.notificationTemplate.createSuccess'));
    } else if (editingId.value) {
      await updateTemplate({
        data,
        id: editingId.value,
        updateMask: NOTIFICATION_TEMPLATE_UPDATE_MASK,
      });
      message.success($t('page.notificationTemplate.updateSuccess'));
    }
    editOpen.value = false;
    await gridApi.reload();
  } catch (error: any) {
    console.error('[notification-template] save failed', error);
    message.error(error?.message || $t('page.notificationTemplate.saveFailed'));
  } finally {
    editSaving.value = false;
  }
}

// ============ 删除 ============
async function handleDelete(row: NotificationTemplate) {
  try {
    await deleteTemplate({ id: row.id });
    notification.success({ message: $t('page.notificationTemplate.deleteSuccess') });
    await gridApi.reload();
  } catch (error: any) {
    console.error('[notification-template] delete failed', error);
    notification.error({
      message: error?.message || $t('page.notificationTemplate.deleteFailed'),
    });
  }
}

// ============ 试渲染 ============
const renderOpen = ref(false);
const renderSaving = ref(false);
const renderRow = ref<NotificationTemplate>();
const varsJson = ref('');
const renderResult = ref<{ content?: string; title?: string }>();

const renderVars = computed(() =>
  renderRow.value
    ? extractTemplateVars(renderRow.value.titleTemplate, renderRow.value.contentTemplate)
    : [],
);

function openRender(row: NotificationTemplate) {
  renderRow.value = row;
  const vars = extractTemplateVars(row.titleTemplate, row.contentTemplate);
  varsJson.value = vars.length > 0
    ? JSON.stringify(Object.fromEntries(vars.map((k) => [k, ''])), null, 2)
    : '{}';
  renderResult.value = undefined;
  renderOpen.value = true;
}

/* 操作列描述符：编辑/预览/删除三钮全行内，删除 Popconfirm 确认 */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('page.notificationTemplate.shortEdit'),
      icon: h(LucideFilePenLine),
      onClick: openEdit,
    },
    {
      key: 'render',
      label: $t('page.notificationTemplate.render'),
      icon: h(LucideEye),
      onClick: openRender,
    },
    {
      key: 'delete',
      label: $t('page.notificationTemplate.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: { title: $t('page.notificationTemplate.deleteConfirm') },
      onClick: handleDelete,
    },
  ];
}

async function handleRender() {
  const id = renderRow.value?.id;
  if (!id) return;

  let variables: Record<string, string> = {};
  const raw = (varsJson.value || '').trim();
  if (raw) {
    try {
      variables = JSON.parse(raw);
    } catch (error: any) {
      console.error('[notification-template] parse vars json failed', error);
      message.error($t('page.notificationTemplate.varsJsonInvalid'));
      return;
    }
  }

  renderSaving.value = true;
  try {
    // body:"*" 自定义路由，请求体扁平：包一层 { data } 会被 protojson 当未知字段丢掉
    const resp = await renderTemplate({ id, variables });
    // 结果就地展示，弹窗保持打开，用户看完手动关闭
    renderResult.value = { content: resp.content ?? '', title: resp.title ?? '' };
  } catch (error: any) {
    console.error('[notification-template] render failed', error);
    message.error(error?.message || $t('page.notificationTemplate.renderFailed'));
  } finally {
    renderSaving.value = false;
  }
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.notification.templates')">
      <template #toolbar-tools>
        <a-button type="primary" class="mr-2 whitespace-nowrap" @click="openCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </a-button>
      </template>
      <template #code="{ row }">
        <div v-if="row.code" class="inline-flex max-w-full items-center gap-1">
          <span
            class="inline-block max-w-[145px] truncate rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
            :title="row.code"
          >
            {{ row.code }}
          </span>
          <button
            type="button"
            class="inline-flex shrink-0 cursor-pointer items-center rounded p-0.5 text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-200"
            :aria-label="row.code"
            @click.stop="copyCode(row.id, row.code)"
          >
            <LucideCheck v-if="copiedCodeKey === row.id" class="size-3.5 text-emerald-500" />
            <LucideCopy v-else class="size-3.5" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #titleTemplate="{ row }">
        <span v-if="row.titleTemplate" class="block truncate text-xs" :title="row.titleTemplate">
          <template v-for="(part, idx) in splitTemplateVars(row.titleTemplate)" :key="idx">
            <span
              v-if="part.isVar"
              class="mx-0.5 inline-block rounded bg-blue-500/15 px-1 py-0 font-mono text-[11px] leading-[18px] text-blue-600 dark:text-blue-300"
            >{{ part.text }}</span>
            <span v-else>{{ part.text }}</span>
          </template>
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #contentTemplate="{ row }">
        <span v-if="row.contentTemplate" class="block truncate text-xs" :title="row.contentTemplate">
          <template v-for="(part, idx) in splitTemplateVars(row.contentTemplate)" :key="idx">
            <span
              v-if="part.isVar"
              class="mx-0.5 inline-block rounded bg-blue-500/15 px-1 py-0 font-mono text-[11px] leading-[18px] text-blue-600 dark:text-blue-300"
            >{{ part.text }}</span>
            <span v-else>{{ part.text }}</span>
          </template>
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #isEnabled="{ row }">
        <Tag v-if="row.isEnabled" color="success" class="m-0">
          {{ $t('page.notificationTemplate.enabledOn') }}
        </Tag>
        <Tag v-else class="m-0">
          {{ $t('page.notificationTemplate.enabledOff') }}
        </Tag>
      </template>
      <template #updatedAt="{ row }">
        <span v-if="row.updatedAt" class="font-mono text-xs tabular-nums">
          {{ row.updatedAt }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>

    <!-- 创建/编辑 -->
    <a-drawer
      v-model:open="editOpen"
      :title="
        editMode === 'create'
          ? $t('page.notificationTemplate.create')
          : $t('page.notificationTemplate.edit')
      "
      destroy-on-close
      :width="680"
    >
      <a-form layout="vertical">
        <Alert type="info" show-icon class="mb-3 py-2">
          <template #message>
            <span class="text-xs font-medium">{{ $t('page.notificationTemplate.txCodeHintTitle') }}</span>
          </template>
          <template #description>
            <span class="text-xs leading-relaxed opacity-85">{{ $t('page.notificationTemplate.txCodeHint') }}</span>
          </template>
        </Alert>

        <div class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {{ $t('page.notificationTemplate.sectionBasic') }}
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <a-form-item :label="$t('page.notificationTemplate.name')" required>
              <a-input
                v-model:value="form.name"
                :maxlength="100"
                :placeholder="$t('ui.placeholder.input')"
              />
            </a-form-item>
            <a-form-item
              :label="$t('page.notificationTemplate.code')"
              :tooltip="$t('page.notificationTemplate.codeHint')"
              required
            >
              <!-- 编辑态禁改：它是发送方的引用锚，改码等于让所有引用悬空 -->
              <a-input
                v-model:value="form.code"
                :disabled="editMode === 'edit'"
                :maxlength="64"
                class="font-mono"
                :placeholder="$t('page.notificationTemplate.codePattern')"
              />
            </a-form-item>
          </div>
        </div>

        <div class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {{ $t('page.notificationTemplate.sectionContent') }}
          </div>
          <a-form-item :label="$t('page.notificationTemplate.titleTemplate')" required>
            <a-input
              v-model:value="form.titleTemplate"
              :maxlength="500"
              :placeholder="$t('page.notificationTemplate.titleTemplatePlaceholder')"
            />
          </a-form-item>
          <a-form-item :label="$t('page.notificationTemplate.contentTemplate')" required>
            <a-textarea
              v-model:value="form.contentTemplate"
              :auto-size="{ minRows: 5, maxRows: 12 }"
              :maxlength="20000"
              show-count
              style="resize: none"
              :placeholder="$t('page.notificationTemplate.contentTemplatePlaceholder')"
            />
          </a-form-item>
        </div>

        <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {{ $t('page.notificationTemplate.sectionStatus') }}
          </div>
          <a-form-item :label="$t('page.notificationTemplate.isEnabled')">
            <a-switch v-model:checked="form.isEnabled" />
          </a-form-item>
          <a-form-item :label="$t('page.notificationTemplate.remark')">
            <a-textarea
              v-model:value="form.remark"
              :auto-size="{ minRows: 2, maxRows: 4 }"
              style="resize: none"
            />
          </a-form-item>
        </div>
      </a-form>
      <template #footer>
        <a-space style="display: flex; justify-content: flex-end">
          <a-button @click="editOpen = false">{{ $t('ui.button.cancel') }}</a-button>
          <a-button type="primary" :loading="editSaving" @click="handleSave">
            {{ $t('ui.button.ok') }}
          </a-button>
        </a-space>
      </template>
    </a-drawer>

    <!-- 试渲染 -->
    <a-modal
      v-model:open="renderOpen"
      :title="
        $t('page.notificationTemplate.renderTitle', { name: renderRow?.name ?? '' })
      "
      :confirm-loading="renderSaving"
      :ok-text="$t('page.notificationTemplate.renderSubmit')"
      :width="580"
      destroy-on-close
      @ok="handleRender"
    >
      <div v-if="renderVars.length > 0" class="mb-3 flex flex-wrap items-center gap-1.5">
        <span
          v-for="v in renderVars"
          :key="v"
          class="rounded bg-blue-500/15 px-1.5 py-0.5 font-mono text-[11px] text-blue-600 dark:text-blue-300"
        >
          {{ `\{\{${v}\}\}` }}
        </span>
      </div>
      <a-form layout="vertical">
        <a-form-item
          :label="$t('page.notificationTemplate.varsJson')"
          class="mb-2"
        >
          <a-textarea
            v-model:value="varsJson"
            :auto-size="{ minRows: 4, maxRows: 10 }"
            class="font-mono text-xs"
            style="resize: none"
            :placeholder="$t('page.notificationTemplate.varsJsonPlaceholder')"
          />
          <template #extra>
            <span class="text-xs">{{ $t('page.notificationTemplate.varsJsonHint') }}</span>
          </template>
        </a-form-item>
      </a-form>
      <div
        v-if="varsJson.trim()"
        class="mb-2 rounded-lg border border-slate-200 bg-slate-50/70 p-2.5 dark:border-[#243247] dark:bg-[#0f172a]/70"
      >
        <JsonHighlight
          :value="varsJson"
          class-name="m-0 max-h-40 overflow-auto whitespace-pre-wrap break-all font-mono text-xs leading-relaxed"
        />
      </div>
      <div
        v-if="renderResult"
        class="mt-3 rounded-lg border border-slate-200 bg-slate-50/70 p-3 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div class="mb-2">
          <div class="mb-0.5 text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.notificationTemplate.renderedTitle') }}
          </div>
          <div class="text-sm font-medium">{{ renderResult.title }}</div>
        </div>
        <div>
          <div class="mb-0.5 text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.notificationTemplate.renderedContent') }}
          </div>
          <pre
            class="m-0 max-h-60 overflow-auto whitespace-pre-wrap rounded border border-slate-200/70 bg-white/60 p-2 text-xs dark:border-[#243247] dark:bg-[#0b1220]"
          >{{ renderResult.content ?? '' }}</pre>
        </div>
      </div>
    </a-modal>
  </Page>
</template>
