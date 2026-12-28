<template>
  <div class="app-container flex h-full flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig">
      <!-- 创建时间 -->
      <template #createdAt="scope: any">
        <span v-if="scope.row.createdAt" class="font-mono text-xs tabular-nums">
          {{ dayjs(scope.row.createdAt).format("YYYY-MM-DD HH:mm:ss") }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 状态 -->
      <template #status="scope: any">
        <ElTag
          v-if="scope.row.status && loginAuditLogStatusToName(scope.row.status)"
          size="small"
          :type="loginAuditLogStatusToType(scope.row.status)"
        >
          {{ loginAuditLogStatusToName(scope.row.status) }}
        </ElTag>
        <span v-else-if="scope.row.status">{{ scope.row.status }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 操作类型 -->
      <template #actionType="scope: any">
        <ElTag
          v-if="scope.row.actionType && loginAuditLogActionTypeToName(scope.row.actionType)"
          size="small"
          :type="loginAuditLogActionTypeToType(scope.row.actionType)"
        >
          {{ loginAuditLogActionTypeToName(scope.row.actionType) }}
        </ElTag>
        <span v-else-if="scope.row.actionType">{{ scope.row.actionType }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 风险等级 -->
      <template #riskLevel="scope: any">
        <ElTag
          v-if="scope.row.riskLevel && loginAuditLogRiskLevelToName(scope.row.riskLevel)"
          size="small"
          :type="loginAuditLogRiskLevelToType(scope.row.riskLevel)"
        >
          {{ loginAuditLogRiskLevelToName(scope.row.riskLevel) }}
        </ElTag>
        <span v-else-if="scope.row.riskLevel">{{ scope.row.riskLevel }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- IP 地址 -->
      <template #ipAddress="scope: any">
        <span v-if="scope.row.ipAddress" class="font-mono text-xs tabular-nums">
          {{ scope.row.ipAddress }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 地理位置 -->
      <template #geoLocation="scope: any">
        <span v-if="formatGeoLocation(scope.row.geoLocation)">
          {{ formatGeoLocation(scope.row.geoLocation) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 平台信息 -->
      <template #deviceInfo="scope: any">
        <span v-if="formatDeviceInfo(scope.row.deviceInfo)">
          {{ formatDeviceInfo(scope.row.deviceInfo) }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
    </ProPage>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElTag } from "element-plus";
import dayjs from "dayjs";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";

import { $t } from "@go-wind/admin-element";
import {
  fetchListLoginAuditLogs,
  loginAuditLogActionTypeList,
  loginAuditLogActionTypeToName,
  loginAuditLogActionTypeToType,
  loginAuditLogRiskLevelToName,
  loginAuditLogRiskLevelToType,
  loginAuditLogStatusList,
  loginAuditLogStatusToName,
  loginAuditLogStatusToType,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";

const props = defineProps({
  userId: {
    type: String,
    default: undefined,
  },
});

const pageRef = ref();

function formatGeoLocation(geo: any): string {
  if (!geo) return "";
  return `${geo.province || ""} ${geo.city || ""}`.trim();
}

function formatDeviceInfo(info: any): string {
  if (!info) return "";
  return `${info.osName || ""} ${info.browserName || ""}`.trim();
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "select",
        label: $t("pages.login_audit_log.status"),
        field: "status",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
        },
        options: loginAuditLogStatusList.value,
      },
      {
        type: "select",
        label: $t("pages.login_audit_log.actionType"),
        field: "actionType",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
        },
        options: loginAuditLogActionTypeList.value,
      },
      {
        type: "input",
        label: $t("pages.login_audit_log.ipAddress"),
        field: "ipAddress",
        attrs: {
          placeholder: $t("common.placeholder.input"),
          clearable: true,
        },
      },
      {
        type: "date-picker",
        label: $t("pages.login_audit_log.createdAt"),
        field: "createdAt",
        attrs: {
          type: "datetimerange",
          startPlaceholder: $t("common.placeholder.date"),
          endPlaceholder: $t("common.placeholder.date"),
          clearable: true,
          shortcuts: [
            {
              text: $t("common.dateRange.today"),
              value: () => [dayjs().startOf("day").toDate(), dayjs().endOf("day").toDate()],
            },
            {
              text: $t("common.dateRange.yesterday"),
              value: () => [
                dayjs().subtract(1, "day").startOf("day").toDate(),
                dayjs().subtract(1, "day").endOf("day").toDate(),
              ],
            },
            {
              text: $t("common.dateRange.thisWeek"),
              value: () => [dayjs().startOf("week").toDate(), dayjs().endOf("week").toDate()],
            },
            {
              text: $t("common.dateRange.lastWeek"),
              value: () => [
                dayjs().subtract(1, "week").startOf("week").toDate(),
                dayjs().subtract(1, "week").endOf("week").toDate(),
              ],
            },
            {
              text: $t("common.dateRange.thisMonth"),
              value: () => [dayjs().startOf("month").toDate(), dayjs().endOf("month").toDate()],
            },
            {
              text: $t("common.dateRange.lastMonth"),
              value: () => [
                dayjs().subtract(1, "month").startOf("month").toDate(),
                dayjs().subtract(1, "month").endOf("month").toDate(),
              ],
            },
          ],
        },
      },
    ],
  },
  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;

      let startTime: string | undefined;
      let endTime: string | undefined;

      if (
        queryParams.createdAt !== undefined &&
        Array.isArray(queryParams.createdAt) &&
        queryParams.createdAt.length === 2
      ) {
        startTime = dayjs(queryParams.createdAt[0]).format("YYYY-MM-DD HH:mm:ss");
        endTime = dayjs(queryParams.createdAt[1]).format("YYYY-MM-DD HH:mm:ss");
      }

      const formValues: Record<string, any> = {
        user_id: props.userId?.toString(),
        status: queryParams.status,
        actionType: queryParams.actionType,
        ipAddress: queryParams.ipAddress,
        created_at__gte: startTime,
        created_at__lte: endTime,
      };

      const result = await fetchListLoginAuditLogs(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues,
          orderBy: ["-created_at"],
        })
      );

      return {
        items: result.items || [],
        total: Number(result.total ?? 0),
      };
    },
    toolbarRight: [],
    defaultToolbar: ["refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true, height: "auto" },
    columns: [
      {
        prop: "createdAt",
        label: $t("pages.login_audit_log.createdAt"),
        width: 168,
        slotName: "createdAt",
      },
      {
        prop: "status",
        label: $t("pages.login_audit_log.status"),
        width: 100,
        slotName: "status",
      },
      {
        prop: "actionType",
        label: $t("pages.login_audit_log.actionType"),
        width: 110,
        slotName: "actionType",
      },
      {
        prop: "riskLevel",
        label: $t("pages.login_audit_log.riskLevel"),
        width: 95,
        slotName: "riskLevel",
      },
      {
        prop: "ipAddress",
        label: $t("pages.login_audit_log.ipAddress"),
        width: 140,
        slotName: "ipAddress",
      },
      {
        prop: "geoLocation",
        label: $t("pages.login_audit_log.geoLocation"),
        minWidth: 150,
        slotName: "geoLocation",
      },
      {
        prop: "deviceInfo",
        label: $t("pages.login_audit_log.platform"),
        minWidth: 180,
        slotName: "deviceInfo",
      },
    ],
  },
}));
</script>

<style lang="scss" scoped>
.app-container {
  height: 100%;
  padding: 0;
  width: 100%;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
}
</style>
