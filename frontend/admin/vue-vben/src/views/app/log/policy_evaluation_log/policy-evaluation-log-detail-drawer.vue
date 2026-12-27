<script lang="ts" setup>
import type { permissionservicev1_PolicyEvaluationLog } from '#/api';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { formatDateTime } from '@vben/utils';

import { Tag, Typography } from 'ant-design-vue';

import { $t } from '#/locales';

const METHOD_COLOR_MAP: Record<string, string> = {
  DELETE: 'red',
  GET: 'blue',
  PATCH: 'gold',
  POST: 'green',
  PUT: 'orange',
};

const SQL_KEYWORDS = new Set([
  'SELECT', 'FROM', 'WHERE', 'AND', 'OR', 'NOT', 'IN', 'IS', 'NULL', 'AS', 'ON',
  'JOIN', 'INNER', 'LEFT', 'RIGHT', 'FULL', 'OUTER', 'CROSS', 'INSERT', 'INTO',
  'VALUES', 'UPDATE', 'SET', 'DELETE', 'ORDER', 'BY', 'GROUP', 'HAVING', 'LIMIT',
  'OFFSET', 'ASC', 'DESC', 'DISTINCT', 'CASE', 'WHEN', 'THEN', 'ELSE', 'END',
  'EXISTS', 'BETWEEN', 'LIKE', 'ILIKE', 'TRUE', 'FALSE', 'UNION', 'ALL', 'WITH',
]);

type SqlTokenType = 'ident' | 'keyword' | 'masked' | 'number' | 'param' | 'plain' | 'string';

const SQL_TOKEN_CLASS: Record<SqlTokenType, string> = {
  keyword: 'font-semibold text-blue-600 dark:text-sky-400',
  ident: 'text-slate-700 dark:text-slate-200',
  string: 'text-emerald-600 dark:text-emerald-400',
  param: 'font-semibold text-amber-600 dark:text-amber-400',
  number: 'text-amber-600 dark:text-amber-300',
  masked: 'rounded bg-rose-500/15 px-1 font-semibold text-rose-600 dark:text-rose-400',
  plain: 'text-slate-600 dark:text-slate-300',
};

const row = ref<permissionservicev1_PolicyEvaluationLog>();

const method = computed(() => (row.value?.requestMethod || '').toUpperCase());

const prettyContext = computed(() => {
  const raw = row.value?.evaluationContext;
  if (!raw) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    // 非 JSON 原文直接回显
    return raw;
  }
});

type JsonTokenType = 'boolean' | 'key' | 'null' | 'number' | 'plain' | 'punct' | 'string';

const JSON_TOKEN_CLASS: Record<JsonTokenType, string> = {
  key: 'text-sky-600 dark:text-sky-400',
  string: 'text-emerald-600 dark:text-emerald-400',
  number: 'text-amber-600 dark:text-amber-300',
  boolean: 'font-semibold text-purple-600 dark:text-purple-400',
  null: 'text-slate-400 italic',
  punct: 'text-slate-400 dark:text-slate-500',
  plain: 'text-slate-700 dark:text-slate-200',
};

const jsonTokens = computed<Array<{ text: string; type: JsonTokenType }>>(() => {
  const text = prettyContext.value;
  if (!text) return [];
  const regex =
    /("(?:\\.|[^"])*")(\s*:)?|\b(true|false)\b|\b(null)\b|(-?\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b)|([{}\[\],:])/g;
  const tokens: Array<{ text: string; type: JsonTokenType }> = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = regex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ type: 'plain', text: text.slice(lastIndex, match.index) });
    }
    if (match[1] !== undefined) {
      if (match[2] !== undefined) {
        tokens.push({ type: 'key', text: match[1] });
        tokens.push({ type: 'punct', text: match[2] });
      } else {
        tokens.push({ type: 'string', text: match[1] });
      }
    } else if (match[3] !== undefined) {
      tokens.push({ type: 'boolean', text: match[3] });
    } else if (match[4] !== undefined) {
      tokens.push({ type: 'null', text: match[4] });
    } else if (match[5] !== undefined) {
      tokens.push({ type: 'number', text: match[5] });
    } else if (match[6] !== undefined) {
      tokens.push({ type: 'punct', text: match[6] });
    }
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < text.length) {
    tokens.push({ type: 'plain', text: text.slice(lastIndex) });
  }
  return tokens;
});

const formattedSql = computed(() => {
  const raw = row.value?.scopeSql;
  if (!raw) return '';
  return raw
    .trim()
    .replace(/\s+/g, ' ')
    .replace(
      /\s+(FROM|WHERE|LEFT JOIN|RIGHT JOIN|INNER JOIN|FULL JOIN|OUTER JOIN|CROSS JOIN|JOIN|ORDER BY|GROUP BY|HAVING|LIMIT|OFFSET|VALUES|SET|UNION ALL|UNION)\b/gi,
      '\n$1',
    )
    .replace(/\s+(AND|OR)\b/gi, '\n  $1');
});

const sqlTokens = computed<Array<{ text: string; type: SqlTokenType }>>(() => {
  const sql = formattedSql.value;
  if (!sql) return [];
  const regex = /(\*\*\*|"(?:\\.|[^"])*"|'(?:\\.|[^'])*'|\$\d+|\b\d+(?:\.\d+)?\b|\b[A-Za-z_][A-Za-z0-9_]*\b)/g;
  const tokens: Array<{ text: string; type: SqlTokenType }> = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  while ((match = regex.exec(sql)) !== null) {
    if (match.index > lastIndex) {
      tokens.push({ type: 'plain', text: sql.slice(lastIndex, match.index) });
    }
    const text = match[0];
    if (text === '***') tokens.push({ type: 'masked', text });
    else if (text.startsWith('"')) tokens.push({ type: 'ident', text });
    else if (text.startsWith("'")) tokens.push({ type: 'string', text });
    else if (text.startsWith('$')) tokens.push({ type: 'param', text });
    else if (/^\d/.test(text)) tokens.push({ type: 'number', text });
    else if (SQL_KEYWORDS.has(text.toUpperCase())) tokens.push({ type: 'keyword', text });
    else tokens.push({ type: 'plain', text });
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < sql.length) {
    tokens.push({ type: 'plain', text: sql.slice(lastIndex) });
  }
  return tokens;
});

const cryptoFields = computed(() => [
  { label: $t('page.policyEvaluationLog.logHash'), value: row.value?.logHash || '' },
  { label: $t('page.policyEvaluationLog.signature'), value: row.value?.signature || '' },
]);

const [Drawer, drawerApi] = useVbenDrawer({
  footer: false,
  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      row.value =
        drawerApi.getData<{ row: permissionservicev1_PolicyEvaluationLog }>()?.row;
    } else {
      row.value = undefined;
    }
  },
});
</script>

<template>
  <Drawer
    class="w-[740px]"
    :title="$t('ui.modal.view', { moduleName: $t('page.policyEvaluationLog.moduleName') })"
  >
    <div class="flex flex-col gap-4">
      <!-- 顶部评估摘要条 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex min-w-0 items-center gap-2">
            <Tag
              v-if="method"
              :bordered="false"
              :color="METHOD_COLOR_MAP[method] || 'default'"
              class="!m-0 shrink-0 !font-mono !text-xs !font-semibold"
            >
              {{ method }}
            </Tag>
            <span class="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ row?.requestPath || '-' }}
            </span>
          </div>

          <Tag
            v-if="row?.result !== undefined && row?.result !== null"
            :bordered="false"
            :color="row.result ? 'success' : 'error'"
            class="!m-0"
          >
            {{
              row.result
                ? $t('page.policyEvaluationLog.resultPass')
                : $t('page.policyEvaluationLog.resultDenied')
            }}
          </Tag>
        </div>

        <div
          class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400"
        >
          <span>{{ formatDateTime(row?.createdAt ?? '') || '-' }}</span>
          <span class="font-mono">
            {{ $t('page.policyEvaluationLog.userId') }}: {{ row?.userId ?? '-' }}
          </span>
          <span class="font-mono">{{ row?.ipAddress || '-' }}</span>
          <span class="font-mono">
            {{ $t('page.policyEvaluationLog.tenantId') }}: {{ row?.tenantId ?? '-' }}
          </span>
        </div>
      </div>

      <!-- 基本信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.policyEvaluationLog.sectionBasic') }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.policyEvaluationLog.permissionId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.permissionId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.policyEvaluationLog.policyId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.policyId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.policyEvaluationLog.membershipId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.membershipId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.policyEvaluationLog.userId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.userId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.policyEvaluationLog.tenantId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.tenantId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.policyEvaluationLog.ipAddress') }}
            </div>
            <Typography.Text
              v-if="row?.ipAddress"
              :copyable="{ text: row.ipAddress }"
              class="!font-mono !text-sm !text-slate-800 dark:!text-slate-100"
            >
              {{ row.ipAddress }}
            </Typography.Text>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
        <div class="mt-4">
          <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{{ $t('page.policyEvaluationLog.traceId') }}</span>
            <Typography.Text
              v-if="row?.traceId"
              :copyable="{ text: row.traceId }"
              class="!m-0 !text-xs !text-slate-400"
            />
          </div>
          <div
            v-if="row?.traceId"
            class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
          >
            <span class="break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200">
              {{ row.traceId }}
            </span>
          </div>
          <div v-else class="text-sm text-slate-400">-</div>
        </div>
      </div>

      <!-- 评估详情 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.policyEvaluationLog.evaluationContext') }}
        </div>
        <div class="flex flex-col gap-3">
          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t('page.policyEvaluationLog.evaluationContext') }}</span>
              <Typography.Text
                v-if="prettyContext"
                :copyable="{ text: prettyContext }"
                class="!m-0 !text-xs !text-slate-400"
              />
            </div>
            <div
              v-if="jsonTokens.length > 0"
              class="max-h-60 overflow-auto rounded-md border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]"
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
              <span>{{ $t('page.policyEvaluationLog.effectDetails') }}</span>
              <Typography.Text
                v-if="row?.effectDetails"
                :copyable="{ text: row.effectDetails }"
                class="!m-0 !text-xs !text-slate-400"
              />
            </div>
            <div
              v-if="row?.effectDetails"
              class="max-h-60 overflow-auto rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <pre
                class="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200"
              >{{ row.effectDetails }}</pre>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>

          <div>
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ $t('page.policyEvaluationLog.scopeSql') }}</span>
              <Typography.Text
                v-if="formattedSql"
                :copyable="{ text: formattedSql }"
                class="!m-0 !text-xs !text-slate-400"
              />
            </div>
            <div
              v-if="sqlTokens.length > 0"
              class="max-h-60 overflow-auto rounded-md border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]"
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
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.policyEvaluationLog.sectionOther') }}
        </div>
        <div class="flex flex-col gap-3">
          <div v-for="item in cryptoFields" :key="item.label">
            <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
              <span>{{ item.label }}</span>
              <Typography.Text
                v-if="item.value"
                :copyable="{ text: item.value }"
                class="!m-0 !text-xs !text-slate-400"
              />
            </div>
            <div
              v-if="item.value"
              class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <span class="break-all font-mono text-xs leading-5 text-slate-700 dark:text-slate-200">
                {{ item.value }}
              </span>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>
    </div>
  </Drawer>
</template>
