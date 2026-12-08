import type { CSSProperties, ReactNode } from 'react';

interface StatsCardProps {
  title: string;
  value: number;
  icon: ReactNode;
  /** 图标底/文字同系语义色：blue（首卡）自动跟随主题主色，其余走语义扩展色 */
  tone?: 'blue' | 'cyan' | 'violet' | 'emerald';
}

// 图标色分亮/暗两档：-400 是为深底校准的（浅底实测 1.8~2.9:1，连图形 3:1 都不够），
// 亮色侧改用 -600/-700；blue 档直接消费主题 token，切换主题预设时同步联动。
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
 * 统计卡片组件：标题 + 大数值 + 语义色图标块。
 * 静止表面档与全局 Card / 列表卡统一（docs/design-language.md §2.2 / §4）：
 * 浅色 1px 描边 + 0 1px 2px 轻投影，暗色 L1 面 + 8% 白描边无投影，非点击卡不做悬浮抬起。
 */
export const StatsCard = ({ title, value, icon, tone = 'blue' }: StatsCardProps) => {
  const toneStyle = TONE_STYLES[tone];
  return (
    <div
      className={
        'relative h-full overflow-hidden rounded-xl border border-solid ' +
        'border-[color:var(--ant-color-border-secondary)] ' +
        'bg-[color:var(--ant-color-bg-container)] p-5 ' +
        'shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:shadow-none'
      }
    >
      {/* 左上角克制微光，保持低干扰层次 */}
      <div
        className="pointer-events-none absolute -top-10 -left-10 h-28 w-28 rounded-full opacity-70"
        style={toneStyle.glowStyle}
      />
      <div className="relative flex items-start justify-between">
        <div className="flex-1 min-w-0">
          <div className="mb-3 text-sm text-[color:var(--ant-color-text-secondary)]">
            {title}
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
    </div>
  );
};
