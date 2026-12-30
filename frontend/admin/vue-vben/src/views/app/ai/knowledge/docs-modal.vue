<script lang="ts" setup>
import { ref, watch } from 'vue';

import { $t } from '@vben/locales';
import { LucideTrash2 } from '@vben/icons';

import { Button, Empty, Input, message, Modal, Popconfirm, Table, Tag } from 'ant-design-vue';

import { deleteAiDoc, fetchListAiDocs, uploadAiDoc } from '#/api';
import type {
  aiservicev1_AiDoc as AiDoc,
  aiservicev1_AiKnowledgeBase as AiKnowledgeBase,
} from '#/api/generated/admin/service/v1';

const props = defineProps<{ visible: boolean; base?: AiKnowledgeBase }>();
const emit = defineEmits<{ 'update:visible': [value: boolean] }>();

const docs = ref<AiDoc[]>([]);
const loading = ref(false);
const uploading = ref(false);
const docName = ref('');
const docContent = ref('');

function loadDocs() {
  if (!props.base?.id) return;
  loading.value = true;
  fetchListAiDocs(props.base.id)
    .then((res) => {
      docs.value = (res.items || []) as AiDoc[];
    })
    .catch((error) => {
      console.error('fetch ai docs failed:', error);
      message.error(error instanceof Error ? error.message : $t('page.aiKnowledge.fetchFailed'));
    })
    .finally(() => {
      loading.value = false;
    });
}

function resetForm() {
  docName.value = '';
  docContent.value = '';
}

watch(
  () => props.visible,
  (v) => {
    if (v) loadDocs();
  },
);

const columns = [
  { title: $t('page.aiKnowledge.docName'), dataIndex: 'name', ellipsis: true },
  { title: $t('page.aiKnowledge.docStatus'), dataIndex: 'status', width: 96 },
  {
    title: $t('page.aiKnowledge.docChunks'),
    dataIndex: 'chunkCount',
    width: 84,
    align: 'right' as const,
  },
  {
    title: $t('page.aiKnowledge.action'),
    dataIndex: 'action',
    width: 72,
    align: 'center' as const,
  },
];

function docStatusColor(status?: string): string {
  if (status === 'READY') return 'success';
  if (status === 'PENDING' || status === 'INDEXING') return 'processing';
  return 'error';
}

function docStatusLabel(status?: string): string {
  const key = status || 'FAILED';
  const mapKey = `page.aiKnowledge.docStatusMap.${key}`;
  const translated = $t(mapKey);
  return translated === mapKey ? key : translated;
}

async function handleUpload() {
  if (!props.base?.id || !docName.value.trim() || !docContent.value.trim()) return;
  uploading.value = true;
  try {
    const res = await uploadAiDoc(props.base.id, docName.value.trim(), docContent.value);
    message.success($t('page.aiKnowledge.uploadSuccess', { chunks: res.chunkCount ?? 0 }));
    resetForm();
    loadDocs();
  } catch (error) {
    console.error('upload ai doc failed:', error);
    message.error(error instanceof Error ? error.message : $t('page.aiKnowledge.uploadFailed'));
  } finally {
    uploading.value = false;
  }
}

async function handleDelete(row: AiDoc) {
  if (!props.base?.id) return;
  try {
    await deleteAiDoc(props.base.id, row.id!);
    message.success($t('ui.notification.delete_success'));
    loadDocs();
  } catch (error) {
    console.error('delete ai doc failed:', error);
    message.error(error instanceof Error ? error.message : $t('page.aiKnowledge.deleteFailed'));
  }
}
</script>

<template>
  <Modal
    :footer="null"
    :open="visible"
    :title="`${$t('page.aiKnowledge.docs')}：${base?.name || ''}`"
    :width="720"
    @cancel="emit('update:visible', false)"
    @close="resetForm"
  >
    <!-- 上传区：冷海蓝卡片，纯文本直接入库（切片 → 向量化） -->
    <div class="mb-4 flex flex-col gap-2.5 rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
      <Input
        v-model:value="docName"
        :maxlength="100"
        :placeholder="$t('page.aiKnowledge.docName')"
        allow-clear
      />
      <Input.TextArea
        v-model:value="docContent"
        :auto-size="{ minRows: 4, maxRows: 8 }"
        :maxlength="50000"
        :placeholder="$t('page.aiKnowledge.docContentPlaceholder')"
        show-count
        style="resize: none"
      />
      <div class="mt-1 flex flex-wrap items-center gap-2">
        <Button
          :disabled="!docName.trim() || !docContent.trim()"
          :loading="uploading"
          type="primary"
          @click="handleUpload"
        >
          {{ $t('page.aiKnowledge.upload') }}
        </Button>
      </div>
    </div>

    <!-- 文档列表卡片 -->
    <div class="overflow-hidden rounded-lg border border-slate-200 dark:border-[#243247]">
      <div class="flex items-center justify-between border-b border-slate-200 bg-slate-50/70 px-3.5 py-2 text-xs font-medium text-slate-600 dark:border-[#243247] dark:bg-[#0f172a]/70 dark:text-slate-300">
        <span>{{ $t('page.aiKnowledge.docs') }}</span>
        <span class="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] tabular-nums text-slate-500 dark:text-slate-400">
          {{ docs.length }}
        </span>
      </div>
      <Table
        :columns="columns"
        :data-source="docs"
        :loading="loading"
        :pagination="false"
        :scroll="{ y: 280 }"
        row-key="id"
        size="small"
      >
        <template #emptyText>
          <Empty :description="$t('page.aiKnowledge.noDocs')" :image="Empty.PRESENTED_IMAGE_SIMPLE" />
        </template>
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'status'">
            <Tag :color="docStatusColor(record.status)" class="m-0">
              {{ docStatusLabel(record.status) }}
            </Tag>
          </template>
          <template v-else-if="column.dataIndex === 'chunkCount'">
            <span class="font-mono text-xs tabular-nums">{{ record.chunkCount ?? 0 }}</span>
          </template>
          <template v-else-if="column.dataIndex === 'action'">
            <Popconfirm
              :title="$t('page.aiKnowledge.deleteDocConfirm')"
              @confirm="handleDelete(record)"
            >
              <Button danger size="small" type="link">
                <LucideTrash2 />
              </Button>
            </Popconfirm>
          </template>
        </template>
      </Table>
    </div>
  </Modal>
</template>
