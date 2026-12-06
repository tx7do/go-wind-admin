/**
 * BI api 型数据集的宿主取数 resolver——schema 与渲染器不认识 HTTP，
 * 这份文件是宿主与 BI 库的唯一缝合处。
 *
 * params 约定（即设计器数据集表单里 apiParams 填的 JSON）：
 *   path     必填；管理 API 路径（如 "/admin/v1/users"）
 *   method   可选；"GET"（默认）| "POST"
 *   query    可选；GET 查询串键值（值一律 String() 化，如 page/pageSize）
 *   body     可选；POST 请求体
 *   itemsKey 可选；响应中行数组的字段名，默认 "items"（List RPC 标准形态）
 *
 * 取数走 apiClient 同一条 transport 管线（token 注入/错误拦截/验证码
 * Header 全保留）；错误沿库的 fail-visible 通道进数据集卡片，不静默。
 */
import type { BiDatasetResolver } from "@go-wind/bi-core";

import { requestPath } from "@/api/client";

interface BiApiDatasetParams {
  path?: string;
  method?: "GET" | "POST";
  query?: Record<string, unknown>;
  body?: Record<string, unknown>;
  itemsKey?: string;
}

const genericApiResolver: BiDatasetResolver = async (_dataset, params) => {
  const cfg = (params ?? {}) as BiApiDatasetParams;
  if (!cfg.path) {
    throw new Error(
      "api dataset has no api.params.path — e.g. {\"path\":\"/admin/v1/users\"}",
    );
  }

  let path = cfg.path;
  if (cfg.query) {
    const qs = new URLSearchParams(
      Object.entries(cfg.query).map(([k, v]) => [k, String(v)]),
    ).toString();
    if (qs) path += (path.includes("?") ? "&" : "?") + qs;
  }

  const method = cfg.method ?? "GET";
  const resp = (await requestPath(
    path,
    method,
    method === 'POST' ? (cfg.body ?? {}) : undefined,
  )) as Record<string, unknown> | undefined;

  const key = cfg.itemsKey ?? "items";
  const rows = resp?.[key];
  if (!Array.isArray(rows)) {
    const keys = resp ? Object.keys(resp).join(', ') : '(empty)';
    throw new Error(`response has no array field "${key}" (keys: ${keys})`);
  }
  return rows;
};

/**
 * 任意 dataset.id 都落到通用 resolver（Proxy 兜底）；专属取数（非常规
 * 响应形态、多源拼装）在 specific 里按 id 注册即可覆盖。
 */
export function createBiResolvers(
  specific: Record<string, BiDatasetResolver> = {},
): Record<string, BiDatasetResolver> {
  return new Proxy(specific, {
    get(target, prop) {
      if (typeof prop !== 'string') return undefined;
      return target[prop] ?? genericApiResolver;
    },
  });
}

export const biResolvers: Record<string, BiDatasetResolver> = createBiResolvers();
