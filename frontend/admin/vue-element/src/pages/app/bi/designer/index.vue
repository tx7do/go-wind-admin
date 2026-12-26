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
        <ElTooltip :content="$t('pages.biDashboard.backToManage')" placement="bottom">
          <ElButton text circle @click="router.push('/bi/manage')">
            <ElIcon><ArrowLeft /></ElIcon>
          </ElButton>
        </ElTooltip>
        <span class="bi-studio__topbar-divider" />

        <template v-if="realDashboardId || isCreateMode">
          <ElInput
            v-model="meta.name"
            :placeholder="$t('pages.biDashboard.namePlaceholder')"
            class="bi-studio__title-input"
          />
          <ElPopover
            v-model:visible="settingsOpen"
            trigger="click"
            placement="bottom-start"
            :width="300"
            :title="$t('pages.biDashboard.settings')"
          >
            <template #reference>
              <span class="inline-flex">
                <ElTooltip :content="$t('pages.biDashboard.settings')" placement="bottom">
                  <ElButton text circle>
                    <ElIcon><Setting /></ElIcon>
                  </ElButton>
                </ElTooltip>
              </span>
            </template>
            <ElForm label-position="top" size="small">
              <ElFormItem :label="$t('pages.biDashboard.code')" required>
                <ElInput
                  v-model="meta.code"
                  :placeholder="$t('pages.biDashboard.codePlaceholder')"
                />
              </ElFormItem>
              <ElFormItem :label="$t('pages.biDashboard.remark')">
                <ElInput v-model="meta.remark" type="textarea" :rows="2" />
              </ElFormItem>
              <div class="flex items-center justify-between pt-1">
                <div class="flex items-center gap-2">
                  <span class="text-xs text-[color:var(--el-text-color-secondary)]">
                    {{ $t("pages.biDashboard.isEnabled") }}
                  </span>
                  <ElSwitch v-model="meta.isEnabled" size="small" />
                </div>
                <div class="flex items-center gap-2">
                  <span class="text-xs text-[color:var(--el-text-color-secondary)]">
                    {{ $t("pages.biDashboard.isPublic") }}
                  </span>
                  <ElSwitch v-model="meta.isPublic" size="small" />
                </div>
              </div>
            </ElForm>
          </ElPopover>
        </template>
        <span v-else class="bi-studio__draft-title">
          {{ $t("pages.biDashboard.localDraft") }}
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
          {{ $t("pages.biDashboard.unsavedDraft") }}
        </span>
      </div>

      <div class="bi-studio__topbar-right">
        <ElTooltip :content="$t('pages.biDashboard.toggleLeftPanel')" placement="bottom">
          <ElButton
            :type="leftCollapsed ? 'default' : undefined"
            :text="!leftCollapsed"
            circle
            @click="leftCollapsed = !leftCollapsed"
          >
            <ElIcon><Grid /></ElIcon>
          </ElButton>
        </ElTooltip>
        <ElTooltip :content="$t('pages.biDashboard.toggleRightPanel')" placement="bottom">
          <ElButton
            :type="rightCollapsed ? 'default' : undefined"
            :text="!rightCollapsed"
            circle
            @click="rightCollapsed = !rightCollapsed"
          >
            <ElIcon><Operation /></ElIcon>
          </ElButton>
        </ElTooltip>
        <span class="bi-studio__topbar-divider" />

        <template v-if="realDashboardId">
          <ElTooltip :content="$t('pages.biDashboard.updateThumbnail')" placement="bottom">
            <ElButton text circle :loading="thumbBusy" @click="handleUpdateThumbnail">
              <ElIcon><Picture /></ElIcon>
            </ElButton>
          </ElTooltip>
          <ElButton size="small" @click="goPreview">
            <ElIcon class="mr-1"><View /></ElIcon>
            {{ $t("pages.biDashboard.preview") }}
          </ElButton>
        </template>

        <ElTooltip
          :content="isFullscreen ? $t('pages.curd.toolbar.fullscreenExit') : $t('pages.curd.toolbar.fullscreen')"
          placement="bottom"
        >
          <ElButton text circle @click="toggleFullscreen">
            <SvgIcon :icon="isFullscreen ? 'fullscreen-exit' : 'fullscreen'" />
          </ElButton>
        </ElTooltip>

        <ElButton
          v-if="realDashboardId || isCreateMode"
          type="primary"
          size="small"
          :loading="savingManual"
          @click="handleSave"
        >
          <ElIcon class="mr-1"><DocumentChecked /></ElIcon>
          {{ isCreateMode ? $t("pages.biDashboard.createAndSave") : $t("pages.biDashboard.save") }}
        </ElButton>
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
 * BI 独立全屏工作室页（/bi/designer，vue-element 端）：
 * - ?mode=create：新建模式，顶栏内联编辑名称 + 齿轮弹层配置编码/备注/启用/共享，点击「创建并保存」落库并切换 URL 到 ?id=<newId>
 * - ?id=N：编辑模式，支持防抖自动保存 + 手动保存 + 更新缩略图 + 预览 + 左右面板折叠 + 全屏
 * - 无 id / ?id=draft：本地草稿模式
 */
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ElButton,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElMessage,
  ElPopover,
  ElSwitch,
  ElTooltip,
} from "element-plus";
import {
  ArrowLeft,
  DocumentChecked,
  Grid,
  Operation,
  Picture,
  Setting,
  View,
} from "@element-plus/icons-vue";
import { useFullscreen } from "@vueuse/core";
import { BiDesigner, provideBiEnv, setBiLocale } from "@go-wind/bi-vue";
import "@go-wind/bi-vue/style.css";
import "./studio.css";
import type { BiDashboardSchema } from "@go-wind/bi-core";

import {
  fetchBiDashboard,
  useCreateBiDashboard,
  useSaveBiDashboardPayload,
  useUpdateBiDashboard,
} from "@/api/composables/bi_dashboard";
import { queryClient } from "@/plugins/vue-query";
import { useI18n } from "@go-wind/admin-element";
import { biDraftStorageKey } from "../biDraft";
import { biResolvers } from "../bi-resolvers";
import { captureBiThumbnail, uploadBiThumbnail } from "../bi-thumbnail";
import SvgIcon from "@/components/SvgIcon/index.vue";

defineOptions({ name: "BiDesignerPage" });

const DRAFT_SENTINEL = "draft";
const SAVE_DEBOUNCE_MS = 1200;

interface PendingSave {
  mode: "draft" | "server";
  id?: string;
  schema: BiDashboardSchema;
  payloadStr: string;
}

const route = useRoute();
const router = useRouter();
const { t, locale } = useI18n();
const { mutateAsync: savePayload } = useSaveBiDashboardPayload();
const { mutateAsync: updateDashboard } = useUpdateBiDashboard();
const { mutateAsync: createDashboard } = useCreateBiDashboard();

provideBiEnv({ resolvers: biResolvers });

const rootRef = ref<HTMLElement | null>(null);
const { isFullscreen, toggle: toggleFs } = useFullscreen(rootRef);

const dashboardId = computed(() => {
  const id = route.query.id;
  return typeof id === "string" && id !== "" && id !== "0" ? id : undefined;
});
const isCreateMode = computed(
  () => route.query.mode === "create" && !dashboardId.value,
);
const realDashboardId = computed(() =>
  dashboardId.value === DRAFT_SENTINEL ? undefined : dashboardId.value,
);

const initialSchema = ref<Partial<BiDashboardSchema> | undefined>(undefined);
const latestSchema = ref<BiDashboardSchema | null>(null);
const baselinePayload = ref<string | null>(null);
const versionRef = ref(1);
const saveStatus = ref<"idle" | "saving" | "saved" | "conflict">("idle");
const savingManual = ref(false);
const thumbBusy = ref(false);
const leftCollapsed = ref(false);
const rightCollapsed = ref(false);
const settingsOpen = ref(false);
const ready = ref(false);
const pendingSave = ref<PendingSave | null>(null);
let loadToken = 0;

const meta = reactive({
  name: "",
  code: "",
  remark: "",
  isEnabled: true,
  isPublic: false,
});

const canvasKey = computed(
  () => `${realDashboardId.value ?? (isCreateMode.value ? "create" : "draft")}`,
);

const statusText = computed(() => {
  switch (saveStatus.value) {
    case "saving":
      return t("pages.biDashboard.statusSaving");
    case "saved":
      return t("pages.biDashboard.statusSaved");
    case "conflict":
      return t("pages.biDashboard.statusConflict");
    default:
      return "";
  }
});

function toggleFullscreen() {
  if (!rootRef.value) return;
  if (!isFullscreen.value) {
    rootRef.value.style.background = getComputedStyle(document.documentElement).backgroundColor;
  } else {
    rootRef.value.style.background = "";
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
  saveStatus.value = "idle";

  const id = realDashboardId.value;
  if (id) {
    try {
      const row = await fetchBiDashboard(id);
      if (token !== loadToken) return;
      meta.name = row.name || "";
      meta.code = row.code || "";
      meta.remark = row.remark || "";
      meta.isEnabled = row.isEnabled ?? true;
      meta.isPublic = row.isPublic ?? false;
      versionRef.value = row.version ?? 1;
      if (row.payload) {
        initialSchema.value = JSON.parse(row.payload);
      }
    } catch (error) {
      console.error("[bi-designer] 加载仪表盘失败，切换为本地草稿", error);
      ElMessage.error(t("pages.biDashboard.loadFailed"));
      void router.replace({ query: { ...route.query, id: DRAFT_SENTINEL } });
      return;
    }
    if (token !== loadToken) return;
    ready.value = true;
    return;
  }

  if (isCreateMode.value) {
    meta.name = "";
    meta.code = "";
    meta.remark = "";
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
      console.error("[bi-designer] 本地草稿解析失败", error);
      initialSchema.value = undefined;
    }
  }
}

onMounted(() => {
  setBiLocale(locale.value.startsWith("zh") ? "zh-CN" : "en-US");
  window.addEventListener("pagehide", onPageHide);
  void loadSchema();
});

watch(locale, (val) => {
  setBiLocale(val.startsWith("zh") ? "zh-CN" : "en-US");
});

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
  if (pending.mode === "draft") {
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
  if (pendingSave.value?.mode === "draft") flushPendingSave();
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
    pendingSave.value = { mode: "server", id: realDashboardId.value, schema, payloadStr };
    saveTimer = setTimeout(firePendingSave, SAVE_DEBOUNCE_MS);
  } else if (!isCreateMode.value) {
    clearTimer();
    pendingSave.value = { mode: "draft", schema, payloadStr };
    saveTimer = setTimeout(firePendingSave, SAVE_DEBOUNCE_MS);
  }
}

async function saveToServer(targetId: string, schema: BiDashboardSchema, payloadStr: string) {
  saveStatus.value = "saving";
  try {
    await savePayload({
      id: targetId,
      version: versionRef.value,
      payload: payloadStr,
      chartCount: schema.charts?.length ?? 0,
      themeKey: schema.theme?.key ?? "",
    });
    versionRef.value += 1;
    baselinePayload.value = payloadStr;
    saveStatus.value = "saved";
  } catch (error: any) {
    const msg = String(error?.message || "");
    if (msg.includes("modified by another session") || msg.includes("CONFLICT")) {
      saveStatus.value = "conflict";
      if (!conflictToasted) {
        conflictToasted = true;
        ElMessage.warning(t("pages.biDashboard.saveConflict"));
      }
      try {
        const row = await fetchBiDashboard(targetId);
        versionRef.value = row.version ?? versionRef.value;
        saveStatus.value = "idle";
      } catch (refreshError) {
        console.error("[bi-designer] 冲突后刷新版本失败", refreshError);
      }
    } else {
      console.error("[bi-designer] 自动保存失败", error);
      saveStatus.value = "idle";
    }
  }
}

async function handleSave() {
  const trimmedName = meta.name.trim();
  const trimmedCode = meta.code.trim();
  if (!trimmedName) {
    ElMessage.warning(t("pages.biDashboard.nameRequired"));
    return;
  }
  if (!trimmedCode) {
    ElMessage.warning(t("pages.biDashboard.codeRequired"));
    settingsOpen.value = true;
    return;
  }
  const schema = latestSchema.value;
  if (!schema) {
    ElMessage.warning(t("pages.biDashboard.designerNotReady"));
    return;
  }

  const payload = JSON.stringify(schema);
  const chartCount = schema.charts?.length ?? 0;
  const themeKey = schema.theme?.key ?? "";

  let thumbnail: string | undefined;
  try {
    const dataUrl = captureBiThumbnail(rootRef.value);
    thumbnail = dataUrl ? (await uploadBiThumbnail(dataUrl)) ?? undefined : undefined;
  } catch (thumbError) {
    console.error("[bi-designer] 上传缩略图失败（不阻断保存）", thumbError);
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
      saveStatus.value = "saved";
      ElMessage.success(t("pages.biDashboard.updateSuccess"));
      void queryClient.invalidateQueries({ queryKey: ["listBiDashboards"] });
    } else {
      const created: any = await createDashboard({
        data: {
          name: trimmedName,
          code: trimmedCode,
          kind: "DASHBOARD",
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
      ElMessage.success(t("pages.biDashboard.createSuccess"));
      void queryClient.invalidateQueries({ queryKey: ["listBiDashboards"] });
      const newId = created?.id ?? created?.data?.id;
      if (newId) {
        void router.replace({ query: { id: String(newId) } });
      } else {
        void router.push("/bi/manage");
      }
    }
  } catch (error: any) {
    console.error("[bi-designer] 保存失败", error);
    const msg = String(error?.message || "");
    if (msg.includes("modified by another session") || msg.includes("CONFLICT")) {
      ElMessage.error(t("pages.biDashboard.saveConflict"));
    } else {
      ElMessage.error(
        msg ||
          t(
            realDashboardId.value
              ? "pages.biDashboard.updateFailed"
              : "pages.biDashboard.createFailed",
          ),
      );
    }
  } finally {
    savingManual.value = false;
  }
}

function goPreview() {
  if (!realDashboardId.value) return;
  window.open(`/bi/dashboard?id=${realDashboardId.value}`, "_blank");
}

async function handleUpdateThumbnail() {
  if (!realDashboardId.value) return;
  thumbBusy.value = true;
  try {
    const dataUrl = captureBiThumbnail(rootRef.value);
    if (!dataUrl) {
      ElMessage.warning(t("pages.biDashboard.thumbnailEmpty"));
      return;
    }
    const storagePath = await uploadBiThumbnail(dataUrl);
    if (!storagePath) {
      ElMessage.error(t("pages.biDashboard.thumbnailFailed"));
      return;
    }
    await updateDashboard({
      id: realDashboardId.value,
      values: { thumbnail: storagePath },
    });
    ElMessage.success(t("pages.biDashboard.thumbnailUpdated"));
  } catch (error) {
    console.error("[bi-designer] 更新缩略图失败", error);
    ElMessage.error(t("pages.biDashboard.thumbnailFailed"));
  } finally {
    thumbBusy.value = false;
  }
}

onBeforeUnmount(() => {
  window.removeEventListener("pagehide", onPageHide);
  flushPendingSave();
});
</script>
