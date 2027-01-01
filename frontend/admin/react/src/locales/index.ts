import {zhCN, type ZhCNResources, allNamespaces as zhCNNamespaces} from './zh-CN';
import {enUS, type EnUSResources} from './en-US';
import {zhTW, type ZhTWResources} from './zh-TW';
import {jaJP, type JaJPResources} from './ja-JP';
import {koKR, type KoKRResources} from './ko-KR';
import {esES, type EsESResources} from './es-ES';
import {frFR, type FrFRResources} from './fr-FR';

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
} as const;

// 支持的语言（顺序即语言菜单顺序，与后端 DefaultLanguages 及 @go-wind/admin-react 一致）
export const supportedLocales = ['zh-CN', 'en-US', 'zh-TW', 'ja-JP', 'ko-KR', 'es-ES', 'fr-FR'] as const;
export type SupportedLocale = typeof supportedLocales[number];

// 语言菜单展示元数据：母语名不随界面语言变化（与后端 DefaultLanguages.native_name 一致）
export const localeOptions: ReadonlyArray<{value: SupportedLocale; label: string; flag: string}> = [
    {value: 'zh-CN', label: '简体中文', flag: '🇨🇳'},
    {value: 'en-US', label: 'English', flag: '🇺🇸'},
    {value: 'zh-TW', label: '繁體中文', flag: '🇹🇼'},
    {value: 'ja-JP', label: '日本語', flag: '🇯🇵'},
    {value: 'ko-KR', label: '한국어', flag: '🇰🇷'},
    {value: 'es-ES', label: 'Español', flag: '🇪🇸'},
    {value: 'fr-FR', label: 'Français', flag: '🇫🇷'},
];

// 核心资源类型联合（用于 t() 类型推导）
export type CoreResources =
    | ZhCNResources
    | EnUSResources
    | ZhTWResources
    | JaJPResources
    | KoKRResources
    | EsESResources
    | FrFRResources;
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
