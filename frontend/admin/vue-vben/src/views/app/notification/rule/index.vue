<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type {
  notificationservicev1_Channel as RuleChannel,
  notificationservicev1_EventType as RuleEventType,
  notificationservicev1_NotificationRule as NotificationRule,
} from '#/api';

import { computed, h, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { LucideFilePenLine, LucideTrash2, LucideZap } from '@vben/icons';
import { $t } from '@vben/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';

import { message, notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { useUserStore } from '@vben/stores';
import {
  TENANT_SUBSCRIBABLE_EVENT_KEYS,
  fetchListNotificationChannels,
  fetchListNotificationRules,
  fetchListUsers,
  NOTIFICATION_RULE_UPDATE_MASK,
  notificationRuleAsyncToColor,
  notificationRuleAsyncToName,
  notificationRuleChannelOptionList,
  notificationRuleChannelToColor,
  notificationRuleChannelToName,
  notificationRuleEnabledToColor,
  notificationRuleEnabledToName,
  notificationRuleEventTypeList,
  notificationRuleEventTypeToName,
  PaginationQuery,
  useCreateNotificationRule,
  useDeleteNotificationRule,
  useTestDispatchNotification,
  useUpdateNotificationRule,
} from '#/api';
import TableAddButton from '#/components/TableAddButton.vue';

/**
 * 通知路由规则管理（业务事件 → 投递渠道 + 派发方式）
 *
 * 这张表是投递时的唯一真相：改完这一行，下一次投递立刻按新路由走（服务端不缓存）。
 * 两个决定来自同一行，所以「渠道」与「派发方式」必须一起看：异步 = 请求入队即回，
 * 结论由队列回写台账；同步 = 当场拨号，接口的回话就是投递结论。
 *
 * 删掉一行 = 「这个事件不再通知」：服务端不会在下次启动补回来（播种只在空表时执行），
 * 但那条事件的调用会拿到「没有启用路由规则」的报错（不静默丢通知）。
 */

/**
 * 载荷模板的可引用变量清单。不写进词条：这些名字是接口契约的一部分（三种语言都不译），
 * 而且 vue-i18n 会把消息里的花括号当插值语法解析。
 */
const WEBHOOK_TEMPLATE_VARS = [
  'title',
  'content',
  'event_type',
  'timestamp',
  'sign',
  'nonce',
  'recipient_user_id',
  'related_id',
  'delivered_at',
]
  .map((name) => `{{${name}}}`)
  .join(' ');

const userStore = useUserStore();
const isPlatformAdmin = computed(
  () => (userStore.userInfo?.roles ?? []).includes('platform:admin'),
);

// 订阅者摘要：按渠道各归各位
function subscriberSummary(row: NotificationRule): string {
  switch (row.channel) {
    case 'INTERNAL':
      return row.userIds?.length ? row.userIds.map((id) => `#${id}`).join('、') : '-';
    case 'EMAIL':
      return row.emails?.length ? row.emails.join('、') : '-';
    case 'SMS':
      return row.phones?.length ? row.phones.join('、') : '-';
    case 'WEBHOOK':
      return row.webhookUrl || '-';
    default:
      return '-';
  }
}

const { mutateAsync: createRule } = useCreateNotificationRule();
const { mutateAsync: updateRule } = useUpdateNotificationRule();
const { mutateAsync: deleteRule } = useDeleteNotificationRule();
const { mutateAsync: testDispatch } = useTestDispatchNotification();

const formOptions = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Select',
      fieldName: 'eventType',
      label: $t('page.notificationRule.eventType'),
      componentProps: {
        options: computed(() =>
          isPlatformAdmin.value
            ? notificationRuleEventTypeList.value
            : notificationRuleEventTypeList.value.filter((it) =>
                (TENANT_SUBSCRIBABLE_EVENT_KEYS as string[]).includes(it.value),
              ),
        ),
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'channel',
      label: $t('page.notificationRule.channel'),
      componentProps: {
        options: notificationRuleChannelOptionList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'isAsync',
      label: $t('page.notificationRule.isAsync'),
      componentProps: {
        allowClear: true,
        options: [
          { label: $t('page.notificationRule.isAsyncOn'), value: true },
          { label: $t('page.notificationRule.isAsyncOff'), value: false },
        ],
        placeholder: $t('ui.placeholder.select'),
      },
    },
    {
      component: 'Select',
      fieldName: 'isEnabled',
      label: $t('page.notificationRule.isEnabled'),
      componentProps: {
        allowClear: true,
        options: [
          { label: $t('page.notificationRule.enabledOn'), value: true },
          { label: $t('page.notificationRule.enabledOff'), value: false },
        ],
        placeholder: $t('ui.placeholder.select'),
      },
    },
  ],
};

const gridOptions: VxeGridProps<NotificationRule> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: { isHover: true, keyField: 'id' },
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const values = (formValues ?? {}) as Record<string, any>;
        // 失败不在此捕获：抛出后由 use-vxe-grid 记日志并在页面上显示原因与重试入口，
        // 自己 catch 会把原因吞成「暂无数据」，还会跟内联错误态重复提示
        return fetchListNotificationRules(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            // 枚举字段只从下拉取完整值，不给模糊输入框（仓库铁律：ID/枚举不进 contains 搜索）
            formValues: {
              channel: values.channel,
              eventType: values.eventType,
              isAsync: values.isAsync,
              isEnabled: values.isEnabled,
            },
          }),
        );
      },
    },
  },
  columns: [
    {
      title: $t('page.notificationRule.eventType'),
      field: 'eventType',
      slots: { default: 'eventType' },
      minWidth: 140,
    },
    {
      title: $t('page.notificationRule.channel'),
      field: 'channel',
      slots: { default: 'channel' },
      width: 110,
    },
    {
      title: $t('page.notificationRule.subscribers'),
      field: 'subscribers',
      minWidth: 200,
      showOverflow: 'tooltip',
      formatter: ({ row }) => subscriberSummary(row),
    },
    {
      title: $t('page.notificationRule.isAsync'),
      field: 'isAsync',
      slots: { default: 'isAsync' },
      width: 110,
    },
    {
      title: $t('page.notificationRule.isEnabled'),
      field: 'isEnabled',
      slots: { default: 'isEnabled' },
      width: 100,
    },
    {
      title: $t('page.notificationRule.remark'),
      field: 'remark',
      minWidth: 220,
      showOverflow: 'tooltip',
      formatter: ({ cellValue }) => cellValue || '-',
    },
    {
      title: $t('page.notificationRule.updatedAt'),
      field: 'updatedAt',
      formatter: 'formatDateTime',
      width: 170,
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 230,
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

// 业务事件取值多，中文标签输不全，下拉开搜索按标签过滤
function filterSelectOption(input: string, option: any) {
  return String(option?.label ?? '')
    .toLowerCase()
    .includes(input.toLowerCase());
}

// 事件下拉按身份分集：租户管理员仅订阅类事件
const ruleEventTypeOptions = computed(() =>
  isPlatformAdmin.value
    ? notificationRuleEventTypeList.value
    : notificationRuleEventTypeList.value.filter((it) =>
        (TENANT_SUBSCRIBABLE_EVENT_KEYS as string[]).includes(it.value),
      ),
);

// ============ 创建/编辑 ============
const editOpen = ref(false);
const editMode = ref<'create' | 'edit'>('create');
const editSaving = ref(false);
const editingId = ref<string>();

const form = reactive<{
  channel?: RuleChannel;
  eventType?: RuleEventType;
  channelId?: string;
  isAsync: boolean;
  isEnabled: boolean;
  remark: string;
  webhookUrl: string;
  webhookSecret: string;
  webhookSignStyle: string;
  webhookPayloadTemplate: string;
  smsTemplateCode: string;
  userIds: string[];
  emails: string[];
  phones: string[];
}>({
  channel: undefined,
  eventType: undefined,
  channelId: undefined,
  isAsync: true,
  isEnabled: true,
  remark: '',
  webhookUrl: '',
  webhookSecret: '',
  webhookSignStyle: 'CUSTOM',
  webhookPayloadTemplate: '',
  smsTemplateCode: '',
  userIds: [],
  emails: [],
  phones: [],
});

const hasWebhookSecret = ref(false);
const smsChannelOptions = ref<{ value: string; label: string }[]>([]);
const userOptions = ref<{ value: string; label: string }[]>([]);

async function loadAuxData(channel?: RuleChannel) {
  try {
    if (channel === 'SMS' && smsChannelOptions.value.length === 0) {
      const resp = await fetchListNotificationChannels({ page: 1, pageSize: 200 });
      smsChannelOptions.value = (resp.items ?? [])
        .filter((c: any) => c.type === 'SMS')
        .map((c: any) => ({ value: String(c.id), label: `${c.name} (#${c.id})` }));
    }
    if (channel === 'INTERNAL' && userOptions.value.length === 0) {
      const resp = await fetchListUsers(new PaginationQuery({ paging: { page: 1, pageSize: 500 } }));
      userOptions.value = (resp.items ?? []).map((u: any) => ({
        value: String(u.id),
        label: u.nickname ? `${u.nickname} (#${u.id})` : `#${u.id}`,
      }));
    }
  } catch (error) {
    console.error('[notification-rule] load auxiliary data failed', error);
  }
}

function resetForm() {
  form.eventType = undefined;
  form.channel = isPlatformAdmin.value ? 'EMAIL' : 'WEBHOOK';
  form.channelId = undefined;
  form.isAsync = true;
  form.isEnabled = true;
  form.remark = '';
  form.webhookUrl = '';
  form.webhookSecret = '';
  form.webhookSignStyle = 'CUSTOM';
  form.webhookPayloadTemplate = '';
  form.smsTemplateCode = '';
  form.userIds = [];
  form.emails = [];
  form.phones = [];
  hasWebhookSecret.value = false;
}

function openCreate() {
  editMode.value = 'create';
  editingId.value = undefined;
  resetForm();
  loadAuxData(form.channel);
  editOpen.value = true;
}

function openEdit(row: NotificationRule) {
  editMode.value = 'edit';
  editingId.value = row.id;
  form.eventType = row.eventType;
  form.channel = row.channel;
  form.channelId = row.channelId ? String(row.channelId) : undefined;
  form.isAsync = !!row.isAsync;
  form.isEnabled = !!row.isEnabled;
  form.remark = row.remark || '';
  form.webhookUrl = row.webhookUrl || '';
  // 密钥读视图不下发（只有 hasWebhookSecret 标志）——编辑留空 = 保留已存值
  hasWebhookSecret.value = !!row.hasWebhookSecret;
  form.webhookSecret = '';
  form.webhookSignStyle = row.webhookSignStyle || 'CUSTOM';
  form.webhookPayloadTemplate = row.webhookPayloadTemplate || '';
  form.smsTemplateCode = row.smsTemplateCode || '';
  form.userIds = (row.userIds ?? []).map(String);
  form.emails = row.emails ?? [];
  form.phones = row.phones ?? [];
  loadAuxData(form.channel);
  editOpen.value = true;
}

async function handleSave() {
  if (!form.eventType) {
    message.error($t('page.notificationRule.requiredEventType'));
    return;
  }
  if (!form.channel) {
    message.error($t('page.notificationRule.requiredChannel'));
    return;
  }
  // 参数跟着规则走：WEBHOOK 地址 / 短信模板 ID 是规则行的必填项（渠道行只留账号与签名）
  if (form.channel === 'WEBHOOK' && !form.webhookUrl) {
    message.error($t('page.notificationRule.requiredWebhookUrl'));
    return;
  }
  if (form.channel === 'SMS' && !form.smsTemplateCode) {
    message.error($t('page.notificationRule.requiredSmsTemplateCode'));
    return;
  }

  editSaving.value = true;
  try {
    // CRUD 的请求体必须包 data；掩码见 NOTIFICATION_RULE_UPDATE_MASK，
    // eventType 不在其中（改事件类型等于换路由）；webhookSecret 不进掩码
    //（非空才覆盖——编辑留空 = 保留已存密钥）
    const data: any = {
      channel: form.channel,
      eventType: form.eventType,
      channelId: form.channelId || undefined,
      isAsync: form.isAsync,
      isEnabled: form.isEnabled,
      remark: form.remark,
      webhookUrl: form.channel === 'WEBHOOK' ? form.webhookUrl : undefined,
      webhookSignStyle: form.channel === 'WEBHOOK' ? form.webhookSignStyle : undefined,
      webhookPayloadTemplate:
        form.channel === 'WEBHOOK' ? form.webhookPayloadTemplate : undefined,
      smsTemplateCode: form.channel === 'SMS' ? form.smsTemplateCode : undefined,
      userIds: form.channel === 'INTERNAL' ? form.userIds : undefined,
      emails: form.channel === 'EMAIL' ? form.emails : undefined,
      phones: form.channel === 'SMS' ? form.phones : undefined,
    };
    if (form.channel === 'WEBHOOK' && form.webhookSecret) {
      data.webhookSecret = form.webhookSecret;
    }
    if (editMode.value === 'create') {
      await createRule({ data });
      message.success($t('page.notificationRule.createSuccess'));
    } else if (editingId.value) {
      await updateRule({
        data,
        id: editingId.value,
        updateMask: NOTIFICATION_RULE_UPDATE_MASK,
      });
      message.success($t('page.notificationRule.updateSuccess'));
    }
    editOpen.value = false;
    await gridApi.reload();
  } catch (error: any) {
    console.error('[notification-rule] save failed', error);
    message.error(error?.message || $t('page.notificationRule.saveFailed'));
  } finally {
    editSaving.value = false;
  }
}

// ============ 删除 ============
async function handleDelete(row: NotificationRule) {
  try {
    await deleteRule({ id: row.id });
    notification.success({ message: $t('page.notificationRule.deleteSuccess') });
    await gridApi.reload();
  } catch (error: any) {
    console.error('[notification-rule] delete failed', error);
    notification.error({
      message: error?.message || $t('page.notificationRule.deleteFailed'),
    });
  }
}

// ============ 测试投递 ============
const testOpen = ref(false);
const testSaving = ref(false);
const testRule = ref<NotificationRule>();
const testTargetValue = ref('');

function openTestDispatch(row: NotificationRule) {
  testRule.value = row;
  testTargetValue.value = '';
  testOpen.value = true;
}

/* 操作列描述符：编辑 + 测试投递（站内信规则不给：它需要一条真实的消息本体，
   填个收件人 ID 测不出东西）+ 删除，非站内信三钮全行内 */
function buildRowActions(row: NotificationRule): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: openEdit,
    },
    {
      key: 'test-dispatch',
      label: $t('page.notificationRule.testDispatch'),
      icon: h(LucideZap),
      hidden: row.channel === 'INTERNAL',
      tooltip: $t('page.notificationRule.testDispatchHint'),
      onClick: openTestDispatch,
    },
    {
      key: 'delete',
      label: $t('page.notificationRule.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: { title: $t('page.notificationRule.deleteConfirm') },
      onClick: handleDelete,
    },
  ];
}

async function handleTestDispatch() {
  const id = testRule.value?.id;
  if (!id) return;

  testSaving.value = true;
  try {
    // 这个 RPC 是 body:"*" 的自定义路由，请求体扁平：{ id, target }。
    // 照 CRUD 那样包一层 { data: {...} } 会被 protojson 当未知字段丢掉——
    // 接口照样 200，服务端收到的却是空 id，报出来的错看着像前端没传 ID。
    const resp = await testDispatch({
      id,
      target: testTargetValue.value || undefined,
    });
    // 异步规则回的是 SENDING：这次只是「已交给队列」，说「已投递」会把它读成已经送达
    notification.success({
      message:
        resp.status === 'SENDING'
          ? $t('page.notificationRule.testDispatchQueued', {
              id: resp.deliveryId,
            })
          : $t('page.notificationRule.testDispatchSent', {
              id: resp.deliveryId,
            }),
    });
    testOpen.value = false;
  } catch (error: any) {
    console.error('[notification-rule] test dispatch failed', error);
    notification.error({
      message:
        error?.message || $t('page.notificationRule.testDispatchFailed'),
    });
  } finally {
    testSaving.value = false;
  }
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('page.notificationRule.moduleName')">
      <template #toolbar-tools>
        <TableAddButton @click="openCreate" />
      </template>
      <template #eventType="{ row }">
        {{ notificationRuleEventTypeToName(row.eventType) || '-' }}
      </template>
      <template #channel="{ row }">
        <a-tag v-if="row.channel" :color="notificationRuleChannelToColor(row.channel)">
          {{ notificationRuleChannelToName(row.channel) }}
        </a-tag>
        <template v-else>-</template>
      </template>
      <template #isAsync="{ row }">
        <a-tag :color="notificationRuleAsyncToColor(row.isAsync)">
          {{ notificationRuleAsyncToName(row.isAsync) }}
        </a-tag>
      </template>
      <template #isEnabled="{ row }">
        <a-tag :color="notificationRuleEnabledToColor(row.isEnabled)">
          {{ notificationRuleEnabledToName(row.isEnabled) }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions(row)" />
      </template>
    </Grid>

    <!-- 创建/编辑 -->
    <a-drawer
      v-model:open="editOpen"
      :title="
        editMode === 'create'
          ? $t('page.notificationRule.create')
          : $t('page.notificationRule.edit')
      "
      destroy-on-close
      :width="560"
    >
      <a-form layout="vertical" class="pt-2">
        <a-form-item :label="$t('page.notificationRule.eventType')" required>
          <!-- 编辑态禁改：改事件类型等于换一条路由，删旧建新才说得清 -->
          <a-select
            v-model:value="form.eventType"
            :disabled="editMode === 'edit'"
            :filter-option="filterSelectOption"
            :placeholder="$t('ui.placeholder.select')"
            show-search
          >
            <a-select-option
              v-for="item in ruleEventTypeOptions"
              :key="item.value"
              :value="item.value"
            >
              {{ item.label }}
            </a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item :label="$t('page.notificationRule.channel')" required>
          <a-select
            v-model:value="form.channel"
            :placeholder="$t('ui.placeholder.select')"
            @change="(v: any) => loadAuxData(v)"
          >
            <a-select-option
              v-for="item in notificationRuleChannelOptionList"
              :key="item.value"
              :value="item.value"
            >
              {{ item.label }}
            </a-select-option>
          </a-select>
        </a-form-item>

        <!-- 渠道参数 + 订阅者：按渠道各归各位 -->
        <template v-if="form.channel === 'WEBHOOK'">
          <a-form-item :label="$t('page.notificationRule.webhookUrl')" required>
            <a-input v-model:value="form.webhookUrl" placeholder="https://..." />
            <div class="field-tip">{{ $t('page.notificationRule.webhookUrlHint') }}</div>
          </a-form-item>
          <a-form-item :label="$t('page.notificationRule.webhookSecret')">
            <a-input-password
              v-model:value="form.webhookSecret"
              :placeholder="
                editMode === 'edit' && hasWebhookSecret
                  ? $t('page.notificationRule.webhookSecretKeep')
                  : ''
              "
            />
          </a-form-item>
          <a-form-item :label="$t('page.notificationRule.webhookSignStyle')">
            <a-select v-model:value="form.webhookSignStyle">
              <a-select-option
                v-for="s in ['CUSTOM', 'NONE', 'DINGTALK', 'FEISHU', 'WECOM']"
                :key="s"
                :value="s"
              >
                {{ s }}
              </a-select-option>
            </a-select>
          </a-form-item>
          <a-form-item :label="$t('page.notificationRule.webhookPayloadTemplate')">
            <a-textarea
              v-model:value="form.webhookPayloadTemplate"
              :rows="3"
              placeholder='{"msgtype":"text","text":{"content":"{{title}}"}}'
            />
            <div class="field-tip">
              {{ $t('page.notificationRule.webhookPayloadTemplateHint', { vars: WEBHOOK_TEMPLATE_VARS }) }}
            </div>
          </a-form-item>
        </template>
        <template v-else-if="form.channel === 'SMS'">
          <a-form-item :label="$t('page.notificationRule.smsChannel')">
            <a-select
              v-model:value="form.channelId"
              allow-clear
              :filter-option="filterSelectOption"
              :placeholder="$t('page.notificationRule.smsChannelHint')"
              show-search
            >
              <a-select-option
                v-for="c in smsChannelOptions"
                :key="c.value"
                :value="c.value"
              >
                {{ c.label }}
              </a-select-option>
            </a-select>
          </a-form-item>
          <a-form-item :label="$t('page.notificationRule.smsTemplateCode')" required>
            <a-input
              v-model:value="form.smsTemplateCode"
              :placeholder="$t('page.notificationRule.smsTemplateCodeHint')"
            />
            <div class="field-tip">{{ $t('page.notificationRule.smsTemplateCodeHint') }}</div>
          </a-form-item>
          <a-form-item :label="$t('page.notificationRule.subscriberPhones')" required>
            <a-select
              v-model:value="form.phones"
              mode="tags"
              :open="false"
              :token-separators="[',', ' ']"
            />
          </a-form-item>
        </template>
        <template v-else-if="form.channel === 'INTERNAL'">
          <a-form-item :label="$t('page.notificationRule.subscriberUsers')" required>
            <a-select
              v-model:value="form.userIds"
              mode="multiple"
              :filter-option="filterSelectOption"
              :placeholder="$t('ui.placeholder.select')"
              show-search
            >
              <a-select-option
                v-for="u in userOptions"
                :key="u.value"
                :value="u.value"
              >
                {{ u.label }}
              </a-select-option>
            </a-select>
          </a-form-item>
        </template>
        <template v-else-if="form.channel === 'EMAIL'">
          <a-form-item :label="$t('page.notificationRule.subscriberEmails')" required>
            <a-select
              v-model:value="form.emails"
              mode="tags"
              :open="false"
              :token-separators="[',', ' ']"
            />
          </a-form-item>
        </template>
        <a-form-item
          :label="$t('page.notificationRule.isAsync')"
          :help="$t('page.notificationRule.isAsyncHint')"
        >
          <a-switch v-model:checked="form.isAsync" />
        </a-form-item>
        <a-form-item
          :label="$t('page.notificationRule.isEnabled')"
          :help="$t('page.notificationRule.isEnabledHint')"
        >
          <a-switch v-model:checked="form.isEnabled" />
        </a-form-item>
        <a-form-item :label="$t('page.notificationRule.remark')">
          <a-textarea v-model:value="form.remark" :rows="2" />
        </a-form-item>
      </a-form>
          <template #footer>
        <a-space style="display: flex; justify-content: flex-end">
          <a-button @click="editOpen = false">{{ $t('ui.button.cancel') }}</a-button>
          <a-button type="primary" :loading="editSaving" @click="handleSave">
            {{ $t('ui.button.ok') }}
          </a-button>
        </a-space>
      </template>
</a-drawer>

    <!-- 测试投递 -->
    <a-modal
      v-model:open="testOpen"
      :title="
        $t('page.notificationRule.testDispatchTitle', {
          event: notificationRuleEventTypeToName(testRule?.eventType),
        })
      "
      :confirm-loading="testSaving"
      destroy-on-close
      @ok="handleTestDispatch"
    >
      <a-form layout="vertical" class="pt-2">
        <a-form-item
          :label="$t('page.notificationRule.testTarget')"
          :help="$t('page.notificationRule.testTargetHint')"
        >
          <a-input
            v-model:value="testTargetValue"
            :placeholder="$t('page.notificationRule.testTargetPlaceholder')"
          />
        </a-form-item>
      </a-form>
    </a-modal>
  </Page>
</template>
