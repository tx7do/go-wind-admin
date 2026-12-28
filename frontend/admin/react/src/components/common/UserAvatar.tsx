import { Avatar } from 'antd';
import {
  getTelegramAvatarBackground,
  getUserAvatarInitial,
  TELEGRAM_AVATAR_TEXT_SHADOW,
} from '@/utils';

export interface UserAvatarSubject {
  id?: string | number | null;
  avatar?: string | null;
  realname?: string | null;
  nickname?: string | null;
  username?: string | null;
}

export interface UserAvatarProps {
  user?: UserAvatarSubject | null;
  src?: string | null;
  name?: string | null;
  seed?: string | number | null;
  size?: number;
  fontSize?: number;
  className?: string;
}

/**
 * 统一用户头像组件：
 * - 有头像图片时直接渲染图片；
 * - 无头像时渲染 Telegram 7 色渐变 + 首字符（realname > nickname > username）+ 轻投影。
 */
export function UserAvatar({
  user,
  src,
  name,
  seed,
  size = 32,
  fontSize,
  className,
}: UserAvatarProps) {
  const avatarSrc = src ?? user?.avatar ?? undefined;
  const fallbackName = name ?? user?.realname ?? user?.nickname ?? user?.username ?? undefined;
  const initial = name
    ? (Array.from(name.trim())[0]?.toUpperCase() ?? '?')
    : getUserAvatarInitial(user);
  const bg = getTelegramAvatarBackground(seed ?? user?.id, fallbackName);
  const computedFontSize = fontSize ?? Math.max(11, Math.round(size * 0.42));

  return (
    <Avatar
      src={avatarSrc || undefined}
      size={size}
      className={className}
      style={
        !avatarSrc
          ? {
              background: bg,
              color: '#fff',
              fontSize: computedFontSize,
              fontWeight: size >= 48 ? 700 : 600,
              textShadow: TELEGRAM_AVATAR_TEXT_SHADOW,
              flexShrink: 0,
            }
          : { flexShrink: 0 }
      }
    >
      {!avatarSrc && initial}
    </Avatar>
  );
}

export default UserAvatar;
