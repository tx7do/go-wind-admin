<script lang="ts" setup>
import type { Dayjs } from 'dayjs';

import { computed, onMounted, reactive, ref, watch } from 'vue';

import {
  createIconifyIcon,
  IconifyIcon,
  LucidePlus,
  LucideRotateCcw,
} from '@vben/icons';

const LucideX = createIconifyIcon('lucide:x');

import {
  Button as AButton,
  Checkbox as ACheckbox,
  Input as AInput,
  InputNumber as AInputNumber,
  Popover as APopover,
  RangePicker as ARangePicker,
  Select as ASelect,
} from 'ant-design-vue';

import { $t } from '#/locales';

export type SearchFieldType = 'dateRange' | 'numberRange' | 'select' | 'text';

export interface SearchFieldOption {
  label: string;
  value: any;
}

export interface SearchFieldDef {
  key: string;
  label: string;
  type: SearchFieldType;
  placeholder?: string;
  defaultVisible?: boolean;
  /** 固定条件（不可移除） */
  pinned?: boolean;
  /** select 选项 */
  options?: SearchFieldOption[];
  /** dateRange 快捷预设 */
  presets?: Array<{ label: string; value: [Dayjs, Dayjs] }>;
  /** numberRange 前缀（如 ¥） */
  prefix?: string;
  /** numberRange 占位提示 */
  minPlaceholder?: string;
  maxPlaceholder?: string;
  /** 自定义宽度 class */
  widthClass?: string;
  /** range 类型映射的后端查询键名，如 ['created_at__gte', 'created_at__lte'] */
  rangeKeys?: [string, string];
  /** numberRange 提交时是否将「元」转为「分」 */
  toCents?: boolean;
}

const props = withDefaults(
  defineProps<{
    embedded?: boolean;
    fields: SearchFieldDef[];
    loading?: boolean;
    storageKey?: string;
  }>(),
  {
    embedded: false,
    loading: false,
    storageKey: undefined,
  },
);

const emit = defineEmits<{
  reset: [];
  search: [values: Record<string, any>];
}>();

const dropdownOpen = ref(false);
const values = reactive<Record<string, any>>({});

const defaultKeys = computed(() =>
  props.fields
    .filter((f) => f.pinned || f.defaultVisible !== false)
    .map((f) => f.key),
);

const visibleKeys = ref<string[]>([...defaultKeys.value]);

const visibleFields = computed(() => {
  const keySet = new Set(visibleKeys.value);
  return props.fields.filter((f) => f.pinned || keySet.has(f.key));
});

const hiddenFields = computed(() => {
  const keySet = new Set(visibleKeys.value);
  return props.fields.filter((f) => !f.pinned && !keySet.has(f.key));
});

function hasValue(val: any): boolean {
  if (val === undefined || val === null || val === '') return false;
  if (Array.isArray(val)) {
    return val.some((item) => item !== undefined && item !== null && item !== '');
  }
  return true;
}

const activeValueCount = computed(() =>
  visibleFields.value.reduce(
    (count, field) => count + (hasValue(values[field.key]) ? 1 : 0),
    0,
  ),
);

const fieldMap = computed(() => {
  const map = new Map<string, SearchFieldDef>();
  for (const field of props.fields) {
    map.set(field.key, field);
  }
  return map;
});

function loadVisibleKeys() {
  if (!props.storageKey) {
    visibleKeys.value = [...defaultKeys.value];
    return;
  }
  try {
    const raw = localStorage.getItem(props.storageKey);
    if (!raw) {
      visibleKeys.value = [...defaultKeys.value];
      return;
    }
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed)) {
      const validSet = new Set(props.fields.map((f) => f.key));
      const next = parsed.filter(
        (key): key is string => typeof key === 'string' && validSet.has(key),
      );
      for (const f of props.fields) {
        if (f.pinned && !next.includes(f.key)) {
          next.unshift(f.key);
        }
      }
      visibleKeys.value = next.length > 0 ? next : [...defaultKeys.value];
      return;
    }
  } catch {
    // ignore storage errors
  }
  visibleKeys.value = [...defaultKeys.value];
}

function saveVisibleKeys() {
  if (!props.storageKey) return;
  try {
    localStorage.setItem(props.storageKey, JSON.stringify(visibleKeys.value));
  } catch {
    // ignore storage errors
  }
}

function initValues() {
  for (const field of props.fields) {
    if (field.type === 'numberRange') {
      if (!Array.isArray(values[field.key])) {
        values[field.key] = [undefined, undefined];
      }
    } else if (!(field.key in values)) {
      values[field.key] = undefined;
    }
  }
}

onMounted(() => {
  initValues();
  loadVisibleKeys();
});

watch(
  () => props.fields,
  () => {
    initValues();
  },
);

function getSnapshotValues(): Record<string, any> {
  const result: Record<string, any> = {};
  for (const field of visibleFields.value) {
    const val = values[field.key];
    if (hasValue(val)) {
      result[field.key] = val;
    }
  }
  return result;
}

function handleSearch() {
  emit('search', getSnapshotValues());
}

function handleReset() {
  for (const field of props.fields) {
    values[field.key] =
      field.type === 'numberRange' ? [undefined, undefined] : undefined;
  }
  emit('reset');
  emit('search', {});
}

function toggleField(key: string) {
  const field = fieldMap.value.get(key);
  if (!field || field.pinned) return;

  const idx = visibleKeys.value.indexOf(key);
  if (idx === -1) {
    visibleKeys.value.push(key);
    saveVisibleKeys();
  } else {
    removeField(key);
  }
}

function removeField(key: string) {
  const field = fieldMap.value.get(key);
  if (!field || field.pinned) return;

  const hadValue = hasValue(values[key]);
  values[key] =
    field.type === 'numberRange' ? [undefined, undefined] : undefined;
  visibleKeys.value = visibleKeys.value.filter((k) => k !== key);
  saveVisibleKeys();

  if (hadValue) {
    handleSearch();
  }
}

function restoreDefaultFields() {
  const nextKeys = new Set(defaultKeys.value);
  let removedWithValue = false;
  for (const field of props.fields) {
    if (!nextKeys.has(field.key) && hasValue(values[field.key])) {
      values[field.key] =
        field.type === 'numberRange' ? [undefined, undefined] : undefined;
      removedWithValue = true;
    }
  }
  visibleKeys.value = [...defaultKeys.value];
  saveVisibleKeys();
  dropdownOpen.value = false;
  if (removedWithValue) {
    handleSearch();
  }
}

function updateNumberRange(key: string, index: 0 | 1, val: null | number | string) {
  if (!Array.isArray(values[key])) {
    values[key] = [undefined, undefined];
  }
  const normalized =
    val === null || val === undefined || val === '' ? undefined : Number(val);
  values[key][index] = Number.isNaN(normalized as number)
    ? undefined
    : normalized;
}

defineExpose({
  getValues: getSnapshotValues,
  reset: handleReset,
});
</script>

<template>
  <div
    :class="
      embedded
        ? 'pt-0.5 pb-5 transition-colors'
        : 'bg-card border-border mb-3 rounded-lg border px-4 py-3 shadow-xs transition-colors'
    "
  >
    <div class="flex flex-wrap items-center gap-x-3 gap-y-2.5">
      <!-- 动态筛选条件列表 -->
      <div
        v-for="field in visibleFields"
        :key="field.key"
        class="search-field group flex items-center"
      >
        <div
          class="bg-muted/40 border-border/80 hover:border-primary/50 focus-within:border-primary/70 flex items-center rounded-md border pl-2.5 transition-colors"
        >
          <span
            class="text-muted-foreground mr-2 shrink-0 select-none text-xs font-medium whitespace-nowrap"
          >
            {{ field.label }}
          </span>

          <!-- 文本输入 -->
          <a-input
            v-if="field.type === 'text'"
            v-model:value="values[field.key]"
            :bordered="false"
            :placeholder="field.placeholder ?? $t('ui.placeholder.input')"
            :class="field.widthClass ?? 'w-40'"
            allow-clear
            size="small"
            class="!px-1 !py-1"
            @press-enter="handleSearch"
          />

          <!-- 下拉选择 -->
          <a-select
            v-else-if="field.type === 'select'"
            v-model:value="values[field.key]"
            :bordered="false"
            :options="field.options"
            :placeholder="field.placeholder ?? $t('ui.placeholder.select')"
            :class="field.widthClass ?? 'w-32'"
            allow-clear
            show-search
            option-filter-prop="label"
            size="small"
            class="search-select"
            @change="handleSearch"
          />

          <!-- 日期范围 -->
          <a-range-picker
            v-else-if="field.type === 'dateRange'"
            v-model:value="values[field.key]"
            :bordered="false"
            :presets="field.presets"
            :class="field.widthClass ?? 'w-60'"
            allow-clear
            size="small"
            class="!px-1 !py-0.5"
            @change="handleSearch"
          />

          <!-- 数值范围 -->
          <div
            v-else-if="field.type === 'numberRange'"
            class="flex items-center gap-1 pr-1"
          >
            <a-input-number
              :bordered="false"
              :controls="false"
              :min="0"
              :placeholder="field.minPlaceholder ?? $t('ui.search.min')"
              :value="values[field.key]?.[0]"
              size="small"
              class="w-24 !text-xs"
              @update:value="(v: any) => updateNumberRange(field.key, 0, v)"
              @press-enter="handleSearch"
            />
            <span class="text-muted-foreground text-xs">~</span>
            <a-input-number
              :bordered="false"
              :controls="false"
              :min="0"
              :placeholder="field.maxPlaceholder ?? $t('ui.search.max')"
              :value="values[field.key]?.[1]"
              size="small"
              class="w-24 !text-xs"
              @update:value="(v: any) => updateNumberRange(field.key, 1, v)"
              @press-enter="handleSearch"
            />
          </div>

          <!-- 移除条件按钮 -->
          <button
            v-if="!field.pinned"
            type="button"
            class="text-muted-foreground/60 hover:text-destructive hover:bg-destructive/10 mr-1 ml-0.5 flex size-5 shrink-0 cursor-pointer items-center justify-center rounded transition-colors"
            :title="$t('ui.search.removeCondition')"
            @click="removeField(field.key)"
          >
            <LucideX class="size-3.5" />
          </button>
        </div>
      </div>

      <!-- 添加/管理筛选条件 -->
      <a-popover
        v-model:open="dropdownOpen"
        placement="bottomLeft"
        trigger="click"
      >
        <template #content>
          <div class="w-52">
            <div
              class="text-muted-foreground border-border mb-2 flex items-center justify-between border-b pb-1.5 text-xs font-medium"
            >
              <span>{{ $t('ui.search.manageConditions') }}</span>
              <button
                type="button"
                class="text-primary hover:text-primary/80 cursor-pointer text-xs font-normal"
                @click="restoreDefaultFields"
              >
                {{ $t('ui.search.restoreDefault') }}
              </button>
            </div>
            <div class="flex max-h-64 flex-col gap-1 overflow-y-auto">
              <label
                v-for="field in fields"
                :key="field.key"
                class="hover:bg-accent flex cursor-pointer items-center justify-between rounded px-2 py-1.5 text-sm transition-colors"
                :class="{ 'opacity-60 cursor-not-allowed': field.pinned }"
              >
                <div class="flex items-center gap-2">
                  <a-checkbox
                    :checked="field.pinned || visibleKeys.includes(field.key)"
                    :disabled="field.pinned"
                    @change="() => toggleField(field.key)"
                  />
                  <span>{{ field.label }}</span>
                </div>
                <span
                  v-if="hasValue(values[field.key])"
                  class="bg-primary size-1.5 rounded-full"
                />
              </label>
            </div>
          </div>
        </template>

        <a-button
          type="dashed"
          size="middle"
          class="inline-flex items-center gap-1"
        >
          <template #icon>
            <LucidePlus class="size-3.5" />
          </template>
          <span>{{ $t('ui.search.addCondition') }}</span>
          <span
            v-if="hiddenFields.length > 0"
            class="text-muted-foreground ml-0.5 text-xs"
          >
            ({{ hiddenFields.length }})
          </span>
        </a-button>
      </a-popover>

      <!-- 操作按钮组 -->
      <div class="ml-auto flex shrink-0 items-center gap-2">
        <a-button
          v-if="activeValueCount > 0 || visibleFields.length > 0"
          :disabled="loading"
          class="inline-flex items-center gap-1"
          @click="handleReset"
        >
          <template #icon>
            <LucideRotateCcw class="size-3.5" />
          </template>
          {{ $t('ui.button.reset') }}
        </a-button>

        <a-button
          type="primary"
          :loading="loading"
          class="inline-flex items-center gap-1"
          @click="handleSearch"
        >
          <template #icon>
            <IconifyIcon class="size-3.5" icon="lucide:search" />
          </template>
          {{ $t('ui.button.search') }}
          <span
            v-if="activeValueCount > 0"
            class="ml-0.5 inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-white/20 px-1 text-[11px] leading-none font-medium"
          >
            {{ activeValueCount }}
          </span>
        </a-button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.search-select :deep(.ant-select-selector) {
  padding-inline: 4px !important;
}

.search-field :deep(.ant-picker) {
  background: transparent;
}

.search-field :deep(.ant-input-affix-wrapper) {
  background: transparent;
  padding-inline: 4px;
}

.search-field :deep(.ant-input-number-input) {
  padding-inline: 4px;
}
</style>
