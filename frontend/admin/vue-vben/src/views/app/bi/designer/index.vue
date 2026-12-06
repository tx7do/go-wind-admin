<template>
  <div ref="rootRef" class="bi-designer-page">
    <!-- 页级工具条：编辑目标 + 保存状态 + 预览/全屏 -->
    <div class="bi-designer-page__bar">
      <span class="bi-designer-page__target">{{ targetLabel }}</span>
      <span v-if="realDashboardId" class="bi-designer-page__status" :class="`is-${saveStatus}`">
        {{ statusText }}
      </span>
      <span class="bi-designer-page__spacer"></span>
      <VbenTooltip v-if="realDashboardId" side="bottom">
        <template #trigger>
          <VbenIconButton :disabled="thumbBusy" @click="handleUpdateThumbnail">
            <!-- lucide image 图标（@vben/icons 白名单无 image 族，手抄原生件路径） -->
            <svg
              class="text-foreground size-4"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <rect width="18" height="18" x="3" y="3" rx="2" ry="2"/>
              <circle cx="9" cy="9" r="2"/>
              <path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/>
            </svg>
          </VbenIconButton>
        </template>
        {{ $t('page.bi.updateThumbnail') }}
      </VbenTooltip>
      <a-button v-if="realDashboardId" size="small" @click="goPreview">
        {{ $t('page.bi.preview') }}
      </a-button>
      <VbenTooltip side="bottom">
        <template #trigger>
          <VbenIconButton @click="toggleFullscreen">
            <!-- 图标与框架顶栏 FullScreen 同款：Maximize 进 / 手抄 Minimize 出 -->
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
    </div>

    <div class="bi-designer-page__canvas">
      <!-- ready 门：取数完成前不挂画布——BiDesigner 不回灌运行期 props，先挂会以演示 schema
           落地且不随加载结果重挂（key 相同），自动保存会把演示内容覆盖进库 -->
      <!-- 不能写 display:block：会压过组件 scoped 的 display:flex，
           内部 __body flex:1 失效 → 画布塌成内容高、无法滚动、抽屉里不撑满 -->
      <BiDesigner
        v-if="ready"
        :key="canvasKey"
        :demo="!initialSchema"
        :initial-schema="initialSchema"
        style="height: 100%"
        @change="onSchemaChange"
        />

    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * BI 独立设计器页（vben 端）：
 * - ?id=N：加载库中仪表盘，画布改动防抖自动保存回写（version 乐观锁，409 后自动刷新版本）；
 *   「预览」跳仪表盘渲染页；加载失败真切到草稿模式（URL 换 ?id=draft，绝不用草稿内容回写服务端）
 * - 无 id / ?id=draft：本地草稿（localStorage，按租户+用户隔离键），保存落草稿，不进服务端
 * - 防抖尾窗在换目标 / 站内卸载时 flush；关页场景仅草稿可同步落盘（服务端尾窗放弃）
 * - 全屏：@vueuse/core useFullscreen，进入时把页面底色刷成布局底色（fullscreen 元素透出黑底）
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useFullscreen } from '@vueuse/core';

import { notification } from 'ant-design-vue';

import { BiDesigner, provideBiEnv, setBiLocale } from '@go-wind/bi-vue';
import '@go-wind/bi-vue/style.css';
import type { BiDashboardSchema } from '@go-wind/bi-core';
import { biResolvers } from '../bi-resolvers';

import {
  fetchBiDashboard,
  useSaveBiDashboardPayload,
  useUpdateBiDashboard,
} from '#/api/composables/bi_dashboard';
import { usePreferences } from '@vben/preferences';
import { $t } from '#/locales';
import { VbenIconButton, VbenTooltip } from '@vben-core/shadcn-ui';
import { Maximize } from '@vben/icons';
import { biDraftStorageKey } from '../bi-draft';
import { captureBiThumbnail, uploadBiThumbnail } from '../bi-thumbnail';

defineOptions({ name: 'BiDesignerPage' });

/** 本地草稿视图哨兵（与仪表盘页同语义） */
const DRAFT_SENTINEL = 'draft';
/** 自动保存防抖 */
const SAVE_DEBOUNCE_MS = 1200;

/** 防抖挂起的待保存内容（flush 用；mode 决定落草稿还是服务端） */
interface PendingSave {
  mode: 'draft' | 'server';
  /** server 模式的目标 id（换目标 flush 时必须用记录里的 id，不能用当前路由的） */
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
// 缩略图更新中（按钮 loading）
const thumbBusy = ref(false);

provideBiEnv({ resolvers: biResolvers });

const rootRef = ref<HTMLElement | null>(null);
const { isFullscreen, toggle: toggleFs } = useFullscreen(rootRef);

// 路由 id 本就是字符串（uint64 ID → proto3 JSON 为字符串）；空/0 视为无 id，
// 'draft' 是哨兵（显式草稿模式），不是真实 id。
// computed + watch：同路由不同 query 导航复用组件实例，非响应式取值会停在旧目标上
const dashboardId = computed(() => {
  const raw = route.query.id;
  return typeof raw === 'string' && raw !== '' && raw !== '0'
    ? raw
    : undefined;
});
const realDashboardId = computed(() =>
  dashboardId.value === DRAFT_SENTINEL ? undefined : dashboardId.value,
);

const initialSchema = ref<Partial<BiDashboardSchema> | undefined>(undefined);
const targetName = ref('');
/** 内容基线：首帧回显（normalizeSchema 会补默认值，与服务端原文永不字符串相等）
 *  定为画布首次 emit 的规范化串；此后内容与基线相同（如 select 类无内容变更）跳过保存 */
const baselinePayload = ref<string | null>(null);
/** 乐观锁本地持有版本：保存成功后 +1，409 后从服务端刷新 */
const versionRef = ref(1);
const saveStatus = ref<'idle' | 'saving' | 'saved' | 'conflict'>('idle');
/** 取数完成前不挂画布（见模板注释） */
const ready = ref(false);
/** 防抖挂起的待保存内容（flush 用） */
const pendingSave = ref<PendingSave | null>(null);
/** 串行化守卫：快速连切目标时丢弃过期加载结果 */
let loadToken = 0;

const canvasKey = computed(() => `${realDashboardId.value ?? 'draft'}`);

const targetLabel = computed(() =>
  realDashboardId.value
    ? targetName.value || `#${realDashboardId.value}`
    : $t('page.bi.localDraft'),
);

const statusText = computed(() => {
  switch (saveStatus.value) {
    case 'saving': { return $t('page.bi.statusSaving'); }
    case 'saved': { return $t('page.bi.statusSaved'); }
    case 'conflict': { return $t('page.bi.statusConflict'); }
    default: { return ''; }
  }
});

// ============ 全屏：进入时补页面底色（fullscreen 元素透出 UA 黑底） ============
function toggleFullscreen() {
  if (!rootRef.value) return;
  if (!isFullscreen.value) {
    rootRef.value.style.background = getComputedStyle(document.documentElement).backgroundColor;
  } else {
    rootRef.value.style.background = '';
  }
  void toggleFs();
}

// ============ 加载 ============
// 目标切换：先 flush 上一目标尾窗，再重置加载门/内容/基线/版本/冲突状态
// （initialSchema 是挂载快照，画布 key 随目标变化重挂载，必须等新内容就绪再放行）
async function loadSchema() {
  const token = ++loadToken;
  flushPendingSave();
  ready.value = false;
  initialSchema.value = undefined;
  targetName.value = '';
  baselinePayload.value = null;
  versionRef.value = 1;
  conflictToasted = false;
  saveStatus.value = 'idle';

  const id = realDashboardId.value;
  if (id) {
    try {
      const row = await fetchBiDashboard(id);
      if (token !== loadToken) return;
      targetName.value = row.name || '';
      versionRef.value = row.version ?? 1;
      if (row.payload) {
        initialSchema.value = JSON.parse(row.payload);
      }
    } catch (error) {
      console.error('[bi-designer] 加载仪表盘失败，切换为本地草稿', error);
      notification.error({ message: $t('page.bi.loadFailed') });
      // 真切到草稿模式：URL 换哨兵触发 watch 重跑走草稿分支（ready 保持 false 等放行）
      void router.replace({ query: { ...route.query, id: DRAFT_SENTINEL } });
      return;
    }
    if (token !== loadToken) return;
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
  // 关页/刷新：只有草稿能同步落盘（服务端尾窗放弃；站内导航由 onBeforeUnmount flush 兜住）
  window.addEventListener('pagehide', onPageHide);
  void loadSchema();
});

watch(biLocale, (locale) => setBiLocale(locale));

// 选择器/URL 驱动的目标变化都要重新加载（挂载由 onMounted 调一次，不 immediate 防重复）
watch(dashboardId, () => {
  void loadSchema();
});

// ============ 自动保存 ============
let saveTimer: ReturnType<typeof setTimeout> | null = null;
let conflictToasted = false;

/** 防抖到期：按挂起记录分流（草稿同步落盘 / 服务端异步保存） */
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

/** 立即清掉防抖尾窗（切目标 / 卸载时调用，尾部编辑不丢） */
function flushPendingSave() {
  if (saveTimer) {
    clearTimeout(saveTimer);
    saveTimer = null;
  }
  if (pendingSave.value) {
    firePendingSave();
  }
}

function onPageHide() {
  if (pendingSave.value?.mode === 'draft') flushPendingSave();
}

function onSchemaChange(schema: BiDashboardSchema) {
  const payloadStr = JSON.stringify(schema);

  if (realDashboardId.value) {
    // 首帧 emit = 加载内容的规范化形态，定为基线（原文与规范化串字符串永不相等，不能当基线）
    if (baselinePayload.value === null) {
      baselinePayload.value = payloadStr;
      return;
    }
    if (payloadStr === baselinePayload.value) return;
    if (saveTimer) clearTimeout(saveTimer);
    pendingSave.value = { mode: 'server', id: realDashboardId.value, schema, payloadStr };
    saveTimer = setTimeout(firePendingSave, SAVE_DEBOUNCE_MS);
  } else {
    if (saveTimer) clearTimeout(saveTimer);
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
      // 他人已保存：刷新版本后继续自动保存（后续编辑会用新版本落盘）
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

function goPreview() {
  if (!realDashboardId.value) return;
  void router.push({ path: '/bi/dashboard', query: { id: realDashboardId.value } });
}

// 更新缩略图：画布组合成 PNG → 上传抽稳定路径 → 回写 thumbnail 列。
// 后端 List/Get 读侧现签公开 URL，列里存路径永不过期。草稿态无目标行，不提供。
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

<style scoped>
.bi-designer-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 12px 16px;
  box-sizing: border-box;

  /* 全屏元素默认透出 UA 黑底，进入时由脚本补布局底色 */
  &:fullscreen {
    background: hsl(var(--background));
  }

  &__bar {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-shrink: 0;
    padding-bottom: 8px;
  }

  &__target {
    font-size: 15px;
    font-weight: 600;
  }

  &__status {
    font-size: 12px;

    &.is-saving {
      color: hsl(var(--secondary-foreground));
    }

    &.is-saved {
      color: hsl(var(--success));
    }

    &.is-conflict {
      color: hsl(var(--destructive));
    }
  }

  &__spacer {
    flex: 1;
  }

  &__canvas {
    flex: 1;
    min-height: 0;
  }
}
</style>
