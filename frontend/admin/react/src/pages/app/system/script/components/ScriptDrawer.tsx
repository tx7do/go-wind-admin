import { useEffect, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormTextArea,
  ProFormRadio,
  ProFormItem,
  ProFormCheckbox,
} from '@ant-design/pro-components';
import { App, AutoComplete, Button, Tag } from 'antd';
import { FormatPainterOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { scriptservicev1_Script as Script } from '@/api/generated/admin/service/v1';
import { useCreateScript, useUpdateScript, useListHookPoints } from '@/api/hooks/script';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { Editor, EditorType } from '@/components/common/Editor';

interface ScriptDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Script;
  onClose: () => void;
  onSuccess: () => void;
}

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

/** 源码是否仍为「未编辑」状态（空或恰好等于内置骨架）——切语言时才允许自动换骨架 */
const isPristineSource = (src: string) =>
  !src.trim() || src === DEFAULT_LUA_SOURCE || src === DEFAULT_JS_SOURCE;

const skeletonFor = (lang: 'LUA' | 'JAVASCRIPT') =>
  lang === 'LUA' ? DEFAULT_LUA_SOURCE : DEFAULT_JS_SOURCE;

/** 轻量代码换行与缩进格式化（零依赖，支持 Lua 与 JavaScript 单行展开） */
const formatScriptSource = (src: string, lang: 'LUA' | 'JAVASCRIPT'): string => {
  const indentUnit = '    ';
  let normalized = src.replace(/\r\n/g, '\n').trim();
  if (!normalized) return '';

  if (lang === 'LUA') {
    // 展开单行 function/then/do/end 结构（跳过引号内字符串与注释）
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
  let inStr: string | null = null;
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
    if (startsClose) {
      level = Math.max(0, level + opens - Math.max(0, closes - 1));
    } else {
      level = Math.max(0, level + opens - closes);
    }
    return out;
  });
  return `${result.join('\n').replace(/\n{3,}/g, '\n\n').replace(/\n+$/, '')}\n`;
};

/**
 * 脚本编辑/创建抽屉组件
 */
const ScriptDrawer: React.FC<ScriptDrawerProps> = ({ open, mode, data, onClose, onSuccess }) => {
  const { t } = useTranslation('script');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message, modal } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [source, setSource] = useState('');
  const [language, setLanguage] = useState<'LUA' | 'JAVASCRIPT'>('LUA');

  // 钩子点下拉（允许自由输入）
  const hookPointsQuery = useListHookPoints({ enabled: open });
  const hookPointOptions = (hookPointsQuery.data?.items || []).map((hp) => ({
    label: hp.description ? `${hp.name}（${hp.description}）` : hp.name,
    value: hp.name || '',
  }));

  // 编辑模式填充表单
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      setTimeout(() => {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          language: data.language || 'LUA',
          hookPoint: data.hookPoint || '',
          priority: data.priority ?? 0,
          description: data.description || '',
          critical: !!data.critical,
        });
        setSource(data.source || '');
        setLanguage((data.language || 'LUA') as 'LUA' | 'JAVASCRIPT');
      }, 0);
    }
    if (open && mode === 'create') {
      setSource(DEFAULT_LUA_SOURCE);
      setLanguage('LUA');
    }
  }, [open, mode, data]);

  const createMutation = useCreateScript({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listScripts'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateScript({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listScripts'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const handleSubmit = async (values: any) => {
    if (!source.trim()) {
      message.error(t('requiredSource'));
      return;
    }
    setConfirmLoading(true);
    try {
      const payload: Record<string, any> = {
        ...values,
        source,
      };

      if (mode === 'create') {
        await createMutation.mutateAsync({ data: payload as any });
      } else if (data?.id) {
        await updateMutation.mutateAsync({ id: data.id, values: payload });
      }
    } finally {
      setConfirmLoading(false);
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onValuesChange={handleValuesChange}
      initialValues={{
        language: 'LUA',
        priority: 0,
        critical: false,
        isEnabled: true,
      }}
      onFinish={handleSubmit}
      submitter={{
        searchConfig: {
          submitText: t('common:button.submit'),
          resetText: t('common:button.cancel'),
        },
        submitButtonProps: {
          loading: confirmLoading || createMutation.isPending || updateMutation.isPending,
        },
        resetButtonProps: { onClick: guardClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 820 }}
      layout="vertical"
    >
      <div className="space-y-4">
        {/* 基本信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <div className="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ProFormText
              name="name"
              label={t('name')}
              placeholder={t('namePlaceholder')}
              rules={[
                { required: true, message: t('requiredName') },
                {
                  pattern: /^[A-Za-z][A-Za-z0-9_.-]*$/,
                  message: t('namePlaceholder'),
                },
              ]}
              fieldProps={{ allowClear: true }}
            />

            <ProFormRadio.Group
              name="language"
              label={t('language')}
              rules={[{ required: true }]}
              options={[
                { label: t('languageLua'), value: 'LUA' },
                { label: t('languageJavascript'), value: 'JAVASCRIPT' },
              ]}
              fieldProps={{
                optionType: 'button',
                buttonStyle: 'solid',
                onChange: (e: any) => {
                  const next = e.target.value as 'LUA' | 'JAVASCRIPT';
                  if (next === language) return;

                  // 源码仍是骨架/为空（未编辑）：直接换新语言骨架
                  if (isPristineSource(source)) {
                    setLanguage(next);
                    setSource(skeletonFor(next));
                    return;
                  }

                  // 已有真实代码：不覆盖源码，但必须让用户知道「代码按新语言执行」的后果；
                  // 取消则回退语言选择，避免表单值与源码静默不一致
                  modal.confirm({
                    title: t('switchLanguageTitle'),
                    content: t('switchLanguageConfirm'),
                    okText: t('common:button.ok'),
                    cancelText: t('common:button.cancel'),
                    onOk: () => setLanguage(next),
                    onCancel: () => formRef.current?.setFieldsValue({ language }),
                  });
                },
              }}
              extra={language === 'LUA' ? t('languageLuaTip') : t('languageJavascriptTip')}
            />

            <ProFormItem
              name="hookPoint"
              label={t('hookPoint')}
              extra={t('hookPointPlaceholder')}
            >
              <AutoComplete
                options={hookPointOptions}
                filterOption
                allowClear
                placeholder={t('hookPointPlaceholder')}
                className="font-mono"
              />
            </ProFormItem>

            <ProFormDigit
              name="priority"
              label={t('priority')}
              placeholder={t('priorityPlaceholder')}
              fieldProps={{ precision: 0, style: { width: '100%' } }}
            />
          </div>

          <ProFormTextArea
            name="description"
            label={t('description')}
            placeholder={t('descriptionPlaceholder')}
            fieldProps={{ allowClear: true, rows: 2 }}
          />

          <div className="rounded-md border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]">
            <ProFormCheckbox
              name="critical"
              extra={<span className="text-xs text-slate-500 dark:text-slate-400">{t('criticalTip')}</span>}
              formItemProps={{ className: '!mb-0' }}
            >
              <span className="font-medium">{t('critical')}</span>
            </ProFormCheckbox>
          </div>
        </div>

        {/* 脚本源码 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60">
          <div className="mb-2 flex items-center justify-between">
            <label className="text-sm font-medium text-[color:var(--ant-color-text)]">
              <span className="text-[color:var(--ant-color-error)]">* </span>
              {t('source')}
            </label>
            <div className="flex items-center gap-2">
              <Button
                type="link"
                size="small"
                className="!h-auto !p-0 text-xs"
                icon={<FormatPainterOutlined />}
                disabled={!source.trim()}
                onClick={() => {
                  const formatted = formatScriptSource(source, language);
                  setSource(formatted);
                  message.success(t('formatted'));
                }}
              >
                {t('format')}
              </Button>
              <Tag color={language === 'LUA' ? 'blue' : 'purple'} className="!m-0 font-mono text-xs">
                {language === 'LUA' ? 'Lua' : 'JavaScript'}
              </Tag>
            </div>
          </div>
          <div className="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]">
            <Editor
              key={language}
              editorType={EditorType.CODE}
              height={400}
              value={source}
              codeOptions={{
                language: language === 'LUA' ? 'lua' : 'javascript',
                tabSize: 4,
                // 关闭 hljs 自动探测：其语言表缺 lua，会把 Lua 骨架误判为 plaintext 失去高亮
                autoDetectLanguage: false,
              }}
              onChange={(v) => setSource(v ?? '')}
            />
          </div>
        </div>
      </div>
    </DrawerForm>
  );
};

export default ScriptDrawer;
