<template>
  <div v-show="visible" class="pro-search">
    <ElForm
      ref="formRef"
      :model="queryParams"
      :inline="inline"
      v-bind="formAttrs"
      :class="formClass"
    >
      <template v-for="(field, index) in fields" :key="field.field">
        <ElFormItem
          v-show="!isFieldHidden(index)"
          :label="field.label"
          :prop="String(field.field)"
          :class="{ 'pro-search__item--range': isRangeField(field) }"
        >
          <template #label>
            <span class="flex items-center gap-1">
              {{ field.label }}
              <ElTooltip
                v-if="field.tips"
                :content="typeof field.tips === 'string' ? field.tips : ''"
                placement="top"
              >
                <ElIcon style="--color: var(--el-text-color-secondary)"><QuestionFilled /></ElIcon>
              </ElTooltip>
              <span v-if="colon" class="ml-0.5">:</span>
            </span>
          </template>

          <!-- 自定义插槽 -->
          <slot
            v-if="field.slotName || field.type === 'custom'"
            :name="field.slotName ?? field.field"
            :model="queryParams"
            :field="field.field"
            :attrs="{ style: { width: '100%' }, ...field.attrs }"
          />

          <!-- api-tree-select -->
          <ElTreeSelect
            v-else-if="field.type === 'api-tree-select'"
            v-model="queryParams[field.field]"
            v-bind="{ style: { width: '100%' }, clearable: true, ...field.attrs }"
          />

          <!-- 动态组件 -->
          <component
            :is="getComponent(field.type)"
            v-else
            v-model="queryParams[field.field]"
            v-bind="{ style: { width: '100%' }, clearable: true, ...field.attrs }"
            @keyup.enter="handleSearch"
          >
            <template v-if="field.type === 'select'">
              <template v-for="(opt, idx) in field.options || []" :key="opt.value ?? `${opt.label}-${idx}`">
                <ElOptionGroup v-if="Array.isArray((opt as any).options)" :label="opt.label">
                  <ElOption
                    v-for="sub in (opt as any).options"
                    :key="sub.value"
                    :label="sub.label"
                    :value="sub.value"
                    :disabled="sub.disabled"
                  />
                </ElOptionGroup>
                <ElOption
                  v-else
                  :label="opt.label"
                  :value="opt.value"
                  :disabled="opt.disabled"
                />
              </template>
            </template>
            <template v-else-if="['radio', 'checkbox'].includes(field.type ?? '')">
              <component
                :is="field.type === 'radio' ? ElRadio : ElCheckbox"
                v-for="opt in field.options"
                :key="opt.value"
                :label="opt.label"
                :value="opt.value"
                :disabled="opt.disabled"
              />
            </template>
          </component>
        </ElFormItem>
      </template>

      <!-- 操作按钮区域 -->
      <ElFormItem class="pro-search__actions-wrapper">
        <div :class="actionClass">
          <ElButton
            v-if="showSearchButton"
            type="primary"
            :icon="Search"
            :loading="searching"
            @click="handleSearch"
          >
            {{ searchButtonText || t("common.button.search") }}
          </ElButton>

          <ElButton v-if="showResetButton" text :icon="Refresh" @click="handleReset">
            {{ resetButtonText || t("common.button.reset") }}
          </ElButton>

          <!-- 展开/收起 -->
          <button
            v-if="isExpandable && hasHiddenFields"
            type="button"
            class="pro-search__collapse-btn"
            :aria-expanded="expanded"
            :aria-label="expanded ? t('common.button.collapse') : t('common.button.expand')"
            @click="toggleExpand"
          >
            {{ expanded ? t("common.button.collapse") : t("common.button.expand") }}
            <ElIcon class="ml-1">
              <component :is="expanded ? ArrowUp : ArrowDown" />
            </ElIcon>
          </button>
        </div>
      </ElFormItem>
    </ElForm>
  </div>
</template>

<script setup lang="ts" generic="T extends Record<string, any>">
import { computed, ref, reactive, onMounted, nextTick, markRaw, h } from "vue";
import {
  ElForm,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElSelect,
  ElOption,
  ElOptionGroup,
  ElRadio,
  ElCheckbox,
  ElCascader,
  ElTreeSelect,
  ElDatePicker,
  ElTimePicker,
  ElTimeSelect,
  ElButton,
  ElIcon,
  ElTooltip,
} from "element-plus";
import { Search, Refresh, ArrowUp, ArrowDown, QuestionFilled } from "@element-plus/icons-vue";
import InputTag from "@/components/InputTag/index.vue";
import { useI18n } from "@go-wind/admin-element";
import type { ProSearchConfig, ProSearchEmits } from "./types";

defineOptions({ inheritAttrs: false });

const props = withDefaults(defineProps<ProSearchConfig<T>>(), {
  colon: false,
  inline: true,
  isExpandable: true,
  showNumber: 3,
  showSearchButton: true,
  showResetButton: true,
  searchButtonText: "",
  resetButtonText: "",
});

const emit = defineEmits<ProSearchEmits<T>>();
const { t } = useI18n();

const formRef = ref<InstanceType<typeof ElForm>>();
const queryParams = reactive<Record<string, any>>({});
const expanded = ref(false);
const searching = ref(false);
const visible = ref(true);

// 判断字段是否应隐藏（收起模式下，超出 showNumber 的字段用 CSS hidden 隐藏）
function isFieldHidden(index: number): boolean {
  if (!props.isExpandable || expanded.value) return false;
  return index >= (props.showNumber ?? 3);
}

// 判断是否为范围日期类字段（宽控件在多列网格下占 2 列避免时间截断）
function isRangeField(field: { type?: string; attrs?: Record<string, any> }): boolean {
  if (field.type === "daterange") return true;
  const subType = String(field.attrs?.type ?? "");
  return ["daterange", "datetimerange", "monthrange", "yearrange"].includes(subType);
}

// 是否有可展开的隐藏字段
const hasHiddenFields = computed(() => props.fields.length > (props.showNumber ?? 3));

// 表单属性
const formAttrs = computed<Record<string, any>>(() => ({
  labelPosition: "right" as const,
  labelWidth: "auto",
  size: "default",
  ...props.form,
}));

// 按钮区域 class
const actionClass = computed(() => {
  const cls = ["pro-search__actions"];
  if (props.grid) {
    cls.push("pro-search__actions--grid");
  }
  return cls;
});

// 表单 class
const formClass = computed(() => {
  if (props.grid) {
    return "pro-search--grid";
  }
  return "pro-search--inline";
});

// 动态解析组件
const getComponent = (type?: string) => {
  const map: Record<string, any> = {
    input: markRaw(ElInput),
    select: markRaw(ElSelect),
    "input-number": markRaw(ElInputNumber),
    "date-picker": markRaw(ElDatePicker),
    "time-picker": markRaw(ElTimePicker),
    "time-select": markRaw(ElTimeSelect),
    cascader: markRaw(ElCascader),
    "tree-select": markRaw(ElTreeSelect),
    "input-tag": markRaw(InputTag),
    "custom-tag": markRaw(InputTag),
    date: markRaw(ElDatePicker),
    datetime: () => h(ElDatePicker, { type: "datetime" }),
    daterange: () => h(ElDatePicker, { type: "daterange" }),
    number: markRaw(ElInputNumber),
  };
  return map[type ?? "input"] || ElInput;
};
// 搜索
async function handleSearch() {
  try {
    searching.value = true;
    // 过滤空值
    const params = {} as Record<string, any>;
    Object.keys(queryParams).forEach((key) => {
      const val = queryParams[key];
      if (val !== "" && val !== null && val !== undefined) {
        params[key] = val;
      }
    });
    emit("search", params as T);
  } finally {
    searching.value = false;
  }
}

// 重置
function handleReset() {
  formRef.value?.resetFields();
  nextTick(() => formRef.value?.clearValidate());
  // 恢复初始值
  props.fields.forEach((field) => {
    if (field.initialValue !== undefined) {
      (queryParams as any)[field.field] = field.initialValue;
    }
  });
  emit("reset", { ...queryParams } as T);
}

// 展开/收起
function toggleExpand() {
  expanded.value = !expanded.value;
  emit("expand", expanded.value);
}

// 初始化
onMounted(() => {
  props.fields.forEach((field) => {
    if (field.initFn) field.initFn(field as any);
    // api-tree-select: 异步加载数据
    if (field.type === "api-tree-select" && typeof field.api === "function") {
      field.api().then((data) => {
        if (!field.attrs) field.attrs = {};
        field.attrs.data = data;
      });
    }
    // 初始值
    if (["input-tag", "custom-tag", "cascader"].includes(field.type ?? "")) {
      (queryParams as any)[field.field] = Array.isArray(field.initialValue)
        ? field.initialValue
        : [];
    } else if (field.type === "input-number" || field.type === "number") {
      (queryParams as any)[field.field] = field.initialValue ?? null;
    } else {
      (queryParams as any)[field.field] = field.initialValue ?? "";
    }
  });
});

// 暴露方法
defineExpose({
  queryParams,
  formRef,
  visible,
  expanded,
  toggleVisible: () => {
    visible.value = !visible.value;
  },
  toggleExpand,
  reset: handleReset,
  search: handleSearch,
  setQueryParams: (params: Partial<T>) => {
    Object.assign(queryParams, params);
  },
  // 按 field 名重跑该字段的 initFn（重新拉取下拉选项）。
  // initFn 默认只在 onMounted 执行一次；当字段选项依赖外部响应式数据
  // （如租户/组织切换）时，调用方可通过此方法触发重新加载，避免选项过期。
  reloadFieldOptions: (fieldNames: string | string[]) => {
    const names = Array.isArray(fieldNames) ? fieldNames : [fieldNames];
    props.fields.forEach((field) => {
      if (field.initFn && names.includes(field.field as string)) {
        field.initFn(field as any);
      }
    });
  },
});
</script>

<style lang="scss" scoped>
.pro-search {
  /* 四边 20px（§2.2 p-5），与列表卡同一档内缩：EP 的 ElForm 自身不带 padding，
     所以这里只有一个内缩来源（react 端要额外归零 ProComponents 的 24px，本端无此问题）。 */
  padding: 20px;
  background: var(--el-bg-color);
  border: 1px solid var(--gowind-card-border);
  border-radius: 12px;
  box-shadow: var(--gowind-card-shadow);
  /* 启用容器查询：SplitPane 子列表在大屏下同样可能窄于 720px */
  container-type: inline-size;
  container-name: pro-search;
}

// === 响应式网格布局（grid 与 inline 两模式共用）===
// 使用 auto-fill + minmax 替代 flex-grow，避免 1~2 个筛选条件时输入框被拉满整屏；
// 宽范围选择器（daterange/datetimerange）在宽屏占 2 列，操作钮始终贴齐末列右侧。
.pro-search--grid,
.pro-search--inline {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px 20px;
  align-items: center;

  :deep(.el-form-item) {
    display: flex;
    align-items: center;
    min-width: 0;
    width: 100%;
    margin-right: 0;
    margin-bottom: 0;
  }

  :deep(.pro-search__item--range) {
    grid-column: span 2;
  }

  :deep(.el-form-item__content) {
    min-width: 0;
    flex: 1 1 auto;
    width: 100%;
  }

  :deep(.el-input),
  :deep(.el-select),
  :deep(.el-cascader),
  :deep(.el-tree-select),
  :deep(.el-date-editor),
  :deep(.el-input-number) {
    width: 100%;
  }

  // 操作按钮区域：靠右对齐，空间不足时落到新行最右侧
  :deep(.pro-search__actions-wrapper) {
    grid-column: -2 / -1;
    justify-self: end;
    width: auto;

    :deep(.el-form-item__content),
    .el-form-item__content {
      flex: 0 0 auto;
      justify-content: flex-end;
    }
  }
}

// 容器查询：窄分栏或平板下优雅降级为单/双列，范围选择器不溢出
@container pro-search (max-width: 720px) {
  .pro-search--grid,
  .pro-search--inline {
    grid-template-columns: repeat(2, minmax(0, 1fr));

    :deep(.pro-search__item--range) {
      grid-column: 1 / -1;
    }

    :deep(.el-form-item) {
      flex-direction: column;
      align-items: stretch;
    }

    :deep(.el-form-item__label) {
      justify-content: flex-start;
      text-align: left;
      min-width: 0;
      padding-bottom: 6px;
      height: auto;
      line-height: 1.4;
      max-width: none;
    }

    :deep(.pro-search__actions-wrapper) {
      grid-column: 1 / -1;
      justify-self: end;
      width: 100%;
    }

    :deep(.pro-search__actions) {
      width: 100%;
      justify-content: flex-end;
    }
  }
}

// 超窄容器 / 手机视口：单列堆叠
@container pro-search (max-width: 480px) {
  .pro-search--grid,
  .pro-search--inline {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 640px) {
  .pro-search {
    padding: 16px;
  }

  .pro-search--grid,
  .pro-search--inline {
    grid-template-columns: minmax(0, 1fr);

    :deep(.pro-search__item--range) {
      grid-column: 1 / -1;
    }

    :deep(.el-form-item) {
      flex-direction: column;
      align-items: stretch;
    }

    :deep(.el-form-item__label) {
      justify-content: flex-start;
      text-align: left;
      min-width: 0;
      padding-bottom: 6px;
      height: auto;
      line-height: 1.4;
      max-width: none;
    }

    :deep(.pro-search__actions-wrapper) {
      grid-column: 1 / -1;
      justify-self: end;
      width: 100%;
    }

    :deep(.pro-search__actions) {
      width: 100%;
      justify-content: flex-end;
      flex-wrap: wrap;
    }
  }
}

// === 展开/收起按钮 ===
.pro-search__collapse-btn {
  display: inline-flex;
  align-items: center;
  cursor: pointer;
  color: var(--gowind-primary-text);
  font-size: 13px;
  user-select: none;
  white-space: nowrap;
  margin-left: 4px;
  background: transparent;
  border: none;
  padding: 0;
  height: 32px;

  &:hover {
    opacity: 0.85;
  }
}

// === 通用重置 ===
:deep(.el-form-item) {
  margin-right: 0;
  margin-bottom: 0;
}

// === 按钮统一规范 ===
:deep(.pro-search__actions) {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: nowrap;

  .el-button {
    margin-left: 0;
    height: 32px;
    border-radius: 8px;
    padding: 0 16px;
    font-size: 14px;
    line-height: normal;
    transition: all 0.2s ease;
    cursor: pointer;

    // 搜索按钮（primary，非 plain）—— 标准 Element Plus 主色实心主操作。
    // plain+primary 由 Element Plus 内置镂空样式接管，此处用 :not(.is-plain) 排除。
    &.el-button--primary:not(.is-plain) {
      background-color: var(--el-color-primary);
      border-color: var(--el-color-primary);
      color: var(--el-color-white);

      &:hover,
      &:focus {
        background-color: var(--el-color-primary-light-3);
        border-color: var(--el-color-primary-light-3);
        color: var(--el-color-white);
      }

      &:active {
        background-color: var(--el-color-primary-dark-2);
        border-color: var(--el-color-primary-dark-2);
        color: var(--el-color-white);
      }
    }

    // 重置按钮（text）—— 由 Element Plus text 按钮样式接管（透明背景、无边框），
    // 此处仅保留尺寸规范，不覆盖其颜色/背景，确保 text 语义在亮/暗模式下都正确。
    &.is-text {
      height: 32px;
      border-radius: 8px;
      padding: 0 16px;
      font-size: 14px;
      line-height: normal;
    }
  }
}

// 表单项标签样式优化：桌面水平布局统一最小宽度并右对齐，使上下行控件左边缘垂直对齐
:deep(.el-form-item__label) {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 76px;
  max-width: 120px;
  justify-content: flex-end;
  text-align: right;
}

:deep(.el-input-number .el-input__inner) {
  text-align: left;
}
</style>
