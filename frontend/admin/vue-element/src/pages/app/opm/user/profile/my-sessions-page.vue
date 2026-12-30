<template>
  <div class="w-full space-y-4">
    <!-- 顶部概览栏 -->
    <div
      class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50/70 px-4 py-3 dark:border-[#243247] dark:bg-[#0f172a]/55"
    >
      <div class="flex items-center gap-2.5">
        <IconifyIcon icon="ri:computer-line" class="text-slate-500 dark:text-slate-400" />
        <span class="text-xs text-slate-600 dark:text-slate-300">
          {{ $t("pages.online_session.mySessionsHint") }}
        </span>
        <ElTag type="primary" size="small" class="!m-0 !rounded-full font-mono text-[11px]">
          {{ items.length }}
        </ElTag>
      </div>

      <ElPopconfirm
        v-if="otherSessions.length > 0"
        :title="$t('pages.profile.revokeOthersConfirm', { count: otherSessions.length })"
        :confirm-button-text="$t('pages.online_session.revoke')"
        :cancel-button-text="$t('common.button.cancel')"
        @confirm="handleRevokeAllOthers"
      >
        <template #reference>
          <ElButton type="danger" plain size="small" :loading="revokingAll">
            <IconifyIcon icon="ri:logout-box-r-line" class="mr-1 text-sm" />
            {{ $t("pages.profile.revokeOthersBtn") }}
          </ElButton>
        </template>
      </ElPopconfirm>
    </div>

    <vxe-table
      :loading="isLoading"
      :data="items"
      border
      stripe
      max-height="420"
      :row-config="{ isHover: true, keyField: 'jti' }"
      :scroll-y="{ enabled: true, gt: 50 }"
      :empty-text="$t('pages.online_session.noSessions')"
    >
      <vxe-column :title="$t('pages.online_session.clientType')" width="110">
        <template #default="{ row }">
          <ElTag :type="row.clientType === 'app' ? 'warning' : 'primary'" size="small" class="!m-0">
            {{
              row.clientType === "app"
                ? $t("pages.online_session.clientApp")
                : $t("pages.online_session.clientAdmin")
            }}
          </ElTag>
        </template>
      </vxe-column>

      <vxe-column :title="$t('pages.online_session.ipAddress')" width="140">
        <template #default="{ row }">
          <span v-if="row.ipAddress" class="font-mono text-xs tabular-nums">
            {{ row.ipAddress }}
          </span>
          <span v-else class="text-slate-400">-</span>
        </template>
      </vxe-column>

      <vxe-column :title="$t('pages.online_session.userAgent')" min-width="220">
        <template #default="{ row }">
          <ElTooltip v-if="row.userAgent" :content="row.userAgent" placement="top">
            <span class="cursor-help truncate font-mono text-xs text-slate-700 dark:text-slate-300">
              {{ formatUserAgent(row.userAgent) }}
            </span>
          </ElTooltip>
          <span v-else class="text-slate-400">-</span>
        </template>
      </vxe-column>

      <vxe-column :title="$t('pages.online_session.loginAt')" width="168">
        <template #default="{ row }">
          <span class="font-mono text-xs tabular-nums">
            {{ formatDateTime(row.loginAt ?? "") || "-" }}
          </span>
        </template>
      </vxe-column>

      <vxe-column :title="$t('pages.online_session.status')" width="120" fixed="right">
        <template #default="{ row }">
          <ElTag v-if="row.current" type="success" size="small" class="!m-0">
            {{ $t("pages.online_session.currentSession") }}
          </ElTag>
          <ElPopconfirm
            v-else
            :title="$t('pages.online_session.revokeConfirm')"
            :confirm-button-text="$t('pages.online_session.revoke')"
            :cancel-button-text="$t('common.button.cancel')"
            @confirm="handleRevoke(row)"
          >
            <template #reference>
              <ElButton type="danger" plain size="small">
                <IconifyIcon icon="ri:logout-box-r-line" class="mr-1 text-sm" />
                {{ $t("pages.online_session.revoke") }}
              </ElButton>
            </template>
          </ElPopconfirm>
        </template>
      </vxe-column>
    </vxe-table>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { Icon as IconifyIcon } from "@iconify/vue";
import { ElMessage } from "element-plus";
import { formatDateTime } from "@/utils";
import { $t } from "@go-wind/admin-element";
import {
  useListMyOnlineSessions,
  useRevokeMyOnlineSession,
} from "@/api/composables";
import type { online_sessionservicev1_OnlineSession } from "@/api/generated/admin/service/v1";

/** 将冗长的 User-Agent 解析为简洁的「浏览器 · 操作系统」展示 */
function formatUserAgent(ua?: string): string {
  if (!ua) return "-";
  if (ua.startsWith("curl/")) return ua;
  let browser = "";
  const edge = ua.match(/Edg\/([\d.]+)/);
  const chrome = ua.match(/Chrome\/([\d.]+)/);
  const firefox = ua.match(/Firefox\/([\d.]+)/);
  const safari = ua.match(/Version\/([\d.]+).*Safari/);
  if (edge) browser = `Edge ${edge[1].split(".")[0]}`;
  else if (chrome) browser = `Chrome ${chrome[1].split(".")[0]}`;
  else if (firefox) browser = `Firefox ${firefox[1].split(".")[0]}`;
  else if (safari) browser = `Safari ${safari[1].split(".")[0]}`;

  let os = "";
  if (/Windows NT 10/.test(ua)) os = "Windows";
  else if (/Mac OS X/.test(ua)) os = "macOS";
  else if (/Linux/.test(ua)) os = "Linux";
  else if (/Android/.test(ua)) os = "Android";
  else if (/iPhone|iPad/.test(ua)) os = "iOS";

  if (browser && os) return `${browser} · ${os}`;
  return browser || os || ua;
}

const { data, isLoading } = useListMyOnlineSessions();
const { mutateAsync: revoke } = useRevokeMyOnlineSession();
const revokingAll = ref(false);

// 通过 computed 派生，保证 useQuery 数据返回后视图响应式更新
const items = computed(
  () => (data.value?.items ?? []) as online_sessionservicev1_OnlineSession[],
);
const otherSessions = computed(() => items.value.filter((s) => !s.current && s.jti));

async function handleRevoke(row: online_sessionservicev1_OnlineSession) {
  if (!row.jti) return;
  try {
    await revoke({ clientType: row.clientType, jti: row.jti });
    ElMessage.success($t("pages.online_session.revokeSuccess"));
  } catch (error: any) {
    console.error("Failed to revoke session:", error);
    ElMessage.error(error?.message || $t("pages.online_session.revokeFailed"));
  }
}

async function handleRevokeAllOthers() {
  if (otherSessions.value.length === 0) return;
  revokingAll.value = true;
  try {
    await Promise.all(
      otherSessions.value.map((s) =>
        revoke({ clientType: s.clientType, jti: s.jti! }),
      ),
    );
    ElMessage.success($t("pages.profile.revokeOthersSuccess"));
  } catch (error: any) {
    console.error("Failed to revoke other sessions:", error);
    ElMessage.error(error?.message || $t("pages.online_session.revokeFailed"));
  } finally {
    revokingAll.value = false;
  }
}
</script>
