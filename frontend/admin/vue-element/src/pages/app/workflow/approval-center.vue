<template>
  <div class="app-container h-full flex flex-1 flex-col gap-3">
    <ElAlert
      v-if="platformScope"
      type="warning"
      show-icon
      :closable="false"
      :title="$t('pages.workflow.platformScopeHint')"
    />

    <div class="approval-center-shell rounded-xl border border-slate-200 bg-white dark:border-white/[0.08] dark:bg-[#111827]">
      <div class="approval-center-topbar border-b border-slate-200 dark:border-white/[0.08]">
        <ElTabs v-model="activeTab" class="approval-center-tabs">
          <ElTabPane :label="$t('pages.workflow.tabPending')" name="PENDING" />
          <ElTabPane :label="$t('pages.workflow.tabDone')" name="DONE" />
          <ElTabPane :label="$t('pages.workflow.tabSubmitted')" name="SUBMITTED" />
          <ElTabPane :label="$t('pages.workflow.tabDefinitions')" name="DEFINITIONS" />
        </ElTabs>
        <ElTooltip :content="$t('pages.workflow.platformScopeHint')" :disabled="!platformScope">
          <span class="inline-flex shrink-0">
            <ElButton type="primary" :disabled="platformScope" @click="openApply">
              {{ $t("pages.workflow.submitApply") }}
            </ElButton>
          </span>
        </ElTooltip>
      </div>

      <div class="approval-center-body">
        <TaskListPane
          v-if="activeTab === 'PENDING'"
          ref="pendingRef"
          list-type="PENDING"
          @audit="openAudit"
          @detail="openDetail"
        />
        <TaskListPane
          v-else-if="activeTab === 'DONE'"
          ref="doneRef"
          list-type="DONE"
          @detail="openDetail"
        />
        <TaskListPane
          v-else-if="activeTab === 'SUBMITTED'"
          ref="submittedRef"
          list-type="SUBMITTED"
          @detail="openDetail"
        />
        <DefinitionsPane v-else />
      </div>
    </div>

    <!-- 审批弹窗 -->
    <ElDialog
      v-model="auditOpen"
      :title="`${$t('pages.workflow.auditTitle')} #${auditTaskId ?? ''}`"
      width="480px"
      :close-on-click-modal="false"
    >
      <ElForm label-position="top">
        <ElFormItem :label="$t('pages.workflow.comment')">
          <ElInput v-model="auditComment" type="textarea" :rows="3" />
        </ElFormItem>
        <ElFormItem :label="$t('pages.workflow.forwardTo')">
          <ElInputNumber v-model="forwardTo" :min="1" class="w-full" />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="auditOpen = false">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="success" @click="submitAudit('APPROVE')">{{ $t("pages.workflow.approve") }}</ElButton>
        <ElButton type="danger" @click="submitAudit('REJECT')">{{ $t("pages.workflow.reject") }}</ElButton>
        <ElButton @click="submitAudit('FORWARD')">{{ $t("pages.workflow.forward") }}</ElButton>
        <ElButton @click="submitAudit('ADD_APPROVER')">{{ $t("pages.workflow.addApprover") }}</ElButton>
      </template>
    </ElDialog>

    <!-- 提交申请弹窗 -->
    <ElDialog
      v-model="applyOpen"
      :title="$t('pages.workflow.submitTitle')"
      width="480px"
      :close-on-click-modal="false"
    >
      <ElForm ref="applyFormRef" :model="applyForm" label-position="top" :rules="applyRules">
        <ElFormItem :label="$t('pages.workflow.code')" prop="code">
          <ElInput v-model="applyForm.code" placeholder="approval-demo" />
        </ElFormItem>
        <ElFormItem :label="$t('pages.workflow.version')">
          <ElInputNumber v-model="applyForm.version" :min="1" class="w-full" />
        </ElFormItem>
        <ElFormItem :label="$t('pages.workflow.formData')" prop="formData">
          <ElInput v-model="applyForm.formData" type="textarea" :rows="6" placeholder='{"days": 1, "reason": "..."}' />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="applyOpen = false">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="applyLoading" @click="submitApply">
          {{ $t("pages.workflow.submit") }}
        </ElButton>
      </template>
    </ElDialog>

    <!-- 任务详情抽屉：待办行 taskId（任务本体）/其余行 instanceId（实例视图） -->
    <ElDrawer
      v-model="detailOpen"
      :title="`${$t('pages.workflow.detailTitle')} #${detailTaskId ?? detailInstanceId ?? ''}`"
      size="520px"
    >
      <div v-if="detailFailed">{{ $t("pages.workflow.detailFailed") }}</div>
      <template v-else-if="detail">
        <p v-if="detail.task" style="margin-top: 0">
          {{ $t("pages.workflow.colTaskId") }}: #{{ detail.task.id }} &nbsp;
          {{ $t("pages.workflow.assignee") }}: #{{ detail.task.assigneeUserId ?? "—" }}
        </p>
        <p v-else style="margin-top: 0">
          {{ $t("pages.workflow.colInstanceId") }}: #{{ detailInstanceId }}
        </p>
        <h4>{{ $t("pages.workflow.detailForm") }}</h4>
        <pre class="detail-form">{{ detail.formData || "—" }}</pre>
        <h4>{{ $t("pages.workflow.detailLogs") }}</h4>
        <ElTimeline>
          <ElTimelineItem
            v-for="log in detail.logs"
            :key="log.id"
            :timestamp="formatWorkflowTime(log.createdAt)"
          >
            #{{ log.id }} {{ log.logAction ?? "" }} {{ log.comment ?? "" }}
          </ElTimelineItem>
        </ElTimeline>
      </template>
    </ElDrawer>
  </div>
</template>

<script setup lang="ts">
/**
 * 审批中心（go-wind-flow 引擎集成，react 先行同构移植）：待办/已办/我的申请 +
 * 流程定义四 tab；审批弹窗（通过/驳回/转办/加签）+ 提交申请 + 详情抽屉。
 * 后端 13 RPC BFF 见 docs/workflow_module_design.md §7。
 */
import { ref } from "vue";
import {
  ElAlert,
  ElButton,
  ElDialog,
  ElDrawer,
  ElForm,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElMessage,
  ElTabPane,
  ElTabs,
  ElTimeline,
  ElTimelineItem,
  ElTooltip,
} from "element-plus";
import type { FormInstance } from "element-plus";
import dayjs from "dayjs";
import { apiClient } from "@/api/client";
import { $t, useAppUserStore } from "@go-wind/admin-element";
import { getImpersonatedTenant } from "@/utils/tenant-impersonate";
import TaskListPane from "./task-list-pane.vue";
import DefinitionsPane from "./definitions-pane.vue";

const formatWorkflowTime = (value?: string | null) =>
  value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "—";

// 平台全域视图（未选生效租户）发起审批被后端 fail-closed 拒绝（tid=0 解析
// 不到定义）——按钮前置禁用。切租户走整页重载，读一次即可。
// 平台全域视图 = 无代租户 且 用户自身不属于任何租户（租户用户直登时
// 没有代租户记录，但 JWT 自带租户上下文，新建/提交按其租户生效）
const platformScope =
  getImpersonatedTenant() === null && !useAppUserStore().isTenantUser();

type AuditAction = "APPROVE" | "REJECT" | "FORWARD" | "ADD_APPROVER";

const activeTab = ref("PENDING");
const pendingRef = ref<InstanceType<typeof TaskListPane>>();
const doneRef = ref<InstanceType<typeof TaskListPane>>();
const submittedRef = ref<InstanceType<typeof TaskListPane>>();

// ===================== 审批弹窗 =====================
const auditOpen = ref(false);
const auditTaskId = ref<number>();
const auditComment = ref("");
const forwardTo = ref<number>();

function openAudit(taskId: number) {
  auditTaskId.value = taskId;
  auditComment.value = "";
  forwardTo.value = undefined;
  auditOpen.value = true;
}

async function submitAudit(action: AuditAction) {
  if (auditTaskId.value === undefined) return;
  try {
    await apiClient.workflowService.AuditTask({
      taskId: String(auditTaskId.value),
      action,
      comment: auditComment.value ?? "",
      // uint32 非可选字段：不用时传 0（引擎按 0 忽略）
      forwardTo: forwardTo.value ? Number(forwardTo.value) : 0,
      additionalApprover: 0,
    });
    ElMessage.success($t("pages.workflow.auditDone"));
    auditOpen.value = false;
    reloadActive();
  } catch (err: any) {
    // 原始错误必须留在控制台：提示只有归一化文案
    console.error("workflow audit failed", err);
    ElMessage.error(err?.message || $t("pages.workflow.auditFailed"));
  }
}

function reloadActive() {
  if (activeTab.value === "PENDING") pendingRef.value?.refresh();
  if (activeTab.value === "DONE") doneRef.value?.refresh();
  if (activeTab.value === "SUBMITTED") submittedRef.value?.refresh();
}

// ===================== 提交申请弹窗 =====================
const applyOpen = ref(false);
const applyLoading = ref(false);
const applyFormRef = ref<FormInstance>();
const applyForm = reactive({
  code: "",
  version: undefined as number | undefined,
  formData: '{"days": 1}',
});
const applyRules = {
  code: [{ required: true, message: $t("pages.workflow.codeRequired"), trigger: "blur" }],
  formData: [{ required: true, message: $t("pages.workflow.formRequired"), trigger: "blur" }],
};

function openApply() {
  applyForm.code = "";
  applyForm.version = undefined;
  applyForm.formData = '{"days": 1}';
  applyOpen.value = true;
}

async function submitApply() {
  const valid = await applyFormRef.value
    ?.validate()
    .then(
      () => true,
      () => false
    );
  if (!valid) return;
  applyLoading.value = true;
  try {
    await apiClient.workflowService.SubmitApply({
      code: applyForm.code,
      version: applyForm.version,
      formData: applyForm.formData ?? "{}",
    });
    ElMessage.success($t("pages.workflow.submitted"));
    applyOpen.value = false;
    activeTab.value = "SUBMITTED";
    submittedRef.value?.refresh();
  } catch (err: any) {
    console.error("workflow submit apply failed", err);
    ElMessage.error(err?.message || $t("pages.workflow.submitFailed"));
  } finally {
    applyLoading.value = false;
  }
}

// ===================== 详情抽屉 =====================
const detailOpen = ref(false);
const detailTaskId = ref<number>();
const detailInstanceId = ref<number>();
const detail = ref<Awaited<ReturnType<typeof apiClient.workflowService.GetTask>> | undefined>(undefined);
const detailFailed = ref(false);

/**
 * 详情双视图（react 同构）：待办行带 taskId → 待办人视图（任务本体）；
 * 已办/我的申请行只有 instanceId → 实例视图（发起人/参与者，task 为空）。
 */
async function openDetail(taskId: number | undefined, instanceId: number) {
  detailTaskId.value = taskId;
  detailInstanceId.value = instanceId;
  detail.value = undefined;
  detailFailed.value = false;
  detailOpen.value = true;
  try {
    detail.value = taskId
      ? await apiClient.workflowService.GetTask({ id: String(taskId) })
      : await apiClient.workflowService.GetTask({ instance_id: String(instanceId) });
  } catch (err: any) {
    // 原始错误必须留在控制台：抽屉内只有归一化文案
    console.error("load workflow task detail failed", err);
    detailFailed.value = true;
  }
}
</script>

<style scoped>
.approval-center-shell {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.approval-center-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 0 20px;
  flex-shrink: 0;
}

.approval-center-tabs {
  flex: 1;
  min-width: 0;
}

.approval-center-tabs :deep(.el-tabs__header) {
  margin: 0;
  border-bottom: none;
}

.approval-center-tabs :deep(.el-tabs__nav-wrap::after) {
  display: none;
}

.approval-center-tabs :deep(.el-tabs__item:focus-visible) {
  outline: none;
  box-shadow: none;
}

.approval-center-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.detail-form {
  white-space: pre-wrap;
  word-break: break-all;
  background: var(--el-fill-color-light);
  padding: 12px;
  border-radius: 8px;
}
</style>
