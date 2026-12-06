import {
  useMutation,
  useQuery,
  type UseMutationOptions,
  type UseQueryOptions,
} from "@tanstack/vue-query";
import type {
  authenticationservicev1_GenerateCaptchaResponse,
  authenticationservicev1_LoginRequest,
  authenticationservicev1_LoginResponse,
  authenticationservicev1_ResetPasswordByCodeRequest,
} from "@/api/generated/admin/service/v1";
import { apiClient } from "@/api/client";
import { queryClient } from "@/plugins/vue-query";

// 直接导出函数，供非 Vue 上下文使用
// 渐进式验证码（issue #1）：dist 的 use-auth 吞掉登录错误只回 {userInfo:null}，
// 页面无法区分「密码错」与「需要验证码」——gateway 是宿主代码，错误必经此层，
// 在此截获最后Reject对象供页面读取 reason。
let lastLoginReject: any = null;

export function consumeLastLoginReject(): any {
  const e = lastLoginReject;
  lastLoginReject = null;
  return e;
}

export async function login(request: authenticationservicev1_LoginRequest) {
  try {
    return await apiClient.authenticationService.Login(request);
  } catch (e) {
    lastLoginReject = e;
    throw e;
  }
}

export async function logout() {
  return apiClient.authenticationService.Logout({});
}


export async function generateCaptcha() {
  return apiClient.authenticationService.GenerateCaptcha({});
}

export async function refreshToken() {
  return apiClient.authenticationService.RefreshToken({
    grant_type: "refresh_token",
  });
}

// ------------------------------
// 忘记密码（对齐 react 基准的两步流：发送验证码 → 验证码+新密码重置；
// 邮箱走 SMTP，手机号走短信渠道）
// ------------------------------
export async function forgotPassword(identifier: string) {
  return apiClient.authenticationService.ForgotPassword({ identifier });
}

export async function resetPasswordByCode(
  params: authenticationservicev1_ResetPasswordByCodeRequest
) {
  return apiClient.authenticationService.ResetPasswordByCode(params);
}

// ------------------------------
// 登录（Mutation）
// ------------------------------
export function useLogin(
  options?: UseMutationOptions<
    authenticationservicev1_LoginResponse,
    Error,
    authenticationservicev1_LoginRequest
  >
) {
  return useMutation({
    mutationFn: (req) => login(req),
    ...options,
  });
}

// ------------------------------
// 登录（Mutation - GET）
// ------------------------------
export const loginMutation = queryClient.getMutationCache().build(queryClient, {
  mutationKey: ["login"],
  mutationFn: login,
  retry: 0,
});

// ------------------------------
// 登出（Mutation）
// ------------------------------
export function useLogout(options?: UseMutationOptions<{}, Error, {}>) {
  return useMutation({
    mutationFn: () => logout(),
    ...options,
  });
}

// ------------------------------
// 登出（Mutation - GET）
// ------------------------------
export const logoutMutation = queryClient.getMutationCache().build(queryClient, {
  mutationKey: ["logout"],
  mutationFn: logout,
  retry: 0,
});


// ------------------------------
// 刷新 Token（Mutation）
// ------------------------------
export function useRefreshToken(
  options?: UseMutationOptions<
    authenticationservicev1_LoginResponse,
    Error,
    authenticationservicev1_LoginRequest
  >
) {
  return useMutation({
    mutationFn: () => refreshToken(),
    ...options,
  });
}

// ------------------------------
// 刷新 Token（Mutation - GET）
// ------------------------------
export const refreshTokenMutation = queryClient.getMutationCache().build(queryClient, {
  mutationKey: ["refreshToken"],
  mutationFn: refreshToken,
  retry: 0,
});

// ------------------------------
// 获取验证码（Query - GET）
// ------------------------------
export function useGenerateCaptcha(
  options?: UseQueryOptions<authenticationservicev1_GenerateCaptchaResponse, Error>
) {
  return useQuery({
    queryKey: ["captcha"],
    queryFn: () => generateCaptcha(),
    ...options,
  });
}

// ==============================================
// 获取验证码 【给 Store / 外部调用】不带 Hook 的方法
// ==============================================
export async function fetchGenerateCaptcha() {
  return queryClient.fetchQuery({
    queryKey: ["generateCaptcha"],
    queryFn: () => generateCaptcha(),
    staleTime: 0,
    retry: 0,
  });
}
