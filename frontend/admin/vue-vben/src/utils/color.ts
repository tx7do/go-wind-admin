/**
 * 基于字符串稳定分配一个 antd 预设调色板名。
 * 返回的预设名交给 <a-tag :color> 渲染，由 antd 主题 token 驱动，
 * 亮/暗模式自动切换，避免自制 hsl 浅色在暗黑下产生刺眼色块。
 * 同一字符串始终映射到同一颜色，保证区分度稳定。
 */
const PRESET_COLORS = [
  'blue',
  'purple',
  'cyan',
  'green',
  'magenta',
  'pink',
  'red',
  'orange',
  'volcano',
  'geekblue',
  'lime',
  'gold',
] as const;

export type PresetColorName = (typeof PRESET_COLORS)[number];

const hashString = (str: string): number => {
  let hash = 0;
  for (let i = 0; i < str.length; i++) {
    hash = str.charCodeAt(i) + ((hash << 5) - hash);
  }
  return Math.abs(hash);
};

export const getRandomColor = (str: string): PresetColorName => {
  const hue = hashString(str) % PRESET_COLORS.length;
  return PRESET_COLORS[hue]!;
};

/**
 * 根据首字符稳定分配一个 antd 预设调色板名（用于头像占位）。
 * 同样由 antd 主题 token 驱动，亮/暗模式自动切换。
 */
export const getCharColor = (char: string): PresetColorName => {
  const hue = hashString(char) % PRESET_COLORS.length;
  return PRESET_COLORS[hue]!;
};

/**
 * Telegram 风格默认头像渐变色（按 userId % 7 稳定分配，无 ID 时按 fallback 字符串哈希兜底）
 */
const TELEGRAM_AVATAR_GRADIENTS = [
  'linear-gradient(180deg, #f37f78 0%, #d4525a 100%)', // Red / Coral
  'linear-gradient(180deg, #ffa74d 0%, #e5722b 100%)', // Orange
  'linear-gradient(180deg, #8b85f7 0%, #5c52e5 100%)', // Violet
  'linear-gradient(180deg, #6ccf5b 0%, #34a849 100%)', // Green
  'linear-gradient(180deg, #33c9d4 0%, #1b9aa6 100%)', // Cyan
  'linear-gradient(180deg, #52b2f5 0%, #2181d6 100%)', // Blue
  'linear-gradient(180deg, #d77be8 0%, #b545cf 100%)', // Pink
] as const;

export const TELEGRAM_AVATAR_TEXT_SHADOW = '0 1px 2px rgba(0, 0, 0, 0.18)';

export function getTelegramAvatarBackground(
  id?: number | string | null,
  fallback?: string,
): string {
  const numId = id !== undefined && id !== null && id !== '' ? Number(id) : Number.NaN;
  const index = Number.isFinite(numId)
    ? Math.abs(Math.trunc(numId)) % TELEGRAM_AVATAR_GRADIENTS.length
    : fallback
      ? hashString(fallback) % TELEGRAM_AVATAR_GRADIENTS.length
      : 0;
  return TELEGRAM_AVATAR_GRADIENTS[index]!;
}

export function getUserDisplayName(user?: {
  nickname?: string | null;
  realname?: string | null;
  username?: string | null;
} | null): string {
  return (user?.realname || user?.nickname || user?.username || '').trim();
}

export function getUserAvatarInitial(user?: {
  nickname?: string | null;
  realname?: string | null;
  username?: string | null;
} | null): string {
  const name = getUserDisplayName(user);
  return name ? (Array.from(name)[0]?.toUpperCase() ?? '?') : '?';
}
