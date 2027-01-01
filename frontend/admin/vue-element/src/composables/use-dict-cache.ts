/**
 * 字典缓存 Composable
 * 提供字典项的全局缓存、按 typeCode 检索、选项转换等功能
 */
import { ref } from "vue";
import type { dictservicev1_DictEntry } from "@/api/generated/admin/service/v1";
import { i18n } from "@go-wind/admin-element";
import { fetchListDictTypes, fetchListDictEntries } from "@/api/composables/dict";
import { PaginationQuery } from "@go-wind/admin-core";

// ==============================
// 字典项缓存（模块级单例）
// ==============================

const dictEntryCache = ref<Record<string, dictservicev1_DictEntry[]>>({});

// ==============================
// 缓存管理
// ==============================

/**
 * 获取所有字典项并缓存
 * 如果缓存已存在则跳过
 */
export async function fetchAllDictEntries() {
  if (dictEntryCache.value && Object.keys(dictEntryCache.value).length > 0) {
    return;
  }

  const types = await fetchListDictTypes(
    new PaginationQuery({ paging: { page: 1, pageSize: 9999 } })
  );
  const result = await fetchListDictEntries(
    new PaginationQuery({ paging: { page: 1, pageSize: 99999 } })
  );
  const items = result?.items || [];

  for (const item of items) {
    const typeCode = types?.items?.find((type: any) => type.id === item.typeId)?.typeCode;

    if (!typeCode) {
      continue;
    }
    if (dictEntryCache.value[typeCode]) {
      dictEntryCache.value[typeCode].push(item);
      continue;
    }
    dictEntryCache.value[typeCode] = [item];
  }
}

/**
 * 获取指定 typeCode 的字典项列表
 */
export function getDictEntriesByTypeCode(typeCode: string) {
  if (dictEntryCache.value[typeCode]) {
    return dictEntryCache.value[typeCode];
  }
  return [];
}

/**
 * 获取指定 typeCode 的字典项选项（label/value 格式）
 */
export function getDictEntriesOptionsByTypeCode(typeCode: string) {
  const options = getDictEntriesByTypeCode(typeCode);
  return options.map((option) => ({
    label: getDictEntryLabel(option),
    value: option.entryValue,
  }));
}

/**
 * 重置缓存
 */
export function resetCache() {
  dictEntryCache.value = {};
}

// ==============================
// 工具函数
// ==============================

/**
 * 获取字典项标签（缺失当前语言时按 en-US → zh-CN 回落）
 *
 * 字典项的多语言标签由管理端按语言维护，新加的界面语言可能还没填全；
 * 没有回落链的话整列/整个下拉会在该语言下变空白（调用方会再回落 entryValue）。
 */
export function getDictEntryLabel(row: dictservicev1_DictEntry) {
  const i18nMap = row.i18n;
  if (!i18nMap) {
    return "";
  }
  for (const locale of [i18n.global.locale.value, "en-US", "zh-CN"]) {
    const label = locale ? i18nMap[locale]?.entryLabel : undefined;
    if (label) {
      return label;
    }
  }
  return "";
}

/**
 * 通过字典项值获取字典项标签
 */
export function getDictEntryLabelByValue(
  value?: string,
  dictEntries?: dictservicev1_DictEntry[]
): string {
  if (value === undefined) {
    return "";
  }
  if (dictEntries === undefined) {
    return value;
  }
  const dictEnt = dictEntries.find((entry) => entry.entryValue === value);
  if (!dictEnt) {
    return value;
  }
  return getDictEntryLabel(dictEnt) || value;
}
