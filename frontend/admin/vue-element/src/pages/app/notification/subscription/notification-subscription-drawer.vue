<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-width="120px"
      class="drawer-form"
    >
      <ElFormItem :label="t('pages.notification_subscription.eventType')" prop="eventType">
        <!-- 编辑态 eventType 不可改：换事件类型等于换一份名单，删旧建新才说得清 -->
        <ElSelect
          v-model="formData.eventType"
          :disabled="!isCreate"
          :placeholder="t('pages.notification_subscription.requiredEventType')"
          style="width: 100%"
        >
          <ElOption
            v-for="item in notificationSubscriptionEventTypeList"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </ElSelect>
      </ElFormItem>

      <ElFormItem :label="t('pages.notification_subscription.channel')" prop="channel">
        <ElSelect
          v-model="formData.channel"
          :placeholder="t('pages.notification_subscription.requiredChannel')"
          style="width: 100%"
        >
          <ElOption
            v-for="item in channelOptions"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </ElSelect>
      </ElFormItem>

      <!-- 受众三档按渠道切换：一行只允许一种真相源（与后端校验同口径） -->
      <ElFormItem
        v-if="formData.channel === 'INTERNAL'"
        :label="t('pages.notification_subscription.audienceUsers')"
        prop="userIds"
      >
        <ElSelect
          v-model="formData.userIds"
          multiple
          filterable
          :placeholder="t('pages.notification_subscription.audienceUsersPlaceholder')"
          style="width: 100%"
        >
          <ElOption
            v-for="item in userOptions"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </ElSelect>
      </ElFormItem>

      <ElFormItem
        v-else-if="formData.channel === 'EMAIL'"
        :label="t('pages.notification_subscription.audienceEmails')"
        prop="emails"
      >
        <!-- tags 输入：ElSelect + allow-create 无预设项即自由输入，回车/逗号成签 -->
        <ElSelect
          v-model="formData.emails"
          multiple
          filterable
          allow-create
          default-first-option
          :placeholder="t('pages.notification_subscription.audienceEmailsPlaceholder')"
          :reserve-keyword="false"
          style="width: 100%"
        />
      </ElFormItem>

      <ElFormItem
        v-else-if="formData.channel === 'WEBHOOK'"
        prop="channelId"
      >
        <template #label>
          <span class="label-with-tip">
            {{ t("pages.notification_subscription.audienceWebhook") }}
            <ElTooltip :content="t('pages.notification_subscription.audienceWebhookHint')" placement="top">
              <ElIcon class="label-tip-icon"><QuestionFilled /></ElIcon>
            </ElTooltip>
          </span>
        </template>
        <ElSelect
          v-model="formData.channelId"
          :placeholder="t('pages.notification_subscription.audienceWebhookPlaceholder')"
          style="width: 100%"
        >
          <ElOption
            v-for="item in webhookChannels"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </ElSelect>
      </ElFormItem>

      <ElFormItem prop="isEnabled">
        <template #label>
          <span class="label-with-tip">
            {{ t("pages.notification_subscription.isEnabled") }}
            <ElTooltip :content="t('pages.notification_subscription.isEnabledHint')" placement="top">
              <ElIcon class="label-tip-icon"><QuestionFilled /></ElIcon>
            </ElTooltip>
          </span>
        </template>
        <ElSwitch v-model="formData.isEnabled" />
      </ElFormItem>

      <ElFormItem :label="t('pages.notification_subscription.remark')" prop="remark">
        <ElInput v-model="formData.remark" type="textarea" :rows="2" />
      </ElFormItem>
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
import { computed, reactive, ref } from "vue";
import {
  ElButton,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElMessage,
  ElOption,
  ElSelect,
  ElSwitch,
  ElTooltip
} from "element-plus";
import { QuestionFilled } from "@element-plus/icons-vue";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import type {
  notificationservicev1_Channel,
  notificationservicev1_EventType,
  notificationservicev1_NotificationSubscription
} from "@/api/generated/admin/service/v1";
import { useI18n } from "@go-wind/admin-element";
import { DRAWER_WIDTH } from "@/constants";
import {
  notificationSubscriptionChannelList,
  notificationSubscriptionEventTypeList,
  useCreateNotificationSubscription,
  useUpdateNotificationSubscription
} from "@/api/composables";

const props = defineProps<{
  /** 用户/渠道名称映射由列表页传入（页内已建索引，抽屉不复拉） */
  userLabels: Map<number, string>;
  webhookChannels: { label: string; value: string }[];
}>();

const emit = defineEmits<{
  success: [];
}>();

const { t } = useI18n();

const { mutateAsync: createSubscription } = useCreateNotificationSubscription();
const { mutateAsync: updateSubscription } = useUpdateNotificationSubscription();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<string>();
const formRef = ref();

const formData = reactive({
  eventType: "" as notificationservicev1_EventType | "",
  channel: "INTERNAL" as notificationservicev1_Channel,
  userIds: [] as string[],
  emails: [] as string[],
  channelId: "",
  isEnabled: true,
  remark: ""
});

const formRules = {
  eventType: [
    { required: true, message: t("pages.notification_subscription.requiredEventType"), trigger: "change" }
  ],
  channel: [
    { required: true, message: t("pages.notification_subscription.requiredChannel"), trigger: "change" }
  ],
  userIds: [
    {
      required: true,
      validator: (_rule: any, value: string[], callback: (err?: Error) => void) => {
        formData.channel === "INTERNAL" && (!value || value.length === 0)
          ? callback(new Error(t("pages.notification_subscription.requiredAudience")))
          : callback();
      },
      trigger: "change"
    }
  ],
  emails: [
    {
      required: true,
      validator: (_rule: any, value: string[], callback: (err?: Error) => void) => {
        if (formData.channel !== "EMAIL") return callback();
        if (!value || value.length === 0) return callback(new Error(t("pages.notification_subscription.requiredAudience")));
        const bad = value.find((mail) => !mail.includes("@") || /\s/.test(mail));
        bad ? callback(new Error(t("pages.notification_subscription.invalidEmail", { mail: bad }))) : callback();
      },
      trigger: "change"
    }
  ],
  channelId: [
    {
      required: true,
      validator: (_rule: any, value: string, callback: (err?: Error) => void) => {
        formData.channel === "WEBHOOK" && !value
          ? callback(new Error(t("pages.notification_subscription.requiredAudience")))
          : callback();
      },
      trigger: "change"
    }
  ]
};

const title = computed(() =>
  isCreate.value ? t("pages.notification_subscription.create") : t("pages.notification_subscription.edit")
);

/** 用户下拉选项：名称映射由列表页传入，抽屉只做 id→label 投影 */
const userOptions = computed(() =>
  [...props.userLabels.entries()].map(([value, label]) => ({ value: String(value), label }))
);

/** 渠道选项：广播已覆盖全部站内信收件人，INTERNAL_MESSAGE 事件不提供 INTERNAL 渠道
 * （后端也会拒绝，但表单不该摆一个必失败的组合） */
const channelOptions = computed(() =>
  formData.eventType === "INTERNAL_MESSAGE"
    ? notificationSubscriptionChannelList.value.filter((item) => item.value !== "INTERNAL")
    : notificationSubscriptionChannelList.value
);

function resetForm() {
  formData.eventType = "";
  formData.channel = "INTERNAL";
  formData.userIds = [];
  formData.emails = [];
  formData.channelId = "";
  formData.isEnabled = true;
  formData.remark = "";
  formRef.value?.clearValidate();
}

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open(options: { create: boolean; row?: notificationservicev1_NotificationSubscription }) {
  visible.value = true;
  isCreate.value = options.create;
  currentId.value = options.row?.id;
  resetForm();

  if (!options.create && options.row) {
    // 只回填表单声明的字段：id/createdAt/updatedAt 是服务端字段，灌进 formData 会被当作 data 发出去
    formData.eventType = options.row.eventType ?? "";
    formData.channel = options.row.channel ?? "INTERNAL";
    formData.userIds = (options.row.userIds ?? []).map(String);
    formData.emails = options.row.emails ?? [];
    formData.channelId = options.row.channelId ? String(options.row.channelId) : "";
    formData.isEnabled = !!options.row.isEnabled;
    formData.remark = options.row.remark ?? "";
  }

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

  // 只发可写字段：eventType 编辑态不可改（掩码里也没有）
  const data: notificationservicev1_NotificationSubscription = {
    eventType: formData.eventType || undefined,
    channel: formData.channel,
    userIds: formData.channel === "INTERNAL" && formData.userIds.length ? formData.userIds : undefined,
    emails: formData.channel === "EMAIL" && formData.emails.length ? formData.emails : undefined,
    channelId: formData.channel === "WEBHOOK" && formData.channelId ? formData.channelId : undefined,
    isEnabled: !!formData.isEnabled,
    remark: formData.remark
  };

  try {
    submitLoading.value = true;
    if (isCreate.value) {
      await createSubscription({ data });
      ElMessage.success(t("pages.notification_subscription.createSuccess"));
    } else if (currentId.value !== undefined) {
      await updateSubscription({ id: currentId.value, data });
      ElMessage.success(t("pages.notification_subscription.updateSuccess"));
    }
    emit("success");
    handleClose();
  } catch (error: any) {
    // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
    console.error("save notification subscription failed", error);
    ElMessage.error(error?.message || t("pages.notification_subscription.saveFailed"));
  } finally {
    submitLoading.value = false;
  }
}

defineExpose({ open });
</script>

<style lang="scss" scoped>
.drawer-form {
  padding-right: 10px;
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
