<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { createIconifyIcon } from '@vben/icons';
import { $t } from '@vben/locales';

import { Checkbox, Modal, notification } from 'ant-design-vue';

import { Editor, EditorType } from '#/adapter/component/Editor';
import { useVbenForm } from '#/adapter/form';
import {
  fetchHookPoints,
  scriptLanguageList,
  useCreateScript,
  useUpdateScript,
} from '#/api';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';

const FormatIcon = createIconifyIcon('lucide:wand-2');

const { mutateAsync: createScript } = useCreateScript();
const { mutateAsync: updateScript } = useUpdateScript();

const data = ref();
const source = ref('');
const language = ref<'JAVASCRIPT' | 'LUA'>('LUA');
const critical = ref(false);

// 内置骨架与 pristine 判定：源码为空或仍等于骨架时，切语言才自动换骨架
const DEFAULT_LUA_SOURCE = `local log = require "kratos_logger"

function execute()
    local ctx = __get_ctx()
    -- ctx.set("key", value)
    return true
end
`;

const DEFAULT_JS_SOURCE = `function execute() {
    var ctx = __get_ctx();
    // ctx.set("key", value);
    return true;
}
`;

const skeletonFor = (lang: 'JAVASCRIPT' | 'LUA') =>
  lang === 'LUA' ? DEFAULT_LUA_SOURCE : DEFAULT_JS_SOURCE;

const isPristineSource = (src: string) =>
  !src.trim() || src === DEFAULT_LUA_SOURCE || src === DEFAULT_JS_SOURCE;

/** 轻量代码换行与缩进格式化（零依赖，支持 Lua 与 JavaScript 单行展开） */
function formatScriptSource(src: string, lang: 'JAVASCRIPT' | 'LUA'): string {
  const indentUnit = '    ';
  let normalized = src.replaceAll('\r\n', '\n').trim();
  if (!normalized) return '';

  if (lang === 'LUA') {
    normalized = normalized
      .split('\n')
      .map((line) => {
        const trimmed = line.trim();
        if (!trimmed || trimmed.startsWith('--')) return trimmed;
        return trimmed
          .replace(/(\bfunction\b[^(]*\([^)]*\))\s+(?!\n|$)/g, '$1\n')
          .replace(/(\bthen|\bdo)\s+(?!\n|$)/g, '$1\n')
          .replace(/\s+(\belse\b|\belseif\b|\bend\b|\buntil\b)/g, '\n$1');
      })
      .join('\n');

    const lines = normalized.split('\n');
    let level = 0;
    const result = lines.map((rawLine) => {
      const trimmed = rawLine.trim();
      if (!trimmed) return '';
      const code = trimmed.replace(/--.*$/, '').trim();
      const startsCloser = /^(end|until|else|elseif)\b/.test(code);
      if (startsCloser) {
        level = Math.max(0, level - 1);
      }
      const out = `${indentUnit.repeat(level)}${trimmed}`;
      const opens = (code.match(/\b(function|then|do|repeat)\b/g) || []).length;
      const closes = (code.match(/\b(end|until)\b/g) || []).length;
      if (startsCloser && /^(else|elseif)\b/.test(code)) {
        level += 1;
      } else if (startsCloser) {
        level += Math.max(0, opens - Math.max(0, closes - 1));
      } else {
        level = Math.max(0, level + opens - closes);
      }
      return out;
    });
    return `${result.join('\n').replace(/\n{3,}/g, '\n\n').replace(/\n+$/, '')}\n`;
  }

  // JavaScript：扫描字符展开 { / } / ;（安全跳过字符串与注释）
  let expanded = '';
  let inStr: null | string = null;
  let inLineComment = false;
  let inBlockComment = false;
  let parenDepth = 0;
  for (let i = 0; i < normalized.length; i++) {
    const ch = normalized[i];
    const next = normalized[i + 1];

    if (inLineComment) {
      expanded += ch;
      if (ch === '\n') inLineComment = false;
      continue;
    }
    if (inBlockComment) {
      expanded += ch;
      if (ch === '*' && next === '/') {
        expanded += '/';
        i++;
        inBlockComment = false;
      }
      continue;
    }
    if (inStr) {
      expanded += ch;
      if (ch === '\\' && next !== undefined) {
        expanded += next;
        i++;
      } else if (ch === inStr) {
        inStr = null;
      }
      continue;
    }

    if (ch === '/' && next === '/') {
      inLineComment = true;
      expanded += '//';
      i++;
      continue;
    }
    if (ch === '/' && next === '*') {
      inBlockComment = true;
      expanded += '/*';
      i++;
      continue;
    }
    if (ch === '"' || ch === "'" || ch === '`') {
      inStr = ch;
      expanded += ch;
      continue;
    }
    if (ch === '(') {
      parenDepth++;
      expanded += ch;
      continue;
    }
    if (ch === ')') {
      parenDepth = Math.max(0, parenDepth - 1);
      expanded += ch;
      continue;
    }

    if (ch === '{') {
      expanded += '{\n';
    } else if (ch === '}') {
      if (expanded.length > 0 && !expanded.endsWith('\n')) {
        expanded += '\n';
      }
      expanded += '}\n';
    } else if (ch === ';' && parenDepth === 0) {
      expanded += ';\n';
    } else {
      expanded += ch;
    }
  }

  const lines = expanded.split('\n');
  let level = 0;
  const result = lines.map((rawLine) => {
    const trimmed = rawLine.trim();
    if (!trimmed) return '';
    const code = trimmed
      .replace(/\/\/.*$/, '')
      .replace(/(["'`])(?:\\.|(?!\1).)*\1/g, '');
    const startsClose = /^[}\])]/.test(code);
    if (startsClose) {
      level = Math.max(0, level - 1);
    }
    const out = `${indentUnit.repeat(level)}${trimmed}`;
    const opens = (code.match(/\{/g) || []).length;
    const closes = (code.match(/\}/g) || []).length;
    level = startsClose
      ? Math.max(0, level + opens - Math.max(0, closes - 1))
      : Math.max(0, level + opens - closes);
    return out;
  });
  return `${result.join('\n').replace(/\n{3,}/g, '\n\n').replace(/\n+$/, '')}\n`;
}

function handleFormatSource() {
  if (!source.value.trim()) return;
  source.value = formatScriptSource(source.value, language.value);
  notification.success({ message: $t('page.script.formatted') });
}

const hookPointOptions = ref<Array<{ label: string; value: string }>>([]);

async function loadHookPointOptions() {
  try {
    const res = await fetchHookPoints();
    hookPointOptions.value = (res.items ?? []).map((hp) => ({
      value: hp.name ?? '',
      label: hp.description ? `${hp.name}（${hp.description}）` : (hp.name ?? ''),
    }));
  } catch (error) {
    console.error('加载钩子点失败', error);
    hookPointOptions.value = [];
  }
}

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.script.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.script.moduleName') }),
);

function syncLanguageHelp(lang: 'JAVASCRIPT' | 'LUA') {
  baseFormApi.updateSchema([
    {
      fieldName: 'language',
      help:
        lang === 'LUA'
          ? $t('page.script.languageLuaTip')
          : $t('page.script.languageJavascriptTip'),
    },
  ]);
}

const [BaseForm, baseFormApi] = useVbenForm({
  layout: 'vertical',
  showDefaultActions: false,
  wrapperClass: 'grid-cols-1 md:grid-cols-2 gap-x-4',
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  // 语言切换拦截：pristine 换骨架；已有真实代码弹确认，取消则回退
  handleValuesChange: (values: Record<string, any>) => {
    if (!('language' in values)) return;
    const next = values.language as 'JAVASCRIPT' | 'LUA';
    if (!next || next === language.value) return;

    if (isPristineSource(source.value)) {
      language.value = next;
      source.value = skeletonFor(next);
      syncLanguageHelp(next);
      return;
    }

    const prev = language.value;
    Modal.confirm({
      title: $t('page.script.switchLanguageTitle'),
      content: $t('page.script.switchLanguageConfirm'),
      okText: $t('ui.button.ok'),
      cancelText: $t('ui.button.cancel'),
      onOk: () => {
        language.value = next;
        syncLanguageHelp(next);
      },
      onCancel: () => {
        baseFormApi.setValues({ language: prev });
      },
    });
  },
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.script.name'),
      componentProps: {
        placeholder: $t('page.script.namePlaceholder'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'RadioGroup',
      fieldName: 'language',
      label: $t('page.script.language'),
      defaultValue: 'LUA',
      rules: 'selectRequired',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        options: scriptLanguageList,
      },
      help: $t('page.script.languageLuaTip'),
    },
    {
      component: 'AutoComplete',
      fieldName: 'hookPoint',
      label: $t('page.script.hookPoint'),
      help: $t('page.script.hookPointPlaceholder'),
      componentProps: {
        options: hookPointOptions,
        class: 'w-full font-mono',
      },
    },
    {
      component: 'InputNumber',
      fieldName: 'priority',
      label: $t('page.script.priority'),
      defaultValue: 0,
      componentProps: {
        precision: 0,
        placeholder: $t('page.script.priorityPlaceholder'),
        class: 'w-full',
      },
    },
    {
      component: 'Textarea',
      fieldName: 'description',
      label: $t('page.script.description'),
      formItemClass: 'md:col-span-2',
      componentProps: {
        placeholder: $t('page.script.descriptionPlaceholder'),
        allowClear: true,
        rows: 2,
      },
    },
  ],
});

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）；
// 脚本编辑器内容/语言/关键脚本标记在表单外，经 getExtra 纳入脏判定
const closeGuard = useFormCloseGuard(baseFormApi, () => ({
  language: language.value,
  source: source.value,
  critical: critical.value,
}));

const [Drawer, drawerApi] = useVbenDrawer({
  onBeforeClose: () => closeGuard.onBeforeClose(),
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }

    if (!source.value.trim()) {
      notification.error({ message: $t('page.script.requiredSource') });
      return;
    }

    setLoading(true);

    const values = {
      ...(await baseFormApi.getValues()),
      critical: critical.value,
      source: source.value,
    };

    try {
      await (data.value?.create
        ? createScript(values)
        : updateScript({ id: data.value.row.id, values }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      closeGuard.markClean();
      drawerApi.close();
    } catch (error) {
      console.error('Failed to save script:', error);
      notification.error({
        message: data.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      setLoading(false);
    }
  },

  async onOpenChange(isOpen) {
    if (isOpen) {
      data.value = drawerApi.getData<Record<string, any>>();
      loadHookPointOptions();

      const row = data.value?.row;
      const nextLang = (row?.language ?? 'LUA') as 'JAVASCRIPT' | 'LUA';
      baseFormApi.setValues(
        row
          ? {
              name: row.name ?? '',
              language: nextLang,
              hookPoint: row.hookPoint ?? '',
              priority: row.priority ?? 0,
              description: row.description ?? '',
            }
          : {
              name: '',
              language: 'LUA',
              hookPoint: '',
              priority: 0,
              description: '',
            },
      );
      language.value = nextLang;
      syncLanguageHelp(nextLang);
      source.value = row?.source ?? skeletonFor('LUA');
      critical.value = !!row?.critical;
      // 脚本编辑器内容/语言/关键脚本标记在表单外，一并纳入脏判定
      await closeGuard.syncBaseline();

      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ loading });
}
</script>

<template>
  <Drawer :title="getTitle" class="w-[820px]">
    <div class="space-y-4">
      <!-- 基本信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
      >
        <BaseForm />
        <div
          class="mt-2 rounded-md border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]"
        >
          <Checkbox v-model:checked="critical">
            <span class="font-medium">{{ $t('page.script.critical') }}</span>
          </Checkbox>
          <div class="mt-1 pl-6 text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.script.criticalTip') }}
          </div>
        </div>
      </div>

      <!-- 脚本源码 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
      >
        <div class="mb-2 flex items-center justify-between">
          <label class="text-sm font-medium text-foreground">
            <span class="text-red-500">* </span>{{ $t('page.script.source') }}
          </label>
          <div class="flex items-center gap-2">
            <a-button
              type="link"
              size="small"
              class="!h-auto !p-0 text-xs"
              :disabled="!source.trim()"
              @click="handleFormatSource"
            >
              <template #icon>
                <FormatIcon class="size-3.5" />
              </template>
              {{ $t('page.script.format') }}
            </a-button>
            <a-tag
              :color="language === 'LUA' ? 'blue' : 'purple'"
              class="!m-0 font-mono text-xs"
            >
              {{ language === 'LUA' ? 'Lua' : 'JavaScript' }}
            </a-tag>
          </div>
        </div>
        <div
          class="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
        >
          <Editor
            :key="language"
            v-model="source"
            :editor-type="EditorType.CODE"
            :height="400"
            :code-options="{
              language: language === 'LUA' ? 'lua' : 'javascript',
              tabSize: 4,
              autoDetectLanguage: false,
            }"
          />
        </div>
      </div>
    </div>
  </Drawer>
</template>
