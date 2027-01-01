import type { SupportedLanguagesType } from "@go-wind/admin-element";

// 语言菜单展示元数据：母语名不随界面语言变化（与后端 DefaultLanguages.native_name 一致）。
// 顺序即菜单顺序，与 @go-wind/admin-element 的 supportedLocales 一致。
export interface LocaleOption {
  code: SupportedLanguagesType;
  name: string;
  flag: string;
  dir?: "ltr" | "rtl";
}

export const localeOptions: LocaleOption[] = [
  { code: "zh-CN", name: "简体中文", flag: "🇨🇳" },
  { code: "en-US", name: "English", flag: "🇺🇸" },
  { code: "zh-TW", name: "繁體中文", flag: "🇹🇼" },
  { code: "ja-JP", name: "日本語", flag: "🇯🇵" },
  { code: "ko-KR", name: "한국어", flag: "🇰🇷" },
  { code: "es-ES", name: "Español", flag: "🇪🇸" },
  { code: "fr-FR", name: "Français", flag: "🇫🇷" },
  { code: "ar-SA", name: "العربية", flag: "🇸🇦", dir: "rtl" },
  { code: "de-DE", name: "Deutsch", flag: "🇩🇪" },
  { code: "pt-BR", name: "Português", flag: "🇧🇷" },
  { code: "ru-RU", name: "Русский", flag: "🇷🇺" },
  { code: "vi-VN", name: "Tiếng Việt", flag: "🇻🇳" },
  { code: "th-TH", name: "ไทย", flag: "🇹🇭" },
  { code: "id-ID", name: "Bahasa Indonesia", flag: "🇮🇩" },
];
