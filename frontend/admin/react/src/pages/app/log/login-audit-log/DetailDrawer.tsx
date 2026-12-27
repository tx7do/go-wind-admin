import { Drawer, Tag, Typography } from 'antd';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  ClockCircleOutlined,
  GlobalOutlined,
  LaptopOutlined,
  SafetyCertificateOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { auditservicev1_LoginAuditLog } from '@/api/generated/admin/service/v1';
import { formatDateTime } from '@go-wind/admin-react';
import { getStatusMap, getActionTypeMap, getRiskLevelMap } from './constants';

interface DetailDrawerProps {
  open: boolean;
  data: auditservicev1_LoginAuditLog | null;
  onClose: () => void;
}

const formatGeoLocation = (province?: string, city?: string) => {
  const parts = [province, city]
    .map((s) => (s || '').trim())
    .filter(Boolean);
  return Array.from(new Set(parts)).join(' ') || '-';
};

const FieldItem = ({
  label,
  children,
  className = '',
}: {
  label: string;
  children: React.ReactNode;
  className?: string;
}) => (
  <div className={`min-w-0 ${className}`}>
    <div className="mb-1 text-xs text-slate-500 dark:text-slate-400">{label}</div>
    <div className="text-sm text-slate-800 dark:text-slate-100">{children}</div>
  </div>
);

const CodeBlock = ({ label, value }: { label: string; value?: string }) => (
  <div className="min-w-0">
    <div className="mb-1 text-xs text-slate-500 dark:text-slate-400">{label}</div>
    {value ? (
      <div className="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]">
        <Typography.Text
          copyable={{ text: value }}
          className="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
        >
          {value}
        </Typography.Text>
      </div>
    ) : (
      <div className="text-sm text-slate-400">-</div>
    )}
  </div>
);

/**
 * 登录审计日志详情抽屉（只读）。
 * 顶部状态摘要条 + 分区卡片（基本信息 / 设备信息 / 安全与链路追踪），
 * 解决 Descriptions 边框表在窄列下的标签换行与列宽失衡问题。
 */
const LoginAuditLogDetailDrawer = ({ open, data, onClose }: DetailDrawerProps) => {
  const { t } = useTranslation('login-audit-log');
  const statusMap = getStatusMap(t);
  const actionTypeMap = getActionTypeMap(t);
  const riskLevelMap = getRiskLevelMap(t);

  const statusCfg = data?.status
    ? statusMap[data.status as keyof typeof statusMap]
    : undefined;
  const actionCfg = data?.actionType
    ? actionTypeMap[data.actionType as keyof typeof actionTypeMap]
    : undefined;
  const riskCfg = data?.riskLevel
    ? riskLevelMap[data.riskLevel as keyof typeof riskLevelMap]
    : undefined;
  const isSuccess = data?.status === 'SUCCESS';
  const geoText = formatGeoLocation(data?.geoLocation?.province, data?.geoLocation?.city);

  return (
    <Drawer
      open={open}
      onClose={onClose}
      size={740}
      title={t('common:modal.view', { moduleName: t('title') })}
      destroyOnHidden
    >
      <div className="flex flex-col gap-4">
        {/* 顶部状态摘要条 */}
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70">
          <div className="flex min-w-0 items-center gap-3">
            <div
              className={`flex size-10 shrink-0 items-center justify-center rounded-lg text-lg ${
                isSuccess
                  ? 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400'
                  : 'bg-red-500/15 text-red-600 dark:text-red-400'
              }`}
            >
              {isSuccess ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
            </div>
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <span className="truncate text-base font-semibold text-slate-900 dark:text-slate-100">
                  {data?.username || '-'}
                </span>
                {statusCfg ? (
                  <Tag color={statusCfg.color} variant="filled" className="!m-0">
                    {statusCfg.text}
                  </Tag>
                ) : null}
                {actionCfg ? (
                  <Tag color={actionCfg.color} variant="filled" className="!m-0">
                    {actionCfg.text}
                  </Tag>
                ) : null}
              </div>
              <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-500 dark:text-slate-400">
                <span className="inline-flex items-center gap-1">
                  <ClockCircleOutlined />
                  {formatDateTime(data?.createdAt) || '-'}
                </span>
                <span className="inline-flex items-center gap-1 font-mono">
                  <GlobalOutlined />
                  {data?.ipAddress || '-'}
                </span>
                {geoText !== '-' ? <span>{geoText}</span> : null}
              </div>
            </div>
          </div>

          <div className="flex items-center gap-2">
            {riskCfg ? (
              <Tag color={riskCfg.color} variant="filled" className="!m-0">
                {t('riskLevel')}: {riskCfg.text}
              </Tag>
            ) : null}
            <span className="rounded-md border border-slate-200 bg-white px-2.5 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200">
              {t('riskScore')}: {data?.riskScore ?? 0}
            </span>
          </div>
        </div>

        {/* 基本信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <UserOutlined className="text-slate-400" />
            {t('sectionBasic')}
          </div>
          <div className="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
            <FieldItem label={t('username')}>{data?.username || '-'}</FieldItem>
            <FieldItem label={t('userId')}>
              <span className="font-mono">{data?.userId ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('tenantName')}>{data?.tenantName || '-'}</FieldItem>
            <FieldItem label={t('loginMethod')}>{data?.loginMethod || '-'}</FieldItem>
            <FieldItem label={t('ipAddress')}>
              {data?.ipAddress ? (
                <Typography.Text
                  copyable={{ text: data.ipAddress }}
                  className="!font-mono !text-sm !text-slate-800 dark:!text-slate-100"
                >
                  {data.ipAddress}
                </Typography.Text>
              ) : (
                '-'
              )}
            </FieldItem>
            <FieldItem label={t('geoLocation')}>{geoText}</FieldItem>
          </div>
        </div>

        {/* 设备信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <LaptopOutlined className="text-slate-400" />
            {t('sectionDevice')}
          </div>
          <div className="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
            <FieldItem label={t('platform')}>{data?.deviceInfo?.platform || '-'}</FieldItem>
            <FieldItem label={t('osName')}>{data?.deviceInfo?.osName || '-'}</FieldItem>
            <FieldItem label={t('browserName')}>{data?.deviceInfo?.browserName || '-'}</FieldItem>
          </div>
          <div className="mt-4">
            <CodeBlock label={t('userAgent')} value={data?.deviceInfo?.userAgent} />
          </div>
        </div>

        {/* 安全与链路追踪 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <SafetyCertificateOutlined className="text-slate-400" />
            {t('sectionOther')}
          </div>

          {data?.failureReason ? (
            <div className="mb-4 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300">
              <span className="font-medium">{t('failureReason')}：</span>
              {data.failureReason}
            </div>
          ) : null}

          <div className="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2">
            <FieldItem label={t('mfaStatus')}>{data?.mfaStatus || '-'}</FieldItem>
            <FieldItem label={t('sessionId')}>
              {data?.sessionId ? (
                <Typography.Text
                  copyable={{ text: data.sessionId }}
                  className="!font-mono !text-xs !text-slate-700 dark:!text-slate-200"
                >
                  {data.sessionId}
                </Typography.Text>
              ) : (
                '-'
              )}
            </FieldItem>
            <FieldItem label={t('requestId')}>
              {data?.requestId ? (
                <Typography.Text
                  copyable={{ text: data.requestId }}
                  className="!font-mono !text-xs !text-slate-700 dark:!text-slate-200"
                >
                  {data.requestId}
                </Typography.Text>
              ) : (
                '-'
              )}
            </FieldItem>
            <FieldItem label={t('traceId')}>
              {data?.traceId ? (
                <Typography.Text
                  copyable={{ text: data.traceId }}
                  className="!font-mono !text-xs !text-slate-700 dark:!text-slate-200"
                >
                  {data.traceId}
                </Typography.Text>
              ) : (
                '-'
              )}
            </FieldItem>
          </div>

          <div className="mt-4">
            <div className="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
              {t('riskFactors')}
            </div>
            {data?.riskFactors && data.riskFactors.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {data.riskFactors.map((factor, idx) => (
                  <Tag key={idx} variant="filled" className="!m-0">
                    {t(`riskFactor.${factor}`, { defaultValue: factor })}
                  </Tag>
                ))}
              </div>
            ) : (
              <span className="text-sm text-slate-400">-</span>
            )}
          </div>

          <div className="mt-4 flex flex-col gap-3">
            <CodeBlock label={t('logHash')} value={data?.logHash} />
            <CodeBlock label={t('signature')} value={data?.signature} />
          </div>
        </div>
      </div>
    </Drawer>
  );
};

export default LoginAuditLogDetailDrawer;
