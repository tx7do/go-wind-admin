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
      <!-- 顶部请求摘要条 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex min-w-0 items-center gap-2">
            <ElTag
              v-if="method"
              size="small"
              effect="light"
              :type="getMethodTagType(method)"
              class="shrink-0 !font-mono !font-semibold"
            >
              {{ method }}
            </ElTag>
            <span class="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ data?.path || "-" }}
            </span>
          </div>

          <div class="flex items-center gap-2">
            <ElTag
              v-if="data?.success !== undefined && data?.success !== null"
              size="small"
              effect="light"
              :type="successToType(data.success)"
            >
              {{ successToNameWithStatusCode(data.success, data?.statusCode ?? 0) }}
            </ElTag>
            <span
              v-if="data?.latencyMs != null"
              class="rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ data.latencyMs }} ms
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
              {{ $t("pages.api_audit_log.username") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ data?.username || "-" }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.userId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.userId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.tenantName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.tenantName || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.statusCode") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.statusCode ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.latencyMs") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.latencyMs ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.geoLocation") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ geoText }}</div>
          </div>
        </div>
        <div class="mt-4">
          <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.api_audit_log.requestUri") }}</span>
            <ElIcon
              v-if="data?.requestUri"
              class="cursor-pointer hover:text-blue-500"
              :size="13"
              @click="copyText(data.requestUri)"
            >
              <DocumentCopy />
            </ElIcon>
          </div>
          <div
            v-if="data?.requestUri"
            class="break-all rounded border border-slate-200 bg-white px-3 py-2 font-mono text-xs leading-5 text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
          >
            {{ data.requestUri }}
          </div>
          <div v-else class="text-sm text-slate-400">-</div>
        </div>
      </div>

      <!-- 接口信息 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("pages.api_audit_log.apiModule") }}
        </div>
        <div class="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.apiModule") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ data?.apiModule || "-" }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.apiDescription") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.apiDescription || "-" }}
            </div>
          </div>
        </div>
        <div class="mt-4 flex flex-col gap-3">
          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t("pages.api_audit_log.apiOperation") }}</span>
              <ElIcon
                v-if="data?.apiOperation"
                class="cursor-pointer hover:text-blue-500"
                :size="13"
                @click="copyText(data.apiOperation)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
            <div
              v-if="data?.apiOperation"
              class="break-all rounded border border-slate-200 bg-white px-3 py-2 font-mono text-xs leading-5 text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ data.apiOperation }}
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t("pages.api_audit_log.referer") }}</span>
              <ElIcon
                v-if="data?.referer"
                class="cursor-pointer hover:text-blue-500"
                :size="13"
                @click="copyText(data.referer)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
            <div
              v-if="data?.referer"
              class="break-all rounded border border-slate-200 bg-white px-3 py-2 font-mono text-xs leading-5 text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ data.referer }}
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>

      <!-- 设备信息 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("pages.api_audit_log.device") }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.platform") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.deviceInfo?.platform || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.osName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.deviceInfo?.osName || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.browserName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.deviceInfo?.browserName || "-" }}
            </div>
          </div>
        </div>
        <div class="mt-4">
          <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.api_audit_log.userAgent") }}</span>
            <ElIcon
              v-if="data?.deviceInfo?.userAgent"
              class="cursor-pointer hover:text-blue-500"
              :size="13"
              @click="copyText(data.deviceInfo.userAgent)"
            >
              <DocumentCopy />
            </ElIcon>
          </div>
          <div
            v-if="data?.deviceInfo?.userAgent"
            class="break-all rounded border border-slate-200 bg-white px-3 py-2 font-mono text-xs leading-5 text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
          >
            {{ data.deviceInfo.userAgent }}
          </div>
          <div v-else class="text-sm text-slate-400">-</div>
        </div>
      </div>

      <!-- 链路追踪与载荷 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("common.section.other") }}
        </div>

        <div
          v-if="data?.reason"
          class="mb-4 rounded border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300"
        >
          <span class="font-medium">{{ $t("pages.api_audit_log.reason") }}：</span>
          {{ data.reason }}
        </div>

        <div class="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.requestId") }}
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
              {{ $t("pages.api_audit_log.traceId") }}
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
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.api_audit_log.spanId") }}
            </div>
            <div class="flex items-center gap-1.5 font-mono text-xs text-slate-700 dark:text-slate-200">
              <span class="truncate">{{ data?.spanId || "-" }}</span>
              <ElIcon
                v-if="data?.spanId"
                class="shrink-0 cursor-pointer text-slate-400 hover:text-blue-500"
                :size="13"
                @click="copyText(data.spanId)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
          </div>
        </div>

        <div class="mt-4 flex flex-col gap-3">
          <div v-for="item in codeFields" :key="item.label">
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
                v-if="item.pre"
                class="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200"
              >{{ item.value }}</pre>
              <span
                v-else
                class="break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200"
              >{{ item.value }}</span>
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
import { successToType, successToNameWithStatusCode } from "@/api/composables";
import type { auditservicev1_ApiAuditLog } from "@/api/generated/admin/service/v1";

const visible = ref(false);
const title = ref("");
const data = ref<auditservicev1_ApiAuditLog>();

const method = computed(() => (data.value?.httpMethod || "").toUpperCase());

const geoText = computed(() => {
  const parts = [data.value?.geoLocation?.province, data.value?.geoLocation?.city]
    .map((s) => (s || "").trim())
    .filter(Boolean);
  return Array.from(new Set(parts)).join(" ") || "-";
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

const codeFields = computed(() => [
  { label: $t("pages.api_audit_log.logHash"), value: data.value?.logHash || "", pre: false },
  { label: $t("pages.api_audit_log.signature"), value: data.value?.signature || "", pre: false },
  {
    label: $t("pages.api_audit_log.requestBody"),
    value: formatMaybeJson(data.value?.requestBody),
    pre: true,
  },
  {
    label: $t("pages.api_audit_log.requestHeader"),
    value: formatMaybeJson(data.value?.requestHeader),
    pre: true,
  },
  {
    label: $t("pages.api_audit_log.response"),
    value: formatMaybeJson(data.value?.response),
    pre: true,
  },
]);

function getMethodTagType(m: string): "primary" | "success" | "warning" | "danger" | "info" {
  switch (m) {
    case "GET":
      return "primary";
    case "POST":
      return "success";
    case "PUT":
    case "PATCH":
      return "warning";
    case "DELETE":
      return "danger";
    default:
      return "info";
  }
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (err) {
    console.error("Failed to copy text:", err);
  }
}

function open(payload: { row: auditservicev1_ApiAuditLog }) {
  data.value = payload.row;
  title.value = $t("common.modal.view", { moduleName: $t("pages.api_audit_log.moduleName") });
  visible.value = true;
}

defineExpose({ open });
</script>
