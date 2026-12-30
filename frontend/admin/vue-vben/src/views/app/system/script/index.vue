<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h, ref } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import {
  LucideCirclePlay,
  LucideFilePenLine,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';

import { notification, Popover } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  fetchHookPoints,
  fetchListScripts,
  PaginationQuery,
  scriptLanguageList,
  scriptLanguageToColor,
  scriptLanguageToName,
  useDeleteScript,
  useTestRunScript,
  useUpdateScript,
} from '#/api';
import { type scriptservicev1_Script as Script } from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import JsonHighlight from '../task/json-highlight.vue';
import ScriptDrawer from './script-drawer.vue';
import ScriptLogDrawer from './script-log-drawer.vue';

const { mutateAsync: deleteScript } = useDeleteScript();
const { mutateAsync: updateScript } = useUpdateScript();
const { mutateAsync: testRunMutate } = useTestRunScript();

const testRunOpen = ref(false);
const testRunScript = ref<Script>();
const testRunInputRows = ref<Array<{ key: string; value: string }>>([]);
const testRunResult = ref<any>();
const testRunLoading = ref(false);
const hadInvalidJson = ref(false);

const formOptions: VbenFormProps = {
  showCollapseButton: false,
  submitOnEnter: true,
  wrapperClass: 'grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5',
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.script.name'),
      componentProps: {
        placeholder: $t('page.script.namePlaceholder'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'language',
      label: $t('page.script.language'),
      componentProps: {
        options: scriptLanguageList,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'hookPoint',
      label: $t('page.script.hookPoint'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'isEnabled',
      label: $t('page.script.isEnabled'),
      componentProps: {
        options: [
          { label: $t('page.script.enabledTag'), value: true },
          { label: $t('page.script.disabledTag'), value: false },
        ],
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'critical',
      label: $t('page.script.critical'),
      componentProps: {
        options: [
          { label: $t('page.script.critical'), value: true },
          { label: $t('page.script.priorityNormal'), value: false },
        ],
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<Script> = {
  toolbarConfig: {
    custom: true,
    export: true,
    refresh: true,
    zoom: true,
  },
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },
  height: 'auto',
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await fetchListScripts(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
          }),
        );
      },
    },
  },
  columns: [
    { title: $t('page.script.name'), field: 'name', minWidth: 190 },
    {
      title: $t('page.script.language'),
      field: 'language',
      slots: { default: 'language' },
      width: 110,
    },
    {
      title: $t('page.script.hookPoint'),
      field: 'hookPoint',
      slots: { default: 'hookPoint' },
      minWidth: 185,
    },
    {
      title: $t('page.script.priority'),
      field: 'priority',
      align: 'right',
      slots: { default: 'priority' },
      width: 80,
    },
    {
      title: $t('page.script.isEnabled'),
      field: 'isEnabled',
      slots: { default: 'isEnabled' },
      width: 95,
    },
    {
      title: $t('page.script.critical'),
      field: 'critical',
      slots: { default: 'critical' },
      width: 95,
    },
    {
      title: $t('page.script.version'),
      field: 'version',
      align: 'right',
      slots: { default: 'version' },
      width: 75,
    },
    { title: $t('page.script.description'), field: 'description', minWidth: 150 },
    {
      title: $t('ui.table.updatedAt'),
      field: 'updatedAt',
      formatter: 'formatDateTime',
      width: 170,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 240,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListScripts(new PaginationQuery({ paging: { page, pageSize } }));

const hookPointsData = ref<{ languages: string[]; items: any[] }>({
  languages: [],
  items: [],
});

async function handleHookPointsVisible(visible: boolean) {
  if (!visible) return;
  try {
    const res = await fetchHookPoints();
    hookPointsData.value = {
      languages: res?.languages || [],
      items: res?.items || [],
    };
  } catch (error) {
    console.error('获取钩子点列表失败', error);
  }
}

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [LogDrawer, logDrawerApi] = useVbenDrawer({
  connectedComponent: ScriptLogDrawer,
});

const [Drawer, drawerApi] = useVbenDrawer({
  connectedComponent: ScriptDrawer,
  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      gridApi.reload();
    }
  },
});

function handleOpenLogs() {
  logDrawerApi.open();
}

function handleCreate() {
  drawerApi.setData({ create: true });
  drawerApi.open();
}

function handleEdit(row: any) {
  drawerApi.setData({ create: false, row });
  drawerApi.open();
}

async function handleDelete(row: any) {
  try {
    await deleteScript({ ids: [row.id] });
    notification.success({ message: $t('ui.notification.delete_success') });
    await gridApi.reload();
  } catch (error) {
    console.error('Failed to delete script:', error);
    notification.error({ message: $t('ui.notification.delete_failed') });
  }
}

async function handleEnabledChanged(row: any, checked: boolean) {
  try {
    await updateScript({ id: row.id, values: { isEnabled: checked } });
    notification.success({ message: $t('ui.notification.update_success') });
  } catch (error) {
    console.error('Failed to update script enabled state:', error);
    notification.error({ message: $t('ui.notification.update_failed') });
  } finally {
    await gridApi.reload();
  }
}

/* -------- 试运行 -------- */
function openTestRun(row: Script) {
  testRunScript.value = row;
  testRunInputRows.value = [];
  testRunResult.value = undefined;
  hadInvalidJson.value = false;
  contextText.value = '';
  testRunOpen.value = true;
}

function addTestRunInputRow() {
  testRunInputRows.value.push({ key: '', value: '' });
}

function removeTestRunInputRow(index: number) {
  testRunInputRows.value.splice(index, 1);
}

const contextText = ref('');
const hasContextOutput = ref(false);

async function handleTestRun() {
  if (!testRunScript.value?.id) return;

  const input: Record<string, string> = {};
  let invalid = false;
  for (const row of testRunInputRows.value) {
    const key = row.key.trim();
    if (!key) continue;
    input[key] = row.value;
    if (row.value.trim() !== '') {
      try {
        JSON.parse(row.value);
      } catch {
        // 非法 JSON 仅标记提示，仍按原样字符串传给后端
        invalid = true;
      }
    }
  }
  hadInvalidJson.value = invalid;

  testRunLoading.value = true;
  try {
    testRunResult.value = await testRunMutate({ id: testRunScript.value.id, input });
    const context = testRunResult.value?.context || {};
    const entries = Object.entries(context);
    hasContextOutput.value = entries.length > 0;
    contextText.value =
      entries.length === 0
        ? ''
        : JSON.stringify(
            Object.fromEntries(
              entries.map(([k, v]) => {
                try {
                  return [k, JSON.parse(v as string)];
                } catch {
                  // 非 JSON 原文直接回显
                  return [k, v];
                }
              }),
            ),
            null,
            2,
          );
    if (testRunResult.value?.success) {
      await gridApi.reload();
    }
  } catch (error) {
    console.error('脚本试运行失败', error);
    notification.error({ message: $t('page.script.fetchFailed') });
  } finally {
    testRunLoading.value = false;
  }
}

/* 操作列描述符：试运行/编辑/删除三钮全行内，删除 Popconfirm 确认 */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'test-run',
      label: $t('page.script.testRun'),
      icon: h(LucideCirclePlay),
      tooltip: $t('page.script.testRun'),
      onClick: openTestRun,
    },
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.script.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.system.scripts')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="scripts" />
        <Popover
          :title="$t('page.script.hookPointsTitle')"
          trigger="click"
          @open-change="handleHookPointsVisible"
        >
          <template #content>
            <div class="w-[340px]">
              <div class="mb-2.5 flex flex-wrap items-center gap-1.5 text-xs">
                <span class="text-slate-500 dark:text-slate-400">{{ $t('page.script.languages') }}:</span>
                <span v-if="hookPointsData.languages.length === 0" class="text-slate-400">-</span>
                <a-tag
                  v-for="lang in hookPointsData.languages"
                  :key="lang"
                  class="!m-0 font-mono text-[11px]"
                >
                  {{ lang }}
                </a-tag>
              </div>
              <div v-if="hookPointsData.items.length === 0" class="py-2 text-xs text-slate-400">
                {{ $t('page.script.hookPointsEmpty') }}
              </div>
              <div v-else class="max-h-60 space-y-1.5 overflow-auto">
                <div
                  v-for="hp in hookPointsData.items"
                  :key="hp.name"
                  class="flex items-center justify-between gap-2 rounded-md border border-slate-200 bg-slate-50/70 px-2.5 py-1.5 dark:border-[#263349] dark:bg-[#161f30]"
                >
                  <div class="min-w-0">
                    <a-tag color="geekblue" class="!m-0 font-mono text-xs">
                      {{ hp.name }}
                    </a-tag>
                    <div
                      v-if="hp.description"
                      class="mt-0.5 truncate text-[11px] text-slate-500 dark:text-slate-400"
                    >
                      {{ hp.description }}
                    </div>
                  </div>
                  <span class="shrink-0 rounded bg-slate-500/10 px-1.5 py-0.5 text-[11px] text-slate-500 dark:text-slate-300">
                    {{ $t('page.script.hookPointScriptCount', { count: hp.scriptCount ?? 0 }) }}
                  </span>
                </div>
              </div>
            </div>
          </template>
          <a-button class="mr-2">{{ $t('page.script.hookPoints') }}</a-button>
        </Popover>
        <a-button class="mr-2" @click="handleOpenLogs">
          {{ $t('page.script.logTitle') }}
        </a-button>
        <a-button type="primary" class="mr-2 whitespace-nowrap" @click="handleCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </a-button>
      </template>
      <template #language="{ row }">
        <a-tag :color="scriptLanguageToColor(row.language)">
          {{ scriptLanguageToName(row.language) }}
        </a-tag>
      </template>
      <template #hookPoint="{ row }">
        <a-tag v-if="row.hookPoint" color="geekblue" class="!m-0 font-mono text-xs">
          {{ row.hookPoint }}
        </a-tag>
        <a-tag v-else class="!m-0">{{ $t('page.script.unmounted') }}</a-tag>
      </template>
      <template #priority="{ row }">
        <span class="font-mono text-xs tabular-nums">{{ row.priority ?? 0 }}</span>
      </template>
      <template #isEnabled="{ row }">
        <a-switch
          :checked="!!row.isEnabled"
          :checked-children="$t('page.script.enabledTag')"
          :un-checked-children="$t('page.script.disabledTag')"
          @change="(checked: any) => handleEnabledChanged(row, !!checked)"
        />
      </template>
      <template #critical="{ row }">
        <a-tag v-if="row.critical" color="red" class="!m-0">
          {{ $t('page.script.critical') }}
        </a-tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #version="{ row }">
        <span class="font-mono text-xs tabular-nums">{{ row.version ?? 1 }}</span>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
    <LogDrawer />

    <!-- 试运行对话框 -->
    <a-modal
      v-model:open="testRunOpen"
      :title="$t('page.script.testRunTitle', { name: testRunScript?.name ?? '-' })"
      :width="640"
      :mask-closable="false"
    >
      <div
        class="mb-4 flex flex-wrap items-center gap-4 rounded-lg border border-slate-200 bg-slate-50/60 px-3.5 py-2.5 text-xs dark:border-[#263349] dark:bg-[#161f30]/60"
      >
        <div class="flex items-center gap-2">
          <span class="text-slate-500 dark:text-slate-400">{{ $t('page.script.language') }}</span>
          <a-tag
            :color="testRunScript?.language ? scriptLanguageToColor(testRunScript.language) : 'default'"
            class="!m-0 font-mono"
          >
            {{ testRunScript?.language || '-' }}
          </a-tag>
        </div>
        <div class="flex items-center gap-2">
          <span class="text-slate-500 dark:text-slate-400">{{ $t('page.script.hookPoint') }}</span>
          <a-tag
            v-if="testRunScript?.hookPoint"
            color="geekblue"
            class="!m-0 font-mono text-xs"
          >
            {{ testRunScript.hookPoint }}
          </a-tag>
          <a-tag v-else class="!m-0">{{ $t('page.script.unmounted') }}</a-tag>
        </div>
      </div>

      <div class="mb-2 text-xs text-slate-500 dark:text-slate-400">
        {{ $t('page.script.testRunInput') }}
      </div>
      <div
        v-for="(row, index) in testRunInputRows"
        :key="index"
        class="mb-2 flex items-center"
      >
        <a-input-group compact class="!flex w-full">
          <a-input
            v-model:value="row.key"
            class="font-mono text-xs"
            style="width: 180px"
            :placeholder="$t('page.script.testRunInputKey')"
          />
          <a-input
            v-model:value="row.value"
            class="min-w-0 flex-1 font-mono text-xs"
            :placeholder="$t('page.script.testRunInputValue')"
          />
          <a-button danger :icon="h(LucideTrash2)" @click="removeTestRunInputRow(index)" />
        </a-input-group>
      </div>
      <a-button class="mb-4 w-full" type="dashed" @click="addTestRunInputRow">
        <template #icon>
          <LucidePlus />
        </template>
        {{ $t('page.script.testRunAddInput') }}
      </a-button>

      <a-alert
        v-if="hadInvalidJson"
        type="warning"
        show-icon
        :message="$t('page.script.testRunInvalidJson')"
        class="mb-3"
      />

      <template v-if="testRunResult">
        <a-alert
          :type="testRunResult.success ? 'success' : 'error'"
          :message="
            testRunResult.success ? $t('page.script.testRunSuccess') : $t('page.script.testRunFailed')
          "
          show-icon
          class="mb-3"
        >
          <template v-if="!testRunResult.success && testRunResult.error" #description>
            <pre class="m-0 whitespace-pre-wrap font-mono text-xs">{{ testRunResult.error }}</pre>
          </template>
        </a-alert>
        <div class="mb-1.5 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
          <span>{{ $t('page.script.testRunOutput') }}</span>
          <span class="font-mono tabular-nums">
            {{ $t('page.script.testRunDuration') }}: {{ testRunResult.durationMs ?? 0 }}ms
          </span>
        </div>
        <div
          class="max-h-60 overflow-auto rounded-lg border border-slate-200 bg-slate-50/60 p-3 dark:border-[#263349] dark:bg-[#161f30]"
        >
          <span v-if="!hasContextOutput" class="text-xs text-slate-400">
            {{ $t('page.script.testRunNoOutput') }}
          </span>
          <JsonHighlight v-else :value="contextText" />
        </div>
      </template>

      <template #footer>
        <a-button @click="testRunOpen = false">{{ $t('ui.button.cancel') }}</a-button>
        <a-button
          type="primary"
          :disabled="!testRunScript?.id"
          :loading="testRunLoading"
          @click="handleTestRun"
        >
          <template #icon>
            <LucideCirclePlay />
          </template>
          {{ $t('page.script.testRunRun') }}
        </a-button>
      </template>
    </a-modal>
  </Page>
</template>
