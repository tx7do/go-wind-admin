import { useNavigate } from 'react-router-dom';
import { Button, Form, Input, App } from 'antd';
import { useTranslation } from 'react-i18next';
import { useState } from 'react';
import { apiClient } from '@/api/client';

/**
 * 忘记密码页面：
 * 步骤 1 输入绑定的邮箱或手机号 → 发送验证码（邮箱走 SMTP，手机号走短信渠道）；
 * 步骤 2 输入验证码 + 新密码 → 重置成功跳登录页。
 */
const ForgotPassword = () => {
  const { t } = useTranslation('forgot-password');
  const navigate = useNavigate();
  const { message } = App.useApp();
  const [form] = Form.useForm();
  const [resetForm] = Form.useForm();
  const [step, setStep] = useState<1 | 2>(1);
  const [identifier, setIdentifier] = useState('');
  const [sending, setSending] = useState(false);
  const [resetting, setResetting] = useState(false);

  const sendCode = async (values: { identifier: string }) => {
    setSending(true);
    try {
      await apiClient.authenticationService.ForgotPassword({
        identifier: values.identifier,
      });
      setIdentifier(values.identifier);
      setStep(2);
      message.success(t('codeSent'));
    } catch (error: any) {
      console.error('forgot password send code failed:', error);
      message.error(error.message || t('sendFailed'));
    } finally {
      setSending(false);
    }
  };

  const resetByCode = async (values: { code: string; newPassword: string }) => {
    setResetting(true);
    try {
      await apiClient.authenticationService.ResetPasswordByCode({
        identifier,
        code: values.code,
        new_password: values.newPassword,
      });
      message.success(t('resetSuccess'));
      navigate('/auth/login');
    } catch (error: any) {
      console.error('reset password by code failed:', error);
      message.error(error.message || t('resetFailed'));
    } finally {
      setResetting(false);
    }
  };

  return (
    <div className="w-full max-w-[440px]">
      <div className="rounded-3xl border border-solid border-[color:var(--ant-color-border-secondary)] bg-[color:var(--ant-color-bg-container)] p-8 sm:p-9 shadow-[0_8px_30px_rgba(15,23,42,0.06)] dark:shadow-[0_12px_40px_rgba(0,0,0,0.45)]">
        <div className="mb-6">
          <h2 className="mb-1.5 text-[28px] font-bold leading-tight tracking-[-0.4px] text-[color:var(--ant-color-text)]">
            {t('title')}
          </h2>
          <p className="text-[14px] leading-relaxed text-[color:var(--gowind-secondary-text)]">
            {t('subtitle')}
          </p>
        </div>

        {step === 1 ? (
          <Form
            form={form}
            layout="vertical"
            requiredMark={false}
            size="large"
            onFinish={sendCode}
            className="login-form"
          >
            <Form.Item
              name="identifier"
              label={t('identifier')}
              className="login-form-item"
              rules={[{ required: true, message: t('requiredIdentifier') }]}
            >
              <Input placeholder={t('identifierPlaceholder')} className="h-11 rounded-lg" />
            </Form.Item>
            <Form.Item className="!mb-0 mt-5">
              <Button
                type="primary"
                htmlType="submit"
                size="large"
                block
                loading={sending}
                className="login-submit-btn"
              >
                {t('sendCode')}
              </Button>
            </Form.Item>
          </Form>
        ) : (
          <Form
            form={resetForm}
            layout="vertical"
            requiredMark={false}
            size="large"
            onFinish={resetByCode}
            className="login-form"
          >
            <Form.Item
              name="code"
              label={t('code')}
              className="login-form-item"
              rules={[{ required: true, message: t('requiredCode') }]}
            >
              <Input placeholder={t('codePlaceholder')} className="h-11 rounded-lg" />
            </Form.Item>
            <Form.Item
              name="newPassword"
              label={t('newPassword')}
              className="login-form-item"
              rules={[{ required: true, message: t('requiredNewPassword') }]}
            >
              <Input.Password
                placeholder={t('newPasswordPlaceholder')}
                className="h-11 rounded-lg"
              />
            </Form.Item>
            <Form.Item className="!mb-0 mt-5">
              <Button
                type="primary"
                htmlType="submit"
                size="large"
                block
                loading={resetting}
                className="login-submit-btn"
              >
                {t('reset')}
              </Button>
            </Form.Item>
          </Form>
        )}

        <div className="mt-5 text-center">
          <a
            className="gowind-auth-link text-[13px] hover:opacity-80 cursor-pointer"
            onClick={() => navigate('/auth/login')}
          >
            {t('backToLogin')}
          </a>
        </div>
      </div>
    </div>
  );
};

export default ForgotPassword;
