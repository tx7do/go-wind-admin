<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { computed, h, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import {
  LucideCheck,
  LucideCopy,
  LucideFilePenLine,
  LucidePlus,
  LucideSend,
  LucideTrash2,
} from '@vben/icons';
import { $t } from '@vben/locales';
import { useUserStore } from '@vben/stores';

import { message, notification, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  fetchListNotificationChannels,
  PaginationQuery,
  useCreateNotificationChannel,
  useDeleteNotificationChannel,
  useSendTest,
  useUpdateNotificationChannel,
} from '#/api';
import {
  EXT_GROUP_LABELS,
  fetchListChannelSchemas,
  parseSettingsSafe,
  type NotificationChannelSchema,
} from '#/api/composables/notification-channel-schema';
import type {
  notification_channelservicev1_NotificationChannel as NotificationChannel,
} from '#/api/generated/admin/service/v1';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

const { mutateAsync: createChannel } = useCreateNotificationChannel();
const { mutateAsync: updateChannel } = useUpdateNotificationChannel();
const { mutateAsync: deleteChannel } = useDeleteNotificationChannel();
const { mutateAsync: sendTest } = useSendTest();

// ---- 扩展渠道 schema（类型下拉分组 + 动态表单的数据源）----
const extSchemas = ref<NotificationChannelSchema[]>([]);
fetchListChannelSchemas()
  .then((items) => {
    extSchemas.value = items;
  })
  .catch((error) => {
    console.error('[notification-channel] fetch channel schemas failed:', error);
  });

function isExtType(type?: string): boolean {
  return !!type && extSchemas.value.some((s) => s.type === type);
}

function extSchemaOf(type?: string): NotificationChannelSchema | undefined {
  return isExtType(type) ? extSchemas.value.find((s) => s.type === type) : undefined;
}

/** 类型下拉分组：SMS 组首插拆分项（阿里云/腾讯云合成键），其余组按 schema。 */
const extTypeGroups = computed(() => {
  const acc: {
    group: string;
    label: string;
    options: { label: string; value: string }[];
  }[] = [];
  for (const s of extSchemas.value) {
    const group = s.group ?? 'EXT';
    let node = acc.find((g) => g.group === group);
    if (!node) {
      node = { group, label: EXT_GROUP_LABELS[group] ?? group, options: [] };
      acc.push(node);
    }
    node.options.push({ label: s.label ?? s.type ?? '', value: s.type ?? '' });
  }
  const smsGroup = acc.find((g) => g.group === 'SMS');
  if (smsGroup) {
    smsGroup.options.unshift(
      {
        label: $t('page.notificationChannel.smsAliyun'),
        value: 'SMS@ALIYUN',
      },
      {
        label: $t('page.notificationChannel.smsTencent'),
        value: 'SMS@TENCENT',
      },
    );
  }
  return acc;
});

const searchTypeOptions = computed(() => {
  const groups = extTypeGroups.value.map((g) => ({
    label: g.label,
    options:
      g.group === 'SMS'
        ? [
            { label: $t('page.notificationChannel.typeSms'), value: 'SMS' },
            ...g.options.filter((opt) => !opt.value.startsWith('SMS@')),
          ]
        : g.options,
  }));
  const hasSmsGroup = extTypeGroups.value.some((g) => g.group === 'SMS');
  return [
    { label: $t('page.notificationChannel.typeEmail'), value: 'EMAIL' },
    { label: $t('page.notificationChannel.typeWebhook'), value: 'WEBHOOK' },
    ...(hasSmsGroup
      ? []
      : [{ label: $t('page.notificationChannel.typeSms'), value: 'SMS' }]),
    ...groups,
  ];
});

// 渠道租户化：租户管理员仅 WEBHOOK + EXT_*（IM/群聊），EMAIL 与 SMS 分组隐藏
// （后端同样拒绝——EMAIL/SMS 是平台共享基础设施与计费资源）。
const userStore = useUserStore();
const isPlatformAdmin = computed(() =>
  (userStore.userInfo?.roles ?? []).includes('platform:admin'),
);

const visibleExtGroups = computed(() =>
  isPlatformAdmin.value
    ? extTypeGroups.value
    : extTypeGroups.value.filter((g) => g.group !== 'SMS'),
);

const formOptions = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.notificationChannel.name'),
      componentProps: {
        allowClear: true,
        placeholder: $t('ui.placeholder.input'),
      },
    },
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.notificationChannel.type'),
      componentProps: {
        allowClear: true,
        showSearch: true,
        options: searchTypeOptions,
        filterOption: (input: string, option: any) =>
          String(option.label ?? '')
            .toLowerCase()
            .includes(input.toLowerCase()),
        placeholder: $t('ui.placeholder.select'),
      },
    },
    {
      component: 'Select',
      fieldName: 'enabled',
      label: $t('page.notificationChannel.enabled'),
      componentProps: {
        allowClear: true,
        options: [
          { label: $t('page.notificationChannel.enabledOn'), value: true },
          { label: $t('page.notificationChannel.enabledOff'), value: false },
        ],
        placeholder: $t('ui.placeholder.select'),
      },
    },
  ],
};

const gridOptions: VxeGridProps<NotificationChannel> = {
  toolbarConfig: {
    custom: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  pagerConfig: {},
  rowConfig: { isHover: true, keyField: 'id' },
  cellConfig: { height: 60 },
  stripe: true,
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const values = (formValues ?? {}) as Record<string, any>;
        return await fetchListNotificationChannels(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues: {
              name: values.name,
              type: values.type,
              enabled: values.enabled,
            },
          }),
        );
      },
    },
  },
  columns: [
    {
      title: $t('page.notificationChannel.name'),
      field: 'name',
      minWidth: 160,
      showOverflow: 'tooltip',
    },
    {
      title: $t('page.notificationChannel.type'),
      field: 'type',
      width: 140,
      slots: { default: 'type' },
    },
    {
      title: $t('page.notificationChannel.configSummary'),
      field: 'configSummary',
      minWidth: 320,
      align: 'left',
      showOverflow: false,
      slots: { default: 'configSummary' },
    },
    {
      title: $t('page.notificationChannel.credential'),
      field: 'credential',
      width: 100,
      slots: { default: 'credential' },
    },
    {
      title: $t('page.notificationChannel.enabled'),
      field: 'enabled',
      width: 96,
      slots: { default: 'enabled' },
    },
    {
      title: $t('page.notificationChannel.remark'),
      field: 'remark',
      minWidth: 160,
      showOverflow: 'tooltip',
      formatter: ({ row }) => row.remark || '-',
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 220,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListNotificationChannels({ page, pageSize });

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

function tlsLabel(mode?: string): string {
  if (!mode) return '';
  const map: Record<string, string> = {
    NONE: $t('page.notificationChannel.tlsNone'),
    START_TLS: $t('page.notificationChannel.tlsStartTls'),
    SSL: $t('page.notificationChannel.tlsSsl'),
  };
  return map[mode] || mode;
}

function emailEndpoint(row: NotificationChannel): string {
  return [row.smtpHost, row.smtpPort].filter(Boolean).join(':');
}

// 渠道类型按枚举查表渲染：一个类型对应自己那一组配置（SMTP 那几列对 WEBHOOK 没有意义，
// 反之 webhookUrl 对邮件渠道为空），混着显示会被读成"没配"。
function typeLabel(type?: string): string {
  const map: Record<string, string> = {
    EMAIL: $t('page.notificationChannel.typeEmail'),
    WEBHOOK: $t('page.notificationChannel.typeWebhook'),
    SMS: $t('page.notificationChannel.typeSms'),
  };
  // EXT_* 扩展渠道的展示名来自 schema（i18n 不逐渠道维护）
  const ext = extSchemaOf(type);
  if (ext) return ext.label ?? type ?? '-';
  return (type && map[type]) || type || '-';
}

function typeColor(type?: string): string {
  const map: Record<string, string> = {
    EMAIL: 'blue',
    WEBHOOK: 'purple',
    SMS: 'cyan',
  };
  if (isExtType(type)) return 'geekblue';
  return (type && map[type]) || 'default';
}

// 短信服务商：值与 proto SmsProvider 成员名的同一组字符串（枚举按名字配对）。
function smsProviderLabel(row: NotificationChannel): string {
  if (row.type !== 'SMS') return '';
  const map: Record<string, string> = {
    ALIYUN: $t('page.notificationChannel.providerAliyun'),
    TENCENT: $t('page.notificationChannel.providerTencent'),
  };
  return (row.smsProvider && map[row.smsProvider]) || row.smsProvider || '';
}

// 出站风格：值与后端 webhook_style.go 里的同一组字符串逐字相同（枚举按名字配对）。
function signStyleLabel(row: NotificationChannel): string {
  if (row.type !== 'WEBHOOK') return '';
  const map: Record<string, string> = {
    CUSTOM: $t('page.notificationChannel.signStyleCustom'),
    NONE: $t('page.notificationChannel.signStyleNone'),
    DINGTALK: $t('page.notificationChannel.signStyleDingtalk'),
    FEISHU: $t('page.notificationChannel.signStyleFeishu'),
    WECOM: $t('page.notificationChannel.signStyleWecom'),
  };
  return map[row.webhookSignStyle || 'CUSTOM'] || '';
}

function extSettingsPreview(row: NotificationChannel): string {
  const parsed = row.settings ? parseSettingsSafe(row.settings) : undefined;
  if (!parsed) return '';
  const entries = Object.entries(parsed).filter(([, v]) => v !== '' && v != null);
  if (entries.length === 0) return '';
  return entries
    .slice(0, 2)
    .map(([k, v]) => `${k}: ${String(v)}`)
    .join(' · ');
}

function credentialStatus(row: NotificationChannel): boolean | undefined {
  if (row.type === 'EMAIL') return !!row.hasPassword;
  if (row.type === 'WEBHOOK') return !!row.hasWebhookSecret;
  if (row.type === 'SMS') return !!row.hasSmsAccessSecret;
  return undefined;
}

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
    console.error('[notification-channel] copy webhook url failed', error);
  }
}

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

// 示例取自钉钉那一档的内置形状：留空时后端就发这个形状，示例只是提示"可以改写"。
const WEBHOOK_TEMPLATE_EXAMPLE = '{"msgtype":"text","text":{"content":"{{title}}"}}';

// ============ 创建/编辑 ============
const editOpen = ref(false);
const editMode = ref<'create' | 'edit'>('create');
const editSaving = ref(false);
const editingId = ref<string>();
const form = reactive({
  name: '',
  type: 'EMAIL',
  smtpHost: '',
  smtpPort: 587,
  smtpUsername: '',
  password: '',
  smtpFrom: '',
  smtpFromName: '',
  smtpTls: 'START_TLS',
  webhookUrl: '',
  webhookSignStyle: 'CUSTOM',
  webhookPayloadTemplate: '',
  webhookSecret: '',
  smsProvider: 'ALIYUN',
  smsAccessKeyId: '',
  smsAccessSecret: '',
  smsSignName: '',
  smsTemplateCode: '',
  smsAppId: '',
  smsRegion: '',
  settings: {} as Record<string, any>,
  enabled: true,
  remark: '',
});

function openCreate() {
  editMode.value = 'create';
  editingId.value = undefined;
  Object.assign(form, {
    name: '',
    type: 'EMAIL',
    smtpHost: '',
    smtpPort: 587,
    smtpUsername: '',
    password: '',
    smtpFrom: '',
    smtpFromName: '',
    smtpTls: 'START_TLS',
    webhookUrl: '',
    webhookSignStyle: 'CUSTOM',
    webhookPayloadTemplate: '',
    webhookSecret: '',
    smsProvider: 'ALIYUN',
    smsAccessKeyId: '',
    smsAccessSecret: '',
    smsSignName: '',
    smsTemplateCode: '',
    smsAppId: '',
    smsRegion: '',
    settings: {},
    enabled: true,
    remark: '',
  });
  editOpen.value = true;
}

function openEdit(row: NotificationChannel) {
  editMode.value = 'edit';
  editingId.value = row.id;
  Object.assign(form, {
    name: row.name || '',
    type: row.type || 'EMAIL',
    smtpHost: row.smtpHost || '',
    smtpPort: row.smtpPort ?? 587,
    smtpUsername: row.smtpUsername || '',
    // 三处密钥都不回显（读视图只有 hasPassword / hasWebhookSecret / hasSmsAccessSecret 三个布尔）：留空 = 不改
    password: '',
    smtpFrom: row.smtpFrom || '',
    smtpFromName: row.smtpFromName || '',
    smtpTls: row.smtpTls || 'START_TLS',
    webhookUrl: row.webhookUrl || '',
    webhookSignStyle: row.webhookSignStyle || 'CUSTOM',
    webhookPayloadTemplate: row.webhookPayloadTemplate || '',
    webhookSecret: '',
    smsProvider: row.smsProvider || 'ALIYUN',
    smsAccessKeyId: row.smsAccessKeyId || '',
    smsSignName: row.smsSignName || '',
    smsTemplateCode: row.smsTemplateCode || '',
    smsAppId: row.smsAppId || '',
    smsRegion: row.smsRegion || '',
    // settings 读回显是脱敏 JSON 串：parse 成对象供动态表单回填（sensitive 空串占位）
    settings: parseSettingsSafe(row.settings),
    enabled: !!row.enabled,
    remark: row.remark || '',
  });
  editOpen.value = true;
}

/**
 * 只提交本类型那一组配置——等价于 react 端「另一组的表单项压根没挂载」。
 * 把两组一起提交会把对端那一列写空：编辑一条 WEBHOOK 渠道不该顺手清掉它曾经配过的 SMTP。
 */
function buildChannelData(): Record<string, any> {
  const data: Record<string, any> = {
    name: form.name,
    type: form.type,
    enabled: form.enabled,
    remark: form.remark,
  };
  if (form.type === 'WEBHOOK') {
    data.webhookUrl = form.webhookUrl;
    data.webhookSignStyle = form.webhookSignStyle;
    data.webhookPayloadTemplate = form.webhookPayloadTemplate;
  } else if (isExtType(form.type)) {
    data.settings = JSON.stringify(form.settings);
  } else if (form.type === 'SMS') {
    data.smsProvider = form.smsProvider;
    data.smsAccessKeyId = form.smsAccessKeyId;
    data.smsSignName = form.smsSignName;
    data.smsTemplateCode = form.smsTemplateCode;
    data.smsAppId = form.smsAppId;
    data.smsRegion = form.smsRegion;
  } else {
    data.smtpHost = form.smtpHost;
    data.smtpPort = form.smtpPort;
    data.smtpUsername = form.smtpUsername;
    data.smtpFrom = form.smtpFrom;
    data.smtpFromName = form.smtpFromName;
    data.smtpTls = form.smtpTls;
  }
  return data;
}

// SMS 各服务商的必填项（创建时校验；编辑留空=不改密钥所以 Secret 只在创建时必填）。
function smsMissingField(): string | undefined {
  if (!form.smsProvider) return 'requiredSmsProvider';
  if (!form.smsAccessKeyId) return 'requiredSmsAccessKeyId';
  if (!form.smsSignName) return 'requiredSmsSignName';
  if (form.smsProvider === 'TENCENT') {
    if (!form.smsAppId) return 'smsAppIdHint';
    if (!form.smsRegion) return 'smsRegionHint';
  }
  return undefined;
}

async function handleSave() {
  if (!form.name) {
    message.error($t('page.notificationChannel.requiredName'));
    return;
  }
  if (editMode.value === 'create') {
    if (form.type === 'EMAIL' && !form.password) {
      message.error($t('page.notificationChannel.requiredPassword'));
      return;
    }
    if (form.type === 'SMS') {
      if (!form.smsAccessSecret) {
        message.error($t('page.notificationChannel.requiredSmsAccessSecret'));
        return;
      }
      const missing = smsMissingField();
      if (missing) {
        message.error($t(`page.notificationChannel.${missing}`));
        return;
      }
    }
    // EXT：schema required 前端先拦一遍（后端保存期同规则兜底）
    if (isExtType(form.type) && editMode.value === 'create') {
      for (const field of extSchemaOf(form.type)?.fields ?? []) {
        if (field.required && !form.settings[field.name!]) {
          message.error($t('page.notificationChannel.fieldRequired', { field: field.label ?? field.name }));
          return;
        }
      }
    }
  }
  editSaving.value = true;
  try {
    // 三处密钥是**请求级**字段（与 data 平级，不在 data 里）：读 DTO 只有三个布尔，
    // 留空表示不改已存值
    const data = buildChannelData();
    const password = form.password || undefined;
    const webhookSecret = form.webhookSecret || undefined;
    const smsAccessSecret = form.smsAccessSecret || undefined;
    if (editMode.value === 'create') {
      await createChannel({ data, password, webhookSecret, smsAccessSecret });
      message.success($t('page.notificationChannel.createSuccess'));
    } else if (editingId.value) {
      await updateChannel({
        id: editingId.value,
        data,
        password,
        webhookSecret,
        smsAccessSecret,
        updateMask: isExtType(form.type)
          ? 'name,type,settings,enabled,remark'
          : 'name,type,smtpHost,smtpPort,smtpUsername,smtpFrom,smtpFromName,smtpTls,webhookUrl,webhookSignStyle,webhookPayloadTemplate,smsProvider,smsAccessKeyId,smsSignName,smsTemplateCode,smsAppId,smsRegion,enabled,remark',
      });
      message.success($t('page.notificationChannel.updateSuccess'));
    }
    editOpen.value = false;
    await gridApi.reload();
  } catch (error: any) {
    // 不吞错：原始错误对象进控制台，翻译文案只给人看
    console.error('[notification-channel] save failed', error);
    message.error(error?.message || $t('page.notificationChannel.saveFailed'));
  } finally {
    editSaving.value = false;
  }
}

// ============ 删除 / 启停 / 测试发送 ============
async function handleDelete(row: NotificationChannel) {
  try {
    await deleteChannel({ id: row.id });
    notification.success({ message: $t('ui.notification.delete_success') });
    await gridApi.reload();
  } catch (error: any) {
    console.error('[notification-channel] delete failed', error);
    notification.error({ message: error?.message || $t('ui.notification.delete_failed') });
  }
}

async function handleToggleEnabled(row: NotificationChannel) {
  const next = !row.enabled;
  try {
    await updateChannel({
      id: row.id,
      data: { name: row.name, type: row.type, enabled: next },
      updateMask: 'enabled',
    });
    notification.success({ message: $t('ui.notification.update_success') });
    await gridApi.reload();
  } catch (error: any) {
    console.error('[notification-channel] toggle enabled failed', error);
    notification.error({ message: error?.message || $t('ui.notification.update_failed') });
  }
}

const testOpen = ref(false);
const testSaving = ref(false);
const testTarget = ref<NotificationChannel>();
const testRecipient = ref('');

const testModalTitle = computed(() => {
  const name = testTarget.value?.name || '';
  if (testTarget.value?.type === 'SMS') {
    return $t('page.notificationChannel.testSendTitleSms', { name });
  }
  if (isExtType(testTarget.value?.type)) {
    return $t('page.notificationChannel.testSendTitleExt', { name });
  }
  return $t('page.notificationChannel.testSendTitle', { name });
});

const testExtTargetLabel = computed(() => {
  const type = testTarget.value?.type;
  return (
    (type ? extSchemaOf(type)?.targetLabel : undefined) ||
    $t('page.notificationChannel.testRecipientExt')
  );
});

const testModalLabel = computed(() => {
  if (testTarget.value?.type === 'SMS') {
    return $t('page.notificationChannel.testRecipientPhone');
  }
  if (isExtType(testTarget.value?.type)) {
    return testExtTargetLabel.value;
  }
  return $t('page.notificationChannel.testRecipient');
});

const testModalPlaceholder = computed(() => {
  if (testTarget.value?.type === 'SMS') {
    return '13800138000';
  }
  if (isExtType(testTarget.value?.type)) {
    return $t('page.notificationChannel.requiredRecipientExt', {
      label: testExtTargetLabel.value,
    });
  }
  return 'you@example.com';
});

function openTestSend(row: NotificationChannel) {
  testTarget.value = row;
  testRecipient.value = '';
  testOpen.value = true;
}

/* 操作列描述符：编辑 + 测试发送（EMAIL/SMS/EXT_*）+ 删除，三钮全行内。 */
function buildRowActions(row: NotificationChannel): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('page.notificationChannel.shortEdit'),
      icon: h(LucideFilePenLine),
      onClick: openEdit,
    },
    {
      key: 'test-send',
      label: $t('page.notificationChannel.testSend'),
      icon: h(LucideSend),
      hidden: !(
        row.type === 'EMAIL' ||
        row.type === 'SMS' ||
        isExtType(row.type)
      ),
      onClick: openTestSend,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: { title: $t('page.notificationChannel.deleteConfirm') },
      onClick: handleDelete,
    },
  ];
}

async function handleTestSend() {
  if (!testTarget.value?.id) return;
  if (!testRecipient.value) {
    if (testTarget.value.type === 'SMS') {
      message.error($t('page.notificationChannel.requiredRecipientPhone'));
    } else if (isExtType(testTarget.value.type)) {
      message.error(
        $t('page.notificationChannel.requiredRecipientExt', {
          label: testExtTargetLabel.value,
        }),
      );
    } else {
      message.error($t('page.notificationChannel.requiredRecipient'));
    }
    return;
  }
  if (
    testTarget.value.type === 'SMS' &&
    !/^\+?\d[\d\s-]{4,19}$/.test(testRecipient.value)
  ) {
    message.error($t('page.notificationChannel.invalidPhone'));
    return;
  }
  testSaving.value = true;
  try {
    await sendTest({ id: testTarget.value.id, recipient: testRecipient.value });
    notification.success({ message: $t('page.notificationChannel.testSendSuccess') });
    testOpen.value = false;
  } catch (error: any) {
    console.error('[notification-channel] test send failed', error);
    notification.error({
      message: error?.message || $t('page.notificationChannel.testSendFailed'),
    });
  } finally {
    testSaving.value = false;
  }
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('page.notificationChannel.moduleName')">
      <template #toolbar-tools>
        <TableExportButton
          :fetcher="exportFetcher"
          :columns="gridOptions.columns"
          filename="notification-channels"
        />
        <a-button type="primary" class="mr-2 whitespace-nowrap" @click="openCreate">
          <template #icon>
            <LucidePlus />
          </template>
          {{ $t('ui.button.add') }}
        </a-button>
      </template>

      <template #type="{ row }">
        <Tag v-if="row.type" :color="typeColor(row.type)" class="m-0">
          {{ typeLabel(row.type) }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <template #configSummary="{ row }">
        <!-- EMAIL -->
        <div v-if="row.type === 'EMAIL'" class="flex min-w-0 flex-col items-start gap-0.5 text-left text-xs">
          <div class="flex min-w-0 items-center gap-1.5">
            <span class="truncate font-mono text-slate-700 dark:text-slate-200">
              {{ emailEndpoint(row) || '-' }}
            </span>
            <Tag
              v-if="row.smtpTls"
              class="m-0 shrink-0 px-1.5 py-0 text-[11px] leading-[18px]"
            >
              {{ tlsLabel(row.smtpTls) }}
            </Tag>
          </div>
          <span
            v-if="row.smtpFrom"
            class="truncate text-slate-500 dark:text-slate-400"
            :title="row.smtpFrom"
          >
            {{ row.smtpFrom }}
          </span>
        </div>

        <!-- WEBHOOK -->
        <div
          v-else-if="row.type === 'WEBHOOK'"
          class="flex min-w-0 items-center gap-1.5 text-xs"
        >
          <template v-if="row.webhookUrl">
            <span
              class="max-w-[230px] truncate font-mono text-slate-700 dark:text-slate-200"
              :title="row.webhookUrl"
            >
              {{ row.webhookUrl }}
            </span>
            <button
              type="button"
              class="inline-flex shrink-0 cursor-pointer items-center rounded border-0 bg-transparent p-0.5 text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-600 dark:hover:bg-slate-800 dark:hover:text-slate-200"
              :aria-label="row.webhookUrl"
              @click.stop="copyWebhookUrl(row.id, row.webhookUrl)"
            >
              <LucideCheck v-if="copiedKey === row.id" class="size-3.5 text-emerald-500" />
              <LucideCopy v-else class="size-3.5" />
            </button>
          </template>
          <span v-else class="text-slate-400">-</span>
          <Tag
            v-if="signStyleLabel(row)"
            class="m-0 shrink-0 px-1.5 py-0 text-[11px] leading-[18px]"
          >
            {{ signStyleLabel(row) }}
          </Tag>
        </div>

        <!-- SMS -->
        <div
          v-else-if="row.type === 'SMS'"
          class="flex min-w-0 items-center gap-1.5 text-xs"
        >
          <Tag
            v-if="smsProviderLabel(row)"
            class="m-0 shrink-0 px-1.5 py-0 text-[11px] leading-[18px]"
          >
            {{ smsProviderLabel(row) }}
          </Tag>
          <span
            class="truncate text-slate-600 dark:text-slate-300"
            :title="row.smsSignName || undefined"
          >
            {{ row.smsSignName || '-' }}
          </span>
        </div>

        <!-- EXT_* -->
        <span
          v-else-if="isExtType(row.type) && extSettingsPreview(row)"
          class="block truncate font-mono text-xs text-slate-500 dark:text-slate-400"
          :title="extSettingsPreview(row)"
        >
          {{ extSettingsPreview(row) }}
        </span>

        <span v-else class="text-slate-400">-</span>
      </template>

      <template #credential="{ row }">
        <Tag
          v-if="credentialStatus(row) === true"
          color="green"
          class="m-0"
        >
          {{ $t('page.notificationChannel.passwordSet') }}
        </Tag>
        <Tag v-else-if="credentialStatus(row) === false" class="m-0">
          {{ $t('page.notificationChannel.passwordNotSet') }}
        </Tag>
        <span v-else class="text-slate-400">-</span>
      </template>

      <template #enabled="{ row }">
        <Tag
          :color="row.enabled ? 'success' : undefined"
          class="m-0 cursor-pointer"
          @click="handleToggleEnabled(row)"
        >
          {{
            row.enabled
              ? $t('page.notificationChannel.enabledOn')
              : $t('page.notificationChannel.enabledOff')
          }}
        </Tag>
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
          ? $t('page.notificationChannel.create')
          : $t('page.notificationChannel.edit')
      "
      destroy-on-close
      :width="680"
    >
      <a-form layout="vertical" class="pt-1">
        <!-- 卡片 1：基础信息 -->
        <div
          class="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            {{ $t('page.notificationChannel.sectionBasic') }}
          </div>
          <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <a-form-item :label="$t('page.notificationChannel.name')" required>
              <a-input v-model:value="form.name" />
            </a-form-item>
            <a-form-item :label="$t('page.notificationChannel.type')" required>
              <!-- 编辑态禁改类型：改类型等于换一条渠道实现，与规则页禁改 eventType 同理 -->
              <a-select
                v-model:value="form.type"
                :disabled="editMode === 'edit'"
                show-search
              >
                <!-- 渠道租户化：租户管理员仅 WEBHOOK + EXT_*（IM/群聊），EMAIL/SMS 平台专属 -->
                <a-select-option v-if="isPlatformAdmin" value="EMAIL">
                  {{ $t('page.notificationChannel.typeEmail') }}
                </a-select-option>
                <a-select-option value="WEBHOOK">
                  {{ $t('page.notificationChannel.typeWebhook') }}
                </a-select-option>
                <a-select-opt-group
                  v-for="group in visibleExtGroups"
                  :key="group.group"
                  :label="group.label"
                >
                  <a-select-option
                    v-for="opt in group.options"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </a-select-option>
                </a-select-opt-group>
              </a-select>
            </a-form-item>
          </div>
        </div>

        <!-- 卡片 2：连接与凭证配置 -->
        <div
          class="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            {{ $t('page.notificationChannel.sectionConfig') }}
          </div>

          <template v-if="form.type === 'WEBHOOK'">
            <div
              class="mb-3 rounded-md border border-slate-300/40 bg-slate-500/5 px-3 py-2.5 text-xs text-slate-500 dark:border-[#263349] dark:text-slate-400"
            >
              {{ $t('page.notificationChannel.webhookMovedHint') }}
            </div>
            <a-form-item
              :label="$t('page.notificationChannel.webhookUrl')"
              :help="$t('page.notificationRule.webhookUrlHint')"
            >
              <a-input
                v-model:value="form.webhookUrl"
                placeholder="https://example.com/hooks/notification"
                class="font-mono"
              />
            </a-form-item>
            <a-form-item
              :label="$t('page.notificationChannel.webhookSignStyle')"
              :help="$t('page.notificationChannel.webhookSignStyleHint')"
            >
              <a-select v-model:value="form.webhookSignStyle">
                <a-select-option value="CUSTOM">
                  {{ $t('page.notificationChannel.signStyleCustom') }}
                </a-select-option>
                <a-select-option value="NONE">
                  {{ $t('page.notificationChannel.signStyleNone') }}
                </a-select-option>
                <a-select-option value="DINGTALK">
                  {{ $t('page.notificationChannel.signStyleDingtalk') }}
                </a-select-option>
                <a-select-option value="FEISHU">
                  {{ $t('page.notificationChannel.signStyleFeishu') }}
                </a-select-option>
                <a-select-option value="WECOM">
                  {{ $t('page.notificationChannel.signStyleWecom') }}
                </a-select-option>
              </a-select>
            </a-form-item>
            <a-form-item
              :label="$t('page.notificationChannel.webhookPayloadTemplate')"
              :help="
                $t('page.notificationRule.webhookPayloadTemplateHint', {
                  vars: WEBHOOK_TEMPLATE_VARS,
                })
              "
            >
              <a-textarea
                v-model:value="form.webhookPayloadTemplate"
                :rows="3"
                :placeholder="WEBHOOK_TEMPLATE_EXAMPLE"
                class="font-mono"
              />
            </a-form-item>
            <a-form-item
              :label="$t('page.notificationChannel.webhookSecret')"
              :help="$t('page.notificationChannel.webhookSecretHint')"
            >
              <a-input-password
                v-model:value="form.webhookSecret"
                :placeholder="
                  editMode === 'edit'
                    ? $t('page.notificationChannel.webhookSecretKeepHint')
                    : $t('page.notificationChannel.webhookSecretPlaceholder')
                "
              />
            </a-form-item>
          </template>

          <template v-else-if="isExtType(form.type)">
            <div
              v-if="extSchemaOf(form.type)?.targetLabel"
              class="mb-3 rounded-md border border-slate-300/40 bg-slate-500/5 px-3 py-2 text-xs text-slate-500 dark:border-[#263349] dark:text-slate-400"
            >
              {{
                $t('page.notificationChannel.ext.targetLabel', {
                  label: extSchemaOf(form.type)?.targetLabel,
                })
              }}
            </div>
            <a-form-item
              v-for="field in extSchemaOf(form.type)?.fields ?? []"
              :key="field.name"
              :label="field.label ?? field.name"
              :required="field.required"
            >
              <a-input-number
                v-if="field.type === 'number'"
                v-model:value="form.settings[field.name!]"
                :min="0"
                class="w-full font-mono"
              />
              <a-select
                v-else-if="field.type === 'select'"
                v-model:value="form.settings[field.name!]"
                allow-clear
              >
                <a-select-option
                  v-for="opt in field.options ?? []"
                  :key="opt"
                  :value="opt"
                >
                  {{ opt || $t('page.notificationChannel.ext.optionDefault') }}
                </a-select-option>
              </a-select>
              <a-textarea
                v-else-if="field.type === 'textarea'"
                v-model:value="form.settings[field.name!]"
                :rows="3"
                :placeholder="field.placeholder"
              />
              <a-input-password
                v-else-if="field.type === 'password' || field.sensitive"
                v-model:value="form.settings[field.name!]"
                :placeholder="
                  editMode === 'edit'
                    ? $t('page.notificationChannel.ext.secretKeepHint')
                    : field.placeholder
                "
              />
              <a-input
                v-else
                v-model:value="form.settings[field.name!]"
                :placeholder="field.placeholder"
              />
              <div v-if="field.hint" class="mt-1 text-xs text-slate-400">
                {{ field.hint }}
              </div>
            </a-form-item>
          </template>

          <template v-else-if="form.type === 'SMS'">
            <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
              <a-form-item
                :label="$t('page.notificationChannel.smsProvider')"
                :help="$t('page.notificationChannel.smsProviderHint')"
                required
              >
                <a-select v-model:value="form.smsProvider">
                  <a-select-option value="ALIYUN">
                    {{ $t('page.notificationChannel.providerAliyun') }}
                  </a-select-option>
                  <a-select-option value="TENCENT">
                    {{ $t('page.notificationChannel.providerTencent') }}
                  </a-select-option>
                </a-select>
              </a-form-item>
              <a-form-item
                :label="$t('page.notificationChannel.smsSignName')"
                :help="$t('page.notificationChannel.smsSignNameHint')"
                required
              >
                <a-input v-model:value="form.smsSignName" />
              </a-form-item>
              <a-form-item
                :label="$t('page.notificationChannel.smsAccessKeyId')"
                required
              >
                <a-input v-model:value="form.smsAccessKeyId" class="font-mono" />
              </a-form-item>
              <a-form-item
                :label="$t('page.notificationChannel.smsAccessSecret')"
                :help="$t('page.notificationChannel.smsAccessSecretHint')"
                :required="editMode === 'create'"
              >
                <a-input-password
                  v-model:value="form.smsAccessSecret"
                  :placeholder="
                    editMode === 'edit'
                      ? $t('page.notificationChannel.smsAccessSecretKeepHint')
                      : $t('page.notificationChannel.smsAccessSecretPlaceholder')
                  "
                />
              </a-form-item>
              <a-form-item
                :label="$t('page.notificationChannel.smsTemplateCode')"
                :help="$t('page.notificationRule.smsTemplateCodeHint')"
              >
                <a-input
                  v-model:value="form.smsTemplateCode"
                  :placeholder="$t('page.notificationChannel.smsTemplateCodePlaceholder')"
                  class="font-mono"
                />
              </a-form-item>
              <a-form-item
                :label="$t('page.notificationChannel.smsAppId')"
                :help="$t('page.notificationChannel.smsAppIdHint')"
              >
                <a-input
                  v-model:value="form.smsAppId"
                  placeholder="1400000000"
                  class="font-mono"
                />
              </a-form-item>
              <a-form-item
                :label="$t('page.notificationChannel.smsRegion')"
                :help="$t('page.notificationChannel.smsRegionHint')"
              >
                <a-input
                  v-model:value="form.smsRegion"
                  placeholder="ap-guangzhou"
                  class="font-mono"
                />
              </a-form-item>
            </div>
          </template>

          <template v-else>
            <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
              <a-form-item :label="$t('page.notificationChannel.smtpHost')">
                <a-input
                  v-model:value="form.smtpHost"
                  placeholder="smtp.example.com"
                  class="font-mono"
                />
              </a-form-item>
              <a-form-item :label="$t('page.notificationChannel.smtpPort')">
                <a-input-number
                  v-model:value="form.smtpPort"
                  :min="1"
                  :max="65535"
                  class="w-full font-mono"
                />
              </a-form-item>
              <a-form-item :label="$t('page.notificationChannel.smtpUsername')">
                <a-input v-model:value="form.smtpUsername" class="font-mono" />
              </a-form-item>
              <a-form-item
                :label="$t('page.notificationChannel.password')"
                :required="editMode === 'create'"
              >
                <a-input-password
                  v-model:value="form.password"
                  :placeholder="
                    editMode === 'edit'
                      ? $t('page.notificationChannel.passwordKeepHint')
                      : $t('page.notificationChannel.passwordPlaceholder')
                  "
                />
              </a-form-item>
              <a-form-item :label="$t('page.notificationChannel.smtpFrom')">
                <a-input
                  v-model:value="form.smtpFrom"
                  placeholder="noreply@example.com"
                  class="font-mono"
                />
              </a-form-item>
              <a-form-item :label="$t('page.notificationChannel.smtpFromName')">
                <a-input v-model:value="form.smtpFromName" placeholder="GoWind" />
              </a-form-item>
              <a-form-item :label="$t('page.notificationChannel.smtpTls')">
                <a-select v-model:value="form.smtpTls">
                  <a-select-option value="NONE">
                    {{ $t('page.notificationChannel.tlsNone') }}
                  </a-select-option>
                  <a-select-option value="START_TLS">
                    {{ $t('page.notificationChannel.tlsStartTls') }}
                  </a-select-option>
                  <a-select-option value="SSL">
                    {{ $t('page.notificationChannel.tlsSsl') }}
                  </a-select-option>
                </a-select>
              </a-form-item>
            </div>
          </template>
        </div>

        <!-- 卡片 3：状态与备注 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            {{ $t('page.notificationChannel.sectionStatus') }}
          </div>
          <a-form-item :label="$t('page.notificationChannel.enabled')">
            <a-switch v-model:checked="form.enabled" />
          </a-form-item>
          <a-form-item :label="$t('page.notificationChannel.remark')">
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
          <a-button @click="editOpen = false">{{ $t('ui.button.cancel') }}</a-button>
          <a-button type="primary" :loading="editSaving" @click="handleSave">
            {{ $t('ui.button.ok') }}
          </a-button>
        </a-space>
      </template>
    </a-drawer>

    <!-- 测试发送 -->
    <a-modal
      v-model:open="testOpen"
      :title="testModalTitle"
      :confirm-loading="testSaving"
      @ok="handleTestSend"
    >
      <a-form layout="vertical" class="mt-2">
        <a-form-item :label="testModalLabel" required>
          <a-input
            v-model:value="testRecipient"
            :placeholder="testModalPlaceholder"
          />
        </a-form-item>
      </a-form>
    </a-modal>
  </Page>
</template>
