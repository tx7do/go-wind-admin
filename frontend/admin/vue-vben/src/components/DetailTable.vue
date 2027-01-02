<script lang="ts" setup>
/**
 * 抽屉/弹窗内的明细表（vxe-table 封装）。
 *
 * 为什么存在：明细子表统一走 vxe，而不是 antd <a-table>。
 * - 外框、圆角、表头底色统一在这里，页面不再各自手写；
 * - 只读明细与可编辑行共用：columns 里用 slots.default 指定具名插槽，
 *   页面通过同名 <template #xxx="{ row, rowIndex }"> 渲染单元格；
 * - 不带工具栏/分页，高度随内容增长，超过 maxHeight 再内部滚动。
 */
import { $t } from '@vben/locales';
import { VxeColumn, VxeTable } from '@vben/plugins/vxe-table';

export interface DetailTableColumn {
  align?: string;
  field?: string;
  fixed?: string;
  formatter?: any;
  minWidth?: number | string;
  slots?: { default?: string };
  title?: string;
  type?: string;
  width?: number | string;
}

withDefaults(
  defineProps<{
    columns: DetailTableColumn[];
    data?: any[];
    emptyText?: string;
    loading?: boolean;
    /** 超过该高度后表体内部滚动 */
    maxHeight?: number | string;
    /** 行主键字段 */
    rowKey?: string;
  }>(),
  {
    data: () => [],
    emptyText: undefined,
    loading: false,
    maxHeight: 420,
    rowKey: undefined,
  },
);

function columnProps(col: DetailTableColumn): any {
  const { slots: _slots, ...rest } = col;
  return rest;
}
</script>

<template>
  <div class="overflow-hidden rounded-lg border border-border bg-card">
    <VxeTable
      :column-config="{ resizable: true }"
      :data="data"
      :empty-text="emptyText ?? $t('common.noData')"
      :loading="loading"
      :max-height="maxHeight"
      :row-config="rowKey ? { isHover: true, keyField: rowKey } : { isHover: true }"
      align="left"
      border="none"
      show-overflow
      size="small"
    >
      <VxeColumn
        v-for="(col, index) in columns"
        :key="col.field ?? col.type ?? index"
        v-bind="columnProps(col)"
      >
        <template v-if="col.slots?.default" #default="slotProps">
          <slot :name="col.slots.default" v-bind="slotProps" />
        </template>
      </VxeColumn>
    </VxeTable>
  </div>
</template>
