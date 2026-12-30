<script setup lang="ts">
import type { PropType } from 'vue';

import { computed, ref, watch } from 'vue';

import {
  FoldVertical,
  Search,
  Square,
  SquareCheck,
  UnfoldVertical,
} from '@vben/icons';
import { $t } from '@vben/locales';

import { Button, Empty, Input, Spin, Tag, Tooltip, Tree } from 'ant-design-vue';

/**
 * 权限勾选树（创建/更新权限抽屉的「关联菜单 / 关联API」字段）。
 * 对齐 react 基准（PermissionDrawer）：统一卡片面板头（搜索 + 只看已选 +
 * 展开/折叠/全选/清空）+ 模块分组计数 + API HTTP 方法彩色徽章 + 等宽路径 + 省略描述。
 */
interface Props {
  emptyText?: string;
  loading?: boolean;
  searchPlaceholder?: string;
  treeData?: any[];
}

const props = withDefaults(defineProps<Props>(), {
  emptyText: '',
  loading: false,
  searchPlaceholder: '',
  treeData: () => [],
});

const checked = defineModel({ type: Array as PropType<any[]>, default: () => [] });

const expandedKeys = ref<any[]>([]);
const searchQuery = ref('');
const onlySelected = ref(false);

const HTTP_METHOD_COLORS: Record<string, string> = {
  DELETE: 'red',
  GET: 'blue',
  PATCH: 'gold',
  POST: 'green',
  PUT: 'orange',
};

function collectAllKeys(nodes: any[]): any[] {
  const keys: any[] = [];
  const walk = (list: any[]) => {
    for (const node of list) {
      keys.push(node.key);
      if (node.children?.length) walk(node.children);
    }
  };
  walk(nodes);
  return keys;
}

function collectLeafKeys(nodes: any[]): string[] {
  const keys: string[] = [];
  const walk = (list: any[]) => {
    for (const node of list) {
      if (node.children?.length) {
        walk(node.children);
      } else if (node.key != null) {
        keys.push(String(node.key));
      }
    }
  };
  walk(nodes);
  return keys;
}

const checkedSet = computed(() => new Set((checked.value ?? []).map(String)));

const isFiltered = computed(
  () => searchQuery.value.trim() !== '' || onlySelected.value,
);

const isApiTree = computed(() =>
  (props.treeData ?? []).some((n) => n?.apiMeta?.isModule),
);

const totalCount = computed(() =>
  isApiTree.value
    ? collectLeafKeys(props.treeData).length
    : collectAllKeys(props.treeData).length,
);

const selectedCount = computed(() => {
  const keys = isApiTree.value
    ? collectLeafKeys(props.treeData)
    : collectAllKeys(props.treeData).map(String);
  return keys.filter((k) => checkedSet.value.has(k)).length;
});

function filterNodes(nodes: any[]): any[] {
  const q = searchQuery.value.trim().toLowerCase();
  if (!q && !onlySelected.value) return nodes;

  const walk = (list: any[]): any[] => {
    const out: any[] = [];
    for (const node of list) {
      const key = String(node.key ?? '');
      const title = String(node.title ?? '').toLowerCase();
      const children = node.children?.length ? walk(node.children) : [];

      const matchKeyword = !q || title.includes(q);
      const matchSelected = !onlySelected.value || checkedSet.value.has(key);
      if ((matchKeyword && matchSelected) || children.length > 0) {
        out.push({
          ...node,
          ...(node.children?.length
            ? { children: children.length > 0 ? children : node.children }
            : {}),
        });
      }
    }
    return out;
  };
  return walk(nodes);
}

const filteredTreeData = computed(() => filterNodes(props.treeData ?? []));

watch(
  () => props.treeData,
  (data) => {
    expandedKeys.value = collectAllKeys(data ?? []);
  },
  { immediate: true },
);

watch([isFiltered, filteredTreeData], ([filtered, tree]) => {
  if (filtered) {
    expandedKeys.value = collectAllKeys(tree);
  }
});

function handleCheck(checkedKeysValue: any) {
  const nextVisible = (
    Array.isArray(checkedKeysValue)
      ? checkedKeysValue
      : checkedKeysValue?.checked ?? []
  ).map(String);

  if (!isFiltered.value) {
    checked.value = nextVisible;
    return;
  }
  // 过滤状态下保留被隐藏节点的勾选态
  const visibleAll = new Set(collectAllKeys(filteredTreeData.value).map(String));
  const preserved = (checked.value ?? []).map(String).filter((k) => !visibleAll.has(k));
  checked.value = [...new Set([...preserved, ...nextVisible])];
}

function getModuleCheckedCount(node: any): number {
  const children = node?.children ?? [];
  return children.filter((c: any) => checkedSet.value.has(String(c.key))).length;
}

function expandAll() {
  expandedKeys.value = collectAllKeys(filteredTreeData.value);
}

function collapseAll() {
  expandedKeys.value = [];
}

function checkAll() {
  checked.value = isApiTree.value
    ? collectLeafKeys(props.treeData)
    : collectAllKeys(props.treeData);
}

function uncheckAll() {
  checked.value = [];
}

function resetFilters() {
  searchQuery.value = '';
  onlySelected.value = false;
}

defineExpose({ resetFilters, selectedCount, totalCount });
</script>

<template>
  <Spin :spinning="!!loading">
    <div
      class="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
    >
      <!-- 统一面板工具条 -->
      <div
        class="flex flex-wrap items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]"
      >
        <Input
          v-model:value="searchQuery"
          allow-clear
          class="min-w-[180px] flex-1"
          :placeholder="searchPlaceholder || $t('page.permission.searchPlaceholder')"
          size="small"
        >
          <template #prefix>
            <Search class="size-3.5 text-muted-foreground" />
          </template>
        </Input>
        <Button
          :ghost="onlySelected"
          size="small"
          :type="onlySelected ? 'primary' : 'default'"
          @click="onlySelected = !onlySelected"
        >
          {{ $t('page.permission.onlySelected', { count: selectedCount }) }}
        </Button>
        <div class="flex items-center gap-0.5 border-l border-border pl-2">
          <Tooltip :title="$t('page.permission.treeExpandAll')">
            <Button size="small" type="text" @click="expandAll">
              <template #icon>
                <UnfoldVertical class="size-3.5" />
              </template>
            </Button>
          </Tooltip>
          <Tooltip :title="$t('page.permission.treeCollapseAll')">
            <Button size="small" type="text" @click="collapseAll">
              <template #icon>
                <FoldVertical class="size-3.5" />
              </template>
            </Button>
          </Tooltip>
          <Tooltip :title="$t('page.permission.selectAll')">
            <Button size="small" type="text" @click="checkAll">
              <template #icon>
                <SquareCheck class="size-3.5" />
              </template>
            </Button>
          </Tooltip>
          <Tooltip :title="$t('page.permission.deselectAll')">
            <Button size="small" type="text" @click="uncheckAll">
              <template #icon>
                <Square class="size-3.5" />
              </template>
            </Button>
          </Tooltip>
        </div>
      </div>

      <!-- 滚动树区域 -->
      <div class="max-h-[calc(100vh-370px)] min-h-[280px] overflow-auto p-2">
        <Tree
          v-if="filteredTreeData.length > 0"
          v-model:expanded-keys="expandedKeys"
          block-node
          checkable
          :checked-keys="checked"
          :tree-data="filteredTreeData"
          @check="handleCheck"
        >
          <template #title="node">
            <span v-if="node.apiMeta?.isModule" class="inline-flex items-center gap-2">
              <span class="font-semibold text-foreground">{{ node.apiMeta.module }}</span>
              <span
                class="rounded-full px-1.5 text-[11px] leading-4"
                :class="
                  getModuleCheckedCount(node) > 0
                    ? 'bg-primary/15 text-primary'
                    : 'bg-muted text-muted-foreground'
                "
              >
                {{
                  getModuleCheckedCount(node) > 0
                    ? `${getModuleCheckedCount(node)}/${node.apiMeta.count}`
                    : node.apiMeta.count
                }}
              </span>
            </span>
            <div
              v-else-if="node.apiMeta"
              class="flex min-w-0 max-w-[540px] items-center gap-2 py-0.5"
              :title="
                [node.apiMeta.method, node.apiMeta.path, node.apiMeta.description]
                  .filter(Boolean)
                  .join(' ')
              "
            >
              <Tag
                :bordered="false"
                :color="HTTP_METHOD_COLORS[node.apiMeta.method] || 'default'"
                class="!m-0 !w-[54px] shrink-0 text-center !font-mono !text-[10px] !font-semibold !leading-[18px]"
              >
                {{ node.apiMeta.method || '-' }}
              </Tag>
              <span class="shrink-0 font-mono text-xs text-foreground">
                {{ node.apiMeta.path }}
              </span>
              <span
                v-if="node.apiMeta.description"
                class="min-w-0 truncate text-xs text-muted-foreground"
              >
                {{ node.apiMeta.description }}
              </span>
            </div>
            <span v-else>{{ node.title }}</span>
          </template>
        </Tree>
        <Empty
          v-else
          class="my-10"
          :description="loading ? '' : emptyText"
        />
      </div>
    </div>
  </Spin>
</template>
