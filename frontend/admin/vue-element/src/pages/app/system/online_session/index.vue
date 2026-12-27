<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @operate="handleOperate">
      <!-- 用户名 -->
      <template #username="scope: any">
        <span class="inline-flex items-center gap-2 font-medium">
          <span class="inline-block h-2 w-2 shrink-0 rounded-full bg-emerald-500" />
          <span class="truncate">{{ scope.row.username || scope.row.userId || "-" }}</span>
        </span>
      </template>

      <!-- 租户 -->
      <template #tenant="scope: any">
        <ElTag v-if="Number(scope.row.tenantId ?? 0) === 0" size="small">
          {{ $t("pages.online_session.platform") }}
        </ElTag>
        <span v-else class="font-mono text-xs tabular-nums">#{{ scope.row.tenantId }}</span>
      </template>

      <!-- 客户端类型 -->
      <template #clientType="scope: any">
        <ElTag size="small" :type="scope.row.clientType === 'app' ? 'danger' : 'primary'">
          {{
            scope.row.clientType === "app"
              ? $t("pages.online_session.clientApp")
              : $t("pages.online_session.clientAdmin")
          }}
        </ElTag>
      </template>

      <!-- 登录 IP -->
      <template #ipAddress="scope: any">
        <div v-if="scope.row.ipAddress" class="inline-flex items-center gap-1.5">
          <span class="font-mono text-xs">{{ scope.row.ipAddress }}</span>
          <ElIcon
            class="shrink-0 cursor-pointer text-[var(--el-color-primary)] opacity-75 hover:opacity-100"
            @click.stop="handleCopy(scope.row.ipAddress)"
          >
            <CopyDocument />
          </ElIcon>
        </div>
        <span v-else class="text-slate-400">-</span>
      </template>

      <!-- 浏览器/设备 -->
      <template #userAgent="scope: any">
        <ElTooltip
          :content="scope.row.userAgent || '-'"
          placement="top-start"
          :show-after="300"
        >
          <span class="ua-cell text-xs">
            {{ parseUserAgent(scope.row.userAgent) }}
          </span>
        </ElTooltip>
      </template>

      <!-- 设备 ID -->
      <template #deviceId="scope: any">
        <span v-if="scope.row.deviceId" class="font-mono text-xs">{{ scope.row.deviceId }}</span>
        <span v-else class="text-slate-400">-</span>
      </template>
    </ProPage>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElIcon, ElMessage, ElMessageBox, ElTag, ElTooltip } from "element-plus";
import { CopyDocument } from "@element-plus/icons-vue";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import type { online_sessionservicev1_OnlineSession as OnlineSession } from "@/api/generated/admin/service/v1";
import {
  fetchListOnlineSessions,
  useForceLogoutSession,
} from "@/api/composables";
import { PaginationQuery } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const { mutateAsync: forceLogout } = useForceLogoutSession();

const pageRef = ref();

/** 轻量解析 User-Agent 为可读摘要（如 Chrome 159 · Windows） */
function parseUserAgent(ua?: string): string {
  if (!ua) return "-";
  let browser = "";
  const edge = ua.match(/Edg\/(\d+)/);
  const chrome = ua.match(/Chrome\/(\d+)/);
  const firefox = ua.match(/Firefox\/(\d+)/);
  const safari = ua.match(/Version\/(\d+).*Safari/);
  if (edge) browser = `Edge ${edge[1]}`;
  else if (chrome) browser = `Chrome ${chrome[1]}`;
  else if (firefox) browser = `Firefox ${firefox[1]}`;
  else if (safari) browser = `Safari ${safari[1]}`;

  let os = "";
  if (/Windows NT/.test(ua)) os = "Windows";
  else if (/Mac OS X/.test(ua)) os = /iPhone|iPad/.test(ua) ? "iOS" : "macOS";
  else if (/Android/.test(ua)) os = "Android";
  else if (/Linux/.test(ua)) os = "Linux";

  if (browser && os) return `${browser} · ${os}`;
  return browser || os || ua;
}

async function handleCopy(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success($t("common.notification.copy_success"));
  } catch (error) {
    console.error("复制失败", error);
  }
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  rowKey: "jti",
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: $t("pages.online_session.keyword"),
        field: "keyword",
        attrs: {
          placeholder: $t("pages.online_session.keywordPlaceholder"),
          clearable: true,
        },
      },
    ],
  },

  table: {
    listAction: async (query: any) => {
      const { page, pageSize, ...queryParams } = query;
      const result = await fetchListOnlineSessions({
        page: page || 1,
        pageSize: pageSize || 10,
        keyword: (queryParams.keyword as string) || undefined,
      });
      return { items: result.items || [], total: result.total || 0 };
    },
    toolbar: [],
    toolbarRight: [],
    defaultToolbar: ["exports", "refresh", "zoom", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "username",
        label: $t("pages.online_session.username"),
        minWidth: 140,
        slotName: "username",
      },
      {
        prop: "tenantId",
        label: $t("pages.online_session.tenant"),
        width: 90,
        slotName: "tenant",
      },
      {
        prop: "clientType",
        label: $t("pages.online_session.clientType"),
        width: 100,
        slotName: "clientType",
      },
      {
        prop: "ipAddress",
        label: $t("pages.online_session.ipAddress"),
        width: 160,
        slotName: "ipAddress",
      },
      {
        prop: "userAgent",
        label: $t("pages.online_session.userAgent"),
        minWidth: 200,
        slotName: "userAgent",
      },
      {
        prop: "deviceId",
        label: $t("pages.online_session.deviceId"),
        width: 140,
        slotName: "deviceId",
      },
      {
        prop: "loginAt",
        label: $t("pages.online_session.loginAt"),
        width: 170,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "action",
        label: $t("common.table.action"),
        fixed: "right",
        width: 120,
        cellType: "tool",
        buttons: [
          {
            name: "forceLogout",
            label: $t("pages.online_session.forceLogout"),
            icon: "lucide:log-out",
            attrs: { type: "danger", link: true },
          },
        ],
      },
    ],
  },
}));

/* 强制下线：确认后吊销该会话的访问/刷新令牌 */
async function handleOperate(data: { name: string; row: OnlineSession }) {
  if (data.name !== "forceLogout") return;
  const row = data.row;
  if (!row.jti || row.userId === undefined) return;

  try {
    await ElMessageBox.confirm(
      $t("pages.online_session.forceLogoutConfirmContent", {
        user: row.username || String(row.userId),
      }),
      $t("pages.online_session.forceLogoutConfirmTitle"),
      {
        confirmButtonText: $t("pages.online_session.forceLogout"),
        cancelButtonText: $t("common.button.cancel"),
        type: "warning",
      }
    );
  } catch {
    return; // 用户取消
  }

  try {
    await forceLogout({
      clientType: row.clientType,
      userId: row.userId,
      jti: row.jti,
    });
    ElMessage.success($t("pages.online_session.forceLogoutSuccess"));
    pageRef.value?.refresh();
  } catch (error: any) {
    console.error("强制下线失败", error);
    ElMessage.error(error?.message || $t("pages.online_session.forceLogoutFailed"));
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
.ua-cell {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: middle;
}
</style>
