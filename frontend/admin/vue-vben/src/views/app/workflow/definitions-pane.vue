<template>
  <div>
    <div class="def-toolbar">
      <a-tooltip :title="platformScope ? $t('page.workflow.platformScopeHint') : ''">
        <a-button type="primary" :disabled="platformScope" @click="openCreate">
          {{ $t('page.workflow.newDefinition') }}
        </a-button>
      </a-tooltip>
    </div>
    <a-spin :spinning="loading">
      <a-table
        :columns="columns"
        :data-source="rows"
        :pagination="{
          current: page,
          pageSize,
          total,
          showSizeChanger: false,
          onChange: (p: number) => ((page = p), load()),
        }"
        row-key="id"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'version'">
            {{ record.version ?? '—' }}
          </template>
          <template v-else-if="column.dataIndex === 'definitionStatus'">
            <a-tag v-if="record.definitionStatus === 'ENABLED'" color="green">
              {{ $t('page.workflow.defEnabled') }}
            </a-tag>
            <a-tag v-else-if="record.definitionStatus === 'DISABLED'" color="red">
              {{ $t('page.workflow.defDisabled') }}
            </a-tag>
            <a-tag v-else>{{ $t('page.workflow.defDraft') }}</a-tag>
          </template>
          <template v-else-if="column.dataIndex === 'createdAt'">
            {{ formatWorkflowTime(record.createdAt) }}
          </template>
          <template v-else-if="column.dataIndex === 'actions'">
            <a-space>
              <a-button
                v-if="record.definitionStatus === 'DRAFT'"
                size="small"
                @click="designerDef = record"
              >
                <template #icon><LucideFilePenLine /></template>
                {{ $t('page.workflow.design') }}
              </a-button>
              <a-button
                v-if="record.definitionStatus === 'DRAFT'"
                size="small"
                @click="toggleStatus(record, true)"
              >
                <template #icon><LucideCheck /></template>
                {{ $t('page.workflow.publish') }}
              </a-button>
              <a-button
                v-if="record.definitionStatus === 'ENABLED'"
                size="small"
                danger
                @click="toggleStatus(record, false)"
              >
                <template #icon><LucidePause /></template>
                {{ $t('page.workflow.disable') }}
              </a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-spin>

    <!-- 新建定义弹窗：服务端强制落 DRAFT -->
    <a-modal
      v-model:open="createOpen"
      :title="$t('page.workflow.newDefinition')"
      :confirm-loading="creating"
      @ok="submitCreate"
    >
      <a-form ref="createFormRef" :model="createForm" layout="vertical">
        <a-form-item :label="$t('page.workflow.code')" name="code" required>
          <a-input v-model:value="createForm.code" placeholder="approval-demo" />
        </a-form-item>
        <a-form-item :label="$t('page.workflow.colRemark')" name="remark">
          <a-input v-model:value="createForm.remark" :placeholder="$t('page.workflow.remarkPlaceholder')" />
        </a-form-item>
      </a-form>
    </a-modal>

    <!-- 设计器抽屉：仅 DRAFT 可编辑（组件随 designerDef 出现/销毁） -->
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
 * 流程定义管理（M3 vben 移植，react/ele 同构）：列表 + 新建（DRAFT）+
 * 设计器抽屉（DRAFT 可编辑保存）+ 发布（服务端 flow.ValidateDefinition
 * 校验）/禁用。
 *
 * 定义不可变语义：ENABLED 后内容不可改，改动须新建版本。平台全域视图
 * （未选生效租户）禁用新建——tid=0 的定义无法被发起，属死数据。
 */
import { computed, onMounted, reactive, ref } from 'vue';

import dayjs from 'dayjs';
import { LucideCheck, LucideFilePenLine, LucidePause } from '@vben/icons';
import {
  Button as AButton,
  Form as AForm,
  FormItem as AFormItem,
  Input as AInput,
  Modal as AModal,
  Space as ASpace,
  Spin as ASpin,
  Table as ATable,
  Tag as ATag,
  Tooltip as ATooltip,
  message,
} from 'ant-design-vue';

import { apiClient } from '#/api/client';
import { $t } from '#/locales';
import { getImpersonatedTenant } from '#/utils/tenant-impersonate';
import type { workflowservicev1_WorkflowDefinition as WorkflowDefinition } from '#/api/generated/admin/service/v1';
import DesignerDrawer, { type DesignerDef } from './designer-drawer.vue';

const formatWorkflowTime = (value?: string | null) =>
  value ? dayjs(String(value)).format('YYYY-MM-DD HH:mm:ss') : '—';

// 代租户态读取一次即可：切换租户走整页重载
const platformScope = getImpersonatedTenant() === null;

const columns = computed(() => [
  { title: $t('page.workflow.colCode'), dataIndex: 'code', width: 170 },
  { title: $t('page.workflow.colVersion'), dataIndex: 'version', width: 90 },
  { title: $t('page.workflow.colStatusDef'), dataIndex: 'definitionStatus', width: 110 },
  { title: $t('page.workflow.colRemark'), dataIndex: 'remark' },
  { title: $t('page.workflow.colCreatedAt'), dataIndex: 'createdAt', width: 170 },
  { title: $t('page.workflow.colAction'), dataIndex: 'actions', width: 220 },
]);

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
    console.error('list workflow definitions failed', err);
    rows.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

// ===================== 新建 =====================
const createOpen = ref(false);
const creating = ref(false);
const createFormRef = ref();
const createForm = reactive({ code: '', remark: '' });

function openCreate() {
  createForm.code = '';
  createForm.remark = '';
  createOpen.value = true;
}

async function submitCreate() {
  try {
    await createFormRef.value?.validate();
  } catch {
    return; // 校验失败：antdv 已在表单上标错
  }
  creating.value = true;
  try {
    await apiClient.workflowService.CreateWorkflowDefinition({
      data: {
        code: createForm.code,
        remark: createForm.remark || undefined,
        nodeConfig: '',
        formSchema: '[]',
      },
    });
    message.success($t('page.workflow.created'));
    createOpen.value = false;
    await load();
  } catch (err: any) {
    console.error('create workflow definition failed', err);
    message.error(err?.message || $t('page.workflow.saveFailed'));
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
      data: { definitionStatus: enable ? 'ENABLED' : 'DISABLED' },
      updateMask: 'definitionStatus',
    });
    message.success($t(enable ? 'page.workflow.published' : 'page.workflow.disabled'));
    await load();
  } catch (err: any) {
    console.error('toggle workflow definition status failed', err);
    message.error(err?.message || $t('page.workflow.publishFailed'));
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
