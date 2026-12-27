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
      <!-- 顶部摘要条 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex flex-wrap items-center gap-2">
          <ElTag
            v-if="data?.action"
            size="small"
            effect="light"
            :type="permissionAuditLogActionToType(data.action)"
          >
            {{ permissionAuditLogActionToName(data.action) }}
          </ElTag>
          <span class="truncate text-base font-semibold text-slate-900 dark:text-slate-100">
            {{ data?.targetName || data?.targetType || "-" }}
          </span>
          <span
            v-if="data?.targetType"
            class="rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-300"
          >
            {{ data.targetType }}{{ data.targetId != null ? ` #${data.targetId}` : "" }}
          </span>
        </div>

        <div
          class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400"
        >
          <span>{{ formatDateTime(data?.createdAt ?? "") || "-" }}</span>
          <span>{{ data?.operatorName || "-" }}</span>
          <span class="font-mono">{{ data?.ipAddress || "-" }}</span>
          <span class="font-mono">
            {{ $t("pages.permission_audit_log.tenantId") }}: {{ data?.tenantId ?? "-" }}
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

        <div
          v-if="data?.reason"
          class="mb-4 rounded border px-3 py-2 text-xs"
          :class="
            isErrorReason
              ? 'border-red-200 bg-red-50 text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300'
              : 'border-amber-200 bg-amber-50 text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-300'
          "
        >
          <span class="font-medium">{{ $t("pages.permission_audit_log.reason") }}：</span>
          <span class="font-mono">{{ data.reason }}</span>
        </div>

        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.permission_audit_log.targetType") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.targetType || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.permission_audit_log.targetName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.targetName || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.permission_audit_log.targetId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.targetId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.permission_audit_log.operatorName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.operatorName || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.permission_audit_log.operatorId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.operatorId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.permission_audit_log.tenantId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.tenantId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.permission_audit_log.ipAddress") }}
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
        </div>
      </div>

      <!-- 变更信息 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("pages.permission_audit_log.oldValue") }}
        </div>
        <div class="flex flex-col gap-3">
          <div v-for="item in changeFields" :key="item.label">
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

      <!-- 防篡改与链路追踪 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("common.section.other") }}
        </div>
        <div class="flex flex-col gap-3">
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
import { permissionAuditLogActionToType, permissionAuditLogActionToName } from "@/api/composables";
import type { auditservicev1_PermissionAuditLog } from "@/api/generated/admin/service/v1";

const visible = ref(false);
const title = ref("");
const data = ref<auditservicev1_PermissionAuditLog>();

const isErrorReason = computed(() =>
  /failed|error|unauthorized|forbidden|denied/i.test(data.value?.reason || "")
);

function formatMaybeJson(raw?: string): string {
  if (!raw) return "";
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    // 非 JSON 原文直接回显
    return raw;
  }
}

const changeFields = computed(() => [
  {
    label: $t("pages.permission_audit_log.oldValue"),
    value: formatMaybeJson(data.value?.oldValue),
  },
  {
    label: $t("pages.permission_audit_log.newValue"),
    value: formatMaybeJson(data.value?.newValue),
  },
]);

const cryptoFields = computed(() => [
  { label: $t("pages.permission_audit_log.requestId"), value: data.value?.requestId || "" },
  { label: $t("pages.permission_audit_log.logHash"), value: data.value?.logHash || "" },
  { label: $t("pages.permission_audit_log.signature"), value: data.value?.signature || "" },
]);

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (err) {
    console.error("Failed to copy text:", err);
  }
}

function open(payload: { row: auditservicev1_PermissionAuditLog }) {
  data.value = payload.row;
  title.value = $t("common.modal.view", {
    moduleName: $t("pages.permission_audit_log.moduleName"),
  });
  visible.value = true;
}

defineExpose({ open });
</script>
