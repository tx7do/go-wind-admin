<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { SearchFieldDef } from '#/components/DynamicSearchBar.vue';

import { computed, ref, useSlots } from 'vue';

import dayjs from 'dayjs';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import DynamicSearchBar from '#/components/DynamicSearchBar.vue';

export type ErpGridQueryParams = {
  formValues: Record<string, any>;
  page: number;
  pageSize: number;
};

const props = withDefaults(
  defineProps<{
    columns: VxeGridProps<any>['columns'];
    exportConfig?: VxeGridProps<any>['exportConfig'];
    pageSize?: number;
    pageSizes?: number[];
    queryFn: (params: ErpGridQueryParams) => Promise<any>;
    searchFields: SearchFieldDef[];
    storageKey?: string;
    title: string;
    toolbarConfig?: VxeGridProps<any>['toolbarConfig'];
    transformParams?: (raw: Record<string, any>) => Record<string, any>;
  }>(),
  {
    exportConfig: () => ({}),
    pageSize: 20,
    pageSizes: () => [10, 20, 50, 100],
    storageKey: undefined,
    toolbarConfig: () => ({
      custom: true,
      export: true,
      refresh: true,
      zoom: true,
    }),
    transformParams: undefined,
  },
);

const slots = useSlots();
const tableLoading = ref(false);
const activeFilters = ref<Record<string, any>>({});

const forwardedSlots = computed(() =>
  Object.keys(slots).filter((name) => name !== 'form'),
);

/**
 * 将 DynamicSearchBar 的原始值自动映射为后端 PaginationQuery 过滤参数：
 * - dateRange: 若声明 rangeKeys，输出 startOf('day') / endOf('day')
 * - numberRange: 若声明 rangeKeys，可选 toCents（元 -> 分）
 */
function normalizeFilters(raw: Record<string, any>): Record<string, any> {
  const fieldMap = new Map<string, SearchFieldDef>();
  for (const field of props.searchFields) {
    fieldMap.set(field.key, field);
  }

  const out: Record<string, any> = {};
  for (const [key, val] of Object.entries(raw)) {
    const field = fieldMap.get(key);
    if (
      field?.type === 'dateRange' &&
      field.rangeKeys &&
      Array.isArray(val) &&
      val.length === 2
    ) {
      out[field.rangeKeys[0]] = dayjs(val[0])
        .startOf('day')
        .format('YYYY-MM-DD HH:mm:ss');
      out[field.rangeKeys[1]] = dayjs(val[1])
        .endOf('day')
        .format('YYYY-MM-DD HH:mm:ss');
      continue;
    }

    if (
      field?.type === 'numberRange' &&
      field.rangeKeys &&
      Array.isArray(val)
    ) {
      const [minVal, maxVal] = val;
      if (minVal !== undefined && minVal !== null && minVal !== '') {
        const n = Number(minVal);
        out[field.rangeKeys[0]] = field.toCents ? Math.round(n * 100) : n;
      }
      if (maxVal !== undefined && maxVal !== null && maxVal !== '') {
        const n = Number(maxVal);
        out[field.rangeKeys[1]] = field.toCents ? Math.round(n * 100) : n;
      }
      continue;
    }

    out[key] = val;
  }

  return props.transformParams ? props.transformParams(out) : out;
}

const [Grid, gridApi] = useVbenVxeGrid({
  // 传空 schema 以激活 Vben Grid 的 #form 插槽，将 DynamicSearchBar 内嵌进 Grid 卡片
  formOptions: {
    schema: [],
    showDefaultActions: false,
  },
  gridOptions: {
    toolbarConfig: props.toolbarConfig,
    height: 'auto',
    exportConfig: props.exportConfig,
    pagerConfig: {
      pageSize: props.pageSize,
      pageSizes: props.pageSizes,
    },
    rowConfig: {
      isHover: true,
    },
    columnConfig: {
      resizable: true,
    },
    proxyConfig: {
      ajax: {
        query: async ({
          page,
        }: {
          page: { currentPage: number; pageSize: number };
        }) => {
          tableLoading.value = true;
          try {
            return await props.queryFn({
              page: page.currentPage,
              pageSize: page.pageSize,
              formValues: normalizeFilters(activeFilters.value),
            });
          } finally {
            tableLoading.value = false;
          }
        },
      },
    },
    columns: props.columns,
  },
});

function handleSearch(values: Record<string, any>) {
  activeFilters.value = values;
  gridApi.query();
}

function handleReset() {
  activeFilters.value = {};
}

defineExpose({
  gridApi,
  query: () => gridApi.query(),
  reload: () => gridApi.reload(),
  getFilters: () => ({ ...activeFilters.value }),
});
</script>

<template>
  <Grid :table-title="title">
    <template #form>
      <DynamicSearchBar
        embedded
        :fields="searchFields"
        :loading="tableLoading"
        :storage-key="storageKey"
        @reset="handleReset"
        @search="handleSearch"
      />
    </template>

    <template
      v-for="slotName in forwardedSlots"
      :key="slotName"
      #[slotName]="slotProps"
    >
      <slot :name="slotName" v-bind="slotProps ?? {}" />
    </template>
  </Grid>
</template>
