<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :loading="pageLoading"
    :config="{
      component: 'drawer',
      drawer: { size: '740px' },
    }"
    :close-guard="guard.allowClose"
  >
    <ElForm
      ref="formRef"
      v-loading="pageLoading"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="drawer-form"
    >
      <!-- 基础信息：2×2 紧凑卡片 -->
      <div
        class="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 px-4 pt-4 pb-1 dark:border-[#263349] dark:bg-[#161f30]/50"
      >
        <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ElFormItem :label="$t('pages.permission.name')" prop="name">
            <ElInput
              v-model="formData.name"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.permission.code')" prop="code">
            <ElInput
              v-model="formData.code"
              :placeholder="$t('common.placeholder.input')"
              clearable
            />
          </ElFormItem>

          <ElFormItem :label="$t('pages.permission.groupId')" prop="groupId">
            <ElTreeSelect
              v-model="formData.groupId"
              :data="permissionGroupTreeData"
              node-key="id"
              check-strictly
              :render-after-expand="false"
              default-expand-all
              filterable
              clearable
              :props="{ label: 'name', value: 'id', children: 'children' } as any"
              :placeholder="$t('common.placeholder.select')"
              style="width: 100%"
            />
          </ElFormItem>

          <ElFormItem :label="$t('common.table.status')" prop="status">
            <ElRadioGroup v-model="formData.status">
              <ElRadioButton v-for="item in statusList" :key="item.value" :value="item.value">
                {{ item.label }}
              </ElRadioButton>
            </ElRadioGroup>
          </ElFormItem>
        </div>
      </div>

      <!-- 权限绑定：Tabs 切换，避免双嵌套滚动条 -->
      <ElTabs v-model="activeTab" class="permission-tabs">
        <ElTabPane name="menus">
          <template #label>
            <span class="inline-flex items-center gap-1.5">
              <span>{{ $t("pages.permission.menuIds") }}</span>
              <span
                class="rounded-full bg-slate-200/80 px-1.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300"
              >
                {{ menuSelectedCount }}/{{ menuAllKeys.length }}
              </span>
            </span>
          </template>

          <div
            class="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
          >
            <!-- 面板工具条 -->
            <div
              class="flex flex-wrap items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]"
            >
              <ElInput
                v-model="menuSearch"
                size="small"
                clearable
                :prefix-icon="Search"
                :placeholder="$t('pages.permission.searchMenuPlaceholder')"
                class="min-w-[180px] flex-1"
              />
              <ElButton
                size="small"
                :type="menuOnlySelected ? 'primary' : 'default'"
                :plain="menuOnlySelected"
                @click="toggleMenuOnlySelected"
              >
                {{ $t("pages.permission.onlySelected", { count: menuSelectedCount }) }}
              </ElButton>
              <div
                class="flex items-center gap-0.5 border-l border-slate-200 pl-2 dark:border-[#263349]"
              >
                <ElTooltip :content="$t('common.tree.expand_all')" placement="top">
                  <ElButton text size="small" @click="menuExpandAll">
                    <ElIcon :size="14"><Expand /></ElIcon>
                  </ElButton>
                </ElTooltip>
                <ElTooltip :content="$t('common.tree.collapse_all')" placement="top">
                  <ElButton text size="small" @click="menuCollapseAll">
                    <ElIcon :size="14"><Fold /></ElIcon>
                  </ElButton>
                </ElTooltip>
                <ElTooltip :content="$t('common.tree.select_all')" placement="top">
                  <ElButton text size="small" @click="menuSelectAll">
                    <ElIcon :size="14"><Check /></ElIcon>
                  </ElButton>
                </ElTooltip>
                <ElTooltip :content="$t('common.tree.unselect_all')" placement="top">
                  <ElButton text size="small" @click="menuUnselectAll">
                    <ElIcon :size="14"><CircleClose /></ElIcon>
                  </ElButton>
                </ElTooltip>
              </div>
            </div>

            <div class="tree-scroll-body">
              <ElTree
                v-if="menuTreeData.length > 0"
                ref="menuTreeRef"
                :data="menuTreeData"
                node-key="key"
                show-checkbox
                check-strictly
                :default-expanded-keys="menuExpandedKeys"
                :filter-node-method="filterMenuNode"
                :props="{ label: 'title', children: 'children' }"
                @check="syncCounts"
              />
              <div v-else class="tree-empty">
                {{ $t("common.tree.no_data") }}
              </div>
            </div>
          </div>
        </ElTabPane>

        <ElTabPane name="apis">
          <template #label>
            <span class="inline-flex items-center gap-1.5">
              <span>{{ $t("pages.permission.apiIds") }}</span>
              <span
                class="rounded-full bg-slate-200/80 px-1.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300"
              >
                {{ apiSelectedCount }}/{{ apiLeafKeys.length }}
              </span>
            </span>
          </template>

          <div
            class="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]"
          >
            <!-- 面板工具条 -->
            <div
              class="flex flex-wrap items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-3 py-2 dark:border-[#263349] dark:bg-[#161f30]"
            >
              <ElInput
                v-model="apiSearch"
                size="small"
                clearable
                :prefix-icon="Search"
                :placeholder="$t('pages.permission.searchApiPlaceholder')"
                class="min-w-[180px] flex-1"
              />
              <ElButton
                size="small"
                :type="apiOnlySelected ? 'primary' : 'default'"
                :plain="apiOnlySelected"
                @click="toggleApiOnlySelected"
              >
                {{ $t("pages.permission.onlySelected", { count: apiSelectedCount }) }}
              </ElButton>
              <div
                class="flex items-center gap-0.5 border-l border-slate-200 pl-2 dark:border-[#263349]"
              >
                <ElTooltip :content="$t('common.tree.expand_all')" placement="top">
                  <ElButton text size="small" @click="apiExpandAll">
                    <ElIcon :size="14"><Expand /></ElIcon>
                  </ElButton>
                </ElTooltip>
                <ElTooltip :content="$t('common.tree.collapse_all')" placement="top">
                  <ElButton text size="small" @click="apiCollapseAll">
                    <ElIcon :size="14"><Fold /></ElIcon>
                  </ElButton>
                </ElTooltip>
                <ElTooltip :content="$t('common.tree.select_all')" placement="top">
                  <ElButton text size="small" @click="apiSelectAll">
                    <ElIcon :size="14"><Check /></ElIcon>
                  </ElButton>
                </ElTooltip>
                <ElTooltip :content="$t('common.tree.unselect_all')" placement="top">
                  <ElButton text size="small" @click="apiUnselectAll">
                    <ElIcon :size="14"><CircleClose /></ElIcon>
                  </ElButton>
                </ElTooltip>
              </div>
            </div>

            <div class="tree-scroll-body">
              <ElTree
                v-if="apiTreeData.length > 0"
                ref="apiTreeRef"
                :data="apiTreeData"
                node-key="key"
                show-checkbox
                :default-expanded-keys="apiExpandedKeys"
                :filter-node-method="filterApiNode"
                :props="{ label: 'title', children: 'children' }"
                @check="syncCounts"
              >
                <template #default="{ data }">
                  <span v-if="data.apiMeta?.isModule" class="inline-flex items-center gap-2">
                    <span class="font-semibold text-slate-800 dark:text-slate-100">
                      {{ data.apiMeta.module }}
                    </span>
                    <span
                      class="rounded-full px-1.5 text-[11px] leading-4"
                      :class="
                        getModuleCheckedCount(data) > 0
                          ? 'bg-blue-500/15 text-blue-600 dark:text-blue-400'
                          : 'bg-slate-200/70 text-slate-500 dark:bg-slate-700/60 dark:text-slate-400'
                      "
                    >
                      {{
                        getModuleCheckedCount(data) > 0
                          ? `${getModuleCheckedCount(data)}/${data.apiMeta.count}`
                          : data.apiMeta.count
                      }}
                    </span>
                  </span>
                  <div
                    v-else-if="data.apiMeta"
                    class="flex min-w-0 max-w-[540px] items-center gap-2"
                    :title="
                      [data.apiMeta.method, data.apiMeta.path, data.apiMeta.description]
                        .filter(Boolean)
                        .join(' ')
                    "
                  >
                    <ElTag
                      size="small"
                      effect="light"
                      :type="getMethodTagType(data.apiMeta.method)"
                      class="!w-[56px] shrink-0 justify-center !font-mono !text-[10px] !font-semibold"
                    >
                      {{ data.apiMeta.method || "-" }}
                    </ElTag>
                    <span class="shrink-0 font-mono text-xs text-slate-700 dark:text-slate-200">
                      {{ data.apiMeta.path }}
                    </span>
                    <span
                      v-if="data.apiMeta.description"
                      class="min-w-0 truncate text-xs text-slate-500 dark:text-slate-400"
                    >
                      {{ data.apiMeta.description }}
                    </span>
                  </div>
                  <span v-else>{{ data.title }}</span>
                </template>
              </ElTree>
              <div v-else class="tree-empty">
                {{ $t("common.tree.no_data") }}
              </div>
            </div>
          </div>
        </ElTabPane>
      </ElTabs>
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
import { computed, nextTick, reactive, ref, watch } from "vue";
import { ElIcon, ElMessage } from "element-plus";
import { Check, CircleClose, Expand, Fold, Search } from "@element-plus/icons-vue";

import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";
import {
  statusList,
  fetchListPermissionGroups,
  fetchListMenus,
  fetchListApis,
  useCreatePermission,
  useUpdatePermission,
  buildPermissionGroupTree,
} from "@/api/composables";
import { PaginationQuery, extractLeafIds } from "@go-wind/admin-core";
import { $t } from "@go-wind/admin-element";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: createPermission } = useCreatePermission();
const { mutateAsync: updatePermission } = useUpdatePermission();

const visible = ref(false);
const submitLoading = ref(false);
const pageLoading = ref(false);
const isCreate = ref(true);
const currentId = ref<string>();
const activeTab = ref<"menus" | "apis">("menus");
const formRef = ref();
const menuTreeRef = ref();
const apiTreeRef = ref();

// 搜索 & 只看已选
const menuSearch = ref("");
const menuOnlySelected = ref(false);
const apiSearch = ref("");
const apiOnlySelected = ref(false);

// 选中集合快照（用于计数器与「只看已选」过滤）
const menuCheckedSet = ref<Set<string>>(new Set());
const apiCheckedSet = ref<Set<string>>(new Set());

// 表单数据
const formData = reactive({
  name: "",
  code: "",
  groupId: null as number | null,
  status: "ON",
});

// 表单验证规则
const formRules = {
  name: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  code: [{ required: true, message: $t("common.validation.required"), trigger: "blur" }],
  groupId: [
    { required: true, message: $t("common.validation.selectRequired"), trigger: "change" },
  ],
  status: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
};

const title = computed(() =>
  isCreate.value
    ? $t("common.modal.create", { moduleName: $t("pages.permission.moduleName") })
    : $t("common.modal.update", { moduleName: $t("pages.permission.moduleName") })
);

// 树形数据
const permissionGroupTreeData = ref<any[]>([]);
const menuTreeData = ref<any[]>([]);
const apiTreeData = ref<any[]>([]);

// 受控展开 keys
const menuExpandedKeys = ref<(string | number)[]>([]);
const apiExpandedKeys = ref<(string | number)[]>([]);

const menuAllKeys = computed(() => collectAllKeys(menuTreeData.value).map(String));
const apiLeafKeys = computed(() => collectLeafKeys(apiTreeData.value).map(String));
const menuSelectedCount = computed(
  () => menuAllKeys.value.filter((k) => menuCheckedSet.value.has(k)).length
);
const apiSelectedCount = computed(
  () => apiLeafKeys.value.filter((k) => apiCheckedSet.value.has(k)).length
);

function getMethodTagType(method?: string): "primary" | "success" | "warning" | "danger" | "info" {
  switch ((method || "").toUpperCase()) {
    case "GET":
      return "primary";
    case "POST":
      return "success";
    case "PUT":
    case "PATCH":
      return "warning";
    case "DELETE":
      return "danger";
    default:
      return "info";
  }
}

function getModuleCheckedCount(node: any): number {
  const children = node?.children || [];
  return children.filter((c: any) => apiCheckedSet.value.has(String(c.key))).length;
}

function collectAllKeys(data: any[]): (string | number)[] {
  const keys: (string | number)[] = [];
  const walk = (nodes: any[]) => {
    for (const n of nodes) {
      keys.push(n.key);
      if (n.children?.length) walk(n.children);
    }
  };
  walk(data);
  return keys;
}

function collectLeafKeys(data: any[]): (string | number)[] {
  const keys: (string | number)[] = [];
  const walk = (nodes: any[]) => {
    for (const n of nodes) {
      if (!n.children?.length) {
        keys.push(n.key);
      } else {
        walk(n.children);
      }
    }
  };
  walk(data);
  return keys;
}

function filterApiIds(values: any[]): string[] {
  if (!Array.isArray(values)) return [];
  return values.filter((v) => typeof v === "string" && !v.startsWith("module_"));
}

function syncCounts() {
  const menuKeys = (menuTreeRef.value?.getCheckedKeys?.() || []).map(String);
  const apiKeys = (apiTreeRef.value?.getCheckedKeys?.() || []).map(String);
  menuCheckedSet.value = new Set(menuKeys);
  apiCheckedSet.value = new Set(apiKeys);
}

function filterMenuNode(value: string, data: any) {
  const q = (value || "").trim().toLowerCase();
  const matchKeyword = !q || String(data.title || "").toLowerCase().includes(q);
  const matchSelected = !menuOnlySelected.value || menuCheckedSet.value.has(String(data.key));
  return matchKeyword && matchSelected;
}

function filterApiNode(value: string, data: any) {
  const q = (value || "").trim().toLowerCase();
  const matchKeyword = !q || String(data.title || "").toLowerCase().includes(q);
  const matchSelected = !apiOnlySelected.value || apiCheckedSet.value.has(String(data.key));
  return matchKeyword && matchSelected;
}

watch(menuSearch, (val) => {
  menuTreeRef.value?.filter(val);
});

watch(apiSearch, (val) => {
  apiTreeRef.value?.filter(val);
});

function toggleMenuOnlySelected() {
  menuOnlySelected.value = !menuOnlySelected.value;
  menuTreeRef.value?.filter(menuSearch.value);
}

function toggleApiOnlySelected() {
  apiOnlySelected.value = !apiOnlySelected.value;
  apiTreeRef.value?.filter(apiSearch.value);
}

function translateMenuTitle(raw: string): string {
  if (!raw) return "";
  const translated = $t(raw);
  return translated && translated !== raw ? translated : raw;
}

function buildMenuCheckTree(
  items: Array<{
    id?: number | string;
    name?: string;
    parentId?: number | string | null;
    meta?: { title?: string };
  }>
): any[] {
  if (!items || items.length === 0) return [];

  const map = new Map<number | string, any>();
  items.forEach((item) => {
    if (item.id == null) return;
    map.set(item.id, {
      key: item.id,
      title: translateMenuTitle(item.meta?.title || item.name || ""),
      children: [],
      parentId: item.parentId,
    });
  });

  const tree: any[] = [];
  map.forEach((node) => {
    if (node.parentId && map.has(node.parentId)) {
      map.get(node.parentId)!.children.push(node);
    } else {
      tree.push(node);
    }
  });

  const cleanEmpty = (nodes: any[]) => {
    for (const n of nodes) {
      if (n.children && n.children.length === 0) {
        delete n.children;
      } else if (n.children) {
        cleanEmpty(n.children);
      }
    }
  };
  cleanEmpty(tree);
  return tree;
}

function buildApiCheckTree(
  items: Array<{
    id?: number | string;
    method?: string;
    path?: string;
    description?: string;
    name?: string;
    module?: string;
  }>
): any[] {
  if (!items || items.length === 0) return [];

  const moduleMap = new Map<string, any[]>();
  items.forEach((item) => {
    const mod = item.module || $t("common.text.none");
    if (!moduleMap.has(mod)) moduleMap.set(mod, []);
    moduleMap.get(mod)!.push(item);
  });

  return Array.from(moduleMap.entries()).map(([mod, apis]) => ({
    key: `module_${mod}`,
    title: mod,
    apiMeta: { isModule: true, module: mod, count: apis.length },
    children: apis.map((api) => ({
      key: api.id,
      title: `${api.method || ""} ${api.path || ""}${
        api.description || api.name ? ` - ${api.description || api.name}` : ""
      }`,
      apiMeta: {
        method: String(api.method || "").toUpperCase(),
        path: String(api.path || ""),
        description: String(api.description || api.name || ""),
      },
    })),
  }));
}

function setAllExpanded(treeRef: any, expanded: boolean) {
  if (!treeRef.value?.store?.nodesMap) return;
  Object.values(treeRef.value.store.nodesMap).forEach((node: any) => {
    node.expanded = expanded;
  });
}

function menuExpandAll() {
  menuExpandedKeys.value = collectAllKeys(menuTreeData.value);
  setAllExpanded(menuTreeRef, true);
}
function menuCollapseAll() {
  menuExpandedKeys.value = [];
  setAllExpanded(menuTreeRef, false);
}
function menuSelectAll() {
  menuTreeRef.value?.setCheckedKeys(collectAllKeys(menuTreeData.value));
  syncCounts();
}
function menuUnselectAll() {
  menuTreeRef.value?.setCheckedKeys([]);
  syncCounts();
}

function apiExpandAll() {
  apiExpandedKeys.value = collectAllKeys(apiTreeData.value);
  setAllExpanded(apiTreeRef, true);
}
function apiCollapseAll() {
  apiExpandedKeys.value = [];
  setAllExpanded(apiTreeRef, false);
}
function apiSelectAll() {
  apiTreeRef.value?.setCheckedKeys(collectLeafKeys(apiTreeData.value));
  syncCounts();
}
function apiUnselectAll() {
  apiTreeRef.value?.setCheckedKeys([]);
  syncCounts();
}

async function loadPermissionGroupTree() {
  try {
    const result = await fetchListPermissionGroups(
      new PaginationQuery({ formValues: { status: "ON" } })
    );
    permissionGroupTreeData.value = buildPermissionGroupTree(result.items || []);
  } catch (error) {
    console.error("Failed to load permission group tree:", error);
  }
}

async function loadMenuTree() {
  try {
    const result = await fetchListMenus(new PaginationQuery({ formValues: { status: "ON" } }));
    const tree = buildMenuCheckTree(result.items || []);
    menuTreeData.value = tree;
    menuExpandedKeys.value = collectAllKeys(tree);
  } catch (error) {
    console.error("Failed to load menu tree:", error);
  }
}

async function loadApiTree() {
  try {
    const result = await fetchListApis(new PaginationQuery({}));
    const tree = buildApiCheckTree(result.items || []);
    apiTreeData.value = tree;
    apiExpandedKeys.value = collectAllKeys(tree);
  } catch (error) {
    console.error("Failed to load API tree:", error);
  }
}

function resetForm() {
  Object.assign(formData, {
    name: "",
    code: "",
    groupId: null,
    status: "ON",
  });
  activeTab.value = "menus";
  menuSearch.value = "";
  menuOnlySelected.value = false;
  apiSearch.value = "";
  apiOnlySelected.value = false;
  menuCheckedSet.value = new Set();
  apiCheckedSet.value = new Set();
  formRef.value?.clearValidate();
  menuTreeRef.value?.setCheckedKeys([]);
  apiTreeRef.value?.setCheckedKeys([]);
  menuTreeRef.value?.filter("");
  apiTreeRef.value?.filter("");
}

const guard = useDrawerCloseGuard(() => ({
  ...formData,
  menuKeys: menuTreeRef.value?.getCheckedKeys(),
  apiKeys: apiTreeRef.value?.getCheckedKeys(),
}));

async function open(data?: { create: boolean; row?: any }) {
  visible.value = true;
  isCreate.value = data?.create ?? true;
  currentId.value = data?.row?.id;

  resetForm();

  pageLoading.value = true;
  try {
    await Promise.all([loadPermissionGroupTree(), loadMenuTree(), loadApiTree()]);

    if (data?.row && !isCreate.value) {
      Object.assign(formData, {
        name: data.row.name || "",
        code: data.row.code || "",
        groupId: data.row.groupId ?? null,
        status: data.row.status || "ON",
      });
      await nextTick();
      menuTreeRef.value?.setCheckedKeys(data.row.menuIds || []);
      apiTreeRef.value?.setCheckedKeys(data.row.apiIds || []);
      syncCounts();
    } else if (data?.row?.groupId != null) {
      formData.groupId = data.row.groupId;
    }
  } finally {
    pageLoading.value = false;
  }

  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    const submitData = {
      ...formData,
      menuIds: extractLeafIds(menuTreeRef.value?.getCheckedKeys() || [], menuTreeData.value),
      apiIds: filterApiIds(apiTreeRef.value?.getCheckedKeys() || []),
    };

    if (isCreate.value) {
      await createPermission(submitData);
      ElMessage.success($t("common.notification.create_success"));
    } else {
      await updatePermission({ id: currentId.value!, values: submitData });
      ElMessage.success($t("common.notification.update_success"));
    }

    handleClose();
    emit("success");
  } catch (error) {
    if (error !== false) {
      console.error("Submit permission failed:", error);
      ElMessage.error(
        isCreate.value
          ? $t("common.notification.create_failed")
          : $t("common.notification.update_failed")
      );
    }
  } finally {
    submitLoading.value = false;
  }
}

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
  gap: 12px;
}

.tree-scroll-body {
  padding: 8px;
  max-height: calc(100vh - 380px);
  min-height: 280px;
  overflow: auto;
}

.tree-empty {
  color: var(--el-text-color-placeholder);
  padding: 24px 16px;
  text-align: center;
}

:deep(.permission-tabs .el-tabs__header) {
  margin-bottom: 12px;
}
</style>
