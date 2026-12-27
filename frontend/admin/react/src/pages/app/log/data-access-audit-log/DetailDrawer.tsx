import { Drawer, Tag, Typography } from 'antd';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  ClockCircleOutlined,
  CodeOutlined,
  DatabaseOutlined,
  GlobalOutlined,
  SafetyCertificateOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { auditservicev1_DataAccessAuditLog } from '@/api/generated/admin/service/v1';
import { formatDateTime } from '@go-wind/admin-react';
import {
  getAccessTypeMap,
  getDataCategoryMap,
  successToColor,
  successToName,
} from './constants';

interface DetailDrawerProps {
  open: boolean;
  data: auditservicev1_DataAccessAuditLog | null;
  onClose: () => void;
}

const SQL_KEYWORDS = new Set([
  'SELECT', 'FROM', 'WHERE', 'AND', 'OR', 'NOT', 'IN', 'IS', 'NULL', 'AS', 'ON',
  'JOIN', 'INNER', 'LEFT', 'RIGHT', 'FULL', 'OUTER', 'CROSS', 'INSERT', 'INTO',
  'VALUES', 'UPDATE', 'SET', 'DELETE', 'ORDER', 'BY', 'GROUP', 'HAVING', 'LIMIT',
  'OFFSET', 'ASC', 'DESC', 'DISTINCT', 'CASE', 'WHEN', 'THEN', 'ELSE', 'END',
  'COUNT', 'SUM', 'AVG', 'MIN', 'MAX', 'RETURNING', 'EXISTS', 'BETWEEN', 'LIKE',
  'ILIKE', 'TRUE', 'FALSE', 'UNION', 'ALL', 'WITH',
]);

const formatSql = (raw?: string): string => {
  if (!raw) return '';
  return raw
    .trim()
    .replace(/\s+/g, ' ')
    .replace(
      /\s+(FROM|WHERE|LEFT JOIN|RIGHT JOIN|INNER JOIN|FULL JOIN|OUTER JOIN|CROSS JOIN|JOIN|ORDER BY|GROUP BY|HAVING|LIMIT|OFFSET|VALUES|SET|RETURNING|UNION ALL|UNION)\b/gi,
      '\n$1',
    )
    .replace(/\s+(AND|OR)\b/gi, '\n  $1');
};

type SqlToken = { type: 'keyword' | 'ident' | 'string' | 'param' | 'number' | 'masked' | 'plain'; text: string };

const tokenizeSql = (sql: string): SqlToken[] => {
  const regex = /(\*\*\*|"(?:\\.|[^"])*"|'(?:\\.|[^'])*'|\$\d+|\b\d+(?:\.\d+)?\b|\b[A-Za-z_][A-Za-z0-9_]*\b)/g;
  const tokens: SqlToken[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = regex.exec(sql)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ type: 'plain', text: sql.slice(lastIndex, match.index) });
    }
    const text = match[0];
    if (text === '***') {
      tokens.push({ type: 'masked', text });
    } else if (text.startsWith('"')) {
      tokens.push({ type: 'ident', text });
    } else if (text.startsWith("'")) {
      tokens.push({ type: 'string', text });
    } else if (text.startsWith('$')) {
      tokens.push({ type: 'param', text });
    } else if (/^\d/.test(text)) {
      tokens.push({ type: 'number', text });
    } else if (SQL_KEYWORDS.has(text.toUpperCase())) {
      tokens.push({ type: 'keyword', text });
    } else {
      tokens.push({ type: 'plain', text });
    }
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < sql.length) {
    tokens.push({ type: 'plain', text: sql.slice(lastIndex) });
  }
  return tokens;
};

const SQL_TOKEN_CLASS: Record<SqlToken['type'], string> = {
  keyword: 'font-semibold text-blue-600 dark:text-sky-400',
  ident: 'text-slate-700 dark:text-slate-200',
  string: 'text-emerald-600 dark:text-emerald-400',
  param: 'font-semibold text-amber-600 dark:text-amber-400',
  number: 'text-amber-600 dark:text-amber-300',
  masked: 'rounded bg-rose-500/15 px-1 font-semibold text-rose-600 dark:text-rose-400',
  plain: 'text-slate-600 dark:text-slate-300',
};

const SqlBlock = ({ label, value }: { label: string; value?: string }) => {
  const formatted = formatSql(value);
  const tokens = formatted ? tokenizeSql(formatted) : [];
  return (
    <div className="min-w-0">
      <div className="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
        <span>{label}</span>
        {value ? (
          <Typography.Text
            copyable={{ text: formatted || value }}
            className="!m-0 !text-xs !text-slate-400"
          />
        ) : null}
      </div>
      {formatted ? (
        <div className="max-h-60 overflow-auto rounded-md border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]">
          <pre className="m-0 whitespace-pre-wrap break-words font-mono text-xs leading-6">
            {tokens.map((tok, i) => (
              <span key={i} className={SQL_TOKEN_CLASS[tok.type]}>
                {tok.text}
              </span>
            ))}
          </pre>
        </div>
      ) : (
        <div className="text-sm text-slate-400">-</div>
      )}
    </div>
  );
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
}) => (
  <div className="min-w-0">
    <div className="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
      <span>{label}</span>
      {value ? (
        <Typography.Text
          copyable={{ text: value }}
          className="!m-0 !text-xs !text-slate-400"
        />
      ) : null}
    </div>
    {value ? (
      <div className="max-h-60 overflow-auto rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]">
        {pre ? (
          <pre className="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200">
            {value}
          </pre>
        ) : (
          <span className="break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200">
            {value}
          </span>
        )}
      </div>
    ) : (
      <div className="text-sm text-slate-400">-</div>
    )}
  </div>
);

/**
 * 数据访问审计日志详情抽屉（只读）。
 * 顶部访问摘要条 + 分区卡片（基本信息 / SQL 详情 / 防篡改与签名）。
 */
const DataAccessAuditLogDetailDrawer = ({ open, data, onClose }: DetailDrawerProps) => {
  const { t } = useTranslation('data-access-audit-log');
  const accessTypeMap = getAccessTypeMap(t);
  const dataCategoryMap = getDataCategoryMap(t);

  const accessCfg = data?.accessType
    ? accessTypeMap[data.accessType as keyof typeof accessTypeMap]
    : undefined;
  const categoryCfg = data?.dataCategory
    ? dataCategoryMap[data.dataCategory as keyof typeof dataCategoryMap]
    : undefined;
  const isSuccess = data?.success === true;
  const isFailure = data?.success === false;
  const sensitiveText =
    data?.sensitiveLevel && data.sensitiveLevel !== 'SENSITIVE_LEVEL_UNSPECIFIED'
      ? t(`sensitiveLevel.${data.sensitiveLevel}`)
      : '-';

  return (
    <Drawer
      open={open}
      onClose={onClose}
      size={740}
      title={t('common:modal.view', { moduleName: t('title') })}
      destroyOnHidden
    >
      <div className="flex flex-col gap-4">
        {/* 顶部访问摘要条 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex min-w-0 flex-wrap items-center gap-2">
              {accessCfg ? (
                <Tag color={accessCfg.color} variant="filled" className="!m-0">
                  {accessCfg.text}
                </Tag>
              ) : data?.accessType ? (
                <Tag variant="filled" className="!m-0">
                  {data.accessType}
                </Tag>
              ) : null}
              <span className="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
                {data?.tableName || '-'}
              </span>
              {categoryCfg ? (
                <Tag color={categoryCfg.color} variant="filled" className="!m-0">
                  {categoryCfg.text}
                </Tag>
              ) : null}
            </div>

            <div className="flex items-center gap-2">
              {isSuccess || isFailure ? (
                <Tag
                  icon={isSuccess ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
                  color={successToColor(data?.success)}
                  variant="filled"
                  className="!m-0"
                >
                  {successToName(t, data?.success)}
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
            {data?.dataSource ? (
              <span className="inline-flex items-center gap-1 font-mono">
                <DatabaseOutlined />
                {data.dataSource}
              </span>
            ) : null}
            <span className="inline-flex items-center gap-1 font-mono">
              <GlobalOutlined />
              {data?.ipAddress || '-'}
            </span>
          </div>
        </div>

        {/* 基本信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <DatabaseOutlined className="text-slate-400" />
            {t('sectionBasic')}
          </div>
          <div className="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
            <FieldItem label={t('tableName')}>
              <span className="font-mono">{data?.tableName || '-'}</span>
            </FieldItem>
            <FieldItem label={t('sensitiveLevel')}>{sensitiveText}</FieldItem>
            <FieldItem label={t('affectedRows')}>
              <span className="font-mono">{data?.affectedRows ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('username')}>{data?.username || '-'}</FieldItem>
            <FieldItem label={t('userId')}>
              <span className="font-mono">{data?.userId ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('tenantName')}>{data?.tenantName || '-'}</FieldItem>
            <FieldItem label={t('dataSource')}>
              <span className="font-mono">{data?.dataSource || '-'}</span>
            </FieldItem>
            <FieldItem label={t('dbUser')}>{data?.dbUser || '-'}</FieldItem>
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
            <FieldItem label={t('dataId')}>
              <span className="font-mono">{data?.dataId || '-'}</span>
            </FieldItem>
            <FieldItem label={t('businessPurpose')} className="col-span-2">
              {data?.businessPurpose || '-'}
            </FieldItem>
          </div>
        </div>

        {/* SQL 详情 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <CodeOutlined className="text-slate-400" />
            {t('sectionData')}
          </div>
          <SqlBlock label={t('sqlText')} value={data?.sqlText} />
          <div className="mt-4 grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-3">
            <FieldItem label={t('dataMasked')}>
              {data?.dataMasked === true ? (
                <Tag color="success" variant="filled" className="!m-0">
                  {t('dataMasked.true')}
                </Tag>
              ) : data?.dataMasked === false ? (
                <Tag variant="filled" className="!m-0">
                  {t('dataMasked.false')}
                </Tag>
              ) : (
                '-'
              )}
            </FieldItem>
            <FieldItem label={t('maskingRules')}>
              <span className="font-mono text-xs">{data?.maskingRules || '-'}</span>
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
          </div>
          <div className="mt-4">
            <CodeBlock label={t('sqlDigest')} value={data?.sqlDigest} />
          </div>
        </div>

        {/* 防篡改与签名 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <SafetyCertificateOutlined className="text-slate-400" />
            {t('sectionOther')}
          </div>
          <div className="flex flex-col gap-3">
            <CodeBlock label={t('logHash')} value={data?.logHash} />
            <CodeBlock label={t('signature')} value={data?.signature} />
          </div>
        </div>
      </div>
    </Drawer>
  );
};

export default DataAccessAuditLogDetailDrawer;
