import { useState } from 'react';
import { Button, Tabs, Popconfirm, App, theme } from 'antd';
import {
  ArrowLeftOutlined,
  UserOutlined,
  LoginOutlined,
  AuditOutlined,
  MailOutlined,
} from '@ant-design/icons';
import { useNavigate, useParams } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { useGetUser, useUpdateUser } from '@/api/hooks/user';
import { queryClient } from '@go-wind/admin-react';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { TabEnum } from './types';
import BasicInfoPage from './BasicInfoPage';
import LoginLogPage from './LoginLogPage';
import ApiLogPage from './ApiLogPage';
import InternalMessagePage from './InternalMessagePage';
import EditPasswordModal from './EditPasswordModal';

/**
 * 用户详情页面
 */
const UserDetail = () => {
  const { t } = useTranslation('user-detail');
  const navigate = useNavigate();
  const { message } = App.useApp();

  const { id } = useParams<{ id: string }>();
  const userId = id || undefined;

  const [activeTab, setActiveTab] = useState<string>(TabEnum.BASIC_INFO);
  const [passwordModalOpen, setPasswordModalOpen] = useState(false);

  const { data: userData } = useGetUser({ id: userId }, { enabled: !!userId } as any);
  const isDisabled = (userData as any)?.status === 'DISABLED';

  // 启用 / 禁用账户
  const statusMutation = useUpdateUser({
    onSuccess: () => {
      message.success(isDisabled ? t('common:notification.updateSuccess') : t('banSuccess'));
      queryClient.invalidateQueries({ queryKey: ['getUser'] });
    },
    onError: (error: Error) => {
      message.error(error.message || (isDisabled ? t('common:notification.updateFailed') : t('banFailed')));
    },
  });

  const handleToggleAccountStatus = () => {
    if (!userId) return;
    statusMutation.mutate({
      id: userId,
      values: { status: isDisabled ? 'NORMAL' : 'DISABLED' },
    });
  };

  const { token } = theme.useToken();

  const goBack = () => {
    navigate('/opm/users');
  };

  return (
    <ContentContainer heightMode="fixed" padding="0" bottomMargin={0}>
      <div
        style={{
          flex: 1,
          minHeight: 0,
          display: 'flex',
          flexDirection: 'column',
          overflow: 'hidden',
        }}
      >
        {/* 全宽贴边页头（标题 + 操作 + Tabs） */}
        <div
          style={{
            flexShrink: 0,
            backgroundColor: token.colorBgContainer,
            borderBottom: `1px solid ${token.colorBorderSecondary}`,
          }}
        >
          {/* 顶部操作栏 */}
          <div
            style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              padding: '10px 20px',
              borderBottom: `1px solid ${token.colorBorderSecondary}`,
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
              <Button type="text" icon={<ArrowLeftOutlined />} onClick={goBack} />
              <span style={{ fontSize: 16, fontWeight: 600, color: token.colorTextHeading }}>
                {t('title')}
              </span>
            </div>
            <div style={{ display: 'flex', gap: 8 }}>
              <Popconfirm
                title={isDisabled ? t('enableConfirmTitle') : t('banConfirmTitle')}
                description={isDisabled ? t('enableConfirmDesc') : t('banConfirmDesc')}
                onConfirm={handleToggleAccountStatus}
                okText={t('common:button.ok')}
                cancelText={t('common:button.cancel')}
              >
                <Button danger={!isDisabled} loading={statusMutation.isPending}>
                  {isDisabled ? t('enableAccount') : t('button.banAccount')}
                </Button>
              </Popconfirm>
              <Button type="primary" onClick={() => setPasswordModalOpen(true)}>
                {t('button.editPassword')}
              </Button>
            </div>
          </div>

          {/* Tabs 导航 */}
          <div style={{ padding: '0 20px' }}>
            <Tabs
              activeKey={activeTab}
              onChange={setActiveTab}
              style={{ marginBottom: 0 }}
              tabBarStyle={{ marginBottom: 0, borderBottom: 'none' }}
              items={[
                {
                  key: TabEnum.BASIC_INFO,
                  label: (
                    <span className="inline-flex items-center gap-1.5">
                      <UserOutlined />
                      {t('tab.basicInfo')}
                    </span>
                  ),
                },
                {
                  key: TabEnum.LOGIN_LOG,
                  label: (
                    <span className="inline-flex items-center gap-1.5">
                      <LoginOutlined />
                      {t('tabLoginLogs')}
                    </span>
                  ),
                },
                {
                  key: TabEnum.API_AUDIT_LOG,
                  label: (
                    <span className="inline-flex items-center gap-1.5">
                      <AuditOutlined />
                      {t('tab.apiAuditLog')}
                    </span>
                  ),
                },
                {
                  key: TabEnum.INTERNAL_MESSAGE,
                  label: (
                    <span className="inline-flex items-center gap-1.5">
                      <MailOutlined />
                      {t('tab.internalMessage')}
                    </span>
                  ),
                },
              ]}
            />
          </div>
        </div>

        {/* Tab 内容区 */}
        <div
          style={{
            flex: 1,
            minHeight: 0,
            padding: '16px 20px',
            overflow: 'hidden',
            display: 'flex',
            flexDirection: 'column',
          }}
        >
          {activeTab === TabEnum.BASIC_INFO ? (
            <div
              style={{
                flex: 1,
                minHeight: 0,
                overflow: 'auto',
                borderRadius: token.borderRadiusLG,
                border: `1px solid ${token.colorBorderSecondary}`,
                backgroundColor: token.colorBgContainer,
              }}
            >
              <BasicInfoPage userId={userId} />
            </div>
          ) : (
            <div style={{ flex: 1, minHeight: 0, overflow: 'hidden', display: 'flex', flexDirection: 'column' }}>
              {activeTab === TabEnum.LOGIN_LOG && <LoginLogPage userId={userId} />}
              {activeTab === TabEnum.API_AUDIT_LOG && <ApiLogPage userId={userId} />}
              {activeTab === TabEnum.INTERNAL_MESSAGE && <InternalMessagePage userId={userId} />}
            </div>
          )}
        </div>
      </div>

      <EditPasswordModal
        open={passwordModalOpen}
        userId={userId}
        onClose={() => setPasswordModalOpen(false)}
      />
    </ContentContainer>
  );
};

export default UserDetail;
