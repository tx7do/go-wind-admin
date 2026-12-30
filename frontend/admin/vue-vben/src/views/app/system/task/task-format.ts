import { $t } from '@vben/locales';
/**
 * 任务模块 JSON 语法高亮与 Cron 轻量解析工具
 */

export type JsonToken = {
  text: string;
  type: 'boolean' | 'key' | 'null' | 'number' | 'plain' | 'punct' | 'string';
};

export const JSON_TOKEN_CLASS: Record<JsonToken['type'], string> = {
  boolean: 'font-semibold text-purple-600 dark:text-purple-400',
  key: 'text-sky-600 dark:text-sky-400',
  null: 'text-slate-400 italic',
  number: 'text-amber-600 dark:text-amber-300',
  plain: 'text-slate-700 dark:text-slate-200',
  punct: 'text-slate-400 dark:text-slate-500',
  string: 'text-emerald-600 dark:text-emerald-400',
};

/** 零 XSS 声明式 JSON 分词器 */
export function tokenizeJson(text: string): JsonToken[] {
  const regex =
    /("(?:\\.|[^"])*")(\s*:)?|\b(true|false)\b|\b(null)\b|(-?\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b)|([{}[\],:])/g;
  const tokens: JsonToken[] = [];
  let lastIndex = 0;
  let match: null | RegExpExecArray;
  while ((match = regex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ text: text.slice(lastIndex, match.index), type: 'plain' });
    }
    if (match[1] !== undefined) {
      if (match[2] === undefined) {
        tokens.push({ text: match[1], type: 'string' });
      } else {
        tokens.push({ text: match[1], type: 'key' });
        tokens.push({ text: match[2], type: 'punct' });
      }
    } else if (match[3] !== undefined) {
      tokens.push({ text: match[3], type: 'boolean' });
    } else if (match[4] !== undefined) {
      tokens.push({ text: match[4], type: 'null' });
    } else if (match[5] !== undefined) {
      tokens.push({ text: match[5], type: 'number' });
    } else if (match[6] !== undefined) {
      tokens.push({ text: match[6], type: 'punct' });
    }
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < text.length) {
    tokens.push({ text: text.slice(lastIndex), type: 'plain' });
  }
  return tokens;
}

/** 安全格式化 JSON 字符串；非合法 JSON 返回原文 */
export function formatMaybeJson(raw?: null | string): string {
  if (!raw) return '';
  const trimmed = raw.trim();
  if (!trimmed) return '';
  try {
    return JSON.stringify(JSON.parse(trimmed), null, 2);
  } catch {
    // 非 JSON 文本原样展示（纯本地渲染兜底）
    return raw;
  }
}

/** 轻量解析常见 5 段式 Cron 表达式为可读说明 */
export function describeCronSpec(spec?: string | null): string | null {
  if (!spec) return null;
  const parts = spec.trim().split(/\s+/);
  if (parts.length !== 5) return null;
  const [min, hour, dom, mon, dow] = parts;
  if (!min || !hour || !dom || !mon || !dow) return null;

  if (mon !== '*') return null;

  const weekdayLabels: Record<string, string> = {
    '0': $t('page.task.cronDesc.weekday0'),
    '1': $t('page.task.cronDesc.weekday1'),
    '2': $t('page.task.cronDesc.weekday2'),
    '3': $t('page.task.cronDesc.weekday3'),
    '4': $t('page.task.cronDesc.weekday4'),
    '5': $t('page.task.cronDesc.weekday5'),
    '6': $t('page.task.cronDesc.weekday6'),
    '7': $t('page.task.cronDesc.weekday0'),
  };

  // 每分钟 / 每 N 分钟
  if (hour === '*' && dom === '*' && dow === '*') {
    if (min === '*') return $t('page.task.cronDesc.everyMinute');
    const stepMin = min.match(/^\*\/(\d+)$/);
    if (stepMin) return $t('page.task.cronDesc.everyNMinutes', { n: stepMin[1] });
    if (/^\d+$/.test(min)) return $t('page.task.cronDesc.hourlyAt', { min: min.padStart(2, '0') });
    return null;
  }

  // 每 N 小时 / 每天 HH:mm
  if (dom === '*' && dow === '*' && /^\d+$/.test(min)) {
    const stepHour = hour.match(/^\*\/(\d+)$/);
    if (stepHour) {
      return min === '0'
        ? $t('page.task.cronDesc.everyNHoursOnHour', { n: stepHour[1] })
        : $t('page.task.cronDesc.everyNHoursAt', { n: stepHour[1], min: min.padStart(2, '0') });
    }
    if (/^\d+$/.test(hour)) {
      return $t('page.task.cronDesc.dailyAt', { hour: hour.padStart(2, '0'), min: min.padStart(2, '0') });
    }
  }

  // 每周某天 HH:mm
  if (dom === '*' && /^\d+$/.test(min) && /^\d+$/.test(hour) && weekdayLabels[dow]) {
    return $t('page.task.cronDesc.weeklyAt', {
      weekday: weekdayLabels[dow],
      hour: hour.padStart(2, '0'),
      min: min.padStart(2, '0'),
    });
  }

  // 每月某日 HH:mm
  if (dow === '*' && /^\d+$/.test(min) && /^\d+$/.test(hour) && /^\d+$/.test(dom)) {
    return $t('page.task.cronDesc.monthlyAt', {
      day: dom,
      hour: hour.padStart(2, '0'),
      min: min.padStart(2, '0'),
    });
  }

  return null;
}
