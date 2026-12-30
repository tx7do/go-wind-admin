import { useState } from 'react';
import { Form, Input, Select, Button, Tag, Typography, App, Upload, Segmented } from 'antd';
import { UploadOutlined, DeleteOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import type { identityservicev1_User as User } from '@/api/generated/admin/service/v1';
import {
  useGetUserProfile,
  useUpdateUserProfile,
  useUploadAvatar,
  useDeleteAvatar,
} from '@/api/hooks/user-profile';
import { formatDateTime } from '@go-wind/admin-react';
import { UserAvatar } from '@/components/common/UserAvatar';

interface InfoRowProps {
  label: string;
  children: React.ReactNode;
}

const InfoRow: React.FC<InfoRowProps> = ({ label, children }) => (
  <div className="flex items-start justify-between gap-3 py-2 text-xs">
    <span className="shrink-0 text-slate-500 dark:text-slate-400">{label}</span>
    <div className="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
      {children}
    </div>
  </div>
);

const BaseSetting = () => {
  const { t } = useTranslation(['profile', 'common']);
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [form] = Form.useForm();
  const [saving, setSaving] = useState(false);

  const { data: userData, isLoading } = useGetUserProfile();
  const user = userData as User | undefined | null;
  const { mutateAsync: uploadAvatar } = useUploadAvatar();
  const { mutateAsync: deleteAvatar } = useDeleteAvatar();

  const updateMutation = useUpdateUserProfile({
    onSuccess: () => {
      message.success(t('saveSuccess'));
      queryClient.invalidateQueries({ queryKey: ['getMe'] });
    },
    onError: (err: Error) => {
      console.error('Failed to update profile:', err);
      message.error(err.message || t('saveFailed'));
    },
  });

  const handleSave = async () => {
    try {
      const { email: _email, mobile: _mobile, ...profileValues } = await form.validateFields();
      if (!user?.id) return;
      setSaving(true);
      await updateMutation.mutateAsync({ id: user.id, values: profileValues });
    } catch (error) {
      console.error('Failed to save profile:', error);
    } finally {
      setSaving(false);
    }
  };

  /**
   * 头像上传：选中文件转 base64（剥离 dataURL 前缀）后提交。
   */
  const handleUploadAvatar = async (file: File) => {
    const reader = new FileReader();
    reader.addEventListener('load', async () => {
      try {
        const dataUrl = reader.result as string;
        const base64 = dataUrl.replace(/^data:[^;]+;base64,/, '');
        await uploadAvatar({ imageBase64: base64 });
        await queryClient.refetchQueries({ queryKey: ['getMe'] });
        message.success(t('avatarUploadSuccess'));
      } catch (error: any) {
        console.error('Failed to upload avatar:', error);
        message.error(error?.message || t('avatarUploadFailed'));
      }
    });
    reader.addEventListener('error', () => {
      console.error('Failed to read avatar file:', reader.error);
      message.error(t('avatarUploadFailed'));
    });
    reader.readAsDataURL(file);
    return false;
  };

  const beforeAvatarUpload = (file: File) => {
    const isImage = file.type.startsWith('image/');
    const withinSize = file.size / 1024 / 1024 < 5;
    if (!isImage) {
      message.error(t('avatarNotImage'));
      return false;
    }
    if (!withinSize) {
      message.error(t('avatarTooLarge'));
      return false;
    }
    return true;
  };

  const handleDeleteAvatar = async () => {
    try {
      await deleteAvatar();
      await queryClient.refetchQueries({ queryKey: ['getMe'] });
      message.success(t('avatarDeleted'));
    } catch (error: any) {
      console.error('Failed to delete avatar:', error);
      message.error(error?.message || t('avatarDeleteFailed'));
    }
  };

  if (isLoading) return null;

  return (
    <div className="flex flex-col gap-4 lg:flex-row lg:items-start">
      {/* 左侧表单区 */}
      <div className="min-w-0 flex-1 rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="mb-4 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
          {t('personalInfoSection')}
        </div>

        <Form
          form={form}
          layout="vertical"
          initialValues={{
            nickname: user?.nickname || '',
            realname: user?.realname || '',
            email: user?.email || '',
            mobile: user?.mobile || '',
            telephone: user?.telephone || '',
            gender: user?.gender || 'SECRET',
            region: user?.region || '',
            address: user?.address || '',
            description: user?.description || '',
            locale: user?.locale || undefined,
          }}
        >
          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <Form.Item name="nickname" label={t('field.nickname')}>
              <Input allowClear placeholder={t('common:placeholder.input')} />
            </Form.Item>
            <Form.Item name="realname" label={t('field.realname')}>
              <Input allowClear placeholder={t('common:placeholder.input')} />
            </Form.Item>
            <Form.Item name="email" label={t('field.email')}>
              <Input disabled className="font-mono" placeholder={t('common:placeholder.input')} />
            </Form.Item>
            <Form.Item name="mobile" label={t('field.mobile')}>
              <Input disabled className="font-mono tabular-nums" placeholder={t('common:placeholder.input')} />
            </Form.Item>
            <Form.Item name="telephone" label={t('field.telephone')}>
              <Input allowClear className="font-mono tabular-nums" placeholder={t('common:placeholder.input')} />
            </Form.Item>
            <Form.Item name="gender" label={t('field.gender')}>
              <Segmented
                options={[
                  { value: 'MALE', label: t('genderMap.MALE') },
                  { value: 'FEMALE', label: t('genderMap.FEMALE') },
                  { value: 'SECRET', label: t('genderMap.SECRET') },
                ]}
              />
            </Form.Item>
            <Form.Item name="region" label={t('field.region')}>
              <Input allowClear placeholder={t('common:placeholder.input')} />
            </Form.Item>
            <Form.Item name="locale" label={t('field.locale')}>
              <Select
                placeholder={t('common:placeholder.select')}
                allowClear
                options={[
                  { value: 'zh-CN', label: '中文' },
                  { value: 'en-US', label: 'English' },
                ]}
              />
            </Form.Item>
          </div>

          <Form.Item name="address" label={t('field.address')}>
            <Input allowClear placeholder={t('common:placeholder.input')} />
          </Form.Item>

          <Form.Item name="description" label={t('field.description')} className="!mb-5">
            <Input.TextArea rows={3} allowClear placeholder={t('common:placeholder.input')} />
          </Form.Item>

          <div className="flex justify-end border-t border-slate-200 pt-4 dark:border-[#243247]">
            <Button type="primary" loading={saving} onClick={handleSave}>
              {t('save')}
            </Button>
          </div>
        </Form>
      </div>

      {/* 右侧头像与账号概览卡片 */}
      <div className="w-full shrink-0 rounded-lg border border-slate-200 bg-slate-50/70 p-5 lg:w-[320px] dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="flex flex-col items-center border-b border-slate-200 pb-5 dark:border-[#243247]">
          <UserAvatar user={user} size={88} fontSize={36} />
          <div className="mt-3 text-base font-semibold text-slate-900 dark:text-slate-100">
            {user?.realname || user?.nickname || user?.username || '-'}
          </div>
          {user?.username && (
            <Typography.Text
              copyable={{ text: user.username }}
              className="!mb-0 mt-1 inline-flex items-center rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
            >
              @{user.username}
            </Typography.Text>
          )}
          <div className="mt-4 flex items-center gap-2">
            <Upload
              showUploadList={false}
              accept="image/*"
              beforeUpload={beforeAvatarUpload}
              customRequest={({ file }) => handleUploadAvatar(file as File)}
            >
              <Button type="primary" size="small" icon={<UploadOutlined />}>
                {t('button.uploadAvatar')}
              </Button>
            </Upload>
            {user?.avatar && (
              <Button danger size="small" icon={<DeleteOutlined />} onClick={handleDeleteAvatar}>
                {t('button.deleteAvatar')}
              </Button>
            )}
          </div>
        </div>

        <div className="mt-3 divide-y divide-slate-200/70 dark:divide-[#1e293b]">
          <InfoRow label={t('info.roleNames')}>
            {user?.roleNames?.length ? (
              <div className="flex flex-wrap justify-end gap-1">
                {user.roleNames.map((role) => (
                  <Tag key={role} color="purple" className="!m-0">
                    {role}
                  </Tag>
                ))}
              </div>
            ) : (
              <span className="text-slate-400">-</span>
            )}
          </InfoRow>
          <InfoRow label={t('info.orgUnitNames')}>
            {user?.orgUnitNames?.length ? (
              <div className="flex flex-wrap justify-end gap-1">
                {user.orgUnitNames.map((org) => (
                  <Tag key={org} className="!m-0">
                    {org}
                  </Tag>
                ))}
              </div>
            ) : (
              <span className="text-slate-400">-</span>
            )}
          </InfoRow>
          <InfoRow label={t('info.positionNames')}>
            {user?.positionNames?.length ? (
              <div className="flex flex-wrap justify-end gap-1">
                {user.positionNames.map((pos) => (
                  <Tag key={pos} color="blue" className="!m-0">
                    {pos}
                  </Tag>
                ))}
              </div>
            ) : (
              <span className="text-slate-400">-</span>
            )}
          </InfoRow>
          <InfoRow label={t('info.tenantName')}>
            {user?.tenantName || <span className="text-slate-400">-</span>}
          </InfoRow>
          <InfoRow label={t('info.lastLoginAt')}>
            <span className="font-mono tabular-nums">
              {formatDateTime(user?.lastLoginAt ?? '') || '-'}
            </span>
          </InfoRow>
          <InfoRow label={t('info.lastLoginIp')}>
            {user?.lastLoginIp ? (
              <Typography.Text
                copyable={{ text: user.lastLoginIp }}
                className="!mb-0 font-mono text-xs tabular-nums text-slate-800 dark:text-slate-200"
              >
                {user.lastLoginIp}
              </Typography.Text>
            ) : (
              <span className="text-slate-400">-</span>
            )}
          </InfoRow>
          <InfoRow label={t('info.createdAt')}>
            <span className="font-mono tabular-nums">
              {formatDateTime(user?.createdAt ?? '') || '-'}
            </span>
          </InfoRow>
        </div>
      </div>
    </div>
  );
};

export default BaseSetting;
