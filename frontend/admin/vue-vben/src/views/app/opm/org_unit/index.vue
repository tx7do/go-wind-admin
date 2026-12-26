<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, ref } from 'vue';

import { useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFilePenLine, LucideTrash2 } from '@vben/icons';
// lucide 离线集合未导出 PanelLeftClose（照 org-list.vue 的 LucideFolder 先例自建）
import { createIconifyIcon } from '@vben/icons';

const LucidePanelLeftClose = createIconifyIcon('lucide:panel-left-close');

import { notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { type identityservicev1_OrgUnit as OrgUnit } from '#/api';
import {
  fetchListOrgUnits,
  orgUnitStatusToColor,
  orgUnitStatusToName,
  orgUnitTypeListForQuery,
  orgUnitTypeToColor,
  orgUnitTypeToName,
  PaginationQuery,
  statusList,
  useDeleteOrgUnit,
} from '#/api';
import { $t } from '#/locales';
import SplitPane from '#/components/SplitPane.vue';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableAddButton from '#/components/TableAddButton.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import OrgDrawer from './org-drawer.vue';
import OrgTreePanel from '../user/list/org-list.vue';

// 左树选中机构（issue #5：左树右表布局）；undefined = 全部
const selectedOrgId = ref<string | undefined>(undefined);
const selectedOrgKey = ref<(number | string)[]>([]);

function handleOrgSelect(node: any) {
  // 左树用于导航聚焦：选中后按该机构过滤右表（parentId 精确匹配——
  // _id 后缀键在 makeQueryString 里不加 __contains，走 exact）。
  selectedOrgId.value = node?.id ? String(node.id) : undefined;
  selectedOrgKey.value = node?.id ? [`${node.parentId ?? ''}-${node.id}`] : [];
  // gridApi 在本文件后段才解构（模板事件晚于装配，运行时必然就绪）
  gridApi?.reload();
}

const { mutateAsync: deleteOrgUnit } = useDeleteOrgUnit();

const formOptions: VbenFormProps = {
  // 默认展开
  // 控制表单是否显示折叠按钮
  showCollapseButton: false,
  // 按下回车时是否提交表单
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.orgUnit.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.orgUnit.code'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('ui.table.status'),
      componentProps: {
        options: statusList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.orgUnit.type'),
      componentProps: {
        options: orgUnitTypeListForQuery,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<OrgUnit> = {
  toolbarConfig: {
    custom: true,
    export: true,
    // import: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  exportConfig: {},
  pagerConfig: {
    enabled: false,
  },
  rowConfig: {
    isHover: true,
  },

  treeConfig: {
    childrenField: 'children',
    rowField: 'id',
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        // 左树选中机构注入 parentId 过滤（_id 后缀走精确匹配，issue #5）
        const merged = { ...formValues };
        if (selectedOrgId.value) {
          merged.parentId = selectedOrgId.value;
        }
        return await fetchListOrgUnits(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues: merged,
          }),
        );
      },
    },
  },

  columns: [
    // 弹性列一律给 minWidth：左树右表布局下右栏窄（1280 视口仅 ~730px），裸弹性列
    // 会被 fit 模式钳到 40px 下限且总宽溢出被裁剪——表头折行、固定列前露画布黑带、
    // 滚动机制失灵（scrollW 仍报容器宽）。给 minWidth 后 vxe 走"真溢出→横向滚动"路径。
    // minWidth 总和压到 ~1030（默认 75% 分栏右栏 ~1052px）：原先 1100 让备注列
    // 常态被压出横向滚动（2026-12-04 实测），收掉各列下限后默认视图免滚。
    { title: $t('page.orgUnit.name'), field: 'name', treeNode: true, minWidth: 120 },
    { title: $t('page.orgUnit.code'), field: 'code', minWidth: 90 },
    {
      title: $t('page.orgUnit.type'),
      field: 'type',
      slots: { default: 'orgUnitType' },
      width: 95,
    },
    { title: $t('page.orgUnit.description'), field: 'description', minWidth: 100 },
    { title: $t('page.orgUnit.leaderName'), field: 'leaderName', minWidth: 95 },
    {
      title: $t('ui.table.status'),
      field: 'status',
      slots: { default: 'status' },
      width: 95,
    },
    { title: $t('ui.table.sortOrder'), field: 'sortOrder', width: 70 },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 140,
    },
    { title: $t('ui.table.remark'), field: 'remark', minWidth: 80 },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 140,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListOrgUnits(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // 连接抽离的组件
  connectedComponent: OrgDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // 关闭时，重载表格数据
      gridApi.reload();
    }
  },
});

/* 打开模态窗口 */
function openDrawer(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });

  drawerApi.open();
}

/* 创建 */
function handleCreate() {

  openDrawer(true);
}

/* 编辑 */
function handleEdit(row: any) {
  openDrawer(false, row);
}

/* 删除 */
async function handleDelete(row: any) {

  try {
    await deleteOrgUnit({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

const expandAll = () => {
  gridApi.grid?.setAllTreeExpand(true);
};

const collapseAll = () => {
  gridApi.grid?.setAllTreeExpand(false);
};

/* 操作列描述符：编辑行内、删除 Popconfirm 确认（≤3 个全行内，定式由 TableActions 统一执行） */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.orgUnit.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <!-- 结构镜像 /opm/users（2026-12-05 调优）：裸 SplitPane 铺满内容区，Page 由
       ColPage 内部提供——原先外包 <Page auto-content-height> 叠出双重 16px 内缩
       （左卡 x=256 vs users 240，四边全差一档）。左树与 users 同款可折叠。 -->
  <div class="h-full">
    <SplitPane
      auto-content-height
      :left-collapsed-width="0"
      :left-collapsible="true"
      :left-max-width="40"
      :left-min-width="20"
      :left-width="25"
      :right-width="75"
      :resizable="true"
      :split-handle="true"
      :split-line="true"
    >
      <template #left="{ collapse }">
        <div class="relative h-full">
          <OrgTreePanel
            v-model:selected-keys="selectedOrgKey"
            @org-select="handleOrgSelect"
          />
          <button
            v-if="collapse"
            class="bg-background hover:bg-accent absolute top-2.5 right-2 z-10 flex size-6 items-center justify-center rounded-md border border-border text-muted-foreground transition-colors"
            :title="$t('ui.tree.collapse_panel')"
            type="button"
            @click="collapse()"
          >
            <LucidePanelLeftClose class="size-3.5" />
          </button>
        </div>
      </template>
      <div class="ml-3 h-full">
        <Grid :table-title="$t('menu.opm.orgUnit')">
      <template #toolbar-tools>
        <a-button class="mr-2" @click="expandAll">
          {{ $t('ui.tree.expand_all') }}
        </a-button>
        <a-button class="mr-2" @click="collapseAll">
          {{ $t('ui.tree.collapse_all') }}
        </a-button>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="org-units" />
        <TableAddButton @click="handleCreate" />
      </template>
      <template #status="{ row }">
        <a-tag :color="orgUnitStatusToColor(row.status)">
          {{ orgUnitStatusToName(row.status) }}
        </a-tag>
      </template>
      <template #orgUnitType="{ row }">
        <a-tag :color="orgUnitTypeToColor(row.type)">
          {{ orgUnitTypeToName(row.type) }}
        </a-tag>
      </template>
          <template #action="{ row }">
            <TableActions :row="row" :actions="buildRowActions()" />
          </template>
        </Grid>
      </div>
    </SplitPane>
    <Drawer />
  </div>
</template>
