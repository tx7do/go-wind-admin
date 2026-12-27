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
      <!-- 顶部评估摘要条 -->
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
              {{ data?.requestPath || "-" }}
            </span>
          </div>

          <ElTag
            v-if="data?.result !== undefined && data?.result !== null"
            size="small"
            effect="light"
            :type="successToType(data.result)"
          >
            {{ successToName(data.result) }}
          </ElTag>
        </div>

        <div
          class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400"
        >
          <span>{{ formatDateTime(data?.createdAt ?? "") || "-" }}</span>
          <span class="font-mono">
            {{ $t("pages.policy_evaluation_log.userId") }}: {{ data?.userId ?? "-" }}
          </span>
          <span class="font-mono">{{ data?.ipAddress || "-" }}</span>
          <span class="font-mono">
            {{ $t("pages.policy_evaluation_log.tenantId") }}: {{ data?.tenantId ?? "-" }}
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
              {{ $t("pages.policy_evaluation_log.permissionId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.permissionId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.policy_evaluation_log.policyId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.policyId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.policy_evaluation_log.membershipId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.membershipId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.policy_evaluation_log.userId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.userId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.policy_evaluation_log.tenantId") }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ data?.tenantId ?? "-" }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t("pages.policy_evaluation_log.ipAddress") }}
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
        <div class="mt-4">
          <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t("pages.policy_evaluation_log.traceId") }}</span>
            <ElIcon
              v-if="data?.traceId"
              class="cursor-pointer hover:text-blue-500"
              :size="13"
              @click="copyText(data.traceId)"
            >
              <DocumentCopy />
            </ElIcon>
          </div>
          <div
            v-if="data?.traceId"
            class="break-all rounded border border-slate-200 bg-white px-3 py-2 font-mono text-xs leading-5 text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
          >
            {{ data.traceId }}
          </div>
          <div v-else class="text-sm text-slate-400">-</div>
        </div>
      </div>

      <!-- 评估详情 -->
      <div
        class="rounded-md border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t("pages.policy_evaluation_log.evaluationContext") }}
        </div>
        <div class="flex flex-col gap-3">
          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t("pages.policy_evaluation_log.evaluationContext") }}</span>
              <ElIcon
                v-if="prettyContext"
                class="cursor-pointer hover:text-blue-500"
                :size="13"
                @click="copyText(prettyContext)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
            <div
              v-if="jsonTokens.length > 0"
              class="max-h-60 overflow-auto rounded border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <pre class="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5"><span
                  v-for="(tok, i) in jsonTokens"
                  :key="i"
                  :class="JSON_TOKEN_CLASS[tok.type]"
                >{{ tok.text }}</span></pre>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>

          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t("pages.policy_evaluation_log.effectDetails") }}</span>
              <ElIcon
                v-if="data?.effectDetails"
                class="cursor-pointer hover:text-blue-500"
                :size="13"
                @click="copyText(data.effectDetails)"
              >
                <DocumentCopy />
              </ElIcon>
            </div>
            <div
              v-if="data?.effectDetails"
              class="max-h-60 overflow-auto rounded border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <pre
                class="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200"
              >{{ data.effectDetails }}</pre>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>

          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t("pages.policy_evaluation_log.scopeSql") }}</span>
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
          </div>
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
import { successToType, successToName } from "@/api/composables";
import type { permissionservicev1_PolicyEvaluationLog } from "@/api/generated/admin/service/v1";

const visible = ref(false);
const title = ref("");
const data = ref<permissionservicev1_PolicyEvaluationLog>();

const method = computed(() => (data.value?.requestMethod || "").toUpperCase());

const prettyContext = computed(() => {
  const raw = data.value?.evaluationContext;
  if (!raw) return "";
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    // 非 JSON 原文直接回显
    return raw;
  }
});

type JsonTokenType = "key" | "string" | "number" | "boolean" | "null" | "punct" | "plain";

const JSON_TOKEN_CLASS: Record<JsonTokenType, string> = {
  key: "text-sky-600 dark:text-sky-400",
  string: "text-emerald-600 dark:text-emerald-400",
  number: "text-amber-600 dark:text-amber-300",
  boolean: "font-semibold text-purple-600 dark:text-purple-400",
  null: "text-slate-400 italic",
  punct: "text-slate-400 dark:text-slate-500",
  plain: "text-slate-700 dark:text-slate-200",
};

const jsonTokens = computed<Array<{ type: JsonTokenType; text: string }>>(() => {
  const text = prettyContext.value;
  if (!text) return [];
  const regex =
    /("(?:\\.|[^"])*")(\s*:)?|\b(true|false)\b|\b(null)\b|(-?\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b)|([{}\[\],:])/g;
  const tokens: Array<{ type: JsonTokenType; text: string }> = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = regex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ type: "plain", text: text.slice(lastIndex, match.index) });
    }
    if (match[1] !== undefined) {
      if (match[2] !== undefined) {
        tokens.push({ type: "key", text: match[1] });
        tokens.push({ type: "punct", text: match[2] });
      } else {
        tokens.push({ type: "string", text: match[1] });
      }
    } else if (match[3] !== undefined) {
      tokens.push({ type: "boolean", text: match[3] });
    } else if (match[4] !== undefined) {
      tokens.push({ type: "null", text: match[4] });
    } else if (match[5] !== undefined) {
      tokens.push({ type: "number", text: match[5] });
    } else if (match[6] !== undefined) {
      tokens.push({ type: "punct", text: match[6] });
    }
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < text.length) {
    tokens.push({ type: "plain", text: text.slice(lastIndex) });
  }
  return tokens;
});

const SQL_KEYWORDS = new Set([
  "SELECT", "FROM", "WHERE", "AND", "OR", "NOT", "IN", "IS", "NULL", "AS", "ON",
  "JOIN", "INNER", "LEFT", "RIGHT", "FULL", "OUTER", "CROSS", "INSERT", "INTO",
  "VALUES", "UPDATE", "SET", "DELETE", "ORDER", "BY", "GROUP", "HAVING", "LIMIT",
  "OFFSET", "ASC", "DESC", "DISTINCT", "CASE", "WHEN", "THEN", "ELSE", "END",
  "EXISTS", "BETWEEN", "LIKE", "ILIKE", "TRUE", "FALSE", "UNION", "ALL", "WITH",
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
  const raw = data.value?.scopeSql;
  if (!raw) return "";
  return raw
    .trim()
    .replace(/\s+/g, " ")
    .replace(
      /\s+(FROM|WHERE|LEFT JOIN|RIGHT JOIN|INNER JOIN|FULL JOIN|OUTER JOIN|CROSS JOIN|JOIN|ORDER BY|GROUP BY|HAVING|LIMIT|OFFSET|VALUES|SET|UNION ALL|UNION)\b/gi,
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
    if (text === "***") tokens.push({ type: "masked", text });
    else if (text.startsWith('"')) tokens.push({ type: "ident", text });
    else if (text.startsWith("'")) tokens.push({ type: "string", text });
    else if (text.startsWith("$")) tokens.push({ type: "param", text });
    else if (/^\d/.test(text)) tokens.push({ type: "number", text });
    else if (SQL_KEYWORDS.has(text.toUpperCase())) tokens.push({ type: "keyword", text });
    else tokens.push({ type: "plain", text });
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < sql.length) {
    tokens.push({ type: "plain", text: sql.slice(lastIndex) });
  }
  return tokens;
});

const cryptoFields = computed(() => [
  { label: $t("pages.policy_evaluation_log.logHash"), value: data.value?.logHash || "" },
  { label: $t("pages.policy_evaluation_log.signature"), value: data.value?.signature || "" },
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

function open(payload: { row: permissionservicev1_PolicyEvaluationLog }) {
  data.value = payload.row;
  title.value = $t("common.modal.view", {
    moduleName: $t("pages.policy_evaluation_log.moduleName"),
  });
  visible.value = true;
}

defineExpose({ open });
</script>
