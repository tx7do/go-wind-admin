import { useEffect, useMemo, useState } from 'react';
import { Select } from 'antd';
import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { PaginationQuery, useUserStore } from '@go-wind/admin-react';
import { fetchListTenants } from '@/api/hooks/tenant';
import { useTenantImpersonateStore } from '@/stores/tenant-impersonate';

interface TenantOption {
  value: string;
  label: string;
}

/**
 * 代租户操作切换器（issue #13）：平台管理员在头部选择生效租户——选中的
 * 租户 ID 经请求拦截器走 X-Tenant-Id，后端把数据面与租户闸门切到该租户；
 * "平台全域"即不携带头，回到现状的全域视图。非平台管理员不渲染。
 *
 * 切换/清除后整页重载：数据面、菜单/路由（登录期生成）与查询缓存必须按新生效
 * 租户整体重建，只失效 query cache 不会重取导航，会出现"租户数据 + 平台菜单"。
 */
export const TenantSwitcher = () => {
  const { t } = useTranslation('tenant-switcher');
  const isPlatformAdmin =
    useUserStore((s) => s.userRoles?.includes('platform:admin')) ?? false;
  const { tenantId, tenantName, setTenant, clearTenant } = useTenantImpersonateStore();
  const [loaded, setLoaded] = useState(false);

  const { data } = useQuery({
    queryKey: ['listTenants', 'impersonate'],
    enabled: isPlatformAdmin && loaded,
    queryFn: () =>
      fetchListTenants(new PaginationQuery({ paging: { page: 1, pageSize: 200 } })),
  });

  useEffect(() => {
    if (isPlatformAdmin) {
      setLoaded(true);
    }
  }, [isPlatformAdmin]);

  const serverOptions = useMemo<TenantOption[]>(
    () =>
      (data?.items ?? []).map((it: any) => ({
        value: it.id != null ? String(it.id) : '',
        label: it.name || it.code || String(it.id),
      })),
    [data],
  );

  // 列表是否完整：total 已知且不超过当前页条数。超过 pageSize（或 total 缺失）
  // 时不能凭"不在本页"判定租户已删除，否则第 201 个及以后的租户会被静默清空。
  const listComplete = useMemo(() => {
    const total = Number(data?.total);
    return Number.isFinite(total) && total <= serverOptions.length;
  }, [data, serverOptions]);

  // 持久化选择不在当前页（>200 条，或列表请求被代租户闸门拒绝）时补一个缓存项，
  // 避免下拉只显示裸 ID；是否真正失效由 listComplete 判定。
  const options = useMemo<TenantOption[]>(() => {
    if (tenantId && !serverOptions.some((o) => o.value === tenantId)) {
      return [{ value: tenantId, label: tenantName || tenantId }, ...serverOptions];
    }
    return serverOptions;
  }, [serverOptions, tenantId, tenantName]);

  if (!isPlatformAdmin) return null;

  return (
    <Select
      showSearch
      allowClear
      value={tenantId || undefined}
      status={tenantId ? 'warning' : undefined}
      // 窄屏收窄，避免与折叠后的搜索胶囊/头像挤爆顶栏（sm 以上恢复 160）
      className="min-w-[100px] sm:min-w-[160px]"
      placeholder={t('allTenants')}
      options={options}
      filterOption={(input, option) =>
        String(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
      }
      onChange={(value: unknown) => {
        const picked = options.find((o) => o.value === value);
        if (value && picked) {
          setTenant(picked.value, String(picked.label));
        } else {
          clearTenant();
        }
        // 整页重载：让菜单/路由、query cache 与后续请求全部按新生效租户重建。
        window.location.reload();
      }}
      onOpenChange={(open: boolean) => {
        // 只有列表完整可用时才对齐缓存（租户改名/删除）：列表被截断或请求失败时
        // 保持既有选择，不能把"没拉到"误当成"已删除"。
        if (!open || !data || !listComplete || !tenantId) return;
        const hit = serverOptions.find((o) => o.value === tenantId);
        if (!hit) {
          clearTenant();
          window.location.reload();
        } else if (hit.label !== tenantName) {
          setTenant(tenantId, hit.label);
        }
      }}
    />
  );
};
