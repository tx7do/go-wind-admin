<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{
      component: 'drawer',
      drawer: { size: '740px', closeOnClickModal: false },
    }"
  >
    <div class="flex flex-col gap-4">
      <!-- 顶部操作摘要条 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex min-w-0 flex-wrap items-center gap-2">
            <ElTag
              v-if="data?.action"
              size="small"
              effect="light"
              :type="operationAuditLogActionToType(data.action)"
            >
              {{ operationAuditLogActionToName(data.action) }}
            </ElTag>
            <span class="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ data?.resourceType || "-" }}{{ data?.resourceId ? ` #${data.resourceId}` : "" }}
            </span>
          </div>

          <div class="flex items-center gap-2">
            <ElTag
              v-if="data?.success !== undefined && data?.success !== null"
              size="small"
              effect="light"
              :type="successToType(data.success)"
            >
              {{ successToName(data.success) }}
            </ElTag>
            <span
              v-if="sensitiveText !== '-'"
              class="rounded border border-slate-200 bg-white px-2 py-0.5 text-xs text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ $t("pages.operation_audit_log.sensitiveLevel") }}: {{ sensitiveText }}
            </span>
          </div>
        </div>

        <div
          class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400"
        >
          <span>{{ formatDateTime(data?.createdAt ?? "") || "-" }}</span>
          <span>{{ data?.username || "-" }}</span>
          <span class="font-mono">{{ data?.ipAddress || "-" }}</span>
          <span v-if="geoText !== '-'">{{ geoText }}</span>
        </div>
      </div>

      <!-- 基本信息 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("common.section.basic") }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.resourceType") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.resourceType || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.resourceId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.resourceId || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.sensitiveLevel") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ sensitiveText }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.username") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ data?.username || "-" }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.userId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.userId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.tenantName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.tenantName || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.ipAddress") }}
            </div>
            <div class="flex items-center gap-1.5 font-mono text-sm text-slate-800 dark:text-slate-100">
              <span class="truncate">{{ data?.ipAddress || "-" }}</span>
              <ElIcon
                v-if="data?.ipAddress"
                class="cursor-pointer text-slate-400 hover:text-blue-500"
                :size="13"
                @click="copyText(data.ipAddress)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.geoLocation") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ geoText }}</div>
          </div>
        </div>
      </div>

      <!-- 数据变更 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("pages.operation_audit_log.beforeData") }}
        </div>

        <div
          v-if="data?.failureReason"
          class="mb-4 rounded border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300"
        >
          <span class="font-medium">{{ $t("pages.operation_audit_log.failureReason") }}：</span>
          {{ data.failureReason }}
        </div>

        <div class="flex flex-col gap-3">
          <div v-for="item in dataFields" :key="item.label">
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ item.label }}</span>
              <ElIcon
                v-if="item.value"
                class="cursor-pointer hover:text-blue-500"
                :size="13"
                @click="copyText(item.value)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
            <div
              v-if="item.value"
              class="max-h-60 overflow-auto rounded border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <pre
                class="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200"
              >{{ item.value }}</pre>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>

      <!-- 链路追踪与签名 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("common.section.other") }}
        </div>
        <div class="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.requestId") }}
            </div>
            <div class="flex items-center gap-1.5 font-mono text-xs text-slate-700 dark:text-slate-200">
              <span class="truncate">{{ data?.requestId || "-" }}</span>
              <ElIcon
                v-if="data?.requestId"
                class="shrink-0 cursor-pointer text-slate-400 hover:text-blue-500"
                :size="13"
                @click="copyText(data.requestId)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.operation_audit_log.traceId") }}
            </div>
            <div class="flex items-center gap-1.5 font-mono text-xs text-slate-700 dark:text-slate-200">
              <span class="truncate">{{ data?.traceId || "-" }}</span>
              <ElIcon
                v-if="data?.traceId"
                class="shrink-0 cursor-pointer text-slate-400 hover:text-blue-500"
                :size="13"
                @click="copyText(data.traceId)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
          </div>
        </div>
        <div class="mt-4 flex flex-col gap-3">
          <div v-for="item in cryptoFields" :key="item.label">
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ item.label }}</span>
              <ElIcon
                v-if="item.value"
                class="cursor-pointer hover:text-blue-500"
                :size="13"
                @click="copyText(item.value)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
            <div
              v-if="item.value"
              class="break-all rounded border border-slate-200 bg-white px-3 py-2 font-mono text-xs leading-5 text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ item.value }}
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>
    </div>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElIcon, ElMessage, ElTag } from "element-plus";
import { DocumentCopy } from "@element-plus/icons-vue";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { formatDateTime } from "@/utils";
import { $t } from "@go-wind/admin-element";
import {
  successToType,
  successToName,
  operationAuditLogActionToType,
  operationAuditLogActionToName,
} from "@/api/composables";
import type { auditservicev1_OperationAuditLog } from "@/api/generated/admin/service/v1";

const visible = ref(false);
const title = ref("");
const data = ref<auditservicev1_OperationAuditLog>();

const geoText = computed(() => {
  const parts = [data.value?.geoLocation?.province, data.value?.geoLocation?.city]
    .map((s) => (s || "").trim())
    .filter(Boolean);
  return Array.from(new Set(parts)).join(" ") || "-";
});

const sensitiveText = computed(() => {
  const s = data.value?.sensitiveLevel;
  if (!s || s === "SENSITIVE_LEVEL_UNSPECIFIED") return "-";
  return $t(`enum.sensitiveLevel.${s}`);
});

function formatMaybeJson(raw?: string): string {
  if (!raw) return "";
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    // 非 JSON 原文直接回显
    return raw;
  }
}

const dataFields = computed(() => [
  {
    label: $t("pages.operation_audit_log.beforeData"),
    value: formatMaybeJson(data.value?.beforeData),
  },
  {
    label: $t("pages.operation_audit_log.afterData"),
    value: formatMaybeJson(data.value?.afterData),
  },
]);

const cryptoFields = computed(() => [
  { label: $t("pages.operation_audit_log.logHash"), value: data.value?.logHash || "" },
  { label: $t("pages.operation_audit_log.signature"), value: data.value?.signature || "" },
]);

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (err) {
    console.error("Failed to copy text:", err);
  }
}

function open(payload: { row: auditservicev1_OperationAuditLog }) {
  data.value = payload.row;
  title.value = $t("common.modal.view", { moduleName: $t("pages.operation_audit_log.moduleName") });
  visible.value = true;
}

defineExpose({ open });
</script>
