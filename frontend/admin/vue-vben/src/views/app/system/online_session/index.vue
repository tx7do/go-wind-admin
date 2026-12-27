<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, ref } from 'vue';

import { Page, type VbenFormProps } from '@vben/common-ui';
import { LucideCheck, LucideCopy, LucideLogOut } from '@vben/icons';

import { notification, type TagProps } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import TableExportButton from '#/components/TableExportButton.vue';
import {
  fetchListOnlineSessions,
  useForceLogoutSession,
} from '#/api';
import type {
  online_sessionservicev1_OnlineSession as OnlineSession,
} from '#/api/generated/admin/service/v1';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';

const { mutateAsync: forceLogout } = useForceLogoutSession();

const formOptions: VbenFormProps = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'keyword',
      label: $t('page.onlineSession.keyword'),
      componentProps: {
        allowClear: true,
        placeholder: $t('page.onlineSession.keyword'),
      },
    },
  ],
};

const gridOptions: VxeGridProps<OnlineSession> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: {
    isHover: true,
    keyField: 'jti',
  },
  stripe: false,

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const values = (formValues ?? {}) as Record<string, any>;
        return await fetchListOnlineSessions({
          page: page.currentPage,
          pageSize: page.pageSize,
          keyword: values.keyword || undefined,
        });
      },
    },
  },

  columns: [
    {
      title: $t('page.onlineSession.username'),
      field: 'username',
      minWidth: 140,
      slots: { default: 'username' },
    },
    {
      title: $t('page.onlineSession.tenant'),
      field: 'tenantId',
      width: 90,
      slots: { default: 'tenant' },
    },
    {
      title: $t('page.onlineSession.clientType'),
      field: 'clientType',
      width: 100,
      slots: { default: 'clientType' },
    },
    {
      title: $t('page.onlineSession.ipAddress'),
      field: 'ipAddress',
      width: 160,
      slots: { default: 'ipAddress' },
    },
    {
      title: $t('page.onlineSession.userAgent'),
      field: 'userAgent',
      minWidth: 200,
      slots: { default: 'userAgent' },
    },
    {
      title: $t('page.onlineSession.deviceId'),
      field: 'deviceId',
      width: 140,
      slots: { default: 'deviceId' },
    },
    {
      title: $t('page.onlineSession.loginAt'),
      field: 'loginAt',
      formatter: 'formatDateTime',
      width: 160,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 105,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListOnlineSessions({ page, pageSize });

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

function clientTagColor(clientType?: string): TagProps['color'] {
  return clientType === 'app' ? 'purple' : 'blue';
}

/** 轻量解析 User-Agent 为可读摘要（如 Chrome 159 · Windows） */
function parseUserAgent(ua?: string): string {
  if (!ua) return '-';
  let browser = '';
  const edge = ua.match(/Edg\/(\d+)/);
  const chrome = ua.match(/Chrome\/(\d+)/);
  const firefox = ua.match(/Firefox\/(\d+)/);
  const safari = ua.match(/Version\/(\d+).*Safari/);
  if (edge) browser = `Edge ${edge[1]}`;
  else if (chrome) browser = `Chrome ${chrome[1]}`;
  else if (firefox) browser = `Firefox ${firefox[1]}`;
  else if (safari) browser = `Safari ${safari[1]}`;

  let os = '';
  if (/Windows NT/.test(ua)) os = 'Windows';
  else if (/Mac OS X/.test(ua)) os = /iPhone|iPad/.test(ua) ? 'iOS' : 'macOS';
  else if (/Android/.test(ua)) os = 'Android';
  else if (/Linux/.test(ua)) os = 'Linux';

  if (browser && os) return `${browser} · ${os}`;
  return browser || os || ua;
}

const copiedKey = ref<string | null>(null);

async function handleCopy(key: string, text: string) {
  try {
    await navigator.clipboard.writeText(text);
    copiedKey.value = key;
    window.setTimeout(() => {
      if (copiedKey.value === key) {
        copiedKey.value = null;
      }
    }, 1500);
  } catch (error) {
    console.error('复制失败', error);
  }
}

/* 强制下线：确认后吊销该会话的访问/刷新令牌 */
async function handleForceLogout(row: OnlineSession) {
  if (!row.jti || row.userId === undefined) return;

  try {
    await forceLogout({
      clientType: row.clientType,
      userId: row.userId,
      jti: row.jti,
    });
    notification.success({
      message: $t('page.onlineSession.forceLogoutSuccess'),
    });
    await gridApi.reload();
  } catch (error: any) {
    console.error('强制下线失败', error);
    notification.error({
      message: error?.message || $t('page.onlineSession.forceLogoutFailed'),
    });
  }
}
/* 操作列描述符：单钮强制下线（danger），Popconfirm 确认（确认文案带用户标识） */
function buildRowActions(row: OnlineSession): TableAction[] {
  return [
    {
      key: 'force-logout',
      label: $t('page.onlineSession.forceLogout'),
      icon: h(LucideLogOut),
      danger: true,
      confirm: {
        title: $t('page.onlineSession.forceLogoutConfirmDesc', {
          user: row.username || String(row.userId),
        }),
      },
      onClick: handleForceLogout,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('page.onlineSession.moduleName')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="export" />
      </template>

      <template #username="{ row }">
        <span class="inline-flex items-center gap-2 font-medium">
          <span class="inline-block size-2 shrink-0 rounded-full bg-emerald-500" />
          <span class="truncate">{{ row.username || row.userId || '-' }}</span>
        </span>
      </template>

      <template #tenant="{ row }">
        <!-- tenantId 已是字符串（uint64 → proto3 JSON）：空/'0' 即平台侧 -->
        <a-tag v-if="Number(row.tenantId ?? 0) === 0">
          {{ $t('page.onlineSession.platform') }}
        </a-tag>
        <span v-else class="font-mono text-xs tabular-nums">#{{ row.tenantId }}</span>
      </template>
      <template #clientType="{ row }">
        <a-tag :color="clientTagColor(row.clientType)">
          {{
            row.clientType === 'app'
              ? $t('page.onlineSession.clientApp')
              : $t('page.onlineSession.clientAdmin')
          }}
        </a-tag>
      </template>
      <template #ipAddress="{ row }">
        <div v-if="row.ipAddress" class="inline-flex items-center gap-1.5">
          <span class="font-mono text-xs">{{ row.ipAddress }}</span>
          <button
            type="button"
            class="text-primary inline-flex shrink-0 cursor-pointer items-center border-0 bg-transparent p-0 opacity-75 hover:opacity-100"
            @click.stop="handleCopy(String(row.jti ?? row.ipAddress), row.ipAddress)"
          >
            <LucideCheck
              v-if="copiedKey === String(row.jti ?? row.ipAddress)"
              class="size-3.5 text-green-500"
            />
            <LucideCopy v-else class="size-3.5" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #userAgent="{ row }">
        <span class="truncate text-xs" :title="row.userAgent || '-'">
          {{ parseUserAgent(row.userAgent) }}
        </span>
      </template>
      <template #deviceId="{ row }">
        <span v-if="row.deviceId" class="font-mono text-xs">{{ row.deviceId }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions(row)" />
      </template>
    </Grid>
  </Page>
</template>
