<script setup lang="ts">
import type { PropType } from 'vue';

import { Checkbox } from 'ant-design-vue';

/**
 * 字段权限卡片（角色抽屉）：对齐 react 基准——
 * 圆角边框卡内 提示语 + User/Role 两组 3 列微浮起卡片式勾选网格。
 * modelValue 形态 { user: string[], role: string[] }，提交前由抽屉折算成
 * fieldPermissions 多资源数组（User/Role 即资源标识，与后端 proto 一致）。
 */
interface Option {
  label: string;
  value: string;
}
interface Props {
  hint?: string;
  roleOptions?: Option[];
  userOptions?: Option[];
}
const props = withDefaults(defineProps<Props>(), {
  hint: '',
  roleOptions: () => [],
  userOptions: () => [],
});

const model = defineModel({
  type: Object as PropType<{ role: string[]; user: string[] }>,
  default: () => ({ role: [], user: [] }),
});

function isChecked(resource: 'role' | 'user', value: string): boolean {
  return (model.value?.[resource] ?? []).includes(value);
}

function toggleField(resource: 'role' | 'user', value: string, checked: boolean) {
  const next = new Set(model.value?.[resource] ?? []);
  if (checked) {
    next.add(value);
  } else {
    next.delete(value);
  }
  model.value = { ...model.value, [resource]: Array.from(next) };
}
</script>

<template>
  <div
    class="rounded-lg border border-slate-200 bg-slate-50/50 p-4 dark:border-[#263349] dark:bg-[#161f30]/50"
  >
    <p v-if="hint" class="mb-3 text-xs leading-5 text-slate-500 dark:text-slate-400">
      {{ hint }}
    </p>
    <div class="flex flex-col gap-4">
      <div>
        <div class="mb-2 flex items-center justify-between">
          <span class="text-xs font-semibold text-slate-700 dark:text-slate-200">
            User
          </span>
          <span class="text-[11px] text-slate-500 dark:text-slate-400">
            {{ (model.user ?? []).length }}/{{ props.userOptions.length }}
          </span>
        </div>
        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 md:grid-cols-3">
          <label
            v-for="opt in props.userOptions"
            :key="opt.value"
            class="flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2.5 transition-colors select-none"
            :class="
              isChecked('user', opt.value)
                ? 'border-blue-500/60 bg-blue-50/80 dark:border-blue-500/60 dark:bg-blue-500/15'
                : 'border-slate-200 bg-white hover:border-slate-300 dark:border-[#2a3950] dark:bg-[#1a2436] dark:hover:border-[#3b4f6e]'
            "
          >
            <Checkbox
              :checked="isChecked('user', opt.value)"
              @update:checked="(val: boolean) => toggleField('user', opt.value, val)"
            />
            <span class="text-[13px] leading-none text-slate-700 dark:text-slate-200">
              {{ opt.label }}
            </span>
          </label>
        </div>
      </div>

      <div>
        <div class="mb-2 flex items-center justify-between">
          <span class="text-xs font-semibold text-slate-700 dark:text-slate-200">
            Role
          </span>
          <span class="text-[11px] text-slate-500 dark:text-slate-400">
            {{ (model.role ?? []).length }}/{{ props.roleOptions.length }}
          </span>
        </div>
        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 md:grid-cols-3">
          <label
            v-for="opt in props.roleOptions"
            :key="opt.value"
            class="flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2.5 transition-colors select-none"
            :class="
              isChecked('role', opt.value)
                ? 'border-blue-500/60 bg-blue-50/80 dark:border-blue-500/60 dark:bg-blue-500/15'
                : 'border-slate-200 bg-white hover:border-slate-300 dark:border-[#2a3950] dark:bg-[#1a2436] dark:hover:border-[#3b4f6e]'
            "
          >
            <Checkbox
              :checked="isChecked('role', opt.value)"
              @update:checked="(val: boolean) => toggleField('role', opt.value, val)"
            />
            <span class="text-[13px] leading-none text-slate-700 dark:text-slate-200">
              {{ opt.label }}
            </span>
          </label>
        </div>
      </div>
    </div>
  </div>
</template>
