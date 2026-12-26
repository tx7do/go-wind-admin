import type { CSSProperties, ReactNode } from 'react';
import { ArrowDownOutlined, ArrowUpOutlined, RightOutlined } from '@ant-design/icons';

export interface StatsCardDelta {
  /** 百分比或差值文案，如 +12.5% / -3.2% / +2 */
  text: string;
  direction: 'up' | 'down' | 'flat';
  /** 附加说明，如 "较昨日" */
  label?: string;
}

interface StatsCardProps {
  title: string;
  value: number;
  icon: ReactNode;
  /** 图标底/文字同系语义色：blue（首卡）自动跟随主题主色，其余走语义扩展色 */
  tone?: 'blue' | 'cyan' | 'violet' | 'emerald';
  /** 副信息（如 "近 7 天新增 3"、"成功率 98.4%"） */
  subtitle?: ReactNode;
  /** 较昨日环比 */
  delta?: StatsCardDelta;
  /** 传入后卡片变为可点击跳转（仅可点击卡才带 hover 抬框反馈，docs/design-language.md §2.2） */
  onClick?: () => void;
}

const TONE_STYLES: Record<
  NonNullable<StatsCardProps['tone']>,
  { chipClass?: string; chipStyle?: CSSProperties; glowStyle: CSSProperties }
> = {
  blue: {
    chipStyle: {
      background: 'var(--ant-color-primary-bg)',
      color: 'var(--gowind-primary-text)',
    },
    glowStyle: {
      background:
        'radial-gradient(circle, color-mix(in srgb, var(--app-color-primary, #006be6) 12%, transparent) 0%, transparent 70%)',
    },
  },
  cyan: {
    chipClass: 'bg-cyan-500/12 text-cyan-700 dark:text-cyan-400',
    glowStyle: {
      background: 'radial-gradient(circle, rgba(6, 182, 212, 0.1) 0%, transparent 70%)',
    },
  },
  violet: {
    chipClass: 'bg-violet-500/12 text-violet-600 dark:text-violet-400',
    glowStyle: {
      background: 'radial-gradient(circle, rgba(139, 92, 246, 0.1) 0%, transparent 70%)',
    },
  },
  emerald: {
    chipClass: 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-400',
    glowStyle: {
      background: 'radial-gradient(circle, rgba(16, 185, 129, 0.1) 0%, transparent 70%)',
    },
  },
};

/**
 * 统计卡片组件：标题 + 大数值 + 环比/副信息 + 语义色图标块。
 */
export const StatsCard = ({
  title,
  value,
  icon,
  tone = 'blue',
  subtitle,
  delta,
  onClick,
}: StatsCardProps) => {
  const toneStyle = TONE_STYLES[tone];
  const interactive = typeof onClick === 'function';

  return (
    <div
      role={interactive ? 'button' : undefined}
      tabIndex={interactive ? 0 : undefined}
      onClick={onClick}
      onKeyDown={
        interactive
          ? (e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                onClick();
              }
            }
          : undefined
      }
      className={
        'group relative h-full overflow-hidden rounded-xl border border-solid ' +
        'border-[color:var(--ant-color-border-secondary)] ' +
        'bg-[color:var(--ant-color-bg-container)] p-5 ' +
        'shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:shadow-none ' +
        (interactive
          ? 'cursor-pointer transition-all duration-200 hover:border-[color:var(--ant-color-primary-border)] hover:shadow-[0_4px_12px_rgba(0,0,0,0.08)] dark:hover:shadow-none'
          : '')
      }
    >
      <div
        className="pointer-events-none absolute -top-10 -left-10 h-28 w-28 rounded-full opacity-70"
        style={toneStyle.glowStyle}
      />
      <div className="relative flex items-start justify-between">
        <div className="flex-1 min-w-0">
          <div className="mb-2.5 flex items-center gap-1 text-sm text-[color:var(--ant-color-text-secondary)]">
            <span className="truncate">{title}</span>
            {interactive && (
              <RightOutlined className="text-[10px] opacity-0 transition-opacity duration-200 group-hover:opacity-70" />
            )}
          </div>
          <div className="text-[28px] leading-none font-semibold tracking-tight text-[color:var(--ant-color-text)] tabular-nums">
            {value.toLocaleString()}
          </div>
        </div>
        <div
          className={
            'flex shrink-0 items-center justify-center w-11 h-11 rounded-lg ml-3 ' +
            (toneStyle.chipClass ?? '')
          }
          style={toneStyle.chipStyle}
        >
          {icon}
        </div>
      </div>

      {(delta || subtitle) && (
        <div
          className="relative mt-3.5 flex flex-wrap items-center gap-x-2.5 gap-y-1 pt-2.5 text-xs"
          style={{ borderTop: '1px solid var(--ant-color-split)' }}
        >
          {delta && (
            <span className="inline-flex items-center gap-1">
              <span
                className={
                  'inline-flex items-center gap-0.5 font-medium tabular-nums ' +
                  (delta.direction === 'up'
                    ? 'text-[color:var(--gowind-success-text)]'
                    : delta.direction === 'down'
                      ? 'text-[color:var(--gowind-danger-text)]'
                      : 'text-[color:var(--ant-color-text-secondary)]')
                }
              >
                {delta.direction === 'up' && <ArrowUpOutlined className="text-[10px]" />}
                {delta.direction === 'down' && <ArrowDownOutlined className="text-[10px]" />}
                {delta.text}
              </span>
              {delta.label && (
                <span className="text-[color:var(--ant-color-text-secondary)]">{delta.label}</span>
              )}
            </span>
          )}
          {subtitle && (
            <span className="text-[color:var(--ant-color-text-secondary)] tabular-nums">
              {subtitle}
            </span>
          )}
        </div>
      )}
    </div>
  );
};
