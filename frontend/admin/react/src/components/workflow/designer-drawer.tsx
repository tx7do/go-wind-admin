import { App, Button, Drawer, Space } from 'antd';
import { useRef, useState } from 'react';
import { FlowDesigner } from '@go-wind/flow-designer-react';
import type { FlowDesignerRef } from '@go-wind/flow-designer-react';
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
    if (!def?.nodeConfig) return undefined;
    try {
      return JSON.parse(def.nodeConfig);
    } catch {
      return undefined;
    }
  })();

  return (
    <Drawer
      title={`${t('designerTitle')} · ${def?.code ?? ''} v${def?.version ?? '?'}`}
      width="92%"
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
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8, height: '100%' }}>
        <div data-gwf-canvas style={{ flex: 1, minHeight: 520 }}>
          <FlowDesigner ref={designerRef} document={initialDoc} height="100%" />
        </div>
      </div>
    </Drawer>
  );
};

export default DesignerDrawer;
