import i18n from 'i18next';
import { coreLocaleLoaders, coreResources } from '@go-wind/admin-react';
import { ensureLocaleResources, type SupportedLocale } from '@/locales';

// 已注册进 i18next 的语言集合。zh-CN（回退语）与初始语言由 bootstrap 启动期
// 经 initI18n 的 resources 注册，这里预先记账，避免重复 addResourceBundle。
const registeredLocales = new Set<string>(['zh-CN']);

// 包内置框架命名空间的静态兜底（仅含 zh-CN / en-US）；
// 其余 12 语（如 ar-SA）通过 coreLocaleLoaders 懒加载。
const coreByLocale = coreResources as unknown as Record<
  string,
  Record<string, Record<string, unknown>> | undefined
>;

/**
 * 确保某语言的文案已注册进 i18next（幂等）。
 * 合并语义与启动期逐键一致：包内置框架命名空间（en-US 兜底 + 目标语懒加载）作底、
 * 宿主业务命名空间覆盖；逐命名空间 addResourceBundle(merge+overwrite)。
 * 在 changeLanguage 之前调用即可保证切换瞬间文案就绪、无裸 key 闪帧。
 */
export async function ensureLocaleBundle(locale: string): Promise<void> {
  if (registeredLocales.has(locale)) return;
  const loader = coreLocaleLoaders[locale];
  const [bundle, loadedCore] = await Promise.all([
    ensureLocaleResources(locale as SupportedLocale),
    loader
      ? loader().then((res) => res as Record<string, Record<string, unknown>>)
      : Promise.resolve(undefined),
  ]);
  const core = loadedCore ?? coreByLocale[locale] ?? {};
  const merged = { ...(coreByLocale['en-US'] ?? {}), ...core, ...bundle };
  for (const [ns, data] of Object.entries(merged)) {
    i18n.addResourceBundle(locale, ns, data, true, true);
  }
  registeredLocales.add(locale);
}
