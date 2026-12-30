import { useState } from 'react';
import { Button, Drawer, Form, Input, Tag, App } from 'antd';
import { MailOutlined, MobileOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/api/client';
import { useGetUserProfile } from '@/api/hooks/user-profile';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';

interface AccountBindProps {
  onSwitchTab: (key: string) => void;
}

const maskEmail = (email: string) => {
  const at = email.lastIndexOf('@');
  if (at <= 0) return email;
  return `${email.slice(0, Math.min(2, at))}***${email.slice(at)}`;
};

const maskPhone = (phone: string) => {
  if (phone.length < 7) return phone;
  return `${phone.slice(0, 3)}****${phone.slice(-4)}`;
};

const AccountBind = ({ onSwitchTab }: AccountBindProps) => {
  const { t } = useTranslation(['profile', 'common']);
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const { data: user } = useGetUserProfile();

  const [bindOpen, setBindOpen] = useState(false);
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(bindOpen, () => setBindOpen(false));
  const [bindForm] = Form.useForm();
  const [codeSent, setCodeSent] = useState(false);
  const [sending, setSending] = useState(false);
  const [verifying, setVerifying] = useState(false);

  const openBind = () => {
    bindForm.setFieldsValue({ email: user?.email ?? '' });
    bindForm.resetFields(['code']);
    setCodeSent(false);
    setBindOpen(true);
  };

  const handleSendCode = async () => {
    const values = await bindForm.validateFields(['email']);
    const email = values.email?.trim();
    if (!email) {
      message.error(t('accountBind.newEmailRequired'));
      return;
    }
    setSending(true);
    try {
      await apiClient.userProfileService.BindContact({ email: { email } });
      setCodeSent(true);
      message.success(t('accountBind.codeSent'));
    } catch (error: any) {
      console.error('Failed to send bind code:', error);
      message.error(error?.message || t('accountBind.vcodeSendFailed'));
    } finally {
      setSending(false);
    }
  };

  const handleVerify = async () => {
    const values = await bindForm.validateFields();
    const email = values.email?.trim();
    const code = values.code?.trim();
    if (!email || !code) {
      message.error(t('accountBind.vcodeRequired'));
      return;
    }
    setVerifying(true);
    try {
      await apiClient.userProfileService.VerifyContact({
        email: { email, code },
      });
      message.success(t('accountBind.bindSuccess'));
      setBindOpen(false);
      queryClient.invalidateQueries({ queryKey: ['getMe'] });
    } catch (error: any) {
      console.error('Failed to verify bind code:', error);
      message.error(error?.message || t('accountBind.bindFailed'));
    } finally {
      setVerifying(false);
    }
  };

  const bindList = [
    {
      key: 'email',
      title: t('accountBind.email'),
      bound: !!user?.email,
      valueText: user?.email ? maskEmail(user.email) : '',
      description: user?.email
        ? t('accountBind.bound', { value: maskEmail(user.email) })
        : t('accountBind.unbound'),
      icon: <MailOutlined className="text-lg" />,
    },
    {
      key: 'phone',
      title: t('accountBind.phone'),
      bound: !!user?.mobile,
      valueText: user?.mobile ? maskPhone(user.mobile) : '',
      description: user?.mobile
        ? t('accountBind.bound', { value: maskPhone(user.mobile) })
        : t('accountBind.unbound'),
      icon: <MobileOutlined className="text-lg" />,
    },
  ];

  return (
    <>
      <div className="max-w-[720px] space-y-3">
        {bindList.map((item) => (
          <div
            key={item.key}
            className="flex items-center justify-between gap-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
          >
            <div className="flex min-w-0 items-center gap-3.5">
              <div
                className={
                  item.bound
                    ? 'flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-emerald-500/10 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-400'
                    : 'flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-slate-200/70 text-slate-500 dark:bg-[#1a2436] dark:text-slate-400'
                }
              >
                {item.icon}
              </div>
              <div className="min-w-0">
                <div className="flex items-center gap-2">
                  <span className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                    {item.title}
                  </span>
                  <Tag color={item.bound ? 'success' : 'default'} className="!m-0">
                    {item.bound ? t('bound') : t('unbound')}
                  </Tag>
                </div>
                <div className="mt-1 truncate text-xs text-slate-500 dark:text-slate-400">
                  {item.bound ? (
                    <span className="font-mono">{item.valueText}</span>
                  ) : (
                    item.description
                  )}
                </div>
              </div>
            </div>

            <div className="flex shrink-0 items-center gap-2">
              {item.key === 'email' && (
                <Button type="primary" ghost size="small" onClick={openBind}>
                  {user?.email ? t('accountBind.rebind') : t('accountBind.bindNow')}
                </Button>
              )}
              <Button size="small" onClick={() => onSwitchTab('1')}>
                {t('accountBind.modify')}
              </Button>
            </div>
          </div>
        ))}
      </div>

      <Drawer
        title={t('accountBind.bindEmailTitle')}
        open={bindOpen}
        onClose={guardClose}
        size={480}
        destroyOnHidden
        footer={
          <div className="flex justify-end gap-2">
            <Button onClick={guardClose}>{t('common:button.cancel')}</Button>
            <Button type="primary" loading={verifying} onClick={handleVerify}>
              {t('common:button.ok')}
            </Button>
          </div>
        }
      >
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <Form form={bindForm} layout="vertical" onValuesChange={handleValuesChange}>
            <Form.Item
              name="email"
              label={t('accountBind.newEmail')}
              rules={[{ required: true, message: t('accountBind.newEmailRequired') }]}
            >
              <Input className="font-mono" placeholder={t('accountBind.newEmailPlaceholder')} />
            </Form.Item>
            <Form.Item
              name="code"
              label={t('accountBind.vcode')}
              rules={[{ required: true, message: t('accountBind.vcodeRequired') }]}
              className="!mb-0"
            >
              <div className="flex gap-2">
                <Input className="font-mono tabular-nums" placeholder={t('accountBind.vcodePlaceholder')} />
                <Button disabled={codeSent} loading={sending} onClick={handleSendCode}>
                  {codeSent ? t('accountBind.codeSent') : t('accountBind.sendVcode')}
                </Button>
              </div>
            </Form.Item>
          </Form>
        </div>
      </Drawer>
    </>
  );
};

export default AccountBind;
