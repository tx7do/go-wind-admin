<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig">
      <!-- 标题：未读蓝点+粗体蓝字，已读常规灰字；点击查看详情（操作列不再放查看按钮） -->
      <template #title="scope: any">
        <button
          type="button"
          class="group inline-flex max-w-full cursor-pointer items-center gap-2 border-0 bg-transparent p-0 text-left"
          @click="handleView(scope.row)"
        >
          <span
            v-if="scope.row.status === 'RECEIVED'"
            class="inline-block h-2 w-2 shrink-0 rounded-full bg-blue-500"
            aria-hidden="true"
          />
          <span
            :class="
              scope.row.status === 'RECEIVED'
                ? 'truncate font-semibold text-blue-600 transition-colors group-hover:text-blue-500 dark:text-blue-400 dark:group-hover:text-blue-300'
                : 'truncate font-normal text-slate-600 transition-colors group-hover:text-blue-600 dark:text-slate-300 dark:group-hover:text-blue-400'
            "
          >
            {{ scope.row.title || "-" }}
          </span>
        </button>
      </template>

      <!-- 状态 -->
      <template #status="scope: any">
        <ElTag
          size="small"
          round
          class="!m-0"
          :type="internalMessageRecipientStatusToType(scope.row.status)"
        >
          {{ internalMessageRecipientStatusLabel(scope.row.status) }}
        </ElTag>
      </template>

      <!-- 已读时间 -->
      <template #readAt="scope: any">
        <span
          v-if="isValidTime(scope.row.readAt)"
          class="font-mono text-xs tabular-nums text-slate-600 dark:text-slate-300"
        >
          {{ formatTime(scope.row.readAt) }}
        </span>
        <span v-else class="text-slate-400 dark:text-slate-500">-</span>
      </template>

      <!-- 接收/创建时间 -->
      <template #createdAt="scope: any">
        <span
          v-if="isValidTime(scope.row.createdAt)"
          class="font-mono text-xs tabular-nums text-slate-600 dark:text-slate-300"
        >
          {{ formatTime(scope.row.createdAt) }}
        </span>
        <span v-else class="text-slate-400 dark:text-slate-500">-</span>
      </template>

      <!-- 操作：标记已读（未读时）+ 删除；查看走标题链接。
           操作列统一为图标+文本 link 按钮（同 cellType:"tool" 的 ToolCell 形态） -->
      <template #operation="scope: any">
        <ElButton
          v-if="scope.row.status !== 'READ'"
          link
          type="primary"
          size="small"
          @click="handleMarkRead(scope.row)"
        >
          <SvgIcon icon="lucide:check" :size="14" />
          {{ $t("pages.internal_message.button.markAsRead") }}
        </ElButton>
        <ElButton link type="danger" size="small" @click="handleDelete(scope.row)">
          <SvgIcon icon="lucide:trash-2" :size="14" />
          {{ $t("common.button.delete") }}
        </ElButton>
      </template>

      <!-- 全部已读（工具栏）：recipientIds 传空 = 标记该用户全部未读 -->
      <template #toolbar-right>
        <ElButton
          type="primary"
          plain
          :loading="markAllReadLoading"
          :disabled="!userStore.userInfo?.id"
          @click="handleMarkAllRead"
        >
          {{ $t("pages.internal_message.button.markAllRead") }}
        </ElButton>
      </template>
    </ProPage>

    <!-- 消息详情抽屉 -->
    <ProModal
      v-model:visible="detailDialogVisible"
      :title="detail?.title ?? $t('core.notice.detail')"
      :config="{
        component: 'drawer',
        drawer: { size: '720px', closeOnClickModal: true },
      }"
    >
      <div v-if="detail" class="message-detail flex flex-col gap-4">
        <!-- 发送人元信息头：冷海军蓝卡片 + 渐变首字母头像 + 发送人/接收时间，状态 Tag 右置 -->
        <div
          class="flex items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div class="flex min-w-0 items-center gap-3">
            <UserAvatar
              :name="senderShown"
              :seed="detail?.senderId"
              :size="42"
              :font-size="16"
            />
            <div class="flex min-w-0 flex-col gap-1">
              <div class="truncate text-sm font-semibold text-slate-900 dark:text-slate-100">
                {{ senderShown }}
              </div>
              <div
                class="flex flex-wrap items-center gap-x-3 gap-y-0.5 text-xs text-slate-500 dark:text-slate-400"
              >
                <span>
                  {{ $t("pages.internal_message.createdAt") }}
                  <span class="font-mono tabular-nums">{{ receivedTimeText }}</span>
                </span>
                <span v-if="readTimeText">
                  {{ $t("pages.internal_message.readAt") }}
                  <span class="font-mono tabular-nums">{{ readTimeText }}</span>
                </span>
              </div>
            </div>
          </div>
          <ElTag
            size="small"
            round
            class="!m-0 shrink-0"
            :type="internalMessageRecipientStatusToType(detailStatus)"
          >
            {{ internalMessageRecipientStatusLabel(detailStatus) }}
          </ElTag>
        </div>

        <!-- 正文格式自适应：富文本 HTML 净化渲染；纯文本/Markdown 走 MdPreview -->
        <div
          class="message-detail__content min-h-[200px] break-words rounded-lg border border-slate-200 bg-white p-5 text-sm leading-6 text-slate-800 dark:border-[#243247] dark:bg-[#0d1424] dark:text-slate-200"
        >
          <MdPreview
            v-if="!isHtmlContent"
            :model-value="rawContent"
            :theme="isDark ? 'dark' : 'light'"
            preview-theme="default"
            :sanitize="sanitizeHtml"
          />
          <!-- eslint-disable-next-line vue/no-v-html -- 已由 DOMPurify 净化（见 sanitizedContent） -->
          <div v-else class="message-detail__html" v-html="sanitizedContent"></div>
        </div>
      </div>
    </ProModal>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import {
  ElTag,
  ElMessage,
  ElMessageBox,
  ElButton,
} from "element-plus";
import dayjs from "dayjs";
import DOMPurify from "dompurify";
import { MdPreview } from "md-editor-v3";
import "md-editor-v3/lib/preview.css";

import ProPage from "@/components/Pro/ProPage/index.vue";
import ProModal from "@/components/Pro/ProModal/index.vue";
import SvgIcon from "@/components/SvgIcon/index.vue";
import UserAvatar from "@/components/UserAvatar/index.vue";
import { isDarkMode } from "@/components/Editor";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";

import { $t } from "@go-wind/admin-element";
import {
  internalMessageRecipientStatusToType,
  internalMessageRecipientStatusLabel,
  fetchListUserInbox,
  fetchGetInternalMessage,
  useMarkNotificationAsRead,
  useDeleteNotificationFromInbox,
} from "@/api/composables";
import { useAppUserStore } from '@go-wind/admin-element';
import { PaginationQuery } from "@go-wind/admin-core";

const { mutateAsync: markNotificationAsRead } = useMarkNotificationAsRead();
const { mutateAsync: deleteNotificationFromInbox } =
  useDeleteNotificationFromInbox();
const userStore = useAppUserStore();

const pageRef = ref();
const detailDialogVisible = ref(false);
const detail = ref<any | null>(null);
// 收件行的已读时间与状态（readAt/status 在 recipient 行上，消息详情里没有）
const detailReadAt = ref<string>("");
// eslint-disable-next-line @typescript-eslint/no-explicit-any -- 行数据来自表格 dynamic row
const detailStatus = ref<any>("");
const detailReceivedAt = ref<string>("");

// 对消息正文进行 XSS 净化，防止富文本内容中注入脚本（存储型 XSS）
const sanitizedContent = computed(() => {
  const raw = detail.value?.content;
  return raw ? DOMPurify.sanitize(String(raw)) : "";
});

// 正文格式自适应（对齐 react 抽屉）：富文本 HTML 净化渲染，
// 纯文本/Markdown（AI 日报等）走 MdPreview
const rawContent = computed(() => (detail.value?.content ? String(detail.value.content) : ""));
const isHtmlContent = computed(() => /<\/?[a-z][\s\S]*>/i.test(rawContent.value));
const isDark = computed(() => isDarkMode());
const sanitizeHtml = (html: string) => DOMPurify.sanitize(html);

const isValidTime = (value?: string) => !!value && dayjs(value).isValid();
const formatTime = (value?: string) =>
  isValidTime(value) ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "-";

// 发送人：sender_id=0 的系统消息（AI 日报等）senderName 为空，显示"系统"而非占位符
const senderShown = computed(
  () => detail.value?.senderName || $t("pages.internal_message.senderSystem"),
);
const receivedTimeText = computed(() => formatTime(detailReceivedAt.value));
const readTimeText = computed(() =>
  isValidTime(detailReadAt.value) ? formatTime(detailReadAt.value) : "",
);

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.internal_message.title"),
        field: "title",
        attrs: { placeholder: $t("common.placeholder.input"), clearable: true },
      },
      {
        type: "select",
        label: $t("pages.internal_message.status"),
        field: "status",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: [
          { label: $t("enum.internalMessageRecipient.status.SENT"), value: "SENT" },
          { label: $t("enum.internalMessageRecipient.status.RECEIVED"), value: "RECEIVED" },
          { label: $t("enum.internalMessageRecipient.status.READ"), value: "READ" },
        ],
      },
      {
        type: "date-picker",
        label: $t("pages.internal_message.createdAt"),
        field: "createdAt",
        attrs: {
          type: "datetimerange",
          startPlaceholder: $t("common.placeholder.date"),
          endPlaceholder: $t("common.placeholder.date"),
          clearable: true,
          shortcuts: [
            {
              text: $t("common.dateRange.today"),
              value: () => [dayjs().startOf("day").toDate(), dayjs().endOf("day").toDate()],
            },
            {
              text: $t("common.dateRange.yesterday"),
              value: () => [
                dayjs().subtract(1, "day").startOf("day").toDate(),
                dayjs().subtract(1, "day").endOf("day").toDate(),
              ],
            },
            {
              text: $t("common.dateRange.thisWeek"),
              value: () => [dayjs().startOf("week").toDate(), dayjs().endOf("week").toDate()],
            },
            {
              text: $t("common.dateRange.lastWeek"),
              value: () => [
                dayjs().subtract(1, "week").startOf("week").toDate(),
                dayjs().subtract(1, "week").endOf("week").toDate(),
              ],
            },
            {
              text: $t("common.dateRange.thisMonth"),
              value: () => [dayjs().startOf("month").toDate(), dayjs().endOf("month").toDate()],
            },
            {
              text: $t("common.dateRange.lastMonth"),
              value: () => [
                dayjs().subtract(1, "month").startOf("month").toDate(),
                dayjs().subtract(1, "month").endOf("month").toDate(),
              ],
            },
          ],
        },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const userId = userStore.userInfo?.id;
      if (!userId) return { items: [], total: 0 };

      const { page, pageSize, ...queryParams } = query;
      let startTime: string | undefined;
      let endTime: string | undefined;

      if (
        queryParams.createdAt !== undefined &&
        Array.isArray(queryParams.createdAt) &&
        queryParams.createdAt.length === 2
      ) {
        startTime = dayjs(queryParams.createdAt[0]).format("YYYY-MM-DD HH:mm:ss");
        endTime = dayjs(queryParams.createdAt[1]).format("YYYY-MM-DD HH:mm:ss");
      }

      const result = await fetchListUserInbox(
        new PaginationQuery({
          paging: { page: page || 1, pageSize: pageSize || 10 },
          formValues: {
            recipient_user_id: userId.toString(),
            title: queryParams.title || undefined,
            status: queryParams.status || undefined,
            created_at__gte: startTime,
            created_at__lte: endTime,
          },
        })
      );
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [],
    toolbarRight: [],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    // 导出与列表同口径：区间归一为 gte/lte、recipient_user_id 强制注入（隐私闸门）
    exportFilename: "im-inbox",
    tableAttrs: { border: true, stripe: true, height: "auto" },
    columns: [
      {
        prop: "title",
        label: $t("pages.internal_message.title"),
        minWidth: 200,
        align: "left",
        slotName: "title",
      },
      {
        prop: "status",
        label: $t("pages.internal_message.status"),
        width: 120,
        slotName: "status",
      },
      {
        prop: "readAt",
        label: $t("pages.internal_message.readAt"),
        width: 180,
        slotName: "readAt",
      },
      {
        prop: "createdAt",
        label: $t("pages.internal_message.createdAt"),
        width: 180,
        slotName: "createdAt",
      },
      {
        prop: "operation",
        label: $t("common.table.operation"),
        width: 170,
        slotName: "operation",
        fixed: "right",
      },
    ],
  },
}));

async function handleView(row: any) {
  try {
    const messageId = String(row.messageId);
    detailReadAt.value = row.readAt ? String(row.readAt) : "";
    detailReceivedAt.value = row.receivedAt || row.createdAt || "";
    detailStatus.value = row.status || "";
    detail.value = await fetchGetInternalMessage({ id: messageId });
    detailDialogVisible.value = true;

    const userId = userStore.userInfo?.id;
    if (userId && row.status !== "READ") {
      try {
        await markNotificationAsRead({ userId, recipientIds: [String(row.id)] });
        detailStatus.value = "READ";
        detailReadAt.value = new Date().toISOString();
        pageRef.value?.refresh();
      } catch (err) {
        console.error("[inbox] auto mark read failed", err);
        ElMessage.error($t("common.message.operationFailed"));
      }
    }
  } catch (err) {
    console.error("[inbox] get message detail failed", err);
    ElMessage.error($t("common.message.getDetailFailed"));
  }
}

/* 标记为已读（操作列） */
async function handleMarkRead(row: any) {
  const userId = userStore.userInfo?.id;
  if (!userId) return;
  try {
    await markNotificationAsRead({ userId, recipientIds: [String(row.id)] });
    ElMessage.success($t("common.notice.markedRead"));
    pageRef.value?.refresh();
  } catch (err) {
    console.error("[inbox] mark read failed", err);
    ElMessage.error($t("common.message.operationFailed"));
  }
}

/* 删除（操作列） */
async function handleDelete(row: any) {  try {
    await ElMessageBox.confirm(
      $t("common.text.do_you_want_delete", {
        moduleName: $t("pages.internal_message.moduleName"),
      }),
      $t("common.title.confirm"),
      {
        confirmButtonText: $t("common.button.confirm"),
        cancelButtonText: $t("common.button.cancel"),
        type: "warning",
        lockScroll: false,
      }
    );
  } catch (error) {
    // 取消是 ElMessageBox 的 reject("cancel")，属正常路径；其余形态留痕
    if (error !== "cancel" && error !== "close") {
      console.error("delete confirm dialog rejected unexpectedly", error);
    }
    return;
  }

  const userId = userStore.userInfo?.id;
  if (!userId) return;
  try {
    await deleteNotificationFromInbox({ userId, recipientIds: [String(row.id)] });
    ElMessage.success($t("common.notification.deleteSuccess"));
    pageRef.value?.refresh();
  } catch (error) {
    console.error("删除站内信失败", error);
    ElMessage.error($t("common.notification.deleteFailed"));
  }
}

/* 全部已读（工具栏）：recipientIds 传空 = 标记该用户全部未读 */
const markAllReadLoading = ref(false);
async function handleMarkAllRead() {
  const userId = userStore.userInfo?.id;
  if (!userId) return;
  markAllReadLoading.value = true;
  try {
    await markNotificationAsRead({ userId, recipientIds: [] });
    ElMessage.success($t("common.notice.markedRead"));
    pageRef.value?.refresh();
  } catch (error) {
    console.error("全部标记已读失败", error);
    ElMessage.error($t("common.message.operationFailed"));
  } finally {
    markAllReadLoading.value = false;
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

.message-detail {
  /* md-editor 暗色预览自带近黑底色（--md-bk-color），与抽屉表面冲突——
     置透明融入抽屉，文字颜色继承主题 */
  :deep(.md-editor-previewOnly),
  :deep(.md-editor-previewWrapper),
  :deep(.md-editor-preview) {
    background-color: transparent;
  }

  &__content {
    :deep(img) {
      max-width: 100%;
      height: auto;
    }
  }
}
</style>
