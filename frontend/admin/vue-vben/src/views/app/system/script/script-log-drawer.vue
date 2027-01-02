<script lang="ts" setup>
import { computed, h, onMounted, onUnmounted, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { LucideRefreshCw, LucideTrash2, Search } from '@vben/icons';
import { $t } from '@vben/locales';
import { dateUtil } from '@vben/utils';

import { notification } from 'ant-design-vue';

import { fetchListScriptLogs, usePurgeScriptLogs } from '#/api';
import DetailTable from '#/components/DetailTable.vue';
import type { DetailTableColumn } from '#/components/DetailTable.vue';

const { mutateAsync: purgeLogs } = usePurgeScriptLogs();

const logs = ref<any[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const loading = ref(false);
const filterScriptName = ref('');
const filterTrigger = ref<string | undefined>(undefined);
const filterSuccess = ref<string | undefined>(undefined);

const triggerColorMap: Record<string, string> = {
  hook: 'geekblue',
  task: 'cyan',
  test_run: 'orange',
};

// 表体滚动高度：抽屉全高，扣掉标题/单行搜索栏/表头/分页器的估高
const tableY = ref(480);

function measureTableY() {
  tableY.value = Math.max(window.innerHeight - 230, 240);
}

onMounted(() => {
  measureTableY();
  window.addEventListener('resize', measureTableY);
});

onUnmounted(() => {
  window.removeEventListener('resize', measureTableY);
});

const columns = computed<DetailTableColumn[]>(() => [
  {
    field: 'scriptName',
    slots: { default: 'scriptName' },
    title: $t('page.script.logScriptName'),
    width: 155,
  },
  {
    field: 'language',
    slots: { default: 'language' },
    title: $t('page.script.language'),
    width: 78,
  },
  {
    field: 'triggerType',
    slots: { default: 'triggerType' },
    title: $t('page.script.logTrigger'),
    width: 92,
  },
  {
    field: 'hookPoint',
    slots: { default: 'hookPoint' },
    title: $t('page.script.hookPoint'),
    width: 165,
  },
  {
    field: 'success',
    slots: { default: 'success' },
    title: $t('page.script.logSuccess'),
    width: 85,
  },
  {
    align: 'right',
    field: 'durationMs',
    slots: { default: 'durationMs' },
    title: $t('page.script.testRunDuration'),
    width: 78,
  },
  {
    field: 'error',
    slots: { default: 'error' },
    title: $t('page.script.logError'),
  },
  {
    field: 'createdAt',
    slots: { default: 'createdAt' },
    title: $t('page.script.logCreatedAt'),
    width: 160,
  },
]);

const triggerOptions = [
  { label: 'hook', value: 'hook' },
  { label: 'task', value: 'task' },
  { label: 'test_run', value: 'test_run' },
];

const successOptions = computed(() => [
  { label: $t('page.script.testRunSuccess'), value: 'true' },
  { label: $t('page.script.testRunFailed'), value: 'false' },
]);

function handlePageChange(p: number, s: number) {
  const sizeChanged = s !== pageSize.value;
  page.value = sizeChanged ? 1 : p;
  pageSize.value = s;
  loadLogs();
}

async function loadLogs() {
  loading.value = true;
  try {
    const formValues: Record<string, any> = {};
    if (filterScriptName.value) formValues.scriptName = filterScriptName.value;
    if (filterTrigger.value) formValues.triggerType = filterTrigger.value;
    if (filterSuccess.value) formValues.success = filterSuccess.value;

    const result = await fetchListScriptLogs({
      page: page.value,
      pageSize: pageSize.value,
      orderBy: JSON.stringify(['-created_at']),
      query: JSON.stringify(formValues),
    });
    logs.value = result.items ?? [];
    total.value = Number(result.total ?? 0);
  } catch (error) {
    console.error('加载脚本执行日志失败', error);
    notification.error({ message: $t('page.script.fetchFailed') });
  } finally {
    loading.value = false;
  }
}

function handleSearch() {
  page.value = 1;
  loadLogs();
}

function handleReset() {
  filterScriptName.value = '';
  filterTrigger.value = undefined;
  filterSuccess.value = undefined;
  handleSearch();
}

async function handlePurge() {
  try {
    const before = new Date(Date.now() - 90 * 24 * 3600 * 1000).toISOString();
    const resp = await purgeLogs({ before });
    notification.success({
      message: $t('page.script.logPurgeSuccess', { count: Number(resp?.deleted ?? 0) }),
    });
    await loadLogs();
  } catch (error) {
    console.error('清理脚本执行日志失败', error);
    notification.error({ message: $t('page.script.fetchFailed') });
  }
}

const [Drawer] = useVbenDrawer({
  title: $t('page.script.viewLogTitle'),
  class: 'w-[1180px]',
  footer: false,
  onOpenChange(isOpen) {
    if (isOpen) {
      measureTableY();
      loadLogs();
    }
  },
});
</script>

<template>
  <Drawer>
    <div class="flex h-full min-h-0 flex-col">
      <!-- 单行搜索栏 + 右对齐清理钮 -->
      <div class="mb-3 flex flex-nowrap items-center gap-2">
        <a-input
          v-model:value="filterScriptName"
          :placeholder="$t('page.script.logScriptName')"
          style="width: 200px"
          allow-clear
          @press-enter="handleSearch"
        />
        <a-select
          v-model:value="filterTrigger"
          :options="triggerOptions"
          :placeholder="$t('page.script.logTrigger')"
          style="width: 150px"
          allow-clear
        />
        <a-select
          v-model:value="filterSuccess"
          :options="successOptions"
          :placeholder="$t('page.script.logSuccess')"
          style="width: 150px"
          allow-clear
        />
        <a-button type="primary" :icon="h(Search)" @click="handleSearch">
          {{ $t('ui.button.search') }}
        </a-button>
        <a-button :icon="h(LucideRefreshCw)" @click="handleReset">
          {{ $t('ui.button.reset') }}
        </a-button>
        <div class="ml-auto flex shrink-0 items-center">
          <a-popconfirm
            :cancel-text="$t('ui.button.cancel')"
            :ok-text="$t('ui.button.ok')"
            :title="$t('page.script.logPurgeConfirmDesc')"
            @confirm="handlePurge"
          >
            <a-button danger :icon="h(LucideTrash2)">
              {{ $t('page.script.logPurge') }}
            </a-button>
          </a-popconfirm>
        </div>
      </div>

      <div class="min-h-0 flex-1">
        <DetailTable
          :columns="columns"
          :data="logs"
          :loading="loading"
          :max-height="tableY"
          row-key="id"
        >
          <template #scriptName="{ row }">
            <span class="font-mono text-xs">{{ row.scriptName || '-' }}</span>
          </template>
          <template #language="{ row }">
            <a-tag v-if="row.language" class="!m-0 font-mono text-xs">
              {{ row.language }}
            </a-tag>
            <span v-else class="text-slate-400">-</span>
          </template>
          <template #triggerType="{ row }">
            <a-tag
              v-if="row.triggerType"
              :color="triggerColorMap[row.triggerType] || 'default'"
              class="!m-0 font-mono text-xs"
            >
              {{ row.triggerType }}
            </a-tag>
            <span v-else class="text-slate-400">-</span>
          </template>
          <template #hookPoint="{ row }">
            <span v-if="row.hookPoint" class="font-mono text-xs">{{ row.hookPoint }}</span>
            <span v-else class="text-slate-400">-</span>
          </template>
          <template #success="{ row }">
            <a-tag :color="row.success ? 'success' : 'error'" class="!m-0">
              {{
                row.success
                  ? $t('page.script.testRunSuccess')
                  : $t('page.script.testRunFailed')
              }}
            </a-tag>
          </template>
          <template #durationMs="{ row }">
            <span class="font-mono text-xs tabular-nums">{{ `${row.durationMs ?? 0}ms` }}</span>
          </template>
          <template #error="{ row }">
            <a-tooltip v-if="row.error" :overlay-style="{ maxWidth: '460px' }">
              <template #title>
                <pre class="m-0 max-h-72 overflow-auto whitespace-pre-wrap break-all font-mono text-xs">{{ row.error }}</pre>
              </template>
              <span class="font-mono text-xs" style="color: var(--gowind-danger-text)">
                {{ row.error }}
              </span>
            </a-tooltip>
            <span v-else class="text-slate-400">-</span>
          </template>
          <template #createdAt="{ row }">
            <span class="font-mono text-xs tabular-nums">
              {{ row.createdAt ? dateUtil(row.createdAt).format('YYYY-MM-DD HH:mm:ss') : '-' }}
            </span>
          </template>
        </DetailTable>
        <div class="mt-3 flex justify-end">
          <a-pagination
            :current="page"
            :page-size="pageSize"
            :total="total"
            show-size-changer
            size="small"
            @change="handlePageChange"
          />
        </div>
      </div>
    </div>
  </Drawer>
</template>
