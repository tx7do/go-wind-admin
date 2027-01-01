<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { ElSelect, ElOption } from "element-plus";
import { useAppUserStore } from "@go-wind/admin-element";
import { PaginationQuery } from "@go-wind/admin-core";
import { fetchListTenants } from "@/api/composables/tenant";
import {
  getImpersonatedTenant,
  setImpersonatedTenant,
  clearImpersonatedTenant,
} from "@/utils/tenant-impersonate";

/**
 * 代租户操作切换器（issue #13）：平台管理员选择生效租户——选中的租户 ID
 * 经请求拦截器走 X-Tenant-Id，后端把数据面与租户闸门切到该租户；"平台全域"
 * 即不携带头，回到现状的全域视图。非平台管理员不渲染。
 *
 * 切换/清除后整页重载：数据面、菜单/路由（登录期生成）与查询缓存必须按新生效
 * 租户整体重建，只失效 query cache 不会重取导航，会出现"租户数据 + 平台菜单"。
 */
const userStore = useAppUserStore();
const isPlatformAdmin = computed(() =>
  (userStore.userInfo?.roles ?? []).includes("platform:admin"),
);

const current = ref<{ id: string; name: string }>(
  getImpersonatedTenant() ?? { id: "", name: "" },
);

const { data } = useQuery({
  queryKey: ["listTenants", "impersonate"],
  enabled: isPlatformAdmin,
  queryFn: () =>
    fetchListTenants(new PaginationQuery({ paging: { page: 1, pageSize: 200 } })),
});

// 显式给出元素类型：getter 里 `data.value as any` 会把整条链污染成 any，
// 下方 some/find 的回调参数随之失去上下文类型（noImplicitAny 报 TS7006）。
const serverOptions = computed<{ value: string; label: string }[]>(() =>
  ((data.value as any)?.items ?? []).map((it: any) => ({
    value: it.id != null ? String(it.id) : "",
    label: String(it.name || it.code || String(it.id)),
  })),
);

// 列表是否完整：total 已知且不超过当前页条数。超过 pageSize（或 total 缺失）
// 时不能凭"不在本页"判定租户已删除，否则第 201 个及以后的租户会被静默清空。
const listComplete = computed(() => {
  const total = Number((data.value as any)?.total);
  return Number.isFinite(total) && total <= serverOptions.value.length;
});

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
    // 未返回/请求失败时 data 为 undefined：保持既有选择，不能把"没拉到"当"已删除"。
    if (!data.value) return;

    const hit = serverOptions.value.find((o) => o.value === current.value.id);
    if (hit) {
      if (hit.label !== current.value.name) {
        current.value = { id: current.value.id, name: String(hit.label) };
        setImpersonatedTenant(current.value);
      }
      return;
    }

    if (current.value.id && listComplete.value) {
      current.value = { id: "", name: "" };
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
    current.value = { id: "", name: "" };
    clearImpersonatedTenant();
  }
  // 整页重载：让菜单/路由、query cache 与后续请求全部按新生效租户重建。
  window.location.reload();
}
</script>

<template>
  <div v-if="isPlatformAdmin" class="tenant-switcher">
    <ElSelect
      :model-value="current.id || undefined"
      class="tenant-switcher__select"
      :class="{ 'tenant-switcher__select--active': current.id }"
      :placeholder="$t('pages.tenant-switcher.allTenants')"
      filterable
      clearable
      style="min-width: 160px"
      @change="handleChange"
    >
      <ElOption
        v-for="o in options"
        :key="o.value"
        :label="o.label"
        :value="o.value"
      />
    </ElSelect>
  </div>
</template>

<style lang="scss" scoped>
.tenant-switcher {
  display: flex;
  align-items: center;
  margin-inline-end: 4px;
}

// 代租户中给选择器一圈警告色，避免"以为在看平台全域"的误操作。
.tenant-switcher__select--active :deep(.el-select__wrapper) {
  box-shadow: 0 0 0 1px var(--el-color-warning) inset;
}
</style>
