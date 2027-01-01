import {zhCN, type ZhCNResources, allNamespaces as zhCNNamespaces} from './zh-CN';
import {enUS, type EnUSResources} from './en-US';
import {zhTW, type ZhTWResources} from './zh-TW';
import {jaJP, type JaJPResources} from './ja-JP';
import {koKR, type KoKRResources} from './ko-KR';
import {esES, type EsESResources} from './es-ES';
import {frFR, type FrFRResources} from './fr-FR';
import {arSA, type ArSAResources} from './ar-SA';
import {deDE, type DeDEResources} from './de-DE';
import {ptBR, type PtBRResources} from './pt-BR';
import {ruRU, type RuRUResources} from './ru-RU';
import {viVN, type ViVNResources} from './vi-VN';
import {thTH, type ThTHResources} from './th-TH';
import {idID, type IdIDResources} from './id-ID';

// 所有命名空间列表（供 i18next ns 配置）
const allNamespaces = zhCNNamespaces;

// 资源映射（供 i18next 初始化，核心 + 扩展全部预加载）
export const resources = {
    'zh-CN': zhCN,
    'en-US': enUS,
    'zh-TW': zhTW,
    'ja-JP': jaJP,
    'ko-KR': koKR,
    'es-ES': esES,
    'fr-FR': frFR,
    'ar-SA': arSA,
    'de-DE': deDE,
    'pt-BR': ptBR,
    'ru-RU': ruRU,
    'vi-VN': viVN,
    'th-TH': thTH,
    'id-ID': idID,
} as const;

// 支持的语言（顺序即语言菜单顺序；前 7 语为 @go-wind/admin-react 内置，后 7 语通过外部 LocaleOption 注入）
export const supportedLocales = [
    'zh-CN',
    'en-US',
    'zh-TW',
    'ja-JP',
    'ko-KR',
    'es-ES',
    'fr-FR',
    'ar-SA',
    'de-DE',
    'pt-BR',
    'ru-RU',
    'vi-VN',
    'th-TH',
    'id-ID',
] as const;
export type SupportedLocale = typeof supportedLocales[number];

// 语言菜单展示元数据：母语名不随界面语言变化
export const localeOptions: ReadonlyArray<{value: SupportedLocale; label: string; flag: string; dir?: 'ltr' | 'rtl'}> = [
    {value: 'zh-CN', label: '简体中文', flag: '🇨🇳'},
    {value: 'en-US', label: 'English', flag: '🇺🇸'},
    {value: 'zh-TW', label: '繁體中文', flag: '🇹🇼'},
    {value: 'ja-JP', label: '日本語', flag: '🇯🇵'},
    {value: 'ko-KR', label: '한국어', flag: '🇰🇷'},
    {value: 'es-ES', label: 'Español', flag: '🇪🇸'},
    {value: 'fr-FR', label: 'Français', flag: '🇫🇷'},
    {value: 'ar-SA', label: 'العربية', flag: '🇸🇦', dir: 'rtl'},
    {value: 'de-DE', label: 'Deutsch', flag: '🇩🇪'},
    {value: 'pt-BR', label: 'Português', flag: '🇧🇷'},
    {value: 'ru-RU', label: 'Русский', flag: '🇷🇺'},
    {value: 'vi-VN', label: 'Tiếng Việt', flag: '🇻🇳'},
    {value: 'th-TH', label: 'ไทย', flag: '🇹🇭'},
    {value: 'id-ID', label: 'Bahasa Indonesia', flag: '🇮🇩'},
];

// 核心资源类型联合（用于 t() 类型推导）
export type CoreResources =
    | ZhCNResources
    | EnUSResources
    | ZhTWResources
    | JaJPResources
    | KoKRResources
    | EsESResources
    | FrFRResources
    | ArSAResources
    | DeDEResources
    | PtBRResources
    | RuRUResources
    | ViVNResources
    | ThTHResources
    | IdIDResources;
export type CoreNamespace = keyof CoreResources;
export type CoreKey<N extends CoreNamespace> = keyof CoreResources[N];

// 类型安全 t() 函数（仅核心命名空间）
export type CoreTFunction = <N extends CoreNamespace>(
    namespace: N,
    key: CoreKey<N>,
    params?: Record<string, any>
) => string;

// 导出命名空间列表供 i18n 初始化使用
export {allNamespaces};
