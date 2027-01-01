import { Drawer, Tag, Typography } from 'antd';
import {
  ClockCircleOutlined,
  DiffOutlined,
  GlobalOutlined,
  SafetyCertificateOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { auditservicev1_PermissionAuditLog } from '@/api/generated/admin/service/v1';
import { formatDateTime } from '@go-wind/admin-react';
import { getActionMap, getTargetTypeLabel } from './constants';

interface DetailDrawerProps {
  open: boolean;
  data: auditservicev1_PermissionAuditLog | null;
  onClose: () => void;
}

const formatMaybeJson = (raw?: string) => {
  if (!raw) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    // 非 JSON 原文直接回显
    return raw;
  }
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

const CodeBlock = ({
  label,
  value,
  pre = false,
}: {
  label: string;
  value?: string;
  pre?: boolean;
}) => {
  const display = pre ? formatMaybeJson(value) : value;
  return (
    <div className="min-w-0">
      <div className="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
        <span>{label}</span>
        {display ? (
          <Typography.Text
            copyable={{ text: display }}
            className="!m-0 !text-xs !text-slate-400"
          />
        ) : null}
      </div>
      {display ? (
        <div className="max-h-60 overflow-auto rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]">
          {pre ? (
            <pre className="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200">
              {display}
            </pre>
          ) : (
            <span className="break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200">
              {display}
            </span>
          )}
        </div>
      ) : (
        <div className="text-sm text-slate-400">-</div>
      )}
    </div>
  );
};

/**
 * 权限审计日志详情抽屉（只读）。
 * 顶部摘要条 + 分区卡片（基本信息 / 变更信息 / 防篡改与链路追踪）。
 */
const PermissionAuditLogDetailDrawer = ({ open, data, onClose }: DetailDrawerProps) => {
  const { t } = useTranslation('permission-audit-log');
  const actionMap = getActionMap(t);

  const actionCfg = data?.action
    ? actionMap[data.action as keyof typeof actionMap]
    : undefined;
  const isErrorReason = /failed|error|unauthorized|forbidden|denied/i.test(data?.reason || '');

  return (
    <Drawer
      open={open}
      onClose={onClose}
      size={740}
      title={t('common:modal.view', { moduleName: t('title') })}
      destroyOnHidden
    >
      <div className="flex flex-col gap-4">
        {/* 顶部摘要条 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex min-w-0 flex-wrap items-center gap-2">
              {actionCfg ? (
                <Tag color={actionCfg.color} variant="filled" className="!m-0">
                  {actionCfg.text}
                </Tag>
              ) : data?.action ? (
                <Tag variant="filled" className="!m-0">
                  {data.action}
                </Tag>
              ) : null}
              <span className="truncate text-base font-semibold text-slate-900 dark:text-slate-100">
                {data?.targetName || data?.targetType || '-'}
              </span>
              {data?.targetType ? (
                <span className="rounded-md border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-300">
                  {getTargetTypeLabel(t, data.targetType)}
                  {data.targetId != null ? ` #${data.targetId}` : ''}
                </span>
              ) : null}
            </div>
          </div>

          <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400">
            <span className="inline-flex items-center gap-1">
              <ClockCircleOutlined />
              {formatDateTime(data?.createdAt) || '-'}
            </span>
            <span className="inline-flex items-center gap-1">
              <UserOutlined />
              {data?.operatorName || '-'}
            </span>
            <span className="inline-flex items-center gap-1 font-mono">
              <GlobalOutlined />
              {data?.ipAddress || '-'}
            </span>
            <span className="font-mono">
              {t('tenantId')}: {data?.tenantId ?? '-'}
            </span>
          </div>
        </div>

        {/* 基本信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <UserOutlined className="text-slate-400" />
            {t('sectionBasic')}
          </div>

          {data?.reason ? (
            <div
              className={`mb-4 rounded-md border px-3 py-2 text-xs ${
                isErrorReason
                  ? 'border-red-200 bg-red-50 text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300'
                  : 'border-amber-200 bg-amber-50 text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-300'
              }`}
            >
              <span className="font-medium">{t('reason')}：</span>
              <span className="font-mono">{data.reason}</span>
            </div>
          ) : null}

          <div className="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
            <FieldItem label={t('targetType')}>
              <span className="font-mono">{data?.targetType || '-'}</span>
            </FieldItem>
            <FieldItem label={t('targetName')}>{data?.targetName || '-'}</FieldItem>
            <FieldItem label={t('targetId')}>
              <span className="font-mono">{data?.targetId ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('operatorName')}>{data?.operatorName || '-'}</FieldItem>
            <FieldItem label={t('operatorId')}>
              <span className="font-mono">{data?.operatorId ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('tenantId')}>
              <span className="font-mono">{data?.tenantId ?? '-'}</span>
            </FieldItem>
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
          </div>
        </div>

        {/* 变更信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <DiffOutlined className="text-slate-400" />
            {t('sectionChange')}
          </div>
          <div className="flex flex-col gap-3">
            <CodeBlock label={t('oldValue')} value={data?.oldValue} pre />
            <CodeBlock label={t('newValue')} value={data?.newValue} pre />
          </div>
        </div>

        {/* 防篡改与链路追踪 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <SafetyCertificateOutlined className="text-slate-400" />
            {t('sectionOther')}
          </div>
          <div className="flex flex-col gap-3">
            <CodeBlock label={t('requestId')} value={data?.requestId} />
            <CodeBlock label={t('logHash')} value={data?.logHash} />
            <CodeBlock label={t('signature')} value={data?.signature} />
          </div>
        </div>
      </div>
    </Drawer>
  );
};

export default PermissionAuditLogDetailDrawer;
