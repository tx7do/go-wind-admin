import { useCallback, useEffect, useRef } from 'react';
import i18n from 'i18next';
import { usePreferencesStore, type SupportedLanguagesType } from '@go-wind/admin-react';
import type { SupportedLocale } from '@/locales';
import { ensureLocaleBundle } from '@/locales/lazyLocale';

// 包级 useLocaleSync 的宿主懒加载版（App 里的唯一语言同步点）：
// 先 ensureLocaleBundle 幂等加载目标语言包并注册进 i18next，再 changeLanguage——
// 切换瞬间目标语言文案已就绪，无裸 key 闪帧。全量语言包预载（14 语 × ~70 个
// 命名空间 JSON ≈ 980 请求/次刷新）已在启动期移除，见 src/locales/index.ts。
// 其余语义与包级实现逐条对齐；<html dir> 不在此处处理——宿主 App 按
// localeOptions 的 rtl 标记经 direction store 统一管理（包级实现硬编码 'ltr'
// 会在 ar-SA 下与之打架）。
export function useLocaleSync() {
  const locale = usePreferencesStore((state) => state.preferences.app.locale);
  const setPreferences = usePreferencesStore((state) => state.setPreferences);

  // 标记是否已初始化
  const initialized = useRef(false);

  // preferences 变更 → 加载语言包 → 切换 i18n 语言
  useEffect(() => {
    if (!locale) return;
    let cancelled = false;
    const applyLocale = async () => {
      // 加载失败带出原始错误后继续切语言：i18next 的 fallbackLng（zh-CN）仍完整，
      // 页面降级为中文而不是裸 key；下次切到该语言时 ensureLocaleBundle 会重试
      try {
        await ensureLocaleBundle(locale);
      } catch (error) {
        console.error('[LocaleSync] load locale bundle failed:', locale, error);
      }
      if (cancelled) return;
      if (i18n.language !== locale) {
        i18n.changeLanguage(locale).catch((error) => {
          console.error('Failed to switch language:', error);
        });
      }
    };
    void applyLocale();
    // 同步 <html lang>：屏幕阅读器/浏览器翻译/a11y 依赖它跟随界面语言
    document.documentElement.lang = locale;
    return () => {
      cancelled = true;
    };
  }, [locale]);

  // i18n 初始化后，只在第一次反向同步到 store
  useEffect(() => {
    if (i18n.isInitialized && !locale && !initialized.current) {
      initialized.current = true;
      const detected = i18n.language as SupportedLocale;
      setPreferences({ app: { locale: detected as SupportedLanguagesType } });
    }
  }, [i18n.isInitialized, locale, setPreferences]);

  // 便捷切换方法（与包级 API 形状一致）
  const changeLocale = useCallback(
    (newLocale: SupportedLocale) => {
      setPreferences({ app: { locale: newLocale as SupportedLanguagesType } });
    },
    [setPreferences],
  );

  return { changeLocale };
}
