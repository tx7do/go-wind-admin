<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { ref } from 'vue';

import { Page, type VbenFormProps } from '@vben/common-ui';
import { LucideCheck, LucideCopy, LucideEye } from '@vben/icons';

import {
  Button,
  Drawer,
  Dropdown,
  Menu,
  MenuDivider,
  MenuItem,
  message,
  Tag,
  Tooltip,
} from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import type {
  notificationservicev1_NotificationDelivery as NotificationDelivery,
} from '#/api';
import {
  fetchListNotificationDeliveries,
  notificationDeliveryChannelFilterList,
  notificationDeliveryChannelToColor,
  notificationDeliveryChannelToName,
  notificationDeliveryEventTypeList,
  notificationDeliveryEventTypeToName,
  notificationDeliveryStatusList,
  notificationDeliveryStatusToColor,
  notificationDeliveryStatusToName,
  PaginationQuery,
  serverExportFile,
} from '#/api';
import { $t } from '#/locales';
import { downloadTableFile } from '#/utils/csv';

/**
 * 通知投递台账（只读）
 *
 * 一行 = 一次投递事实，写侧在 NotificationService.SendDirect（找回密码验证码、联系人绑定码、
 * 渠道测试邮件、站内信定向投递），本域没有增删改路由，所以页面只有查询与排序。
 * status 的语义差别值得看清：SKIPPED 是"压根没发出去过"（渠道没配/没启用），
 * FAILED 才是"发了但被退回"。找回密码/换绑验证码是异步派发（asynq 任务），
 * 所以「发送中」是正常中间态——分辨它靠 attempts，见该列注释。
 */

// vxe 列名 → 后端 orderBy 的蛇形字段（只有时间列参与排序）
const SORT_FIELD_MAP: Record<string, string> = {
  createdAt: 'created_at',
};

const detailRecord = ref<NotificationDelivery | null>(null);
const drawerOpen = ref(false);
const copiedKey = ref<string | null>(null);
let copiedTimer: ReturnType<typeof setTimeout> | null = null;

function openDetail(record: NotificationDelivery) {
  detailRecord.value = record;
  drawerOpen.value = true;
}

function handleDrawerClose() {
  drawerOpen.value = false;
  detailRecord.value = null;
}

function formatEventType(eventType?: string) {
  if (!eventType) return '-';
  return notificationDeliveryEventTypeToName(eventType as any) || eventType;
}

async function handleCopyRequestId(value: string, key: string) {
  try {
    await navigator.clipboard.writeText(value);
    copiedKey.value = key;
    if (copiedTimer) clearTimeout(copiedTimer);
    copiedTimer = setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = null;
    }, 1500);
  } catch (error) {
    console.error('[notification-delivery] copy requestId failed', error);
  }
}

const formOptions: VbenFormProps = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Select',
      fieldName: 'eventType',
      label: $t('page.notificationDelivery.eventType'),
      componentProps: {
        options: notificationDeliveryEventTypeList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'channel',
      label: $t('page.notificationDelivery.channel'),
      componentProps: {
        options: notificationDeliveryChannelFilterList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          String(option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'target',
      label: $t('page.notificationDelivery.target'),
      // 台账存的就是脱敏串：搜索框输入完整地址同样只会命中这一形态
      help: $t('page.notificationDelivery.targetMaskedHint'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.notificationDelivery.status'),
      componentProps: {
        options: notificationDeliveryStatusList,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'requestId',
      label: $t('page.notificationDelivery.requestId'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<NotificationDelivery> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: {
    isHover: true,
    keyField: 'id',
  },
  stripe: true,
  // 服务端排序：点表头即重查，默认按投递时间倒序（与 react 端 -created_at 一致）
  sortConfig: {
    defaultSort: { field: 'createdAt', order: 'desc' },
    remote: true,
  },

  proxyConfig: {
    ajax: {
      query: async ({ page, sorts }, formValues) => {
        const values = (formValues ?? {}) as Record<string, any>;
        const queryValues = {
          channel: values.channel,
          eventType: values.eventType,
          requestId: values.requestId,
          status: values.status,
          target: values.target,
        };
        latestFormValuesRef.value = queryValues;
        // 排序：只传裸字段名给后端，前缀 '-' 表示倒序
        const sort = sorts?.[0];
        const sortField = sort?.field
          ? (SORT_FIELD_MAP[sort.field] ?? sort.field)
          : undefined;
        let orderBy = ['-created_at'];
        if (sortField && (sort?.order === 'asc' || sort?.order === 'desc')) {
          orderBy = [sort.order === 'asc' ? sortField : `-${sortField}`];
        }

        // 失败不在此捕获：抛出后由 use-vxe-grid 记日志并在页面上显示原因与重试入口，
        // 自己 catch 会把原因吞成「暂无数据」，还会跟内联错误态重复提示
        return fetchListNotificationDeliveries(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            // 一律传裸字段名，模糊算子由 PaginationQuery 统一追加；
            // ID 列（recipientUserId / channelId）不进搜索表单
            formValues: queryValues,
            orderBy,
          }),
        );
      },
    },
  },

  columns: [
    {
      title: $t('page.notificationDelivery.createdAt'),
      field: 'createdAt',
      slots: { default: 'createdAt' },
      sortable: true,
      width: 168,
    },
    {
      title: $t('page.notificationDelivery.eventType'),
      field: 'eventType',
      slots: { default: 'eventType' },
      width: 132,
    },
    {
      title: $t('page.notificationDelivery.channel'),
      field: 'channel',
      slots: { default: 'channel' },
      width: 96,
    },
    {
      title: $t('page.notificationDelivery.target'),
      field: 'target',
      slots: { default: 'target' },
      minWidth: 190,
      showOverflow: 'tooltip',
    },
    {
      title: $t('page.notificationDelivery.status'),
      field: 'status',
      slots: { default: 'status' },
      width: 108,
    },
    {
      // 含首次。同步投递恒为 1；异步投递每次尝试先加再一次拨号，
      // 所以「发送中 + 0」是还在队列里等，「发送中 + ≥1」是拨过号还没定案。
      title: $t('page.notificationDelivery.attempts'),
      field: 'attempts',
      align: 'right',
      slots: { default: 'attempts' },
      width: 96,
    },
    {
      // 同一次业务调用产生的多条投递共享此 ID（调用方不传时服务端生成），排障时按它把一行行投递串起来
      title: $t('page.notificationDelivery.requestId'),
      field: 'requestId',
      slots: { default: 'requestId' },
      width: 185,
    },
    {
      title: $t('page.notificationDelivery.lastError'),
      field: 'lastError',
      slots: { default: 'lastError' },
      minWidth: 200,
    },
    // 以下次要字段移入详情抽屉，保留 visible: false 以便导出/列设置按需勾选
    {
      title: $t('page.notificationDelivery.recipientUserId'),
      field: 'recipientUserId',
      width: 110,
      visible: false,
      formatter: ({ cellValue }) => cellValue ?? '-',
    },
    {
      title: $t('page.notificationDelivery.channelId'),
      field: 'channelId',
      width: 100,
      visible: false,
      formatter: ({ cellValue }) => cellValue ?? '-',
    },
    {
      title: $t('page.notificationDelivery.relatedId'),
      field: 'relatedId',
      width: 100,
      visible: false,
      formatter: ({ cellValue }) => cellValue ?? '-',
    },
    {
      title: $t('page.notificationDelivery.sentAt'),
      field: 'sentAt',
      formatter: 'formatDateTime',
      width: 168,
      visible: false,
    },
    {
      title: $t('page.notificationDelivery.actions'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 88,
    },
  ],
};

// 当前搜索条件（服务端导出透传用，与 Grid proxy 查询同源——"导出的就是当前搜索看到的"）
const latestFormValuesRef = ref<Record<string, unknown>>({});

// 服务端全量导出（平台管理员专属闸在后端；本页与台账读接口同权限语义）。
async function handleServerExport() {
  try {
    await serverExportFile(
      'admin/v1/notification-deliveries:export',
      new PaginationQuery({ formValues: latestFormValuesRef.value }),
    );
    message.success($t('page.auditExport.serverSuccess'));
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error('[export] server-side export failed', error);
    message.error(error?.message || $t('page.auditExport.serverFailed'));
  }
}

const exporting = ref(false);

// 导出全部（CSV/Excel 客户端聚合，上限 1 万行）：与服务端导出同口径透传当前搜索条件
async function handleExportAll(info: { key: string | number }) {
  const format = String(info.key);
  if (format === 'server-xlsx') {
    await handleServerExport();
    return;
  }
  if (format !== 'csv' && format !== 'xlsx') return;
  exporting.value = true;
  try {
    const pageSize = 1000;
    const maxRows = 10000;
    const rows: any[] = [];
    for (let p = 1; rows.length < maxRows; p++) {
      const resp = await fetchListNotificationDeliveries(
        new PaginationQuery({
          paging: { page: p, pageSize },
          formValues:
            latestFormValuesRef.value &&
            Object.keys(latestFormValuesRef.value).length > 0
              ? { ...latestFormValuesRef.value }
              : undefined,
          orderBy: ['-created_at'],
        }),
      );
      const items = (resp.items ?? []) as any[];
      rows.push(...items);
      if (items.length < pageSize) break;
    }
    const gridColumns = (gridOptions.columns ?? []) as any[];
    const cols = gridColumns
      .filter((c) => c.field && c.field !== 'action')
      .map((c) => ({ title: c.title as string, key: c.field as string }));
    const sliced = rows.slice(0, maxRows);
    await downloadTableFile(
      format,
      `notification-deliveries-${Date.now()}`,
      cols,
      sliced,
    );
    message.success($t('ui.export.success', { count: sliced.length }));
  } catch (error: any) {
    // 原始错误必须留在控制台：翻译文案不含原因
    console.error('[export] client-side export failed', error);
    message.error(error?.message || $t('ui.export.failed'));
  } finally {
    exporting.value = false;
  }
}

const [Grid] = useVbenVxeGrid({ gridOptions, formOptions });
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('page.notificationDelivery.moduleName')">
      <template #toolbar-tools>
        <Dropdown class="mr-2">
          <Button :loading="exporting">{{ $t('ui.button.exportAll') }}</Button>
          <template #overlay>
            <Menu @click="handleExportAll">
              <MenuItem key="csv">{{ $t('ui.button.exportFormatCsv') }}</MenuItem>
              <MenuItem key="xlsx">{{ $t('ui.button.exportFormatXlsx') }}</MenuItem>
              <MenuDivider />
              <MenuItem key="server-xlsx">{{
                $t('page.auditExport.serverFull')
              }}</MenuItem>
            </Menu>
          </template>
        </Dropdown>
      </template>

      <template #createdAt="{ row }">
        <span v-if="row.createdAt" class="font-mono text-xs tabular-nums">
          {{ row.createdAt }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <template #eventType="{ row }">
        {{ formatEventType(row.eventType) }}
      </template>

      <template #channel="{ row }">
        <Tag
          v-if="row.channel"
          :color="notificationDeliveryChannelToColor(row.channel)"
          class="m-0"
        >
          {{ notificationDeliveryChannelToName(row.channel) }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <template #target="{ row }">
        <span v-if="row.target" class="font-mono text-xs">
          {{ row.target }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <template #status="{ row }">
        <Tag
          v-if="row.status"
          :color="notificationDeliveryStatusToColor(row.status)"
          class="m-0"
        >
          {{ notificationDeliveryStatusToName(row.status) }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <template #attempts="{ row }">
        <span class="font-mono text-xs tabular-nums">{{ row.attempts ?? 0 }}</span>
      </template>

      <template #requestId="{ row }">
        <div
          v-if="row.requestId"
          class="flex items-center gap-1.5"
        >
          <Tooltip :title="row.requestId" placement="topLeft">
            <span class="max-w-[132px] truncate font-mono text-xs">
              {{ row.requestId }}
            </span>
          </Tooltip>
          <button
            type="button"
            class="inline-flex shrink-0 cursor-pointer items-center border-0 bg-transparent p-0 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
            @click="handleCopyRequestId(row.requestId, `row-${row.id}`)"
          >
            <LucideCheck
              v-if="copiedKey === `row-${row.id}`"
              class="h-3.5 w-3.5 text-emerald-500"
            />
            <LucideCopy v-else class="h-3.5 w-3.5" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>

      <template #lastError="{ row }">
        <Tooltip
          v-if="row.lastError"
          :title="row.lastError"
          placement="topLeft"
        >
          <span
            class="block truncate font-mono text-xs text-rose-500 dark:text-rose-400"
          >
            {{ row.lastError }}
          </span>
        </Tooltip>
        <span v-else class="text-slate-400">-</span>
      </template>

      <template #action="{ row }">
        <Button
          type="link"
          size="small"
          class="inline-flex items-center gap-1 px-1"
          @click="openDetail(row)"
        >
          <template #icon>
            <LucideEye class="h-3.5 w-3.5" />
          </template>
          {{ $t('page.notificationDelivery.detail') }}
        </Button>
      </template>
    </Grid>

    <Drawer
      :open="drawerOpen"
      :title="$t('page.notificationDelivery.detailTitle')"
      :width="560"
      destroy-on-close
      @close="handleDrawerClose"
    >
      <div v-if="detailRecord" class="flex flex-col gap-4">
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            {{ $t('page.notificationDelivery.sectionSummary') }}
          </div>
          <div class="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
            <div>
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.eventType') }}
              </div>
              <div class="font-medium">
                {{ formatEventType(detailRecord.eventType) }}
              </div>
            </div>
            <div>
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.status') }}
              </div>
              <div>
                <Tag
                  v-if="detailRecord.status"
                  :color="notificationDeliveryStatusToColor(detailRecord.status)"
                  class="m-0"
                >
                  {{ notificationDeliveryStatusToName(detailRecord.status) }}
                </Tag>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
            <div>
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.channel') }}
              </div>
              <div>
                <Tag
                  v-if="detailRecord.channel"
                  :color="notificationDeliveryChannelToColor(detailRecord.channel)"
                  class="m-0"
                >
                  {{ notificationDeliveryChannelToName(detailRecord.channel) }}
                </Tag>
                <span v-else class="text-slate-400">-</span>
              </div>
            </div>
            <div>
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.attempts') }}
              </div>
              <div class="font-mono tabular-nums">
                {{ detailRecord.attempts ?? 0 }}
              </div>
            </div>
            <div class="col-span-2">
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.target') }}
              </div>
              <div class="break-all font-mono text-xs">
                {{ detailRecord.target || '-' }}
              </div>
            </div>
          </div>
        </div>

        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            {{ $t('page.notificationDelivery.sectionMeta') }}
          </div>
          <div class="grid grid-cols-2 gap-x-4 gap-y-3 text-xs">
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.createdAt') }}
              </div>
              <div class="font-mono tabular-nums">
                {{ detailRecord.createdAt || '-' }}
              </div>
            </div>
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.sentAt') }}
              </div>
              <div class="font-mono tabular-nums">
                {{ detailRecord.sentAt || '-' }}
              </div>
            </div>
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.recipientUserId') }}
              </div>
              <div class="font-mono">
                {{ detailRecord.recipientUserId ?? '-' }}
              </div>
            </div>
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.channelId') }}
              </div>
              <div class="font-mono">
                {{ detailRecord.channelId ?? '-' }}
              </div>
            </div>
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.relatedId') }}
              </div>
              <div class="font-mono">
                {{ detailRecord.relatedId ?? '-' }}
              </div>
            </div>
            <div class="col-span-2">
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t('page.notificationDelivery.requestId') }}
              </div>
              <div
                v-if="detailRecord.requestId"
                class="flex items-start gap-2"
              >
                <span class="break-all font-mono text-xs">
                  {{ detailRecord.requestId }}
                </span>
                <button
                  type="button"
                  class="mt-0.5 inline-flex shrink-0 cursor-pointer items-center border-0 bg-transparent p-0 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200"
                  @click="handleCopyRequestId(detailRecord.requestId, 'drawer')"
                >
                  <LucideCheck
                    v-if="copiedKey === 'drawer'"
                    class="h-3.5 w-3.5 text-emerald-500"
                  />
                  <LucideCopy v-else class="h-3.5 w-3.5" />
                </button>
              </div>
              <span v-else class="text-slate-400">-</span>
            </div>
          </div>
        </div>

        <div
          v-if="detailRecord.lastError"
          class="rounded-lg border border-rose-500/30 bg-rose-500/10 p-4"
        >
          <div
            class="mb-2 text-xs font-medium uppercase tracking-wider text-rose-500 dark:text-rose-400"
          >
            {{ $t('page.notificationDelivery.sectionError') }}
          </div>
          <pre
            class="m-0 whitespace-pre-wrap break-all font-mono text-xs text-rose-600 dark:text-rose-300"
          >{{ detailRecord.lastError }}</pre>
        </div>
      </div>
    </Drawer>
  </Page>
</template>
