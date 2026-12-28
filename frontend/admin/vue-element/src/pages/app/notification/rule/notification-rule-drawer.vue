<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: '680px' } }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <!-- 1. 路由规则 -->
      <div class="form-section border border-slate-200 bg-slate-50/70 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="section-title">{{ t("pages.notification_rule.sectionRoute") }}</div>
        <div class="form-grid">
          <ElFormItem :label="t('pages.notification_rule.eventType')" prop="eventType">
            <!-- 编辑态 eventType 不可改：改事件类型等于换一条路由，删旧建新才说得清。
                 租户管理员只见订阅类事件（验证码等平台内置事件不开放）。 -->
            <ElSelect
              v-model="formData.eventType"
              :disabled="!isCreate"
              :placeholder="t('pages.notification_rule.requiredEventType')"
              filterable
              :teleported="false"
              class="w-full"
              @change="onChannelChange"
            >
              <ElOption
                v-for="item in eventTypeOptions"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
            </ElSelect>
          </ElFormItem>

          <ElFormItem :label="t('pages.notification_rule.channel')" prop="channel">
            <ElSelect
              v-model="formData.channel"
              :placeholder="t('pages.notification_rule.requiredChannel')"
              filterable
              :teleported="false"
              class="w-full"
              @change="onChannelChange"
            >
              <ElOption
                v-for="item in baseChannelOptions"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
              <ElOptionGroup
                v-for="group in extChannelGroups"
                :key="group.group"
                :label="group.label"
              >
                <ElOption
                  v-for="opt in group.options"
                  :key="opt.value"
                  :label="opt.label"
                  :value="opt.value"
                />
              </ElOptionGroup>
            </ElSelect>
          </ElFormItem>
        </div>

        <ElFormItem prop="isAsync">
          <template #label>
            <span class="label-with-tip">
              {{ t("pages.notification_rule.isAsync") }}
              <ElTooltip :content="t('pages.notification_rule.isAsyncHint')" placement="top">
                <ElIcon class="label-tip-icon"><QuestionFilled /></ElIcon>
              </ElTooltip>
            </span>
          </template>
          <ElRadioGroup v-model="formData.isAsync" class="w-full radio-full">
            <ElRadioButton :value="true">{{ t("pages.notification_rule.isAsyncOn") }}</ElRadioButton>
            <ElRadioButton :value="false">{{ t("pages.notification_rule.isAsyncOff") }}</ElRadioButton>
          </ElRadioGroup>
        </ElFormItem>
      </div>

      <!-- 2. 渠道参数与订阅者：按渠道各归各位 -->
      <div
        v-if="showTargetSection"
        class="form-section border border-slate-200 bg-slate-50/70 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div class="section-title">{{ t("pages.notification_rule.sectionTarget") }}</div>

        <template v-if="formData.channel === 'WEBHOOK'">
          <ElFormItem :label="t('pages.notification_rule.webhookUrl')" prop="webhookUrl" required>
            <ElInput
              v-model="formData.webhookUrl"
              class="font-mono-input"
              placeholder="https://..."
              clearable
            />
            <div class="field-tip">{{ t("pages.notification_rule.webhookUrlHint") }}</div>
          </ElFormItem>

          <div class="form-grid">
            <ElFormItem :label="t('pages.notification_rule.webhookSecret')" prop="webhookSecret">
              <ElInput
                v-model="formData.webhookSecret"
                :type="webhookSecretVisible ? 'text' : 'password'"
                :placeholder="
                  !isCreate && hasWebhookSecret ? t('pages.notification_rule.webhookSecretKeep') : ''
                "
                clearable
              >
                <template #suffix>
                  <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
                  <PasswordToggle v-model="webhookSecretVisible" />
                </template>
              </ElInput>
            </ElFormItem>
            <ElFormItem :label="t('pages.notification_rule.webhookSignStyle')">
              <ElSelect
                v-model="formData.webhookSignStyle"
                :teleported="false"
                class="w-full"
              >
                <ElOption
                  v-for="s in ['CUSTOM', 'NONE', 'DINGTALK', 'FEISHU', 'WECOM']"
                  :key="s"
                  :label="s"
                  :value="s"
                />
              </ElSelect>
            </ElFormItem>
          </div>

          <ElFormItem :label="t('pages.notification_rule.webhookPayloadTemplate')">
            <ElInput
              v-model="formData.webhookPayloadTemplate"
              type="textarea"
              class="font-mono-input"
              :autosize="{ minRows: 3, maxRows: 6 }"
              resize="none"
              placeholder='{"msgtype":"text","text":{"content":"{{title}}"}}'
            />
            <div class="field-tip">
              {{
                t("pages.notification_rule.webhookPayloadTemplateHint", {
                  vars: WEBHOOK_TEMPLATE_VARS,
                })
              }}
            </div>
          </ElFormItem>
        </template>

        <template v-else-if="formData.channel === 'SMS'">
          <div class="form-grid">
            <ElFormItem :label="t('pages.notification_rule.smsChannel')" prop="channelId">
              <ElSelect
                v-model="formData.channelId"
                filterable
                clearable
                :teleported="false"
                :placeholder="t('pages.notification_rule.smsChannelHint')"
                class="w-full"
              >
                <ElOption
                  v-for="c in smsChannels"
                  :key="c.value"
                  :label="c.label"
                  :value="c.value"
                />
              </ElSelect>
            </ElFormItem>
            <ElFormItem
              :label="t('pages.notification_rule.smsTemplateCode')"
              prop="smsTemplateCode"
              required
            >
              <ElInput
                v-model="formData.smsTemplateCode"
                class="font-mono-input"
                :placeholder="t('pages.notification_rule.smsTemplateCodeHint')"
                clearable
              />
            </ElFormItem>
          </div>
          <ElFormItem :label="t('pages.notification_rule.subscriberPhones')" prop="phones" required>
            <ElSelect
              v-model="formData.phones"
              multiple
              filterable
              allow-create
              default-first-option
              :reserve-keyword="false"
              :teleported="false"
              class="w-full"
            />
          </ElFormItem>
        </template>

        <template v-else-if="formData.channel === 'INTERNAL'">
          <ElFormItem :label="t('pages.notification_rule.subscriberUsers')" prop="userIds" required>
            <ElSelect
              v-model="formData.userIds"
              multiple
              filterable
              :teleported="false"
              class="w-full"
            >
              <ElOption
                v-for="u in userOptions"
                :key="u.value"
                :label="u.label"
                :value="u.value"
              />
            </ElSelect>
          </ElFormItem>
        </template>

        <template v-else-if="formData.channel === 'EMAIL'">
          <ElFormItem :label="t('pages.notification_rule.subscriberEmails')" prop="emails" required>
            <ElSelect
              v-model="formData.emails"
              multiple
              filterable
              allow-create
              default-first-option
              :reserve-keyword="false"
              :teleported="false"
              class="w-full"
            />
          </ElFormItem>
        </template>
      </div>

      <!-- 3. 状态与备注 -->
      <div class="form-section form-section--last border border-slate-200 bg-slate-50/70 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="section-title">{{ t("pages.notification_rule.sectionStatus") }}</div>
        <ElFormItem prop="isEnabled">
          <template #label>
            <span class="label-with-tip">
              {{ t("pages.notification_rule.isEnabled") }}
              <ElTooltip :content="t('pages.notification_rule.isEnabledHint')" placement="top">
                <ElIcon class="label-tip-icon"><QuestionFilled /></ElIcon>
              </ElTooltip>
            </span>
          </template>
          <ElSwitch v-model="formData.isEnabled" />
        </ElFormItem>

        <ElFormItem :label="t('pages.notification_rule.remark')" prop="remark">
          <ElInput
            v-model="formData.remark"
            type="textarea"
            :autosize="{ minRows: 2, maxRows: 4 }"
            resize="none"
          />
        </ElFormItem>
      </div>
    </ElForm>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
/**
 * 通知路由规则抽屉（订阅已并入路由规则）：每条规则 = 事件 + 渠道 + 渠道参数 +
 * 订阅者。渠道参数与订阅者按渠道各归各位：
 *   - WEBHOOK：地址/密钥/风格/模板（密钥编辑留空 = 保留已存值）；
 *   - SMS：凭证渠道 + 规则级模板 ID + 手机号订阅者；
 *   - INTERNAL：站内信用户订阅者；EMAIL：邮箱订阅者。
 *
 * 事件下拉按身份分集：租户管理员只见订阅类事件（验证码等平台内置事件不开放）。
 */
import { computed, reactive, ref } from "vue";
import {
  ElButton,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElOption,
  ElOptionGroup,
  ElRadioButton,
  ElRadioGroup,
  ElSelect,
  ElSwitch,
  ElTooltip,
} from "element-plus";
import { QuestionFilled } from "@element-plus/icons-vue";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import type {
  notificationservicev1_Channel,
  notificationservicev1_EventType,
  notificationservicev1_NotificationRule,
} from "@/api/generated/admin/service/v1";
import { useAppUserStore, useI18n } from "@go-wind/admin-element";
import { PaginationQuery } from "@go-wind/admin-core";
import {
  fetchListChannelSchemas,
  fetchListNotificationChannels,
  fetchListUsers,
  TENANT_SUBSCRIBABLE_EVENT_KEYS,
  useCreateNotificationRule,
  useUpdateNotificationRule,
  type NotificationChannelSchema,
} from "@/api/composables";

/**
 * 载荷模板的可引用变量清单。不写进词条，两个原因：这些名字是接口契约的一部分
 * （三种语言都不译），且 vue-i18n 会把消息里的花括号当插值语法解析。
 */
const WEBHOOK_TEMPLATE_VARS = [
  "title",
  "content",
  "event_type",
  "timestamp",
  "sign",
  "nonce",
  "recipient_user_id",
  "related_id",
  "delivered_at",
]
  .map((name) => `{{${name}}}`)
  .join(" ");

const emit = defineEmits<{
  success: [];
}>();

const { t } = useI18n();

const { mutateAsync: createNotificationRule } = useCreateNotificationRule();
const { mutateAsync: updateNotificationRule } = useUpdateNotificationRule();

const isPlatformAdmin = computed(() =>
  (useAppUserStore().userInfo?.roles ?? []).includes("platform:admin")
);

const extSchemas = ref<NotificationChannelSchema[]>([]);
fetchListChannelSchemas()
  .then((items) => {
    extSchemas.value = items;
  })
  .catch((error) => {
    console.error("fetch notification channel schemas failed:", error);
  });

const BASE_CHANNEL_KEYS = ["EMAIL", "WEBHOOK", "INTERNAL", "SMS"] as const;

const extGroupLabel = (group: string): string => {
  const key = `pages.notification_channel.extGroup.${group}`;
  const label = t(key);
  return label === key ? group : label;
};

const baseChannelOptions = computed(() =>
  BASE_CHANNEL_KEYS.map((value) => ({
    value,
    label: t(`enum.notificationRule.channel.${value}`),
  }))
);

const extChannelGroups = computed(() => {
  const groups = new Map<string, { label: string; value: string }[]>();
  for (const s of extSchemas.value) {
    const g = String(s.group || "EXT");
    if (!groups.has(g)) groups.set(g, []);
    groups.get(g)!.push({
      label: String(s.label || s.type || ""),
      value: String(s.type || ""),
    });
  }
  return [...groups.entries()].map(([group, options]) => ({
    group,
    label: extGroupLabel(group),
    options,
  }));
});

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<string>();
const formRef = ref();
const hasWebhookSecret = ref(false);
// webhook 密钥明文开关（PasswordToggle 眼睛，EP 2.14 show-password 空值不渲染图标）
const webhookSecretVisible = ref(false);
const smsChannels = ref<{ value: string; label: string }[]>([]);
const userOptions = ref<{ value: string; label: string }[]>([]);

const formData = reactive({
  eventType: "" as notificationservicev1_EventType | "",
  channel: "WEBHOOK" as notificationservicev1_Channel,
  channelId: undefined as string | undefined,
  isAsync: true,
  isEnabled: true,
  remark: "",
  webhookUrl: "",
  webhookSecret: "",
  webhookSignStyle: "CUSTOM",
  webhookPayloadTemplate: "",
  smsTemplateCode: "",
  userIds: [] as string[],
  emails: [] as string[],
  phones: [] as string[],
});

const showTargetSection = computed(() =>
  ["WEBHOOK", "SMS", "INTERNAL", "EMAIL"].includes(formData.channel)
);

// 事件下拉按身份分集
const eventTypeOptions = computed(() => {
  const all = [
    "PASSWORD_RESET_CODE",
    "CONTACT_BIND_CODE",
    "CHANNEL_TEST_EMAIL",
    "INTERNAL_MESSAGE",
    "MONITOR_ALERT",
    "CHANNEL_TEST_SMS",
    "PHONE_BIND_CODE",
    "CHANNEL_TEST_EXT",
    "PLAN_EXPIRING",
    "QUOTA_EXCEEDED",
    "APPROVAL_FINISHED",
  ].map((value) => ({
    value: value as notificationservicev1_EventType,
    label: t(`enum.notificationRule.eventType.${value}`),
  }));
  if (isPlatformAdmin.value) return all;
  return all.filter((it) => (TENANT_SUBSCRIBABLE_EVENT_KEYS as string[]).includes(it.value));
});

const formRules = {
  eventType: [
    { required: true, message: t("pages.notification_rule.requiredEventType"), trigger: "change" },
  ],
  channel: [
    { required: true, message: t("pages.notification_rule.requiredChannel"), trigger: "change" },
  ],
  webhookUrl: [
    { required: true, message: t("pages.notification_rule.requiredWebhookUrl"), trigger: "blur" },
  ],
  smsTemplateCode: [
    { required: true, message: t("pages.notification_rule.requiredSmsTemplateCode"), trigger: "blur" },
  ],
};

const title = computed(() =>
  isCreate.value ? t("pages.notification_rule.create") : t("pages.notification_rule.edit")
);

function resetForm() {
  formData.eventType = "";
  formData.channel = isPlatformAdmin.value ? "EMAIL" : "WEBHOOK";
  formData.channelId = undefined;
  formData.isAsync = true;
  formData.isEnabled = true;
  formData.remark = "";
  formData.webhookUrl = "";
  formData.webhookSecret = "";
  formData.webhookSignStyle = "CUSTOM";
  formData.webhookPayloadTemplate = "";
  formData.smsTemplateCode = "";
  formData.userIds = [];
  formData.emails = [];
  formData.phones = [];
  hasWebhookSecret.value = false;
  formRef.value?.clearValidate();
}

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const guard = useDrawerCloseGuard(() => ({ ...formData }));

async function loadAuxData(channel: notificationservicev1_Channel) {
  // SMS 凭证渠道下拉 + INTERNAL 用户下拉按需加载一次
  try {
    if (channel === "SMS" && smsChannels.value.length === 0) {
      const resp = await fetchListNotificationChannels(
        new PaginationQuery({ paging: { page: 1, pageSize: 200 } })
      );
      smsChannels.value = (resp.items ?? [])
        .filter((c: any) => c.type === "SMS")
        .map((c: any) => ({ value: String(c.id), label: `${c.name} (#${c.id})` }));
    }
    if (channel === "INTERNAL" && userOptions.value.length === 0) {
      const resp = await fetchListUsers(new PaginationQuery({ paging: { page: 1, pageSize: 500 } }));
      userOptions.value = (resp.items ?? []).map((u: any) => ({
        value: String(u.id),
        label: u.nickname ? `${u.nickname} (#${u.id})` : `#${u.id}`,
      }));
    }
  } catch (error) {
    console.error("load rule auxiliary data failed", error);
  }
}

async function onChannelChange() {
  if (formData.channel === "SMS" || formData.channel === "INTERNAL") {
    await loadAuxData(formData.channel);
  }
}

async function open(options: { create: boolean; row?: notificationservicev1_NotificationRule }) {
  visible.value = true;
  isCreate.value = options.create;
  currentId.value = options.row?.id;
  resetForm();

  if (!options.create && options.row) {
    // 只回填表单声明的字段：id/createdAt/updatedAt 是服务端字段，灌进 formData 会被当作 data 发出去
    formData.eventType = options.row.eventType ?? "";
    formData.channel = options.row.channel ?? "WEBHOOK";
    formData.channelId = options.row.channelId ? String(options.row.channelId) : undefined;
    formData.isAsync = !!options.row.isAsync;
    formData.isEnabled = !!options.row.isEnabled;
    formData.remark = options.row.remark ?? "";
    formData.webhookUrl = options.row.webhookUrl ?? "";
    // 密钥读视图不下发（只有 hasWebhookSecret 标志）——编辑留空 = 保留已存值
    hasWebhookSecret.value = !!options.row.hasWebhookSecret;
    formData.webhookSecret = "";
    formData.webhookSignStyle = options.row.webhookSignStyle ?? "CUSTOM";
    formData.webhookPayloadTemplate = options.row.webhookPayloadTemplate ?? "";
    formData.smsTemplateCode = options.row.smsTemplateCode ?? "";
    formData.userIds = (options.row.userIds ?? []).map(String);
    formData.emails = options.row.emails ?? [];
    formData.phones = options.row.phones ?? [];
  }

  await onChannelChange();

  // 填充完成后记录基线快照（回填不算脏）
  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

async function handleSubmit() {
  if (!formRef.value) return;

  // 二段式校验：validate 失败时 reject 的是字段错误对象，先单独校验、失败即返回，
  // 免得把「必填项为空」误报成「保存失败」
  const valid = await formRef.value.validate().then(
    () => true,
    () => false
  );
  if (!valid) return;

  // 只发可写字段：eventType 由服务端按 id 定位，编辑态它不可改（掩码里也没有）；
  // webhookSecret 编辑留空 = 保留已存值（不进掩码，非空才覆盖）
  const data: notificationservicev1_NotificationRule = {
    eventType: formData.eventType || undefined,
    channel: formData.channel,
    channelId: formData.channelId || undefined,
    isAsync: !!formData.isAsync,
    isEnabled: !!formData.isEnabled,
    remark: formData.remark,
    webhookUrl: formData.channel === "WEBHOOK" ? formData.webhookUrl : undefined,
    webhookSignStyle: formData.channel === "WEBHOOK" ? formData.webhookSignStyle : undefined,
    webhookPayloadTemplate:
      formData.channel === "WEBHOOK" ? formData.webhookPayloadTemplate : undefined,
    smsTemplateCode: formData.channel === "SMS" ? formData.smsTemplateCode : undefined,
    userIds: formData.channel === "INTERNAL" ? formData.userIds : undefined,
    emails: formData.channel === "EMAIL" ? formData.emails : undefined,
    phones: formData.channel === "SMS" ? formData.phones : undefined,
  };
  if (formData.channel === "WEBHOOK" && formData.webhookSecret) {
    (data as any).webhookSecret = formData.webhookSecret;
  }

  try {
    submitLoading.value = true;
    if (isCreate.value) {
      await createNotificationRule({ data });
      ElMessage.success(t("pages.notification_rule.createSuccess"));
    } else if (currentId.value !== undefined) {
      await updateNotificationRule({ id: currentId.value, data });
      ElMessage.success(t("pages.notification_rule.updateSuccess"));
    }
    emit("success");
    handleClose();
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error("save notification rule failed", error);
    ElMessage.error(error?.message || t("pages.notification_rule.saveFailed"));
  } finally {
    submitLoading.value = false;
  }
}

defineExpose({ open });
</script>

<style lang="scss" scoped>
.drawer-form {
  padding-right: 4px;
}

.form-section {
  margin-bottom: 16px;
  padding: 16px 16px 2px;
  border-radius: 8px;
}

.form-section--last {
  margin-bottom: 0;
}

.section-title {
  margin-bottom: 12px;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: var(--el-text-color-secondary);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  column-gap: 16px;
}

@media (max-width: 640px) {
  .form-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

.radio-full {
  display: flex;
  :deep(.el-radio-button) {
    flex: 1;
  }
  :deep(.el-radio-button__inner) {
    width: 100%;
  }
}

.field-tip {
  font-size: 12px;
  line-height: 1.5;
  margin-top: 4px;
  color: var(--el-text-color-secondary);
}

.font-mono-input :deep(.el-input__inner),
.font-mono-input :deep(.el-textarea__inner) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.label-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.label-tip-icon {
  color: var(--el-text-color-secondary);
  cursor: help;
}
</style>
