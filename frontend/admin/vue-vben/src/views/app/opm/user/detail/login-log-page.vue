<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { Page, type VbenFormProps } from '@vben/common-ui';
import { formatDateTime } from '@vben/utils';

import dayjs from 'dayjs';

import { Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  type auditservicev1_LoginAuditLog as LoginAuditLog,
  fetchListLoginAuditLogs,
  getLoginAuditLogActionTypeColor,
  getLoginAuditLogRiskLevelColor,
  getLoginAuditLogStatusColor,
  loginAuditLogActionTypeList,
  loginAuditLogActionTypeToName,
  loginAuditLogRiskLevelToName,
  loginAuditLogStatusList,
  loginAuditLogStatusToName,
  PaginationQuery,
} from '#/api';
import { $t } from '#/locales';

const props = defineProps({
  userId: { type: String, default: undefined },
});

const formOptions: VbenFormProps = {
  collapsed: true,
  showCollapseButton: true,
  submitOnEnter: true,
  schema: [
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.loginAuditLog.status'),
      componentProps: {
        options: loginAuditLogStatusList,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        showSearch: true,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
      },
    },
    {
      component: 'Select',
      fieldName: 'actionType',
      label: $t('page.loginAuditLog.actionType'),
      componentProps: {
        options: loginAuditLogActionTypeList,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        showSearch: true,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
      },
    },
    {
      component: 'Input',
      fieldName: 'ipAddress',
      label: $t('page.loginAuditLog.ipAddress'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'RangePicker',
      fieldName: 'createdAt',
      label: $t('page.loginAuditLog.createdAt'),
      componentProps: {
        showTime: true,
        allowClear: true,
        presets: [
          {
            label: $t('ui.dateRange.today'),
            value: [dayjs().startOf('day'), dayjs().endOf('day')],
          },
          {
            label: $t('ui.dateRange.yesterday'),
            value: [
              dayjs().subtract(1, 'day').startOf('day'),
              dayjs().subtract(1, 'day').endOf('day'),
            ],
          },
          {
            label: $t('ui.dateRange.thisWeek'),
            value: [dayjs().startOf('week'), dayjs().endOf('week')],
          },
          {
            label: $t('ui.dateRange.lastWeek'),
            value: [
              dayjs().subtract(1, 'week').startOf('week'),
              dayjs().subtract(1, 'week').endOf('week'),
            ],
          },
          {
            label: $t('ui.dateRange.thisMonth'),
            value: [dayjs().startOf('month'), dayjs().endOf('month')],
          },
          {
            label: $t('ui.dateRange.lastMonth'),
            value: [
              dayjs().subtract(1, 'month').startOf('month'),
              dayjs().subtract(1, 'month').endOf('month'),
            ],
          },
        ],
      },
    },
  ],
};

const gridOptions: VxeGridProps<LoginAuditLog> = {
  stripe: true,
  height: 'auto',
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        let startTime: string | undefined;
        let endTime: string | undefined;
        if (
          formValues.createdAt !== undefined &&
          formValues.createdAt.length === 2
        ) {
          startTime = dayjs(formValues.createdAt[0]).format(
            'YYYY-MM-DD HH:mm:ss',
          );
          endTime = dayjs(formValues.createdAt[1]).format(
            'YYYY-MM-DD HH:mm:ss',
          );
        }

        return await fetchListLoginAuditLogs(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues: {
              user_id: props.userId?.toString(),
              status: formValues.status,
              actionType: formValues.actionType,
              ipAddress: formValues.ipAddress,
              created_at__gte: startTime,
              created_at__lte: endTime,
            },
            orderBy: ['-created_at'],
          }),
        );
      },
    },
  },
  columns: [
    {
      title: $t('page.loginAuditLog.createdAt'),
      field: 'createdAt',
      width: 168,
      slots: { default: 'createdAt' },
    },
    {
      title: $t('page.loginAuditLog.status'),
      field: 'status',
      width: 100,
      slots: { default: 'status' },
    },
    {
      title: $t('page.loginAuditLog.actionType'),
      field: 'actionType',
      width: 110,
      slots: { default: 'actionType' },
    },
    {
      title: $t('page.loginAuditLog.riskLevel'),
      field: 'riskLevel',
      width: 95,
      slots: { default: 'riskLevel' },
    },
    {
      title: $t('page.loginAuditLog.ipAddress'),
      field: 'ipAddress',
      width: 140,
      slots: { default: 'ipAddress' },
    },
    {
      title: $t('page.loginAuditLog.geoLocation'),
      field: 'geoLocation',
      width: 150,
      slots: { default: 'geoLocation' },
    },
    {
      title: $t('page.loginAuditLog.platform'),
      field: 'deviceInfo',
      width: 180,
      slots: { default: 'platform' },
    },
  ],
};

const [Grid] = useVbenVxeGrid({ gridOptions, formOptions });

function formatGeoLocation(geo: any): string {
  return geo ? `${geo.province || ''} ${geo.city || ''}`.trim() : '';
}

function formatDeviceInfo(info: any): string {
  return info ? `${info.osName || ''} ${info.browserName || ''}`.trim() : '';
}
</script>

<template>
  <Page auto-content-height>
    <Grid>
      <template #createdAt="{ row }">
        <span v-if="row.createdAt" class="font-mono text-xs tabular-nums">
          {{ formatDateTime(row.createdAt) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #status="{ row }">
        <Tag
          v-if="row.status && loginAuditLogStatusToName(row.status)"
          :color="getLoginAuditLogStatusColor(row.status)"
        >
          {{ loginAuditLogStatusToName(row.status) }}
        </Tag>
        <span v-else-if="row.status">{{ row.status }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #actionType="{ row }">
        <Tag
          v-if="row.actionType && loginAuditLogActionTypeToName(row.actionType)"
          :color="getLoginAuditLogActionTypeColor(row.actionType)"
        >
          {{ loginAuditLogActionTypeToName(row.actionType) }}
        </Tag>
        <span v-else-if="row.actionType">{{ row.actionType }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #riskLevel="{ row }">
        <Tag
          v-if="row.riskLevel && loginAuditLogRiskLevelToName(row.riskLevel)"
          :color="getLoginAuditLogRiskLevelColor(row.riskLevel)"
        >
          {{ loginAuditLogRiskLevelToName(row.riskLevel) }}
        </Tag>
        <span v-else-if="row.riskLevel">{{ row.riskLevel }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #ipAddress="{ row }">
        <span v-if="row.ipAddress" class="font-mono text-xs tabular-nums">
          {{ row.ipAddress }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #geoLocation="{ row }">
        <span v-if="formatGeoLocation(row.geoLocation)">
          {{ formatGeoLocation(row.geoLocation) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #platform="{ row }">
        <span v-if="formatDeviceInfo(row.deviceInfo)">
          {{ formatDeviceInfo(row.deviceInfo) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
    </Grid>
  </Page>
</template>
