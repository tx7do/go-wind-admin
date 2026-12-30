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

/** 轻量解析常见 5 段式 Cron 表达式为可读说明 */
export function describeCronSpec(spec: string | null | undefined, t: TFn): string | null {
  if (!spec) return null;
  const parts = spec.trim().split(/\s+/);
  if (parts.length !== 5) return null;
  const [min, hour, dom, mon, dow] = parts;

  if (mon !== '*') return null;

  const weekdayLabels: Record<string, string> = {
    '0': t('cronDesc.weekday0'),
    '1': t('cronDesc.weekday1'),
    '2': t('cronDesc.weekday2'),
    '3': t('cronDesc.weekday3'),
    '4': t('cronDesc.weekday4'),
    '5': t('cronDesc.weekday5'),
    '6': t('cronDesc.weekday6'),
    '7': t('cronDesc.weekday0'),
  };

  // 每分钟 / 每 N 分钟
  if (hour === '*' && dom === '*' && dow === '*') {
    if (min === '*') return t('cronDesc.everyMinute');
    const stepMin = min.match(/^\*\/(\d+)$/);
    if (stepMin) return t('cronDesc.everyNMinutes', { n: stepMin[1] });
    if (/^\d+$/.test(min)) return t('cronDesc.hourlyAt', { min: min.padStart(2, '0') });
    return null;
  }

  // 每 N 小时
  if (dom === '*' && dow === '*' && /^\d+$/.test(min)) {
    const stepHour = hour.match(/^\*\/(\d+)$/);
    if (stepHour) {
      return min === '0'
        ? t('cronDesc.everyNHoursOnHour', { n: stepHour[1] })
        : t('cronDesc.everyNHoursAt', { n: stepHour[1], min: min.padStart(2, '0') });
    }
    if (/^\d+$/.test(hour)) {
      return t('cronDesc.dailyAt', { hour: hour.padStart(2, '0'), min: min.padStart(2, '0') });
    }
  }

  // 每周某天 HH:mm
  if (dom === '*' && /^\d+$/.test(min) && /^\d+$/.test(hour) && weekdayLabels[dow]) {
    return t('cronDesc.weeklyAt', {
      weekday: weekdayLabels[dow],
      hour: hour.padStart(2, '0'),
      min: min.padStart(2, '0'),
    });
  }

  // 每月某日 HH:mm
  if (dow === '*' && /^\d+$/.test(min) && /^\d+$/.test(hour) && /^\d+$/.test(dom)) {
    return t('cronDesc.monthlyAt', {
      day: dom,
      hour: hour.padStart(2, '0'),
      min: min.padStart(2, '0'),
    });
  }

  return null;
}
