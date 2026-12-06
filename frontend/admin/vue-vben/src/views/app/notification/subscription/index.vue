<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';
import type {
  notificationservicev1_Channel as SubscriptionChannel,
  notificationservicev1_EventType as SubscriptionEventType,
  notificationservicev1_NotificationSubscription as NotificationSubscription,
} from '#/api';

import { computed, h, onMounted, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { LucideFilePenLine, LucideTrash2, LucideZap } from '@vben/icons';
import { $t } from '@vben/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';

import { message, notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  fetchListNotificationChannels,
  fetchListNotificationSubscriptions,
  fetchListUsers,
  NOTIFICATION_SUBSCRIPTION_UPDATE_MASK,
  notificationSubscriptionChannelOptionList,
  notificationSubscriptionChannelToColor,
  notificationSubscriptionChannelToName,
  notificationSubscriptionEnabledToColor,
  notificationSubscriptionEnabledToName,
  notificationSubscriptionEventTypeList,
  notificationSubscriptionEventTypeToName,
  PaginationQuery,
  useCreateNotificationSubscription,
  useDeleteNotificationSubscription,
  useTestDispatchNotificationSubscription,
  useUpdateNotificationSubscription,
} from '#/api';
import TableAddButton from '#/components/TableAddButton.vue';

/**
 * 通知订阅管理（租户级：事件 → 补充收件名单）
 *
 * 与路由规则页的分工：规则表（平台级）答"事件走哪个渠道"，这里答"这个事件额外通知谁"。
 * 事件发生时除默认投递外，逐订阅行、逐收件人再投一份；删掉订阅行只是回到默认投递，
 * 不影响任何既有链路（fail-open）。受众三档按渠道各占一列：站内信选人、邮箱 tags
 * 自由输入、Webhook 引用平台渠道行（钉钉/飞书群机器人，地址派发时从渠道行现读）。
 */

const { mutateAsync: createSubscription } = useCreateNotificationSubscription();
const { mutateAsync: updateSubscription } = useUpdateNotificationSubscription();
const { mutateAsync: deleteSubscription } = useDeleteNotificationSubscription();
const { mutateAsync: testDispatch } = useTestDispatchNotificationSubscription();

// 受众/渠道展示的名称映射：列表页不显示裸 ID，一次拉全量建索引（量级 = 本端可见用户数）。
// 名称映射拉不下来只影响列展示（回退 #id），不能把列表页打挂。
const userLabels = ref<Map<number, string>>(new Map());
const channelNames = ref<Map<number, string>>(new Map());
const webhookChannels = ref<{ label: string; value: string }[]>([]);

onMounted(async () => {
  try {
    const [users, channels] = await Promise.all([
      fetchListUsers(new PaginationQuery({})),
      fetchListNotificationChannels({ page: 1, pageSize: 500 }),
    ]);
    userLabels.value = new Map(
      (users?.items || []).map((u: any) => [
        Number(u.id),
        u.nickname ? `${u.nickname}(${u.username})` : u.username,
      ]),
    );
    const items = (channels as any)?.items || [];
    channelNames.value = new Map(items.map((c: any) => [Number(c.id), c.name]));
    webhookChannels.value = items
      .filter((c: any) => c.type === 'WEBHOOK')
      .map((c: any) => ({ label: c.name, value: String(c.id) }));
  } catch (error: any) {
    console.error('[notification-subscription] load display maps failed', error);
  }
});

function audienceText(row: NotificationSubscription): string {
  switch (row.channel) {
    case 'INTERNAL': {
      return row.userIds?.length
        ? row.userIds.map((id) => userLabels.value.get(Number(id)) ?? `#${id}`).join('、')
        : '-';
    }
    case 'EMAIL': {
      return row.emails?.length ? row.emails.join('、') : '-';
    }
    case 'WEBHOOK': {
      return row.channelId
        ? `${channelNames.value.get(Number(row.channelId)) ?? ''}(#${row.channelId})`
        : '-';
    }
    default: {
      return '-';
    }
  }
}

const formOptions = {
  showCollapseButton: false,
  submitOnEnter: true,
  schema: [
    {
      component: 'Select',
      fieldName: 'eventType',
      label: $t('page.notificationSubscription.eventType'),
      componentProps: {
        options: notificationSubscriptionEventTypeList,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'channel',
      label: $t('page.notificationSubscription.channel'),
      componentProps: {
        options: notificationSubscriptionChannelOptionList,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        showSearch: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<NotificationSubscription> = {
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
        return fetchListNotificationSubscriptions(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            // 枚举字段只从下拉取完整值，不给模糊输入框（仓库铁律：ID/枚举不进 contains 搜索）
            formValues: {
              channel: values.channel,
              eventType: values.eventType,
            },
          }),
        );
      },
    },
  },
  columns: [
    {
      title: $t('page.notificationSubscription.eventType'),
      field: 'eventType',
      slots: { default: 'eventType' },
      minWidth: 130,
    },
    {
      title: $t('page.notificationSubscription.channel'),
      field: 'channel',
      slots: { default: 'channel' },
      width: 110,
    },
    {
      title: $t('page.notificationSubscription.audience'),
      field: 'audience',
      slots: { default: 'audience' },
      minWidth: 280,
      showOverflow: 'tooltip',
    },
    {
      title: $t('page.notificationSubscription.isEnabled'),
      field: 'isEnabled',
      slots: { default: 'isEnabled' },
      width: 100,
    },
    {
      title: $t('page.notificationSubscription.remark'),
      field: 'remark',
      minWidth: 200,
      showOverflow: 'tooltip',
      formatter: ({ cellValue }) => cellValue || '-',
    },
    {
      title: $t('page.notificationSubscription.updatedAt'),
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

// 业务事件/渠道取值，中文标签输不全，下拉开搜索按标签过滤
function filterSelectOption(input: string, option: any) {
  return String(option?.label ?? '')
    .toLowerCase()
    .includes(input.toLowerCase());
}

/** 用户下拉选项：名称映射在页内已建索引，表单只做 id→label 投影 */
const userOptions = ref<{ label: string; value: string }[]>([]);
function syncUserOptions() {
  userOptions.value = [...userLabels.value.entries()].map(([value, label]) => ({
    label,
    value: String(value),
  }));
}

// 渠道选项：广播已覆盖全部站内信收件人，INTERNAL_MESSAGE 事件不提供 INTERNAL 渠道
// （后端也会拒绝，但表单不该摆一个必失败的组合）
const subscriptionChannelOptions = computed(() =>
  form.eventType === 'INTERNAL_MESSAGE'
    ? notificationSubscriptionChannelOptionList.value.filter(
        (item) => item.value !== 'INTERNAL',
      )
    : notificationSubscriptionChannelOptionList.value,
);

// ============ 创建/编辑 ============
const editOpen = ref(false);
const editMode = ref<'create' | 'edit'>('create');
const editSaving = ref(false);
const editingId = ref<string>();

const form = reactive<{
  channelId?: string;
  channel?: SubscriptionChannel;
  emails: string[];
  eventType?: SubscriptionEventType;
  isEnabled: boolean;
  remark: string;
  userIds: string[];
}>({
  channelId: undefined,
  channel: 'INTERNAL',
  emails: [],
  eventType: undefined,
  isEnabled: true,
  remark: '',
  userIds: [],
});

function resetForm() {
  form.eventType = undefined;
  form.channel = 'INTERNAL';
  form.userIds = [];
  form.emails = [];
  form.channelId = undefined;
  form.isEnabled = true;
  form.remark = '';
}

function openCreate() {
  editMode.value = 'create';
  editingId.value = undefined;
  resetForm();
  syncUserOptions();
  editOpen.value = true;
}

function openEdit(row: NotificationSubscription) {
  editMode.value = 'edit';
  editingId.value = row.id;
  form.eventType = row.eventType;
  form.channel = row.channel;
  form.userIds = (row.userIds ?? []).map(String);
  form.emails = row.emails ?? [];
  form.channelId = row.channelId ? String(row.channelId) : undefined;
  form.isEnabled = !!row.isEnabled;
  form.remark = row.remark || '';
  syncUserOptions();
  editOpen.value = true;
}

async function handleSave() {
  if (!form.eventType) {
    message.error($t('page.notificationSubscription.requiredEventType'));
    return;
  }
  if (!form.channel) {
    message.error($t('page.notificationSubscription.requiredChannel'));
    return;
  }
  // 渠道↔受众列匹配在提交前先拦一道：后端也会校验，但消息多绕一跳
  const audienceEmpty =
    (form.channel === 'INTERNAL' && form.userIds.length === 0) ||
    (form.channel === 'EMAIL' && form.emails.length === 0) ||
    (form.channel === 'WEBHOOK' && !form.channelId);
  if (audienceEmpty) {
    message.error($t('page.notificationSubscription.requiredAudience'));
    return;
  }

  editSaving.value = true;
  try {
    // CRUD 的请求体必须包 data；掩码固定六列，eventType 不在其中（见 NOTIFICATION_SUBSCRIPTION_UPDATE_MASK）
    const data = {
      channelId: form.channel === 'WEBHOOK' && form.channelId ? form.channelId : undefined,
      channel: form.channel,
      emails: form.channel === 'EMAIL' && form.emails.length ? form.emails : undefined,
      eventType: form.eventType,
      isEnabled: form.isEnabled,
      remark: form.remark,
      userIds: form.channel === 'INTERNAL' && form.userIds.length ? form.userIds : undefined,
    };
    if (editMode.value === 'create') {
      await createSubscription({ data });
      message.success($t('page.notificationSubscription.createSuccess'));
    } else if (editingId.value) {
      await updateSubscription({
        data,
        id: editingId.value,
        updateMask: NOTIFICATION_SUBSCRIPTION_UPDATE_MASK,
      });
      message.success($t('page.notificationSubscription.updateSuccess'));
    }
    editOpen.value = false;
    await gridApi.reload();
  } catch (error: any) {
    console.error('[notification-subscription] save failed', error);
    message.error(error?.message || $t('page.notificationSubscription.saveFailed'));
  } finally {
    editSaving.value = false;
  }
}

// ============ 删除 ============
async function handleDelete(row: NotificationSubscription) {
  try {
    await deleteSubscription({ id: row.id });
    notification.success({ message: $t('page.notificationSubscription.deleteSuccess') });
    await gridApi.reload();
  } catch (error: any) {
    console.error('[notification-subscription] delete failed', error);
    notification.error({
      message: error?.message || $t('page.notificationSubscription.deleteFailed'),
    });
  }
}

// ============ 测试投递 ============
async function handleTestDispatch(row: NotificationSubscription) {
  if (!row.id) return;
  try {
    // 这个 RPC 是 body:"*" 的自定义路由，请求体扁平：{ id }。
    // 照 CRUD 那样包一层 { data: {...} } 会被 protojson 当未知字段丢掉——
    // 接口照样 200，服务端收到的却是空 id，报出来的错看着像前端没传 ID。
    const resp = await testDispatch({ id: row.id });
    notification.success({
      message: $t('page.notificationSubscription.testDispatchSent', {
        count: resp.deliveryIds?.length || 0,
      }),
    });
    await gridApi.reload();
  } catch (error: any) {
    console.error('[notification-subscription] test dispatch failed', error);
    notification.error({
      message:
        error?.message || $t('page.notificationSubscription.testDispatchFailed'),
    });
  }
}

/* 操作列描述符：编辑 + 测试投递（确认弹窗说清后果即发，受众就在行里无需输入）+ 删除。
   row 在点击时由 TableActions 回传给各 onClick，构建描述符时用不到它 */
function buildRowActions(_row: NotificationSubscription): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: openEdit,
    },
    {
      key: 'test-dispatch',
      label: $t('page.notificationSubscription.testDispatch'),
      icon: h(LucideZap),
      tooltip: $t('page.notificationSubscription.testDispatchHint'),
      confirm: { title: $t('page.notificationSubscription.testDispatchConfirm') },
      onClick: handleTestDispatch,
    },
    {
      key: 'delete',
      label: $t('page.notificationSubscription.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: { title: $t('page.notificationSubscription.deleteConfirm') },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('page.notificationSubscription.title')">
      <template #toolbar-tools>
        <TableAddButton @click="openCreate" />
      </template>
      <template #eventType="{ row }">
        {{ notificationSubscriptionEventTypeToName(row.eventType) || '-' }}
      </template>
      <template #channel="{ row }">
        <a-tag v-if="row.channel" :color="notificationSubscriptionChannelToColor(row.channel)">
          {{ notificationSubscriptionChannelToName(row.channel) }}
        </a-tag>
        <template v-else>-</template>
      </template>
      <template #audience="{ row }">
        {{ audienceText(row) }}
      </template>
      <template #isEnabled="{ row }">
        <a-tag :color="notificationSubscriptionEnabledToColor(row.isEnabled)">
          {{ notificationSubscriptionEnabledToName(row.isEnabled) }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions(row)" />
      </template>
    </Grid>

    <!-- 创建/编辑（抽屉内嵌，与规则页同形态） -->
    <a-drawer
      v-model:open="editOpen"
      :title="
        editMode === 'create'
          ? $t('page.notificationSubscription.create')
          : $t('page.notificationSubscription.edit')
      "
      destroy-on-close
      :width="560"
    >
      <a-form layout="vertical" class="pt-2">
        <a-form-item :label="$t('page.notificationSubscription.eventType')" required>
          <!-- 编辑态禁改：换事件类型等于换一份名单，删旧建新才说得清 -->
          <a-select
            v-model:value="form.eventType"
            :disabled="editMode === 'edit'"
            :filter-option="filterSelectOption"
            :placeholder="$t('ui.placeholder.select')"
            show-search
          >
            <a-select-option
              v-for="item in notificationSubscriptionEventTypeList"
              :key="item.value"
              :value="item.value"
            >
              {{ item.label }}
            </a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item :label="$t('page.notificationSubscription.channel')" required>
          <a-select
            v-model:value="form.channel"
            :placeholder="$t('ui.placeholder.select')"
          >
            <a-select-option
              v-for="item in subscriptionChannelOptions"
              :key="item.value"
              :value="item.value"
            >
              {{ item.label }}
            </a-select-option>
          </a-select>
        </a-form-item>

        <!-- 受众三档按渠道切换：一行只允许一种真相源（与后端校验同口径） -->
        <a-form-item
          v-if="form.channel === 'INTERNAL'"
          :label="$t('page.notificationSubscription.audienceUsers')"
          required
        >
          <a-select
            v-model:value="form.userIds"
            :filter-option="filterSelectOption"
            :placeholder="$t('page.notificationSubscription.audienceUsersPlaceholder')"
            mode="multiple"
            show-search
          >
            <a-select-option v-for="item in userOptions" :key="item.value" :value="item.value">
              {{ item.label }}
            </a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item
          v-else-if="form.channel === 'EMAIL'"
          :label="$t('page.notificationSubscription.audienceEmails')"
          required
        >
          <!-- tags 模式自由输入；格式由后端校验，这里不拦 -->
          <a-select
            v-model:value="form.emails"
            :open="false"
            :placeholder="$t('page.notificationSubscription.audienceEmailsPlaceholder')"
            mode="tags"
          />
        </a-form-item>
        <a-form-item
          v-else-if="form.channel === 'WEBHOOK'"
          :help="$t('page.notificationSubscription.audienceWebhookHint')"
          :label="$t('page.notificationSubscription.audienceWebhook')"
          required
        >
          <a-select
            v-model:value="form.channelId"
            :filter-option="filterSelectOption"
            :options="webhookChannels"
            :placeholder="$t('page.notificationSubscription.audienceWebhookPlaceholder')"
            show-search
          />
        </a-form-item>

        <a-form-item
          :help="$t('page.notificationSubscription.isEnabledHint')"
          :label="$t('page.notificationSubscription.isEnabled')"
        >
          <a-switch v-model:checked="form.isEnabled" />
        </a-form-item>
        <a-form-item :label="$t('page.notificationSubscription.remark')">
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
  </Page>
</template>
