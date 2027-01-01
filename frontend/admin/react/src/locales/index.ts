import {zhCN, type ZhCNResources, allNamespaces as zhCNNamespaces} from './zh-CN';
// 其余语言一律「类型导入 + 动态加载器」，禁止静态值导入——各语言 index.ts 会
// eager glob 本语言全部 ~70 个命名空间 JSON，14 语静态导入会把 ~980 个 JSON 请求
// 打进每次刷新的启动图（2027-01 实测：登录页 DCL 6s，其中语言包是最大请求头）。
// 语言包启动期只注册 zh-CN（回退语）+ 初始语言，其余经 ensureLocaleBundle
// 在切换语言时按需加载。
import type {EnUSResources} from './en-US';
import type {ZhTWResources} from './zh-TW';
import type {JaJPResources} from './ja-JP';
import type {KoKRResources} from './ko-KR';
import type {EsESResources} from './es-ES';
import type {FrFRResources} from './fr-FR';
import type {ArSAResources} from './ar-SA';
import type {DeDEResources} from './de-DE';
import type {PtBRResources} from './pt-BR';
import type {RuRUResources} from './ru-RU';
import type {ViVNResources} from './vi-VN';
import type {ThTHResources} from './th-TH';
import type {IdIDResources} from './id-ID';

// 所有命名空间列表（供 i18next ns 配置）
const allNamespaces = zhCNNamespaces;

// 宿主命名空间包形状：命名空间 → 文案（i18next Resource 兼容）
export type HostNamespaceBundle = Record<string, Record<string, unknown>>;

// 语言 → 宿主命名空间包加载器。动态 import 让每种语言成为独立 chunk：
// 启动只拉初始语言，切换语言时才拉对应 chunk（内含该语言全部命名空间 JSON）。
const localeLoaders: Record<
    Exclude<SupportedLocale, 'zh-CN'>,
    () => Promise<HostNamespaceBundle>
> = {
    'en-US': () => import('./en-US').then((m) => m.enUS as unknown as HostNamespaceBundle),
    'zh-TW': () => import('./zh-TW').then((m) => m.zhTW as unknown as HostNamespaceBundle),
    'ja-JP': () => import('./ja-JP').then((m) => m.jaJP as unknown as HostNamespaceBundle),
    'ko-KR': () => import('./ko-KR').then((m) => m.koKR as unknown as HostNamespaceBundle),
    'es-ES': () => import('./es-ES').then((m) => m.esES as unknown as HostNamespaceBundle),
    'fr-FR': () => import('./fr-FR').then((m) => m.frFR as unknown as HostNamespaceBundle),
    'ar-SA': () => import('./ar-SA').then((m) => m.arSA as unknown as HostNamespaceBundle),
    'de-DE': () => import('./de-DE').then((m) => m.deDE as unknown as HostNamespaceBundle),
    'pt-BR': () => import('./pt-BR').then((m) => m.ptBR as unknown as HostNamespaceBundle),
    'ru-RU': () => import('./ru-RU').then((m) => m.ruRU as unknown as HostNamespaceBundle),
    'vi-VN': () => import('./vi-VN').then((m) => m.viVN as unknown as HostNamespaceBundle),
    'th-TH': () => import('./th-TH').then((m) => m.thTH as unknown as HostNamespaceBundle),
    'id-ID': () => import('./id-ID').then((m) => m.idID as unknown as HostNamespaceBundle),
};

// 按需加载一种语言的宿主命名空间包（幂等；失败不缓存以便重试）。
// zh-CN 是回退语 + allNamespaces / t() 类型推导基准，随本模块静态加载。
const bundlePromises = new Map<
    Exclude<SupportedLocale, 'zh-CN'>,
    Promise<HostNamespaceBundle>
>();
export function ensureLocaleResources(locale: SupportedLocale): Promise<HostNamespaceBundle> {
    if (locale === 'zh-CN') return Promise.resolve(zhCN as unknown as HostNamespaceBundle);
    let p = bundlePromises.get(locale);
    if (!p) {
        p = localeLoaders[locale]().catch((error) => {
            bundlePromises.delete(locale); // 失败允许重试，别把 rejected promise 缓存住
            throw error;
        });
        bundlePromises.set(locale, p);
    }
    return p;
}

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
// zh-CN 命名空间包本体：回退语随本模块静态加载，bootstrap 启动期直接取它注册
export {zhCN};
