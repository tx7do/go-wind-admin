import {useEffect} from 'react';
import {ConfigProvider} from 'antd';
import dayjs from 'dayjs';
import 'dayjs/locale/zh-cn';
import 'dayjs/locale/zh-tw';
import 'dayjs/locale/ja';
import 'dayjs/locale/ko';
import 'dayjs/locale/es';
import 'dayjs/locale/fr';
import {AppRouter} from '@/router';
import {useDirectionStore} from '@/stores/direction';
import {useLocaleSync, usePreferencesStore} from '@go-wind/admin-react';

// 界面语言 → dayjs 语言包（相对时间 fromNow、星期/月份名 dddd/MMMM 都跟随全局 locale）
const DAYJS_LOCALES: Record<string, string> = {
    'zh-CN': 'zh-cn',
    'en-US': 'en',
    'zh-TW': 'zh-tw',
    'ja-JP': 'ja',
    'ko-KR': 'ko',
    'es-ES': 'es',
    'fr-FR': 'fr',
};

function App() {
    // 同步 preferences 和 i18n 语言
    useLocaleSync();

    // dayjs 全局 locale 跟随界面语言（setGlobalLocale 保持同一实例，避免各处再写二元判断）
    const locale = usePreferencesStore((state) => state.preferences.app.locale);
    useEffect(() => {
        dayjs.locale(DAYJS_LOCALES[locale] ?? 'zh-cn');
    }, [locale]);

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
