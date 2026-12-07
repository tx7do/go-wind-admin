<template>
  <div>
    <div class="def-toolbar">
      <ElTooltip :content="$t('pages.workflow.platformScopeHint')" :disabled="!platformScope">
        <span>
          <ElButton type="primary" :disabled="platformScope" @click="openCreate">
            {{ $t("pages.workflow.newDefinition") }}
          </ElButton>
        </span>
      </ElTooltip>
    </div>
    <ElTable v-loading="loading" :data="rows" stripe>
      <ElTableColumn :label="$t('pages.workflow.colCode')" prop="code" min-width="160" />
      <ElTableColumn :label="$t('pages.workflow.colVersion')" width="90">
        <template #default="{ row }">{{ row.version ?? "—" }}</template>
      </ElTableColumn>
      <ElTableColumn :label="$t('pages.workflow.colStatusDef')" width="110">
        <template #default="{ row }">
          <ElTag v-if="row.definitionStatus === 'ENABLED'" type="success">{{ $t("pages.workflow.defEnabled") }}</ElTag>
          <ElTag v-else-if="row.definitionStatus === 'DISABLED'" type="danger">{{ $t("pages.workflow.defDisabled") }}</ElTag>
          <ElTag v-else>{{ $t("pages.workflow.defDraft") }}</ElTag>
        </template>
      </ElTableColumn>
      <ElTableColumn :label="$t('pages.workflow.colRemark')" prop="remark" min-width="220" />
      <ElTableColumn :label="$t('pages.workflow.colCreatedAt')" width="170">
        <template #default="{ row }">{{ formatWorkflowTime(row.createdAt) }}</template>
      </ElTableColumn>
      <ElTableColumn :label="$t('pages.workflow.colAction')" width="220">
        <template #default="{ row }">
          <ElButton v-if="row.definitionStatus === 'DRAFT'" size="small" @click="designerDef = row">
            {{ $t("pages.workflow.design") }}
          </ElButton>
          <ElButton v-if="row.definitionStatus === 'DRAFT'" size="small" type="success" @click="toggleStatus(row, true)">
            {{ $t("pages.workflow.publish") }}
          </ElButton>
          <ElButton v-if="row.definitionStatus === 'ENABLED'" size="small" type="danger" @click="toggleStatus(row, false)">
            {{ $t("pages.workflow.disable") }}
          </ElButton>
        </template>
      </ElTableColumn>
    </ElTable>
    <ElPagination
      v-model:current-page="page"
      v-model:page-size="pageSize"
      :total="total"
      layout="total, prev, pager, next"
      @current-change="load"
    />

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

    <!-- 设计器抽屉：仅 DRAFT 可编辑（组件随 designerDef 出现/销毁，bpmn-js 不常驻） -->
    <DesignerDrawer
      v-if="designerDef"
      :def="designerDef"
      @close="designerDef = undefined"
      @saved="onDesignerSaved"
    />
  </div>
</template>

<script setup lang="ts">
/**
 * 流程定义管理（M3 ele 移植，react 同构）：列表 + 新建（DRAFT）+ 设计器抽屉
 * （DRAFT 可编辑保存）+ 发布（服务端 flow.ValidateDefinition 校验）/禁用。
 *
 * 定义不可变语义：ENABLED 后内容不可改，改动须新建版本（新建同名 code 自增
 * version）。平台全域视图（未选生效租户）禁用新建——tid=0 的定义无法被发起，
 * 属死数据（react 同口径门控）。
 */
import { onMounted, reactive, ref } from "vue";
import {
  ElButton,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessage,
  ElPagination,
  ElTable,
  ElTableColumn,
  ElTag,
  ElTooltip,
} from "element-plus";
import type { FormInstance } from "element-plus";
import dayjs from "dayjs";
import { $t } from "@go-wind/admin-element";
import { CircleCheck, EditPen, VideoPause } from "@element-plus/icons-vue";
import { apiClient } from "@/api/client";
import { getImpersonatedTenant } from "@/utils/tenant-impersonate";
import type { workflowservicev1_WorkflowDefinition as WorkflowDefinition } from "@/api/generated/admin/service/v1";
import DesignerDrawer, { type DesignerDef } from "./designer-drawer.vue";

const formatWorkflowTime = (value?: string | null) =>
  value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "—";

// 代租户态读取一次即可：切换租户走整页重载
const platformScope = getImpersonatedTenant() === null;

const rows = ref<WorkflowDefinition[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const loading = ref(false);

async function load() {
  loading.value = true;
  try {
    const res = await apiClient.workflowService.ListWorkflowDefinition({
      page: page.value,
      pageSize: pageSize.value,
      sorting: [],
    });
    rows.value = res.items ?? [];
    total.value = Number(res.total ?? 0);
  } catch (err: any) {
    console.error("list workflow definitions failed", err);
    rows.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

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
    await load();
  } catch (err: any) {
    console.error("create workflow definition failed", err);
    ElMessage.error(err?.message || $t("pages.workflow.saveFailed"));
  } finally {
    creating.value = false;
  }
}

// ===================== 发布/禁用 =====================
async function toggleStatus(row: WorkflowDefinition, enable: boolean) {
  if (!row.id) return;
  try {
    await apiClient.workflowService.UpdateWorkflowDefinition({
      id: String(row.id),
      data: { definitionStatus: enable ? "ENABLED" : "DISABLED" },
      updateMask: "definitionStatus",
    });
    ElMessage.success($t(enable ? "pages.workflow.published" : "pages.workflow.disabled"));
    await load();
  } catch (err: any) {
    console.error("toggle workflow definition status failed", err);
    ElMessage.error(err?.message || $t("pages.workflow.publishFailed"));
  }
}

// ===================== 设计器 =====================
const designerDef = ref<DesignerDef>();

function onDesignerSaved() {
  designerDef.value = undefined;
  load();
}

onMounted(load);
</script>

<style scoped>
.def-toolbar {
  margin-bottom: 12px;
}
</style>
