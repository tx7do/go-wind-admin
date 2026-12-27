import React from 'react';

export type JsonToken = {
  type: 'key' | 'string' | 'number' | 'boolean' | 'null' | 'punct' | 'plain';
  text: string;
};

export const JSON_TOKEN_CLASS: Record<JsonToken['type'], string> = {
  key: 'text-sky-600 dark:text-sky-400',
  string: 'text-emerald-600 dark:text-emerald-400',
  number: 'text-amber-600 dark:text-amber-300',
  boolean: 'font-semibold text-purple-600 dark:text-purple-400',
  null: 'text-slate-400 italic',
  punct: 'text-slate-400 dark:text-slate-500',
  plain: 'text-slate-700 dark:text-slate-200',
};

/** 零 XSS 声明式 JSON 分词器 */
export const tokenizeJson = (text: string): JsonToken[] => {
  const regex =
    /("(?:\\.|[^"])*")(\s*:)?|\b(true|false)\b|\b(null)\b|(-?\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b)|([{}\[\],:])/g;
  const tokens: JsonToken[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = regex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ type: 'plain', text: text.slice(lastIndex, match.index) });
    }
    if (match[1] !== undefined) {
      if (match[2] !== undefined) {
        tokens.push({ type: 'key', text: match[1] });
        tokens.push({ type: 'punct', text: match[2] });
      } else {
        tokens.push({ type: 'string', text: match[1] });
      }
    } else if (match[3] !== undefined) {
      tokens.push({ type: 'boolean', text: match[3] });
    } else if (match[4] !== undefined) {
      tokens.push({ type: 'null', text: match[4] });
    } else if (match[5] !== undefined) {
      tokens.push({ type: 'number', text: match[5] });
    } else if (match[6] !== undefined) {
      tokens.push({ type: 'punct', text: match[6] });
    }
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < text.length) {
    tokens.push({ type: 'plain', text: text.slice(lastIndex) });
  }
  return tokens;
};

/** 安全格式化 JSON 字符串；非合法 JSON 返回原文 */
export const formatMaybeJson = (raw?: string | null): string => {
  if (!raw) return '';
  const trimmed = raw.trim();
  if (!trimmed) return '';
  try {
    return JSON.stringify(JSON.parse(trimmed), null, 2);
  } catch {
    // 非 JSON 文本原样展示
    return raw;
  }
};

interface JsonHighlightProps {
  value?: string | null;
  format?: boolean;
  className?: string;
}

/** 轻量声明式 JSON 语法高亮渲染组件 */
const JsonHighlight: React.FC<JsonHighlightProps> = ({ value, format = true, className }) => {
  const display = format ? formatMaybeJson(value) : value || '';
  if (!display) return null;
  const tokens = tokenizeJson(display);
  return (
    <pre className={className ?? 'm-0 whitespace-pre-wrap break-all font-mono text-xs leading-relaxed'}>
      {tokens.map((tok, idx) => (
        <span key={idx} className={JSON_TOKEN_CLASS[tok.type]}>
          {tok.text}
        </span>
      ))}
    </pre>
  );
};

export default JsonHighlight;
