<template>
  <ProModal
    v-model:visible="visible"
    :title="runTitle"
    :loading="running"
    :config="{
      component: 'drawer',
      drawer: { size: 520, closeOnClickModal: false },
    }"
  >
    <div class="section-card">
      <div class="section-title">{{ t("pages.ai_agent.runs.inputTitle") }}</div>
      <ElForm ref="formRef" :model="runForm" label-position="top" class="drawer-form">
        <ElFormItem
          v-for="v in inputVars"
          :key="v.name"
          :label="v.label || v.name"
          :prop="v.name"
          :rules="v.required ? [{ required: true, message: t('pages.ai_agent.runs.requiredInput') }] : []"
        >
          <ElInput
            v-model="runForm[v.name!]"
            type="textarea"
            :autosize="{ minRows: 3, maxRows: 8 }"
            :placeholder="t('pages.ai_agent.runs.inputPlaceholder', { label: v.label || v.name })"
          />
        </ElFormItem>
        <div v-if="inputVars.length === 0" class="field-tip">
          {{ t("pages.ai_agent.runs.noInputs") }}
        </div>
      </ElForm>
    </div>

    <div v-if="result || traceSteps.length > 0" class="section-card result-card">
      <div class="result-header">
        <div class="section-title">{{ t("pages.ai_agent.runs.resultTitle") }}</div>
        <div v-if="result" class="result-meta">
          <ElTag :type="result.status === 'SUCCEEDED' ? 'success' : 'danger'" size="small">
            {{
              result.status === "SUCCEEDED"
                ? t("pages.ai_agent.runs.succeeded")
                : t("pages.ai_agent.runs.failed")
            }}
          </ElTag>
          <ElTag v-if="result.totalTokens != null" size="small" type="info" class="mono-tag">
            {{ t("pages.ai_agent.runs.tokens", { total: result.totalTokens }) }}
          </ElTag>
          <ElTag v-if="result.durationMs != null" size="small" type="info" class="mono-tag">
            {{ result.durationMs }}ms
          </ElTag>
        </div>
      </div>

      <div v-if="result?.error" class="result-error">{{ result.error }}</div>

      <div v-if="result?.output != null" class="result-block">
        <div class="result-label">{{ t("pages.ai_agent.runs.output") }}</div>
        <pre class="result-output">{{ result.output }}</pre>
      </div>

      <div v-if="traceSteps.length > 0" class="result-block">
        <div class="result-label">{{ t("pages.ai_agent.runs.trace") }}</div>
        <ElTimeline class="trace-timeline">
          <ElTimelineItem
            v-for="(step, idx) in traceSteps"
            :key="`${step.nodeId || 'step'}_${idx}`"
            :type="step.status === 'ok' ? 'success' : 'danger'"
          >
            <div class="trace-item">
              <div class="trace-head">
                <code class="trace-node">{{ step.nodeId }}</code>
                <ElTag v-if="step.type" size="small" type="info">{{ step.type }}</ElTag>
                <span v-if="step.ms > 0" class="trace-ms">{{ step.ms }}ms</span>
              </div>
              <div v-if="step.summary" class="trace-summary">
                {{ String(step.summary).slice(0, 200) }}
              </div>
              <div v-if="step.error" class="trace-error">{{ step.error }}</div>
            </div>
          </ElTimelineItem>
        </ElTimeline>
      </div>
    </div>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="visible = false">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="running" @click="handleRun">
          {{ t("pages.ai_agent.runs.run") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, onUnmounted, reactive, ref, watch } from "vue";
import {
  ElButton,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessage,
  ElTag,
  ElTimeline,
  ElTimelineItem,
} from "element-plus";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useI18n } from "@go-wind/admin-element";
import { globalSSEClient, SSE_EVENT } from "@go-wind/admin-core";
import { fetchAiAgentApp, runAiAgentApp } from "@/api/composables";

interface RunResult {
  status?: string;
  output?: string;
  error?: string;
  trace?: string;
  totalTokens?: number;
  durationMs?: number;
}

const emit = defineEmits<{
  success: [];
}>();

const { t } = useI18n();

const formRef = ref();
const running = ref(false);
const app = ref<any>();
const runForm = reactive<Record<string, string>>({});
const result = ref<RunResult | undefined>();

const visible = ref(false);

const runTitle = computed(() => t("pages.ai_agent.runs.testTitle", { name: app.value?.name || "" }));

// start 节点 inputVars 声明解析（graph JSON 里取）
const inputVars = computed(() => {
  if (!app.value?.graph) return [];
  try {
    const g = JSON.parse(app.value.graph);
    const start = (g.nodes ?? []).find((n: any) => n.type === "start");
    return (start?.data?.inputVars ?? []) as { name: string; label?: string; required?: boolean }[];
  } catch {
    // 非法 JSON 图配置按无输入变量处理
    return [];
  }
});

const liveSteps = ref<Array<Record<string, any>>>([]);

const traceSteps = computed<any[]>(() => {
  if (result.value?.trace) {
    try {
      return JSON.parse(result.value.trace);
    } catch {
      // 响应 trace 非合法 JSON 时保留 SSE 实时帧
      return liveSteps.value;
    }
  }
  return liveSteps.value;
});

function onFrame(data: any) {
  if (!data || typeof data !== "object" || data.appId !== app.value?.id) return;
  if (data.phase === "node_end") {
    liveSteps.value.push({
      nodeId: data.nodeId,
      type: "",
      status: data.status ?? "ok",
      ms: 0,
      summary: data.summary,
    });
  } else if (data.phase === "error") {
    liveSteps.value.push({
      nodeId: "",
      type: "",
      status: "error",
      ms: 0,
      error: data.summary,
    });
  }
}

function open(row: any) {
  app.value = row;
  Object.keys(runForm).forEach((k) => delete runForm[k]);
  liveSteps.value = [];
  result.value = undefined;
  visible.value = true;
  // 本用户流上的 ai_agent_run 帧（appId 过滤在 handler 内）；尽力而为，同步响应为准。
  // 注销用同一回调引用（组件重挂载反复 on 会累加）；unmount 兜底
  globalSSEClient.on(SSE_EVENT.AgentRun, onFrame);
  // 行字段可能被裁剪/滞后：graph 的事实源是 Get，拉全量刷新 inputVars
  if (row?.id) {
    fetchAiAgentApp(row.id)
      .then((resp: any) => {
        app.value = resp;
      })
      .catch((error: any) => {
        console.error("[ai-agent-run-drawer] load app detail failed:", error);
      });
  }
}

onUnmounted(() => {
  globalSSEClient.off(SSE_EVENT.AgentRun, onFrame);
});

watch(visible, (v) => {
  if (!v) {
    globalSSEClient.off(SSE_EVENT.AgentRun, onFrame);
    liveSteps.value = [];
    result.value = undefined;
  }
});

async function handleRun() {
  const valid = await formRef.value
    ?.validate()
    .then(() => true, () => false);
  if (!valid) return;
  running.value = true;
  liveSteps.value = [];
  result.value = undefined;
  try {
    const run = await runAiAgentApp(app.value.id, { ...runForm });
    result.value = run as RunResult;
    ElMessage.success(t("pages.ai_agent.runs.testSent"));
    emit("success");
  } catch (error: any) {
    console.error("agent run failed:", error);
    result.value = { status: "FAILED", error: error?.message || t("pages.ai_agent.runs.testFailed") };
    ElMessage.error(error?.message || t("pages.ai_agent.runs.testFailed"));
  } finally {
    running.value = false;
  }
}

defineExpose({ open });
</script>

<style lang="scss" scoped>
.section-card {
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background-color: var(--el-fill-color-blank);
}

.result-card {
  margin-top: 16px;
}

.section-title {
  margin-bottom: 12px;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: var(--el-text-color-secondary);
}

.drawer-form {
  :deep(.el-form-item:last-child) {
    margin-bottom: 0;
  }
}

.field-tip {
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.result-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;

  .section-title {
    margin-bottom: 0;
  }
}

.result-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.mono-tag {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.result-error {
  margin-bottom: 12px;
  padding: 8px 12px;
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  color: var(--el-color-danger);
  border: 1px solid var(--el-color-danger-light-5);
  border-radius: 6px;
  background-color: var(--el-color-danger-light-9);
}

.result-block {
  margin-top: 12px;

  &:first-of-type {
    margin-top: 0;
  }
}

.result-label {
  margin-bottom: 6px;
  font-size: 12px;
  font-weight: 500;
  color: var(--el-text-color-secondary);
}

.result-output {
  max-height: 288px;
  margin: 0;
  padding: 10px 12px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  color: var(--el-text-color-primary);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  background-color: var(--el-fill-color-light);
}

.trace-timeline {
  padding-left: 4px;
}

.trace-item {
  font-size: 12px;
}

.trace-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.trace-node {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
}

.trace-ms {
  color: var(--el-text-color-secondary);
}

.trace-summary {
  margin-top: 4px;
  white-space: pre-wrap;
  color: var(--el-text-color-secondary);
}

.trace-error {
  margin-top: 4px;
  color: var(--el-color-danger);
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
