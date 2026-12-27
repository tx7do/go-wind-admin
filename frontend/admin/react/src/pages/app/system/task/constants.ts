/**
 * 任务模块枚举映射常量
 */

type TFn = (key: string, options?: Record<string, any>) => string;

// ========== 任务类型 ==========

export const TASK_TYPE_COLORS: Record<string, string> = {
  PERIODIC: 'blue',
  DELAY: 'orange',
  WAIT_RESULT: 'green',
};

export function getTaskTypeMap(t: TFn) {
  return {
    PERIODIC: { text: t('taskType.PERIODIC'), color: TASK_TYPE_COLORS.PERIODIC },
    DELAY: { text: t('taskType.DELAY'), color: TASK_TYPE_COLORS.DELAY },
    WAIT_RESULT: { text: t('taskType.WAIT_RESULT'), color: TASK_TYPE_COLORS.WAIT_RESULT },
  };
}

export function getTaskTypeOptions(t: TFn) {
  return [
    { label: t('taskType.PERIODIC'), value: 'PERIODIC' },
    { label: t('taskType.DELAY'), value: 'DELAY' },
    { label: t('taskType.WAIT_RESULT'), value: 'WAIT_RESULT' },
  ];
}

// ========== 启用状态选项 ==========

export function getEnableOptions(t: TFn) {
  return [
    { label: t('enableMap.true'), value: 'true' },
    { label: t('enableMap.false'), value: 'false' },
  ];
}

// ========== JSON 与 Cron 轻量格式化 ==========

/** 将任务载荷尝试按 JSON 缩进格式化；非合法 JSON 时返回原文 */
export function formatTaskPayload(raw?: string | null): string {
  if (!raw) return '';
  const trimmed = raw.trim();
  if (!trimmed) return '';
  try {
    return JSON.stringify(JSON.parse(trimmed), null, 2);
  } catch {
    // 非 JSON 文本原样展示
    return raw;
  }
}

const WEEKDAY_LABELS: Record<string, string> = {
  '0': '周日',
  '1': '周一',
  '2': '周二',
  '3': '周三',
  '4': '周四',
  '5': '周五',
  '6': '周六',
  '7': '周日',
};

/** 轻量解析常见 5 段式 Cron 表达式为可读中文说明 */
export function describeCronSpec(spec?: string | null): string | null {
  if (!spec) return null;
  const parts = spec.trim().split(/\s+/);
  if (parts.length !== 5) return null;
  const [min, hour, dom, mon, dow] = parts;

  if (mon !== '*') return null;

  // 每分钟 / 每 N 分钟
  if (hour === '*' && dom === '*' && dow === '*') {
    if (min === '*') return '每分钟';
    const stepMin = min.match(/^\*\/(\d+)$/);
    if (stepMin) return `每 ${stepMin[1]} 分钟`;
    if (/^\d+$/.test(min)) return `每小时 ${min.padStart(2, '0')} 分`;
    return null;
  }

  // 每 N 小时
  if (dom === '*' && dow === '*' && /^\d+$/.test(min)) {
    const stepHour = hour.match(/^\*\/(\d+)$/);
    if (stepHour) {
      return min === '0'
        ? `每 ${stepHour[1]} 小时整点`
        : `每 ${stepHour[1]} 小时第 ${min.padStart(2, '0')} 分`;
    }
    if (/^\d+$/.test(hour)) {
      return `每天 ${hour.padStart(2, '0')}:${min.padStart(2, '0')}`;
    }
  }

  // 每周某天 HH:mm
  if (dom === '*' && /^\d+$/.test(min) && /^\d+$/.test(hour) && WEEKDAY_LABELS[dow]) {
    return `每${WEEKDAY_LABELS[dow]} ${hour.padStart(2, '0')}:${min.padStart(2, '0')}`;
  }

  // 每月某日 HH:mm
  if (dow === '*' && /^\d+$/.test(min) && /^\d+$/.test(hour) && /^\d+$/.test(dom)) {
    return `每月 ${dom} 日 ${hour.padStart(2, '0')}:${min.padStart(2, '0')}`;
  }

  return null;
}
