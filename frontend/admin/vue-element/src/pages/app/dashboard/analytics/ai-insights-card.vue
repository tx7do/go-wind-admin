<template>
  <div class="ai-insights-card">
    <div class="ai-insights-glow" />

    <!-- 头部 -->
    <div class="ai-insights-header">
      <div class="ai-insights-header__left">
        <div class="ai-insights-icon">
          <Icon icon="lucide:bot" :width="18" :height="18" />
        </div>
        <div>
          <div class="ai-insights-title">{{ t("pages.dashboard.aiInsights.title") }}</div>
          <div class="ai-insights-subtitle">
            {{ t("pages.dashboard.aiInsights.subtitle") }}
            <template v-if="generatedAt">
              · {{ t("pages.dashboard.aiInsights.generatedAt", { time: generatedAt }) }}
            </template>
          </div>
        </div>
      </div>
      <el-button type="primary" :loading="insightsLoading" @click="handleScan">
        <Icon icon="lucide:zap" :width="14" :height="14" class="btn-zap" />
        {{ alerts !== null ? t("pages.dashboard.aiInsights.rescan") : t("pages.dashboard.aiInsights.scan") }}
      </el-button>
    </div>

    <!-- 内容态：加载 / 未扫描 / 无异常 / 告警列表 -->
    <el-skeleton v-if="insightsLoading && alerts === null" :rows="4" animated />
    <div v-else-if="alerts === null" class="ai-insights-empty">
      {{ t("pages.dashboard.aiInsights.empty") }}
    </div>
    <div v-else-if="alerts.length === 0" class="ai-insights-empty">
      {{ t("pages.dashboard.aiInsights.noAnomaly") }}
    </div>
    <template v-else>
      <div class="alert-list">
        <div v-for="(a, i) in alerts" :key="i" class="alert-item">
          <span class="alert-bar" :class="`sev-${(a.severity || 'LOW').toLowerCase()}`" />
          <div class="alert-body">
            <div class="alert-title-row">
              <el-tag :type="severityTagType(a.severity)" size="small" effect="plain">
                {{ a.severity || "LOW" }}
              </el-tag>
              <span class="alert-title">{{ renderTitle(a) }}</span>
            </div>
            <div v-if="renderDetail(a)" class="alert-detail">
              {{ renderDetail(a) }}
            </div>
            <div v-if="(a.items || []).length > 0" class="sensitive-list">
              <div
                v-for="(item, j) in a.items || []"
                :key="j"
                class="sensitive-row"
              >
                {{ item.createdAt }} · {{ item.username }} · {{ item.action }} · {{ item.resourceType }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <div v-if="summary" class="assessment">
        <div class="assessment-label">{{ t("pages.dashboard.aiInsights.assessment") }}</div>
        <div class="assessment-text">{{ summary }}</div>
      </div>
    </template>
  </div>
</template>

<script lang="ts" setup>
import { ref } from "vue";
import { ElButton, ElMessage, ElSkeleton, ElTag } from "element-plus";
import { Icon } from "@iconify/vue";
import { i18n, useI18n } from "@go-wind/admin-element";
import { apiClient } from "@/api/client";
import type { AiInsightAlert } from "@/api/generated/admin/service/v1";

const { t } = useI18n();

const alerts = ref<AiInsightAlert[] | null>(null);
const summary = ref("");
const generatedAt = ref("");
const insightsLoading = ref(false);

function severityTagType(severity?: string): "danger" | "warning" | "primary" {
  if (severity === "HIGH") return "danger";
  if (severity === "MEDIUM") return "warning";
  return "primary";
}

function renderTitle(alert: AiInsightAlert): string {
  const templates: Record<string, string> = {
    BRUTE_FORCE: t("pages.dashboard.aiInsights.bruteForceTitle", alert.facts || {}),
    NIGHT_OPS: t("pages.dashboard.aiInsights.nightOpsTitle", alert.facts || {}),
    FAILED_OPS: t("pages.dashboard.aiInsights.failedOpsTitle", alert.facts || {}),
    SENSITIVE_OPS: t("pages.dashboard.aiInsights.sensitiveOpsTitle", alert.facts || {}),
  };
  return templates[alert.type || ""] || alert.facts?.detail || alert.type || "";
}

function renderDetail(alert: AiInsightAlert): string {
  const templates: Record<string, string> = {
    BRUTE_FORCE: t("pages.dashboard.aiInsights.bruteForceDetail", alert.facts || {}),
    NIGHT_OPS: t("pages.dashboard.aiInsights.nightOpsDetail", alert.facts || {}),
    FAILED_OPS: t("pages.dashboard.aiInsights.failedOpsDetail", alert.facts || {}),
  };
  return templates[alert.type || ""] || "";
}

async function handleScan() {
  insightsLoading.value = true;
  try {
    const locale = i18n.global.locale as unknown as { value?: string };
    const lang = locale?.value || "zh-CN";
    const resp = await apiClient.dashboardService.GetAiInsights({ lang } as any);
    alerts.value = resp.alerts ?? [];
    summary.value = resp.summary ?? "";
    generatedAt.value = new Date().toLocaleTimeString(lang, {
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
    });
  } catch (error: any) {
    console.error("dashboard ai insights failed:", error);
    ElMessage.error(error?.message || t("pages.dashboard.aiInsights.failed"));
  } finally {
    insightsLoading.value = false;
  }
}
</script>

<style lang="scss" scoped>
.ai-insights-card {
  position: relative;
  overflow: hidden;
  padding: 20px;
  border-radius: 12px;
  background-color: var(--el-bg-color);
  border: 1px solid var(--gowind-card-border);
  box-shadow: var(--gowind-card-shadow);
}

.ai-insights-glow {
  pointer-events: none;
  position: absolute;
  top: -40px;
  left: -40px;
  width: 112px;
  height: 112px;
  border-radius: 50%;
  opacity: 0.7;
  background: radial-gradient(
    circle,
    color-mix(in srgb, var(--el-color-primary) 12%, transparent) 0%,
    transparent 70%
  );
}

.ai-insights-header {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;

  &__left {
    display: flex;
    align-items: center;
    gap: 12px;
  }
}

.ai-insights-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  border-radius: 8px;
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  color: var(--gowind-primary-text);
}

.ai-insights-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.ai-insights-subtitle {
  margin-top: 2px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.btn-zap {
  margin-right: 4px;
}

.ai-insights-empty {
  position: relative;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.alert-list {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.alert-item {
  display: flex;
  align-items: stretch;
  gap: 12px;
  padding: 12px;
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
}

.alert-bar {
  width: 4px;
  flex-shrink: 0;
  border-radius: 999px;

  &.sev-high {
    background: var(--el-color-danger);
  }
  &.sev-medium {
    background: var(--el-color-warning);
  }
  &.sev-low {
    background: var(--el-color-primary);
  }
}

.alert-body {
  min-width: 0;
}

.alert-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 2px;
}

.alert-title {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.alert-detail {
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.sensitive-list {
  margin-top: 4px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.sensitive-row {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.assessment {
  position: relative;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.assessment-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.assessment-text {
  margin-top: 4px;
  font-size: 14px;
  line-height: 1.6;
  color: var(--el-text-color-primary);
}
</style>
