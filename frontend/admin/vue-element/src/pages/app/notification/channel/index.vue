<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @operate="handleOperate"
    >
      <!-- 渠道类型：按 row.type 渲染，不写死成邮件 -->
      <template #type="scope: any">
        <ElTag
          v-if="scope.row.type"
          size="small"
          :type="typeTagType(scope.row.type)"
          :class="typeTagClass(scope.row.type)"
        >
          {{ typeLabel(scope.row.type) }}
        </ElTag>
        <span v-else class="text-muted">-</span>
      </template>

      <!-- 配置摘要：严格按 row.type 渲染，避免把 SMTP 字段泄漏到 WEBHOOK/EXT 行 -->
      <template #configSummary="scope: any">
        <div v-if="scope.row.type === 'EMAIL'" class="summary-col">
          <div class="summary-row">
            <span class="summary-mono">
              {{ emailEndpoint(scope.row) || "-" }}
            </span>
            <ElTag v-if="scope.row.smtpTls" size="small" effect="plain" class="summary-tag">
              {{ tlsLabel(scope.row.smtpTls) }}
            </ElTag>
          </div>
          <span v-if="scope.row.smtpFrom" class="summary-sub">
            {{ scope.row.smtpFrom }}
          </span>
        </div>

        <div v-else-if="scope.row.type === 'WEBHOOK'" class="summary-row">
          <template v-if="scope.row.webhookUrl">
            <ElTooltip :content="scope.row.webhookUrl" placement="top">
              <span class="summary-mono summary-url">{{ scope.row.webhookUrl }}</span>
            </ElTooltip>
            <ElButton
              link
              type="primary"
              size="small"
              class="copy-btn"
              :icon="CopyDocument"
              @click.stop="copyText(scope.row.webhookUrl)"
            />
          </template>
          <span v-else class="text-muted">-</span>
          <ElTag
            v-if="signStyleLabelOf(scope.row)"
            size="small"
            effect="plain"
            class="summary-tag"
          >
            {{ signStyleLabelOf(scope.row) }}
          </ElTag>
        </div>

        <div v-else-if="scope.row.type === 'SMS'" class="summary-row">
          <ElTag
            v-if="smsProviderLabelOf(scope.row)"
            size="small"
            effect="plain"
            class="summary-tag"
          >
            {{ smsProviderLabelOf(scope.row) }}
          </ElTag>
          <span class="summary-text">
            {{ scope.row.smsSignName || "-" }}
          </span>
        </div>

        <template v-else-if="isExtType(scope.row.type)">
          <ElTooltip
            v-if="extSummaryPreview(scope.row)"
            :content="extSummaryPreview(scope.row)"
            placement="top"
          >
            <span class="summary-mono summary-sub">
              {{ extSummaryPreview(scope.row) }}
            </span>
          </ElTooltip>
          <span v-else class="text-muted">-</span>
        </template>

        <span v-else class="text-muted">-</span>
      </template>

      <!-- 凭证状态：按 row.type 取对应的布尔标记，读侧永不回显密钥 -->
      <template #credential="scope: any">
        <template v-if="scope.row.type === 'EMAIL'">
          <ElTag v-if="scope.row.hasPassword" type="success" size="small">
            {{ t("pages.notification_channel.passwordSet") }}
          </ElTag>
          <ElTag v-else size="small">{{ t("pages.notification_channel.passwordNotSet") }}</ElTag>
        </template>
        <template v-else-if="scope.row.type === 'WEBHOOK'">
          <ElTag v-if="scope.row.hasWebhookSecret" type="success" size="small">
            {{ t("pages.notification_channel.passwordSet") }}
          </ElTag>
          <ElTag v-else size="small">{{ t("pages.notification_channel.passwordNotSet") }}</ElTag>
        </template>
        <template v-else-if="scope.row.type === 'SMS'">
          <ElTag v-if="scope.row.hasSmsAccessSecret" type="success" size="small">
            {{ t("pages.notification_channel.passwordSet") }}
          </ElTag>
          <ElTag v-else size="small">{{ t("pages.notification_channel.passwordNotSet") }}</ElTag>
        </template>
        <span v-else class="text-muted">-</span>
      </template>

      <!-- 启用状态 -->
      <template #enabled="scope: any">
        <ElTag v-if="scope.row.enabled" type="success" size="small">
          {{ t("pages.notification_channel.enabledOn") }}
        </ElTag>
        <ElTag v-else size="small">{{ t("pages.notification_channel.enabledOff") }}</ElTag>
      </template>
    </ProPage>

    <!-- 创建/编辑抽屉 -->
    <NotificationChannelDrawer ref="drawerRef" @success="handleSuccess" />

    <!-- 测试发送对话框 -->
    <ElDialog
      v-model="testVisible"
      :title="testDialogTitle"
      width="480px"
      align-center
      append-to-body
      :close-on-click-modal="false"
      @closed="testTarget = undefined"
    >
      <ElForm ref="testFormRef" :model="testForm" :rules="testRules" label-position="top">
        <ElFormItem :label="testFieldLabel" prop="recipient">
          <ElInput
            v-model="testForm.recipient"
            :placeholder="testFieldPlaceholder"
            clearable
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="testVisible = false">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="testing" @click="handleTestSend">
          {{ t("pages.notification_channel.testSend") }}
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script lang="ts" setup>
import { computed, markRaw, ref } from "vue";
import { CopyDocument, Plus } from "@element-plus/icons-vue";
import {
  ElButton,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessage,
  ElTag,
  ElTooltip,
} from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import NotificationChannelDrawer from "./notification-channel-drawer.vue";
import { useI18n } from "@go-wind/admin-element";
import { PaginationQuery } from "@go-wind/admin-core";
import type { notification_channelservicev1_NotificationChannel as NotificationChannel } from "@/api/generated/admin/service/v1";
import {
  deleteNotificationChannel,
  fetchListChannelSchemas,
  fetchListNotificationChannels,
  sendTest,
  type NotificationChannelSchema,
} from "@/api/composables";

const { t } = useI18n();

const pageRef = ref();
const drawerRef = ref();

// 扩展渠道 schema：展示名、目标标签与动态配置的唯一数据源
const extSchemas = ref<NotificationChannelSchema[]>([]);
fetchListChannelSchemas()
  .then((items) => {
    extSchemas.value = items;
  })
  .catch((error) => {
    console.error("fetch notification channel schemas failed:", error);
  });

const schemaByType = computed(
  () => new Map<string, NotificationChannelSchema>(extSchemas.value.map((s) => [String(s.type), s])),
);

function isExtType(type?: string): boolean {
  return !!type && schemaByType.value.has(type);
}

const tlsLabels: Record<string, string> = {
  NONE: t("pages.notification_channel.tlsNone"),
  START_TLS: t("pages.notification_channel.tlsStartTls"),
  SSL: t("pages.notification_channel.tlsSsl"),
};

function tlsLabel(mode?: string): string {
  return (mode && tlsLabels[mode]) || mode || "";
}

const typeLabels: Record<string, string> = {
  EMAIL: t("pages.notification_channel.typeEmail"),
  WEBHOOK: t("pages.notification_channel.typeWebhook"),
  SMS: t("pages.notification_channel.typeSms"),
};

const typeTagTypes: Record<string, "primary" | "info" | "warning"> = {
  EMAIL: "primary",
  WEBHOOK: "info",
  SMS: "warning",
};

function typeLabel(type?: string): string {
  if (!type) return "-";
  return schemaByType.value.get(type)?.label || typeLabels[type] || type;
}

function typeTagType(type?: string): "primary" | "info" | "warning" {
  return (type && typeTagTypes[type]) || "info";
}

function typeTagClass(type?: string): string {
  if (type === "WEBHOOK") {
    return "!border-purple-200 !bg-purple-50 !text-purple-700 dark:!border-purple-500/30 dark:!bg-purple-500/15 dark:!text-purple-300";
  }
  if (type === "SMS") {
    return "!border-cyan-200 !bg-cyan-50 !text-cyan-700 dark:!border-cyan-500/30 dark:!bg-cyan-500/15 dark:!text-cyan-300";
  }
  if (isExtType(type)) {
    return "!border-indigo-200 !bg-indigo-50 !text-indigo-700 dark:!border-indigo-500/30 dark:!bg-indigo-500/15 dark:!text-indigo-300";
  }
  return "";
}

const smsProviderLabels: Record<string, string> = {
  ALIYUN: t("pages.notification_channel.providerAliyun"),
  TENCENT: t("pages.notification_channel.providerTencent"),
};

function smsProviderLabelOf(row: NotificationChannel): string {
  if (row.type !== "SMS" || !row.smsProvider) return "";
  return smsProviderLabels[row.smsProvider] || row.smsProvider;
}

const signStyleLabels: Record<string, string> = {
  CUSTOM: t("pages.notification_channel.signStyleCustom"),
  NONE: t("pages.notification_channel.signStyleNone"),
  DINGTALK: t("pages.notification_channel.signStyleDingtalk"),
  FEISHU: t("pages.notification_channel.signStyleFeishu"),
  WECOM: t("pages.notification_channel.signStyleWecom"),
};

function signStyleLabelOf(row: NotificationChannel): string {
  if (row.type !== "WEBHOOK") return "";
  return signStyleLabels[row.webhookSignStyle || "CUSTOM"] || "";
}

function emailEndpoint(row: NotificationChannel): string {
  return [row.smtpHost, row.smtpPort].filter(Boolean).join(":");
}

function safeParseSettings(raw: string): Record<string, unknown> | undefined {
  try {
    const parsed = JSON.parse(raw);
    return typeof parsed === "object" && parsed !== null
      ? (parsed as Record<string, unknown>)
      : undefined;
  } catch {
    // 坏 JSON 容错返回 undefined，摘要按空处理
    return undefined;
  }
}

function extSummaryPreview(row: NotificationChannel): string {
  if (!row.settings) return "";
  const parsed = safeParseSettings(row.settings);
  if (!parsed) return "";
  const entries = Object.entries(parsed).filter(([, v]) => v !== "" && v != null);
  if (entries.length === 0) return "";
  return entries
    .slice(0, 2)
    .map(([k, v]) => `${k}: ${String(v)}`)
    .join(" · ");
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success(t("common.message.copySuccess"));
  } catch (error) {
    console.error("copy webhook url failed:", error);
  }
}

const searchTypeOptions = computed(() => {
  const groupLabels: Record<string, string> = {
    SMS: t("pages.notification_channel.extGroup.SMS"),
    IM: t("pages.notification_channel.extGroup.IM"),
    PUSH: t("pages.notification_channel.extGroup.PUSH"),
    EXT: t("pages.notification_channel.extGroup.EXT"),
  };
  const groupMap = new Map<string, { label: string; value: string }[]>();
  for (const s of extSchemas.value) {
    const g = String(s.group || "EXT");
    if (!groupMap.has(g)) groupMap.set(g, []);
    groupMap.get(g)!.push({ label: String(s.label ?? s.type), value: String(s.type) });
  }
  const hasSmsGroup = groupMap.has("SMS");
  const groups = [...groupMap.entries()].map(([g, opts]) => ({
    label: groupLabels[g] || g,
    options: g === "SMS" ? [{ label: t("pages.notification_channel.typeSms"), value: "SMS" }, ...opts] : opts,
  }));
  return [
    { label: t("pages.notification_channel.typeEmail"), value: "EMAIL" },
    { label: t("pages.notification_channel.typeWebhook"), value: "WEBHOOK" },
    ...(hasSmsGroup ? [] : [{ label: t("pages.notification_channel.typeSms"), value: "SMS" }]),
    ...groups,
  ] as any[];
});

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  exportFilename: "notification-channels",
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: t("pages.notification_channel.name"),
        field: "name",
        attrs: {
          placeholder: t("common.placeholder.input"),
          clearable: true,
        },
      },
      {
        type: "select",
        label: t("pages.notification_channel.type"),
        field: "type",
        attrs: {
          placeholder: t("common.placeholder.select"),
          clearable: true,
          filterable: true,
        },
        options: searchTypeOptions.value,
      },
      {
        type: "select",
        label: t("pages.notification_channel.enabled"),
        field: "enabled",
        attrs: {
          placeholder: t("common.placeholder.select"),
          clearable: true,
        },
        options: [
          { label: t("pages.notification_channel.enabledOn"), value: true },
          { label: t("pages.notification_channel.enabledOff"), value: false },
        ],
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...rest } = query;
      const result = await fetchListNotificationChannels(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: Object.keys(rest).length > 0 ? rest : undefined,
        }),
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    deleteAction: async (ids: string) => {
      await deleteNotificationChannel(ids);
    },
    toolbar: [],
    toolbarRight: [
      {
        name: "add",
        label: "common.button.add",
        attrs: { type: "primary", plain: false, icon: markRaw(Plus) },
      },
    ],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true, "cell-config": { height: 60 } },
    emptyActionText: "common.button.add",
    columns: [
      {
        prop: "name",
        label: t("pages.notification_channel.name"),
        minWidth: 160,
        showOverflowTooltip: true,
      },
      { prop: "type", label: t("pages.notification_channel.type"), width: 140, slotName: "type" },
      {
        prop: "configSummary",
        label: t("pages.notification_channel.configSummary"),
        minWidth: 280,
        align: "left",
        showOverflow: false,
        slotName: "configSummary",
      },
      {
        prop: "hasPassword",
        label: t("pages.notification_channel.credential"),
        width: 100,
        slotName: "credential",
      },
      {
        prop: "enabled",
        label: t("pages.notification_channel.enabled"),
        width: 96,
        slotName: "enabled",
      },
      {
        prop: "remark",
        label: t("pages.notification_channel.remark"),
        minWidth: 140,
        showOverflowTooltip: true,
        formatter: (row: any) => row.remark || "-",
      },
      {
        prop: "action",
        label: t("common.table.action"),
        fixed: "right",
        width: 220,
        cellType: "tool",
        buttons: [
          {
            name: "edit",
            label: t("pages.notification_channel.shortEdit"),
            icon: "lucide:pen-line",
          },
          {
            name: "test",
            label: t("pages.notification_channel.testSend"),
            icon: "lucide:send",
            // 测试发送对有"收件目标语义"的渠道有意义：EMAIL 测 SMTP、SMS 发真验证码、
            // EXT_* 按 schema 发测试消息；WEBHOOK 的端到端验证在路由规则页。
            visible: (row: any) =>
              row.type === "EMAIL" || row.type === "SMS" || isExtType(row.type),
          },
          {
            name: "delete",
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

function handleEdit(row: NotificationChannel) {
  drawerRef.value?.open({ create: false, row });
}

function handleSuccess() {
  pageRef.value?.refresh();
}

function handleOperate(data: { name: string; row: NotificationChannel }) {
  if (data.name !== "test") return;
  testTarget.value = data.row;
  testForm.value.recipient = "";
  testVisible.value = true;
}

// === 测试发送 ===
const testVisible = ref(false);
const testing = ref(false);
const testFormRef = ref();
const testTarget = ref<NotificationChannel>();
const testForm = ref({ recipient: "" });

const isTestSms = computed(() => testTarget.value?.type === "SMS");
const isTestExt = computed(() => isExtType(testTarget.value?.type));
const testExtTargetLabel = computed(() => {
  const type = testTarget.value?.type;
  return (
    (type ? schemaByType.value.get(type)?.targetLabel : undefined) ||
    t("pages.notification_channel.testRecipientExt")
  );
});

const testDialogTitle = computed(() => {
  const name = testTarget.value?.name || "";
  if (isTestSms.value) {
    return t("pages.notification_channel.testSendTitleSms", { name });
  }
  if (isTestExt.value) {
    return t("pages.notification_channel.testSendTitleExt", { name });
  }
  return t("pages.notification_channel.testSendTitle", { name });
});

const testFieldLabel = computed(() => {
  if (isTestSms.value) return t("pages.notification_channel.testRecipientPhone");
  if (isTestExt.value) return testExtTargetLabel.value;
  return t("pages.notification_channel.testRecipient");
});

const testFieldPlaceholder = computed(() => {
  if (isTestSms.value) return "13800138000";
  if (isTestExt.value) {
    return t("pages.notification_channel.requiredRecipientExt", {
      label: testExtTargetLabel.value,
    });
  }
  return "you@example.com";
});

// 测试发送：校验跟随渠道类型——SMS 收手机号，EXT_* 仅必填，EMAIL 收邮箱。
const testRules = computed(() => {
  const requiredMsg = isTestSms.value
    ? t("pages.notification_channel.requiredRecipientPhone")
    : isTestExt.value
      ? t("pages.notification_channel.requiredRecipientExt", {
          label: testExtTargetLabel.value,
        })
      : t("pages.notification_channel.requiredRecipient");

  const rules: any[] = [{ required: true, message: requiredMsg, trigger: "blur" }];
  if (isTestSms.value) {
    rules.push({
      pattern: /^\+?\d[\d\s-]{4,19}$/,
      message: t("pages.notification_channel.invalidPhone"),
      trigger: "blur",
    });
  } else if (testTarget.value?.type === "EMAIL") {
    rules.push({
      type: "email" as const,
      message: t("pages.notification_channel.invalidEmail"),
      trigger: "blur",
    });
  }
  return { recipient: rules };
});

async function handleTestSend() {
  if (!testTarget.value?.id) return;
  const valid = await testFormRef.value
    ?.validate()
    .then(() => true, () => false);
  if (!valid) return;
  testing.value = true;
  try {
    await sendTest(testTarget.value.id, testForm.value.recipient);
    ElMessage.success(t("pages.notification_channel.testSendSuccess"));
    testVisible.value = false;
  } catch (error: any) {
    console.error("send test message failed:", error);
    ElMessage.error(error?.message || t("pages.notification_channel.testSendFailed"));
  } finally {
    testing.value = false;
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

.summary-col {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  text-align: left;
  gap: 2px;
  min-width: 0;
  font-size: 12px;
  line-height: 1.4;
}

.summary-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.summary-mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  color: var(--el-text-color-regular);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.summary-url {
  max-width: 210px;
}

.summary-sub {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.summary-text {
  font-size: 12px;
  color: var(--el-text-color-regular);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.summary-tag {
  flex-shrink: 0;
}

.copy-btn {
  flex-shrink: 0;
  padding: 0 2px;
}

.text-muted {
  color: var(--el-text-color-placeholder);
}
</style>
