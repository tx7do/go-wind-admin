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
      <!-- 顶部访问摘要条 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex min-w-0 flex-wrap items-center gap-2">
            <ElTag
              v-if="data?.accessType"
              size="small"
              effect="light"
              :type="dataAccessAuditLogAccessTypeToType(data.accessType)"
            >
              {{ dataAccessAuditLogAccessTypeToName(data.accessType) }}
            </ElTag>
            <span class="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ data?.tableName || "-" }}
            </span>
            <ElTag
              v-if="data?.dataCategory"
              size="small"
              effect="light"
              :type="dataAccessAuditLogCategoryToType(data.dataCategory)"
            >
              {{ dataAccessAuditLogCategoryToName(data.dataCategory) || data.dataCategory }}
            </ElTag>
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
          <span v-if="data?.dataSource" class="font-mono">{{ data.dataSource }}</span>
          <span class="font-mono">{{ data?.ipAddress || "-" }}</span>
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
              {{ $t("pages.data_access_audit_log.tableName") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.tableName || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.sensitiveLevel") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ sensitiveText }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.affectedRows") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.affectedRows ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.username") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ data?.username || "-" }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.userId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.userId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.tenantName") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.tenantName || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.dataSource") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.dataSource || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.dbUser") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ data?.dbUser || "-" }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.ipAddress") }}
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
              {{ $t("pages.data_access_audit_log.dataId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.dataId || "-" }}
            </div>
          </div>
          <div class="col-span-2 min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.businessPurpose") }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ data?.businessPurpose || "-" }}
            </div>
          </div>
        </div>
      </div>

      <!-- SQL 详情 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("pages.data_access_audit_log.sqlText") }}
        </div>
        <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
          <span>{{ $t("pages.data_access_audit_log.sqlText") }}</span>
          <ElIcon
            v-if="formattedSql"
            class="cursor-pointer hover:text-blue-500"
            :size="13"
            @click="copyText(formattedSql)"
          >
            <DocumentCopy />
          </ElIcon>
        </div>
        <div
          v-if="sqlTokens.length > 0"
          class="max-h-60 overflow-auto rounded border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]"
        >
          <pre class="m-0 whitespace-pre-wrap break-words font-mono text-xs leading-6"><span
              v-for="(tok, i) in sqlTokens"
              :key="i"
              :class="SQL_TOKEN_CLASS[tok.type]"
            >{{ tok.text }}</span></pre>
        </div>
        <div v-else class="text-sm text-slate-400">-</div>

        <div class="mt-4 grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.dataMasked") }}
            </div>
            <ElTag
              v-if="data?.dataMasked === true"
              size="small"
              effect="light"
              type="success"
            >
              {{ $t("enum.enable.true") }}
            </ElTag>
            <ElTag
              v-else-if="data?.dataMasked === false"
              size="small"
              effect="plain"
              type="info"
            >
              {{ $t("enum.enable.false") }}
            </ElTag>
            <span v-else class="text-sm text-slate-400">-</span>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.maskingRules") }}
            </div>
            <div class="font-mono text-xs text-slate-700 dark:text-slate-200">
              {{ data?.maskingRules || "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.data_access_audit_log.requestId") }}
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
        </div>

        <div class="mt-4">
          <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.data_access_audit_log.sqlDigest") }}</span>
            <ElIcon
              v-if="data?.sqlDigest"
              class="cursor-pointer hover:text-blue-500"
              :size="13"
              @click="copyText(data.sqlDigest)"
            >
              <DocumentCopy />
            </ElIcon>
          </div>
          <div
            v-if="data?.sqlDigest"
            class="break-all rounded border border-slate-200 bg-white px-3 py-2 font-mono text-xs leading-5 text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
          >
            {{ data.sqlDigest }}
          </div>
          <div v-else class="text-sm text-slate-400">-</div>
        </div>
      </div>

      <!-- 防篡改与签名 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("common.section.other") }}
        </div>
        <div class="flex flex-col gap-3">
          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t("pages.data_access_audit_log.logHash") }}</span>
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
              <span>{{ $t("pages.data_access_audit_log.signature") }}</span>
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
import { DocumentCopy } from "@element-plus/icons-vue";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { formatDateTime } from "@/utils";
import { $t } from "@go-wind/admin-element";
import {
  successToType,
  successToName,
  dataAccessAuditLogAccessTypeToType,
  dataAccessAuditLogAccessTypeToName,
  dataAccessAuditLogCategoryToType,
  dataAccessAuditLogCategoryToName,
} from "@/api/composables";
import type { auditservicev1_DataAccessAuditLog } from "@/api/generated/admin/service/v1";

const visible = ref(false);
const title = ref("");
const data = ref<auditservicev1_DataAccessAuditLog>();

const sensitiveText = computed(() => {
  const s = data.value?.sensitiveLevel;
  if (!s || s === "SENSITIVE_LEVEL_UNSPECIFIED") return "-";
  return $t(`enum.sensitiveLevel.${s}`);
});

const SQL_KEYWORDS = new Set([
  "SELECT", "FROM", "WHERE", "AND", "OR", "NOT", "IN", "IS", "NULL", "AS", "ON",
  "JOIN", "INNER", "LEFT", "RIGHT", "FULL", "OUTER", "CROSS", "INSERT", "INTO",
  "VALUES", "UPDATE", "SET", "DELETE", "ORDER", "BY", "GROUP", "HAVING", "LIMIT",
  "OFFSET", "ASC", "DESC", "DISTINCT", "CASE", "WHEN", "THEN", "ELSE", "END",
  "COUNT", "SUM", "AVG", "MIN", "MAX", "RETURNING", "EXISTS", "BETWEEN", "LIKE",
  "ILIKE", "TRUE", "FALSE", "UNION", "ALL", "WITH",
]);

type SqlTokenType = "keyword" | "ident" | "string" | "param" | "number" | "masked" | "plain";

const SQL_TOKEN_CLASS: Record<SqlTokenType, string> = {
  keyword: "font-semibold text-blue-600 dark:text-sky-400",
  ident: "text-slate-700 dark:text-slate-200",
  string: "text-emerald-600 dark:text-emerald-400",
  param: "font-semibold text-amber-600 dark:text-amber-400",
  number: "text-amber-600 dark:text-amber-300",
  masked: "rounded bg-rose-500/15 px-1 font-semibold text-rose-600 dark:text-rose-400",
  plain: "text-slate-600 dark:text-slate-300",
};

const formattedSql = computed(() => {
  const raw = data.value?.sqlText;
  if (!raw) return "";
  return raw
    .trim()
    .replace(/\s+/g, " ")
    .replace(
      /\s+(FROM|WHERE|LEFT JOIN|RIGHT JOIN|INNER JOIN|FULL JOIN|OUTER JOIN|CROSS JOIN|JOIN|ORDER BY|GROUP BY|HAVING|LIMIT|OFFSET|VALUES|SET|RETURNING|UNION ALL|UNION)\b/gi,
      "\n$1"
    )
    .replace(/\s+(AND|OR)\b/gi, "\n  $1");
});

const sqlTokens = computed<Array<{ type: SqlTokenType; text: string }>>(() => {
  const sql = formattedSql.value;
  if (!sql) return [];
  const regex = /(\*\*\*|"(?:\\.|[^"])*"|'(?:\\.|[^'])*'|\$\d+|\b\d+(?:\.\d+)?\b|\b[A-Za-z_][A-Za-z0-9_]*\b)/g;
  const tokens: Array<{ type: SqlTokenType; text: string }> = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = regex.exec(sql)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ type: "plain", text: sql.slice(lastIndex, match.index) });
    }
    const text = match[0];
    if (text === "***") {
      tokens.push({ type: "masked", text });
    } else if (text.startsWith('"')) {
      tokens.push({ type: "ident", text });
    } else if (text.startsWith("'")) {
      tokens.push({ type: "string", text });
    } else if (text.startsWith("$")) {
      tokens.push({ type: "param", text });
    } else if (/^\d/.test(text)) {
      tokens.push({ type: "number", text });
    } else if (SQL_KEYWORDS.has(text.toUpperCase())) {
      tokens.push({ type: "keyword", text });
    } else {
      tokens.push({ type: "plain", text });
    }
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < sql.length) {
    tokens.push({ type: "plain", text: sql.slice(lastIndex) });
  }
  return tokens;
});

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (err) {
    console.error("Failed to copy text:", err);
  }
}

function open(payload: { row: auditservicev1_DataAccessAuditLog }) {
  data.value = payload.row;
  title.value = $t("common.modal.view", {
    moduleName: $t("pages.data_access_audit_log.moduleName"),
  });
  visible.value = true;
}

defineExpose({ open });
</script>
