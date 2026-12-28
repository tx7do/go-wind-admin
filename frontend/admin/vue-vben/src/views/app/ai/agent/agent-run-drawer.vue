<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message } from 'ant-design-vue';

import { globalSSEClient, SSE_EVENT } from '@go-wind/admin-core';
import { fetchAiAgentApp, runAiAgentApp } from '#/api';

interface RunResult {
  status?: string;
  output?: string;
  error?: string;
  trace?: string;
  totalTokens?: number;
  durationMs?: number;
}

const emit = defineEmits<{ success: [] }>();

function onFrame(data: any) {
  if (!data || typeof data !== 'object' || data.appId !== app.value?.id) return;
  if (data.phase === 'node_end') {
    liveSteps.value.push({
      nodeId: data.nodeId,
      type: '',
      status: data.status ?? 'ok',
      ms: 0,
      summary: data.summary,
    });
  } else if (data.phase === 'error') {
    liveSteps.value.push({
      nodeId: '',
      type: '',
      status: 'error',
      ms: 0,
      error: data.summary,
    });
  }
}

const [Drawer, drawerApi] = useVbenDrawer({
  class: 'w-[520px]',
  confirmText: $t('page.aiAgent.runs.run'),
  onConfirm: async () => {
    for (const v of inputVars.value) {
      if (v.required && !runForm[v.name!]) {
        message.error(`${v.label ?? v.name} ${$t('page.aiAgent.runs.requiredInput')}`);
        return;
      }
    }
    drawerApi.setState({ loading: true });
    liveSteps.value = [];
    result.value = undefined;
    try {
      const run = await runAiAgentApp(app.value.id, { ...runForm });
      result.value = run as RunResult;
      message.success($t('page.aiAgent.runs.testSent'));
      emit('success');
    } catch (error: any) {
      console.error('[ai-agent] run failed', error);
      result.value = { status: 'FAILED', error: error?.message || $t('page.aiAgent.runs.testFailed') };
      message.error(error?.message || $t('page.aiAgent.runs.testFailed'));
    } finally {
      drawerApi.setState({ loading: false });
    }
  },
  onOpenChange(isOpen) {
    // 关闭时注销订阅（反复开关会累加回调），并清空上一次的实时帧与结果
    if (!isOpen) {
      offFrame?.();
      offFrame = undefined;
      liveSteps.value = [];
      result.value = undefined;
      return;
    }
    const data = drawerApi.getData<{ row: any }>() ?? { row: {} };
    app.value = data.row ?? {};
    Object.keys(runForm).forEach((k) => delete runForm[k]);
    liveSteps.value = [];
    result.value = undefined;
    globalSSEClient.on(SSE_EVENT.AgentRun, onFrame);
    offFrame = () => globalSSEClient.off(SSE_EVENT.AgentRun, onFrame);
    // start 节点 inputVars 声明解析（graph JSON 里取）
    const parseInputVars = (graph?: string) => {
      try {
        const g = graph ? JSON.parse(graph) : {};
        const start = (g.nodes ?? []).find((n: any) => n.type === 'start');
        inputVars.value = start?.data?.inputVars ?? [];
      } catch {
        // graph JSON 解析失败时按无输入变量处理
        inputVars.value = [];
      }
    };
    // 先以列表行占位，再经 Get 拉全量（行字段可能被裁剪/滞后，graph 的事实源是 Get）
    parseInputVars(app.value.graph);
    if (app.value?.id) {
      fetchAiAgentApp(app.value.id)
        .then((resp: any) => {
          app.value = resp;
          parseInputVars(resp?.graph);
        })
        .catch((error: any) => {
          console.error('[ai-agent-run-drawer] load app detail failed', error);
        });
    }
  },
});

const app = ref<any>({});
const liveSteps = ref<Array<Record<string, any>>>([]);
const result = ref<RunResult | undefined>();
let offFrame: (() => void) | undefined;
const runForm = reactive<Record<string, string>>({});
const inputVars = ref<Array<{ name?: string; label?: string; required?: boolean }>>([]);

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
</script>

<template>
  <Drawer :title="$t('page.aiAgent.runs.testTitle', { name: app?.name || '' })">
    <div class="rounded-lg border border-border bg-muted/30 p-4 pb-1">
      <div class="mb-3 text-xs font-medium tracking-wider text-muted-foreground">
        {{ $t('page.aiAgent.runs.inputTitle') }}
      </div>
      <a-form layout="vertical">
        <a-form-item
          v-for="v in inputVars"
          :key="v.name"
          :label="v.label || v.name"
          :required="v.required"
        >
          <a-textarea
            v-model:value="runForm[v.name!]"
            :auto-size="{ minRows: 3, maxRows: 8 }"
            :placeholder="$t('page.aiAgent.runs.inputPlaceholder', { label: v.label || v.name })"
          />
        </a-form-item>
        <div v-if="inputVars.length === 0" class="pb-3 text-xs text-muted-foreground">
          {{ $t('page.aiAgent.runs.noInputs') }}
        </div>
      </a-form>
    </div>

    <div
      v-if="result || traceSteps.length > 0"
      class="mt-4 rounded-lg border border-border bg-muted/30 p-4"
    >
      <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
        <div class="text-xs font-medium tracking-wider text-muted-foreground">
          {{ $t('page.aiAgent.runs.resultTitle') }}
        </div>
        <div v-if="result" class="flex flex-wrap items-center gap-1.5">
          <a-tag :color="result.status === 'SUCCEEDED' ? 'success' : 'error'" class="m-0">
            {{
              result.status === 'SUCCEEDED'
                ? $t('page.aiAgent.runs.succeeded')
                : $t('page.aiAgent.runs.failed')
            }}
          </a-tag>
          <a-tag v-if="result.totalTokens != null" class="m-0 font-mono text-xs">
            {{ $t('page.aiAgent.runs.tokens', { total: result.totalTokens }) }}
          </a-tag>
          <a-tag v-if="result.durationMs != null" class="m-0 font-mono text-xs">
            {{ result.durationMs }}ms
          </a-tag>
        </div>
      </div>

      <div
        v-if="result?.error"
        class="mb-3 whitespace-pre-wrap rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-xs text-destructive"
      >
        {{ result.error }}
      </div>

      <div v-if="result?.output != null" class="mb-3">
        <div class="mb-1.5 text-xs font-medium text-muted-foreground">
          {{ $t('page.aiAgent.runs.output') }}
        </div>
        <pre
          class="m-0 max-h-72 overflow-auto whitespace-pre-wrap rounded-md border border-border bg-background px-3 py-2.5 text-xs leading-relaxed"
        >{{ result.output }}</pre>
      </div>

      <div v-if="traceSteps.length > 0">
        <div class="mb-2 text-xs font-medium text-muted-foreground">
          {{ $t('page.aiAgent.runs.trace') }}
        </div>
        <a-timeline>
          <a-timeline-item
            v-for="(step, idx) in traceSteps"
            :key="`${step.nodeId || 'step'}_${idx}`"
            :color="step.status === 'ok' ? 'green' : 'red'"
          >
            <div class="text-xs">
              <div class="flex flex-wrap items-center gap-1.5">
                <code class="font-mono text-[11px]">{{ step.nodeId }}</code>
                <a-tag v-if="step.type" class="m-0 text-[11px]">{{ step.type }}</a-tag>
                <span v-if="step.ms > 0" class="text-muted-foreground">{{ step.ms }}ms</span>
              </div>
              <div v-if="step.summary" class="mt-1 whitespace-pre-wrap text-muted-foreground">
                {{ String(step.summary).slice(0, 200) }}
              </div>
              <div v-if="step.error" class="mt-1 text-destructive">{{ step.error }}</div>
            </div>
          </a-timeline-item>
        </a-timeline>
      </div>
    </div>
  </Drawer>
</template>
