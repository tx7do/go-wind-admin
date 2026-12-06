<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage
      ref="pageRef"
      :config="pageConfig"
      @add="handleAdd"
      @edit="handleEdit"
      @operate="handleOperate"
    >
      <!-- 渠道：色由 composable 的枚举映射给，槽里不硬编码 -->
      <template #channel="scope: any">
        <ElTag
          v-if="scope.row.channel"
          size="small"
          round
          :type="notificationSubscriptionChannelToType(scope.row.channel)"
        >
          {{ notificationSubscriptionChannelToName(scope.row.channel) }}
        </ElTag>
        <span v-else>-</span>
      </template>

      <!-- 收件对象：三档受众各按渠道渲染；名称映射拉不到时回退 #id，不空着 -->
      <template #audience="scope: any">
        <span>{{ audienceText(scope.row) }}</span>
      </template>

      <!-- 启用：停用只是这份名单暂时不投，默认投递不受影响，颜色区分开 -->
      <template #isEnabled="scope: any">
        <ElTooltip :content="t('pages.notification_subscription.isEnabledHint')" placement="top">
          <ElTag v-if="scope.row.isEnabled" size="small" round type="success">
            {{ t("pages.notification_subscription.enabledOn") }}
          </ElTag>
          <ElTag v-else size="small" round>
            {{ t("pages.notification_subscription.enabledOff") }}
          </ElTag>
        </ElTooltip>
      </template>
    </ProPage>

    <!-- 创建/编辑抽屉 -->
    <NotificationSubscriptionDrawer
      ref="drawerRef"
      :user-labels="userLabels"
      :webhook-channels="webhookChannels"
      @success="handleSuccess"
    />
  </div>
</template>

<script lang="ts" setup>
/**
 * 通知订阅管理（租户级：事件 → 补充收件名单）
 *
 * 与路由规则页的分工：规则表（平台级）答"事件走哪个渠道"，这里答"这个事件额外通知谁"。
 * 事件发生时除默认投递外，逐订阅行、逐收件人再投一份；删掉订阅行只是回到默认投递，
 * 不影响任何既有链路（fail-open）。
 */
import { computed, onMounted, ref } from "vue";
import { ElMessage, ElMessageBox, ElTag, ElTooltip } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import NotificationSubscriptionDrawer from "./notification-subscription-drawer.vue";
import type { notificationservicev1_NotificationSubscription as NotificationSubscription } from "@/api/generated/admin/service/v1";
import {
  fetchListNotificationChannels,
  fetchListNotificationSubscriptions,
  fetchListUsers,
  notificationSubscriptionChannelList,
  notificationSubscriptionChannelToName,
  notificationSubscriptionChannelToType,
  notificationSubscriptionEventTypeList,
  notificationSubscriptionEventTypeToName,
  useDeleteNotificationSubscription,
  useTestDispatchNotificationSubscription,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { useI18n } from "@go-wind/admin-element";

const { t } = useI18n();

const pageRef = ref();
const drawerRef = ref();

const { mutateAsync: deleteSubscription } = useDeleteNotificationSubscription();
const { mutateAsync: testDispatch } = useTestDispatchNotificationSubscription();

// 受众/渠道展示的名称映射：列表页不显示裸 ID，一次拉全量建索引（量级 = 本端可见用户数）
const userLabels = ref<Map<number, string>>(new Map());
const webhookChannels = ref<{ label: string; value: string }[]>([]);
const channelNames = ref<Map<number, string>>(new Map());

onMounted(async () => {
  try {
    const [users, channels] = await Promise.all([
      fetchListUsers(new PaginationQuery({})),
      fetchListNotificationChannels(new PaginationQuery({})),
    ]);
    userLabels.value = new Map(
      (users?.items || []).map((u: any) => [
        Number(u.id),
        u.nickname ? `${u.nickname}(${u.username})` : u.username
      ])
    );
    const items = channels?.items || [];
    channelNames.value = new Map(items.map((c: any) => [Number(c.id), c.name]));
    webhookChannels.value = items
      .filter((c: any) => c.type === "WEBHOOK")
      .map((c: any) => ({ label: c.name, value: String(c.id) }));
  } catch (error: any) {
    // 名称映射拉不下来只影响列展示（回退 #id），不能把列表页打挂
    console.error("load subscription display maps failed", error);
  }
});

function audienceText(row: NotificationSubscription): string {
  switch (row.channel) {
    case "INTERNAL":
      return row.userIds?.length
        ? row.userIds.map((id) => userLabels.value.get(Number(id)) ?? `#${id}`).join("、")
        : "-";
    case "EMAIL":
      return row.emails?.length ? row.emails.join("、") : "-";
    case "WEBHOOK":
      return row.channelId
        ? `${channelNames.value.get(Number(row.channelId)) ?? ""}(#${row.channelId})`
        : "-";
    default:
      return "-";
  }
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    // 只有两个枚举筛选项：ID/枚举字段一律下拉精确匹配，不进模糊搜索（全仓铁律）
    fields: [
      {
        type: "select",
        label: t("pages.notification_subscription.eventType"),
        field: "eventType",
        attrs: {
          placeholder: t("common.placeholder.select"),
          clearable: true,
          filterable: true
        },
        options: notificationSubscriptionEventTypeList.value
      },
      {
        type: "select",
        label: t("pages.notification_subscription.channel"),
        field: "channel",
        attrs: {
          placeholder: t("common.placeholder.select"),
          clearable: true,
          filterable: true
        },
        options: notificationSubscriptionChannelList.value
      }
    ]
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListNotificationSubscriptions(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 20 },
          formValues: {
            eventType: queryParams.eventType,
            channel: queryParams.channel
          }
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [],
    toolbarRight: ["add"],
    defaultToolbar: ["refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: true },
    emptyActionText: "common.button.add",
    columns: [
      {
        prop: "eventType",
        label: t("pages.notification_subscription.eventType"),
        minWidth: 130,
        formatter: (row: NotificationSubscription) =>
          notificationSubscriptionEventTypeToName(row.eventType) || "-"
      },
      {
        prop: "channel",
        label: t("pages.notification_subscription.channel"),
        width: 110,
        slotName: "channel"
      },
      {
        prop: "audience",
        label: t("pages.notification_subscription.audience"),
        minWidth: 280,
        slotName: "audience"
      },
      {
        prop: "isEnabled",
        label: t("pages.notification_subscription.isEnabled"),
        width: 100,
        slotName: "isEnabled"
      },
      {
        prop: "remark",
        label: t("pages.notification_subscription.remark"),
        minWidth: 200,
        formatter: (row: NotificationSubscription) => row.remark || "-"
      },
      {
        prop: "updatedAt",
        label: t("pages.notification_subscription.updatedAt"),
        width: 170,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss"
      },
      {
        prop: "action",
        label: t("common.table.action"),
        fixed: "right",
        width: 195,
        cellType: "tool",
        buttons: [
          { name: "edit", label: t("common.button.edit"), icon: "lucide:pen-line" },
          {
            // 测试投递不需要输入（受众就在行里），确认弹窗说清后果即发
            name: "testDispatch",
            label: t("pages.notification_subscription.testDispatch"),
            icon: "lucide:zap"
          },
          // 删除按钮刻意不叫 "delete"：ProPage 内置的删除确认只有通用文案，
          // 而这一行的后果（这份名单不再收补充投递）必须说清楚
          {
            name: "remove",
            label: t("pages.notification_subscription.delete"),
            icon: "lucide:trash-2",
            attrs: { type: "danger" }
          }
        ]
      }
    ]
  }
}));

function handleAdd() {
  drawerRef.value?.open({ create: true });
}

function handleEdit(row: NotificationSubscription) {
  drawerRef.value?.open({ create: false, row });
}

function handleSuccess() {
  pageRef.value?.refresh();
}

async function handleOperate(data: { name: string; row: NotificationSubscription }) {
  const row = data.row;

  if (data.name === "testDispatch") {
    if (!row.id) return;
    try {
      await ElMessageBox.confirm(
        t("pages.notification_subscription.testDispatchConfirm"),
        t("pages.notification_subscription.testDispatch"),
        {
          confirmButtonText: t("common.button.confirm"),
          cancelButtonText: t("common.button.cancel"),
          type: "warning",
          lockScroll: false
        }
      );
    } catch (error) {
      // 取消是 ElMessageBox 的 reject("cancel")，属正常路径；其余形态（API 误用等）留痕
      if (error !== "cancel" && error !== "close") {
        console.error("test dispatch confirm dialog rejected unexpectedly", error);
      }
      return;
    }

    try {
      const resp = await testDispatch({ id: row.id });
      ElMessage.success(
        t("pages.notification_subscription.testDispatchSent", {
          count: resp.deliveryIds?.length || 0
        })
      );
      pageRef.value?.refresh();
    } catch (error: any) {
      // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
      console.error("test dispatch of subscription failed", error);
      ElMessage.error(error?.message || t("pages.notification_subscription.testDispatchFailed"));
    }
    return;
  }

  if (data.name !== "remove") return;
  if (!row.id) return;

  try {
    await ElMessageBox.confirm(
      t("pages.notification_subscription.deleteConfirm"),
      t("common.title.confirm"),
      {
        confirmButtonText: t("common.button.confirm"),
        cancelButtonText: t("common.button.cancel"),
        type: "warning",
        lockScroll: false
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
    await deleteSubscription({ id: row.id });
    ElMessage.success(t("pages.notification_subscription.deleteSuccess"));
    pageRef.value?.refresh();
  } catch (error: any) {
    // 用户看到的那句翻译不含服务端原因，原始错误必须留在控制台
    console.error("delete notification subscription failed", error);
    ElMessage.error(error?.message || t("pages.notification_subscription.deleteFailed"));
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
