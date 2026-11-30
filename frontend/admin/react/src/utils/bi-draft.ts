import { useTenantImpersonateStore } from '@/stores/tenant-impersonate';
import { useUserStore } from '@go-wind/admin-react';

/**
 * BI 本地草稿存储键（设计器无 id 模式落盘、仪表盘页草稿视图读取，两页共用）。
 *
 * 按「生效租户 + 当前用户」隔离：同一浏览器换账号 / 切租户（含代租户操作）
 * 互不串稿。历史裸键 `bi:schema:default` 跨身份互串，且草稿里的数据集配置
 * 可能引用另一身份的数据——不做迁移（草稿是一次性工作数据，直接作废旧键）。
 *
 * 键随读写时点现取（不是模块级常量）：设计器开着切租户后，尾部 flush 会落
 * 到新身份键下——极端场景可接受，好过错键归属。
 */
export function biDraftStorageKey(): string {
  const impersonated = useTenantImpersonateStore.getState().tenantId;
  const userStore = useUserStore.getState();
  const uid =
    userStore.userInfo?.id !== undefined && userStore.userInfo?.id !== null
      ? String(userStore.userInfo.id)
      : 'anonymous';
  const tid = impersonated || userStore.tenantId || '-';
  return `bi:schema:draft:${tid}:${uid}`;
}
