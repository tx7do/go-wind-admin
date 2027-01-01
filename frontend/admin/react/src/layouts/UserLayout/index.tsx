import React from 'react';
import { Outlet, Navigate, useLocation } from 'react-router-dom';
import { ConfigProvider, Dropdown, Button, Tooltip } from 'antd';
import { GlobalOutlined, MoonOutlined, SunOutlined, SafetyCertificateOutlined, ClusterOutlined, RobotOutlined, AuditOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';

import { useAuthStore } from '@go-wind/admin-react';
import { usePreferencesStore } from '@go-wind/admin-react';
import { useThemeConfig } from '@go-wind/admin-react';
import { useLocale } from '@go-wind/admin-react';
import { startThemeViewTransition } from '@go-wind/admin-react';
import { localeOptions } from '@/locales';
import { useDirectionStore } from '@/stores/direction';

import SloganIcon from './components/SloganIcon';

import './UserLayout.style.less';

interface UserLayoutProps {
  requireAuth?: boolean; // 是否需要登录（用于保护路由）
}

export const UserLayout = ({ requireAuth = false }: UserLayoutProps) => {
  const { accessToken } = useAuthStore();
  const mfaOperationId = useAuthStore((s) => s.mfaOperationId);
  const location = useLocation();
  const preferences = usePreferencesStore((state) => state.preferences);
  const baseThemeConfig = useThemeConfig();
  const { locale, setLocale } = useLocale();
  const direction = useDirectionStore((s) => s.direction);
  const toggleDirection = useDirectionStore((s) => s.toggleDirection);
  const { t } = useTranslation(['auth', 'login']);

  // 根据主题模式判断当前是否为亮色模式
  const isLightMode = React.useMemo(() => {
    if (preferences.theme.mode === 'auto') {
      return window.matchMedia('(prefers-color-scheme: light)').matches;
    }
    return preferences.theme.mode === 'light';
  }, [preferences.theme.mode]);

  const themeConfig = React.useMemo(
    () =>
      !isLightMode
        ? baseThemeConfig
        : {
            ...baseThemeConfig,
            token: {
              ...baseThemeConfig.token,
              colorBgLayout: '#F7F9FC',
              colorBorderSecondary: '#E5EAF2',
            },
          },
    [baseThemeConfig, isLightMode],
  );

  // 监听系统主题变化
  React.useEffect(() => {
    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
    const handleChange = () => {
      if (preferences.theme.mode === 'auto') {
        // 触发重新渲染以更新 isLightMode
        usePreferencesStore.getState().setPreferences({ theme: { mode: 'auto' } });
      }
    };
    mediaQuery.addEventListener('change', handleChange);
    return () => mediaQuery.removeEventListener('change', handleChange);
  }, [preferences.theme.mode]);

  // MFA 待验证态收敛：mfaOperationId 非空表示密码已通过但需二次验证。
  // 此时用户无有效 token，唯一允许的页面是 MFA 挑战页；其余一律强制跳过去。
  // 这与 AuthGuard 中的同名收敛逻辑配合，确保半登录态被锁死在唯一出口。
  if (mfaOperationId && location.pathname !== '/auth/mfa-challenge') {
    return <Navigate to="/auth/mfa-challenge" replace />;
  }

  // 未登录保护
  if (requireAuth && !accessToken) {
    const redirect = encodeURIComponent(window.location.pathname + window.location.search);
    return <Navigate to={`/login?redirect=${redirect}`} replace />;
  }

  // 已登录跳转（用于登录页）
  if (!requireAuth && accessToken && !mfaOperationId) {
    return <Navigate to="/" replace />;
  }

  return (
    <ConfigProvider theme={themeConfig} direction={direction}>
      <div
        className={`user-layout-wrapper${isLightMode ? ' light-mode' : ''}`}
        style={{
          display: 'flex',
          minHeight: '100vh',
          width: '100%',
          height: '100%'
        }}
      >
        {/* 右上角工具栏 */}
        <div className="user-toolbar">
          <Tooltip title={t('switchLanguage')}>
            <Dropdown
              trigger={['click']}
              menu={{
                items: localeOptions.map(({ value, label, flag }) => ({
                  key: value,
                  label,
                  icon: <span style={{ fontSize: 16 }}>{flag}</span>,
                  onClick: () => setLocale(value),
                })),
                selectedKeys: [locale],
              }}
            >
              <Button
                type="text"
                icon={<GlobalOutlined />}
                className={isLightMode ? 'user-toolbar-btn-light' : 'user-toolbar-btn-dark'}
              >
                {localeOptions.find((option) => option.value === locale)?.label ?? locale}
              </Button>
            </Dropdown>
          </Tooltip>
          <Tooltip title={direction === 'rtl' ? 'LTR' : 'RTL'}>
            <Button
              type="text"
              onClick={toggleDirection}
              className={isLightMode ? 'user-toolbar-btn-light' : 'user-toolbar-btn-dark'}
              style={{ fontSize: 12, fontWeight: 500, letterSpacing: '0.02em' }}
            >
              {direction.toUpperCase()}
            </Button>
          </Tooltip>
          <Tooltip
            title={isLightMode ? t('switchToDarkMode') : t('switchToLightMode')}
          >
            <Button
              type="text"
              icon={isLightMode ? <MoonOutlined /> : <SunOutlined />}
              onClick={(event) => {
                const nextMode = isLightMode ? 'dark' : 'light';
                startThemeViewTransition({
                  origin: { x: event.clientX, y: event.clientY },
                  update: () => {
                    usePreferencesStore.getState().setPreferences({
                      theme: {
                        mode: nextMode,
                      },
                    });
                  },
                });
              }}
              className={isLightMode ? 'user-toolbar-btn-light' : 'user-toolbar-btn-dark'}
            />
          </Tooltip>
        </div>

        {/* 左侧品牌展示区 */}
        <div className="user-brand-section">
          {/* 背景装饰 - 网格与多层渐变 */}
          <div className="user-brand-grid" />
          <div className="user-brand-overlay" />

          {/* 品牌主视觉内容 */}
          <div className="user-brand-body">
            <div className="user-brand-icon">
              <SloganIcon />
            </div>

            <div className="user-brand-wordmark">GOWIND</div>
            <h2 className="user-brand-title">{t('systemTitle')}</h2>
            <p className="user-brand-description">{t('systemDescription')}</p>

            {/* 核心特性标签（2x2 对称胶囊） */}
            <div className="user-brand-features">
              <span className="user-brand-feature-pill">
                <ClusterOutlined />
                <span>{t('login:brandFeatureTenant')}</span>
              </span>
              <span className="user-brand-feature-pill">
                <SafetyCertificateOutlined />
                <span>{t('login:brandFeatureRbac')}</span>
              </span>
              <span className="user-brand-feature-pill">
                <RobotOutlined />
                <span>{t('login:brandFeatureAi')}</span>
              </span>
              <span className="user-brand-feature-pill">
                <AuditOutlined />
                <span>{t('login:brandFeatureAudit')}</span>
              </span>
            </div>
          </div>

          {/* 桌面端版权信息置于品牌区底部，右侧专注表单 */}
          {preferences.copyright.enable && (
            <div className="user-brand-copyright">
              Copyright © {preferences.copyright.date} {preferences.copyright.companyName}
            </div>
          )}
        </div>

        {/* 右侧表单区 */}
        <div className="user-form-section">
          <div className="user-form-content">
            {/* 路由出口 */}
            <Outlet />
          </div>

          {/* 窄屏（品牌区隐藏时）保留版权信息 */}
          {preferences.copyright.enable && (
            <div className="user-copyright user-copyright-mobile text-[color:var(--gowind-secondary-text)]">
              Copyright © {preferences.copyright.date} {preferences.copyright.companyName}
            </div>
          )}
        </div>
      </div>
    </ConfigProvider>
  );
};

export default UserLayout;
