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
      <!-- 顶部状态摘要条 -->
      <div
        class="flex flex-wrap items-center justify-between gap-3 rounded-md border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex min-w-0 items-center gap-3">
          <div
            class="flex size-10 shrink-0 items-center justify-center rounded-md text-lg"
            :class="
              isSuccess
                ? 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400'
                : 'bg-red-500/15 text-red-600 dark:text-red-400'
            "
          >
            <ElIcon :size="20">
              <CircleCheck v-if="isSuccess" />
              <CircleClose v-else />
            </ElIcon>
          </div>
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="truncate text-base font-semibold text-slate-900 dark:text-slate-100">
                {{ data?.username || "-" }}
              </span>
              <ElTag
                v-if="data?.status"
                size="small"
                effect="light"
                :type="loginAuditLogStatusToType(data.status)"
              >
                {{ loginAuditLogStatusToName(data.status) }}
              </ElTag>
              <ElTag
                v-if="data?.actionType"
                size="small"
                effect="light"
                :type="loginAuditLogActionTypeToType(data.actionType)"
              >
                {{ loginAuditLogActionTypeToName(data.actionType) }}
              </ElTag>
            </div>
            <div
              class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-500 dark:text-slate-400"
            >
              <span>{{ formatDateTime(data?.createdAt ?? "") || "-" }}</span>
              <span class="font-mono">{{ data?.ipAddress || "-" }}</span>
              <span v-if="geoText !== '-'">{{ geoText }}</span>
            </div>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <ElTag
            v-if="data?.riskLevel"
            size="small"
            effect="light"
            :type="loginAuditLogRiskLevelToType(data.riskLevel)"
          >
            {{ $t("pages.login_audit_log.riskLevel") }}: {{ loginAuditLogRiskLevelToName(data.riskLevel) }}
          </ElTag>
          <span
            class="rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
          >
            {{ $t("pages.login_audit_log.riskScore") }}: {{ data?.riskScore ?? 0 }}
          </span>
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
              {{ $t("pages.login_audit_log.username") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.username || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.userId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.userId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.tenantName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.tenantName || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.loginMethod") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.loginMethod ? $t(`enum.loginMethod.${data.loginMethod}`) : "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.ipAddress") }}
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
              {{ $t("pages.login_audit_log.geoLocation") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ geoText }}
            </div>
          </div>
        </div>
      </div>

      <!-- 设备信息 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("pages.login_audit_log.device") }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.platform") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.deviceInfo?.platform || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.osName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.deviceInfo?.osName || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.browserName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.deviceInfo?.browserName || "-" }}
            </div>
          </div>
        </div>
        <div class="mt-4">
          <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.login_audit_log.userAgent") }}</span>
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

      <!-- 安全与链路追踪 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("common.section.other") }}
        </div>

        <div
          v-if="data?.failureReason"
          class="mb-4 rounded border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300"
        >
          <span class="font-medium">{{ $t("pages.login_audit_log.failureReason") }}：</span>
          {{ data.failureReason }}
        </div>

        <div class="grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.mfaStatus") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.mfaStatus || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.sessionId") }}
            </div>
            <div class="flex items-center gap-1.5 font-mono text-xs text-slate-700 dark:text-slate-200">
              <span class="truncate">{{ data?.sessionId || "-" }}</span>
              <ElIcon
                v-if="data?.sessionId"
                class="shrink-0 cursor-pointer text-slate-400 hover:text-blue-500"
                :size="13"
                @click="copyText(data.sessionId)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.login_audit_log.requestId") }}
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
              {{ $t("pages.login_audit_log.traceId") }}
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

        <div class="mt-4">
          <div class="mb-1.5 text-xs text-slate-500 dark:text-slate-400">
            {{ $t("pages.login_audit_log.riskFactors") }}
          </div>
          <div v-if="data?.riskFactors?.length" class="flex flex-wrap gap-1.5">
            <ElTag
              v-for="factor in data.riskFactors"
              :key="factor"
              size="small"
              effect="plain"
            >
              {{ loginAuditLogRiskFactorToName(factor) }}
            </ElTag>
          </div>
          <span v-else class="text-sm text-slate-400">-</span>
        </div>

        <div class="mt-4 flex flex-col gap-3">
          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t("pages.login_audit_log.logHash") }}</span>
              <ElIcon
                v-if="data?.logHash"
                class="cursor-pointer hover:text-blue-500"
                :size="13"
                @click="copyText(data.logHash)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
            <div
              v-if="data?.logHash"
              class="break-all rounded border border-slate-200 bg-white px-3 py-2 font-mono text-xs leading-5 text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ data.logHash }}
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>

          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t("pages.login_audit_log.signature") }}</span>
              <ElIcon
                v-if="data?.signature"
                class="cursor-pointer hover:text-blue-500"
                :size="13"
                @click="copyText(data.signature)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
            <div
              v-if="data?.signature"
              class="break-all rounded border border-slate-200 bg-white px-3 py-2 font-mono text-xs leading-5 text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ data.signature }}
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
import { CircleCheck, CircleClose, DocumentCopy } from "@element-plus/icons-vue";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { formatDateTime } from "@/utils";
import { $t } from "@go-wind/admin-element";
import {
  loginAuditLogStatusToType,
  loginAuditLogActionTypeToType,
  loginAuditLogRiskLevelToType,
  loginAuditLogStatusToName,
  loginAuditLogActionTypeToName,
  loginAuditLogRiskLevelToName,
  loginAuditLogRiskFactorToName,
} from "@/api/composables";
import type { auditservicev1_LoginAuditLog } from "@/api/generated/admin/service/v1";

const visible = ref(false);
const title = ref("");
const data = ref<auditservicev1_LoginAuditLog>();

const isSuccess = computed(() => data.value?.status === "SUCCESS");
const geoText = computed(() => {
  const parts = [data.value?.geoLocation?.province, data.value?.geoLocation?.city]
    .map((s) => (s || "").trim())
    .filter(Boolean);
  return Array.from(new Set(parts)).join(" ") || "-";
});

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (err) {
    console.error("Failed to copy text:", err);
  }
}

function open(payload: { row: auditservicev1_LoginAuditLog }) {
  data.value = payload.row;
  title.value = $t("common.modal.view", { moduleName: $t("pages.login_audit_log.moduleName") });
  visible.value = true;
}

defineExpose({ open });
</script>
