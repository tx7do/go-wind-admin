import { Tag, Typography, Spin } from 'antd';
import { useTranslation } from 'react-i18next';
import {
  MailOutlined,
  PhoneOutlined,
  TeamOutlined,
  ClockCircleOutlined,
  FileTextOutlined,
} from '@ant-design/icons';
import type { identityservicev1_User as User } from '@/api/generated/admin/service/v1';
import { useGetUser } from '@/api/hooks/user';
import { getGenderMap, getUserStatusMap } from '../constants';
import {
  formatDateTime,
  useUserStore,
  isFieldHidden,
} from '@go-wind/admin-react';
import { UserAvatar } from '@/components/common/UserAvatar';

interface BasicInfoPageProps {
  userId: string | undefined; // uint64 → proto3 JSON 下为字符串
}

interface InfoRowProps {
  label: string;
  children: React.ReactNode;
}

const InfoRow: React.FC<InfoRowProps> = ({ label, children }) => (
  <div className="flex items-start justify-between gap-4 py-2 text-sm">
    <span className="shrink-0 text-slate-500 dark:text-slate-400">{label}</span>
    <div className="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
      {children}
    </div>
  </div>
);

/**
 * 用户详情 - 基本信息 Tab
 */
const BasicInfoPage: React.FC<BasicInfoPageProps> = ({ userId }) => {
  const { t } = useTranslation('user-detail');
  const { t: tUser } = useTranslation('user');
  const genderMap = getGenderMap(tUser);
  const statusMap = getUserStatusMap(tUser);
  const hiddenFieldEntries = useUserStore((s) => s.hiddenFields);

  const { data, isLoading } = useGetUser({ id: userId }, { enabled: !!userId } as any);

  if (isLoading) {
    return (
      <div className="flex justify-center p-12">
        <Spin size="large" />
      </div>
    );
  }

  const user = data as User | undefined;
  if (!user) return null;

  const statusConfig = statusMap[user.status || ''] || { text: user.status || '-', color: 'default' };
  const genderConfig = genderMap[user.gender || ''] || { text: '-', color: 'default' };

  return (
    <div className="space-y-4 p-5">
      {/* 顶部用户概览横幅 */}
      <div className="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="flex items-center gap-4">
          <UserAvatar user={user} size={72} fontSize={32} />
          <div className="space-y-1.5">
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-xl font-semibold text-slate-900 dark:text-slate-100">
                {user.realname || user.username}
              </span>
              {user.status && (
                <Tag color={statusConfig.color} className="!m-0">
                  {statusConfig.text}
                </Tag>
              )}
              <Tag color={genderConfig.color} className="!m-0">
                {genderConfig.text}
              </Tag>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <Typography.Text
                copyable={{ text: user.username || '' }}
                className="!mb-0 inline-flex items-center rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
              >
                @{user.username}
              </Typography.Text>
              {(user.roleNames || []).map((role) => (
                <Tag key={role} color="purple" className="!m-0">
                  {role}
                </Tag>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* 分组信息卡片（2×2 响应网格） */}
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        {/* 卡片 1：账号与联系方式 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            <MailOutlined />
            <span>{t('sectionAccountContact')}</span>
          </div>
          <div className="divide-y divide-slate-200/70 dark:divide-[#1e293b]">
            <InfoRow label={t('desc.nickname')}>
              {user.nickname || <span className="text-slate-400">-</span>}
            </InfoRow>
            {!isFieldHidden(hiddenFieldEntries, 'User', 'email') && (
              <InfoRow label={t('desc.email')}>
                {user.email ? (
                  <Typography.Text
                    copyable={{ text: user.email }}
                    className="!mb-0 font-mono text-xs text-slate-800 dark:text-slate-200"
                  >
                    {user.email}
                  </Typography.Text>
                ) : (
                  <span className="text-slate-400">-</span>
                )}
              </InfoRow>
            )}
            {!isFieldHidden(hiddenFieldEntries, 'User', 'mobile') && (
              <InfoRow label={t('desc.mobile')}>
                {user.mobile ? (
                  <Typography.Text
                    copyable={{ text: user.mobile }}
                    className="!mb-0 inline-flex items-center gap-1 font-mono text-xs tabular-nums text-slate-800 dark:text-slate-200"
                  >
                    <PhoneOutlined className="text-slate-400" />
                    {user.mobile}
                  </Typography.Text>
                ) : (
                  <span className="text-slate-400">-</span>
                )}
              </InfoRow>
            )}
            {!isFieldHidden(hiddenFieldEntries, 'User', 'region') && (
              <InfoRow label={t('desc.region')}>
                {user.region || <span className="text-slate-400">-</span>}
              </InfoRow>
            )}
            {!isFieldHidden(hiddenFieldEntries, 'User', 'address') && (
              <InfoRow label={t('desc.address')}>
                {user.address || <span className="text-slate-400">-</span>}
              </InfoRow>
            )}
          </div>
        </div>

        {/* 卡片 2：组织与权限 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            <TeamOutlined />
            <span>{t('sectionOrgPermission')}</span>
          </div>
          <div className="divide-y divide-slate-200/70 dark:divide-[#1e293b]">
            <InfoRow label={t('desc.tenantName')}>
              {user.tenantName || <span className="text-slate-400">-</span>}
            </InfoRow>
            <InfoRow label={t('desc.orgUnitName')}>
              {(user.orgUnitNames ?? []).length > 0 ? (
                <div className="flex flex-wrap justify-end gap-1">
                  {(user.orgUnitNames ?? []).map((org) => (
                    <Tag key={org} className="!m-0">
                      {org}
                    </Tag>
                  ))}
                </div>
              ) : (
                <span className="text-slate-400">-</span>
              )}
            </InfoRow>
            <InfoRow label={t('desc.positionName')}>
              {(user.positionNames ?? []).length > 0 ? (
                <div className="flex flex-wrap justify-end gap-1">
                  {(user.positionNames ?? []).map((pos) => (
                    <Tag key={pos} color="blue" className="!m-0">
                      {pos}
                    </Tag>
                  ))}
                </div>
              ) : (
                <span className="text-slate-400">-</span>
              )}
            </InfoRow>
            <InfoRow label={tUser('roleIds')}>
              {(user.roleNames ?? []).length > 0 ? (
                <div className="flex flex-wrap justify-end gap-1">
                  {(user.roleNames ?? []).map((role) => (
                    <Tag key={role} color="purple" className="!m-0">
                      {role}
                    </Tag>
                  ))}
                </div>
              ) : (
                <span className="text-slate-400">-</span>
              )}
            </InfoRow>
          </div>
        </div>

        {/* 卡片 3：登录与时间 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            <ClockCircleOutlined />
            <span>{t('sectionLoginTime')}</span>
          </div>
          <div className="divide-y divide-slate-200/70 dark:divide-[#1e293b]">
            <InfoRow label={t('desc.createdAt')}>
              <span className="font-mono text-xs tabular-nums">
                {formatDateTime(user.createdAt) || '-'}
              </span>
            </InfoRow>
            {!isFieldHidden(hiddenFieldEntries, 'User', 'lastLoginAt') && (
              <InfoRow label={t('desc.lastLoginAt')}>
                <span className="font-mono text-xs tabular-nums">
                  {formatDateTime(user.lastLoginAt) || '-'}
                </span>
              </InfoRow>
            )}
            {!isFieldHidden(hiddenFieldEntries, 'User', 'lastLoginIp') && (
              <InfoRow label={t('desc.lastLoginIp')}>
                {user.lastLoginIp ? (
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
            )}
          </div>
        </div>

        {/* 卡片 4：备注说明 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-2 flex items-center gap-2 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            <FileTextOutlined />
            <span>{t('sectionRemark')}</span>
          </div>
          <div className="py-2 text-sm leading-relaxed text-slate-700 dark:text-slate-300">
            {user.remark ? user.remark : <span className="text-slate-400">{t('noRemark')}</span>}
          </div>
        </div>
      </div>
    </div>
  );
};

export default BasicInfoPage;
