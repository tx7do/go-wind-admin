<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type { demoservicev1_LeaveRequest as LeaveRequest } from '#/api';

import { computed, h, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { LucideRotateCcw, LucideTrash2 } from '@vben/icons';
import { $t } from '@vben/locales';
import { useUserStore } from '@vben/stores';

import { message } from 'ant-design-vue';
import dayjs from 'dayjs';

import {
  applyLeave,
  deleteLeaveRequest,
  fetchListLeaveRequests,
  withdrawLeave,
  PaginationQuery,
} from '#/api';
import { getImpersonatedTenant } from '#/utils/tenant-impersonate';
import { useVbenVxeGrid } from '#/adapter/vxe-table';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableAddButton from '#/components/TableAddButton.vue';

/**
 * 请假 demo（M4 工作流示例业务）。
 * 前端只做三件事：提交申请（days 服务端按日历日算）、撤回（PENDING）、看状态流转；
 * 审批动作全部在审批中心（待办）里发生。后端接线见
 * service/leave_request_service.go；自举的 leave-demo 定义可在设计器改造。
 */
const LEAVE_TYPES = ['PERSONAL', 'ANNUAL', 'SICK', 'COMPENSATORY'] as const;

// 平台全域视图（无代租户 且 用户自身不属于任何租户）：请假是租户业务，
// 后端对 tid=0 的读写明确拒绝——前端不发请求、锁申请入口并给指引。
// Number 判 '0'：基座 isTenantUser() 不排平台租户 0，这里显式排。
const platformScope =
  getImpersonatedTenant() === null &&
  !Number(useUserStore().userInfo?.tenantId ?? 0);
type LeaveType = (typeof LEAVE_TYPES)[number];

const statusToColor: Record<string, string> = {
  PENDING: 'processing',
  APPROVED: 'success',
  REJECTED: 'error',
  WITHDRAWN: 'default',
};

const leaveTypeOptions = LEAVE_TYPES.map((v) => ({
  label: $t(`page.leaveDemo.leaveType.${v}`),
  value: v,
}));

const formOptions = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'applicantName',
      label: $t('page.leaveDemo.applicant'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'leaveType',
      label: $t('page.leaveDemo.leaveTypeLabel'),
      componentProps: {
        options: leaveTypeOptions,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.leaveDemo.statusLabel'),
      componentProps: {
        options: (Object.keys(statusToColor) as string[]).map((v) => ({
          label: $t(`page.leaveDemo.status.${v}`),
          value: v,
        })),
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<LeaveRequest> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: { isHover: true, keyField: 'id' },
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        if (platformScope) return { items: [], total: 0 };
        const values = (formValues ?? {}) as Record<string, any>;
        return fetchListLeaveRequests(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            // 枚举字段只从下拉取完整值，不给模糊输入框（仓库铁律：ID/枚举不进 contains 搜索）
            formValues: {
              status: values.status,
              leaveType: values.leaveType,
              applicantName: values.applicantName,
            },
          }),
        );
      },
    },
  },
  columns: [
    { title: $t('page.leaveDemo.applicant'), field: 'applicantName', minWidth: 110 },
    {
      title: $t('page.leaveDemo.leaveTypeLabel'),
      field: 'leaveType',
      minWidth: 100,
      formatter: ({ cellValue }) =>
        cellValue ? $t(`page.leaveDemo.leaveType.${cellValue}`) : '-',
    },
    {
      title: $t('page.leaveDemo.dateRange'),
      field: 'startDate',
      minWidth: 200,
      formatter: ({ row }) =>
        row.startDate && row.endDate
          ? `${dayjs(String(row.startDate)).format('YYYY-MM-DD')} ~ ${dayjs(String(row.endDate)).format('YYYY-MM-DD')}`
          : '-',
    },
    { title: $t('page.leaveDemo.days'), field: 'days', minWidth: 80 },
    {
      title: $t('page.leaveDemo.reason'),
      field: 'reason',
      minWidth: 180,
      showOverflow: 'tooltip',
      formatter: ({ cellValue }) => cellValue || '-',
    },
    {
      title: $t('page.leaveDemo.statusLabel'),
      field: 'status',
      slots: { default: 'status' },
      minWidth: 100,
    },
    { title: $t('page.leaveDemo.instanceId'), field: 'instanceId', minWidth: 110 },
    {
      title: $t('page.leaveDemo.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      minWidth: 160,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 170,
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

function reload() {
  gridApi.reload();
}

// ---- 申请抽屉 ----
const applyOpen = ref(false);
const applySaving = ref(false);
const applyFormRef = ref();
const applyForm = reactive({
  leaveType: 'ANNUAL' as LeaveType,
  startDate: undefined as string | undefined,
  endDate: undefined as string | undefined,
  reason: '',
});

const applyRules = computed(() => ({
  leaveType: [{ required: true, message: $t('page.leaveDemo.requiredDate') }],
  startDate: [{ required: true, message: $t('page.leaveDemo.requiredDate') }],
  endDate: [{ required: true, message: $t('page.leaveDemo.requiredDate') }],
  reason: [{ required: true, message: $t('page.leaveDemo.requiredReason') }],
}));

const daysPreview = computed(() => {
  const { startDate: s, endDate: e } = applyForm;
  if (!s || !e) return null;
  const days = dayjs(e).startOf('day').diff(dayjs(s).startOf('day'), 'day') + 1;
  return days > 0 ? days : null;
});

function openApply() {
  applyForm.leaveType = 'ANNUAL';
  applyForm.startDate = undefined;
  applyForm.endDate = undefined;
  applyForm.reason = '';
  applyOpen.value = true;
}

async function submitApply() {
  await applyFormRef.value?.validate();
  try {
    applySaving.value = true;
    const resp = await applyLeave({
      leaveType: applyForm.leaveType,
      startDate: applyForm.startDate,
      endDate: applyForm.endDate,
      reason: applyForm.reason ?? '',
    });
    message.success($t('page.leaveDemo.applySuccess', { id: resp.instanceId ?? '' }));
    applyOpen.value = false;
    reload();
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error('apply leave failed', error);
    message.error(error?.message || $t('page.leaveDemo.applyFailed'));
  } finally {
    applySaving.value = false;
  }
}

// ---- 行操作 ----
function buildRowActions(row: LeaveRequest): TableAction[] {
  return [
    {
      key: 'withdraw',
      label: $t('page.leaveDemo.withdraw'),
      icon: h(LucideRotateCcw),
      hidden: row.status !== 'PENDING',
      confirm: { title: $t('page.leaveDemo.withdrawConfirmTitle') },
      onClick: () => doWithdraw(row),
    },
    {
      key: 'delete',
      label: $t('page.leaveDemo.delete'),
      icon: h(LucideTrash2),
      danger: true,
      hidden: row.status === 'APPROVED',
      confirm: { title: $t('page.leaveDemo.deleteConfirmTitle') },
      onClick: () => doDelete(row),
    },
  ];
}

async function doWithdraw(row: LeaveRequest) {
  try {
    await withdrawLeave(row.id!);
    message.success($t('page.leaveDemo.withdrawSuccess'));
    reload();
  } catch (error: any) {
    console.error('withdraw leave failed:', error);
    message.error(error?.message || $t('page.leaveDemo.withdrawFailed'));
  }
}

async function doDelete(row: LeaveRequest) {
  try {
    await deleteLeaveRequest(row.id!);
    message.success($t('page.leaveDemo.deleteSuccess'));
    reload();
  } catch (error: any) {
    console.error('delete leave failed:', error);
    message.error(error?.message || $t('page.leaveDemo.deleteFailed'));
  }
}

</script>

<template>
  <Page auto-content-height>
    <!-- 平台全域视图（tid=0）看不到租户数据：给可见解释而不是静默空表 -->
    <a-alert
      v-if="platformScope"
      type="warning"
      :message="$t('page.workflow.platformScopeHint')"
      show-icon
      class="mb-2"
    />
    <Grid :table-title="$t('page.leaveDemo.moduleName')">
      <template #toolbar-tools>
        <a-tooltip :title="platformScope ? $t('page.workflow.platformScopeHint') : ''">
          <TableAddButton :disabled="platformScope" @click="openApply" />
        </a-tooltip>
      </template>
      <template #status="{ row }">
        <a-tag v-if="row.status" :color="statusToColor[row.status]">
          {{ $t(`page.leaveDemo.status.${row.status}`) }}
        </a-tag>
        <template v-else>-</template>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions(row)" />
      </template>
    </Grid>

    <!-- 申请抽屉：days 不让用户填——服务端按日历日算，前端只做预估展示 -->
    <a-drawer
      v-model:open="applyOpen"
      :title="$t('page.leaveDemo.applyTitle')"
      destroy-on-close
      :width="480"
    >
      <a-form ref="applyFormRef" :model="applyForm" :rules="applyRules" layout="vertical">
        <a-form-item :label="$t('page.leaveDemo.leaveTypeLabel')" name="leaveType">
          <a-select v-model:value="applyForm.leaveType" :options="leaveTypeOptions" />
        </a-form-item>
        <a-form-item :label="$t('page.leaveDemo.startDate')" name="startDate">
          <a-date-picker
            v-model:value="applyForm.startDate"
            value-format="YYYY-MM-DDT00:00:00Z"
            style="width: 100%"
          />
        </a-form-item>
        <a-form-item :label="$t('page.leaveDemo.endDate')" name="endDate">
          <a-date-picker
            v-model:value="applyForm.endDate"
            value-format="YYYY-MM-DDT00:00:00Z"
            style="width: 100%"
          />
        </a-form-item>
        <a-form-item :label="$t('page.leaveDemo.daysPreview')">
          <span class="field-tip">
            {{ daysPreview === null ? '-' : $t('page.leaveDemo.daysValue', { days: daysPreview }) }}
          </span>
        </a-form-item>
        <a-form-item :label="$t('page.leaveDemo.reason')" name="reason">
          <a-textarea v-model:value="applyForm.reason" :rows="3" :maxlength="512" show-count />
        </a-form-item>
      </a-form>
      <template #footer>
        <a-button @click="applyOpen = false">{{ $t('common.cancel') }}</a-button>
        <a-button type="primary" :loading="applySaving" @click="submitApply">
          {{ $t('page.leaveDemo.submit') }}
        </a-button>
      </template>
    </a-drawer>
  </Page>
</template>

<style lang="scss" scoped>
.field-tip {
  color: hsl(var(--foreground) / 60%);
  font-size: 12px;
}
</style>
