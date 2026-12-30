import { useMemo, useState } from 'react';
import {
  Button,
  Empty,
  Input,
  Skeleton,
  Table,
  Tag,
  Typography,
} from 'antd';
import type { TableColumnsType } from 'antd';
import {
  DatabaseOutlined,
  DownOutlined,
  ExpandOutlined,
  HddOutlined,
  ReloadOutlined,
  RightOutlined,
  SearchOutlined,
  ShrinkOutlined,
  TeamOutlined,
  WarningOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  redis_cacheservicev1_RedisCacheMonitorInfo,
  redis_cacheservicev1_SlowLogEntry,
} from '@/api/generated/admin/service/v1';
import { useRedisCacheMonitorInfo } from '@/api/hooks/redis-cache-monitor';
import { formatDateTime } from '@go-wind/admin-react';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';

const findSectionValue = (
  sections: Array<{ name?: string; entries?: Array<{ key?: string; value?: string }> }>,
  sectionName: string,
  entryKey: string,
): string | undefined => {
  const sec = sections.find((s) => (s?.name || '').toLowerCase() === sectionName.toLowerCase());
  const entry = sec?.entries?.find((e) => (e?.key || '').toLowerCase() === entryKey.toLowerCase());
  return entry?.value || undefined;
};

/**
 * Redis 缓存监控页面（只读）
 * 顶部 4 格核心 KPI + 搜索/展开/折叠/刷新工具条 + 紧凑可折叠 INFO 分组 + 慢日志表。
 */
const RedisCacheMonitor = () => {
  const { t } = useTranslation('redis-cache-monitor');
  const { data, isLoading, isFetching, refetch } = useRedisCacheMonitorInfo();
  const [search, setSearch] = useState('');
  const [expandedKeys, setExpandedKeys] = useState<string[]>(['Server']);

  const info = data as redis_cacheservicev1_RedisCacheMonitorInfo | undefined;
  const sections = info?.sections ?? [];
  const dbSize = Number(info?.dbSize ?? 0);
  const slowlog = info?.slowlog ?? [];

  const redisVersion = useMemo(
    () => findSectionValue(sections, 'Server', 'redis_version'),
    [sections],
  );
  const usedMemory = useMemo(
    () => findSectionValue(sections, 'Memory', 'used_memory_human') || '-',
    [sections],
  );
  const connectedClients = useMemo(
    () => findSectionValue(sections, 'Clients', 'connected_clients') || '-',
    [sections],
  );
  const uptimeDays = useMemo(
    () => findSectionValue(sections, 'Server', 'uptime_in_days'),
    [sections],
  );

  const normalizedQuery = search.trim().toLowerCase();
  const filteredSections = useMemo(() => {
    if (!normalizedQuery) return sections;
    return sections
      .map((sec) => {
        const nameMatch = (sec?.name || '').toLowerCase().includes(normalizedQuery);
        if (nameMatch) return sec;
        const matchedEntries = (sec?.entries ?? []).filter(
          (e) =>
            (e?.key || '').toLowerCase().includes(normalizedQuery) ||
            (e?.value || '').toLowerCase().includes(normalizedQuery),
        );
        if (matchedEntries.length === 0) return null;
        return { ...sec, entries: matchedEntries };
      })
      .filter(Boolean) as typeof sections;
  }, [sections, normalizedQuery]);

  const toggleSection = (name: string) => {
    setExpandedKeys((prev) =>
      prev.includes(name) ? prev.filter((k) => k !== name) : [...prev, name],
    );
  };

  const expandAll = () => {
    setExpandedKeys(filteredSections.map((s, idx) => s?.name ?? `section-${idx}`));
  };

  const collapseAll = () => {
    setExpandedKeys([]);
  };

  if (isLoading) {
    return (
      <ContentContainer heightMode="fixed" scrollable padding="16px">
        <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
          {[0, 1, 2, 3].map((i) => (
            <div
              key={i}
              className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
            >
              <Skeleton active paragraph={{ rows: 1 }} />
            </div>
          ))}
        </div>
        <div className="mt-4 rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
          <Skeleton active paragraph={{ rows: 6 }} />
        </div>
      </ContentContainer>
    );
  }

  return (
    <ContentContainer heightMode="fixed" scrollable padding="16px">
      <div className="flex flex-col gap-4">
        {/* 顶部 4 格核心 KPI */}
        <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
          <div className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{t('dbSize')}</span>
              <DatabaseOutlined className="text-blue-500" />
            </div>
            <div className="mt-2 font-mono text-2xl font-semibold text-slate-900 dark:text-slate-100">
              {dbSize.toLocaleString()}
            </div>
            <div className="mt-1 text-xs text-slate-400">
              {redisVersion ? `Redis v${redisVersion}` : 'Keyspace'}
            </div>
          </div>

          <div className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{t('usedMemory')}</span>
              <HddOutlined className="text-emerald-500" />
            </div>
            <div className="mt-2 font-mono text-2xl font-semibold text-slate-900 dark:text-slate-100">
              {usedMemory}
            </div>
            <div className="mt-1 text-xs text-slate-400">
              {uptimeDays != null ? t('uptimeDays', { days: uptimeDays }) : 'Memory'}
            </div>
          </div>

          <div className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{t('activeClients')}</span>
              <TeamOutlined className="text-sky-500" />
            </div>
            <div className="mt-2 font-mono text-2xl font-semibold text-slate-900 dark:text-slate-100">
              {connectedClients}
            </div>
            <div className="mt-1 text-xs text-slate-400">{t('clientsSubtitle')}</div>
          </div>

          <div className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{t('slowlog')}</span>
              <WarningOutlined
                className={slowlog.length > 0 ? 'text-amber-500' : 'text-slate-400'}
              />
            </div>
            <div
              className={`mt-2 font-mono text-2xl font-semibold ${
                slowlog.length > 0
                  ? 'text-amber-600 dark:text-amber-400'
                  : 'text-slate-900 dark:text-slate-100'
              }`}
            >
              {slowlog.length}
            </div>
            <div className="mt-1 text-xs text-slate-400">
              {slowlog.length > 0 ? t('slowlogAttention') : t('slowlogNormal')}
            </div>
          </div>
        </div>

        {/* INFO 分组面板 */}
        <div className="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]">
          {/* 搜索 & 操作工具条 */}
          <div className="flex flex-wrap items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-4 py-2.5 dark:border-[#263349] dark:bg-[#161f30]">
            <Input
              allowClear
              size="small"
              prefix={<SearchOutlined className="text-slate-400" />}
              placeholder={t('searchPlaceholder')}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="min-w-[220px] max-w-[380px] flex-1"
            />
            <div className="ml-auto flex items-center gap-1.5">
              <Button size="small" icon={<ExpandOutlined />} onClick={expandAll}>
                {t('expand')}
              </Button>
              <Button size="small" icon={<ShrinkOutlined />} onClick={collapseAll}>
                {t('collapse')}
              </Button>
              <Button
                size="small"
                icon={<ReloadOutlined spin={isFetching} />}
                onClick={() => refetch()}
              >
                {t('refresh')}
              </Button>
            </div>
          </div>

          {filteredSections.length === 0 ? (
            <Empty description={t('noInfo')} className="my-10" />
          ) : (
            <div className="divide-y divide-slate-200 dark:divide-[#263349]">
              {filteredSections.map((section, idx) => {
                const sectionName = section?.name ?? `section-${idx}`;
                const entries = section?.entries ?? [];
                const isExpanded = normalizedQuery
                  ? true
                  : expandedKeys.includes(sectionName);

                return (
                  <div key={sectionName}>
                    <button
                      type="button"
                      onClick={() => toggleSection(sectionName)}
                      className="flex w-full cursor-pointer items-center justify-between border-0 bg-transparent px-4 py-2.5 text-left transition-colors hover:bg-slate-50 dark:bg-transparent dark:hover:bg-[#161f30]/80"
                    >
                      <span className="inline-flex items-center gap-2">
                        {isExpanded ? (
                          <DownOutlined className="text-[10px] text-slate-400" />
                        ) : (
                          <RightOutlined className="text-[10px] text-slate-400" />
                        )}
                        <span className="text-sm font-semibold text-slate-800 dark:text-slate-100">
                          {sectionName}
                        </span>
                        <span className="rounded-full bg-slate-200/80 px-2 py-0 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300">
                          {entries.length}
                        </span>
                      </span>
                    </button>

                    {isExpanded ? (
                      entries.length === 0 ? (
                        <div className="px-4 pb-4 text-xs text-slate-400">{t('noEntries')}</div>
                      ) : (
                        <div className="grid grid-cols-1 gap-x-6 gap-y-1.5 border-t border-slate-100 bg-slate-50/40 px-4 py-3 sm:grid-cols-2 dark:border-[#1e293b] dark:bg-[#0f172a]/50">
                          {entries.map((entry, eIdx) => (
                            <div
                              key={eIdx}
                              className="flex min-w-0 items-baseline justify-between gap-3 rounded px-2 py-1 hover:bg-white/70 dark:hover:bg-[#1a2436]"
                            >
                              <span className="shrink-0 font-mono text-xs text-slate-500 dark:text-slate-400">
                                {entry?.key ?? ''}
                              </span>
                              <Typography.Text
                                copyable={entry?.value ? { text: entry.value } : false}
                                className="!m-0 min-w-0 truncate text-right !font-mono !text-xs !text-slate-800 dark:!text-slate-200"
                                title={entry?.value ?? ''}
                              >
                                {entry?.value || '-'}
                              </Typography.Text>
                            </div>
                          ))}
                        </div>
                      )
                    ) : null}
                  </div>
                );
              })}
            </div>
          )}
        </div>

        {/* SLOWLOG 慢查询表 */}
        <div className="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]">
          <div className="flex items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-4 py-2.5 dark:border-[#263349] dark:bg-[#161f30]">
            <span className="text-sm font-semibold text-slate-800 dark:text-slate-100">
              {t('slowlog')}
            </span>
            <Tag
              variant="filled"
              color={slowlog.length > 0 ? 'warning' : 'default'}
              className="!m-0"
            >
              {slowlog.length}
            </Tag>
          </div>
          <Table<redis_cacheservicev1_SlowLogEntry>
            rowKey={(record) => String(record?.id ?? '')}
            dataSource={slowlog}
            pagination={false}
            size="small"
            scroll={{ x: 'max-content' }}
            locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('noSlowlog')} /> }}
            columns={slowLogColumns(t)}
          />
        </div>

        <div className="text-xs text-slate-400 dark:text-slate-500">{t('disclaimer')}</div>
      </div>
    </ContentContainer>
  );
};

function slowLogColumns(
  t: (key: string) => string,
): TableColumnsType<redis_cacheservicev1_SlowLogEntry> {
  return [
    {
      title: t('slowlogId'),
      dataIndex: 'id',
      width: 80,
      render: (val) => <span className="font-mono text-xs">{String(val ?? '')}</span>,
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 180,
      render: (val) => (
        <span className="font-mono text-xs">{formatDateTime(val as any) || '-'}</span>
      ),
    },
    {
      title: t('durationUsec'),
      dataIndex: 'durationUsec',
      width: 130,
      render: (val) => {
        const usec = Number(val ?? 0);
        return (
          <Tag
            variant="filled"
            color={usec >= 10000 ? 'error' : usec >= 1000 ? 'warning' : 'default'}
            className="!m-0 !font-mono !text-xs"
          >
            {usec >= 1000 ? `${(usec / 1000).toFixed(2)} ms` : `${usec} µs`}
          </Tag>
        );
      },
    },
    {
      title: t('clientAddr'),
      dataIndex: 'clientAddr',
      width: 180,
      render: (val) => <span className="font-mono text-xs">{val || '-'}</span>,
    },
    {
      title: t('clientName'),
      dataIndex: 'clientName',
      width: 120,
      render: (val) => val || '-',
    },
    {
      title: t('args'),
      dataIndex: 'args',
      render: (args: unknown) => {
        const arr = (args as string[] | undefined) ?? [];
        const cmd = arr.join(' ');
        return cmd ? (
          <code className="break-all rounded bg-slate-100 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:bg-[#1a2436] dark:text-slate-200">
            {cmd}
          </code>
        ) : (
          '-'
        );
      },
    },
  ];
}

export default RedisCacheMonitor;
