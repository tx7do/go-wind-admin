import { useMemo, useState } from 'react';
import { Form, Input, Button, App } from 'antd';
import { LockOutlined, CheckCircleFilled, CloseCircleOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useAuthStore } from '@go-wind/admin-react';
import { useChangePassword } from '@/api/hooks/user-profile';

function evaluatePasswordStrength(pwd: string, t: (k: string) => string) {
  const rules = [
    { key: 'len', label: t('ruleLen8'), ok: pwd.length >= 8 },
    { key: 'letter', label: t('ruleLetter'), ok: /[A-Za-z]/.test(pwd) },
    { key: 'digit', label: t('ruleDigit'), ok: /\d/.test(pwd) },
    { key: 'special', label: t('ruleSpecial'), ok: /[^A-Za-z0-9]/.test(pwd) },
  ];
  const score = rules.filter((r) => r.ok).length;
  const meta =
    score <= 1
      ? { text: t('strengthWeak'), color: 'bg-rose-500', textColor: 'text-rose-500' }
      : score === 2
        ? { text: t('strengthFair'), color: 'bg-amber-500', textColor: 'text-amber-500' }
        : score === 3
          ? { text: t('strengthStrong'), color: 'bg-blue-500', textColor: 'text-blue-500' }
          : { text: t('strengthVeryStrong'), color: 'bg-emerald-500', textColor: 'text-emerald-500' };
  return { rules, score, meta };
}

const EditPassword = () => {
  const { t } = useTranslation('profile');
  const { message } = App.useApp();
  const [form] = Form.useForm();
  const [changingPwd, setChangingPwd] = useState(false);
  const [newPwdValue, setNewPwdValue] = useState('');

  const strength = useMemo(() => evaluatePasswordStrength(newPwdValue, t), [newPwdValue, t]);

  const changePwdMutation = useChangePassword({
    onSuccess: () => {
      message.success(t('changePasswordSuccess'));
      form.resetFields();
      setNewPwdValue('');
      useAuthStore.getState().forceLogout();
    },
    onError: (err: Error) => {
      console.error('Failed to change password:', err);
      message.error(err.message || t('changePasswordFailed'));
    },
  });

  const handleChangePassword = async () => {
    try {
      const values = await form.validateFields();
      if (values.newPassword !== values.confirmPassword) {
        message.error(t('passwordMismatch'));
        return;
      }
      setChangingPwd(true);
      await changePwdMutation.mutateAsync({
        oldPassword: values.oldPassword,
        newPassword: values.newPassword,
      });
    } catch (error) {
      console.error('Failed to change password:', error);
    } finally {
      setChangingPwd(false);
    }
  };

  return (
    <div className="max-w-[540px] rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
      <div className="mb-4 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
        <LockOutlined />
        <span>{t('editPasswordTitle')}</span>
      </div>

      <Form form={form} layout="vertical">
        <Form.Item
          name="oldPassword"
          label={t('oldPassword')}
          rules={[{ required: true, message: t('requiredOldPassword') }]}
        >
          <Input.Password placeholder={t('oldPasswordPlaceholder')} />
        </Form.Item>

        <Form.Item
          name="newPassword"
          label={t('newPassword')}
          rules={[{ required: true, message: t('requiredNewPassword') }]}
        >
          <Input.Password
            placeholder={t('newPasswordPlaceholder')}
            onChange={(e) => setNewPwdValue(e.target.value)}
          />
        </Form.Item>

        {newPwdValue && (
          <div className="mb-4 rounded-md border border-slate-200 bg-white/80 p-3 dark:border-[#243247] dark:bg-[#131c2e]">
            <div className="mb-2 flex items-center justify-between text-xs">
              <span className="text-slate-500 dark:text-slate-400">{t('passwordStrength')}</span>
              <span className={`font-medium ${strength.meta.textColor}`}>{strength.meta.text}</span>
            </div>
            <div className="mb-2.5 grid grid-cols-4 gap-1.5">
              {[1, 2, 3, 4].map((idx) => (
                <div
                  key={idx}
                  className={`h-1.5 rounded-full transition-colors ${
                    idx <= strength.score
                      ? strength.meta.color
                      : 'bg-slate-200 dark:bg-slate-700/60'
                  }`}
                />
              ))}
            </div>
            <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs">
              {strength.rules.map((rule) => (
                <span
                  key={rule.key}
                  className={`inline-flex items-center gap-1 ${
                    rule.ok
                      ? 'text-emerald-600 dark:text-emerald-400'
                      : 'text-slate-400 dark:text-slate-500'
                  }`}
                >
                  {rule.ok ? <CheckCircleFilled /> : <CloseCircleOutlined />}
                  {rule.label}
                </span>
              ))}
            </div>
          </div>
        )}

        <Form.Item
          name="confirmPassword"
          label={t('confirmPassword')}
          rules={[{ required: true, message: t('requiredConfirmPassword') }]}
          className="!mb-5"
        >
          <Input.Password placeholder={t('confirmPasswordPlaceholder')} />
        </Form.Item>

        <div className="flex items-center justify-between border-t border-slate-200 pt-4 dark:border-[#243247]">
          <span className="text-xs text-slate-500 dark:text-slate-400">
            {t('reloginAfterChange')}
          </span>
          <Button type="primary" loading={changingPwd} onClick={handleChangePassword}>
            {t('changePassword')}
          </Button>
        </div>
      </Form>
    </div>
  );
};

export default EditPassword;
