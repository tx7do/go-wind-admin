<template>
  <ProModal
    v-model:visible="drawer.visible.value"
    :close-guard="drawer.closeGuard"
    :title="drawer.title.value"
    :loading="drawer.pageLoading.value"
    :config="{
      component: 'drawer',
      drawer: { size: '680px' },
    }"
  >
    <ElForm
      ref="formRef"
      :model="drawer.formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <!-- 1. 基础信息 -->
      <div class="form-section border border-slate-200 bg-slate-50/70 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="section-title">{{ t("pages.notification_channel.sectionBasic") }}</div>
        <div class="form-grid">
          <ElFormItem :label="t('pages.notification_channel.name')" prop="name">
            <ElInput
              v-model="drawer.formData.name"
              :placeholder="t('pages.notification_channel.requiredName')"
              clearable
            />
          </ElFormItem>

          <ElFormItem :label="t('pages.notification_channel.type')" prop="type">
            <!-- teleported=false：浮层渲染在抽屉 DOM 内，位置必跟随抽屉 -->
            <ElSelect
              v-model="drawer.formData.type"
              :disabled="!isCreate"
              filterable
              :teleported="false"
              class="w-full"
            >
              <!-- 渠道租户化：租户管理员仅 WEBHOOK + EXT_*（IM/群聊），EMAIL/SMS 平台专属 -->
              <ElOption
                v-if="isPlatformAdmin"
                :label="t('pages.notification_channel.typeEmail')"
                value="EMAIL"
              />
              <ElOption :label="t('pages.notification_channel.typeWebhook')" value="WEBHOOK" />
              <ElOptionGroup
                v-for="group in visibleExtGroups"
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
      </div>

      <!-- 2. 连接与凭证配置：按渠道类型分组显示 -->
      <div class="form-section border border-slate-200 bg-slate-50/70 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="section-title">{{ t("pages.notification_channel.sectionConfig") }}</div>

        <template v-if="drawer.formData.type === 'WEBHOOK'">
          <!-- webhook 参数（地址/密钥/风格/模板）已移到「通知路由规则」页；这里保留仅为兼容存量行 -->
          <div class="hint-banner">{{ t("pages.notification_channel.webhookMovedHint") }}</div>
          <ElFormItem :label="t('pages.notification_channel.webhookUrl')" prop="webhookUrl">
            <ElInput
              v-model="drawer.formData.webhookUrl"
              class="font-mono-input"
              placeholder="https://example.com/hooks/notification"
              clearable
            />
            <div class="field-tip">{{ t("pages.notification_rule.webhookUrlHint") }}</div>
          </ElFormItem>

          <ElFormItem :label="t('pages.notification_channel.webhookSignStyle')" prop="webhookSignStyle">
            <ElSelect
              v-model="drawer.formData.webhookSignStyle"
              :teleported="false"
              class="w-full"
            >
              <ElOption :label="t('pages.notification_channel.signStyleCustom')" value="CUSTOM" />
              <ElOption :label="t('pages.notification_channel.signStyleNone')" value="NONE" />
              <ElOption :label="t('pages.notification_channel.signStyleDingtalk')" value="DINGTALK" />
              <ElOption :label="t('pages.notification_channel.signStyleFeishu')" value="FEISHU" />
              <ElOption :label="t('pages.notification_channel.signStyleWecom')" value="WECOM" />
            </ElSelect>
            <div class="field-tip">
              {{ t("pages.notification_channel.webhookSignStyleHint") }}
            </div>
          </ElFormItem>

          <ElFormItem
            :label="t('pages.notification_channel.webhookPayloadTemplate')"
            prop="webhookPayloadTemplate"
          >
            <ElInput
              v-model="drawer.formData.webhookPayloadTemplate"
              class="font-mono-input"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              resize="none"
              :placeholder="WEBHOOK_TEMPLATE_EXAMPLE"
            />
            <div class="field-tip">
              {{
                t("pages.notification_rule.webhookPayloadTemplateHint", {
                  vars: WEBHOOK_TEMPLATE_VARS,
                })
              }}
            </div>
          </ElFormItem>

          <ElFormItem :label="t('pages.notification_channel.webhookSecret')" prop="webhookSecret">
            <ElInput
              v-model="drawer.formData.webhookSecret"
              :type="webhookSecretVisible ? 'text' : 'password'"
              :placeholder="
                isCreate
                  ? t('pages.notification_channel.webhookSecretPlaceholder')
                  : t('pages.notification_channel.webhookSecretKeepHint')
              "
            >
              <template #suffix>
                <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
                <PasswordToggle v-model="webhookSecretVisible" />
              </template>
            </ElInput>
            <div class="field-tip">{{ t("pages.notification_channel.webhookSecretHint") }}</div>
          </ElFormItem>
        </template>

        <template v-else-if="isExtType(drawer.formData.type)">
          <div v-if="extSchema?.targetLabel" class="hint-banner">
            {{ t("pages.notification_channel.ext.targetLabel", { label: extSchema.targetLabel }) }}
          </div>
          <ElFormItem
            v-for="field in extSchema?.fields ?? []"
            :key="field.name"
            :label="field.label ?? field.name"
            :prop="field.name"
          >
            <ElInputNumber
              v-if="field.type === 'number'"
              v-model="drawer.formData.settings[field.name!]"
              :min="0"
              class="!w-full font-mono-input"
            />
            <ElSelect
              v-else-if="field.type === 'select'"
              v-model="drawer.formData.settings[field.name!]"
              clearable
              :teleported="false"
              class="w-full"
            >
              <ElOption
                v-for="opt in field.options ?? []"
                :key="opt"
                :label="opt || t('pages.notification_channel.ext.optionDefault')"
                :value="opt"
              />
            </ElSelect>
            <ElInput
              v-else-if="field.type === 'textarea'"
              v-model="drawer.formData.settings[field.name!] as string"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              resize="none"
              :placeholder="field.placeholder"
            />
            <ElInput
              v-else
              v-model="drawer.formData.settings[field.name!] as string"
              :type="extSecretVisible[field.name!] ? 'text' : field.type === 'password' || field.sensitive ? 'password' : 'text'"
              :placeholder="
                isCreate
                  ? (field.placeholder ?? t('pages.notification_channel.ext.placeholder'))
                  : t('pages.notification_channel.ext.secretKeepHint')
              "
            >
              <template v-if="field.type === 'password' || field.sensitive" #suffix>
                <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
                <PasswordToggle v-model="extSecretVisible[field.name!]" />
              </template>
            </ElInput>
            <div v-if="field.hint" class="field-tip">{{ field.hint }}</div>
          </ElFormItem>
        </template>

        <template
          v-else-if="
            drawer.formData.type === 'SMS' ||
            String(drawer.formData.type).startsWith('SMS@')
          "
        >
          <div class="form-grid">
            <ElFormItem :label="t('pages.notification_channel.smsProvider')" prop="smsProvider">
              <ElSelect
                v-model="drawer.formData.smsProvider"
                :teleported="false"
                class="w-full"
              >
                <ElOption :label="t('pages.notification_channel.providerAliyun')" value="ALIYUN" />
                <ElOption :label="t('pages.notification_channel.providerTencent')" value="TENCENT" />
              </ElSelect>
              <div class="field-tip">{{ t("pages.notification_channel.smsProviderHint") }}</div>
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.smsSignName')" prop="smsSignName">
              <ElInput v-model="drawer.formData.smsSignName" clearable />
              <div class="field-tip">{{ t("pages.notification_channel.smsSignNameHint") }}</div>
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.smsAccessKeyId')" prop="smsAccessKeyId">
              <ElInput
                v-model="drawer.formData.smsAccessKeyId"
                class="font-mono-input"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.smsAccessSecret')" prop="smsAccessSecret">
              <ElInput
                v-model="drawer.formData.smsAccessSecret"
                :type="smsAccessSecretVisible ? 'text' : 'password'"
                :placeholder="
                  isCreate
                    ? t('pages.notification_channel.smsAccessSecretPlaceholder')
                    : t('pages.notification_channel.smsAccessSecretKeepHint')
                "
              >
                <template #suffix>
                  <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
                  <PasswordToggle v-model="smsAccessSecretVisible" />
                </template>
              </ElInput>
              <div class="field-tip">{{ t("pages.notification_channel.smsAccessSecretHint") }}</div>
            </ElFormItem>

            <!-- 腾讯云两项必填、阿里云留空 -->
            <ElFormItem :label="t('pages.notification_channel.smsAppId')" prop="smsAppId">
              <ElInput
                v-model="drawer.formData.smsAppId"
                class="font-mono-input"
                placeholder="1400000000"
                clearable
              />
              <div class="field-tip">{{ t("pages.notification_channel.smsAppIdHint") }}</div>
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.smsRegion')" prop="smsRegion">
              <ElInput
                v-model="drawer.formData.smsRegion"
                class="font-mono-input"
                placeholder="ap-guangzhou"
                clearable
              />
              <div class="field-tip">{{ t("pages.notification_channel.smsRegionHint") }}</div>
            </ElFormItem>
          </div>

          <!-- 模板 ID 已移到「通知路由规则」页；这一格留给存量兼容 -->
          <ElFormItem :label="t('pages.notification_channel.smsTemplateCode')" prop="smsTemplateCode">
            <ElInput
              v-model="drawer.formData.smsTemplateCode"
              class="font-mono-input"
              :placeholder="t('pages.notification_channel.smsTemplateCodePlaceholder')"
              clearable
            />
            <div class="field-tip">{{ t("pages.notification_rule.smsTemplateCodeHint") }}</div>
          </ElFormItem>
        </template>

        <template v-else>
          <div class="form-grid">
            <ElFormItem :label="t('pages.notification_channel.smtpHost')" prop="smtpHost">
              <ElInput
                v-model="drawer.formData.smtpHost"
                class="font-mono-input"
                placeholder="smtp.example.com"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.smtpPort')" prop="smtpPort">
              <ElInputNumber
                v-model="drawer.formData.smtpPort"
                class="!w-full font-mono-input"
                :min="1"
                :max="65535"
                :precision="0"
                controls-position="right"
              />
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.smtpUsername')" prop="smtpUsername">
              <ElInput
                v-model="drawer.formData.smtpUsername"
                class="font-mono-input"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.password')" prop="password">
              <ElInput
                v-model="drawer.formData.password"
                :type="smtpPasswordVisible ? 'text' : 'password'"
                :placeholder="isCreate ? t('pages.notification_channel.passwordPlaceholder') : t('pages.notification_channel.passwordKeepHint')"
              >
                <template #suffix>
                  <!-- 自实现眼睛：EP 2.14 的 show-password 空值不渲染图标，见 PasswordToggle -->
                  <PasswordToggle v-model="smtpPasswordVisible" />
                </template>
              </ElInput>
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.smtpFrom')" prop="smtpFrom">
              <ElInput
                v-model="drawer.formData.smtpFrom"
                class="font-mono-input"
                placeholder="noreply@example.com"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.smtpFromName')" prop="smtpFromName">
              <ElInput v-model="drawer.formData.smtpFromName" placeholder="GoWind" clearable />
            </ElFormItem>

            <ElFormItem :label="t('pages.notification_channel.smtpTls')" prop="smtpTls">
              <ElSelect
                v-model="drawer.formData.smtpTls"
                :teleported="false"
                class="w-full"
              >
                <ElOption :label="t('pages.notification_channel.tlsNone')" value="NONE" />
                <ElOption :label="t('pages.notification_channel.tlsStartTls')" value="START_TLS" />
                <ElOption :label="t('pages.notification_channel.tlsSsl')" value="SSL" />
              </ElSelect>
            </ElFormItem>
          </div>
        </template>
      </div>

      <!-- 3. 状态与备注 -->
      <div class="form-section form-section--last border border-slate-200 bg-slate-50/70 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div class="section-title">{{ t("pages.notification_channel.sectionStatus") }}</div>
        <ElFormItem :label="t('pages.notification_channel.enabled')" prop="enabled">
          <ElSwitch v-model="drawer.formData.enabled" />
        </ElFormItem>

        <ElFormItem :label="t('pages.notification_channel.remark')" prop="remark">
          <ElInput
            v-model="drawer.formData.remark"
            type="textarea"
            :autosize="{ minRows: 2, maxRows: 4 }"
            resize="none"
          />
        </ElFormItem>
      </div>
    </ElForm>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="drawer.guard.requestClose(drawer.close)">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton
          type="primary"
          :loading="drawer.submitLoading.value"
          @click="drawer.handleSubmit(formRef, () => emit('success'))"
        >
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import {
  ElButton,
  ElForm,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElOption,
  ElOptionGroup,
  ElSelect,
  ElSwitch,
} from "element-plus";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerForm } from "@/components/Pro/composables/useDrawerForm";
import { computed, ref } from "vue";
import { useAppUserStore, useI18n } from "@go-wind/admin-element";
import {
  createNotificationChannel,
  fetchListChannelSchemas,
  updateNotificationChannel,
  type NotificationChannelSchema,
} from "@/api/composables";

/**
 * 扩展渠道 schema（ListChannelSchemas）与分组下拉/动态表单的联动。
 */
const extSchemas = ref<NotificationChannelSchema[]>([]);
fetchListChannelSchemas()
  .then((items) => {
    extSchemas.value = items;
  })
  .catch((error) => {
    console.error("fetch notification channel schemas failed:", error);
  });

/** 是否扩展渠道类型（EXT_*：配置整包走 settings）。 */
function isExtType(type?: string): boolean {
  return !!type && extSchemas.value.some((s) => s.type === type);
}

function extSchemaOf(type?: string): NotificationChannelSchema | undefined {
  return isExtType(type) ? extSchemas.value.find((s) => s.type === type) : undefined;
}

const GROUP_LABELS = computed<Record<string, string>>(() => ({
  IM: t("pages.notification_channel.catIm"),
  PUSH: t("pages.notification_channel.catPersonal"),
  MOBILE: t("pages.notification_channel.catMobile"),
  SMS: t("pages.notification_channel.catSms"),
  MAIL: t("pages.notification_channel.catEmailApi"),
  AUTO: t("pages.notification_channel.catAutomation"),
  OPS: t("pages.notification_channel.catOps"),
}));

/** 分组下拉：按 schema 分组（阿里云/腾讯云短信是老三样，平铺在分组外不在此列）。 */
const extTypeGroups = computed(() => {
  const acc: { group: string; label: string; options: { label: string; value: string }[] }[] = [];
  for (const s of extSchemas.value) {
    const group = s.group ?? "EXT";
    let node = acc.find((g) => g.group === group);
    if (!node) {
      node = { group, label: GROUP_LABELS.value[group] ?? group, options: [] };
      acc.push(node);
    }
    node.options.push({ label: s.label ?? s.type ?? "", value: s.type ?? "" });
  }
  const smsGroup = acc.find((g) => g.group === "SMS");
  if (smsGroup) {
    smsGroup.options.unshift(
      {
        label: t("pages.notification_channel.smsAliyun"),
        value: "SMS@ALIYUN",
      },
      {
        label: t("pages.notification_channel.smsTencent"),
        value: "SMS@TENCENT",
      },
    );
  }
  return acc;
});

const isPlatformAdmin = computed(() =>
  (useAppUserStore().userInfo?.roles ?? []).includes("platform:admin"),
);

const visibleExtGroups = computed(() =>
  isPlatformAdmin.value
    ? extTypeGroups.value
    : extTypeGroups.value.filter((g) => g.group !== "SMS"),
);

const emit = defineEmits<{
  success: [];
}>();

const { t } = useI18n();

const formRef = ref();
const isCreate = ref(true);

// 各密码/密钥字段的明文开关（PasswordToggle 眼睛）
const extSecretVisible = reactive<Record<string, boolean>>({});
const webhookSecretVisible = ref(false);
const smsAccessSecretVisible = ref(false);
const smtpPasswordVisible = ref(false);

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

const WEBHOOK_TEMPLATE_EXAMPLE = '{"msgtype":"text","text":{"content":"{{title}}"}}';

const drawer = useDrawerForm({
  moduleKey: "pages.notification_channel.moduleName",
  defaults: {
    name: "",
    type: "EMAIL",
    smtpHost: "",
    smtpPort: 587,
    smtpUsername: "",
    password: "",
    smtpFrom: "",
    smtpFromName: "",
    smtpTls: "START_TLS",
    webhookUrl: "",
    webhookSignStyle: "CUSTOM",
    webhookPayloadTemplate: "",
    webhookSecret: "",
    smsProvider: "ALIYUN",
    smsAccessKeyId: "",
    settings: {} as Record<string, any>,
    smsAccessSecret: "",
    smsSignName: "",
    smsTemplateCode: "",
    smsAppId: "",
    smsRegion: "",
    enabled: true,
    remark: "",
  },
  createFn: async (values: Record<string, any>) => {
    const { password, webhookSecret, smsAccessSecret, ...data } =
      splitSmsComposite(values);
    return createNotificationChannel(data, password, webhookSecret, smsAccessSecret);
  },
  updateFn: (id: string, values: Record<string, any>) => {
    const { password, webhookSecret, smsAccessSecret, ...data } =
      splitSmsComposite(values);
    return updateNotificationChannel(
      id,
      data,
      password || undefined,
      webhookSecret || undefined,
      smsAccessSecret || undefined,
    );
  },
});

function splitSmsComposite(values: Record<string, any>): Record<string, any> {
  const { ...data } = values;
  if (String(data.type ?? "").startsWith("SMS@")) {
    data.smsProvider = String(data.type).split("@")[1];
    data.type = "SMS";
  }
  return data;
}

const extSchema = computed(() =>
  isExtType(drawer.formData.type)
    ? extSchemaOf(drawer.formData.type)
    : undefined,
);

const formRules = computed(() => ({
  name: [{ required: true, message: t("pages.notification_channel.requiredName"), trigger: "blur" }],
  password:
    isCreate.value && drawer.formData.type === "EMAIL"
      ? [{ required: true, message: t("pages.notification_channel.requiredPassword"), trigger: "blur" }]
      : [],
  webhookUrl: [],
  smsProvider:
    drawer.formData.type === "SMS"
      ? [{ required: true, message: t("pages.notification_channel.requiredSmsProvider"), trigger: "change" }]
      : [],
  smsAccessKeyId:
    drawer.formData.type === "SMS"
      ? [{ required: true, message: t("pages.notification_channel.requiredSmsAccessKeyId"), trigger: "blur" }]
      : [],
  smsAccessSecret:
    isCreate.value && drawer.formData.type === "SMS"
      ? [{ required: true, message: t("pages.notification_channel.requiredSmsAccessSecret"), trigger: "blur" }]
      : [],
  smsSignName:
    drawer.formData.type === "SMS"
      ? [{ required: true, message: t("pages.notification_channel.requiredSmsSignName"), trigger: "blur" }]
      : [],
  smsTemplateCode: [],
}));

function open(options: { create: boolean; row?: any }) {
  isCreate.value = options.create;
  drawer.open(options, (row: any) => {
    Object.assign(drawer.formData, {
      name: row.name || "",
      type:
        row.type === "SMS"
          ? `SMS@${row.smsProvider ?? "ALIYUN"}`
          : row.type || "EMAIL",
      settings: row.settings ? parseSettingsSafe(row.settings) : {},
      smtpHost: row.smtpHost || "",
      smtpPort: row.smtpPort ?? 587,
      smtpUsername: row.smtpUsername || "",
      smtpFrom: row.smtpFrom || "",
      smtpFromName: row.smtpFromName || "",
      smtpTls: row.smtpTls || "START_TLS",
      webhookUrl: row.webhookUrl || "",
      webhookSignStyle: row.webhookSignStyle || "CUSTOM",
      webhookPayloadTemplate: row.webhookPayloadTemplate || "",
      smsProvider: row.smsProvider || "ALIYUN",
      smsAccessKeyId: row.smsAccessKeyId || "",
      smsSignName: row.smsSignName || "",
      smsTemplateCode: row.smsTemplateCode || "",
      smsAppId: row.smsAppId || "",
      smsRegion: row.smsRegion || "",
      enabled: !!row.enabled,
      remark: row.remark || "",
    });
  });
}

defineExpose({ open });

function parseSettingsSafe(raw: string): Record<string, any> {
  try {
    const parsed = JSON.parse(raw);
    return typeof parsed === "object" && parsed !== null ? parsed : {};
  } catch {
    // 坏 JSON 容错返回空对象，动态表单按全空处理
    return {};
  }
}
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

.hint-banner {
  margin-bottom: 12px;
  padding: 8px 12px;
  border-radius: 6px;
  border: 1px solid var(--el-border-color-lighter);
  background-color: var(--el-fill-color-blank);
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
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
</style>
