<template>
  <Grid :table-title="$t('page.workflow.tabDefinitions')">
    <template #toolbar-tools>
      <a-tooltip :title="platformScope ? $t('page.workflow.platformScopeHint') : ''">
        <TableAddButton
          class="mr-2"
          :text="$t('page.workflow.newDefinition')"
          :disabled="platformScope"
          @click="openCreate"
        />
      </a-tooltip>
    </template>
    <template #version="{ row }">{{ row.version ? `v${row.version}` : '—' }}</template>
    <template #definitionStatus="{ row }">
      <a-tag v-if="row.definitionStatus === 'ENABLED'" color="green">
        {{ $t('page.workflow.defEnabled') }}
      </a-tag>
      <a-tag v-else-if="row.definitionStatus === 'DISABLED'" color="red">
        {{ $t('page.workflow.defDisabled') }}
      </a-tag>
      <a-tag v-else>{{ $t('page.workflow.defDraft') }}</a-tag>
    </template>
    <template #createdAt="{ row }">{{ formatWorkflowTime(row.createdAt) }}</template>
    <template #action="{ row }">
      <TableActions :row="row" :actions="buildActions(row)" />
    </template>
  </Grid>

  <!-- 新建定义弹窗：服务端强制落 DRAFT -->
  <a-modal
    v-model:open="createOpen"
    :title="$t('page.workflow.newDefinition')"
    :confirm-loading="creating"
    @ok="submitCreate"
  >
    <a-form ref="createFormRef" :model="createForm" layout="vertical">
      <a-form-item :label="$t('page.workflow.code')" name="code" required>
        <a-input v-model:value="createForm.code" placeholder="approval-demo" />
      </a-form-item>
      <a-form-item :label="$t('page.workflow.colRemark')" name="remark">
        <a-input v-model:value="createForm.remark" :placeholder="$t('page.workflow.remarkPlaceholder')" />
      </a-form-item>
    </a-form>
  </a-modal>

  <!-- 设计器抽屉：仅 DRAFT 可编辑（组件随 designerDef 出现/销毁） -->
  <DesignerDrawer
    v-if="designerDef"
    :def="designerDef"
    @close="designerDef = undefined"
    @saved="onDesignerSaved"
  />
</template>

<script lang="ts" setup>
/**
 * 流程定义管理（M3 vben 移植，react/ele 同构）：useVbenVxeGrid 标准列表
 * （vben 端定式）+ 新建（DRAFT）+ 设计器抽屉（DRAFT 可编辑保存）+ 发布
 * （服务端 flow.ValidateDefinition 校验）/禁用。
 *
 * 定义不可变语义：ENABLED 后内容不可改，改动须新建版本。平台全域视图
 * （未选生效租户）禁用新建——tid=0 的定义无法被发起，属死数据。
 *
 * 操作列：TableActions icon+text 定式——设计（LucideFilePenLine，草稿）/
 * 发布（LucideCheck，草稿）/禁用（LucidePause，已启用）。
 */
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, reactive, ref } from 'vue';

import { LucideCheck, LucideFilePenLine, LucidePause } from '@vben/icons';

import dayjs from 'dayjs';
import { message } from 'ant-design-vue';

import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableAddButton from '#/components/TableAddButton.vue';
import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { apiClient } from '#/api/client';
import { $t } from '#/locales';
import { getImpersonatedTenant } from '#/utils/tenant-impersonate';
import DesignerDrawer, { type DesignerDef } from './designer-drawer.vue';
import { useUserStore } from '@vben/stores';

const formatWorkflowTime = (value?: string | null) =>
  value ? dayjs(String(value)).format('YYYY-MM-DD HH:mm:ss') : '—';

// 代租户态读取一次即可：切换租户走整页重载
// 平台全域视图 = 无代租户 且 用户自身不属于任何租户（租户用户直登时
// 没有代租户记录，但 JWT 自带租户上下文，新建/提交按其租户生效）。
// Number 判 '0'：基座 isTenantUser() 不排平台租户 0，这里显式排。
const platformScope =
  getImpersonatedTenant() === null &&
  !Number(useUserStore().userInfo?.tenantId ?? 0);

const designerDef = ref<DesignerDef>();

const gridOptions: VxeGridProps = {
  toolbarConfig: { refresh: true, zoom: true },
  height: 'auto',
  pagerConfig: {},
  rowConfig: { isHover: true, keyField: 'id' },
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }) => {
        const res = await apiClient.workflowService.ListWorkflowDefinition({
          page: page.currentPage || 1,
          pageSize: page.pageSize || 20,
          sorting: [],
        });
        return { items: res.items ?? [], total: Number(res.total ?? 0) };
      },
    },
  },
  columns: [
    { title: $t('page.workflow.colCode'), field: 'code', minWidth: 160 },
    {
      title: $t('page.workflow.colVersion'),
      field: 'version',
      width: 90,
      slots: { default: 'version' },
    },
    {
      title: $t('page.workflow.colStatusDef'),
      field: 'definitionStatus',
      width: 110,
      slots: { default: 'definitionStatus' },
    },
    { title: $t('page.workflow.colRemark'), field: 'remark', minWidth: 200 },
    {
      title: $t('page.workflow.colCreatedAt'),
      field: 'createdAt',
      minWidth: 160,
      formatter: ({ cellValue }) => (cellValue ? dayjs(String(cellValue)).format('YYYY-MM-DD HH:mm:ss') : '—'),
    },
    {
      title: $t('page.workflow.colAction'),
      field: 'action',
      fixed: 'right',
      width: 200,
      slots: { default: 'action' },
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions });

// ===================== 新建 =====================
const createOpen = ref(false);
const creating = ref(false);
const createFormRef = ref();
const createForm = reactive({ code: '', remark: '' });

function openCreate() {
  if (platformScope) return; // 门控兜底（按钮已禁用）
  createForm.code = '';
  createForm.remark = '';
  createOpen.value = true;
}

async function submitCreate() {
  try {
    await createFormRef.value?.validate();
  } catch {
    return; // 校验失败：antdv 已在表单上标错
  }
  creating.value = true;
  try {
    await apiClient.workflowService.CreateWorkflowDefinition({
      data: {
        code: createForm.code,
        remark: createForm.remark || undefined,
        nodeConfig: '',
        formSchema: '[]',
      },
    });
    message.success($t('page.workflow.created'));
    createOpen.value = false;
    gridApi.reload();
  } catch (err: any) {
    console.error('create workflow definition failed', err);
    message.error(err?.message || $t('page.workflow.saveFailed'));
  } finally {
    creating.value = false;
  }
}

// ===================== 发布/禁用 =====================
async function toggleStatus(row: any, enable: boolean) {
  if (!row.id) return;
  try {
    await apiClient.workflowService.UpdateWorkflowDefinition({
      id: String(row.id),
      data: { definitionStatus: enable ? 'ENABLED' : 'DISABLED' },
      updateMask: 'definitionStatus',
    });
    message.success($t(enable ? 'page.workflow.published' : 'page.workflow.disabled'));
    gridApi.reload();
  } catch (err: any) {
    console.error('toggle workflow definition status failed', err);
    message.error(err?.message || $t('page.workflow.publishFailed'));
  }
}

// ===================== 设计器 =====================
function buildActions(row: any): TableAction[] {
  return [
    ...(row.definitionStatus === 'DRAFT'
      ? [
          {
            key: 'design',
            label: $t('page.workflow.design'),
            icon: h(LucideFilePenLine),
            onClick: () => (designerDef.value = row),
          },
          {
            key: 'publish',
            label: $t('page.workflow.publish'),
            icon: h(LucideCheck),
            onClick: () => toggleStatus(row, true),
          },
        ]
      : []),
    ...(row.definitionStatus === 'ENABLED'
      ? [
          {
            key: 'disable',
            label: $t('page.workflow.disable'),
            icon: h(LucidePause),
            danger: true,
            onClick: () => toggleStatus(row, false),
          },
        ]
      : []),
  ];
}

function onDesignerSaved() {
  designerDef.value = undefined;
  gridApi.reload();
}
</script>
