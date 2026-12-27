import { Button, Empty, Progress, Skeleton, Tag, Typography } from 'antd';
import {
  ClockCircleOutlined,
  CloudServerOutlined,
  DatabaseOutlined,
  ReloadOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { server_monitorservicev1_ServerMonitorInfo } from '@/api/generated/admin/service/v1';
import { useServerMonitorInfo } from '@/api/hooks/server-monitor';
import { formatDateTime } from '@go-wind/admin-react';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';

const fmtBytes = (bytes?: number) => {
  if (bytes === undefined || bytes === null || !Number.isFinite(bytes)) return '-';
  if (bytes >= 1024 ** 3) return `${(bytes / 1024 ** 3).toFixed(2)} GB`;
  if (bytes >= 1024 ** 2) return `${(bytes / 1024 ** 2).toFixed(2)} MB`;
  if (bytes >= 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${bytes} B`;
};

const fmtUptime = (seconds?: number) => {
  if (seconds === undefined || seconds === null || !Number.isFinite(seconds)) return '-';
  const d = Math.floor(seconds / 86400);
  const h = Math.floor((seconds % 86400) / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  if (d > 0) return `${d}d ${h}h ${m}m`;
  if (h > 0) return `${h}h ${m}m`;
  return `${m}m ${Math.floor(seconds % 60)}s`;
};

const KvRow = ({
  label,
  value,
  copyText,
}: {
  label: string;
  value: React.ReactNode;
  copyText?: string;
}) => (
  <div className="flex items-center justify-between gap-4 border-b border-slate-100 py-2.5 last:border-b-0 dark:border-[#1e2a3f]">
    <span className="shrink-0 text-xs text-slate-500 dark:text-slate-400">{label}</span>
    <span className="min-w-0 truncate text-right font-mono text-xs tabular-nums text-slate-800 dark:text-slate-100">
      {copyText ? (
        <Typography.Text
          copyable={{ text: copyText }}
          className="!m-0 !font-mono !text-xs !text-inherit"
        >
          {value}
        </Typography.Text>
      ) : (
        value
      )}
    </span>
  </div>
);

/**
 * 服务监控页面（只读）：Go 运行时 / 数据库连接池 / 主机信息。
 * 数据来自 GET /admin/v1/server-monitor，无任何写操作。
 */
const ServerMonitor = () => {
  const { t } = useTranslation('server-monitor');

  const { data, isLoading, isFetching, refetch } = useServerMonitorInfo({
    refetchInterval: 10_000, // 每 10 秒自动刷新
  });

  if (isLoading) {
    return (
      <ContentContainer heightMode="fixed" scrollable padding="16px">
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
          {[0, 1, 2, 3].map((i) => (
            <div
              key={i}
              className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
            >
              <Skeleton active paragraph={{ rows: 1 }} />
            </div>
          ))}
        </div>
        <div className="mt-4 grid grid-cols-1 gap-4 xl:grid-cols-3">
          {[0, 1, 2].map((i) => (
            <div
              key={i}
              className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]"
            >
              <Skeleton active paragraph={{ rows: 4 }} />
            </div>
          ))}
        </div>
      </ContentContainer>
    );
  }

  const info = data as server_monitorservicev1_ServerMonitorInfo | undefined;
  const go = info?.go;
  const db = info?.database;
  const host = info?.host;

  const memAlloc = Number(go?.memAllocBytes ?? 0);
  const memSys = Number(go?.memSysBytes ?? 0);
  const memPercent = memSys > 0 ? Math.min(100, Math.round((memAlloc / memSys) * 100)) : 0;

  const maxOpen = Number(db?.maxOpenConnections ?? 0);
  const openConn = Number(db?.openConnections ?? 0);
  const inUseConn = Number(db?.inUseConnections ?? 0);
  const dbPercent = maxOpen > 0 ? Math.min(100, Math.round((openConn / maxOpen) * 100)) : 0;

  const uptimeSec = Number(go?.uptimeSeconds ?? 0);

  return (
    <ContentContainer heightMode="fixed" scrollable padding="16px">
      <div className="space-y-4">
        {/* 顶部 4-KPI 概览条 */}
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
          {/* 数据库状态 */}
          <div className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{t('database')}</span>
              <DatabaseOutlined className="text-sm opacity-70" />
            </div>
            <div className="mt-2 flex items-center gap-2">
              {db?.pingOk === true ? (
                <>
                  <span className="inline-block size-2.5 rounded-full bg-emerald-500" />
                  <span className="text-xl font-semibold text-emerald-500">{t('pingOk')}</span>
                </>
              ) : db?.pingOk === false ? (
                <>
                  <span className="inline-block size-2.5 rounded-full bg-red-500" />
                  <span className="text-xl font-semibold text-red-500">{t('pingFail')}</span>
                </>
              ) : (
                <span className="text-xl font-semibold text-slate-400">-</span>
              )}
            </div>
            <div className="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
              {db ? `${openConn} / ${maxOpen || '∞'} (${db.driver || '-'})` : '-'}
            </div>
          </div>

          {/* 堆内存分配 */}
          <div className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{t('memAlloc')}</span>
              <CloudServerOutlined className="text-sm opacity-70" />
            </div>
            <div className="mt-2 font-mono text-xl font-semibold tabular-nums text-slate-900 dark:text-slate-50">
              {go ? fmtBytes(memAlloc) : '-'}
            </div>
            <div className="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
              {go ? `${t('memSys')} ${fmtBytes(memSys)}` : '-'}
            </div>
          </div>

          {/* Goroutine 数 */}
          <div className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{t('numGoroutine')}</span>
              <ThunderboltOutlined className="text-sm opacity-70" />
            </div>
            <div className="mt-2 font-mono text-xl font-semibold tabular-nums text-slate-900 dark:text-slate-50">
              {go ? (go.numGoroutine ?? '-') : '-'}
            </div>
            <div className="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
              {go ? `${t('gcCycles')} ${go.gcCycles ?? 0}` : '-'}
            </div>
          </div>

          {/* 运行时长 */}
          <div className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{t('uptime')}</span>
              <ClockCircleOutlined className="text-sm opacity-70" />
            </div>
            <div className="mt-2 font-mono text-xl font-semibold tabular-nums text-slate-900 dark:text-slate-50">
              {go ? fmtUptime(uptimeSec) : '-'}
            </div>
            <div className="mt-1 font-mono text-xs text-slate-500 dark:text-slate-400">
              {go?.version || '-'}
            </div>
          </div>
        </div>

        {/* 刷新控制条 */}
        <div className="flex items-center justify-between rounded-lg border border-slate-200 bg-white px-4 py-2 dark:border-[#263349] dark:bg-[#111827]">
          <div className="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
            <span className="inline-block size-2 animate-pulse rounded-full bg-emerald-500" />
            <span>{t('disclaimer')}</span>
          </div>
          <Button
            size="small"
            icon={<ReloadOutlined spin={isFetching} />}
            onClick={() => refetch()}
          >
            刷新
          </Button>
        </div>

        {/* 三列详情卡片 */}
        <div className="grid grid-cols-1 gap-4 xl:grid-cols-3">
          {/* 数据库 */}
          <section className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="mb-3 flex items-center justify-between border-b border-slate-100 pb-3 dark:border-[#1e2a3f]">
              <div className="flex items-center gap-2">
                <DatabaseOutlined className="text-blue-500" />
                <span className="text-sm font-semibold">{t('database')}</span>
              </div>
              {db?.pingOk === true ? (
                <Tag color="success" className="!m-0">
                  {t('pingOk')}
                </Tag>
              ) : db?.pingOk === false ? (
                <Tag color="error" className="!m-0">
                  {t('pingFail')}
                </Tag>
              ) : null}
            </div>
            {db ? (
              <>
                {maxOpen > 0 ? (
                  <div className="mb-3 rounded-md border border-slate-200/80 bg-slate-50/70 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]">
                    <div className="mb-1 flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400">
                      <span>{t('openConnections')} / {t('maxOpenConnections')}</span>
                      <span className="font-mono tabular-nums">
                        {openConn} / {maxOpen} ({dbPercent}%)
                      </span>
                    </div>
                    <Progress
                      percent={dbPercent}
                      showInfo={false}
                      size="small"
                      strokeColor={dbPercent >= 85 ? '#ef4444' : dbPercent >= 60 ? '#f59e0b' : '#3b82f6'}
                    />
                  </div>
                ) : null}
                <div>
                  <KvRow label={t('dbDriver')} value={db.driver || '-'} />
                  <KvRow label={t('maxOpenConnections')} value={db.maxOpenConnections ?? '-'} />
                  <KvRow label={t('openConnections')} value={db.openConnections ?? '-'} />
                  <KvRow label={t('inUseConnections')} value={inUseConn} />
                  <KvRow label={t('idleConnections')} value={db.idleConnections ?? '-'} />
                </div>
                {db.pingError ? (
                  <div className="mt-3 rounded-md border border-red-500/30 bg-red-500/10 px-3 py-2 font-mono text-xs text-red-500">
                    {db.pingError}
                  </div>
                ) : null}
              </>
            ) : (
              <Empty description={t('noData')} />
            )}
          </section>

          {/* Go 运行时 */}
          <section className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="mb-3 flex items-center justify-between border-b border-slate-100 pb-3 dark:border-[#1e2a3f]">
              <div className="flex items-center gap-2">
                <ThunderboltOutlined className="text-sky-500" />
                <span className="text-sm font-semibold">{t('goRuntime')}</span>
              </div>
              {go?.version ? (
                <Tag color="blue" className="!m-0 font-mono text-xs">
                  {go.version}
                </Tag>
              ) : null}
            </div>
            {go ? (
              <>
                <div className="mb-3 rounded-md border border-slate-200/80 bg-slate-50/70 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]">
                  <div className="mb-1 flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400">
                    <span>{t('memAlloc')} / {t('memSys')}</span>
                    <span className="font-mono tabular-nums">{memPercent}%</span>
                  </div>
                  <Progress
                    percent={memPercent}
                    showInfo={false}
                    size="small"
                    strokeColor={memPercent >= 85 ? '#ef4444' : memPercent >= 65 ? '#f59e0b' : '#0ea5e9'}
                  />
                </div>
                <div>
                  <KvRow label={t('numGoroutine')} value={go.numGoroutine ?? '-'} />
                  <KvRow label={t('memAlloc')} value={fmtBytes(memAlloc)} />
                  <KvRow label={t('memSys')} value={fmtBytes(memSys)} />
                  <KvRow label={t('gcCycles')} value={go.gcCycles ?? '-'} />
                  <KvRow
                    label={t('uptime')}
                    value={`${fmtUptime(uptimeSec)}`}
                  />
                  {go.startedAt ? (
                    <KvRow
                      label={t('startedAt', { defaultValue: '启动时间' })}
                      value={formatDateTime(go.startedAt as any)}
                    />
                  ) : null}
                </div>
              </>
            ) : (
              <Empty description={t('noData')} />
            )}
          </section>

          {/* 主机信息 */}
          <section className="rounded-lg border border-slate-200 bg-white p-4 dark:border-[#263349] dark:bg-[#111827]">
            <div className="mb-3 flex items-center justify-between border-b border-slate-100 pb-3 dark:border-[#1e2a3f]">
              <div className="flex items-center gap-2">
                <CloudServerOutlined className="text-indigo-500" />
                <span className="text-sm font-semibold">{t('host')}</span>
              </div>
              {host?.os || host?.arch ? (
                <Tag color="geekblue" className="!m-0 font-mono text-xs">
                  {`${host.os ?? '-'} / ${host.arch ?? '-'}`}
                </Tag>
              ) : null}
            </div>
            {host ? (
              <div>
                <KvRow
                  label={t('hostname')}
                  value={host.hostname || '-'}
                  copyText={host.hostname || undefined}
                />
                <KvRow label={t('os')} value={`${host.os ?? '-'} / ${host.arch ?? '-'}`} />
                <KvRow label={t('numCpu')} value={host.numCpu ?? '-'} />
              </div>
            ) : (
              <Empty description={t('noData')} />
            )}
          </section>
        </div>
      </div>
    </ContentContainer>
  );
};

export default ServerMonitor;
