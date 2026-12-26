<template>
  <Page auto-content-height>
    <div class="flex h-full flex-col gap-3">
      <a-alert
        v-if="platformScope"
        type="warning"
        show-icon
        :message="$t('page.workflow.platformScopeHint')"
      />

      <div class="approval-center-shell">
        <a-tabs v-model:active-key="activeTab" class="approval-center">
      <a-tab-pane :tab="$t('page.workflow.tabPending')" key="PENDING" lazy>
        <TaskListPane ref="pendingRef" list-type="PENDING" @audit="openAudit" @detail="openDetail" />
      </a-tab-pane>
      <a-tab-pane :tab="$t('page.workflow.tabDone')" key="DONE" lazy>
        <TaskListPane ref="doneRef" list-type="DONE" @detail="openDetail" />
      </a-tab-pane>
      <a-tab-pane :tab="$t('page.workflow.tabSubmitted')" key="SUBMITTED" lazy>
        <TaskListPane ref="submittedRef" list-type="SUBMITTED" @detail="openDetail" />
      </a-tab-pane>
      <a-tab-pane :tab="$t('page.workflow.tabDefinitions')" key="DEFINITIONS" lazy>
        <DefinitionsPane />
      </a-tab-pane>

      <template #rightExtra>
        <a-tooltip :title="platformScope ? $t('page.workflow.platformScopeHint') : ''">
          <a-button type="primary" :disabled="platformScope" @click="openApply">
            {{ $t('page.workflow.submitApply') }}
          </a-button>
        </a-tooltip>
          </template>
        </a-tabs>
      </div>
    </div>

    <!-- 审批弹窗 -->
    <a-modal v-model:open="auditOpen" :title="`${$t('page.workflow.auditTitle')} #${auditTaskId ?? ''}`" width="480px">
      <a-form layout="vertical">
        <a-form-item :label="$t('page.workflow.comment')">
          <a-textarea v-model:value="auditComment" :rows="3" />
        </a-form-item>
        <a-form-item :label="$t('page.workflow.forwardTo')">
          <a-input-number v-model:value="forwardTo" :min="1" class="w-full" />
        </a-form-item>
      </a-form>
      <template #footer>
        <a-space>
          <a-button @click="auditOpen = false">{{ $t('common.back') }}</a-button>
          <a-button type="primary" @click="submitAudit('APPROVE')">{{ $t('page.workflow.approve') }}</a-button>
          <a-button danger @click="submitAudit('REJECT')">{{ $t('page.workflow.reject') }}</a-button>
          <a-button @click="submitAudit('FORWARD')">{{ $t('page.workflow.forward') }}</a-button>
          <a-button @click="submitAudit('ADD_APPROVER')">{{ $t('page.workflow.addApprover') }}</a-button>
        </a-space>
      </template>
    </a-modal>

    <!-- 提交申请弹窗 -->
    <a-modal v-model:open="applyOpen" :title="$t('page.workflow.submitTitle')" width="480px">
      <a-form layout="vertical">
        <a-form-item :label="$t('page.workflow.code')" required>
          <a-input v-model:value="applyForm.code" placeholder="approval-demo" />
        </a-form-item>
        <a-form-item :label="$t('page.workflow.version')">
          <a-input-number v-model:value="applyForm.version" :min="1" class="w-full" />
        </a-form-item>
        <a-form-item :label="$t('page.workflow.formData')" required>
          <a-textarea v-model:value="applyForm.formData" :rows="6" placeholder='{"days": 1, "reason": "..."}' />
        </a-form-item>
      </a-form>
      <template #footer>
        <a-button @click="applyOpen = false">{{ $t('common.back') }}</a-button>
        <a-button type="primary" :loading="applyLoading" @click="submitApply">
          {{ $t('page.workflow.submit') }}
        </a-button>
      </template>
    </a-modal>

    <!-- 任务详情抽屉：任务 + 审批历史 + 申请表单（GetTask） -->
    <a-drawer
      v-model:open="detailOpen"
      :title="`${$t('page.workflow.detailTitle')} #${detailTaskId ?? detailInstanceId ?? ''}`"
      width="520"
    >
      <div v-if="detailFailed">{{ $t('page.workflow.detailFailed') }}</div>
      <template v-else-if="detail">
        <p v-if="detail.task" style="margin-top: 0">
          {{ $t('page.workflow.colTaskId') }}: #{{ detail.task.id }} &nbsp;
          {{ $t('page.workflow.assignee') }}: #{{ detail.task?.assigneeUserId ?? '—' }}
        </p>
        <p v-else style="margin-top: 0">
          {{ $t('page.workflow.colInstanceId') }}: #{{ detailInstanceId }}
        </p>
        <h4>{{ $t('page.workflow.detailForm') }}</h4>
        <pre class="detail-form">{{ detail.formData || '—' }}</pre>
        <h4>{{ $t('page.workflow.detailLogs') }}</h4>
        <a-timeline>
          <a-timeline-item
            v-for="log in detail.logs"
            :key="log.id"
            :label="formatWorkflowTime(log.createdAt)"
          >
            #{{ log.id }} {{ log.logAction ?? '' }} {{ log.comment ?? '' }}
          </a-timeline-item>
        </a-timeline>
      </template>
    </a-drawer>
  </Page>
</template>

<script setup lang="ts">
/**
 * 审批中心（go-wind-flow 引擎集成，react/ele 同构移植）：待办/已办/我的申请 +
 * 流程定义四 tab；审批弹窗（通过/驳回/转办/加签）+ 提交申请 + 详情抽屉。
 * 后端 13 RPC BFF 见 docs/workflow_module_design.md §7。
 */
import { reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';

import {
  Alert as AAlert,
  Tooltip as ATooltip,
  message,
} from 'ant-design-vue';
import dayjs from 'dayjs';

import { apiClient } from '#/api/client';
import { $t } from '#/locales';
import { getImpersonatedTenant } from '#/utils/tenant-impersonate';
import DefinitionsPane from './definitions-pane.vue';
import TaskListPane from './task-list-pane.vue';

const formatWorkflowTime = (value?: string | null) =>
  value ? dayjs(String(value)).format('YYYY-MM-DD HH:mm:ss') : '—';

// 平台全域视图（未选生效租户）发起审批被后端 fail-closed 拒绝（tid=0 解析
// 不到定义）——按钮前置禁用。切租户走整页重载，读一次即可。
const platformScope = getImpersonatedTenant() === null;

type AuditAction = 'APPROVE' | 'REJECT' | 'FORWARD' | 'ADD_APPROVER';

const activeTab = ref('PENDING');
const pendingRef = ref<InstanceType<typeof TaskListPane>>();
const doneRef = ref<InstanceType<typeof TaskListPane>>();
const submittedRef = ref<InstanceType<typeof TaskListPane>>();

// ===================== 审批弹窗 =====================
const auditOpen = ref(false);
const auditTaskId = ref<number>();
const auditComment = ref('');
const forwardTo = ref<number>();

function openAudit(taskId: number) {
  auditTaskId.value = taskId;
  auditComment.value = '';
  forwardTo.value = undefined;
  auditOpen.value = true;
}

async function submitAudit(action: AuditAction) {
  if (auditTaskId.value === undefined) return;
  try {
    await apiClient.workflowService.AuditTask({
      taskId: String(auditTaskId.value),
      action,
      comment: auditComment.value ?? '',
      // uint32 非可选字段：不用时传 0（引擎按 0 忽略）
      forwardTo: forwardTo.value ? Number(forwardTo.value) : 0,
      additionalApprover: 0,
    });
    message.success($t('page.workflow.auditDone'));
    auditOpen.value = false;
    reloadActive();
  } catch (err: any) {
    // 原始错误必须留在控制台：提示只有归一化文案
    console.error('workflow audit failed', err);
    message.error(err?.message || $t('page.workflow.auditFailed'));
  }
}

function reloadActive() {
  if (activeTab.value === 'PENDING') pendingRef.value?.load();
  if (activeTab.value === 'DONE') doneRef.value?.load();
  if (activeTab.value === 'SUBMITTED') submittedRef.value?.load();
}

// ===================== 提交申请弹窗 =====================
const applyOpen = ref(false);
const applyLoading = ref(false);
const applyForm = reactive({
  code: '',
  version: undefined as number | undefined,
  formData: '{"days": 1}',
});

function openApply() {
  applyForm.code = '';
  applyForm.version = undefined;
  applyForm.formData = '{"days": 1}';
  applyOpen.value = true;
}

async function submitApply() {
  if (!applyForm.code || !applyForm.formData) {
    message.warning($t('page.workflow.codeRequired'));
    return;
  }
  applyLoading.value = true;
  try {
    await apiClient.workflowService.SubmitApply({
      code: applyForm.code,
      version: applyForm.version,
      formData: applyForm.formData ?? '{}',
    });
    message.success($t('page.workflow.submitted'));
    applyOpen.value = false;
    activeTab.value = 'SUBMITTED';
    submittedRef.value?.load();
  } catch (err: any) {
    console.error('workflow submit apply failed', err);
    message.error(err?.message || $t('page.workflow.submitFailed'));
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
 * 详情双视图（react/ele 同构）：待办行带 taskId → 待办人视图（任务本体）；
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
    console.error('load workflow task detail failed', err);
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
  border-radius: 12px;
  background: hsl(var(--card));
  border: 1px solid hsl(var(--border));
}

.approval-center {
  height: 100%;
  /* 列表撑满高度链：tabs 弹性列，内容区吃满，pane 满高（pane 内 Grid height auto） */
  display: flex;
  flex-direction: column;
}

.approval-center :deep(.ant-tabs-nav) {
  margin: 0;
  padding: 0 20px;
  border-bottom: 1px solid hsl(var(--border));
}

.approval-center :deep(.ant-tabs-nav::before) {
  display: none;
}

.approval-center :deep(.ant-tabs-content-holder) {
  flex: 1;
  min-height: 0;
}

.approval-center :deep(.ant-tabs-content) {
  height: 100%;
}

.approval-center :deep(.ant-tabs-tabpane) {
  height: 100%;
}

.detail-form {
  white-space: pre-wrap;
  word-break: break-all;
  background: hsl(var(--accent));
  padding: 12px;
  border-radius: 8px;
}
</style>
