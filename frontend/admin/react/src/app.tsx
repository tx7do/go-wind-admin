import {useEffect} from 'react';
import {ConfigProvider} from 'antd';
import dayjs from 'dayjs';
import 'dayjs/locale/zh-cn';
import 'dayjs/locale/zh-tw';
import 'dayjs/locale/ja';
import 'dayjs/locale/ko';
import 'dayjs/locale/es';
import 'dayjs/locale/fr';
import 'dayjs/locale/ar-sa';
import 'dayjs/locale/de';
import 'dayjs/locale/pt-br';
import 'dayjs/locale/ru';
import 'dayjs/locale/vi';
import 'dayjs/locale/th';
import 'dayjs/locale/id';
import {AppRouter} from '@/router';
import {localeOptions} from '@/locales';
import {useDirectionStore} from '@/stores/direction';
import {useLocaleSync} from '@/hooks/useLocaleSync';
import {usePreferencesStore} from '@go-wind/admin-react';

// 界面语言 → dayjs 语言包（相对时间 fromNow、星期/月份名 dddd/MMMM 都跟随全局 locale）
const DAYJS_LOCALES: Record<string, string> = {
    'zh-CN': 'zh-cn',
    'en-US': 'en',
    'zh-TW': 'zh-tw',
    'ja-JP': 'ja',
    'ko-KR': 'ko',
    'es-ES': 'es',
    'fr-FR': 'fr',
    'ar-SA': 'ar-sa',
    'de-DE': 'de',
    'pt-BR': 'pt-br',
    'ru-RU': 'ru',
    'vi-VN': 'vi',
    'th-TH': 'th',
    'id-ID': 'id',
};

function App() {
    // 同步 preferences 和 i18n 语言
    useLocaleSync();

    // dayjs 全局 locale 与 RTL 方向跟随界面语言
    const locale = usePreferencesStore((state) => state.preferences.app.locale);
    const setDirection = useDirectionStore((state) => state.setDirection);
    useEffect(() => {
        dayjs.locale(DAYJS_LOCALES[locale] ?? 'en');
        const matched = localeOptions.find((item) => item.value === locale);
        if (matched?.dir === 'rtl') setDirection('rtl');
        else if (matched) setDirection('ltr');
    }, [locale, setDirection]);

    // RTL/LTR 文本方向同步到 <html dir> 与 antd ConfigProvider（继承父级 ThemeProvider 的 theme/locale）
    const direction = useDirectionStore((state) => state.direction);
    useEffect(() => {
        document.documentElement.setAttribute('dir', direction);
    }, [direction]);

    return (
        <ConfigProvider direction={direction}>
            <AppRouter />
        </ConfigProvider>
    );
}

export default App;
