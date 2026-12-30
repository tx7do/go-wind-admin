<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: '820px' } }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <div class="space-y-4">
        <!-- 基本信息 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="grid grid-cols-1 gap-x-4 md:grid-cols-2">
            <ElFormItem :label="$t('pages.script.name')" prop="name">
              <ElInput
                v-model="formData.name"
                :placeholder="$t('pages.script.namePlaceholder')"
                clearable
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.script.language')" prop="language">
              <ElRadioGroup v-model="formData.language" @change="handleLanguageChanged">
                <ElRadioButton
                  v-for="item in scriptLanguageList"
                  :key="item.value"
                  :value="item.value"
                >
                  {{ item.label }}
                </ElRadioButton>
              </ElRadioGroup>
              <div class="form-extra">
                {{
                  formData.language === "LUA"
                    ? $t("pages.script.languageLuaTip")
                    : $t("pages.script.languageJavascriptTip")
                }}
              </div>
            </ElFormItem>

            <ElFormItem :label="$t('pages.script.hookPoint')" prop="hookPoint">
              <ElAutocomplete
                v-model="formData.hookPoint"
                :fetch-suggestions="queryHookPoints"
                :placeholder="$t('pages.script.hookPointPlaceholder')"
                class="font-mono"
                clearable
                style="width: 100%"
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.script.priority')" prop="priority">
              <ElInputNumber
                v-model="formData.priority"
                :precision="0"
                style="width: 100%"
              />
            </ElFormItem>
          </div>

          <ElFormItem :label="$t('pages.script.description')" prop="description">
            <ElInput
              v-model="formData.description"
              type="textarea"
              :rows="2"
              clearable
              :placeholder="$t('pages.script.descriptionPlaceholder')"
            />
          </ElFormItem>

          <div
            class="rounded-md border border-slate-200 bg-white px-3 py-2.5 dark:border-[#2a3950] dark:bg-[#1a2436]"
          >
            <ElCheckbox v-model="formData.critical">
              <span class="font-medium">{{ $t("pages.script.critical") }}</span>
            </ElCheckbox>
            <div class="mt-1 pl-6 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
              {{ $t("pages.script.criticalTip") }}
            </div>
          </div>
        </div>

        <!-- 脚本源码 -->
        <div
          class="rounded-lg border border-slate-200 bg-slate-50/60 p-4 dark:border-[#263349] dark:bg-[#161f30]/60"
        >
          <div class="mb-2 flex items-center justify-between">
            <label class="text-sm font-medium text-[var(--el-text-color-regular)]">
              <span class="source-required-star">*</span>
              {{ $t("pages.script.source") }}
            </label>
            <div class="flex items-center gap-2">
              <ElButton
                link
                type="primary"
                size="small"
                :icon="MagicStick"
                :disabled="!source.trim()"
                @click="handleFormatSource"
              >
                {{ $t("pages.script.format") }}
              </ElButton>
              <ElTag
                size="small"
                :type="formData.language === 'LUA' ? 'primary' : 'warning'"
                class="font-mono text-xs"
              >
                {{ formData.language === "LUA" ? "Lua" : "JavaScript" }}
              </ElTag>
            </div>
          </div>
          <div
            class="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
          >
            <Editor
              :key="formData.language"
              v-model="source"
              :editor-type="EditorType.CODE"
              :height="400"
              :code-options="{
                language: formData.language === 'LUA' ? 'lua' : 'javascript',
                tabSize: 4,
                autoDetectLanguage: false,
              }"
            />
          </div>
        </div>
      </div>
    </ElForm>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ $t("common.button.confirm") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import {
  ElAutocomplete,
  ElButton,
  ElCheckbox,
  ElForm,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElMessage,
  ElMessageBox,
  ElRadioButton,
  ElRadioGroup,
  ElTag,
  type FormInstance,
  type FormRules,
} from "element-plus";
import { MagicStick } from "@element-plus/icons-vue";

import {
  fetchHookPoints,
  scriptLanguageList,
  useCreateScript,
  useUpdateScript,
} from "@/api/composables";
import { $t } from "@go-wind/admin-element";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import { Editor, EditorType } from "@/components/Editor";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createScript } = useCreateScript();
const { mutateAsync: updateScript } = useUpdateScript();

const visible = ref(false);
const submitLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<string>();
const formRef = ref<FormInstance>();
const source = ref("");

// 内置骨架与 pristine 判定：源码为空或仍等于骨架时，切语言才自动换骨架
const DEFAULT_LUA_SOURCE = `local log = require "kratos_logger"

function execute()
    local ctx = __get_ctx()
    -- ctx.set("key", value)
    return true
end
`;

const DEFAULT_JS_SOURCE = `function execute() {
    var ctx = __get_ctx();
    // ctx.set("key", value);
    return true;
}
`;

const skeletonFor = (lang: string) => (lang === "LUA" ? DEFAULT_LUA_SOURCE : DEFAULT_JS_SOURCE);

const isPristineSource = (src: string) =>
  !src.trim() || src === DEFAULT_LUA_SOURCE || src === DEFAULT_JS_SOURCE;

/** 轻量代码换行与缩进格式化（零依赖，支持 Lua 与 JavaScript 单行展开） */
function formatScriptSource(src: string, lang: "LUA" | "JAVASCRIPT"): string {
  const indentUnit = "    ";
  let normalized = src.replace(/\r\n/g, "\n").trim();
  if (!normalized) return "";

  if (lang === "LUA") {
    // 展开单行 function/then/do/end 结构
    normalized = normalized
      .split("\n")
      .map((line) => {
        const trimmed = line.trim();
        if (!trimmed || trimmed.startsWith("--")) return trimmed;
        return trimmed
          .replace(/(\bfunction\b[^(]*\([^)]*\))\s+(?!\n|$)/g, "$1\n")
          .replace(/(\bthen|\bdo)\s+(?!\n|$)/g, "$1\n")
          .replace(/\s+(\belse\b|\belseif\b|\bend\b|\buntil\b)/g, "\n$1");
      })
      .join("\n");

    const lines = normalized.split("\n");
    let level = 0;
    const result = lines.map((rawLine) => {
      const trimmed = rawLine.trim();
      if (!trimmed) return "";
      const code = trimmed.replace(/--.*$/, "").trim();
      const startsCloser = /^(end|until|else|elseif)\b/.test(code);
      if (startsCloser) {
        level = Math.max(0, level - 1);
      }
      const out = `${indentUnit.repeat(level)}${trimmed}`;
      const opens = (code.match(/\b(function|then|do|repeat)\b/g) || []).length;
      const closes = (code.match(/\b(end|until)\b/g) || []).length;
      if (startsCloser && /^(else|elseif)\b/.test(code)) {
        level += 1;
      } else if (startsCloser) {
        level += Math.max(0, opens - Math.max(0, closes - 1));
      } else {
        level = Math.max(0, level + opens - closes);
      }
      return out;
    });
    return `${result.join("\n").replace(/\n{3,}/g, "\n\n").replace(/\n+$/, "")}\n`;
  }

  // JavaScript：扫描字符展开 { / } / ;（安全跳过字符串与注释）
  let expanded = "";
  let inStr: string | null = null;
  let inLineComment = false;
  let inBlockComment = false;
  let parenDepth = 0;
  for (let i = 0; i < normalized.length; i++) {
    const ch = normalized[i];
    const next = normalized[i + 1];

    if (inLineComment) {
      expanded += ch;
      if (ch === "\n") inLineComment = false;
      continue;
    }
    if (inBlockComment) {
      expanded += ch;
      if (ch === "*" && next === "/") {
        expanded += "/";
        i++;
        inBlockComment = false;
      }
      continue;
    }
    if (inStr) {
      expanded += ch;
      if (ch === "\\" && next !== undefined) {
        expanded += next;
        i++;
      } else if (ch === inStr) {
        inStr = null;
      }
      continue;
    }

    if (ch === "/" && next === "/") {
      inLineComment = true;
      expanded += "//";
      i++;
      continue;
    }
    if (ch === "/" && next === "*") {
      inBlockComment = true;
      expanded += "/*";
      i++;
      continue;
    }
    if (ch === '"' || ch === "'" || ch === "`") {
      inStr = ch;
      expanded += ch;
      continue;
    }
    if (ch === "(") {
      parenDepth++;
      expanded += ch;
      continue;
    }
    if (ch === ")") {
      parenDepth = Math.max(0, parenDepth - 1);
      expanded += ch;
      continue;
    }

    if (ch === "{") {
      expanded += "{\n";
    } else if (ch === "}") {
      if (expanded.length > 0 && !expanded.endsWith("\n")) {
        expanded += "\n";
      }
      expanded += "}\n";
    } else if (ch === ";" && parenDepth === 0) {
      expanded += ";\n";
    } else {
      expanded += ch;
    }
  }

  const lines = expanded.split("\n");
  let level = 0;
  const result = lines.map((rawLine) => {
    const trimmed = rawLine.trim();
    if (!trimmed) return "";
    const code = trimmed
      .replace(/\/\/.*$/, "")
      .replace(/(["'`])(?:\\.|(?!\1).)*\1/g, "");
    const startsClose = /^[}\])]/.test(code);
    if (startsClose) {
      level = Math.max(0, level - 1);
    }
    const out = `${indentUnit.repeat(level)}${trimmed}`;
    const opens = (code.match(/\{/g) || []).length;
    const closes = (code.match(/\}/g) || []).length;
    if (startsClose) {
      level = Math.max(0, level + opens - Math.max(0, closes - 1));
    } else {
      level = Math.max(0, level + opens - closes);
    }
    return out;
  });
  return `${result.join("\n").replace(/\n{3,}/g, "\n\n").replace(/\n+$/, "")}\n`;
}

// 表单数据
const formData = reactive({
  name: "",
  language: "LUA",
  hookPoint: "",
  priority: 0,
  description: "",
  critical: false,
  isEnabled: true,
});

// 表单验证规则
const formRules: FormRules = {
  name: [
    { required: true, message: $t("pages.script.requiredName"), trigger: "blur" },
    {
      pattern: /^[A-Za-z][A-Za-z0-9_.-]*$/,
      message: $t("pages.script.namePlaceholder"),
      trigger: "blur",
    },
  ],
  // source 不进 formRules：源码存在独立 ref 而非 formData，prop 校验恒取 undefined
  // 会把提交静默拦死；空校验由 handleSubmit 的 trim 检查兜底
};

// 标题
const title = computed(() =>
  isCreate.value ? $t("pages.script.create") : $t("pages.script.edit")
);

function handleFormatSource() {
  const lang = formData.language === "LUA" ? "LUA" : "JAVASCRIPT";
  source.value = formatScriptSource(source.value, lang);
  ElMessage.success($t("pages.script.formatted"));
}

// 钩子点自动补全建议
async function queryHookPoints(
  queryString: string,
  callback: (results: Array<{ value: string }>) => void
) {
  try {
    const res = await fetchHookPoints();
    const items = (res.items ?? [])
      .filter((hp) => !queryString || (hp.name ?? "").includes(queryString))
      .map((hp) => ({
        value: hp.name ?? "",
        label: hp.description ? `${hp.name}（${hp.description}）` : hp.name,
      }));
    callback(items);
  } catch (error) {
    console.error("加载钩子点失败", error);
    callback([]);
  }
}

// 切语言：pristine 换骨架；已有真实代码则弹确认，取消时回退选择
function handleLanguageChanged(next: string | number | boolean | undefined) {
  const nextLang = String(next);
  if (isPristineSource(source.value)) {
    source.value = skeletonFor(nextLang);
    return;
  }

  ElMessageBox.confirm(
    $t("pages.script.switchLanguageConfirm"),
    $t("pages.script.switchLanguageTitle"),
    {
      confirmButtonText: $t("common.button.confirm"),
      cancelButtonText: $t("common.button.cancel"),
      type: "warning",
    }
  )
    .then(() => {
      // 保留源码，仅切换语言与高亮
    })
    .catch(() => {
      formData.language = nextLang === "LUA" ? "JAVASCRIPT" : "LUA";
    });
}

// 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）；
// 脚本内容编辑器（source）也是编辑态，纳入脏判定
const guard = useDrawerCloseGuard(() => ({ ...formData, source: source.value }));

// 打开抽屉
function open(row?: any) {
  visible.value = true;

  if (row) {
    isCreate.value = false;
    currentId.value = row.id;
    formData.name = row.name ?? "";
    formData.language = row.language ?? "LUA";
    formData.hookPoint = row.hookPoint ?? "";
    formData.priority = row.priority ?? 0;
    formData.description = row.description ?? "";
    formData.critical = row.critical ?? false;
    formData.isEnabled = row.isEnabled ?? true;
    source.value = row.source ?? "";
  } else {
    isCreate.value = true;
    currentId.value = undefined;
    resetForm();
    source.value = skeletonFor("LUA");
  }

  // 填充完成后记录基线快照（回填不算脏）
  guard.syncBaseline();
}

// 关闭抽屉
function handleClose() {
  visible.value = false;
  resetForm();
}

// 重置表单
function resetForm() {
  formData.name = "";
  formData.language = "LUA";
  formData.hookPoint = "";
  formData.priority = 0;
  formData.description = "";
  formData.critical = false;
  formData.isEnabled = true;
  source.value = "";
  formRef.value?.clearValidate();
}

// 提交表单
async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
  } catch {
    return; // 校验失败，不提示"创建失败"
  }

  if (!source.value.trim()) {
    ElMessage.error($t("pages.script.requiredSource"));
    return;
  }

  submitLoading.value = true;
  try {
    const values = { ...formData, source: source.value };

    if (isCreate.value) {
      await createScript(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateScript({ id: currentId.value!, values });
      ElMessage.success($t("common.notification.updateSuccess"));
    }

    emit("success");
    handleClose();
  } catch (error) {
    console.error("保存脚本失败", error);
    ElMessage.error(
      isCreate.value
        ? $t("common.notification.createFailed")
        : $t("common.notification.updateFailed")
    );
  } finally {
    submitLoading.value = false;
  }
}

// ProModal 关闭时自动重置表单
watch(visible, (val) => {
  if (!val) resetForm();
});

// 暴露方法给父组件
defineExpose({
  open,
});
</script>

<style lang="scss" scoped>
.drawer-form {
  padding-right: 4px;
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.form-extra {
  width: 100%;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-placeholder);
}

.source-required-star {
  margin-right: 4px;
  color: var(--el-color-danger);
}
</style>
