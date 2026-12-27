import { useRef } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import { ListTable, PaginationQuery, TABLE, TableExportButton } from '@go-wind/admin-react';
import { Progress } from 'antd';
import { ApiOutlined, DashboardOutlined, ThunderboltOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';
import { fetchListAiUsageLogs, useGetAiUsageSummary } from '@/api/hooks/ai-usage';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

interface UsageRow {
  id?: string; // uint64 → proto3 JSON 下为字符串
  modelName?: string;
  promptTokens?: number;
  completionTokens?: number;
  totalTokens?: number;
  durationMs?: number;
  createdAt?: string;
}

/**
 * AI 用量页：当月汇总（tokens/调用次数/配额进度）+ 用量流水列表。
 * 两者口径相同：平台用户见全量，租户用户由后端租户隔离自动限定本租户。
 */
export default function AiUsagePage() {
  const { t } = useTranslation('aiUsage');
  const actionRef = useRef<ActionType>(null);
  const latestFormValuesRef = useRef<Record<string, unknown>>({});
  const summary = useGetAiUsageSummary();

  const intCell =
    (key: 'promptTokens' | 'completionTokens' | 'totalTokens', bold = false) =>
    (_: unknown, record: UsageRow) => (
      <span
        className={`font-mono text-xs tabular-nums ${bold ? 'font-semibold text-slate-800 dark:text-slate-100' : ''}`}
      >
        {Number(record[key] ?? 0).toLocaleString()}
      </span>
    );

  const columns: ProColumns<UsageRow>[] = [
    {
      title: t('model'),
      dataIndex: 'modelName',
      width: 220,
      ellipsis: true,
      fieldProps: { allowClear: true },
      render: (_, record) =>
        record.modelName ? (
          <span className="inline-block max-w-full truncate rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200">
            {record.modelName}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('promptTokens'),
      dataIndex: 'promptTokens',
      width: 130,
      align: 'right',
      hideInSearch: true,
      render: intCell('promptTokens'),
    },
    {
      title: t('completionTokens'),
      dataIndex: 'completionTokens',
      width: 140,
      align: 'right',
      hideInSearch: true,
      render: intCell('completionTokens'),
    },
    {
      title: t('totalTokens'),
      dataIndex: 'totalTokens',
      width: 120,
      align: 'right',
      hideInSearch: true,
      render: intCell('totalTokens', true),
    },
    {
      title: t('duration'),
      dataIndex: 'durationMs',
      width: 110,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => {
        if (record.durationMs == null) return <span className="text-slate-400">-</span>;
        const slow = record.durationMs >= 1500;
        return (
          <span
            className={`font-mono text-xs tabular-nums ${
              slow ? 'text-amber-600 dark:text-amber-400' : ''
            }`}
          >
            {record.durationMs.toLocaleString()} ms
          </span>
        );
      },
    },
    {
      title: t('time'),
      dataIndex: 'createdAt',
      width: 180,
      hideInSearch: true,
      render: (_, record) =>
        record.createdAt ? (
          <span className="font-mono text-xs tabular-nums">
            {dayjs(record.createdAt).format('YYYY-MM-DD HH:mm:ss')}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
  ];

  const summaryData = summary.data;
  const quotaLimitNum = Number(summaryData?.quotaLimit ?? 0);
  const quotaPct =
    summaryData?.quotaConfigured && quotaLimitNum > 0
      ? Math.min(100, Math.round(((summaryData.monthTokens ?? 0) * 100) / (quotaLimitNum || 1)))
      : 0;

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        {/* 汇总卡：统一冷海蓝质感 + 图标徽章 */}
        <div className="mb-4 grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div className="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:border-[#243247] dark:bg-[#0f172a]/70 dark:shadow-none">
            <div>
              <div className="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
                {t('summary.monthTokens')}
              </div>
              <div className="font-mono text-2xl font-semibold tabular-nums text-[color:var(--metric-blue)]">
                {(summaryData?.monthTokens ?? 0).toLocaleString()}
              </div>
            </div>
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-blue-500/20 bg-blue-500/10 text-blue-500 dark:text-blue-400">
              <ThunderboltOutlined className="text-lg" />
            </div>
          </div>

          <div className="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:border-[#243247] dark:bg-[#0f172a]/70 dark:shadow-none">
            <div>
              <div className="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
                {t('summary.monthCalls')}
              </div>
              <div className="font-mono text-2xl font-semibold tabular-nums text-[color:var(--metric-cyan)]">
                {(summaryData?.monthCalls ?? 0).toLocaleString()}
              </div>
            </div>
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-cyan-500/20 bg-cyan-500/10 text-cyan-500 dark:text-cyan-400">
              <ApiOutlined className="text-lg" />
            </div>
          </div>

          <div className="flex items-center justify-between rounded-xl border border-slate-200 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:border-[#243247] dark:bg-[#0f172a]/70 dark:shadow-none">
            <div className="min-w-0 flex-1 pr-3">
              <div className="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
                {t('summary.quota')}
              </div>
              {summaryData?.quotaConfigured ? (
                <>
                  <Progress
                    percent={quotaPct}
                    size="small"
                    status={quotaPct > 80 ? 'exception' : 'normal'}
                  />
                  <div className="mt-1 font-mono text-xs tabular-nums text-slate-500 dark:text-slate-400">
                    {(summaryData.monthTokens ?? 0).toLocaleString()} /{' '}
                    {(summaryData.quotaLimit ?? 0).toLocaleString()}
                  </div>
                </>
              ) : (
                <div className="font-mono text-2xl font-semibold text-slate-400 dark:text-slate-300">
                  ∞
                </div>
              )}
            </div>
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-slate-400/20 bg-slate-500/10 text-slate-500 dark:text-slate-400">
              <DashboardOutlined className="text-lg" />
            </div>
          </div>
        </div>

        {/* 流水列表 */}
        <ListTable<UsageRow>
          actionRef={actionRef}
          rowKey="id"
          search={{ labelWidth: 'auto', span: 6, defaultCollapsed: false }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
            showQuickJumper: true,
          }}
          options={{
            density: true,
            fullScreen: true,
            setting: { settingIcon: <ColumnSlidersIcon /> },
            reload: true,
          }}
          toolBarRender={() => [
            <TableExportButton
              key="export"
              fetcher={fetchListAiUsageLogs}
              columns={columns}
              filename="ai-usage-logs"
              serverExport={{
                url: 'admin/v1/ai/usage-logs:export',
                buildQuery: () => new PaginationQuery({ formValues: latestFormValuesRef.current }),
              }}
            />,
          ]}
          request={async (params) => {
            const { current, pageSize, ...rest } = params;
            latestFormValuesRef.current = rest;
            const query = new PaginationQuery({
              paging: { page: current || 1, pageSize: pageSize || TABLE.DEFAULT_PAGE_SIZE },
              formValues: rest,
            });
            const res = await fetchListAiUsageLogs(query);
            return { data: res.items || [], total: Number(res.total ?? 0), success: true };
          }}
          columns={columns}
        />
      </div>
    </ContentContainer>
  );
}
