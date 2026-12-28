<template>
  <!-- 对齐 React OrgList：统一单张 L1 卡片（顶栏回显 + 全宽租户选择 + 搜索与 3 枚直出工具钮） -->
  <div class="dept-container rounded-xl border border-slate-200 bg-white dark:border-white/[0.08] dark:bg-[#111827]">
    <div class="org-header border-b border-slate-200 dark:border-white/[0.08]">
      <div class="flex items-center justify-between gap-2">
        <span class="text-sm font-semibold text-[color:var(--el-text-color-primary)]">
          {{ $t("pages.org_unit.moduleName") }}
        </span>
        <div class="flex shrink-0 items-center gap-0.5">
          <ElButton
            text
            circle
            size="small"
            :title="$t('common.tree.expand_all')"
            @click="handleMenuExpandAll"
          >
            <ElIcon :size="14"><Expand /></ElIcon>
          </ElButton>
          <ElButton
            text
            circle
            size="small"
            :title="$t('common.tree.collapse_all')"
            @click="handleMenuCollapseAll"
          >
            <ElIcon :size="14"><Fold /></ElIcon>
          </ElButton>
          <ElButton
            text
            circle
            size="small"
            :title="$t('common.tree.unselect_all')"
            @click="handleMenuUnselectedAll"
          >
            <ElIcon :size="14"><CircleClose /></ElIcon>
          </ElButton>
        </div>
      </div>

      <div
        class="flex items-center justify-between gap-2 rounded-md border border-slate-200 bg-slate-50/70 px-2.5 py-1.5 text-xs dark:border-[#243247] dark:bg-[#0f172a]/55"
        :title="selectedTitle || $t('pages.org_unit.allUnits')"
      >
        <span class="shrink-0 text-slate-500 dark:text-slate-400">
          {{ $t("pages.org_unit.currentSelection") }}
        </span>
        <span
          :class="
            selectedTitle
              ? 'truncate font-medium text-blue-600 dark:text-blue-300'
              : 'truncate font-medium text-slate-600 dark:text-slate-300'
          "
        >
          {{ selectedTitle || $t("pages.org_unit.allUnits") }}
        </span>
      </div>

      <ElSelect
        v-if="!userViewStore.isTenantUser()"
        v-model="selectedValue"
        filterable
        clearable
        class="w-full"
        :placeholder="$t('routes.tenant.member')"
        @change="handleTenantChanged"
      >
        <ElOption
          v-for="option in tenantOptions"
          :key="option.value"
          :label="option.label"
          :value="option.value"
        />
      </ElSelect>

      <ElInput
        v-model="searchValue"
        class="w-full"
        clearable
        :placeholder="$t('common.input-search.placeholder')"
        :prefix-icon="Search"
      />
    </div>

    <div class="tree-scroll">
      <ElTree
        ref="treeRef"
        :data="treeData"
        :props="{ label: 'label', children: 'children' }"
        :expand-on-click-node="false"
        :default-expanded-keys="expandedKeys"
        :default-checked-keys="effectiveSelectedKeys"
        node-key="key"
        highlight-current
        class="bg-transparent"
        @current-change="handleSelectNode"
      >
        <template #default="{ node }">
          <span class="tree-node-label">
            <ElIcon :size="14" class="node-icon">
              <Folder />
            </ElIcon>
            <span v-if="searchValue && String(node.label).indexOf(searchValue) > -1">
              {{ String(node.label).substring(0, String(node.label).indexOf(searchValue)) }}
              <span class="highlight-text">{{ searchValue }}</span>
              {{
                String(node.label).substring(
                  String(node.label).indexOf(searchValue) + searchValue.length
                )
              }}
            </span>
            <span v-else>{{ node.label }}</span>
          </span>
        </template>
      </ElTree>
    </div>
  </div>
</template>

<script lang="ts" setup>
import type { TreeNode } from "element-plus";

import { computed, onMounted, ref, watch } from "vue";

import {
  ElButton,
  ElTree,
  ElInput,
  ElSelect,
  ElOption,
  ElIcon,
} from "element-plus";
import { Search, Expand, Fold, CircleClose, Folder } from "@element-plus/icons-vue";
import { $t } from "@go-wind/admin-element";

import { type identityservicev1_OrgUnit as OrgUnit } from "@/api/generated/admin/service/v1";
import { useUserViewStore } from "./user-view.state";

const userViewStore = useUserViewStore();

// 复用面（issue #5）：组织架构页以事件形态接入——v-model:selectedKeys 回显
// 选中，@org-select 透传节点（null = 取消）。用户页零 props 行为不变。
const props = defineProps<{ selectedKeys?: (number | string)[] }>();
const emit = defineEmits<{
  (e: "org-select", node: any): void;
  (e: "tenant-select", tenantId: string | undefined): void;
  (e: "update:selectedKeys", keys: (number | string)[]): void;
}>();
const localSelectedKeys = ref<(number | string)[]>([]);
const effectiveSelectedKeys = computed(
  () => props.selectedKeys ?? localSelectedKeys.value,
);
function commitSelectedKeys(keys: (number | string)[]) {
  localSelectedKeys.value = keys;
  emit("update:selectedKeys", keys);
}

const toolbarList = [
  {
    value: "EXPAND_ALL",
    label: $t("common.tree.expand_all"),
    handler: handleMenuExpandAll,
    icon: Expand,
  },
  {
    value: "COLLAPSE_ALL",
    label: $t("common.tree.collapse_all"),
    handler: handleMenuCollapseAll,
    icon: Fold,
  },
  {
    value: "UNSELECT_ALL",
    label: $t("common.tree.unselect_all"),
    handler: handleMenuUnselectedAll,
    icon: CircleClose,
  },
];

const expandedKeys = ref<(number | string)[]>([]);
const selectedValue = ref<string>("");
const searchValue = ref<string>("");
const autoExpandParent = ref<boolean>(true);

const treeData = ref<any[]>([]);
const selectedKeys = ref<(number | string)[]>([]);
// 左栏三段式回显（issue #4）：当前选择 → 搜索框 → 机构树
const selectedTitle = ref<string>("");

const tenantOptions = computed(() =>
  (userViewStore.tenantList.items ?? []).map((t: any) => ({
    label: t.name ?? t.code ?? String(t.id ?? ""),
    value: String(t.id ?? ""),
    raw: t,
  }))
);

const filterOption = (input: string, option: any) => {
  if (!option) return false;
  const text = String(option.value ?? option.label ?? "").toLowerCase();
  return text.includes(input.toLowerCase());
};

/**
 * 递归转换树形数据（替代 mapTree）
 */
function mapTreeData(nodes: OrgUnit[]): any[] {
  return nodes.map((node) => ({
    ...node,
    key: `${node.parentId}-${node.id}`,
    label: node.name,
    id: node.id,
    children: node.children && node.children.length > 0 ? mapTreeData(node.children) : [],
  }));
}

/**
 * 获取组织单元列表
 */
async function fetchOrgUnits() {
  try {
    const response = await userViewStore.fetchOrgUnitList();
    treeData.value = mapTreeData(response.items ?? []);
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
function handleMenuExpandAll() {
  const keys: (number | string)[] = [];

  const traverse = (nodes: any[] | undefined) => {
    if (!nodes || nodes.length === 0) return;
    for (const node of nodes) {
      if (node.children && node.children.length > 0) {
        if (node.key !== undefined && node.key !== null) {
          keys.push(node.key);
        } else if (node.id !== undefined || node.parentId !== undefined) {
          keys.push(`${node.parentId ?? ""}-${node.id ?? ""}`);
        }
        traverse(node.children);
      }
    }
  };

  traverse(treeData.value);
  expandedKeys.value = keys;
  autoExpandParent.value = true;
}

/**
 * 折叠所有节点
 */
function handleMenuCollapseAll() {
  expandedKeys.value = [];
  autoExpandParent.value = false;
}

/**
 * 取消选中所有节点
 */
function handleMenuUnselectedAll() {
  clearSelection();
}

/**
 * 选中组织单元
 */
function handleSelectOrgUnit(node: any) {
  // 非 store 接入形态（组织架构页）：只发事件，不触碰用户页 store。
  if (props.selectedKeys !== undefined) {
    emit("org-select", node);
    return;
  }
  userViewStore.setCurrentOrgUnitId(node ? node.id || null : null);
}

/**
 * 选中单个节点
 */
function handleSelectNode(node: TreeNode) {
  commitSelectedKeys([(node as any).key]);
  selectedKeys.value = [(node as any).key];
  selectedTitle.value = String((node as any).label ?? "");
  handleSelectOrgUnit(node);
}

function handleTenantChanged(value: any) {
  const normalized =
    value !== undefined && value !== null && String(value) !== "" ? String(value) : undefined;
  userViewStore.setCurrentTenantId(normalized as any);
  commitSelectedKeys([]);
  selectedKeys.value = [];
  selectedTitle.value = "";
  emit("tenant-select", normalized);
  fetchOrgUnits();
}

function clearSelection() {
  commitSelectedKeys([]);
  selectedKeys.value = [];
  selectedTitle.value = "";
  handleSelectOrgUnit(null);
}

function handleToolbarClick(action: any) {
  action.handler();
}

watch(searchValue, (val) => {
  const q = String(val ?? "").trim();
  if (!q) {
    expandedKeys.value = [];
    autoExpandParent.value = false;
    return;
  }

  const parentKeys = new Set<number | string>();
  const collect = (nodes: any[] | undefined, parents: (number | string)[] = []) => {
    if (!nodes || nodes.length === 0) return;
    for (const node of nodes) {
      const title = String(node.label ?? "");
      const key = node.key;
      if (title.toLowerCase().includes(q.toLowerCase())) {
        parents.forEach((p) => {
          if (p !== undefined && p !== null) parentKeys.add(p);
        });
      }
      collect(node.children, [...parents, key as number | string]);
    }
  };

  collect(treeData.value);
  expandedKeys.value = [...parentKeys];
  autoExpandParent.value = true;
});

onMounted(async () => {
  if (!userViewStore.isTenantUser()) {
    await userViewStore.fetchTenantList({ status: "ON" });
  }

  await fetch();
});
</script>

<style lang="scss" scoped>
.dept-container {
  display: flex;
  flex-direction: column;
  height: calc(100% - 40px);
  margin: 20px;
  overflow: hidden;

  .org-header {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 12px;
    flex-shrink: 0;
  }

  .tree-scroll {
    flex: 1;
    overflow-y: auto;
    min-height: 0;
    padding: 6px 6px 10px;

    :deep(.el-tree-node__content) {
      height: 34px;
      border-radius: 6px;
      margin-bottom: 2px;
      transition: background-color 0.15s ease;

      &:hover {
        background: var(--el-fill-color-light);
      }

      &.is-current {
        background: var(--el-color-primary-light-9);
        font-weight: 500;
      }
    }

    :deep(.el-tree-node__label) {
      font-size: 13px;
    }
  }

  .tree-node-label {
    flex: 1;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    padding-right: 8px;

    .node-icon {
      flex: 0 0 auto;
      color: var(--el-text-color-secondary);
    }
  }

  .highlight-text {
    color: var(--gowind-primary-text);
    font-weight: 600;
  }
}
</style>
