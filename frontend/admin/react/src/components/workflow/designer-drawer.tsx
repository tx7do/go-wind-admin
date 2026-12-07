import { App, Button, Drawer, Segmented, Space } from 'antd';
import { useRef, useState } from 'react';
import { FlowDesigner, ApprovalTree } from '@go-wind/flow-designer-react';
import type { FlowDesignerRef, ApprovalTreeRef } from '@go-wind/flow-designer-react';
// 设计器样式（bpmn-js/diagram-js/properties-panel，502kB）：包 exports 暴露
// ./style.css（0.2.3 起），宿主必须显式引入——缺失时属性面板裸 HTML 渲染。
import '@go-wind/flow-designer-react/style.css';
import type { DesignerDocument } from '@go-wind/flow-designer-core';
import { emptyTree, treeToDocument } from '@go-wind/flow-designer-core';
import { useI18n } from '@go-wind/admin-react';
import { apiClient } from '@/api/client';

/**
 * 设计器抽屉（React.lazy 按需加载——bpmn-js 体量大，不进首屏模块图）：
 * 「画布 / 审批树」双视图切换（go-wind-flow 官方 demo 形态）——两视图共享
 * 同一 DesignerDocument，切换即换渲染器，保存链路完全复用
 * （getDocument → UpdateWorkflowDefinition nodeConfig，仅 DRAFT 可编辑，
 * 服务端强校验）。
 *
 * 视图切换语义：
 * - 画布→树：先 getDocument 取画布当前文档再卸载画布，树以该文档挂载；
 * - 树→画布：树编辑经 onChange 持续回写 state，画布以该文档重新挂载；
 * - 树表达不了的复杂拓扑（网关拓扑等）：ApprovalTree 抛 UnsupportedError
 *   → onUnsupported 提示原因并自动退回画布，同时禁掉树选项（回到画布时
 *   重置——画布侧改动后文档可能重新可树化）。
 *
 * 空草稿兜底：FlowDesigner/树对 xml/document 双缺省不建实例，getDocument
 * 会报 "no definitions loaded"——nodeConfig 空/坏 JSON 时给一棵 emptyTree
 * 初始审批树（新建草稿的第一笔保存必须可用）。
 */

export interface DesignerDrawerDef {
  id?: number;
  code?: string;
  version?: number;
  nodeConfig?: string;
}

export const DesignerDrawer = ({
  def,
  onClose,
  onSaved,
}: {
  def?: DesignerDrawerDef;
  onClose: () => void;
  onSaved: () => void;
}) => {
  const { t } = useI18n('workflow');
  const { message } = App.useApp();
  const designerRef = useRef<FlowDesignerRef>(null);
  const treeRef = useRef<ApprovalTreeRef>(null);
  const [saving, setSaving] = useState(false);

  // 双视图共享文档：挂载初值 = nodeConfig（或空白树兜底）；树编辑经
  // onChange 持续回写；画布编辑只在切走时经 getDocument 回写一次。
  const initialDoc = (() => {
    if (def?.nodeConfig) {
      try {
        return JSON.parse(def.nodeConfig) as DesignerDocument;
      } catch {
        // 坏 JSON 落到空白树兜底（原始内容仍在服务端，保存覆盖前不会丢）
      }
    }
    return treeToDocument(emptyTree(def?.code ?? 'draft', def?.code));
  })();
  const [doc, setDoc] = useState<DesignerDocument>(initialDoc);
  const [mode, setMode] = useState<'canvas' | 'tree'>('canvas');
  const [treeLocked, setTreeLocked] = useState<string | null>(null);

  async function switchMode(next: 'canvas' | 'tree') {
    if (next === mode) return;
    if (next === 'tree') {
      // 画布→树：先取画布当前文档再卸载画布（卸载后 getDocument 不可用）
      try {
        const d = await designerRef.current?.getDocument(def?.code ?? '');
        if (d) setDoc(d);
      } catch (error: unknown) {
        console.error('export canvas document failed', error);
        message.error(error instanceof Error ? error.message : t('saveFailed'));
        return;
      }
    } else {
      // 树→画布：回到画布时重置树锁定（画布侧改动后文档可能重新可树化）
      setTreeLocked(null);
    }
    setMode(next);
  }

  async function save() {
    if (!def) return;
    setSaving(true);
    try {
      // 画布模式走 getDocument(code)（画布内部文档最准）；树模式取树文档
      const docOut =
        mode === 'canvas'
          ? await designerRef.current?.getDocument(def.code ?? '')
          : treeRef.current?.getDocument() ?? doc;
      await apiClient.workflowService.UpdateWorkflowDefinition({
        id: String(def.id),
        data: { nodeConfig: JSON.stringify(docOut) },
        updateMask: 'nodeConfig',
      });
      message.success(t('saved'));
      onSaved();
    } catch (error: unknown) {
      console.error('save workflow design failed', error);
      message.error(error instanceof Error ? error.message : t('saveFailed'));
    } finally {
      setSaving(false);
    }
  }

  return (
    <Drawer
      title={`${t('designerTitle')} · ${def?.code ?? ''} v${def?.version ?? '?'}`}
      size="92%"
      open={def !== undefined}
      onClose={onClose}
      destroyOnHidden
      footer={
        <div style={{ textAlign: 'right' }}>
          <Space>
            <span style={{ color: 'var(--ant-color-text-tertiary)', fontSize: 12 }}>
              {t('draftEditableHint')}
            </span>
            <Button type="primary" loading={saving} onClick={save}>
              {t('save')}
            </Button>
          </Space>
        </div>
      }
    >
      {/* gwf-designer 根节点无内置高度：height="100%" 对 auto 父级塌陷
          （实测塌到内容高 ~153px），须由宿主把首个子元素撑到画布容器全高 */}
      <style>{`.designer-fill > * { height: 100%; }`}</style>
      <div style={{ display: 'flex', flexDirection: 'column', height: '100%', gap: 8 }}>
        <div>
          <Segmented
            value={mode}
            onChange={(v) => switchMode(v as 'canvas' | 'tree')}
            options={[
              { label: t('modeCanvas'), value: 'canvas' },
              { label: t('modeTree'), value: 'tree', disabled: !!treeLocked },
            ]}
          />
          {treeLocked && (
            <span style={{ marginLeft: 8, color: 'var(--ant-color-text-tertiary)', fontSize: 12 }}>
              {treeLocked}
            </span>
          )}
        </div>
        <div data-gwf-canvas className="designer-fill" style={{ flex: 1, minHeight: 480 }}>
          {mode === 'canvas' ? (
            <FlowDesigner ref={designerRef} document={doc} height="100%" />
          ) : (
            <ApprovalTree
              ref={treeRef}
              document={doc}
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
    </Drawer>
  );
};

export default DesignerDrawer;
