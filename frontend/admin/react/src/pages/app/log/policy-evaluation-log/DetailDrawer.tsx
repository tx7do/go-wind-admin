import { Drawer, Tag, Typography } from 'antd';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  ClockCircleOutlined,
  CodeOutlined,
  GlobalOutlined,
  SafetyCertificateOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { permissionservicev1_PolicyEvaluationLog } from '@/api/generated/admin/service/v1';
import { formatDateTime } from '@go-wind/admin-react';

interface DetailDrawerProps {
  open: boolean;
  data: permissionservicev1_PolicyEvaluationLog | null;
  onClose: () => void;
}

const METHOD_COLOR_MAP: Record<string, string> = {
  GET: 'blue',
  POST: 'green',
  PUT: 'orange',
  PATCH: 'gold',
  DELETE: 'red',
};

const SQL_KEYWORDS = new Set([
  'SELECT', 'FROM', 'WHERE', 'AND', 'OR', 'NOT', 'IN', 'IS', 'NULL', 'AS', 'ON',
  'JOIN', 'INNER', 'LEFT', 'RIGHT', 'FULL', 'OUTER', 'CROSS', 'INSERT', 'INTO',
  'VALUES', 'UPDATE', 'SET', 'DELETE', 'ORDER', 'BY', 'GROUP', 'HAVING', 'LIMIT',
  'OFFSET', 'ASC', 'DESC', 'DISTINCT', 'CASE', 'WHEN', 'THEN', 'ELSE', 'END',
  'EXISTS', 'BETWEEN', 'LIKE', 'ILIKE', 'TRUE', 'FALSE', 'UNION', 'ALL', 'WITH',
]);

type SqlToken = {
  type: 'keyword' | 'ident' | 'string' | 'param' | 'number' | 'masked' | 'plain';
  text: string;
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

const formatSql = (raw?: string): string => {
  if (!raw) return '';
  return raw
    .trim()
    .replace(/\s+/g, ' ')
    .replace(
      /\s+(FROM|WHERE|LEFT JOIN|RIGHT JOIN|INNER JOIN|FULL JOIN|OUTER JOIN|CROSS JOIN|JOIN|ORDER BY|GROUP BY|HAVING|LIMIT|OFFSET|VALUES|SET|UNION ALL|UNION)\b/gi,
      '\n$1',
    )
    .replace(/\s+(AND|OR)\b/gi, '\n  $1');
};

const tokenizeSql = (sql: string): SqlToken[] => {
  const regex =
    /(\*\*\*|"(?:\\.|[^"])*"|'(?:\\.|[^'])*'|\$\d+|\b\d+(?:\.\d+)?\b|\b[A-Za-z_][A-Za-z0-9_]*\b)/g;
  const tokens: SqlToken[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = regex.exec(sql)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ type: 'plain', text: sql.slice(lastIndex, match.index) });
    }
    const text = match[0];
    if (text === '***') tokens.push({ type: 'masked', text });
    else if (text.startsWith('"')) tokens.push({ type: 'ident', text });
    else if (text.startsWith("'")) tokens.push({ type: 'string', text });
    else if (text.startsWith('$')) tokens.push({ type: 'param', text });
    else if (/^\d/.test(text)) tokens.push({ type: 'number', text });
    else if (SQL_KEYWORDS.has(text.toUpperCase())) tokens.push({ type: 'keyword', text });
    else tokens.push({ type: 'plain', text });
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < sql.length) {
    tokens.push({ type: 'plain', text: sql.slice(lastIndex) });
  }
  return tokens;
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

type JsonToken = {
  type: 'key' | 'string' | 'number' | 'boolean' | 'null' | 'punct' | 'plain';
  text: string;
};

const JSON_TOKEN_CLASS: Record<JsonToken['type'], string> = {
  key: 'text-sky-600 dark:text-sky-400',
  string: 'text-emerald-600 dark:text-emerald-400',
  number: 'text-amber-600 dark:text-amber-300',
  boolean: 'font-semibold text-purple-600 dark:text-purple-400',
  null: 'text-slate-400 italic',
  punct: 'text-slate-400 dark:text-slate-500',
  plain: 'text-slate-700 dark:text-slate-200',
};

const tokenizeJson = (text: string): JsonToken[] => {
  const regex =
    /("(?:\\.|[^"])*")(\s*:)?|\b(true|false)\b|\b(null)\b|(-?\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b)|([{}\[\],:])/g;
  const tokens: JsonToken[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = regex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ type: 'plain', text: text.slice(lastIndex, match.index) });
    }
    if (match[1] !== undefined) {
      if (match[2] !== undefined) {
        tokens.push({ type: 'key', text: match[1] });
        tokens.push({ type: 'punct', text: match[2] });
      } else {
        tokens.push({ type: 'string', text: match[1] });
      }
    } else if (match[3] !== undefined) {
      tokens.push({ type: 'boolean', text: match[3] });
    } else if (match[4] !== undefined) {
      tokens.push({ type: 'null', text: match[4] });
    } else if (match[5] !== undefined) {
      tokens.push({ type: 'number', text: match[5] });
    } else if (match[6] !== undefined) {
      tokens.push({ type: 'punct', text: match[6] });
    }
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < text.length) {
    tokens.push({ type: 'plain', text: text.slice(lastIndex) });
  }
  return tokens;
};

const JsonBlock = ({ label, value }: { label: string; value?: string }) => {
  const display = formatMaybeJson(value);
  const tokens = display ? tokenizeJson(display) : [];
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
        <div className="max-h-60 overflow-auto rounded-md border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]">
          <pre className="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5">
            {tokens.map((tok, i) => (
              <span key={i} className={JSON_TOKEN_CLASS[tok.type]}>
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
 * 策略评估日志详情抽屉（只读）。
 * 顶部评估摘要条 + 分区卡片（基本信息 / 评估详情 / 防篡改与签名）。
 */
const PolicyEvaluationLogDetailDrawer = ({ open, data, onClose }: DetailDrawerProps) => {
  const { t } = useTranslation('policy-evaluation-log');
  const method = (data?.requestMethod || '').toUpperCase();
  const isPass = data?.result === true;
  const isDeny = data?.result === false;
  const formattedSql = formatSql(data?.scopeSql);
  const sqlTokens = formattedSql ? tokenizeSql(formattedSql) : [];

  return (
    <Drawer
      open={open}
      onClose={onClose}
      size={740}
      title={t('common:modal.view', { moduleName: t('title') })}
      destroyOnHidden
    >
      <div className="flex flex-col gap-4">
        {/* 顶部评估摘要条 */}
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
                {data?.requestPath || '-'}
              </span>
            </div>

            {isPass || isDeny ? (
              <Tag
                icon={isPass ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
                color={isPass ? 'success' : 'error'}
                variant="filled"
                className="!m-0"
              >
                {t(isPass ? 'result.true' : 'result.false')}
              </Tag>
            ) : null}
          </div>

          <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400">
            <span className="inline-flex items-center gap-1">
              <ClockCircleOutlined />
              {formatDateTime(data?.createdAt) || '-'}
            </span>
            <span className="inline-flex items-center gap-1 font-mono">
              <UserOutlined />
              {t('userId')}: {data?.userId ?? '-'}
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
          <div className="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
            <FieldItem label={t('permissionId')}>
              <span className="font-mono">{data?.permissionId ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('policyId')}>
              <span className="font-mono">{data?.policyId ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('membershipId')}>
              <span className="font-mono">{data?.membershipId ?? '-'}</span>
            </FieldItem>
            <FieldItem label={t('userId')}>
              <span className="font-mono">{data?.userId ?? '-'}</span>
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
          <div className="mt-4">
            <CodeBlock label={t('traceId')} value={data?.traceId} />
          </div>
        </div>

        {/* 评估详情 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50">
          <div className="mb-3 flex items-center gap-1.5 text-sm font-medium text-slate-800 dark:text-slate-100">
            <CodeOutlined className="text-slate-400" />
            {t('sectionEval')}
          </div>
          <div className="flex flex-col gap-3">
            <JsonBlock label={t('evaluationContext')} value={data?.evaluationContext} />
            <CodeBlock label={t('effectDetails')} value={data?.effectDetails} pre />
            <div className="min-w-0">
              <div className="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
                <span>{t('scopeSql')}</span>
                {formattedSql ? (
                  <Typography.Text
                    copyable={{ text: formattedSql }}
                    className="!m-0 !text-xs !text-slate-400"
                  />
                ) : null}
              </div>
              {sqlTokens.length > 0 ? (
                <div className="max-h-60 overflow-auto rounded-md border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]">
                  <pre className="m-0 whitespace-pre-wrap break-words font-mono text-xs leading-6">
                    {sqlTokens.map((tok, i) => (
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

export default PolicyEvaluationLogDetailDrawer;
