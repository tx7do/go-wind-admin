/**
 * ApiClient 单例
 *
 * 生成的代码提供了统一的 ApiClient，它通过 ClientTransport 接口发送请求。
 * 这里将已有的 requestApi（基于 axios 的 RequestClient）适配为 ClientTransport，
 * 保留 token 注入、错误拦截、自动刷新等全部已有逻辑。
 */
import { type ClientTransport, createApiClient } from "@/api/generated/admin/service/v1";
import { consumeCaptchaHeaders, requestApi } from "@go-wind/admin-react";

const transport: ClientTransport = {
  unary(path, method, body, _meta) {
    // 消费登录前由 auth store 设置的验证码 Header（一次性，取后即清）
    const headers = consumeCaptchaHeaders() ?? undefined;
    return requestApi({ body, headers, method, path });
  },
  serverStream(path, _meta) {
    // SSE 流由 transport/sse 模块独立管理，此处不应被调用
    throw new Error(`serverStream not supported via ApiClient: ${path}`);
  },
  byteStream(path, _meta) {
    // google.api.HttpBody 字节流（同 serverStream：二进制流不走 axios 适配层）
    throw new Error(`byteStream not supported via ApiClient: ${path}`);
  },
  duplexStream(path, _meta) {
    throw new Error(`duplexStream not supported via ApiClient: ${path}`);
  },
};

export const apiClient = createApiClient(transport);

/**
 * BI api 型数据集 resolver 的通用取数出口（见 utils/bi-resolvers.ts）。
 * 与 apiClient 走同一条 transport 管线——token 注入、错误拦截、验证码
 * Header 全保留，只是 path 由调用方给。仅限普通 unary。
 */
export function requestPath(
  path: string,
  method: 'GET' | 'POST',
  body?: Record<string, unknown>,
): Promise<unknown> {
  // 生成的 ClientTransport.unary 收 protojson 字符串体（与 apiClient 其余调用一致）；
  // meta 仅用于遥测标签，resolver 出口无服务上下文，给 path/method 占位
  return transport.unary(path, method, body ? JSON.stringify(body) : null, { method, service: path });
}
