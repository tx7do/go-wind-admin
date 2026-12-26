<template>
  <div
    ref="rootRef"
    class="bi-studio"
    :class="{
      'bi-studio--left-collapsed': leftCollapsed,
      'bi-studio--right-collapsed': rightCollapsed,
    }"
  >
    <!-- 单行 Studio 顶栏（释放纵向画布空间） -->
    <div class="bi-studio__topbar">
      <div class="bi-studio__topbar-left">
        <VbenTooltip side="bottom">
          <template #trigger>
            <VbenIconButton @click="router.push('/bi/manage')">
              <svg class="text-foreground size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="m12 19-7-7 7-7" />
                <path d="M19 12H5" />
              </svg>
            </VbenIconButton>
          </template>
          {{ $t('page.bi.backToManage') }}
        </VbenTooltip>
        <span class="bi-studio__topbar-divider" />

        <template v-if="realDashboardId || isCreateMode">
          <a-input
            v-model:value="meta.name"
            :placeholder="$t('page.bi.namePlaceholder')"
            :bordered="false"
            class="bi-studio__title-input"
          />
          <APopover
            v-model:open="settingsOpen"
            trigger="click"
            placement="bottomLeft"
            :title="$t('page.bi.settings')"
          >
            <template #content>
              <div style="width: 280px">
                <a-form layout="vertical" size="small">
                  <a-form-item :label="$t('page.bi.code')" required>
                    <a-input
                      v-model:value="meta.code"
                      :placeholder="$t('page.bi.codePlaceholder')"
                    />
                  </a-form-item>
                  <a-form-item :label="$t('page.bi.remark')">
                    <a-textarea v-model:value="meta.remark" :rows="2" />
                  </a-form-item>
                  <div class="flex items-center justify-between pt-1">
                    <div class="flex items-center gap-2">
                      <span class="text-xs text-muted-foreground">
                        {{ $t('page.bi.isEnabled') }}
                      </span>
                      <a-switch v-model:checked="meta.isEnabled" size="small" />
                    </div>
                    <div class="flex items-center gap-2">
                      <span class="text-xs text-muted-foreground">
                        {{ $t('page.bi.isPublic') }}
                      </span>
                      <a-switch v-model:checked="meta.isPublic" size="small" />
                    </div>
                  </div>
                </a-form>
              </div>
            </template>
            <VbenTooltip side="bottom">
              <template #trigger>
                <VbenIconButton>
                  <svg class="text-foreground size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" />
                    <circle cx="12" cy="12" r="3" />
                  </svg>
                </VbenIconButton>
              </template>
              {{ $t('page.bi.settings') }}
            </VbenTooltip>
          </APopover>
        </template>
        <span v-else class="bi-studio__draft-title">
          {{ $t('page.bi.localDraft') }}
        </span>

        <span
          v-if="realDashboardId && saveStatus !== 'idle'"
          class="bi-studio__status"
          :class="`is-${saveStatus}`"
        >
          <span class="bi-studio__status-dot" />
          {{ statusText }}
        </span>
        <span v-if="isCreateMode" class="bi-studio__status is-unsaved">
          <span class="bi-studio__status-dot" />
          {{ $t('page.bi.unsavedDraft') }}
        </span>
      </div>

      <div class="bi-studio__topbar-right">
        <VbenTooltip side="bottom">
          <template #trigger>
            <VbenIconButton
              :class="{ 'bg-accent': leftCollapsed }"
              @click="leftCollapsed = !leftCollapsed"
            >
              <svg class="text-foreground size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <rect width="18" height="18" x="3" y="3" rx="2" />
                <path d="M9 3v18" />
              </svg>
            </VbenIconButton>
          </template>
          {{ $t('page.bi.toggleLeftPanel') }}
        </VbenTooltip>
        <VbenTooltip side="bottom">
          <template #trigger>
            <VbenIconButton
              :class="{ 'bg-accent': rightCollapsed }"
              @click="rightCollapsed = !rightCollapsed"
            >
              <svg class="text-foreground size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <rect width="18" height="18" x="3" y="3" rx="2" />
                <path d="M15 3v18" />
              </svg>
            </VbenIconButton>
          </template>
          {{ $t('page.bi.toggleRightPanel') }}
        </VbenTooltip>
        <span class="bi-studio__topbar-divider" />

        <template v-if="realDashboardId">
          <VbenTooltip side="bottom">
            <template #trigger>
              <VbenIconButton :disabled="thumbBusy" @click="handleUpdateThumbnail">
                <svg
                  class="text-foreground size-4"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                >
                  <rect width="18" height="18" x="3" y="3" rx="2" ry="2" />
                  <circle cx="9" cy="9" r="2" />
                  <path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21" />
                </svg>
              </VbenIconButton>
            </template>
            {{ $t('page.bi.updateThumbnail') }}
          </VbenTooltip>
          <a-button size="small" @click="goPreview">
            {{ $t('page.bi.preview') }}
          </a-button>
        </template>

        <VbenTooltip side="bottom">
          <template #trigger>
            <VbenIconButton @click="toggleFullscreen">
              <svg
                v-if="isFullscreen"
                class="text-foreground size-4"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M8 3v3a2 2 0 0 1-2 2H3" />
                <path d="M21 8h-3a2 2 0 0 1-2-2V3" />
                <path d="M3 16v3a2 2 0 0 0 2 2h3" />
                <path d="M16 21h3a2 2 0 0 0 2-2v-3" />
              </svg>
              <Maximize v-else class="text-foreground size-4" />
            </VbenIconButton>
          </template>
          {{ isFullscreen ? $t('page.bi.exitFullscreen') : $t('page.bi.fullscreen') }}
        </VbenTooltip>

        <a-button
          v-if="realDashboardId || isCreateMode"
          type="primary"
          size="small"
          :loading="savingManual"
          @click="handleSave"
        >
          {{ isCreateMode ? $t('page.bi.createAndSave') : $t('page.bi.save') }}
        </a-button>
      </div>
    </div>

    <!-- 全高画布主体 -->
    <div class="bi-studio__body">
      <BiDesigner
        v-if="ready"
        :key="canvasKey"
        :demo="isCreateMode || !initialSchema"
        :initial-schema="initialSchema"
        style="height: 100%"
        @change="onSchemaChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * BI 独立全屏工作室页（/bi/designer，vue-vben 端）：
 * - ?mode=create：新建模式，顶栏内联编辑名称 + 齿轮弹层配置编码/备注/启用/共享，点击「创建并保存」落库并切换 URL 到 ?id=<newId>
 * - ?id=N：编辑模式，支持防抖自动保存 + 手动保存 + 更新缩略图 + 预览 + 左右面板折叠 + 全屏
 * - 无 id / ?id=draft：本地草稿模式
 */
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useFullscreen } from '@vueuse/core';

import { notification, Popover as APopover } from 'ant-design-vue';

import { BiDesigner, provideBiEnv, setBiLocale } from '@go-wind/bi-vue';
import '@go-wind/bi-vue/style.css';
import './studio.css';
import type { BiDashboardSchema } from '@go-wind/bi-core';
import { biResolvers } from '../bi-resolvers';

import {
  fetchBiDashboard,
  useCreateBiDashboard,
  useSaveBiDashboardPayload,
  useUpdateBiDashboard,
} from '#/api/composables/bi_dashboard';
import { queryClient } from '#/plugins/vue-query';
import { usePreferences } from '@vben/preferences';
import { $t } from '#/locales';
import { VbenIconButton, VbenTooltip } from '@vben-core/shadcn-ui';
import { Maximize } from '@vben/icons';
import { biDraftStorageKey } from '../bi-draft';
import { captureBiThumbnail, uploadBiThumbnail } from '../bi-thumbnail';

defineOptions({ name: 'BiDesignerPage' });

const DRAFT_SENTINEL = 'draft';
const SAVE_DEBOUNCE_MS = 1200;

interface PendingSave {
  mode: 'draft' | 'server';
  id?: string;
  schema: BiDashboardSchema;
  payloadStr: string;
}

const route = useRoute();
const router = useRouter();
const { locale: appLocale } = usePreferences();
const biLocale = computed(() =>
  (appLocale.value ?? 'zh-CN').startsWith('zh') ? 'zh-CN' : 'en-US',
);
const { mutateAsync: savePayload } = useSaveBiDashboardPayload();
const { mutateAsync: updateDashboard } = useUpdateBiDashboard();
const { mutateAsync: createDashboard } = useCreateBiDashboard();

provideBiEnv({ resolvers: biResolvers });

const rootRef = ref<HTMLElement | null>(null);
const { isFullscreen, toggle: toggleFs } = useFullscreen(rootRef);

const dashboardId = computed(() => {
  const raw = route.query.id;
  return typeof raw === 'string' && raw !== '' && raw !== '0'
    ? raw
    : undefined;
});
const isCreateMode = computed(
  () => route.query.mode === 'create' && !dashboardId.value,
);
const realDashboardId = computed(() =>
  dashboardId.value === DRAFT_SENTINEL ? undefined : dashboardId.value,
);

const initialSchema = ref<Partial<BiDashboardSchema> | undefined>(undefined);
const latestSchema = ref<BiDashboardSchema | null>(null);
const baselinePayload = ref<string | null>(null);
const versionRef = ref(1);
const saveStatus = ref<'idle' | 'saving' | 'saved' | 'conflict'>('idle');
const savingManual = ref(false);
const thumbBusy = ref(false);
const leftCollapsed = ref(false);
const rightCollapsed = ref(false);
const settingsOpen = ref(false);
const ready = ref(false);
const pendingSave = ref<PendingSave | null>(null);
let loadToken = 0;

const meta = reactive({
  name: '',
  code: '',
  remark: '',
  isEnabled: true,
  isPublic: false,
});

const canvasKey = computed(
  () => `${realDashboardId.value ?? (isCreateMode.value ? 'create' : 'draft')}`,
);

const statusText = computed(() => {
  switch (saveStatus.value) {
    case 'saving': { return $t('page.bi.statusSaving'); }
    case 'saved': { return $t('page.bi.statusSaved'); }
    case 'conflict': { return $t('page.bi.statusConflict'); }
    default: { return ''; }
  }
});

function toggleFullscreen() {
  if (!rootRef.value) return;
  if (!isFullscreen.value) {
    rootRef.value.style.background = getComputedStyle(document.documentElement).backgroundColor;
  } else {
    rootRef.value.style.background = '';
  }
  void toggleFs();
}

async function loadSchema() {
  const token = ++loadToken;
  flushPendingSave();
  ready.value = false;
  initialSchema.value = undefined;
  latestSchema.value = null;
  baselinePayload.value = null;
  versionRef.value = 1;
  conflictToasted = false;
  saveStatus.value = 'idle';

  const id = realDashboardId.value;
  if (id) {
    try {
      const row = await fetchBiDashboard(id);
      if (token !== loadToken) return;
      meta.name = row.name || '';
      meta.code = row.code || '';
      meta.remark = row.remark || '';
      meta.isEnabled = row.isEnabled ?? true;
      meta.isPublic = row.isPublic ?? false;
      versionRef.value = row.version ?? 1;
      if (row.payload) {
        initialSchema.value = JSON.parse(row.payload);
      }
    } catch (error) {
      console.error('[bi-designer] 加载仪表盘失败，切换为本地草稿', error);
      notification.error({ message: $t('page.bi.loadFailed') });
      void router.replace({ query: { ...route.query, id: DRAFT_SENTINEL } });
      return;
    }
    if (token !== loadToken) return;
    ready.value = true;
    return;
  }

  if (isCreateMode.value) {
    meta.name = '';
    meta.code = '';
    meta.remark = '';
    meta.isEnabled = true;
    meta.isPublic = false;
    ready.value = true;
    return;
  }

  loadDraft();
  ready.value = true;
}

function loadDraft() {
  const saved = localStorage.getItem(biDraftStorageKey());
  if (saved) {
    try {
      initialSchema.value = JSON.parse(saved);
    } catch (error) {
      console.error('[bi-designer] 本地草稿解析失败', error);
      initialSchema.value = undefined;
    }
  }
}

onMounted(() => {
  setBiLocale(biLocale.value);
  window.addEventListener('pagehide', onPageHide);
  void loadSchema();
});

watch(biLocale, (locale) => setBiLocale(locale));

watch([dashboardId, isCreateMode], () => {
  void loadSchema();
});

let saveTimer: ReturnType<typeof setTimeout> | null = null;
let conflictToasted = false;

function clearTimer() {
  if (saveTimer) {
    clearTimeout(saveTimer);
    saveTimer = null;
  }
}

function firePendingSave() {
  const pending = pendingSave.value;
  saveTimer = null;
  pendingSave.value = null;
  if (!pending) return;
  if (pending.mode === 'draft') {
    localStorage.setItem(biDraftStorageKey(), pending.payloadStr);
  } else if (pending.id) {
    void saveToServer(pending.id, pending.schema, pending.payloadStr);
  }
}

function flushPendingSave() {
  clearTimer();
  if (pendingSave.value) {
    firePendingSave();
  }
}

function onPageHide() {
  if (pendingSave.value?.mode === 'draft') flushPendingSave();
}

function onSchemaChange(schema: BiDashboardSchema) {
  latestSchema.value = schema;
  const payloadStr = JSON.stringify(schema);

  if (realDashboardId.value) {
    if (baselinePayload.value === null) {
      baselinePayload.value = payloadStr;
      return;
    }
    if (payloadStr === baselinePayload.value) return;
    clearTimer();
    pendingSave.value = { mode: 'server', id: realDashboardId.value, schema, payloadStr };
    saveTimer = setTimeout(firePendingSave, SAVE_DEBOUNCE_MS);
  } else if (!isCreateMode.value) {
    clearTimer();
    pendingSave.value = { mode: 'draft', schema, payloadStr };
    saveTimer = setTimeout(firePendingSave, SAVE_DEBOUNCE_MS);
  }
}

async function saveToServer(targetId: string, schema: BiDashboardSchema, payloadStr: string) {
  saveStatus.value = 'saving';
  try {
    await savePayload({
      id: targetId,
      version: versionRef.value,
      payload: payloadStr,
      chartCount: schema.charts?.length ?? 0,
      themeKey: schema.theme?.key ?? '',
    });
    versionRef.value += 1;
    baselinePayload.value = payloadStr;
    saveStatus.value = 'saved';
  } catch (error: any) {
    const msg = String(error?.message || '');
    if (msg.includes('modified by another session') || msg.includes('CONFLICT')) {
      saveStatus.value = 'conflict';
      if (!conflictToasted) {
        conflictToasted = true;
        notification.warning({ message: $t('page.bi.saveConflict') });
      }
      try {
        const row = await fetchBiDashboard(targetId);
        versionRef.value = row.version ?? versionRef.value;
        saveStatus.value = 'idle';
      } catch (refreshError) {
        console.error('[bi-designer] 冲突后刷新版本失败', refreshError);
      }
    } else {
      console.error('[bi-designer] 自动保存失败', error);
      saveStatus.value = 'idle';
    }
  }
}

async function handleSave() {
  const trimmedName = meta.name.trim();
  const trimmedCode = meta.code.trim();
  if (!trimmedName) {
    notification.warning({ message: $t('page.bi.nameRequired') });
    return;
  }
  if (!trimmedCode) {
    notification.warning({ message: $t('page.bi.codeRequired') });
    settingsOpen.value = true;
    return;
  }
  const schema = latestSchema.value;
  if (!schema) {
    notification.warning({ message: $t('page.bi.designerNotReady') });
    return;
  }

  const payload = JSON.stringify(schema);
  const chartCount = schema.charts?.length ?? 0;
  const themeKey = schema.theme?.key ?? '';

  let thumbnail: string | undefined;
  try {
    const dataUrl = captureBiThumbnail(rootRef.value);
    thumbnail = dataUrl ? (await uploadBiThumbnail(dataUrl)) ?? undefined : undefined;
  } catch (thumbError) {
    console.error('[bi-designer] 上传缩略图失败（不阻断保存）', thumbError);
  }

  savingManual.value = true;
  clearTimer();
  pendingSave.value = null;
  try {
    if (realDashboardId.value) {
      await updateDashboard({
        id: realDashboardId.value,
        values: {
          name: trimmedName,
          code: trimmedCode,
          remark: meta.remark,
          isEnabled: meta.isEnabled,
          isPublic: meta.isPublic,
          version: versionRef.value,
          payload,
          chartCount,
          themeKey,
          ...(thumbnail ? { thumbnail } : {}),
        },
      });
      versionRef.value += 1;
      baselinePayload.value = payload;
      saveStatus.value = 'saved';
      notification.success({ message: $t('page.bi.updateSuccess') });
      void queryClient.invalidateQueries({ queryKey: ['listBiDashboards'] });
    } else {
      const created: any = await createDashboard({
        data: {
          name: trimmedName,
          code: trimmedCode,
          kind: 'DASHBOARD',
          remark: meta.remark,
          payload,
          chartCount,
          themeKey,
          isEnabled: meta.isEnabled,
          isPublic: meta.isPublic,
          isBuiltIn: false,
          sortOrder: 100,
          ...(thumbnail ? { thumbnail } : {}),
        } as any,
      });
      notification.success({ message: $t('page.bi.createSuccess') });
      void queryClient.invalidateQueries({ queryKey: ['listBiDashboards'] });
      const newId = created?.id ?? created?.data?.id;
      if (newId) {
        void router.replace({ query: { id: String(newId) } });
      } else {
        void router.push('/bi/manage');
      }
    }
  } catch (error: any) {
    console.error('[bi-designer] 保存失败', error);
    const msg = String(error?.message || '');
    if (msg.includes('modified by another session') || msg.includes('CONFLICT')) {
      notification.error({ message: $t('page.bi.saveConflict') });
    } else {
      notification.error({
        message:
          msg ||
          $t(
            realDashboardId.value
              ? 'page.bi.updateFailed'
              : 'page.bi.createFailed',
          ),
      });
    }
  } finally {
    savingManual.value = false;
  }
}

function goPreview() {
  if (!realDashboardId.value) return;
  window.open(`/bi/dashboard?id=${realDashboardId.value}`, '_blank');
}

async function handleUpdateThumbnail() {
  if (!realDashboardId.value) return;
  thumbBusy.value = true;
  try {
    const dataUrl = captureBiThumbnail(rootRef.value);
    if (!dataUrl) {
      notification.warning({ message: $t('page.bi.thumbnailEmpty') });
      return;
    }
    const storagePath = await uploadBiThumbnail(dataUrl);
    if (!storagePath) {
      notification.error({ message: $t('page.bi.thumbnailFailed') });
      return;
    }
    await updateDashboard({
      id: realDashboardId.value,
      values: { thumbnail: storagePath },
    });
    notification.success({ message: $t('page.bi.thumbnailUpdated') });
  } catch (error) {
    console.error('[bi-designer] 更新缩略图失败', error);
    notification.error({ message: $t('page.bi.thumbnailFailed') });
  } finally {
    thumbBusy.value = false;
  }
}

onBeforeUnmount(() => {
  window.removeEventListener('pagehide', onPageHide);
  flushPendingSave();
});
</script>
