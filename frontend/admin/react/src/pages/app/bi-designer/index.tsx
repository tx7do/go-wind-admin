import "@go-wind/bi-react/style.css";
// React 设计器是「React 容器 + Vue 画布」的桥接壳，画布样式来自 bi-vue
import "@go-wind/bi-vue/style.css";
import { useCallback, useEffect, useRef, useState } from "react";
import { useSearchParams } from 'react-router-dom';
import { App, Button, Tooltip } from 'antd';
import {
  FullscreenExitOutlined,
  FullscreenOutlined,
  PictureOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import { BiDesignerReact } from "@go-wind/bi-react";
import { setBiLocale } from "@go-wind/bi-vue";
import type { BiDashboardSchema } from "@go-wind/bi-core";
import { fetchBiDashboard, useSaveBiDashboardPayload, useUpdateBiDashboard } from '@/api/hooks/bi-dashboard';
import { useI18n } from '@go-wind/admin-react';
import { usePageFullscreen } from '@go-wind/admin-react';
import { biDraftStorageKey } from '@/utils/bi-draft';
import { biResolvers } from '@/utils/bi-resolvers';
import { captureBiThumbnail, uploadBiThumbnail } from '@/utils/bi-thumbnail';

/** 本地草稿视图哨兵：?id=draft 显式进草稿模式（与仪表盘页草稿视图同语义） */
const DRAFT_SENTINEL = "draft";
/** 自动保存防抖 */
const SAVE_DEBOUNCE_MS = 1200;

type SaveStatus = "idle" | "saving" | "saved" | "conflict";

/** 防抖挂起的待保存内容（flush 用；mode 决定落草稿还是服务端） */
interface PendingSave {
  mode: "draft" | "server";
  /** server 模式的目标 id（换目标 flush 时必须用记录里的 id，不能用当前路由的） */
  id?: string;
  schema: BiDashboardSchema;
  payloadStr: string;
}

/**
 * BI 独立设计器页（React 端）：
 * - ?id=N：加载库中仪表盘，画布改动防抖自动保存回写（version 乐观锁，409 后自动刷新版本）；
 *   加载失败真切到草稿模式（URL 换 ?id=draft，绝不用草稿内容回写服务端）
 * - 无 id / ?id=draft：本地草稿（localStorage，按租户+用户隔离键），保存落草稿，不进服务端
 * - 防抖尾窗在换目标 / 站内卸载时 flush；关页场景仅草稿可同步落盘（服务端尾窗放弃）
 */
export default function BiDesignerPage() {
  // 命名空间必须显式指定：useI18n() 默认落 common，本页 7 个文案键全在 biDashboard 命名空间
  const { t, i18n } = useI18n('biDashboard');
  const [searchParams, setSearchParams] = useSearchParams();
  const idParam = searchParams.get('id');
  // id 为 uint64（proto3 JSON 下是字符串），路由参数本就是字符串，空串/缺省/0 视为未指定；
  // 'draft' 是哨兵（显式草稿模式），不是真实 id
  const dashboardId = idParam && idParam !== '' && idParam !== '0' ? idParam : undefined;
  const realDashboardId = dashboardId === DRAFT_SENTINEL ? undefined : dashboardId;
  const { mutateAsync: savePayload } = useSaveBiDashboardPayload();
  const { mutateAsync: updateDashboard } = useUpdateBiDashboard();
  const { message } = App.useApp();
  const [thumbBusy, setThumbBusy] = useState(false);
  const { rootRef, isFullscreen, toggle } = usePageFullscreen<HTMLDivElement>();

  // 桥接壳的 initialSchema 是「挂载时快照」，运行期改 props 不回灌，
  // 所以必须先读完数据源再挂载（后端行 / 本地草稿），否则保存过的仪表盘不会进画布。
  const [ready, setReady] = useState(false);
  const [initialSchema, setInitialSchema] = useState<Partial<BiDashboardSchema> | undefined>();
  const [targetName, setTargetName] = useState("");
  const [saveStatus, setSaveStatus] = useState<SaveStatus>("idle");
  /** 内容基线：首帧回显（normalizeSchema 会补默认值，与服务端原文永不字符串相等）
   *  定为画布首次 emit 的规范化串；此后内容与基线相同（如 select 类无内容变更）跳过保存 */
  const baselineRef = useRef<string | null>(null);
  /** 乐观锁本地持有版本：保存成功后 +1，409 后从服务端刷新 */
  const versionRef = useRef(1);
  const conflictToasted = useRef(false);
  /** 防抖挂起的待保存内容（flush 用；mode 决定落草稿还是服务端） */
  const pendingRef = useRef<PendingSave | null>(null);

  useEffect(() => {
    setBiLocale((i18n.language ?? "zh-CN").startsWith("zh") ? "zh-CN" : "en-US");
  }, [i18n.language]);

  useEffect(() => {
    // 目标切换：先把上一目标的防抖尾部编辑落盘，再重置加载门/内容/基线/版本/冲突状态
    // （initialSchema 是挂载快照，画布 key 随目标变化重挂载，必须等新内容就绪再放行）
    flushPendingSave();
    setReady(false);
    setInitialSchema(undefined);
    setTargetName("");
    baselineRef.current = null;
    versionRef.current = 1;
    conflictToasted.current = false;
    setSaveStatus("idle");

    if (realDashboardId) {
      let loaded = false;
      fetchBiDashboard(realDashboardId)
        .then((row) => {
          loaded = true;
          setTargetName(row.name || "");
          versionRef.current = row.version ?? 1;
          if (row.payload) {
            setInitialSchema(JSON.parse(row.payload));
          }
        })
        .catch((error: unknown) => {
          console.error("[bi-designer] 加载仪表盘失败，切换为本地草稿", error);
          // 真切到草稿模式：URL 换哨兵触发本 effect 重跑走草稿分支。
          // 原实现只把草稿内容灌进画布、dashboardId 原样保留——编辑会被
          // 自动保存（version 还是本地 stale 值）覆盖回 N 号仪表盘。
          setSearchParams({ id: DRAFT_SENTINEL }, { replace: true });
        })
        .finally(() => {
          if (loaded) setReady(true);
        });
      return;
    }
    loadDraft();
    setReady(true);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [dashboardId]);

  function loadDraft() {
    const saved = localStorage.getItem(biDraftStorageKey());
    if (saved) {
      try {
        setInitialSchema(JSON.parse(saved));
      } catch (error) {
        // 脏数据不阻塞页面：记原始错误，回落到内置演示 schema
        console.error("[bi-designer] 本地草稿解析失败，改用演示 schema", error);
        setInitialSchema(undefined);
      }
    }
  }

  const saveTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const clearTimer = () => {
    if (saveTimer.current) clearTimeout(saveTimer.current);
    saveTimer.current = null;
  };

  /** 防抖到期：按挂起记录分流（草稿同步落盘 / 服务端异步保存） */
  function firePendingSave() {
    const pending = pendingRef.current;
    saveTimer.current = null;
    pendingRef.current = null;
    if (!pending) return;
    if (pending.mode === "draft") {
      localStorage.setItem(biDraftStorageKey(), pending.payloadStr);
    } else if (pending.id) {
      void saveToServer(pending.id, pending.schema, pending.payloadStr);
    }
  }

  /** 立即清掉防抖尾窗（切目标 / 卸载时调用，尾部编辑不丢） */
  function flushPendingSave() {
    if (saveTimer.current) {
      clearTimeout(saveTimer.current);
      saveTimer.current = null;
    }
    if (pendingRef.current) {
      firePendingSave();
    }
  }

  const saveToServer = useCallback(
    (targetId: string, schema: BiDashboardSchema, payloadStr: string) => {
      setSaveStatus("saving");
      savePayload({
        id: targetId,
        version: versionRef.current,
        payload: payloadStr,
        chartCount: schema.charts?.length ?? 0,
        themeKey: schema.theme?.key ?? "",
      })
        .then(() => {
          versionRef.current += 1;
          baselineRef.current = payloadStr;
          setSaveStatus("saved");
        })
        .catch((error: Error) => {
          const msg = String(error?.message || "");
          if (
            msg.includes("modified by another session") ||
            msg.includes("CONFLICT")
          ) {
            // 他人已保存：刷新版本后继续自动保存（后续编辑会用新版本落盘）
            setSaveStatus("conflict");
            if (!conflictToasted.current) {
              conflictToasted.current = true;
              // message 弹层由 hook 的 options 里没有 App 上下文，这里用 alert-free 方案：状态条已示警
            }
            fetchBiDashboard(targetId)
              .then((row) => {
                versionRef.current = row.version ?? versionRef.current;
                setSaveStatus("idle");
              })
              .catch((refreshError: unknown) =>
                console.error("[bi-designer] 冲突后刷新版本失败", refreshError),
              );
          } else {
            console.error("[bi-designer] 自动保存失败", error);
            setSaveStatus("idle");
          }
        });
    },
    [savePayload],
  );

  const onSchemaChange = useCallback(
    (schema: BiDashboardSchema) => {
      const payloadStr = JSON.stringify(schema);
      if (realDashboardId) {
        // 首帧 emit = 加载内容的规范化形态，定为基线（原文与规范化串字符串永不相等，不能当基线）
        if (baselineRef.current === null) {
          baselineRef.current = payloadStr;
          return;
        }
        if (payloadStr === baselineRef.current) return;
        clearTimer();
        pendingRef.current = { mode: "server", id: realDashboardId, schema, payloadStr };
        saveTimer.current = setTimeout(firePendingSave, SAVE_DEBOUNCE_MS);
      } else {
        clearTimer();
        pendingRef.current = { mode: "draft", schema, payloadStr };
        saveTimer.current = setTimeout(firePendingSave, SAVE_DEBOUNCE_MS);
      }
    },
    [realDashboardId],
  );

  useEffect(() => {
    // 关页/刷新：只有草稿能同步落盘；服务端自动保存的 1.2s 尾窗在关页场景放弃
    // （在站内导航 / 换目标由 unmount 与目标切换 effect 的 flush 兜住）
    const onPageHide = () => {
      if (pendingRef.current?.mode === "draft") flushPendingSave();
    };
    window.addEventListener("pagehide", onPageHide);
    return () => {
      window.removeEventListener("pagehide", onPageHide);
      flushPendingSave();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const statusNode =
    realDashboardId && saveStatus !== "idle" ? (
      <span
        style={{
          fontSize: 12,
          // §2.1 语义文字档：暗色画布上 rgba(0,0,0,.45) 近乎隐形，#52c41a/#ff4d4f 不随主题联动
          color:
            saveStatus === "saved"
              ? "var(--gowind-success-text)"
              : saveStatus === "conflict"
                ? "var(--gowind-danger-text)"
                : "var(--gowind-secondary-text)",
        }}
      >
        {saveStatus === "saving" && t("statusSaving")}
        {saveStatus === "saved" && t("statusSaved")}
        {saveStatus === "conflict" && t("statusConflict")}
      </span>
    ) : null;

  // 更新缩略图：画布组合成 PNG → 上传抽稳定路径 → 回写 thumbnail 列。
  // 后端 List/Get 读侧现签公开 URL，列里存路径永不过期。草稿态无目标行，不提供。
  const handleUpdateThumbnail = useCallback(async () => {
    if (!realDashboardId) return;
    setThumbBusy(true);
    try {
      const dataUrl = captureBiThumbnail(rootRef.current);
      if (!dataUrl) {
        message.warning(t("thumbnailEmpty"));
        return;
      }
      const storagePath = await uploadBiThumbnail(dataUrl);
      if (!storagePath) {
        message.error(t("thumbnailFailed"));
        return;
      }
      await updateDashboard({ id: realDashboardId, values: { thumbnail: storagePath } });
      message.success(t("thumbnailUpdated"));
    } catch (error) {
      console.error("[bi-designer] 更新缩略图失败", error);
      message.error(t("thumbnailFailed"));
    } finally {
      setThumbBusy(false);
    }
  }, [realDashboardId, rootRef, message, t, updateDashboard]);

  const targetLabel = realDashboardId
    ? targetName || `#${realDashboardId}`
    : t("localDraft");

  return (
    <div
      ref={rootRef}
      style={{
        height: "100%",
        padding: "12px 16px",
        boxSizing: "border-box",
        display: "flex",
        flexDirection: "column",
      }}
    >
      <div
        style={{
          display: "flex",
          alignItems: "center",
          gap: 12,
          flexShrink: 0,
          paddingBottom: 8,
        }}
      >
        <span style={{ fontSize: 15, fontWeight: 600 }}>{targetLabel}</span>
        {statusNode}
        <span style={{ flex: 1 }} />
        {realDashboardId && (
          <Tooltip title={t("updateThumbnail")}>
            <Button
              size="small"
              icon={<PictureOutlined />}
              loading={thumbBusy}
              onClick={handleUpdateThumbnail}
            />
          </Tooltip>
        )}
        {realDashboardId && (
          <Button
            size="small"
            icon={<ReloadOutlined />}
            onClick={() => {
              window.location.href = `/bi/dashboard?id=${realDashboardId}`;
            }}
          >
            {t("preview")}
          </Button>
        )}
        <Tooltip title={isFullscreen ? t("exitFullscreen") : t("fullscreen")}>
          <Button
            size="small"
            icon={isFullscreen ? <FullscreenExitOutlined /> : <FullscreenOutlined />}
            onClick={toggle}
          />
        </Tooltip>
      </div>

      <div style={{ flex: 1, minHeight: 0 }}>
        {ready && (
          <BiDesignerReact
            // key 带数据源：换目标强制重挂载（initialSchema 是挂载快照，不回灌）
            key={`${realDashboardId ?? "draft"}`}
            demo={!initialSchema}
            env={{ resolvers: biResolvers }}
            initialSchema={initialSchema}
            onChange={onSchemaChange}
            style={{ height: "100%" }}
          />
        )}
      </div>
    </div>
  );
}
