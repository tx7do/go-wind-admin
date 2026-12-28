<script lang="ts" setup>
import type { TreeProps } from 'ant-design-vue';
import type { DefaultOptionType } from 'ant-design-vue/es/select';

import { computed, onMounted, ref, watch } from 'vue';

// 包内 iconify 集未导出 Folder —— 宿主自建（同一 createIconifyIcon 工厂，
// 同一 'lucide:folder' 资源名）。
import { createIconifyIcon } from '@vben/icons';

const LucideFolder = createIconifyIcon('lucide:folder');
import { $t } from '@vben/locales';
import { VbenIconButton } from '@vben-core/shadcn-ui';
import { mapTree } from '@vben-core/shared/utils';

import { Input, Select, Tree } from 'ant-design-vue';

import { type identityservicev1_OrgUnit as OrgUnit } from '#/api';

import { useUserViewStore } from './user-view.state';

const userViewStore = useUserViewStore();

// 复用面（issue #5）：组织架构页以非 store 形态接入——
//   v-model:selected-keys  回显选中（键 = `${parentId}-${id}`，与树键同构）
//   @org-select            透传选中节点（null = 取消选中）
// 用户页零 props 使用时行为与旧版完全一致（仍走 user-view.store）。
const props = defineProps<{
  selectedKeys?: (number | string)[];
}>();
const emit = defineEmits<{
  (e: 'org-select', node: any): void;
  (e: 'tenant-select', tenantId: string | undefined): void;
  (e: 'update:selectedKeys', keys: (number | string)[]): void;
}>();
// 双向选中键：外部传入时以外部为准（回显同步），内部选中仍写本地并回抛。
const localSelectedKeys = ref<(number | string)[]>([]);
const effectiveSelectedKeys = computed(
  () => props.selectedKeys ?? localSelectedKeys.value,
);
function commitSelectedKeys(keys: (number | string)[]) {
  localSelectedKeys.value = keys;
  emit('update:selectedKeys', keys);
}

const expandedKeys = ref<(number | string)[]>([]);
const selectedValue = ref<string | undefined>(undefined);
const searchValue = ref<string>('');
const autoExpandParent = ref<boolean>(true);

const treeData = ref<TreeProps['treeData']>([]);
const selectedKeys = ref<(number | string)[]>([]);
// 左栏三段式回显（issue #4）：当前选择 → 搜索框 → 机构树
const selectedTitle = ref<string>('');

const tenantOptions = computed<DefaultOptionType[]>(() =>
  (userViewStore.tenantList.items ?? []).map((t: any) => ({
    label: t.name ?? t.code ?? String(t.id ?? ''),
    value: String(t.id ?? ''),
    raw: t, // 保留原始对象以备需要
  })),
);

const filterOption = (input: string, option: any) => {
  const text = String(option.label ?? option.value ?? '').toLowerCase();
  return text.includes(input.toLowerCase());
};

/**
 * 获取组织单元列表
 */
async function fetchOrgUnits() {
  try {
    const response = await userViewStore.fetchOrgUnitList();

    const newTree = mapTree(response.items ?? [], (node: OrgUnit) => ({
      ...node,
      key: `${node.parentId}-${node.id}`,
      title: node.name,
      isLeaf: !node.children || node.children.length === 0,
    }));
    // @ts-ignore treeData
    treeData.value = newTree ?? [];
  } catch (error) {
    console.error(error);
  }
}

async function fetch() {
  await fetchOrgUnits();
}

/**
 * 展开所有节点
 */
function handleMenuExpandAll(_data: any) {
  const keys: (number | string)[] = [];

  const traverse = (nodes: any[] | undefined) => {
    if (!nodes || nodes.length === 0) return;
    for (const node of nodes) {
      if (node.children && node.children.length > 0) {
        if (node.key !== undefined && node.key !== null) {
          keys.push(node.key);
        } else if (node.id !== undefined || node.parentId !== undefined) {
          keys.push(`${node.parentId ?? ''}-${node.id ?? ''}`);
        }
        traverse(node.children);
      }
    }
  };

  traverse(treeData.value as any[]);
  expandedKeys.value = keys;
  autoExpandParent.value = true;
}

/**
 * 折叠所有节点
 */
function handleMenuCollapseAll(_data: any) {
  expandedKeys.value = [];
  autoExpandParent.value = false;
}

/**
 * 取消选中所有节点
 */
function handleMenuUnselectedAll(_data: any) {
  clearSelection();
}

/**
 * 展开单个节点
 * @param keys
 */
const handleExpandNode = (keys: (number | string)[]) => {
  expandedKeys.value = keys;
  autoExpandParent.value = false;
};

/**
 * 选中组织单元
 * @param node
 */
function handleSelectOrgUnit(node: any) {
  // 非 store 接入形态（组织架构页）：只发事件，不触碰用户页 store。
  if (props.selectedKeys !== undefined) {
    emit('org-select', node);
    return;
  }
  userViewStore.setCurrentOrgUnitId(node ? node.id || null : null);
}

/**
 * 选中单个节点
 */
function handleSelectNode(keys: (number | string)[], e?: any) {
  commitSelectedKeys(keys as (number | string)[]);
  selectedKeys.value = keys as (number | string)[];

  const key = keys && keys.length > 0 ? keys[0] : undefined;
  if (key === undefined) {
    handleSelectOrgUnit(null);
    return;
  }

  // 优先使用事件中提供的节点信息
  const nodeFromEvent =
    e?.selectedNodes?.[0] ?? e?.node?.dataRef ?? e?.node?.origin ?? null;
  if (nodeFromEvent) {
    selectedTitle.value = String(
      (nodeFromEvent as any).title ?? (nodeFromEvent as any).name ?? '',
    );
    handleSelectOrgUnit(nodeFromEvent);
    return;
  }

  // 回退：在 treeData 中递归查找匹配 key 的节点
  const findNode = (nodes: any[] | undefined): any => {
    if (!nodes || nodes.length === 0) return null;
    for (const n of nodes) {
      if (
        n.key === key ||
        n.id === key ||
        `${n.parentId ?? ''}-${n.id ?? ''}` === String(key)
      ) {
        return n;
      }
      const found = findNode(n.children);
      if (found) return found;
    }
    return null;
  };

  const node = findNode(treeData.value as any[]);
  selectedTitle.value = node ? String(node.title ?? node.name ?? '') : '';
  handleSelectOrgUnit(node ?? key);
}

function handleTenantChanged(value: any) {
  const normalized =
    value !== undefined && value !== null && String(value) !== '' ? String(value) : undefined;
  userViewStore.setCurrentTenantId(normalized as any);
  commitSelectedKeys([]);
  selectedKeys.value = [];
  selectedTitle.value = '';
  emit('tenant-select', normalized);
  fetchOrgUnits();
}

function clearSelection() {
  commitSelectedKeys([]);
  selectedKeys.value = [];
  selectedTitle.value = '';
  handleSelectOrgUnit(null);
}

watch(searchValue, (val) => {
  const q = String(val ?? '').trim();
  if (!q) {
    // 搜索为空时清除展开（按需可改为保留原 expandedKeys）
    expandedKeys.value = [];
    autoExpandParent.value = false;
    return;
  }

  const parentKeys = new Set<number | string>();
  const collect = (
    nodes: any[] | undefined,
    parents: (number | string)[] = [],
  ) => {
    if (!nodes || nodes.length === 0) return;
    for (const node of nodes) {
      const title = String(node.title ?? '');
      const key =
        node.key ??
        (node.id === undefined
          ? undefined
          : `${node.parentId ?? ''}-${node.id}`);
      if (title.toLowerCase().includes(q.toLowerCase())) {
        // 将所有祖先 key 收集起来以便展开
        parents.forEach((p) => {
          if (p !== undefined && p !== null) parentKeys.add(p);
        });
      }
      collect(node.children, [...parents, key as number | string]);
    }
  };

  collect(treeData.value as any[]);
  expandedKeys.value = [...parentKeys];
  autoExpandParent.value = true;
});

onMounted(async () => {
  if (!userViewStore.isTenantUser()) {
    await userViewStore.fetchTenantList({ status: 'ON' });
  }

  await fetch();
});
</script>

<template>
  <!-- 对齐 React OrgList：统一单张 L1 卡片（标题行含工具钮 + 冷海军蓝当前选择条 + 全宽租户选择 + 100% 宽度搜索框） -->
  <div class="dept-container mr-3 h-full rounded-xl border border-slate-200 bg-white dark:border-white/[0.08] dark:bg-[#111827]">
    <div class="org-header border-b border-slate-200 dark:border-white/[0.08]">
      <div class="flex items-center justify-between gap-2">
        <span class="text-sm font-semibold text-foreground">
          {{ $t('page.orgUnit.moduleName') }}
        </span>
        <div class="flex items-center gap-0.5">
          <VbenIconButton :title="$t('ui.tree.expand_all')" @click="handleMenuExpandAll({})">
            <svg class="size-4 text-muted-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="m7 15 5 5 5-5" />
              <path d="m7 9 5-5 5 5" />
            </svg>
          </VbenIconButton>
          <VbenIconButton :title="$t('ui.tree.collapse_all')" @click="handleMenuCollapseAll({})">
            <svg class="size-4 text-muted-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="m7 20 5-5 5 5" />
              <path d="m7 4 5 5 5-5" />
            </svg>
          </VbenIconButton>
          <VbenIconButton :title="$t('ui.tree.unselect_all')" @click="handleMenuUnselectedAll({})">
            <svg class="size-4 text-muted-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="10" />
              <path d="m15 9-6 6" />
              <path d="m9 9 6 6" />
            </svg>
          </VbenIconButton>
        </div>
      </div>

      <!-- 当前选择回显 -->
      <div
        class="flex items-center justify-between gap-2 rounded-md border border-slate-200 bg-slate-50/70 px-2.5 py-1.5 text-xs dark:border-[#243247] dark:bg-[#0f172a]/55"
        :title="selectedTitle || $t('page.orgUnit.allUnits')"
      >
        <span class="shrink-0 text-slate-500 dark:text-slate-400">
          {{ $t('page.orgUnit.currentSelection') }}
        </span>
        <span
          :class="
            selectedTitle
              ? 'truncate font-medium text-blue-600 dark:text-blue-300'
              : 'truncate font-medium text-slate-600 dark:text-slate-300'
          "
        >
          {{ selectedTitle || $t('page.orgUnit.allUnits') }}
        </span>
      </div>

      <Select
        v-if="!userViewStore.isTenantUser()"
        show-search
        allow-clear
        class="w-full"
        :placeholder="$t('ui.placeholder.select')"
        v-model:value="selectedValue"
        :options="tenantOptions"
        :filter-option="filterOption"
        @change="handleTenantChanged"
      />

      <Input
        class="w-full"
        allow-clear
        v-model:value="searchValue"
        :placeholder="$t('ui.input-search.placeholder')"
      >
        <template #prefix>
          <svg class="size-3.5 text-muted-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="11" cy="11" r="8" />
            <path d="m21 21-4.3-4.3" />
          </svg>
        </template>
      </Input>
    </div>

    <div class="tree-scroll">
      <Tree
        :expanded-keys="expandedKeys"
        :auto-expand-parent="autoExpandParent"
        :tree-data="treeData"
        :block-node="true"
        :selected-keys="effectiveSelectedKeys"
        @expand="handleExpandNode"
        @select="handleSelectNode"
        class="w-full bg-transparent"
      >
        <template #title="{ title }">
          <span class="node-title">
            <LucideFolder class="node-icon" />
            <span v-if="searchValue && title.indexOf(searchValue) > -1">
              {{ title.substring(0, title.indexOf(searchValue)) }}
              <span class="text-primary font-semibold">{{ searchValue }}</span>
              {{
                title.substring(title.indexOf(searchValue) + searchValue.length)
              }}
            </span>
            <span v-else>{{ title }}</span>
          </span>
        </template>
      </Tree>
    </div>
  </div>
</template>

<style lang="less" scoped>
.dept-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  min-height: 0;
}

.org-header {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  flex-shrink: 0;
}

.tree-scroll {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 6px 6px 10px;
}

.node-title {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;

  .node-icon {
    flex: 0 0 auto;
    width: 14px;
    height: 14px;
    color: hsl(var(--muted-foreground));
  }
}
</style>
