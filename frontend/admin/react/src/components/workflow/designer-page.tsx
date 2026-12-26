import '@go-wind/flow-designer-react/style.css';
import './studio.css';
import { useEffect, useRef, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { App, Button, Empty, Segmented, Spin, Tag, Tooltip } from 'antd';
import {
  ArrowLeftOutlined,
  FullscreenExitOutlined,
  FullscreenOutlined,
  InfoCircleOutlined,
  SaveOutlined,
  SlidersOutlined,
} from '@ant-design/icons';
import { ApprovalTree, FlowDesigner } from '@go-wind/flow-designer-react';
import type { ApprovalTreeRef, FlowDesignerRef } from '@go-wind/flow-designer-react';
import type { DesignerDocument } from '@go-wind/flow-designer-core';
import { emptyTree, treeToDocument } from '@go-wind/flow-designer-core';
import { useI18n, usePageFullscreen, usePreferencesStore } from '@go-wind/admin-react';
import { apiClient } from '@/api/client';

interface WorkflowDefinitionDetail {
  id?: string | number;
  code?: string;
  version?: number;
  nodeConfig?: string;
  definitionStatus?: 'DRAFT' | 'ENABLED' | 'DISABLED';
  remark?: string;
}

/**
 * 流程设计器独立全屏工作室页（/workflow/designer?id=<id>）：
 * 放在 components/workflow/ 以避免被 pages/app eager glob 提前求值（bpmn-js 体积大）。
 */
export default function WorkflowDesignerPage() {
  const { t } = useI18n('workflow');
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { message } = App.useApp();
  const isDark = usePreferencesStore((s) => s.preferences.theme.mode === 'dark');

  const idParam = searchParams.get('id');
  const { rootRef, isFullscreen, toggle } = usePageFullscreen<HTMLDivElement>();

  const designerRef = useRef<FlowDesignerRef>(null);
  const treeRef = useRef<ApprovalTreeRef>(null);

  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [def, setDef] = useState<WorkflowDefinitionDetail | null>(null);
  const [doc, setDoc] = useState<DesignerDocument | null>(null);
  const [mode, setMode] = useState<'canvas' | 'tree'>('canvas');
  const [treeLocked, setTreeLocked] = useState<string | null>(null);
  const [panelCollapsed, setPanelCollapsed] = useState(false);

  const tRef = useRef(t);
  tRef.current = t;
  const messageRef = useRef(message);
  messageRef.current = message;

  useEffect(() => {
    if (!idParam) {
      setLoading(false);
      setDef(null);
      return;
    }
    let cancelled = false;
    setLoading(true);
    setTreeLocked(null);
    setMode('canvas');
    apiClient.workflowService
      .ListWorkflowDefinition({ page: 1, pageSize: 200, sorting: [] })
      .then((res) => {
        if (cancelled) return;
        const found = (res.items ?? []).find(
          (item: WorkflowDefinitionDetail) => String(item.id) === String(idParam),
        ) as WorkflowDefinitionDetail | undefined;
        if (!found) {
          setDef(null);
          setDoc(null);
          messageRef.current.error(tRef.current('loadFailed'));
          return;
        }
        setDef(found);
        if (found.nodeConfig) {
          try {
            setDoc(JSON.parse(found.nodeConfig) as DesignerDocument);
            return;
          } catch {
            // 坏 JSON 兜底为空白审批树，保证可继续编辑
          }
        }
        setDoc(treeToDocument(emptyTree(found.code ?? 'draft', found.code)));
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        console.error('load workflow definition failed', error);
        messageRef.current.error(error instanceof Error ? error.message : tRef.current('loadFailed'));
        setDef(null);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [idParam]);

  async function switchMode(next: 'canvas' | 'tree') {
    if (next === mode) return;
    if (next === 'tree') {
      try {
        const d = await designerRef.current?.getDocument(def?.code ?? '');
        if (d) setDoc(d);
      } catch (error: unknown) {
        console.error('export canvas document failed', error);
        message.error(error instanceof Error ? error.message : t('saveFailed'));
        return;
      }
    } else {
      setTreeLocked(null);
    }
    setMode(next);
  }

  async function save() {
    if (!def?.id) return;
    setSaving(true);
    try {
      const docOut =
        mode === 'canvas'
          ? await designerRef.current?.getDocument(def.code ?? '')
          : (treeRef.current?.getDocument() ?? doc);
      await apiClient.workflowService.UpdateWorkflowDefinition({
        id: String(def.id),
        data: { nodeConfig: JSON.stringify(docOut) },
        updateMask: 'nodeConfig',
      });
      message.success(t('saved'));
    } catch (error: unknown) {
      console.error('save workflow design failed', error);
      message.error(error instanceof Error ? error.message : t('saveFailed'));
    } finally {
      setSaving(false);
    }
  }

  const isDraft = def?.definitionStatus === 'DRAFT';

  return (
    <div
      ref={rootRef}
      className={
        'wf-studio' + (panelCollapsed ? ' wf-studio--panel-collapsed' : '')
      }
    >
      {/* 单行 52px Studio 顶栏 */}
      <div className="wf-studio__topbar">
        <div className="wf-studio__topbar-left">
          <Tooltip title={t('backToList')}>
            <Button
              type="text"
              icon={<ArrowLeftOutlined />}
              onClick={() => navigate('/workflow/approval-center')}
            />
          </Tooltip>
          <span className="wf-studio__topbar-divider" />
          <span className="wf-studio__title">
            {def ? `${def.code ?? ''}` : t('designerTitle')}
          </span>
          {def && (
            <>
              <Tag className="!m-0 !rounded-md !font-mono !text-xs">
                v{def.version ?? '?'}
              </Tag>
              <Tag
                color={
                  def.definitionStatus === 'ENABLED'
                    ? 'green'
                    : def.definitionStatus === 'DISABLED'
                      ? 'red'
                      : 'default'
                }
                variant="filled"
                className="!m-0 !rounded-md !text-xs"
              >
                {def.definitionStatus === 'ENABLED'
                  ? t('defEnabled')
                  : def.definitionStatus === 'DISABLED'
                    ? t('defDisabled')
                    : t('defDraft')}
              </Tag>
              <Tooltip title={isDraft ? t('draftEditableHint') : t('readOnlyHint')}>
                <InfoCircleOutlined
                  className="cursor-help text-xs"
                  style={{ color: 'var(--gowind-secondary-text)' }}
                />
              </Tooltip>
            </>
          )}
        </div>

        <div className="wf-studio__topbar-center">
          <Segmented
            size="small"
            value={mode}
            onChange={(v) => switchMode(v as 'canvas' | 'tree')}
            options={[
              { label: t('modeCanvas'), value: 'canvas' },
              { label: t('modeTree'), value: 'tree', disabled: !!treeLocked },
            ]}
          />
          {treeLocked && (
            <Tooltip title={treeLocked}>
              <InfoCircleOutlined
                className="text-xs"
                style={{ color: 'var(--ant-color-warning)' }}
              />
            </Tooltip>
          )}
        </div>

        <div className="wf-studio__topbar-right">
          {mode === 'canvas' && (
            <Tooltip title={t('togglePanel')}>
              <Button
                type={panelCollapsed ? 'default' : 'text'}
                icon={<SlidersOutlined />}
                onClick={() => setPanelCollapsed((v) => !v)}
              />
            </Tooltip>
          )}
          <Tooltip title={isFullscreen ? t('exitFullscreen') : t('fullscreen')}>
            <Button
              type="text"
              icon={isFullscreen ? <FullscreenExitOutlined /> : <FullscreenOutlined />}
              onClick={toggle}
            />
          </Tooltip>
          <Button
            type="primary"
            icon={<SaveOutlined />}
            loading={saving}
            disabled={!def || !isDraft}
            onClick={save}
          >
            {t('save')}
          </Button>
        </div>
      </div>

      {/* 全高画布主体 */}
      <div className="wf-studio__body">
        {loading ? (
          <div className="flex h-full items-center justify-center">
            <Spin size="large" />
          </div>
        ) : !def || !doc ? (
          <div className="flex h-full items-center justify-center">
            <Empty description={idParam ? t('loadFailed') : t('invalidId')} />
          </div>
        ) : mode === 'canvas' ? (
          <FlowDesigner
            ref={designerRef}
            document={doc}
            theme={isDark ? 'dark' : 'light'}
            height="100%"
          />
        ) : (
          <ApprovalTree
            ref={treeRef}
            document={doc}
            theme={isDark ? 'dark' : 'light'}
            height="100%"
            onChange={setDoc}
            onUnsupported={(reason) => {
              message.warning(reason);
              setTreeLocked(reason);
              setMode('canvas');
            }}
          />
        )}
      </div>
    </div>
  );
}
