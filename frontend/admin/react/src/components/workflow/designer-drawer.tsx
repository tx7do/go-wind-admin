import { App, Button, Drawer, Space } from 'antd';
import { useRef, useState } from 'react';
import { FlowDesigner } from '@go-wind/flow-designer-react';
import type { FlowDesignerRef } from '@go-wind/flow-designer-react';
// 设计器样式（bpmn-js/diagram-js/properties-panel，502kB）：包 exports 暴露
// ./style.css（0.2.3 起），宿主必须显式引入——缺失时属性面板裸 HTML 渲染。
import '@go-wind/flow-designer-react/style.css';
import { emptyTree, treeToDocument } from '@go-wind/flow-designer-core';
import { useI18n } from '@go-wind/admin-react';
import { apiClient } from '@/api/client';

/**
 * 设计器抽屉（React.lazy 按需加载——bpmn-js 体量大，不进首屏模块图）：
 * FlowDesigner document 加载 + getDocument → UpdateWorkflowDefinition nodeConfig
 * （仅 DRAFT 可编辑，服务端强校验）。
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
  const [saving, setSaving] = useState(false);

  async function save() {
    if (!def) return;
    setSaving(true);
    try {
      const doc = await designerRef.current?.getDocument(def.code);
      await apiClient.workflowService.UpdateWorkflowDefinition({
        id: String(def.id),
        data: { nodeConfig: JSON.stringify(doc) },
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

  const initialDoc = (() => {
    if (def?.nodeConfig) {
      try {
        return JSON.parse(def.nodeConfig);
      } catch {
        // 坏 JSON 落到空白树兜底（原始内容仍在服务端，保存覆盖前不会丢）
      }
    }
    // 空草稿（nodeConfig=''）给一棵初始审批树：设计器对 xml/document 双缺省
    // 不建实例，getDocument 会报 "no definitions loaded"（走查实录）——
    // 新建草稿的第一笔保存必须可用。
    return treeToDocument(emptyTree(def?.code ?? 'draft', def?.code));
  })();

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
          （实测塌到内容高 ~153px），须由宿主把它撑到画布容器全高 */}
      <style>{`.designer-fill .gwf-designer { height: 100%; }`}</style>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8, height: '100%' }}>
        <div data-gwf-canvas className="designer-fill" style={{ flex: 1, minHeight: 520 }}>
          <FlowDesigner ref={designerRef} document={initialDoc} height="100%" />
        </div>
      </div>
    </Drawer>
  );
};

export default DesignerDrawer;
