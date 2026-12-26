<template>
  <div class="h-full flex flex-col">
    <ProPage ref="pageRef" :config="pageConfig" @operate="handleOperate" @toolbar="handleToolbar">
      <template #status="scope: any">
        <ElTag
          v-if="scope.row.definitionStatus === 'ENABLED'"
          size="small"
          type="success"
        >
          {{ $t("pages.workflow.defEnabled") }}
        </ElTag>
        <ElTag
          v-else-if="scope.row.definitionStatus === 'DISABLED'"
          size="small"
          type="danger"
        >
          {{ $t("pages.workflow.defDisabled") }}
        </ElTag>
        <ElTag v-else size="small" type="info">
          {{ $t("pages.workflow.defDraft") }}
        </ElTag>
      </template>
    </ProPage>

    <!-- 新建定义弹窗：服务端强制落 DRAFT -->
    <ElDialog
      v-model="createOpen"
      :title="$t('pages.workflow.newDefinition')"
      width="480px"
      :close-on-click-modal="false"
    >
      <ElForm ref="createFormRef" :model="createForm" label-position="top" :rules="createRules">
        <ElFormItem :label="$t('pages.workflow.code')" prop="code">
          <ElInput v-model="createForm.code" placeholder="approval-demo" />
        </ElFormItem>
        <ElFormItem :label="$t('pages.workflow.colRemark')">
          <ElInput v-model="createForm.remark" :placeholder="$t('pages.workflow.remarkPlaceholder')" />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="createOpen = false">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="creating" @click="submitCreate">
          {{ $t("common.button.confirm") }}
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<script setup lang="ts">
/**
 * 流程定义管理（M3 ele 移植，react 同构）：ProPage 标准列表（ele 端定式，
 * vxe 引擎）+ 新建（DRAFT）+ 独立全屏 Studio 设计页（/workflow/designer）+ 发布（服务端
 * flow.ValidateDefinition 校验）/禁用。
 *
 * 定义不可变语义：ENABLED 后内容不可改，改动须新建版本（新建同名 code 自增
 * version）。平台全域视图（未选生效租户）禁用新建——tid=0 的定义无法被发起，
 * 属死数据（react 同口径门控）。
 *
 * 操作列：cellType:"tool"（icon+text 定式）——设计（pen-line，草稿）/
 * 发布（circle-check，草稿）/禁用（circle-pause，已启用）。
 */
import { computed, reactive, ref } from "vue";
import { useRouter } from "vue-router";

import { ElButton, ElDialog, ElForm, ElFormItem, ElInput, ElMessage, ElTag } from "element-plus";
import type { FormInstance } from "element-plus";

import { PaginationQuery } from "@go-wind/admin-core";
import { $t, useAppUserStore } from "@go-wind/admin-element";

import { apiClient } from "@/api/client";
import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import { getImpersonatedTenant } from "@/utils/tenant-impersonate";

// 代租户态读取一次即可：切换租户走整页重载
// 平台全域视图 = 无代租户 且 用户自身不属于任何租户（租户用户直登时
// 没有代租户记录，但 JWT 自带租户上下文，新建/提交按其租户生效）
const platformScope =
  getImpersonatedTenant() === null && !useAppUserStore().isTenantUser();

const router = useRouter();
const pageRef = ref();

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  rowKey: "id",
  table: {
    tableAttrs: { border: true, stripe: false },
    columns: [
      { prop: "code", label: $t("pages.workflow.colCode"), minWidth: 160, align: "left", headerAlign: "left" },
      { prop: "version", label: $t("pages.workflow.colVersion"), width: 90, align: "center", headerAlign: "center", formatter: (row: any) => (row.version ? `v${row.version}` : "—") },
      {
        prop: "definitionStatus",
        label: $t("pages.workflow.colStatusDef"),
        width: 110,
        align: "center",
        headerAlign: "center",
        slotName: "status",
      },
      { prop: "remark", label: $t("pages.workflow.colRemark"), minWidth: 200, align: "left", headerAlign: "left" },
      {
        prop: "createdAt",
        label: $t("pages.workflow.colCreatedAt"),
        minWidth: 160,
        align: "left",
        headerAlign: "left",
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm:ss",
      },
      {
        prop: "action",
        label: $t("pages.workflow.colAction"),
        fixed: "right",
        width: 200,
        cellType: "tool",
        buttons: [
          {
            name: "design",
            label: $t("pages.workflow.design"),
            icon: "lucide:pen-line",
            visible: (row: any) => row.definitionStatus === "DRAFT",
          },
          {
            name: "publish",
            label: $t("pages.workflow.publish"),
            icon: "lucide:circle-check",
            visible: (row: any) => row.definitionStatus === "DRAFT",
          },
          {
            name: "disable",
            label: $t("pages.workflow.disable"),
            icon: "lucide:circle-pause",
            attrs: { type: "danger" },
            visible: (row: any) => row.definitionStatus === "ENABLED",
          },
        ],
      },
    ],
    toolbar: [
      {
        name: "create",
        label: $t("pages.workflow.newDefinition"),
        icon: "lucide:plus",
        attrs: { type: "primary", disabled: platformScope },
      },
    ],
    defaultToolbar: ["refresh"],
    listAction: async (query: any) => {
      const res = await apiClient.workflowService.ListWorkflowDefinition({
        page: query.page || 1,
        pageSize: query.pageSize || 20,
        sorting: [],
      });
      return { items: res.items ?? [], total: Number(res.total ?? 0) };
    },
    pagination: true,
  },
}));

// ===================== 新建 =====================
const createOpen = ref(false);
const creating = ref(false);
const createFormRef = ref<FormInstance>();
const createForm = reactive({ code: "", remark: "" });
const createRules = {
  code: [{ required: true, message: $t("pages.workflow.codeRequired"), trigger: "blur" }],
};

function openCreate() {
  createForm.code = "";
  createForm.remark = "";
  createOpen.value = true;
}

async function submitCreate() {
  const valid = await createFormRef.value
    ?.validate()
    .then(
      () => true,
      () => false,
    );
  if (!valid) return;
  creating.value = true;
  try {
    await apiClient.workflowService.CreateWorkflowDefinition({
      data: {
        code: createForm.code,
        remark: createForm.remark || undefined,
        nodeConfig: "",
        formSchema: "[]",
      },
    });
    ElMessage.success($t("pages.workflow.created"));
    createOpen.value = false;
    pageRef.value?.refresh();
  } catch (err: any) {
    console.error("create workflow definition failed", err);
    ElMessage.error(err?.message || $t("pages.workflow.saveFailed"));
  } finally {
    creating.value = false;
  }
}

// ===================== 发布/禁用 =====================
async function toggleStatus(row: any, enable: boolean) {
  if (!row.id) return;
  try {
    await apiClient.workflowService.UpdateWorkflowDefinition({
      id: String(row.id),
      data: { definitionStatus: enable ? "ENABLED" : "DISABLED" },
      updateMask: "definitionStatus",
    });
    ElMessage.success($t(enable ? "pages.workflow.published" : "pages.workflow.disabled"));
    pageRef.value?.refresh();
  } catch (err: any) {
    console.error("toggle workflow definition status failed", err);
    ElMessage.error(err?.message || $t("pages.workflow.publishFailed"));
  }
}

// ===================== 操作分发 =====================
function handleOperate(data: { name: string; row: any }) {
  if (data.name === "design" && data.row?.id) {
    void router.push({ path: "/workflow/designer", query: { id: String(data.row.id) } });
  }
  if (data.name === "publish") toggleStatus(data.row, true);
  if (data.name === "disable") toggleStatus(data.row, false);
}

function handleToolbar(name: string) {
  if (name === "create") openCreate();
}
</script>
