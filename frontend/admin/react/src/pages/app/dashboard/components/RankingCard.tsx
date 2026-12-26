import { Button, Card, Empty, Skeleton, Tag } from 'antd';
import type { RankingItem } from '@/api/generated/admin/service/v1';
import { useI18n } from '@go-wind/admin-react';

interface RankingCardProps {
  title: string;
  items?: RankingItem[];
  loading?: boolean;
  error?: Error | null;
  onRetry?: () => void;
  /** primary = 活跃用户（蓝色进度条）；danger = 异常失败 IP（红色进度条） */
  tone?: 'primary' | 'danger';
  /** 是否使用等宽字体展示 label（适用于 IP 地址） */
  monoLabel?: boolean;
  /** 是否在条目旁展示失败次数标签 */
  showFailedBadge?: boolean;
}

/**
 * 水平进度条 Top N 排行卡片（用于高频活跃用户 / 异常登录失败 IP）。
 */
export const RankingCard = ({
  title,
  items = [],
  loading,
  error,
  onRetry,
  tone = 'primary',
  monoLabel = false,
  showFailedBadge = false,
}: RankingCardProps) => {
  const { t } = useI18n('dashboard');
  const maxCount = items.reduce((m, it) => Math.max(m, it.count ?? 0), 0);

  return (
    <Card title={title} style={{ height: '100%' }} styles={{ body: { padding: 16 } }}>
      {loading ? (
        <Skeleton active paragraph={{ rows: 6 }} />
      ) : error ? (
        <div className="flex h-[268px] items-center justify-center">
          <Empty description={error.message}>
            {onRetry && (
              <Button size="small" type="primary" onClick={onRetry}>
                {t('common:button.retry', { defaultValue: 'Retry' })}
              </Button>
            )}
          </Empty>
        </div>
      ) : items.length === 0 ? (
        <div className="flex h-[268px] items-center justify-center">
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('analytics.noData')} />
        </div>
      ) : (
        <div className="flex h-[268px] flex-col justify-start gap-4 overflow-y-auto pt-1">
          {items.map((item, idx) => {
            const count = item.count ?? 0;
            const failed = item.failedCount ?? 0;
            const pct = maxCount > 0 ? Math.max(6, Math.round((count / maxCount) * 100)) : 0;
            const isTop3 = idx < 3;
            return (
              <div key={`${item.label}-${idx}`} className="space-y-1.5">
                <div className="flex items-center justify-between gap-2 text-xs">
                  <div className="flex min-w-0 items-center gap-2">
                    <span
                      className={
                        'inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-md text-[11px] font-semibold tabular-nums ' +
                        (isTop3
                          ? tone === 'danger'
                            ? 'bg-red-500/15 text-[color:var(--gowind-danger-text)]'
                            : 'bg-[color:var(--ant-color-primary-bg)] text-[color:var(--gowind-primary-text)]'
                          : 'bg-[color:var(--ant-color-fill-tertiary)] text-[color:var(--ant-color-text-secondary)]')
                      }
                    >
                      {idx + 1}
                    </span>
                    <span
                      className={
                        'truncate text-[13px] font-medium text-[color:var(--ant-color-text)] ' +
                        (monoLabel ? 'font-mono text-xs' : '')
                      }
                      title={item.label}
                    >
                      {item.label}
                    </span>
                    {showFailedBadge && failed > 0 && (
                      <Tag color="error" className="!m-0 !px-1.5 !text-[11px] !leading-[18px]">
                        {t('analytics.failedBadge', { count: failed })}
                      </Tag>
                    )}
                  </div>
                  <span className="shrink-0 text-xs font-medium tabular-nums text-[color:var(--ant-color-text-secondary)]">
                    {t('analytics.timesUnit', { count })}
                  </span>
                </div>
                <div className="h-1.5 w-full overflow-hidden rounded-full bg-[color:var(--ant-color-fill-tertiary)]">
                  <div
                    className="h-full rounded-full transition-all duration-300"
                    style={{
                      width: `${pct}%`,
                      backgroundColor:
                        tone === 'danger'
                          ? 'var(--ant-color-error)'
                          : 'var(--ant-color-primary)',
                    }}
                  />
                </div>
              </div>
            );
          })}
        </div>
      )}
    </Card>
  );
};
