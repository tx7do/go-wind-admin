<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type {
  notificationservicev1_Channel as RuleChannel,
  notificationservicev1_EventType as RuleEventType,
  notificationservicev1_NotificationRule as NotificationRule,
} from '#/api';

import { computed, h, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import {
  LucideCheck,
  LucideCopy,
  LucideFilePenLine,
  LucideInfo,
  LucidePlus,
  LucideTrash2,
  LucideZap,
} from '@vben/icons';
import { $t } from '@vben/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';

import { message, notification, Segmented, Tag, Tooltip } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { useUserStore } from '@vben/stores';
import {
  EXT_GROUP_LABELS,
  fetchListChannelSchemas,
  type NotificationChannelSchema,
} from '#/api/composables/notification-channel-schema';
import {
  TENANT_SUBSCRIBABLE_EVENT_KEYS,
  fetchListNotificationChannels,
  fetchListNotificationRules,
  fetchListUsers,
  NOTIFICATION_RULE_UPDATE_MASK,
  notificationRuleAsyncToColor,
  notificationRuleAsyncToName,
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

// ---- 扩展渠道 schema（渠道下拉分组的数据源）----
const extSchemas = ref<NotificationChannelSchema[]>([]);
fetchListChannelSchemas()
  .then((items) => {
    extSchemas.value = items;
  })
  .catch((error) => {
    console.error('[notification-rule] fetch channel schemas failed:', error);
  });

const extGroupedOptions = computed(() => {
  const groups = new Map<string, { label: string; value: string }[]>();
  for (const s of extSchemas.value) {
    const g = String(s.group || 'EXT');
    if (!groups.has(g)) groups.set(g, []);
    groups.get(g)!.push({
      label: String(s.label ?? s.type ?? ''),
      value: String(s.type ?? ''),
    });
  }
  return [...groups.entries()].map(([group, options]) => ({
    label: EXT_GROUP_LABELS[group] ?? group,
    options,
  }));
});

const channelSelectOptions = computed(() => [
  ...(['EMAIL', 'WEBHOOK', 'INTERNAL', 'SMS'] as const).map((value) => ({
    value,
    label: notificationRuleChannelToName(value),
  })),
  ...extGroupedOptions.value,
]);

const copiedKey = ref<string>();
let copiedTimer: ReturnType<typeof setTimeout> | undefined;

async function copyWebhookUrl(key: string | undefined, url: string) {
  try {
    await navigator.clipboard.writeText(url);
    copiedKey.value = key;
    if (copiedTimer) clearTimeout(copiedTimer);
    copiedTimer = setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = undefined;
    }, 1500);
  } catch (error) {
    console.error('[notification-rule] copy webhook url failed', error);
  }
}

const isAsyncOptions = computed(() => [
  { label: notificationRuleAsyncToName(true), value: 'async' },
  { label: notificationRuleAsyncToName(false), value: 'sync' },
]);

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
        options: channelSelectOptions,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          String(option?.label ?? '')
            .toLowerCase()
            .includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'isAsync',
      label: $t('page.notificationRule.isAsync'),
      help: $t('page.notificationRule.isAsyncHint'),
      componentProps: {
        allowClear: true,
        options: computed(() => [
          { label: notificationRuleAsyncToName(true), value: true },
          { label: notificationRuleAsyncToName(false), value: false },
        ]),
        placeholder: $t('ui.placeholder.select'),
      },
    },
    {
      component: 'Select',
      fieldName: 'isEnabled',
      label: $t('page.notificationRule.isEnabled'),
      help: $t('page.notificationRule.isEnabledHint'),
      componentProps: {
        allowClear: true,
        options: computed(() => [
          { label: notificationRuleEnabledToName(true), value: true },
          { label: notificationRuleEnabledToName(false), value: false },
        ]),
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
      width: 140,
    },
    {
      title: $t('page.notificationRule.subscribers'),
      field: 'subscribers',
      minWidth: 220,
      slots: { default: 'subscribers' },
    },
    {
      title: $t('page.notificationRule.isAsync'),
      field: 'isAsync',
      slots: { default: 'isAsync', header: 'isAsyncHeader' },
      width: 120,
    },
    {
      title: $t('page.notificationRule.isEnabled'),
      field: 'isEnabled',
      slots: { default: 'isEnabled', header: 'isEnabledHeader' },
      width: 110,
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
      slots: { default: 'updatedAt' },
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

const isAsyncSegment = computed<'async' | 'sync'>({
  get: () => (form.isAsync ? 'async' : 'sync'),
  set: (v) => {
    form.isAsync = v === 'async';
  },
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
      label: $t('page.notificationRule.shortEdit'),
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
        <a-button
          type="primary"
          class="mr-2 whitespace-nowrap"
          @click="openCreate"
        >
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </a-button>
      </template>
      <template #eventType="{ row }">
        {{ notificationRuleEventTypeToName(row.eventType) || '-' }}
      </template>
      <template #isAsyncHeader>
        <span class="inline-flex items-center gap-1">
          <span>{{ $t('page.notificationRule.isAsync') }}</span>
          <Tooltip :title="$t('page.notificationRule.isAsyncHint')">
            <LucideInfo class="size-3.5 cursor-help text-slate-400" />
          </Tooltip>
        </span>
      </template>
      <template #isEnabledHeader>
        <span class="inline-flex items-center gap-1">
          <span>{{ $t('page.notificationRule.isEnabled') }}</span>
          <Tooltip :title="$t('page.notificationRule.isEnabledHint')">
            <LucideInfo class="size-3.5 cursor-help text-slate-400" />
          </Tooltip>
        </span>
      </template>
      <template #channel="{ row }">
        <Tag
          v-if="row.channel"
          :color="notificationRuleChannelToColor(row.channel)"
          class="m-0"
        >
          {{ notificationRuleChannelToName(row.channel) }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #subscribers="{ row }">
        <div
          v-if="row.channel === 'INTERNAL' && row.userIds?.length"
          class="flex flex-wrap gap-1"
        >
          <span
            v-for="id in row.userIds"
            :key="id"
            class="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs text-slate-600 dark:text-slate-300"
          >
            #{{ id }}
          </span>
        </div>
        <span
          v-else-if="row.channel === 'EMAIL' && row.emails?.length"
          class="font-mono text-xs"
        >
          {{ row.emails.join('、') }}
        </span>
        <span
          v-else-if="row.channel === 'SMS' && row.phones?.length"
          class="font-mono text-xs"
        >
          {{ row.phones.join('、') }}
        </span>
        <div
          v-else-if="row.channel === 'WEBHOOK' && row.webhookUrl"
          class="flex min-w-0 items-center gap-1.5 text-xs"
        >
          <Tooltip :title="row.webhookUrl">
            <span
              class="max-w-[190px] truncate font-mono text-slate-700 dark:text-slate-200"
            >
              {{ row.webhookUrl }}
            </span>
          </Tooltip>
          <button
            type="button"
            class="inline-flex shrink-0 cursor-pointer items-center rounded p-0.5 text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-200"
            :aria-label="row.webhookUrl"
            @click.stop="copyWebhookUrl(row.id, row.webhookUrl)"
          >
            <LucideCheck
              v-if="copiedKey === row.id"
              class="size-3.5 text-emerald-500"
            />
            <LucideCopy v-else class="size-3.5" />
          </button>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>
      <template #isAsync="{ row }">
        <Tag :color="notificationRuleAsyncToColor(row.isAsync)" class="m-0">
          {{ notificationRuleAsyncToName(row.isAsync) }}
        </Tag>
      </template>
      <template #isEnabled="{ row }">
        <Tag :color="notificationRuleEnabledToColor(row.isEnabled)" class="m-0">
          {{ notificationRuleEnabledToName(row.isEnabled) }}
        </Tag>
      </template>
      <template #updatedAt="{ row }">
        <span v-if="row.updatedAt" class="font-mono text-xs tabular-nums">
          {{ row.updatedAt }}
        </span>
        <span v-else class="text-slate-400">-</span>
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
      :width="680"
    >
      <a-form layout="vertical" class="pt-1">
        <!-- 卡片 1：路由规则 -->
        <div
          class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            {{ $t('page.notificationRule.sectionRoute') }}
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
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
                :filter-option="filterSelectOption"
                :options="channelSelectOptions"
                :placeholder="$t('ui.placeholder.select')"
                show-search
                @change="(v: any) => loadAuxData(v)"
              />
            </a-form-item>
          </div>
          <a-form-item
            :label="$t('page.notificationRule.isAsync')"
            :help="$t('page.notificationRule.isAsyncHint')"
          >
            <Segmented
              v-model:value="isAsyncSegment"
              block
              :options="isAsyncOptions"
            />
          </a-form-item>
        </div>

        <!-- 卡片 2：渠道参数与订阅者 -->
        <div
          v-if="
            form.channel === 'WEBHOOK' ||
            form.channel === 'SMS' ||
            form.channel === 'INTERNAL' ||
            form.channel === 'EMAIL'
          "
          class="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            {{ $t('page.notificationRule.sectionTarget') }}
          </div>
          <template v-if="form.channel === 'WEBHOOK'">
            <a-form-item
              :label="$t('page.notificationRule.webhookUrl')"
              :help="$t('page.notificationRule.webhookUrlHint')"
              required
            >
              <a-input
                v-model:value="form.webhookUrl"
                placeholder="https://..."
                class="font-mono"
              />
            </a-form-item>
            <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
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
            </div>
            <a-form-item
              :label="$t('page.notificationRule.webhookPayloadTemplate')"
              :help="
                $t('page.notificationRule.webhookPayloadTemplateHint', {
                  vars: WEBHOOK_TEMPLATE_VARS,
                })
              "
            >
              <a-textarea
                v-model:value="form.webhookPayloadTemplate"
                :auto-size="{ minRows: 3, maxRows: 6 }"
                style="resize: none"
                class="font-mono"
                placeholder='{"msgtype":"text","text":{"content":"{{title}}"}}'
              />
            </a-form-item>
          </template>
          <template v-else-if="form.channel === 'SMS'">
            <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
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
              <a-form-item
                :label="$t('page.notificationRule.smsTemplateCode')"
                :help="$t('page.notificationRule.smsTemplateCodeHint')"
                required
              >
                <a-input
                  v-model:value="form.smsTemplateCode"
                  :placeholder="$t('page.notificationRule.smsTemplateCodeHint')"
                  class="font-mono"
                />
              </a-form-item>
            </div>
            <a-form-item
              :label="$t('page.notificationRule.subscriberPhones')"
              required
            >
              <a-select
                v-model:value="form.phones"
                mode="tags"
                :open="false"
                :token-separators="[',', ' ']"
              />
            </a-form-item>
          </template>
          <template v-else-if="form.channel === 'INTERNAL'">
            <a-form-item
              :label="$t('page.notificationRule.subscriberUsers')"
              required
            >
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
            <a-form-item
              :label="$t('page.notificationRule.subscriberEmails')"
              required
            >
              <a-select
                v-model:value="form.emails"
                mode="tags"
                :open="false"
                :token-separators="[',', ' ']"
              />
            </a-form-item>
          </template>
        </div>

        <!-- 卡片 3：状态与备注 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            {{ $t('page.notificationRule.sectionStatus') }}
          </div>
          <a-form-item
            :label="$t('page.notificationRule.isEnabled')"
            :help="$t('page.notificationRule.isEnabledHint')"
          >
            <a-switch v-model:checked="form.isEnabled" />
          </a-form-item>
          <a-form-item :label="$t('page.notificationRule.remark')">
            <a-textarea
              v-model:value="form.remark"
              :auto-size="{ minRows: 2, maxRows: 4 }"
              style="resize: none"
            />
          </a-form-item>
        </div>
      </a-form>
      <template #footer>
        <a-space style="display: flex; justify-content: flex-end">
          <a-button @click="editOpen = false">{{
            $t('ui.button.cancel')
          }}</a-button>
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
      :width="480"
      :ok-text="$t('page.notificationRule.testDispatch')"
      :confirm-loading="testSaving"
      destroy-on-close
      @ok="handleTestDispatch"
    >
      <div
        class="mb-3 mt-1 rounded-md border border-slate-300/40 bg-slate-500/5 px-3 py-2 text-xs text-slate-500 dark:border-[#243247] dark:bg-[#0f172a]/55 dark:text-slate-400"
      >
        {{ $t('page.notificationRule.testDispatchHint') }}
      </div>
      <a-form layout="vertical">
        <a-form-item :label="$t('page.notificationRule.testTarget')">
          <a-input
            v-model:value="testTargetValue"
            allow-clear
            :placeholder="$t('page.notificationRule.testTargetPlaceholder')"
          />
          <template #extra>
            <span class="text-xs">{{
              $t('page.notificationRule.testTargetHint')
            }}</span>
          </template>
        </a-form-item>
      </a-form>
    </a-modal>
  </Page>
</template>
