<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';

import { Select } from 'ant-design-vue';
import { useUserStore } from '@vben/stores';
import { $t } from '@vben/locales';

import { fetchListTenants, PaginationQuery } from '#/api';
import {
  clearImpersonatedTenant,
  getImpersonatedTenant,
  setImpersonatedTenant,
} from '#/utils/tenant-impersonate';

/**
 * 代租户操作切换器（issue #13）：平台管理员选择生效租户——选中的租户 ID
 * 经请求拦截器走 X-Tenant-Id，后端把数据面与租户闸门切到该租户；"平台全域"
 * 即不携带头，回到现状的全域视图。非平台管理员不渲染。
 *
 * 切换/清除后整页重载：数据面、菜单/路由（登录期生成）与查询缓存必须按新生效
 * 租户整体重建，只失效 query cache 不会重取导航，会出现"租户数据 + 平台菜单"。
 */
const userStore = useUserStore();
const isPlatformAdmin = computed(() =>
  (userStore.userInfo?.roles ?? []).includes('platform:admin'),
);

const current = ref<{ id: string; name: string }>(
  getImpersonatedTenant() ?? { id: '', name: '' },
);
const serverItems = ref<any[]>([]);
// null = 列表未返回/请求失败，此时不得做"租户已删除"判定。
const total = ref<number | null>(null);

onMounted(async () => {
  if (!isPlatformAdmin.value) return;
  try {
    const result = await fetchListTenants(
      new PaginationQuery({ paging: { page: 1, pageSize: 200 } }),
    );
    serverItems.value = result.items ?? [];
    const n = Number(result.total);
    total.value = Number.isFinite(n) ? n : null;
  } catch (error) {
    console.error('[TenantSwitcher] 租户列表加载失败:', error);
    serverItems.value = [];
    total.value = null;
  }
});

const serverOptions = computed<{ value: string; label: string }[]>(() =>
  serverItems.value.map((it: any) => ({
    value: it.id != null ? String(it.id) : '',
    label: String(it.name || it.code || String(it.id)),
  })),
);

// 列表是否完整：total 已知且不超过当前页条数。超过 pageSize（或 total 缺失）
// 时不能凭"不在本页"判定租户已删除，否则第 201 个及以后的租户会被静默清空。
const listComplete = computed(
  () => total.value !== null && total.value <= serverItems.value.length,
);

// 持久化选择不在当前页（>200 条，或列表请求被代租户闸门拒绝）时补一个缓存项，
// 避免下拉只显示裸 ID；是否真正失效由 listComplete 判定。
const options = computed<{ value: string; label: string }[]>(() => {
  const opts = [...serverOptions.value];
  if (current.value.id && !opts.some((o) => o.value === current.value.id)) {
    opts.unshift({
      value: current.value.id,
      label: current.value.name || current.value.id,
    });
  }
  return opts;
});

// 列表到达后对齐缓存：找到则同步改名；只有列表完整且确认不存在（租户被删）
// 才回落平台全域。请求失败/未返回/被代租户闸门拒绝时保持既有选择。
watch(
  [serverOptions, listComplete],
  () => {
    // 未返回/请求失败时 total 为 null：保持既有选择，不能把"没拉到"当"已删除"。
    if (total.value === null) return;

    const hit = serverOptions.value.find((o) => o.value === current.value.id);
    if (hit) {
      if (hit.label !== current.value.name) {
        current.value = { id: current.value.id, name: String(hit.label) };
        setImpersonatedTenant(current.value);
      }
      return;
    }

    if (current.value.id && listComplete.value) {
      current.value = { id: '', name: '' };
      clearImpersonatedTenant();
      window.location.reload();
    }
  },
  { immediate: true },
);

function handleChange(v: unknown) {
  const hit = options.value.find((o) => o.value === v);
  if (v && hit) {
    current.value = { id: hit.value, name: String(hit.label) };
    setImpersonatedTenant(current.value);
  } else {
    current.value = { id: '', name: '' };
    clearImpersonatedTenant();
  }
  // 整页重载：让菜单/路由、query cache 与后续请求全部按新生效租户重建。
  window.location.reload();
}
</script>

<template>
  <div v-if="isPlatformAdmin" class="tenant-switcher mr-2 flex items-center">
    <Select
      :value="current.id || undefined"
      :status="current.id ? 'warning' : undefined"
      :placeholder="$t('page.role.tenantSwitcherAllTenants')"
      show-search
      allow-clear
      :filter-option="
        (input: string, option: any) =>
          String(option?.label ?? '').toLowerCase().includes(input.toLowerCase())
      "
      style="min-width: 160px"
      @change="handleChange"
    >
      <Select.Option v-for="o in options" :key="o.value" :value="o.value">
        {{ o.label }}
      </Select.Option>
    </Select>
  </div>
</template>
