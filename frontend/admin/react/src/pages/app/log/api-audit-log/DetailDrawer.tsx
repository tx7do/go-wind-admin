import { Drawer, Tag, Typography } from 'antd';
import {
  ApiOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  ClockCircleOutlined,
  CodeOutlined,
  GlobalOutlined,
  LaptopOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { auditservicev1_ApiAuditLog } from '@/api/generated/admin/service/v1';
import { formatDateTime } from '@go-wind/admin-react';

interface DetailDrawerProps {
  open: boolean;
  data: auditservicev1_ApiAuditLog | null;
  onClose: () => void;
}

const METHOD_COLOR_MAP: Record<string, string> = {
  GET: 'blue',
  POST: 'green',
  PUT: 'orange',
  PATCH: 'gold',
  DELETE: 'red',
};

const formatGeoLocation = (province?: string, city?: string) => {
  const parts = [province, city].map((s) => (s || '').trim()).filter(Boolean);
  return Array.from(new Set(parts)).join(' ') || '-';
};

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
 * API 审计日志详情抽屉（只读）。
 * 顶部状态摘要条 + 分区卡片（基本信息 / 接口信息 / 设备信息 / 链路追踪与载荷）。
 */
const ApiAuditLogDetailDrawer = ({ open, data, onClose }: DetailDrawerProps) => {
  const { t } = useTranslation('api-audit-log');
  const isSuccess = data?.success === true;
  const isFailure = data?.success === false;
  const method = (data?.httpMethod || '').toUpperCase();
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
        {/* 顶部请求摘要条 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex min-w-0 items-center gap-2">
              {method ? (
                <Tag
                  color={METHOD_COLOR_MAP[method] || 'default'}
                  variant="filled"
                  className="!m-0 shrink-0 !font-mono !text-xs !font-semibold"
                >
                  {method}
                </Tag>
              ) : null}
              <span className="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
                {data?.path || '-'}
              </span>
            </div>

            <div className="flex items-center gap-2">
              {isSuccess || isFailure ? (
                <Tag
                  icon={isSuccess ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
                  color={isSuccess ? 'success' : 'error'}
                  variant="filled"
                  className="!m-0"
                >
                  {t(isSuccess ? 'success.true' : 'success.false')}
                  {data?.statusCode ? ` (${data.statusCode})` : ''}
                </Tag>
              ) : null}
              {data?.latencyMs != null ? (
                <span className="rounded-md border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200">
                  {data.latencyMs} ms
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
              {data?.username || '-'}
            </span>
            <span className="inline-flex items-center gap-1 font-mono">
              <GlobalOutlined />
              {data?.ipAddress || '-'}
            </span>
            {geoText !== '-' ? <span>{geoText}</span> : null}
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
            <FieldItem label={t('statusCode')}>
              <span className="font-mono">{data?.statusCode ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('latencyMs')}>
              <span className="font-mono">{data?.latencyMs ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('geoLocation')}>{geoText}</FieldItem>
          </div>
          <div className="mt-4">
            <CodeBlock label={t('requestUri')} value={data?.requestUri} />
          </div>
        </div>

        {/* 接口信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <ApiOutlined className="text-slate-400" />
            {t('sectionApi')}
          </div>
          <div className="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2">
            <FieldItem label={t('apiModule')}>{data?.apiModule || '-'}</FieldItem>
            <FieldItem label={t('apiDescription')}>{data?.apiDescription || '-'}</FieldItem>
          </div>
          <div className="mt-4 flex flex-col gap-3">
            <CodeBlock label={t('apiOperation')} value={data?.apiOperation} />
            <CodeBlock label={t('referer')} value={data?.referer} />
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

        {/* 链路追踪与载荷 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <CodeOutlined className="text-slate-400" />
            {t('sectionOther')}
          </div>

          {data?.reason ? (
            <div className="mb-4 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300">
              <span className="font-medium">{t('reason')}：</span>
              {data.reason}
            </div>
          ) : null}

          <div className="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-3">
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
            <FieldItem label={t('spanId')}>
              {data?.spanId ? (
                <Typography.Text
                  copyable={{ text: data.spanId }}
                  className="!font-mono !text-xs !text-slate-700 dark:!text-slate-200"
                >
                  {data.spanId}
                </Typography.Text>
              ) : (
                '-'
              )}
            </FieldItem>
          </div>

          <div className="mt-4 flex flex-col gap-3">
            <CodeBlock label={t('logHash')} value={data?.logHash} />
            <CodeBlock label={t('signature')} value={data?.signature} />
            <CodeBlock label={t('requestBody')} value={data?.requestBody} pre />
            <CodeBlock label={t('requestHeader')} value={data?.requestHeader} pre />
            <CodeBlock label={t('response')} value={data?.response} pre />
          </div>
        </div>
      </div>
    </Drawer>
  );
};

export default ApiAuditLogDetailDrawer;
