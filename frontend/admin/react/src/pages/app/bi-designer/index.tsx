import '@go-wind/bi-react/style.css';
import '@go-wind/bi-vue/style.css';
import './studio.css';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { App, Button, Form, Input, Popover, Switch, Tooltip } from 'antd';
import {
  ArrowLeftOutlined,
  EyeOutlined,
  FullscreenExitOutlined,
  FullscreenOutlined,
  LayoutOutlined,
  PictureOutlined,
  SaveOutlined,
  SettingOutlined,
  SlidersOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { BiDesignerReact } from '@go-wind/bi-react';
import { setBiLocale } from '@go-wind/bi-vue';
import type { BiDashboardSchema } from '@go-wind/bi-core';
import {
  fetchBiDashboard,
  useCreateBiDashboard,
  useSaveBiDashboardPayload,
  useUpdateBiDashboard,
} from '@/api/hooks/bi-dashboard';
import { useI18n, usePageFullscreen } from '@go-wind/admin-react';
import { biDraftStorageKey } from '@/utils/bi-draft';
import { biResolvers } from '@/utils/bi-resolvers';
import { captureBiThumbnail, uploadBiThumbnail } from '@/utils/bi-thumbnail';

const DRAFT_SENTINEL = 'draft';
const SAVE_DEBOUNCE_MS = 1200;

type SaveStatus = 'idle' | 'saving' | 'saved' | 'conflict';

interface PendingSave {
  mode: 'draft' | 'server';
  id?: string;
  schema: BiDashboardSchema;
  payloadStr: string;
}

interface MetaFormValues {
  name: string;
  code: string;
  remark: string;
  isEnabled: boolean;
  isPublic: boolean;
}

/**
 * BI 独立全屏工作室页（/bi/designer）：
 * - ?mode=create：新建模式，顶栏内联编辑名称 + 齿轮弹层配置编码/备注/启用/共享，点击「创建并保存」落库并切换 URL 到 ?id=<newId>
 * - ?id=N：编辑模式，支持防抖自动保存 + 手动保存 + 更新缩略图 + 预览 + 左右面板折叠 + 全屏
 * - 无 id / ?id=draft：本地草稿模式
 */
export default function BiDesignerPage() {
  const { t, i18n } = useI18n('biDashboard');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [searchParams, setSearchParams] = useSearchParams();
  const { message } = App.useApp();

  const idParam = searchParams.get('id');
  const isCreateMode = searchParams.get('mode') === 'create' && !idParam;
  const dashboardId = idParam && idParam !== '' && idParam !== '0' ? idParam : undefined;
  const realDashboardId = dashboardId === DRAFT_SENTINEL ? undefined : dashboardId;

  const { mutateAsync: savePayload } = useSaveBiDashboardPayload();
  const { mutateAsync: updateDashboard } = useUpdateBiDashboard();
  const { mutateAsync: createDashboard } = useCreateBiDashboard();

  const { rootRef, isFullscreen, toggle } = usePageFullscreen<HTMLDivElement>();

  const [ready, setReady] = useState(false);
  const [initialSchema, setInitialSchema] = useState<Partial<BiDashboardSchema> | undefined>();
  const [saveStatus, setSaveStatus] = useState<SaveStatus>('idle');
  const [savingManual, setSavingManual] = useState(false);
  const [thumbBusy, setThumbBusy] = useState(false);
  const [leftCollapsed, setLeftCollapsed] = useState(false);
  const [rightCollapsed, setRightCollapsed] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);

  // 基础信息（顶栏内联名称 + 齿轮 Popover 设置）
  const [meta, setMeta] = useState<MetaFormValues>({
    name: '',
    code: '',
    remark: '',
    isEnabled: true,
    isPublic: false,
  });

  const baselineRef = useRef<string | null>(null);
  const latestSchemaRef = useRef<BiDashboardSchema | null>(null);
  const versionRef = useRef(1);
  const pendingRef = useRef<PendingSave | null>(null);
  const saveTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    setBiLocale((i18n.language ?? 'zh-CN').startsWith('zh') ? 'zh-CN' : 'en-US');
  }, [i18n.language]);

  const clearTimer = () => {
    if (saveTimer.current) clearTimeout(saveTimer.current);
    saveTimer.current = null;
  };

  const saveToServer = useCallback(
    (targetId: string, schema: BiDashboardSchema, payloadStr: string) => {
      setSaveStatus('saving');
      savePayload({
        id: targetId,
        version: versionRef.current,
        payload: payloadStr,
        chartCount: schema.charts?.length ?? 0,
        themeKey: schema.theme?.key ?? '',
      })
        .then(() => {
          versionRef.current += 1;
          baselineRef.current = payloadStr;
          setSaveStatus('saved');
        })
        .catch((error: Error) => {
          const msg = String(error?.message || '');
          if (msg.includes('modified by another session') || msg.includes('CONFLICT')) {
            setSaveStatus('conflict');
            message.warning(t('saveConflict'));
            fetchBiDashboard(targetId)
              .then((row) => {
                versionRef.current = row.version ?? versionRef.current;
                setSaveStatus('idle');
              })
              .catch((refreshError: unknown) =>
                console.error('[bi-designer] 冲突后刷新版本失败', refreshError),
              );
          } else {
            console.error('[bi-designer] 自动保存失败', error);
            setSaveStatus('idle');
          }
        });
    },
    [savePayload, message, t],
  );

  function firePendingSave() {
    const pending = pendingRef.current;
    saveTimer.current = null;
    pendingRef.current = null;
    if (!pending) return;
    if (pending.mode === 'draft') {
      localStorage.setItem(biDraftStorageKey(), pending.payloadStr);
    } else if (pending.id) {
      void saveToServer(pending.id, pending.schema, pending.payloadStr);
    }
  }

  function flushPendingSave() {
    if (saveTimer.current) {
      clearTimeout(saveTimer.current);
      saveTimer.current = null;
    }
    if (pendingRef.current) {
      firePendingSave();
    }
  }

  useEffect(() => {
    flushPendingSave();
    setReady(false);
    setInitialSchema(undefined);
    baselineRef.current = null;
    latestSchemaRef.current = null;
    versionRef.current = 1;
    setSaveStatus('idle');

    if (realDashboardId) {
      let loaded = false;
      fetchBiDashboard(realDashboardId)
        .then((row) => {
          loaded = true;
          setMeta({
            name: row.name || '',
            code: row.code || '',
            remark: row.remark || '',
            isEnabled: row.isEnabled ?? true,
            isPublic: row.isPublic ?? false,
          });
          versionRef.current = row.version ?? 1;
          if (row.payload) {
            setInitialSchema(JSON.parse(row.payload));
          }
        })
        .catch((error: unknown) => {
          console.error('[bi-designer] 加载仪表盘失败，切换为本地草稿', error);
          setSearchParams({ id: DRAFT_SENTINEL }, { replace: true });
        })
        .finally(() => {
          if (loaded) setReady(true);
        });
      return;
    }

    if (isCreateMode) {
      setMeta({ name: '', code: '', remark: '', isEnabled: true, isPublic: false });
      setReady(true);
      return;
    }

    // 本地草稿
    const saved = localStorage.getItem(biDraftStorageKey());
    if (saved) {
      try {
        setInitialSchema(JSON.parse(saved));
      } catch (error) {
        console.error('[bi-designer] 本地草稿解析失败，改用演示 schema', error);
        setInitialSchema(undefined);
      }
    }
    setReady(true);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [dashboardId, isCreateMode]);

  const onSchemaChange = useCallback(
    (schema: BiDashboardSchema) => {
      latestSchemaRef.current = schema;
      const payloadStr = JSON.stringify(schema);
      if (realDashboardId) {
        if (baselineRef.current === null) {
          baselineRef.current = payloadStr;
          return;
        }
        if (payloadStr === baselineRef.current) return;
        clearTimer();
        pendingRef.current = { mode: 'server', id: realDashboardId, schema, payloadStr };
        saveTimer.current = setTimeout(firePendingSave, SAVE_DEBOUNCE_MS);
      } else if (!isCreateMode) {
        clearTimer();
        pendingRef.current = { mode: 'draft', schema, payloadStr };
        saveTimer.current = setTimeout(firePendingSave, SAVE_DEBOUNCE_MS);
      }
    },
    [realDashboardId, isCreateMode],
  );

  useEffect(() => {
    const onPageHide = () => {
      if (pendingRef.current?.mode === 'draft') flushPendingSave();
    };
    window.addEventListener('pagehide', onPageHide);
    return () => {
      window.removeEventListener('pagehide', onPageHide);
      flushPendingSave();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // 手动保存（新建态创建并切换 URL，编辑态保存元信息 + 最新画布 + 缩略图）
  const handleSave = useCallback(async () => {
    const trimmedName = meta.name.trim();
    const trimmedCode = meta.code.trim();
    if (!trimmedName) {
      message.warning(t('nameRequired'));
      return;
    }
    if (!trimmedCode) {
      message.warning(t('codeRequired'));
      setSettingsOpen(true);
      return;
    }
    const schema = latestSchemaRef.current;
    if (!schema) {
      message.warning(t('designerNotReady'));
      return;
    }
    const payload = JSON.stringify(schema);
    const chartCount = schema.charts?.length ?? 0;
    const themeKey = schema.theme?.key ?? '';

    let thumbnail: string | undefined;
    try {
      const dataUrl = captureBiThumbnail(rootRef.current);
      thumbnail = dataUrl ? (await uploadBiThumbnail(dataUrl)) ?? undefined : undefined;
    } catch (thumbError) {
      console.error('[bi-designer] 上传缩略图失败（不阻断保存）', thumbError);
    }

    setSavingManual(true);
    clearTimer();
    pendingRef.current = null;
    try {
      if (realDashboardId) {
        await updateDashboard({
          id: realDashboardId,
          values: {
            name: trimmedName,
            code: trimmedCode,
            remark: meta.remark,
            isEnabled: meta.isEnabled,
            isPublic: meta.isPublic,
            version: versionRef.current,
            payload,
            chartCount,
            themeKey,
            ...(thumbnail ? { thumbnail } : {}),
          },
        });
        versionRef.current += 1;
        baselineRef.current = payload;
        setSaveStatus('saved');
        message.success(t('updateSuccess'));
        queryClient.invalidateQueries({ queryKey: ['listBiDashboards'] });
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
        message.success(t('createSuccess'));
        queryClient.invalidateQueries({ queryKey: ['listBiDashboards'] });
        const newId = created?.id ?? created?.data?.id;
        if (newId) {
          setSearchParams({ id: String(newId) }, { replace: true });
        } else {
          navigate('/bi/manage');
        }
      }
    } catch (error: any) {
      console.error('[bi-designer] 保存失败', error);
      if (
        String(error?.message || '').includes('modified by another session') ||
        String(error?.message || '').includes('CONFLICT')
      ) {
        message.error(t('saveConflict'));
      } else {
        message.error(error?.message || t(realDashboardId ? 'updateFailed' : 'createFailed'));
      }
    } finally {
      setSavingManual(false);
    }
  }, [
    meta,
    realDashboardId,
    rootRef,
    message,
    t,
    updateDashboard,
    createDashboard,
    queryClient,
    setSearchParams,
    navigate,
  ]);

  const handleUpdateThumbnail = useCallback(async () => {
    if (!realDashboardId) return;
    setThumbBusy(true);
    try {
      const dataUrl = captureBiThumbnail(rootRef.current);
      if (!dataUrl) {
        message.warning(t('thumbnailEmpty'));
        return;
      }
      const storagePath = await uploadBiThumbnail(dataUrl);
      if (!storagePath) {
        message.error(t('thumbnailFailed'));
        return;
      }
      await updateDashboard({ id: realDashboardId, values: { thumbnail: storagePath } });
      message.success(t('thumbnailUpdated'));
    } catch (error) {
      console.error('[bi-designer] 更新缩略图失败', error);
      message.error(t('thumbnailFailed'));
    } finally {
      setThumbBusy(false);
    }
  }, [realDashboardId, rootRef, message, t, updateDashboard]);

  const settingsContent = (
    <div style={{ width: 280 }}>
      <Form layout="vertical" size="small">
        <Form.Item label={t('code')} required>
          <Input
            value={meta.code}
            placeholder={t('codePlaceholder')}
            onChange={(e) => setMeta((prev) => ({ ...prev, code: e.target.value }))}
          />
        </Form.Item>
        <Form.Item label={t('remark')}>
          <Input.TextArea
            rows={2}
            value={meta.remark}
            onChange={(e) => setMeta((prev) => ({ ...prev, remark: e.target.value }))}
          />
        </Form.Item>
        <div className="flex items-center justify-between pt-1">
          <div className="flex items-center gap-2">
            <span className="text-xs text-[color:var(--ant-color-text-secondary)]">
              {t('isEnabled')}
            </span>
            <Switch
              size="small"
              checked={meta.isEnabled}
              onChange={(checked) => setMeta((prev) => ({ ...prev, isEnabled: checked }))}
            />
          </div>
          <div className="flex items-center gap-2">
            <span className="text-xs text-[color:var(--ant-color-text-secondary)]">
              {t('isPublic')}
            </span>
            <Switch
              size="small"
              checked={meta.isPublic}
              onChange={(checked) => setMeta((prev) => ({ ...prev, isPublic: checked }))}
            />
          </div>
        </div>
      </Form>
    </div>
  );

  const statusColor =
    saveStatus === 'saved'
      ? 'var(--gowind-success-text)'
      : saveStatus === 'conflict'
        ? 'var(--gowind-danger-text)'
        : 'var(--gowind-secondary-text)';

  return (
    <div
      ref={rootRef}
      className={
        'bi-studio' +
        (leftCollapsed ? ' bi-studio--left-collapsed' : '') +
        (rightCollapsed ? ' bi-studio--right-collapsed' : '')
      }
    >
      {/* 单行 Studio 顶栏（释放纵向画布空间） */}
      <div className="bi-studio__topbar">
        <div className="bi-studio__topbar-left">
          <Tooltip title={t('backToManage')}>
            <Button
              type="text"
              icon={<ArrowLeftOutlined />}
              onClick={() => navigate('/bi/manage')}
            />
          </Tooltip>
          <span className="bi-studio__topbar-divider" />

          {realDashboardId || isCreateMode ? (
            <>
              <Input
                value={meta.name}
                placeholder={t('namePlaceholder')}
                className="bi-studio__title-input"
                variant="borderless"
                onChange={(e) => setMeta((prev) => ({ ...prev, name: e.target.value }))}
              />
              <Popover
                title={t('settings')}
                content={settingsContent}
                trigger="click"
                open={settingsOpen}
                onOpenChange={setSettingsOpen}
                placement="bottomLeft"
              >
                <Tooltip title={t('settings')}>
                  <Button type="text" icon={<SettingOutlined />} />
                </Tooltip>
              </Popover>
            </>
          ) : (
            <span className="text-sm font-semibold text-[color:var(--ant-color-text)]">
              {t('localDraft')}
            </span>
          )}

          {realDashboardId && saveStatus !== 'idle' && (
            <span className="bi-studio__status" style={{ color: statusColor }}>
              <span className="bi-studio__status-dot" />
              {saveStatus === 'saving' && t('statusSaving')}
              {saveStatus === 'saved' && t('statusSaved')}
              {saveStatus === 'conflict' && t('statusConflict')}
            </span>
          )}
          {isCreateMode && (
            <span className="bi-studio__status" style={{ color: 'var(--gowind-warning-text)' }}>
              <span className="bi-studio__status-dot" />
              {t('unsavedDraft')}
            </span>
          )}
        </div>

        <div className="bi-studio__topbar-right">
          <Tooltip title={t('toggleLeftPanel')}>
            <Button
              type={leftCollapsed ? 'default' : 'text'}
              icon={<LayoutOutlined />}
              onClick={() => setLeftCollapsed((v) => !v)}
            />
          </Tooltip>
          <Tooltip title={t('toggleRightPanel')}>
            <Button
              type={rightCollapsed ? 'default' : 'text'}
              icon={<SlidersOutlined />}
              onClick={() => setRightCollapsed((v) => !v)}
            />
          </Tooltip>
          <span className="bi-studio__topbar-divider" />

          {realDashboardId && (
            <>
              <Tooltip title={t('updateThumbnail')}>
                <Button
                  type="text"
                  icon={<PictureOutlined />}
                  loading={thumbBusy}
                  onClick={handleUpdateThumbnail}
                />
              </Tooltip>
              <Button
                icon={<EyeOutlined />}
                onClick={() => window.open(`/bi/dashboard?id=${realDashboardId}`, '_blank')}
              >
                {t('preview')}
              </Button>
            </>
          )}

          <Tooltip title={isFullscreen ? t('exitFullscreen') : t('fullscreen')}>
            <Button
              type="text"
              icon={isFullscreen ? <FullscreenExitOutlined /> : <FullscreenOutlined />}
              onClick={toggle}
            />
          </Tooltip>

          {(realDashboardId || isCreateMode) && (
            <Button
              type="primary"
              icon={<SaveOutlined />}
              loading={savingManual}
              onClick={handleSave}
            >
              {isCreateMode ? t('createAndSave') : t('save')}
            </Button>
          )}
        </div>
      </div>

      {/* 全高画布主体 */}
      <div className="bi-studio__body">
        {ready && (
          <BiDesignerReact
            key={`${realDashboardId ?? (isCreateMode ? 'create' : 'draft')}`}
            demo={isCreateMode || !initialSchema}
            env={{ resolvers: biResolvers }}
            initialSchema={initialSchema}
            onChange={onSchemaChange}
            style={{ height: '100%' }}
          />
        )}
      </div>
    </div>
  );
}
