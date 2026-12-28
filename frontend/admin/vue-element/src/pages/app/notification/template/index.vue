<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @operate="handleOperate"
    >
      <!-- 编码：冷藏青等宽药丸 + 复制按钮 -->
      <template #code="scope: any">
        <span
          v-if="scope.row.code"
          class="inline-flex max-w-[165px] items-center gap-1 rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:text-slate-200"
        >
          <span class="truncate" :title="scope.row.code">{{ scope.row.code }}</span>
          <button
            type="button"
            class="inline-flex shrink-0 cursor-pointer items-center border-0 bg-transparent p-0 text-slate-400 transition-colors hover:text-slate-600 dark:hover:text-slate-200"
            :title="t('common.button.copy')"
            @click.stop="handleCopyCode(scope.row.code)"
          >
            <ElIcon :size="12"><CopyDocument /></ElIcon>
          </button>
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 标题模板：零 XSS {{var}} 蓝色等宽药丸高亮 -->
      <template #titleTemplate="scope: any">
        <span
          v-if="scope.row.titleTemplate"
          class="block truncate text-xs"
          :title="scope.row.titleTemplate"
        >
          <template v-for="(part, idx) in splitTemplateVars(scope.row.titleTemplate)" :key="idx">
            <span
              v-if="part.isVar"
              class="mx-0.5 inline-block rounded bg-blue-500/15 px-1 py-0 font-mono text-[11px] leading-[18px] text-blue-600 dark:text-blue-300"
            >{{ part.text }}</span>
            <span v-else>{{ part.text }}</span>
          </template>
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 正文模板：零 XSS {{var}} 蓝色等宽药丸高亮 -->
      <template #contentTemplate="scope: any">
        <span
          v-if="scope.row.contentTemplate"
          class="block truncate text-xs"
          :title="scope.row.contentTemplate"
        >
          <template v-for="(part, idx) in splitTemplateVars(scope.row.contentTemplate)" :key="idx">
            <span
              v-if="part.isVar"
              class="mx-0.5 inline-block rounded bg-blue-500/15 px-1 py-0 font-mono text-[11px] leading-[18px] text-blue-600 dark:text-blue-300"
            >{{ part.text }}</span>
            <span v-else>{{ part.text }}</span>
          </template>
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 启用：停用不是删除，发送方引用它会直接报错 -->
      <template #isEnabled="scope: any">
        <ElTag v-if="scope.row.isEnabled" size="small" round type="success">
          {{ t("pages.notification_template.enabledOn") }}
        </ElTag>
        <ElTag v-else size="small" round>
          {{ t("pages.notification_template.enabledOff") }}
        </ElTag>
      </template>

      <!-- 更新时间：等宽 tabular-nums，空值为弱化 - -->
      <template #updatedAt="scope: any">
        <span v-if="scope.row.updatedAt" class="font-mono text-xs tabular-nums">
          {{ scope.row.updatedAt }}
        </span>
        <span v-else class="text-slate-400">-</span>
      </template>
    </ProPage>

    <!-- 创建/编辑抽屉 -->
    <NotificationTemplateDrawer ref="drawerRef" @success="handleSuccess" />

    <!-- 试渲染：变量集 JSON → 服务端渲染，结果就地展示（看到的字节即发送字节） -->
    <ElDialog
      v-model="renderVisible"
      :title="t('pages.notification_template.renderTitle', { name: renderTarget?.name ?? '' })"
      width="580px"
      align-center
      append-to-body
      :close-on-click-modal="false"
      @closed="renderTarget = undefined; renderResult = undefined"
    >
      <div v-if="renderVars.length > 0" class="mb-3 flex flex-wrap items-center gap-1.5">
        <span
          v-for="v in renderVars"
          :key="v"
          class="rounded bg-blue-500/15 px-1.5 py-0.5 font-mono text-[11px] text-blue-600 dark:text-blue-300"
        >
          {{ `\{\{${v}\}\}` }}
        </span>
      </div>

      <ElForm label-position="top">
        <ElFormItem :label="t('pages.notification_template.varsJson')" class="mb-2">
          <ElInput
            v-model="varsJson"
            type="textarea"
            :autosize="{ minRows: 4, maxRows: 10 }"
            resize="none"
            class="font-mono text-xs"
            :placeholder="t('pages.notification_template.varsJsonPlaceholder')"
          />
          <div class="mt-1 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
            {{ t("pages.notification_template.varsJsonHint") }}
          </div>
        </ElFormItem>
      </ElForm>

      <!-- 实时零 XSS JSON 语法高亮预览 -->
      <div
        v-if="varsJson.trim()"
        class="mb-2 rounded-lg border border-slate-200 bg-slate-50/70 p-2.5 dark:border-[#243247] dark:bg-[#0f172a]/70"
      >
        <pre
          class="m-0 max-h-40 overflow-auto whitespace-pre-wrap break-all font-mono text-xs leading-relaxed"
        ><span
            v-for="(tok, idx) in highlightedVarsTokens"
            :key="idx"
            :class="JSON_TOKEN_CLASS[tok.type]"
          >{{ tok.text }}</span></pre>
      </div>

      <!-- 渲染结果：冷藏青卡片 -->
      <div
        v-if="renderResult"
        class="mt-3 rounded-lg border border-slate-200 bg-slate-50/70 p-3 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div class="mb-2">
          <div class="mb-0.5 text-xs text-slate-500 dark:text-slate-400">
            {{ t("pages.notification_template.renderedTitle") }}
          </div>
          <div class="text-sm font-medium">{{ renderResult.title }}</div>
        </div>
        <div>
          <div class="mb-0.5 text-xs text-slate-500 dark:text-slate-400">
            {{ t("pages.notification_template.renderedContent") }}
          </div>
          <pre
            class="m-0 max-h-60 overflow-auto whitespace-pre-wrap rounded border border-slate-200/70 bg-white/60 p-2 text-xs dark:border-[#243247] dark:bg-[#0b1220]"
          >{{ renderResult.content ?? "" }}</pre>
        </div>
      </div>

      <template #footer>
        <ElButton @click="renderVisible = false">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="rendering" @click="handleRender">
          {{ t("pages.notification_template.renderSubmit") }}
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import {
  ElButton,
  ElDialog,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElMessage,
  ElMessageBox,
  ElTag,
} from "element-plus";
import { CopyDocument } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig, ToolsButton } from "@/components/Pro/ProPage/types";
import NotificationTemplateDrawer from "./notification-template-drawer.vue";
import {
  JSON_TOKEN_CLASS,
  formatMaybeJson,
  tokenizeJson,
} from "@/pages/app/system/task/task-format";
import type { notificationservicev1_NotificationTemplate as NotificationTemplate } from "@/api/generated/admin/service/v1";
import {
  fetchListNotificationTemplates,
  useDeleteNotificationTemplate,
  useRenderNotificationTemplate,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { useI18n } from "@go-wind/admin-element";

const { t } = useI18n();

const pageRef = ref();
const drawerRef = ref();

const { mutateAsync: deleteTemplate } = useDeleteNotificationTemplate();
const { mutateAsync: renderTemplate } = useRenderNotificationTemplate();

/** 从标题+正文模板中提取去重后的 {{var}} 变量名 */
function extractTemplateVars(...texts: (string | undefined)[]): string[] {
  const seen = new Set<string>();
  const vars: string[] = [];
  for (const text of texts) {
    if (!text) continue;
    const matches = text.matchAll(/\{\{\s*([^}\s]+)\s*\}\}/g);
    for (const m of matches) {
      const name = m[1];
      if (name && !seen.has(name)) {
        seen.add(name);
        vars.push(name);
      }
    }
  }
  return vars;
}

/** 零 XSS 模板变量拆词：区分普通文本与 {{var}} 占位符 */
function splitTemplateVars(text: string): Array<{ text: string; isVar: boolean }> {
  return text.split(/(\{\{[^}]+\}\})/g).map((part) => ({
    text: part,
    isVar: part.startsWith("{{") && part.endsWith("}}"),
  }));
}

async function handleCopyCode(code: string) {
  try {
    await navigator.clipboard.writeText(code);
    ElMessage.success(t("common.notification.copy_success"));
  } catch (error) {
    console.error("copy template code failed", error);
    ElMessage.error(t("common.notification.operation_failed"));
  }
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: t("pages.notification_template.name"),
        field: "name",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: t("pages.notification_template.code"),
        field: "code",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "input",
        label: t("pages.notification_template.titleTemplate"),
        field: "titleTemplate",
        attrs: { placeholder: t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: t("pages.notification_template.isEnabled"),
        field: "isEnabled",
        attrs: { placeholder: t("common.placeholder.select"), clearable: true },
        options: [
          { label: t("pages.notification_template.enabledOn"), value: true },
          { label: t("pages.notification_template.enabledOff"), value: false },
        ],
      },
    ],
  },
  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListNotificationTemplates(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: {
            name: queryParams.name,
            code: queryParams.code,
            titleTemplate: queryParams.titleTemplate,
            isEnabled: queryParams.isEnabled,
          },
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: t("common.button.add"),
        attrs: { type: "primary", plain: false, icon: "Plus" },
      } as ToolsButton,
    ],
    defaultToolbar: ["refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    emptyActionText: "common.button.add",
    columns: [
      {
        prop: "name",
        label: t("pages.notification_template.name"),
        minWidth: 150,
      },
      {
        prop: "code",
        label: t("pages.notification_template.code"),
        width: 190,
        slotName: "code",
      },
      {
        prop: "titleTemplate",
        label: t("pages.notification_template.titleTemplate"),
        minWidth: 240,
        slotName: "titleTemplate",
      },
      {
        prop: "contentTemplate",
        label: t("pages.notification_template.contentTemplate"),
        minWidth: 280,
        slotName: "contentTemplate",
      },
      {
        prop: "isEnabled",
        label: t("pages.notification_template.isEnabled"),
        width: 90,
        slotName: "isEnabled",
      },
      {
        prop: "updatedAt",
        label: t("pages.notification_template.updatedAt"),
        width: 170,
        slotName: "updatedAt",
      },
      {
        prop: "action",
        label: t("common.table.action"),
        fixed: "right",
        width: 250,
        cellType: "tool",
        buttons: [
          {
            name: "edit",
            label: t("pages.notification_template.shortEdit"),
            icon: "lucide:pen-line",
          },
          { name: "render", label: t("pages.notification_template.render"), icon: "lucide:eye" },
          // 删除按钮刻意不叫 "delete"：正在被引用的模板删掉后发送方直接报错，后果必须说清
          {
            name: "remove",
            label: t("common.button.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" },
          },
        ],
      },
    ],
  },
}));

function handleAdd() {
  drawerRef.value?.open({ create: true });
}

function handleEdit(row: NotificationTemplate) {
  drawerRef.value?.open({ create: false, row });
}

function handleSuccess() {
  pageRef.value?.refresh();
}

async function handleOperate(data: { name: string; row: NotificationTemplate }) {
  if (data.name === "render") {
    renderTarget.value = data.row;
    const vars = extractTemplateVars(data.row.titleTemplate, data.row.contentTemplate);
    varsJson.value = vars.length
      ? JSON.stringify(Object.fromEntries(vars.map((k) => [k, ""])), null, 2)
      : "{}";
    renderResult.value = undefined;
    renderVisible.value = true;
    return;
  }
  if (data.name !== "remove") return;

  const row = data.row;
  if (!row.id) return;

  try {
    await ElMessageBox.confirm(
      t("pages.notification_template.deleteConfirm"),
      t("common.title.confirm"),
      {
        confirmButtonText: t("common.button.confirm"),
        cancelButtonText: t("common.button.cancel"),
        type: "warning",
        lockScroll: false,
      }
    );
  } catch (error) {
    // 取消是 ElMessageBox 的 reject("cancel")，属正常路径；其余形态（API 误用等）留痕
    if (error !== "cancel" && error !== "close") {
      console.error("delete confirm dialog rejected unexpectedly", error);
    }
    return;
  }

  try {
    await deleteTemplate({ id: row.id });
    ElMessage.success(t("pages.notification_template.deleteSuccess"));
    pageRef.value?.refresh();
  } catch (error: any) {
    // 用户看到的那句翻译不含服务端原因，原始错误必须留在控制台
    console.error("delete notification template failed", error);
    ElMessage.error(error?.message || t("pages.notification_template.deleteFailed"));
  }
}

// === 试渲染 ===
const renderVisible = ref(false);
const rendering = ref(false);
const renderTarget = ref<NotificationTemplate>();
const varsJson = ref("");
const renderResult = ref<{ title: string; content: string }>();

const renderVars = computed(() =>
  renderTarget.value
    ? extractTemplateVars(renderTarget.value.titleTemplate, renderTarget.value.contentTemplate)
    : []
);

const highlightedVarsTokens = computed(() => tokenizeJson(formatMaybeJson(varsJson.value)));

async function handleRender() {
  if (!renderTarget.value?.id) return;

  let variables: Record<string, string> = {};
  const raw = (varsJson.value || "").trim();
  if (raw) {
    try {
      variables = JSON.parse(raw);
    } catch (error: any) {
      console.error("parse template vars json failed", error);
      ElMessage.error(t("pages.notification_template.varsJsonInvalid"));
      return;
    }
  }

  rendering.value = true;
  try {
    // 自定义 RPC（body:"*"）收**扁平**请求体：包一层 { data } 会被 protojson
    // 当未知字段丢掉，接口照样 200、字段全为空
    const resp = await renderTemplate({ id: renderTarget.value.id, variables });
    // 结果就地展示，弹窗保持打开，用户看完手动关闭
    renderResult.value = { title: resp.title ?? "", content: resp.content ?? "" };
  } catch (error: any) {
    console.error("render notification template failed", error);
    ElMessage.error(error?.message || t("pages.notification_template.renderFailed"));
  } finally {
    rendering.value = false;
  }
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
