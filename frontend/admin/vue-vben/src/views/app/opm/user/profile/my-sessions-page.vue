<script lang="ts" setup>
import type { TableColumnsType } from 'ant-design-vue';

import type { online_sessionservicev1_OnlineSession as OnlineSession } from '#/api/generated/admin/service/v1';

import { computed, ref } from 'vue';

import { $t } from '@vben/locales';
import { formatDateTime } from '@vben/utils';

import { Button, message, Popconfirm, Table, Tag, Tooltip } from 'ant-design-vue';
import { LogOut, Monitor } from 'lucide-vue-next';

import { useListMyOnlineSessions, useRevokeMyOnlineSession } from '#/api';

/** 将冗长的 User-Agent 解析为简洁的「浏览器 · 操作系统」展示 */
function formatUserAgent(ua?: string): string {
  if (!ua) return '-';
  if (ua.startsWith('curl/')) return ua;
  let browser = '';
  const edge = ua.match(/Edg\/([\d.]+)/);
  const chrome = ua.match(/Chrome\/([\d.]+)/);
  const firefox = ua.match(/Firefox\/([\d.]+)/);
  const safari = ua.match(/Version\/([\d.]+).*Safari/);
  if (edge) browser = `Edge ${edge[1]!.split('.')[0]}`;
  else if (chrome) browser = `Chrome ${chrome[1]!.split('.')[0]}`;
  else if (firefox) browser = `Firefox ${firefox[1]!.split('.')[0]}`;
  else if (safari) browser = `Safari ${safari[1]!.split('.')[0]}`;

  let os = '';
  if (/Windows NT 10/.test(ua)) os = 'Windows';
  else if (/Mac OS X/.test(ua)) os = 'macOS';
  else if (/Linux/.test(ua)) os = 'Linux';
  else if (/Android/.test(ua)) os = 'Android';
  else if (/iPhone|iPad/.test(ua)) os = 'iOS';

  if (browser && os) return `${browser} · ${os}`;
  return browser || os || ua;
}

const { data, isLoading } = useListMyOnlineSessions();
const { mutateAsync: revoke, isPending: isRevoking } = useRevokeMyOnlineSession();

const revokingAll = ref(false);

const items = computed(() => (data.value?.items ?? []) as OnlineSession[]);
const otherSessions = computed(() => items.value.filter((s) => !s.current && s.jti));

const columns = computed<TableColumnsType>(() => [
  {
    title: $t('page.onlineSession.clientType'),
    dataIndex: 'clientType',
    width: 110,
  },
  {
    title: $t('page.onlineSession.ipAddress'),
    dataIndex: 'ipAddress',
    width: 140,
  },
  {
    title: $t('page.onlineSession.userAgent'),
    dataIndex: 'userAgent',
    ellipsis: true,
  },
  {
    title: $t('page.onlineSession.loginAt'),
    dataIndex: 'loginAt',
    width: 168,
  },
  {
    title: $t('page.onlineSession.status'),
    key: 'status',
    width: 120,
    fixed: 'right',
  },
]);

async function handleRevoke(row: OnlineSession) {
  if (!row.jti) return;
  try {
    await revoke({ clientType: row.clientType, jti: row.jti });
    message.success($t('page.onlineSession.revokeSuccess'));
  } catch (error: any) {
    console.error('Failed to revoke session:', error);
    message.error(error?.message || $t('page.onlineSession.revokeFailed'));
  }
}

async function handleRevokeAllOthers() {
  if (otherSessions.value.length === 0) return;
  revokingAll.value = true;
  try {
    await Promise.all(
      otherSessions.value.map((s) => revoke({ clientType: s.clientType, jti: s.jti! })),
    );
    message.success('已下线其他全部会话');
  } catch (error: any) {
    console.error('Failed to revoke other sessions:', error);
    message.error(error?.message || $t('page.onlineSession.revokeFailed'));
  } finally {
    revokingAll.value = false;
  }
}
</script>

<template>
  <div class="space-y-4">
    <div
      class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50/70 px-4 py-3 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div class="flex items-center gap-2.5">
        <Monitor class="h-4 w-4 text-slate-500 dark:text-slate-400" />
        <span class="text-xs text-slate-600 dark:text-slate-300">
          {{ $t('page.onlineSession.mySessionsHint') }}
        </span>
        <Tag color="blue" class="!m-0 !rounded-full font-mono text-[11px]">
          {{ items.length }}
        </Tag>
      </div>

      <Popconfirm
        v-if="otherSessions.length > 0"
        :cancel-text="$t('ui.button.cancel')"
        :ok-text="$t('ui.button.ok')"
        :title="`确定下线其他 ${otherSessions.length} 个会话吗？`"
        @confirm="handleRevokeAllOthers"
      >
        <Button danger size="small" :loading="revokingAll">
          <template #icon>
            <LogOut class="inline-block h-3.5 w-3.5 align-[-2px]" />
          </template>
          下线其他全部
        </Button>
      </Popconfirm>
    </div>

    <Table
      :columns="columns"
      :data-source="items"
      :loading="isLoading"
      :pagination="false"
      :row-key="(record: OnlineSession) => `${record.clientType}-${record.jti}`"
      size="middle"
      bordered
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'clientType'">
          <Tag :color="record.clientType === 'app' ? 'purple' : 'blue'" class="!m-0">
            {{
              record.clientType === 'app'
                ? $t('page.onlineSession.clientApp')
                : $t('page.onlineSession.clientAdmin')
            }}
          </Tag>
        </template>
        <template v-else-if="column.dataIndex === 'ipAddress'">
          <span v-if="record.ipAddress" class="font-mono text-xs tabular-nums">
            {{ record.ipAddress }}
          </span>
          <span v-else class="text-slate-400">-</span>
        </template>
        <template v-else-if="column.dataIndex === 'userAgent'">
          <Tooltip v-if="record.userAgent" :title="record.userAgent">
            <span class="cursor-help font-mono text-xs text-slate-700 dark:text-slate-300">
              {{ formatUserAgent(record.userAgent) }}
            </span>
          </Tooltip>
          <span v-else class="text-slate-400">-</span>
        </template>
        <template v-else-if="column.dataIndex === 'loginAt'">
          <span class="font-mono text-xs tabular-nums">
            {{ formatDateTime(record.loginAt ?? '') || '-' }}
          </span>
        </template>
        <template v-else-if="column.key === 'status'">
          <Tag v-if="record.current" color="success" class="!m-0">
            {{ $t('page.onlineSession.currentSession') }}
          </Tag>
          <Popconfirm
            v-else
            :cancel-text="$t('ui.button.cancel')"
            :ok-text="$t('ui.button.ok')"
            :ok-button-props="{ loading: isRevoking }"
            :title="$t('page.onlineSession.revokeConfirm')"
            @confirm="handleRevoke(record)"
          >
            <Button danger size="small">
              <template #icon>
                <LogOut class="inline-block h-3.5 w-3.5 align-[-2px]" />
              </template>
              {{ $t('page.onlineSession.revoke') }}
            </Button>
          </Popconfirm>
        </template>
      </template>
      <template #emptyText>
        {{ $t('page.onlineSession.noSessions') }}
      </template>
    </Table>
  </div>
</template>
