<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @toolbar="handleToolbar"
      @operate="handleOperate"
    >
      <!-- 已注册钩子点概览 -->
      <template #toolbar-before-tools>
        <ElPopover
          placement="bottom-start"
          :width="360"
          trigger="click"
          @show="loadHookPoints"
        >
          <template #reference>
            <ElButton class="mr-2">{{ $t("pages.script.hookPoints") }}</ElButton>
          </template>
          <div>
            <div class="mb-2 text-sm font-medium">{{ $t("pages.script.hookPointsTitle") }}</div>
            <div class="mb-2.5 flex flex-wrap items-center gap-1.5 text-xs">
              <span class="text-slate-500 dark:text-slate-400">{{ $t("pages.script.languages") }}:</span>
              <span v-if="hookPointsData.languages.length === 0" class="text-slate-400">-</span>
              <ElTag
                v-for="lang in hookPointsData.languages"
                :key="lang"
                size="small"
                type="info"
                class="font-mono text-[11px]"
              >
                {{ lang }}
              </ElTag>
            </div>
            <div v-if="hookPointsData.items.length === 0" class="py-2 text-xs text-slate-400">
              {{ $t("pages.script.hookPointsEmpty") }}
            </div>
            <div v-else class="max-h-60 space-y-1.5 overflow-auto">
              <div
                v-for="hp in hookPointsData.items"
                :key="hp.name"
                class="flex items-center justify-between gap-2 rounded-md border border-slate-200 bg-slate-50/70 px-2.5 py-1.5 dark:border-[#263349] dark:bg-[#161f30]"
              >
                <div class="min-w-0">
                  <ElTag size="small" type="primary" effect="plain" class="font-mono text-xs">
                    {{ hp.name }}
                  </ElTag>
                  <div
                    v-if="hp.description"
                    class="mt-0.5 truncate text-[11px] text-slate-500 dark:text-slate-400"
                  >
                    {{ hp.description }}
                  </div>
                </div>
                <span class="shrink-0 rounded bg-slate-500/10 px-1.5 py-0.5 text-[11px] text-slate-500 dark:text-slate-300">
                  {{ $t("pages.script.hookPointScriptCount", { count: hp.scriptCount ?? 0 }) }}
                </span>
              </div>
            </div>
          </div>
        </ElPopover>
      </template>

      <!-- 语言 -->
      <template #language="scope: any">
        <ElTag
          v-if="scope.row.language"
          size="small"
          :type="scriptLanguageToTagType(scope.row.language) as any"
        >
          {{ scriptLanguageToName(scope.row.language) }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 挂载钩子点 -->
      <template #hookPoint="scope: any">
        <ElTag
          v-if="scope.row.hookPoint"
          size="small"
          type="primary"
          effect="plain"
          class="font-mono text-xs"
        >
          {{ scope.row.hookPoint }}
        </ElTag>
        <ElTag v-else size="small" type="info" effect="plain">
          {{ $t("pages.script.unmounted") }}
        </ElTag>
      </template>

      <!-- 优先级 -->
      <template #priority="scope: any">
        <span class="font-mono text-xs tabular-nums">{{ scope.row.priority ?? 0 }}</span>
      </template>

      <!-- 是否启用 -->
      <template #isEnabled="scope: any">
        <ElSwitch
          :model-value="scope.row.isEnabled"
          :loading="!!scope.row.pending"
          @update:model-value="
            (value: string | number | boolean) => handleEnableChanged(scope.row, !!value)
          "
        />
      </template>

      <!-- 关键脚本 -->
      <template #critical="scope: any">
        <ElTag v-if="scope.row.critical" size="small" type="danger">
          {{ $t("pages.script.critical") }}
        </ElTag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 版本号 -->
      <template #version="scope: any">
        <span class="font-mono text-xs tabular-nums">{{ scope.row.version ?? 1 }}</span>
      </template>
    </ProPage>

    <!-- 新增/编辑抽屉 -->
    <ScriptDrawer ref="drawerRef" @success="handleSuccess" />

    <!-- 试运行对话框 -->
    <TestRunDialog ref="testRunRef" @success="handleSuccess" />

    <!-- 执行日志对话框 -->
    <ScriptLogDialog ref="logDialogRef" />
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElButton, ElMessage, ElPopover, ElSwitch, ElTag } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import ScriptDrawer from "./script-drawer.vue";
import ScriptLogDialog from "./script-log-dialog.vue";
import TestRunDialog from "./test-run-dialog.vue";

import {
  fetchHookPoints,
  fetchListScripts,
  scriptLanguageList,
  scriptLanguageToName,
  scriptLanguageToTagType,
  useDeleteScript,
  useUpdateScript,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: deleteScript } = useDeleteScript();
const { mutateAsync: updateScript } = useUpdateScript();

const pageRef = ref();
const drawerRef = ref();
const testRunRef = ref();
const logDialogRef = ref();

const hookPointsData = ref<{ languages: string[]; items: any[] }>({
  languages: [],
  items: [],
});

async function loadHookPoints() {
  try {
    const res = await fetchHookPoints();
    hookPointsData.value = {
      languages: res?.languages || [],
      items: res?.items || [],
    };
  } catch (error) {
    console.error("获取钩子点列表失败", error);
  }
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.script.name"),
        field: "name",
        attrs: { placeholder: $t("pages.script.namePlaceholder"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.script.language"),
        field: "language",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
          filterable: true,
        },
        options: scriptLanguageList.value,
      },
      {
        type: "input",
        label: $t("pages.script.hookPoint"),
        field: "hookPoint",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.script.isEnabled"),
        field: "isEnabled",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
        },
        options: [
          { label: $t("pages.script.enabledTag"), value: true },
          { label: $t("pages.script.disabledTag"), value: false },
        ],
      },
      {
        type: "select",
        label: $t("pages.script.critical"),
        field: "critical",
        attrs: {
          placeholder: $t("common.placeholder.select"),
          clearable: true,
        },
        options: [
          { label: $t("pages.script.critical"), value: true },
          { label: $t("pages.script.priorityNormal"), value: false },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListScripts(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: queryParams,
        })
      );
      return { items: result.items || [], total: Number(result.total || 0) };
    },
    deleteAction: async (ids: string) => {
      // ID 已是字符串：split 得到的就是 string[]，不再 Number() 互转
      await deleteScript({ ids: ids.split(",") });
    },
    toolbar: [
      {
        name: "logs",
        label: $t("pages.script.logTitle"),
        attrs: { type: "default" },
      } as ToolsButton,
    ],
    toolbarRight: [
      {
        name: "add",
        label: $t("common.button.add"),
        attrs: { type: "primary", icon: "Plus" },
      } as ToolsButton,
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      { prop: "name", label: $t("pages.script.name"), minWidth: 200, showOverflowTooltip: true },
      {
        prop: "language",
        label: $t("pages.script.language"),
        width: 110,
        slotName: "language",
      },
      {
        prop: "hookPoint",
        label: $t("pages.script.hookPoint"),
        minWidth: 180,
        slotName: "hookPoint",
      },
      {
        prop: "priority",
        label: $t("pages.script.priority"),
        width: 80,
        align: "right",
        slotName: "priority",
      },
      {
        prop: "isEnabled",
        label: $t("pages.script.isEnabled"),
        width: 90,
        slotName: "isEnabled",
      },
      {
        prop: "critical",
        label: $t("pages.script.critical"),
        width: 90,
        slotName: "critical",
      },
      {
        prop: "version",
        label: $t("pages.script.version"),
        width: 75,
        align: "right",
        slotName: "version",
      },
      {
        prop: "description",
        label: $t("pages.script.description"),
        minWidth: 160,
        showOverflowTooltip: true,
      },
      {
        prop: "updatedAt",
        label: $t("pages.script.updatedAt"),
        minWidth: 165,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        // 试运行+编辑+删除 实测需 171px，170 贴边只差 1px
        width: 180,
        cellType: "tool",
        buttons: [
          {
            name: "testRun",
            label: $t("pages.script.testRun"),
            icon: "lucide:play",
            attrs: { type: "success" },
          },
          { name: "edit", label: $t("common.button.edit"), icon: "lucide:pen-line" },
          {
            name: "delete",
            label: $t("common.button.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" },
          },
        ],
      },
    ],
  },
}));

function handleAdd() {
  drawerRef.value?.open();
}

function handleEdit(row: any) {
  drawerRef.value?.open(row);
}

function handleToolbar(name: string) {
  if (name === "logs") {
    logDialogRef.value?.open();
  }
}

function handleOperate(data: { name: string; row: any }) {
  const { name, row } = data;
  if (name === "testRun") {
    testRunRef.value?.open(row);
  }
}

async function handleEnableChanged(row: any, checked: boolean) {
  row.pending = true;
  // 与任务管理同款策略：Switch 单向绑定服务器值，结果由 refresh() 重载决定
  try {
    await updateScript({ id: row.id, values: { isEnabled: checked } });
    ElMessage.success($t("common.notification.update_status_success"));
  } catch (error) {
    console.error("更新脚本启用状态失败", error);
    ElMessage.error($t("common.notification.update_status_failed"));
  } finally {
    row.pending = false;
    pageRef.value?.refresh();
  }
}

function handleSuccess() {
  pageRef.value?.refresh();
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}
</style>
