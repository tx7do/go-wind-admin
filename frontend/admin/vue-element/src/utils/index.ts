/**
 * 工具函数统一导出
 */

// 数据验证
export { isExternal, isValidURL, isEmail, isMobile, VALIDATORS } from "./validate";

// 请求 ID（裸 fetch 导出通道手动补 X-Request-ID 用）
export { newRequestId } from "./request-id";

// 文件下载
export { downloadFile } from "@go-wind/admin-core";

export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-element";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";
export * from "@go-wind/admin-core";

export { default as cloneDeep } from "lodash.clonedeep";

/**
 * Telegram 风格默认头像渐变色（按 userId % 7 稳定分配，无 ID 时按 fallback 字符串哈希兜底）
 */
const TELEGRAM_AVATAR_GRADIENTS = [
  "linear-gradient(180deg, #f37f78 0%, #d4525a 100%)", // Red / Coral
  "linear-gradient(180deg, #ffa74d 0%, #e5722b 100%)", // Orange
  "linear-gradient(180deg, #8b85f7 0%, #5c52e5 100%)", // Violet
  "linear-gradient(180deg, #6ccf5b 0%, #34a849 100%)", // Green
  "linear-gradient(180deg, #33c9d4 0%, #1b9aa6 100%)", // Cyan
  "linear-gradient(180deg, #52b2f5 0%, #2181d6 100%)", // Blue
  "linear-gradient(180deg, #d77be8 0%, #b545cf 100%)", // Pink
] as const;

export const TELEGRAM_AVATAR_TEXT_SHADOW = "0 1px 2px rgba(0, 0, 0, 0.18)";

export function getTelegramAvatarBackground(
  id?: number | string | null,
  fallback?: string,
): string {
  const numId = id !== undefined && id !== null && id !== "" ? Number(id) : Number.NaN;
  let index = 0;
  if (Number.isFinite(numId)) {
    index = Math.abs(Math.trunc(numId)) % TELEGRAM_AVATAR_GRADIENTS.length;
  } else if (fallback) {
    let hash = 0;
    for (let i = 0; i < fallback.length; i++) {
      hash = fallback.charCodeAt(i) + ((hash << 5) - hash);
    }
    index = Math.abs(hash) % TELEGRAM_AVATAR_GRADIENTS.length;
  }
  return TELEGRAM_AVATAR_GRADIENTS[index]!;
}

export function getUserDisplayName(user?: {
  nickname?: string | null;
  realname?: string | null;
  username?: string | null;
} | null): string {
  return (user?.realname || user?.nickname || user?.username || "").trim();
}

export function getUserAvatarInitial(user?: {
  nickname?: string | null;
  realname?: string | null;
  username?: string | null;
} | null): string {
  const name = getUserDisplayName(user);
  return name ? (Array.from(name)[0]?.toUpperCase() ?? "?") : "?";
}
