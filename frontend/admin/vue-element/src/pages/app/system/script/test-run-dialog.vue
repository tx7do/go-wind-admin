<template>
  <ElDialog
    v-model="visible"
    :title="$t('pages.script.testRunTitle', { name: script?.name ?? '-' })"
    width="640px"
    :close-on-click-modal="false"
    append-to-body
  >
    <!-- 顶部元数据条 -->
    <div
      class="mb-4 flex flex-wrap items-center gap-4 rounded-lg border border-slate-200 bg-slate-50/60 px-3.5 py-2.5 text-xs dark:border-[#263349] dark:bg-[#161f30]/60"
    >
      <div class="flex items-center gap-2">
        <span class="text-slate-500 dark:text-slate-400">{{ $t("pages.script.language") }}</span>
        <ElTag
          size="small"
          :type="(script?.language ? scriptLanguageToTagType(script.language) : 'info') as any"
          class="font-mono"
        >
          {{ script?.language ? scriptLanguageToName(script.language) : "-" }}
        </ElTag>
      </div>
      <div class="flex items-center gap-2">
        <span class="text-slate-500 dark:text-slate-400">{{ $t("pages.script.hookPoint") }}</span>
        <ElTag
          v-if="script?.hookPoint"
          size="small"
          type="primary"
          effect="plain"
          class="font-mono text-xs"
        >
          {{ script.hookPoint }}
        </ElTag>
        <ElTag v-else size="small" type="info" effect="plain">
          {{ $t("pages.script.unmounted") }}
        </ElTag>
      </div>
    </div>

    <div class="mb-2 text-xs text-[var(--el-text-color-secondary)]">
      {{ $t("pages.script.testRunInput") }}
    </div>

    <div
      v-for="(row, index) in inputRows"
      :key="index"
      class="mb-2 flex items-center gap-2"
    >
      <ElInput
        v-model="row.key"
        class="font-mono text-xs"
        :placeholder="$t('pages.script.testRunInputKey')"
        style="width: 180px"
      />
      <ElInput
        v-model="row.value"
        class="font-mono text-xs"
        :placeholder="$t('pages.script.testRunInputValue')"
      />
      <ElButton type="danger" plain :icon="Delete" @click="inputRows.splice(index, 1)" />
    </div>

    <ElButton class="mb-4 w-full" :icon="Plus" @click="addInputRow">
      {{ $t("pages.script.testRunAddInput") }}
    </ElButton>

    <ElAlert
      v-if="hadInvalidJson"
      type="warning"
      :title="$t('pages.script.testRunInvalidJson')"
      show-icon
      class="mb-3"
      :closable="false"
    />

    <template v-if="result">
      <ElAlert
        :type="result.success ? 'success' : 'error'"
        :title="
          result.success ? $t('pages.script.testRunSuccess') : $t('pages.script.testRunFailed')
        "
        show-icon
        :closable="false"
        class="mb-3"
      >
        <template v-if="!result.success && result.error" #default>
          <pre class="m-0 whitespace-pre-wrap font-mono text-xs">{{ result.error }}</pre>
        </template>
      </ElAlert>

      <div
        class="mb-1.5 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400"
      >
        <span>{{ $t("pages.script.testRunOutput") }}</span>
        <span class="font-mono tabular-nums">
          {{ $t("pages.script.testRunDuration") }}: {{ result.durationMs ?? 0 }}ms
        </span>
      </div>
      <div
        class="max-h-60 overflow-auto rounded-lg border border-slate-200 bg-slate-50/60 p-3 dark:border-[#263349] dark:bg-[#161f30]"
      >
        <span v-if="contextEntries.length === 0" class="text-xs text-slate-400">
          {{ $t("pages.script.testRunNoOutput") }}
        </span>
        <pre
          v-else
          class="m-0 whitespace-pre-wrap break-all font-mono text-xs leading-relaxed"
        ><span
            v-for="(tok, idx) in contextTokens"
            :key="idx"
            :class="JSON_TOKEN_CLASS[tok.type]"
          >{{ tok.text }}</span></pre>
      </div>
    </template>

    <template #footer>
      <ElButton @click="visible = false">{{ $t("common.button.cancel") }}</ElButton>
      <ElButton
        type="primary"
        :icon="VideoPlay"
        :loading="loading"
        :disabled="!script?.id"
        @click="handleRun"
      >
        {{ $t("pages.script.testRunRun") }}
      </ElButton>
    </template>
  </ElDialog>
</template>

<script lang="ts" setup>
import { computed, ref } from "vue";
import { ElAlert, ElButton, ElDialog, ElInput, ElMessage, ElTag } from "element-plus";
import { Delete, Plus, VideoPlay } from "@element-plus/icons-vue";

import {
  scriptLanguageToName,
  scriptLanguageToTagType,
  useTestRunScript,
} from "@/api/composables";
import type {
  scriptservicev1_Script,
  scriptservicev1_TestRunScriptResponse,
} from "@/api/generated/admin/service/v1";
import { $t } from "@go-wind/admin-element";
import { JSON_TOKEN_CLASS, formatMaybeJson, tokenizeJson } from "../task/task-format";

const emit = defineEmits<{
  success: [];
}>();

const visible = ref(false);
const script = ref<scriptservicev1_Script | undefined>();
const inputRows = ref<Array<{ key: string; value: string }>>([]);
const result = ref<scriptservicev1_TestRunScriptResponse>();
const hadInvalidJson = ref(false);

const { mutateAsync: testRun, isPending: loading } = useTestRunScript();

const contextEntries = computed(() => Object.entries(result.value?.context || {}));

const contextTokens = computed(() => {
  if (contextEntries.value.length === 0) return [];
  const raw = JSON.stringify(
    Object.fromEntries(contextEntries.value.map(([k, v]) => [k, safeParse(v)])),
    null,
    2
  );
  return tokenizeJson(formatMaybeJson(raw));
});

function addInputRow() {
  inputRows.value.push({ key: "", value: "" });
}

function open(row: scriptservicev1_Script) {
  script.value = row;
  inputRows.value = [];
  result.value = undefined;
  hadInvalidJson.value = false;
  visible.value = true;
}

async function handleRun() {
  if (!script.value?.id) return;

  const input: Record<string, string> = {};
  let invalid = false;
  for (const row of inputRows.value) {
    const key = row.key.trim();
    if (!key) continue;
    input[key] = row.value;
    if (row.value.trim() !== "") {
      try {
        JSON.parse(row.value);
      } catch {
        // JSON 格式探测失败时标记为非法 JSON
        invalid = true;
      }
    }
  }
  hadInvalidJson.value = invalid;

  try {
    result.value = await testRun({ id: script.value.id, input });
    if (result.value.success) {
      emit("success");
    }
  } catch (error) {
    console.error("脚本试运行失败", error);
    ElMessage.error($t("pages.script.fetchFailed"));
  }
}

/** 后端上下文值是 JSON 字符串，展示时还原为对象字面量 */
function safeParse(value: string): unknown {
  try {
    return JSON.parse(value);
  } catch {
    // 非 JSON 上下文值按原字符串回显
    return value;
  }
}

defineExpose({
  open,
});
</script>
