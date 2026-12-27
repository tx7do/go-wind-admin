<script lang="ts" setup>
import type { auditservicev1_DataAccessAuditLog } from '#/api';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { formatDateTime } from '@vben/utils';

import { Tag, Typography } from 'ant-design-vue';

import {
  dataAccessAuditLogAccessTypeToColor,
  dataAccessAuditLogAccessTypeToName,
  dataAccessAuditLogCategoryToColor,
  dataAccessAuditLogCategoryToName,
  successToColor,
} from '#/api';
import { $t } from '#/locales';

const row = ref<auditservicev1_DataAccessAuditLog>();

const sensitiveText = computed(() => {
  const s = row.value?.sensitiveLevel;
  if (!s || s === 'SENSITIVE_LEVEL_UNSPECIFIED') return '-';
  return s;
});

const SQL_KEYWORDS = new Set([
  'SELECT', 'FROM', 'WHERE', 'AND', 'OR', 'NOT', 'IN', 'IS', 'NULL', 'AS', 'ON',
  'JOIN', 'INNER', 'LEFT', 'RIGHT', 'FULL', 'OUTER', 'CROSS', 'INSERT', 'INTO',
  'VALUES', 'UPDATE', 'SET', 'DELETE', 'ORDER', 'BY', 'GROUP', 'HAVING', 'LIMIT',
  'OFFSET', 'ASC', 'DESC', 'DISTINCT', 'CASE', 'WHEN', 'THEN', 'ELSE', 'END',
  'COUNT', 'SUM', 'AVG', 'MIN', 'MAX', 'RETURNING', 'EXISTS', 'BETWEEN', 'LIKE',
  'ILIKE', 'TRUE', 'FALSE', 'UNION', 'ALL', 'WITH',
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

const formattedSql = computed(() => {
  const raw = row.value?.sqlText;
  if (!raw) return '';
  return raw
    .trim()
    .replace(/\s+/g, ' ')
    .replace(
      /\s+(FROM|WHERE|LEFT JOIN|RIGHT JOIN|INNER JOIN|FULL JOIN|OUTER JOIN|CROSS JOIN|JOIN|ORDER BY|GROUP BY|HAVING|LIMIT|OFFSET|VALUES|SET|RETURNING|UNION ALL|UNION)\b/gi,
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
    if (text === '***') {
      tokens.push({ type: 'masked', text });
    } else if (text.startsWith('"')) {
      tokens.push({ type: 'ident', text });
    } else if (text.startsWith("'")) {
      tokens.push({ type: 'string', text });
    } else if (text.startsWith('$')) {
      tokens.push({ type: 'param', text });
    } else if (/^\d/.test(text)) {
      tokens.push({ type: 'number', text });
    } else if (SQL_KEYWORDS.has(text.toUpperCase())) {
      tokens.push({ type: 'keyword', text });
    } else {
      tokens.push({ type: 'plain', text });
    }
    lastIndex = regex.lastIndex;
  }
  if (lastIndex < sql.length) {
    tokens.push({ type: 'plain', text: sql.slice(lastIndex) });
  }
  return tokens;
});

const [Drawer, drawerApi] = useVbenDrawer({
  footer: false,
  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      row.value =
        drawerApi.getData<{ row: auditservicev1_DataAccessAuditLog }>()?.row;
    } else {
      row.value = undefined;
    }
  },
});
</script>

<template>
  <Drawer
    class="w-[740px]"
    :title="$t('ui.modal.view', { moduleName: $t('page.dataAccessAuditLog.moduleName') })"
  >
    <div class="flex flex-col gap-4">
      <!-- 顶部访问摘要条 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#263349] dark:bg-[#161f30]/70"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex min-w-0 flex-wrap items-center gap-2">
            <Tag
              v-if="row?.accessType"
              :bordered="false"
              :color="dataAccessAuditLogAccessTypeToColor(row.accessType)"
              class="!m-0"
            >
              {{ dataAccessAuditLogAccessTypeToName(row.accessType) }}
            </Tag>
            <span class="truncate font-mono text-sm font-semibold text-slate-900 dark:text-slate-100">
              {{ row?.tableName || '-' }}
            </span>
            <Tag
              v-if="row?.dataCategory"
              :bordered="false"
              :color="dataAccessAuditLogCategoryToColor(row.dataCategory)"
              class="!m-0"
            >
              {{ dataAccessAuditLogCategoryToName(row.dataCategory) }}
            </Tag>
          </div>

          <div class="flex items-center gap-2">
            <Tag
              v-if="row?.success !== undefined && row?.success !== null"
              :bordered="false"
              :color="successToColor(row.success)"
              class="!m-0"
            >
              {{
                row.success
                  ? $t('enum.successStatus.success')
                  : $t('enum.successStatus.failed')
              }}
            </Tag>
            <span
              v-if="row?.latencyMs != null"
              class="rounded-md border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a3950] dark:bg-[#1a2436] dark:text-slate-200"
            >
              {{ row.latencyMs }} ms
            </span>
          </div>
        </div>

        <div
          class="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400"
        >
          <span>{{ formatDateTime(row?.createdAt ?? '') || '-' }}</span>
          <span>{{ row?.username || '-' }}</span>
          <span v-if="row?.dataSource" class="font-mono">{{ row.dataSource }}</span>
          <span class="font-mono">{{ row?.ipAddress || '-' }}</span>
        </div>
      </div>

      <!-- 基本信息 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.dataAccessAuditLog.sectionBasic') }}
        </div>
        <div class="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.tableName') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.tableName || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.sensitiveLevel') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ sensitiveText }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.affectedRows') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.affectedRows ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.username') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ row?.username || '-' }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.userId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.userId ?? '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.tenantName') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.tenantName || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.dataSource') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.dataSource || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.dbUser') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">{{ row?.dbUser || '-' }}</div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.ipAddress') }}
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
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.dataId') }}
            </div>
            <div class="font-mono text-sm text-slate-800 dark:text-slate-100">
              {{ row?.dataId || '-' }}
            </div>
          </div>
          <div class="col-span-2 min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.businessPurpose') }}
            </div>
            <div class="text-sm text-slate-800 dark:text-slate-100">
              {{ row?.businessPurpose || '-' }}
            </div>
          </div>
        </div>
      </div>

      <!-- SQL 详情 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.dataAccessAuditLog.sectionSql') }}
        </div>
        <div class="mb-1 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
          <span>{{ $t('page.dataAccessAuditLog.sqlText') }}</span>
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

        <div class="mt-4 grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-3">
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.dataMasked') }}
            </div>
            <Tag
              v-if="row?.dataMasked === true"
              :bordered="false"
              color="green"
              class="!m-0"
            >
              {{ $t('page.dataAccessAuditLog.dataMaskedYes') }}
            </Tag>
            <Tag
              v-else-if="row?.dataMasked === false"
              :bordered="false"
              class="!m-0"
            >
              {{ $t('page.dataAccessAuditLog.dataMaskedNo') }}
            </Tag>
            <span v-else class="text-sm text-slate-400">-</span>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.maskingRules') }}
            </div>
            <div class="font-mono text-xs text-slate-700 dark:text-slate-200">
              {{ row?.maskingRules || '-' }}
            </div>
          </div>
          <div class="min-w-0">
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.requestId') }}
            </div>
            <Typography.Text
              v-if="row?.requestId"
              :copyable="{ text: row.requestId }"
              class="!font-mono !text-xs !text-slate-700 dark:!text-slate-200"
            >
              {{ row.requestId }}
            </Typography.Text>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>

        <div class="mt-4">
          <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
            {{ $t('page.dataAccessAuditLog.sqlDigest') }}
          </div>
          <div
            v-if="row?.sqlDigest"
            class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
          >
            <Typography.Text
              :copyable="{ text: row.sqlDigest }"
              class="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
            >
              {{ row.sqlDigest }}
            </Typography.Text>
          </div>
          <div v-else class="text-sm text-slate-400">-</div>
        </div>
      </div>

      <!-- 防篡改与签名 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="mb-3 text-sm font-medium text-slate-800 dark:text-slate-100">
          {{ $t('page.dataAccessAuditLog.sectionOther') }}
        </div>
        <div class="flex flex-col gap-3">
          <div>
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.logHash') }}
            </div>
            <div
              v-if="row?.logHash"
              class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <Typography.Text
                :copyable="{ text: row.logHash }"
                class="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
              >
                {{ row.logHash }}
              </Typography.Text>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
          <div>
            <div class="mb-1 text-xs text-slate-500 dark:text-slate-400">
              {{ $t('page.dataAccessAuditLog.signature') }}
            </div>
            <div
              v-if="row?.signature"
              class="rounded-md border border-slate-200 bg-white px-3 py-2 dark:border-[#2a3950] dark:bg-[#1a2436]"
            >
              <Typography.Text
                :copyable="{ text: row.signature }"
                class="!m-0 !block break-all !font-mono !text-xs !leading-5 !text-slate-700 dark:!text-slate-200"
              >
                {{ row.signature }}
              </Typography.Text>
            </div>
            <div v-else class="text-sm text-slate-400">-</div>
          </div>
        </div>
      </div>
    </div>
  </Drawer>
</template>
