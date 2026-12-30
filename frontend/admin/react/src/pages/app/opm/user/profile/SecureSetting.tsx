import { useTranslation } from 'react-i18next';
import { Button } from 'antd';
import { LockOutlined, SafetyCertificateOutlined } from '@ant-design/icons';
import MfaManagement from './MfaManagement';

interface SecureSettingProps {
  onSwitchTab: (key: string) => void;
}

const SecureSetting = ({ onSwitchTab }: SecureSettingProps) => {
  const { t } = useTranslation('profile');

  return (
    <div className="max-w-[720px] space-y-4">
      {/* 卡片 1：登录密码 */}
      <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="flex items-center justify-between gap-4">
          <div className="flex items-start gap-3.5">
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600 dark:bg-blue-500/15 dark:text-blue-400">
              <LockOutlined className="text-lg" />
            </div>
            <div className="min-w-0">
              <div className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                {t('secureSetting.password')}
              </div>
              <div className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                {t('secureSetting.passwordDesc')}
              </div>
            </div>
          </div>
          <Button type="default" size="small" onClick={() => onSwitchTab('2')}>
            {t('secureSetting.modify')}
          </Button>
        </div>
      </div>

      {/* 卡片 2：多因素认证 */}
      <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="mb-3 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
          <SafetyCertificateOutlined />
          <span>{t('mfaSection')}</span>
        </div>
        <MfaManagement />
      </div>
    </div>
  );
};

export default SecureSetting;
