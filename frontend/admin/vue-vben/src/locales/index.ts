import type { LocaleSetupOptions, SupportedLanguagesType } from '@vben/locales';
import type { Locale } from 'ant-design-vue/es/locale';

import type { App } from 'vue';
import { ref } from 'vue';

import {
  $t,
  $te,
  setupI18n as coreSetup,
  loadLocalesMapFromDir,
} from '@vben/locales';
import { preferences } from '@vben/preferences';

import antdEnLocale from 'ant-design-vue/es/locale/en_US';
import antdDefaultLocale from 'ant-design-vue/es/locale/zh_CN';
import antdZhTWLocale from 'ant-design-vue/es/locale/zh_TW';
import antdJaJPLocale from 'ant-design-vue/es/locale/ja_JP';
import antdKoKRLocale from 'ant-design-vue/es/locale/ko_KR';
import antdEsESLocale from 'ant-design-vue/es/locale/es_ES';
import antdFrFRLocale from 'ant-design-vue/es/locale/fr_FR';
import dayjs from 'dayjs';

const antdLocale = ref<Locale>(antdDefaultLocale);

// 7 语组件库语言包映射（记录类型：新增语言时类型检查会强制补齐）
const antdLocales: Record<SupportedLanguagesType, Locale> = {
  'zh-CN': antdDefaultLocale,
  'en-US': antdEnLocale,
  'zh-TW': antdZhTWLocale,
  'ja-JP': antdJaJPLocale,
  'ko-KR': antdKoKRLocale,
  'es-ES': antdEsESLocale,
  'fr-FR': antdFrFRLocale,
};

// dayjs 语言包加载器（Record 保证每个受支持语言都有分支，未知值回落英语）
const dayjsLocaleLoaders: Record<
  SupportedLanguagesType,
  () => Promise<{ default: unknown }>
> = {
  'zh-CN': () => import('dayjs/locale/zh-cn'),
  'en-US': () => import('dayjs/locale/en'),
  'zh-TW': () => import('dayjs/locale/zh-tw'),
  'ja-JP': () => import('dayjs/locale/ja'),
  'ko-KR': () => import('dayjs/locale/ko'),
  'es-ES': () => import('dayjs/locale/es'),
  'fr-FR': () => import('dayjs/locale/fr'),
};

const modules = import.meta.glob('./langs/**/*.json');

const localesMap = loadLocalesMapFromDir(
  /\.\/langs\/([^/]+)\/(.*)\.json$/,
  modules,
);

/**
 * loadLocalesMapFromDir 把「路径段（含 /）」当单个顶层键（如 "menu/system"），
 * 拆分到子目录的语言包（menu/<组>.json、page/<模块>.json）需还原成嵌套树并深合并，
 * $t('menu.system.*')、$t('page.<模块>.*') 才能解析。新增模块只加文件，不改共享大 JSON。
 */
function denormalizeSlashKeys(
  messages: Record<string, any>,
): Record<string, any> {
  const mergeValue = (target: Record<string, any>, key: string, value: any) => {
    const existing = target[key];
    if (
      existing &&
      typeof existing === 'object' &&
      value &&
      typeof value === 'object'
    ) {
      for (const [k, v] of Object.entries(value)) mergeValue(existing, k, v);
    } else {
      target[key] = value;
    }
  };
  const tree: Record<string, any> = {};
  for (const [key, value] of Object.entries(messages)) {
    const segs = key.split('/');
    let node = tree;
    for (let i = 0; i < segs.length - 1; i++) {
      const seg = segs[i]!;
      if (!(node[seg] instanceof Object)) node[seg] = {};
      node = node[seg];
    }
    mergeValue(node, segs[segs.length - 1]!, value);
  }
  return tree;
}

/**
 * 加载应用特有的语言包
 * 这里也可以改造为从服务端获取翻译数据
 * @param lang
 */
async function loadMessages(lang: SupportedLanguagesType) {
  const [appLocaleMessages] = await Promise.all([
    localesMap[lang]?.(),
    loadThirdPartyMessage(lang),
  ]);
  return denormalizeSlashKeys((appLocaleMessages?.default ?? {}) as Record<
    string,
    any
  >);
}

/**
 * 加载第三方组件库的语言包
 * @param lang
 */
async function loadThirdPartyMessage(lang: SupportedLanguagesType) {
  await Promise.all([loadAntdLocale(lang), loadDayjsLocale(lang)]);
}

/**
 * 加载dayjs的语言包
 * @param lang
 */
async function loadDayjsLocale(lang: SupportedLanguagesType) {
  const loader = dayjsLocaleLoaders[lang] ?? dayjsLocaleLoaders['en-US'];
  try {
    // dayjs 语言包是 CJS（module.exports = locale），ESM 动态 import 后在 .default 上
    const locale = (await loader())?.default;
    if (locale) {
      dayjs.locale(locale as Parameters<typeof dayjs.locale>[0]);
    } else {
      console.error(`Failed to load dayjs locale for ${lang}`);
    }
  } catch (error) {
    console.error(`Failed to load dayjs locale for ${lang}`, error);
  }
}

/**
 * 加载antd的语言包
 * @param lang
 */
async function loadAntdLocale(lang: SupportedLanguagesType) {
  antdLocale.value = antdLocales[lang] ?? antdDefaultLocale;
}

async function setupI18n(app: App, options: LocaleSetupOptions = {}) {
  await coreSetup(app, {
    defaultLocale: preferences.app.locale,
    loadMessages,
    missingWarn: !import.meta.env.PROD,
    ...options,
  });
}

export { $t, $te, antdLocale, setupI18n };
