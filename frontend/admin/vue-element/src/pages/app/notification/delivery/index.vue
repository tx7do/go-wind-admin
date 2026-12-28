<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig">
      <!-- 投递时间：等宽 tabular-nums -->
      <template #createdAt="scope: any">
        <span v-if="scope.row.createdAt" class="font-mono text-xs tabular-nums">
          {{ formatDateTime(scope.row.createdAt) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 渠道 -->
      <template #channel="scope: any">
        <ElTag
          v-if="scope.row.channel"
          size="small"
          round
          :type="notificationDeliveryChannelToType(scope.row.channel)"
        >
          {{ notificationDeliveryChannelToName(scope.row.channel) || scope.row.channel }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 投递目标 -->
      <template #target="scope: any">
        <span v-if="scope.row.target" class="font-mono text-xs">
          {{ scope.row.target }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 投递结果 -->
      <template #status="scope: any">
        <ElTag
          v-if="scope.row.status"
          size="small"
          round
          :type="notificationDeliveryStatusToType(scope.row.status)"
        >
          {{ notificationDeliveryStatusToName(scope.row.status) || scope.row.status }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 尝试次数 -->
      <template #attempts="scope: any">
        <span class="font-mono text-xs tabular-nums">{{ scope.row.attempts ?? 0 }}</span>
      </template>

      <!-- 派发请求 ID：截断 + Tooltip + 复制按钮 -->
      <template #requestId="scope: any">
        <div v-if="scope.row.requestId" class="flex items-center gap-1 min-w-0">
          <ElTooltip :content="scope.row.requestId" placement="top">
            <span class="truncate font-mono text-xs">{{ scope.row.requestId }}</span>
          </ElTooltip>
          <ElButton
            link
            type="primary"
            size="small"
            class="shrink-0"
            :icon="CopyDocument"
            @click.stop="copyText(scope.row.requestId)"
          />
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 失败原因：红字等宽截断 + Tooltip -->
      <template #lastError="scope: any">
        <ElTooltip v-if="scope.row.lastError" :content="scope.row.lastError" placement="top-start">
          <span class="block truncate font-mono text-xs text-rose-500 dark:text-rose-400">
            {{ scope.row.lastError }}
          </span>
        </ElTooltip>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 操作列 -->
      <template #action="scope: any">
        <ElButton
          link
          type="primary"
          size="small"
          :icon="View"
          @click="openDetail(scope.row)"
        >
          {{ $t("pages.notification_delivery.detail") }}
        </ElButton>
      </template>
    </ProPage>

    <!-- 投递记录详情抽屉 -->
    <ElDrawer
      v-model="detailVisible"
      :title="$t('pages.notification_delivery.detailTitle')"
      size="560px"
      append-to-body
      destroy-on-close
      @closed="detailRecord = undefined"
    >
      <div v-if="detailRecord" class="flex flex-col gap-4">
        <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {{ $t("pages.notification_delivery.sectionSummary") }}
          </div>
          <div class="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
            <div>
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.eventType") }}
              </div>
              <div class="font-medium">{{ formatEventType(detailRecord.eventType) }}</div>
            </div>
            <div>
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.status") }}
              </div>
              <div>
                <ElTag
                  v-if="detailRecord.status"
                  size="small"
                  round
                  :type="notificationDeliveryStatusToType(detailRecord.status)"
                >
                  {{ notificationDeliveryStatusToName(detailRecord.status) || detailRecord.status }}
                </ElTag>
                <span v-else>-</span>
              </div>
            </div>
            <div>
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.channel") }}
              </div>
              <div>
                <ElTag
                  v-if="detailRecord.channel"
                  size="small"
                  round
                  :type="notificationDeliveryChannelToType(detailRecord.channel)"
                >
                  {{ notificationDeliveryChannelToName(detailRecord.channel) || detailRecord.channel }}
                </ElTag>
                <span v-else>-</span>
              </div>
            </div>
            <div>
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.attempts") }}
              </div>
              <div class="font-mono tabular-nums">{{ detailRecord.attempts ?? 0 }}</div>
            </div>
            <div class="col-span-2">
              <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.target") }}
              </div>
              <div class="break-all font-mono text-xs">{{ detailRecord.target || "-" }}</div>
            </div>
          </div>
        </div>

        <div class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {{ $t("pages.notification_delivery.sectionMeta") }}
          </div>
          <div class="grid grid-cols-2 gap-x-4 gap-y-3 text-xs">
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.createdAt") }}
              </div>
              <div class="font-mono tabular-nums">
                {{ detailRecord.createdAt ? formatDateTime(detailRecord.createdAt) : "-" }}
              </div>
            </div>
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.sentAt") }}
              </div>
              <div class="font-mono tabular-nums">
                {{ detailRecord.sentAt ? formatDateTime(detailRecord.sentAt) : "-" }}
              </div>
            </div>
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.recipientUserId") }}
              </div>
              <div class="font-mono">{{ detailRecord.recipientUserId ?? "-" }}</div>
            </div>
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.channelId") }}
              </div>
              <div class="font-mono">{{ detailRecord.channelId ?? "-" }}</div>
            </div>
            <div>
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.relatedId") }}
              </div>
              <div class="font-mono">{{ detailRecord.relatedId ?? "-" }}</div>
            </div>
            <div class="col-span-2">
              <div class="mb-1 text-slate-500 dark:text-slate-400">
                {{ $t("pages.notification_delivery.requestId") }}
              </div>
              <div v-if="detailRecord.requestId" class="flex items-start gap-1.5">
                <span class="break-all font-mono text-xs">{{ detailRecord.requestId }}</span>
                <ElButton
                  link
                  type="primary"
                  size="small"
                  class="shrink-0"
                  :icon="CopyDocument"
                  @click="copyText(detailRecord.requestId)"
                />
              </div>
              <span v-else>-</span>
            </div>
          </div>
        </div>

        <div
          v-if="detailRecord.lastError"
          class="rounded-lg border border-rose-500/30 bg-rose-500/10 p-4"
        >
          <div class="mb-2 text-xs font-medium uppercase tracking-wider text-rose-500 dark:text-rose-400">
            {{ $t("pages.notification_delivery.sectionError") }}
          </div>
          <pre class="m-0 whitespace-pre-wrap break-all font-mono text-xs text-rose-600 dark:text-rose-300">{{ detailRecord.lastError }}</pre>
        </div>
      </div>
    </ElDrawer>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElButton, ElDrawer, ElMessage, ElTag, ElTooltip } from "element-plus";
import { CopyDocument, View } from "@element-plus/icons-vue";
import dayjs from "dayjs";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import type { notificationservicev1_NotificationDelivery as NotificationDelivery } from "@/api/generated/admin/service/v1";
import {
  fetchListNotificationDeliveries,
  notificationDeliveryChannelFilterList,
  notificationDeliveryChannelToName,
  notificationDeliveryChannelToType,
  notificationDeliveryEventTypeList,
  notificationDeliveryEventTypeToName,
  notificationDeliveryStatusList,
  notificationDeliveryStatusToName,
  notificationDeliveryStatusToType,
} from "@/api/composables";
import { serverExportFile } from "@/api/composables/server-export";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

/**
 * 通知投递台账（只读）
 *
 * 一行 = 一次投递事实。status 的语义差别值得看清：
 * SKIPPED 是"压根没发出去过"（渠道没配/没启用），FAILED 才是"发了但被退回"。
 * SENDING 有两种读法，靠 attempts 分辨：0 = 已入队还没开拨；>0 = 拨过号但还没定案。
 */
const pageRef = ref();
const detailVisible = ref(false);
const detailRecord = ref<NotificationDelivery | undefined>();

// 当前搜索条件（服务端导出透传用，与列表 listAction 同源——"导出的就是当前搜索看到的"）
const latestFormValuesRef = ref<Record<string, unknown>>({});

function formatDateTime(value?: string) {
  if (!value) return "-";
  const parsed = dayjs(value);
  return parsed.isValid() ? parsed.format("YYYY-MM-DD HH:mm:ss") : value;
}

function formatEventType(eventType?: NotificationDelivery["eventType"]) {
  if (!eventType) return "-";
  return notificationDeliveryEventTypeToName(eventType) || eventType;
}

function openDetail(row: NotificationDelivery) {
  detailRecord.value = row;
  detailVisible.value = true;
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.message.copySuccess"));
  } catch (error) {
    console.error("copy requestId failed:", error);
  }
}

// 服务端全量导出（平台管理员专属闸在后端；本页与台账读接口同权限语义）。
const exportingServer = ref(false);
async function handleServerExport() {
  if (exportingServer.value) return;
  exportingServer.value = true;
  try {
    await serverExportFile(
      "admin/v1/notification-deliveries:export",
      new PaginationQuery({ formValues: latestFormValuesRef.value }),
    );
    ElMessage.success($t("pages.notification_delivery.exportServerSuccess"));
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error("server-side export failed", error);
    ElMessage.error(error?.message || $t("pages.notification_delivery.exportServerFailed"));
  } finally {
    exportingServer.value = false;
  }
}

const pageConfig = computed<ProPageConfig<NotificationDelivery>>(() => ({
  skeleton: true,
  exportFilename: "notification-deliveries",
  search: {
    grid: true,
    fields: [
      {
        type: "select",
        label: $t("pages.notification_delivery.eventType"),
        field: "eventType",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true, filterable: true },
        options: notificationDeliveryEventTypeList.value,
      },
      {
        type: "select",
        label: $t("pages.notification_delivery.channel"),
        field: "channel",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true, filterable: true },
        options: notificationDeliveryChannelFilterList.value,
      },
      {
        type: "input",
        label: $t("pages.notification_delivery.target"),
        field: "target",
        // 台账里存的就是脱敏串，输入完整地址同样只会命中这一形态
        tips: $t("pages.notification_delivery.targetMaskedHint"),
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.notification_delivery.status"),
        field: "status",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: notificationDeliveryStatusList.value,
      },
      {
        type: "input",
        label: $t("pages.notification_delivery.requestId"),
        field: "requestId",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
    ],
  },

  table: {
    // 服务端全量导出：导出全部下拉的第三项，错误处理在本页 handleServerExport
    exportServer: handleServerExport,

    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      latestFormValuesRef.value = {
        eventType: queryParams.eventType,
        channel: queryParams.channel,
        target: queryParams.target,
        status: queryParams.status,
        requestId: queryParams.requestId,
      };
      const result = await fetchListNotificationDeliveries(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: latestFormValuesRef.value,
          orderBy: ["-created_at"],
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [],
    toolbarRight: [],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "createdAt",
        label: $t("pages.notification_delivery.createdAt"),
        width: 168,
        slotName: "createdAt",
      },
      {
        prop: "eventType",
        label: $t("pages.notification_delivery.eventType"),
        width: 132,
        formatter: (row: NotificationDelivery) => formatEventType(row.eventType),
      },
      {
        prop: "channel",
        label: $t("pages.notification_delivery.channel"),
        width: 96,
        slotName: "channel",
      },
      {
        prop: "target",
        label: $t("pages.notification_delivery.target"),
        width: 190,
        slotName: "target",
      },
      {
        prop: "status",
        label: $t("pages.notification_delivery.status"),
        width: 108,
        slotName: "status",
      },
      {
        // 含首次。同步投递恒为 1；异步投递每次尝试先加再一次拨号，
        // 所以「发送中 + 0」是还在队列里等，「发送中 + ≥1」是拨过号还没定案。
        prop: "attempts",
        label: $t("pages.notification_delivery.attempts"),
        width: 96,
        align: "right",
        slotName: "attempts",
      },
      {
        // 同一次业务调用产生的多条投递共享此 ID（调用方不传时服务端生成），排障时按它把一行行投递串起来
        prop: "requestId",
        label: $t("pages.notification_delivery.requestId"),
        width: 185,
        slotName: "requestId",
      },
      {
        prop: "lastError",
        label: $t("pages.notification_delivery.lastError"),
        minWidth: 200,
        slotName: "lastError",
      },
      {
        label: $t("pages.notification_delivery.actions"),
        width: 88,
        fixed: "right",
        align: "center",
        slotName: "action",
      },
    ],
  },
}));
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}
</style>
