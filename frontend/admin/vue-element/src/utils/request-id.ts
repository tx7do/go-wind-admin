/**
 * 请求 ID 生成器：与 @go-wind/admin-core transport 内置的 defaultIdGenerator
 * 同语义（优先 crypto.randomUUID，非安全上下文退化为时间随机串）。
 *
 * 供裸 fetch 通道（服务端导出等绕过 RequestClient 请求 id 拦截器的请求）手动补
 * X-Request-ID：缺失时后端兜底会按"每次中间件调用"各生成一个，同一请求的
 * 五类审计行跨表 request_id 对不上。
 */
export function newRequestId(): string {
  try {
    const id = globalThis.crypto?.randomUUID?.();
    if (typeof id === "string" && id.length > 0) {
      return id;
    }
  } catch {
    // 非安全上下文（HTTP 局域网）randomUUID 可能缺失或抛错——本地 best-effort
    // 兜底（退化为时间随机串），无需上抛。
  }
  return Math.random().toString(36).slice(2) + Date.now().toString(36);
}
