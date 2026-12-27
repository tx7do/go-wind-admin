/**
 * 数据验证相关工具函数
 */

import type { FormItemRule } from "element-plus";
import { i18n } from "@go-wind/admin-element";

const t = i18n.global.t;

/**
 * 判断是否是外部链接
 * @param path 路径字符串
 * @returns 是否是外部链接
 *
 * @example
 * ```ts
 * isExternal('https://example.com'); // true
 * isExternal('/dashboard'); // false
 * isExternal('mailto:admin@example.com'); // true
 * ```
 */
export function isExternal(path: string): boolean {
  return /^(https?:|http?:|mailto:|tel:)/.test(path);
}

/**
 * 判断是否是有效的 URL
 * @param url URL 字符串
 * @returns 是否是有效 URL
 *
 * @example
 * ```ts
 * isValidURL('https://example.com'); // true
 * isValidURL('not a url'); // false
 * ```
 */
export function isValidURL(url: string): boolean {
  try {
    new URL(url);
    return true;
  } catch {
    // URL 构造失败即非有效 URL
    return false;
  }
}

/**
 * 判断是否是邮箱地址
 * @param email 邮箱字符串
 * @returns 是否是有效邮箱
 */
export function isEmail(email: string): boolean {
  const pattern = /\w[-\w.+]*@([A-Za-z0-9][-A-Za-z0-9]+\.)+[A-Za-z]{2,14}/;
  return pattern.test(email);
}

/**
 * 判断是否是手机号码（中国大陆）
 * @param mobile 手机号字符串
 * @returns 是否是有效手机号
 */
export function isMobile(mobile: string): boolean {
  const pattern = /^1[3|4|5|6|7|8|9][0-9]\d{8}$/;
  return pattern.test(mobile);
}

/**
 * 表单验证规则生成器
 * 验证项用 getter 惰性求值，确保翻译在 i18n 初始化后才解析。
 */
export const VALIDATORS = {
  /** 必填项验证 */
  required(message: string): FormItemRule {
    return { required: true, message, trigger: "blur" };
  },

  /** 邮箱验证 */
  get email(): FormItemRule {
    return {
      type: "email",
      message: t("validation.email"),
      trigger: "blur",
    } as FormItemRule;
  },

  /** 手机号验证 */
  get mobile(): FormItemRule {
    return {
      pattern: /^1[3-9]\d{9}$/,
      message: t("validation.phone"),
      trigger: "blur",
    } as FormItemRule;
  },

  /** URL 验证 */
  get url(): FormItemRule {
    return {
      type: "url",
      message: t("validation.url"),
      trigger: "blur",
    } as FormItemRule;
  },

  /** 数字验证 */
  get number(): FormItemRule {
    return {
      type: "number",
      message: t("validation.number"),
      trigger: "blur",
    } as FormItemRule;
  },

  /** 整数验证 */
  get integer(): FormItemRule {
    return {
      type: "integer",
      message: t("validation.integer"),
      trigger: "blur",
    } as FormItemRule;
  },
};
