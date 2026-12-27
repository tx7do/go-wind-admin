import { useRef, useState } from 'react';
import { App, Button, Empty, Modal, Select, Space, Spin } from 'antd';
import { PrinterOutlined, FilePdfOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { printservicev1_PrintTemplate as PrintTemplate } from '@/api/generated/admin/service/v1';
import { apiClient } from '@/api/client';
import { fetchListPrintTemplates } from '@/api/hooks/print-template';
import { renderHtmlPages, browserCodeRenderer } from '@go-wind/print-core/browser';
import { getPaperDimensions } from '@go-wind/print-core/designer';
import { PaginationQuery } from '@go-wind/admin-react';
import DOMPurify from 'dompurify';

/**
 * 行打印定式（docs/print_template.md §5）：任意列表行接入打印能力的统一入口。
 *
 * 用法：页面里 `const { node, print } = usePrintTemplateDialog();`，
 * JSX 放 `{node}`，行动作里 `print('system/user', record)`。
 *
 * 模板匹配：优先取 resourceKey 精确相等且启用的模板；没有则回退"通用模板"
 * （resourceKey 为空的行）；仍无则显示空态引导到打印模板页。
 */
export function usePrintTemplateDialog() {
  const { modal } = App.useApp();
  const [open, setOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [templates, setTemplates] = useState<PrintTemplate[]>([]);
  const [selectedId, setSelectedId] = useState<string | undefined>();
  const [rendering, setRendering] = useState(false);
  const frameRef = useRef<HTMLIFrameElement>(null);
  const lastHtmlRef = useRef<string>('');
  const lastTemplateRef = useRef<PrintTemplate | null>(null);
  const printDataRef = useRef<any>({});
  const batchCountRef = useRef(1);

  const { t } = useTranslation('printTemplate');

  /** 拉取资源可用模板：精确绑定优先，回退通用（resourceKey 为空） */
  const loadTemplates = async (resourceKey: string) => {
    const resp = await fetchListPrintTemplates(
      new PaginationQuery({ paging: { page: 1, pageSize: 100 } }),
    );
    const enabled = (resp.items || []).filter((item) => item.isEnabled !== false);
    const exact = enabled.filter((item) => item.resourceKey === resourceKey);
    const generic = enabled.filter((item) => !item.resourceKey);
    // 有精确绑定模板时不再混入空白通用模板；仅在无精确匹配时回退通用
    return exact.length > 0 ? exact : generic;
  };

  /** 收集模板 formatter 中的 {field} 占位键，确保缺失的可选字段回填为空串而非原样输出 {field} */
  const fillMissingFields = (tplObj: any, data: any) => {
    const keys = new Set<string>();
    const visit = (elements: any[]) => {
      for (const el of elements || []) {
        const fmt = el?.options?.formatter;
        if (typeof fmt === 'string') {
          for (const m of fmt.matchAll(/\{([a-zA-Z0-9_.]+)\}/g)) {
            if (m[1]) keys.add(m[1]);
          }
        }
      }
    };
    visit(tplObj?.elements);
    visit(tplObj?.header?.elements);
    visit(tplObj?.footer?.elements);
    const patchRow = (row: Record<string, unknown>) => {
      const next = { ...row };
      for (const k of keys) {
        if (!k.includes('.') && (next[k] === undefined || next[k] === null)) {
          next[k] = '';
        }
      }
      return next;
    };
    return Array.isArray(data) ? data.map((r) => patchRow(r || {})) : patchRow(data || {});
  };

  /** 渲染当前选中模板到 iframe（两遍渲染：测量→分页→HTML），产物留存供服务端 PDF 复用 */
  const renderPreview = async (tpl: PrintTemplate) => {
    setRendering(true);
    try {
      const tplObj = JSON.parse(tpl.payload || '{}');
      const result = await renderHtmlPages(
        tplObj,
        fillMissingFields(tplObj, printDataRef.current),
        window.location.origin,
        browserCodeRenderer,
      );
      lastHtmlRef.current = result.html;
      lastTemplateRef.current = tpl;
      // 等 iframe 挂载完成再写文档
      window.setTimeout(() => {
        const doc = frameRef.current?.contentWindow?.document;
        if (doc) {
          doc.open();
          doc.write(DOMPurify.sanitize(result.html));
          doc.close();
          // 纸张永远是白底黑字（暗黑模式下 iframe 透明会透出深色底，导致黑字隐形）
          doc.documentElement.style.colorScheme = 'light';
          doc.documentElement.style.background = '#ffffff';
          if (doc.body) {
            doc.body.style.background = '#ffffff';
            doc.body.style.color = '#111827';
          }
        }
        setRendering(false);
      }, 80);
    } catch (e) {
      setRendering(false);
      modal.error({ title: t('renderFailed'), content: (e as Error).message });
    }
  };

  const print = async (resourceKey: string, rowsOrRow: Record<string, unknown> | Record<string, unknown>[]) => {
    // 单行与批量（数组）同入口：内核 renderHtmlPages 原生支持数据数组（份间分页合并单文档）
    const isArray = Array.isArray(rowsOrRow);
    printDataRef.current = isArray ? rowsOrRow : { ...(rowsOrRow as Record<string, unknown>) };
    batchCountRef.current = isArray ? rowsOrRow.length : 1;
    setOpen(true);
    setLoading(true);
    setTemplates([]);
    setSelectedId(undefined);
    try {
      const list = await loadTemplates(resourceKey);
      setTemplates(list);
      if (list.length > 0) {
        setSelectedId(list[0].id);
        await renderPreview(list[0]);
      }
    } catch (e) {
      modal.error({ title: t('renderFailed'), content: (e as Error).message });
    } finally {
      setLoading(false);
    }
  };

  const handleSelect = async (id: string) => {
    setSelectedId(id);
    const tpl = templates.find((item) => item.id === id);
    if (tpl) await renderPreview(tpl);
  };

  const handlePrint = () => {
    frameRef.current?.contentWindow?.print();
  };

  /** 服务端 PDF（M3 输出链）：当前预览 HTML → 后端 Chromium PrintToPDF → 下载。
   *  与浏览器打印同源同引擎（同一份 HTML），纸张按模板 paperSize 结算。 */
  const handleServerPdf = async () => {
    const html = lastHtmlRef.current;
    const tpl = lastTemplateRef.current;
    if (!html || !tpl) return;
    try {
      let payloadTpl: any = {};
      try {
        payloadTpl = JSON.parse(tpl.payload || '{}');
      } catch {
        /* 保底 A4 */
      }
      const dims = getPaperDimensions(payloadTpl);
      const resp = await apiClient.printTemplateService.RenderPdf({
        html,
        filename: (tpl.code || 'print') + '-' + Date.now(),
        paperWidthMm: dims.width,
        paperHeightMm: dims.height,
        landscape: false,
        background: true,
        // 输出链 v2：把行数据一并上送，服务端才有 print_template.render 钩子的挂点
        templateCode: tpl.code,
        printData: JSON.stringify(printDataRef.current),
      });
      // protojson：bytes 字段为 base64 字符串
      const bin = atob(resp.pdf as unknown as string);
      const bytes = new Uint8Array(bin.length);
      for (let i = 0; i < bin.length; i += 1) bytes[i] = bin.charCodeAt(i);
      const blob = new Blob([bytes], { type: 'application/pdf' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = resp.filename || 'print.pdf';
      a.click();
      URL.revokeObjectURL(url);
    } catch (e) {
      modal.error({ title: t('serverPdfFailed'), content: (e as Error).message });
    }
  };

  const node = (
    <Modal
      title={batchCountRef.current > 1 ? `${t('printTitle')} · ${t('batchCount', { count: batchCountRef.current })}` : t('printTitle')}
      open={open}
      onCancel={() => setOpen(false)}
      width="78%"
      footer={
        <Space>
          {templates.length > 0 && (
            <Select
              value={selectedId}
              onChange={handleSelect}
              style={{ minWidth: 220 }}
              options={templates.map((item) => ({
                value: item.id,
                label: item.name || item.code || String(item.id),
              }))}
            />
          )}
          <Button
            type="primary"
            icon={<PrinterOutlined />}
            disabled={templates.length === 0}
            onClick={handlePrint}
          >
            {t('print')}
          </Button>
          <Button
            icon={<FilePdfOutlined />}
            disabled={templates.length === 0 || rendering}
            onClick={handleServerPdf}
          >
            {t('serverPdf')}
          </Button>
        </Space>
      }
    >
      {loading ? (
        <div style={{ padding: 32, textAlign: 'center' }}>
          <Spin />
        </div>
      ) : templates.length === 0 ? (
        <Empty description={t('noTemplate')} style={{ padding: 32 }}>
          {/* #999 白底对比度仅 2.85 < 4.5，且暗色不可读；走语义文字档 */}
          <span style={{ color: 'var(--gowind-secondary-text)' }}>{t('noTemplateHint')}</span>
        </Empty>
      ) : (
        <div style={{ height: '64vh', background: 'var(--ant-color-bg-layout)', overflow: 'auto', position: 'relative', padding: 16 }}>
          {rendering && (
            <div style={{ position: 'absolute', inset: 0, zIndex: 2, display: 'flex', alignItems: 'center', justifyContent: 'center', background: 'color-mix(in srgb, var(--ant-color-bg-container) 60%, transparent)' }}>
              <Spin />
            </div>
          )}
          <iframe
            ref={frameRef}
            title="print-preview"
            style={{
              width: '100%',
              height: '100%',
              border: 'none',
              background: '#ffffff',
              colorScheme: 'light',
              borderRadius: 6,
              boxShadow: '0 4px 20px rgba(0, 0, 0, 0.22)',
            }}
          />
        </div>
      )}
    </Modal>
  );

  return { node, print };
}
