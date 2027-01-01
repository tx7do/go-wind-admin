/**
 * 字典模块通用常量
 */

type TFn = (key: string, options?: Record<string, any>) => string;

// ========== 启用/禁用 ==========

export function getEnableColor(isEnabled: boolean): string {
  return isEnabled ? 'success' : 'error';
}

export function getEnableLabel(t: TFn, isEnabled: boolean): string {
  return isEnabled ? t('statusMap.true') : t('statusMap.false');
}

export function enableBoolOptions(t: TFn) {
  return [
    { label: t('statusMap.true'), value: 'true' },
    { label: t('statusMap.false'), value: 'false' },
  ];
}

export function enableBoolRadioOptions(t: TFn) {
  return [
    { label: t('statusMap.true'), value: true },
    { label: t('statusMap.false'), value: false },
  ];
}

/**
 * 获取条目标签（根据当前语言环境从 i18n 中提取，缺失时按 en-US → zh-CN 回落）
 *
 * 与 useDictCache.getDictEntryLabel 同款回落链：新语言还没维护字典标签时，
 * 用英文/中文兜底而不是返回空白。
 */
export function getEntryLabel(row: any, locale: string): string {
  const i18nMap = row?.i18n;
  if (!i18nMap) return '';
  for (const candidate of [locale, 'en-US', 'zh-CN']) {
    const label = candidate ? i18nMap[candidate]?.entryLabel : undefined;
    if (label) return label;
  }
  return '';
}
