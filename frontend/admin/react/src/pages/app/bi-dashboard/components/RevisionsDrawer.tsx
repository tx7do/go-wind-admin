import { useMemo } from 'react';
import { App, Button, Drawer, Empty, Popconfirm, Spin, Tag } from 'antd';
import {
  ClockCircleOutlined,
  HistoryOutlined,
  InfoCircleOutlined,
  LayoutOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import type { biservicev1_BiDashboardRevision as Revision } from '@/api/generated/admin/service/v1';
import { useBiDashboardRevisions, useRestoreBiDashboardRevision } from '@/api/hooks/bi-dashboard';

interface RevisionsDrawerProps {
  open: boolean;
  dashboardId: string | undefined; // uint64 → proto3 JSON 下为字符串
  onClose: () => void;
}

function parseSnapshotMeta(payload?: string): { chartCount?: number; themeKey?: string } {
  if (!payload) return {};
  try {
    const parsed = JSON.parse(payload);
    const chartCount = Array.isArray(parsed?.charts) ? parsed.charts.length : undefined;
    const themeKey = typeof parsed?.theme?.key === 'string' ? parsed.theme.key : undefined;
    return { chartCount, themeKey };
  } catch {
    // 历史快照 payload 非 JSON 时仅隐藏摘要，不阻断时间线渲染
    return {};
  }
}

/**
 * 版本历史抽屉（垂直时间线）：每次保存留旧版快照（新快照在前），恢复 = 快照写回主表。
 * 恢复前服务端会先以 RESTORE 来源留底当前版本——误恢复可再恢复回来（可逆）。
 */
const RevisionsDrawer = ({ open, dashboardId, onClose }: RevisionsDrawerProps) => {
  const { t } = useTranslation('biDashboard');
  const { message } = App.useApp();
  const queryClient = useQueryClient();

  const { data, isLoading } = useBiDashboardRevisions(dashboardId, open);
  const items = useMemo<Revision[]>(() => data?.items || [], [data?.items]);

  const restoreMutation = useRestoreBiDashboardRevision({
    onSuccess: () => {
      message.success(t('revisionRestoreSuccess'));
      queryClient.invalidateQueries({ queryKey: ['biDashboardRevisions', dashboardId] });
      queryClient.invalidateQueries({ queryKey: ['listBiDashboards'] });
    },
    onError: (error: Error) => {
      console.error('restore bi dashboard revision failed:', error);
      message.error(error.message || t('revisionRestoreFailed'));
    },
  });

  return (
    <Drawer
      title={
        <div className="flex items-center gap-2">
          <span>{t('revisionTitle')}</span>
          {items.length > 0 && (
            <Tag className="!m-0 !rounded-full !text-xs">
              {t('revisionCount', { count: items.length })}
            </Tag>
          )}
        </div>
      }
      open={open}
      onClose={onClose}
      size={480}
      destroyOnHidden
      autoFocus={false}
    >
      <div
        className="mb-4 flex items-start gap-2 rounded-lg px-3 py-2.5 text-xs leading-relaxed"
        style={{
          background: 'var(--ant-color-fill-quaternary)',
          border: '1px solid var(--ant-color-border-secondary)',
          color: 'var(--gowind-secondary-text)',
        }}
      >
        <InfoCircleOutlined className="mt-0.5 shrink-0 text-[color:var(--ant-color-primary)]" />
        <span>{t('revisionTip')}</span>
      </div>

      <Spin spinning={isLoading}>
        {items.length === 0 && !isLoading ? (
          <div className="py-16">
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={t('revisionEmpty')}
            />
          </div>
        ) : (
          <div className="relative pl-5">
            {/* 垂直时间轴线 */}
            <div
              className="pointer-events-none absolute top-3 bottom-3 left-[7px] w-px"
              style={{ background: 'var(--ant-color-border-secondary)' }}
            />

            <div className="flex flex-col gap-3">
              {items.map((record, index) => {
                const isLatest = index === 0;
                const isRestore = record.source === 'RESTORE';
                const meta = parseSnapshotMeta(record.payload);
                const dotColor = isRestore
                  ? 'var(--ant-color-warning)'
                  : isLatest
                    ? 'var(--ant-color-primary)'
                    : 'var(--ant-color-text-quaternary)';

                return (
                  <div key={record.id ?? `${record.version}-${index}`} className="relative">
                    {/* 时间线节点 */}
                    <span
                      className="absolute top-4 -left-5 h-2.5 w-2.5 rounded-full"
                      style={{
                        background: dotColor,
                        boxShadow: isLatest
                          ? '0 0 0 3px color-mix(in srgb, var(--ant-color-primary) 20%, transparent)'
                          : '0 0 0 2px var(--ant-color-bg-container)',
                      }}
                    />

                    {/* 版本卡片 */}
                    <div
                      className="group rounded-xl p-3.5 transition-colors"
                      style={{
                        background: 'var(--ant-color-bg-container)',
                        border: isLatest
                          ? '1px solid color-mix(in srgb, var(--ant-color-primary) 45%, var(--ant-color-border-secondary))'
                          : '1px solid var(--ant-color-border-secondary)',
                      }}
                    >
                      <div className="flex items-start justify-between gap-3">
                        <div className="min-w-0 flex-1">
                          <div className="flex flex-wrap items-center gap-1.5">
                            <Tag
                              color={isLatest ? 'blue' : 'default'}
                              className="!m-0 !rounded-md !font-mono !text-xs !font-medium"
                            >
                              v{record.version}
                            </Tag>
                            <span className="truncate text-sm font-medium text-[color:var(--ant-color-text)]">
                              {record.name || '—'}
                            </span>
                            {isLatest && (
                              <Tag color="processing" variant="filled" className="!m-0 !rounded-full !text-[11px]">
                                {t('revisionLatest')}
                              </Tag>
                            )}
                            <Tag
                              color={isRestore ? 'orange' : 'default'}
                              variant="filled"
                              className="!m-0 !rounded-md !text-[11px]"
                            >
                              {isRestore ? t('revisionSourceRestore') : t('revisionSourceSave')}
                            </Tag>
                          </div>

                          <div
                            className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs"
                            style={{ color: 'var(--gowind-secondary-text)' }}
                          >
                            <span className="inline-flex items-center gap-1 font-mono tabular-nums">
                              <ClockCircleOutlined />
                              {record.createdAt || '—'}
                            </span>
                            {typeof meta.chartCount === 'number' && (
                              <span className="inline-flex items-center gap-1">
                                <LayoutOutlined />
                                {t('revisionCharts', { count: meta.chartCount })}
                              </span>
                            )}
                            {meta.themeKey && (
                              <span className="rounded px-1.5 py-0.5 text-[11px]" style={{ background: 'var(--ant-color-fill-tertiary)' }}>
                                {meta.themeKey}
                              </span>
                            )}
                          </div>
                        </div>

                        <Popconfirm
                          title={t('revisionRestoreConfirm', { version: record.version })}
                          onConfirm={() => restoreMutation.mutate({ id: record.id })}
                          placement="left"
                        >
                          <Button
                            type="link"
                            size="small"
                            className="!shrink-0 !px-2"
                            icon={<HistoryOutlined />}
                            loading={
                              restoreMutation.isPending &&
                              restoreMutation.variables?.id === record.id
                            }
                          >
                            {t('revisionRestore')}
                          </Button>
                        </Popconfirm>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        )}
      </Spin>
    </Drawer>
  );
};

export default RevisionsDrawer;
