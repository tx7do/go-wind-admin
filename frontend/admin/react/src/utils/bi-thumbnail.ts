/**
 * BI 仪表盘缩略图（宿主缝合层）：设计器画布 → PNG → 上传 → 稳定存储路径。
 *
 * 链路与形态约定（详见 docs/bi_dashboard.md「缩略图」一节）：
 * - 捕获：组合设计器画布内 `.bi-designer__card` 的卡片底色 + 标题文本 +
 *   ECharts canvas（纯 DOM 读 + 离屏 canvas 2D，零第三方依赖）；
 * - 上传：走 JSON+base64 的 /admin/v1/file/upload（multipart 是死路径），
 *   桶由后端按内容嗅探决定（客户端传的 bucketName 会被覆盖）；
 * - 落库：响应 publicUrl 是 30 天签名的临时 URL，**不能存列**——抽出其中的
 *   稳定存储路径（/bucket/object）落 thumbnail 列，后端 List/Get 读侧每次
 *   响应现签现发，缩略图永不过期。
 */
import { uploadFile } from '@/api/hooks/file-transfer';

/** 上传目录（后端会校验安全性并拼进对象名；桶按 MIME 嗅探服务端决定） */
const THUMBNAIL_DIRECTORY = 'bi/thumbnails';

/** 缩略图目标宽度（CSS 像素）：列表 72px 展示 + 预览灯箱可用，体积控制在几十 KB */
const CAPTURE_MAX_WIDTH = 520;

/**
 * 把设计器画布组合成 PNG dataURL。container 是包住设计器的宿主元素
 * （画布类名 .bi-designer__canvas 在 bi-vue 包内，属稳定契约）。
 * 画布不可见/无卡片时返回 null，由调用方提示。
 */
export function captureBiThumbnail(
  container: HTMLElement | null,
  maxWidth = CAPTURE_MAX_WIDTH,
): string | null {
  const canvasEl = container?.querySelector<HTMLElement>('.bi-designer__canvas');
  if (!canvasEl) return null;
  const cards = canvasEl.querySelectorAll<HTMLElement>('.bi-designer__card');
  if (!cards.length) return null;

  const root = canvasEl.getBoundingClientRect();
  if (root.width < 10 || root.height < 10) return null;

  const scale = Math.min(1, maxWidth / root.width);
  const out = document.createElement('canvas');
  out.width = Math.max(1, Math.round(root.width * scale));
  out.height = Math.max(1, Math.round(root.height * scale));
  const ctx = out.getContext('2d');
  if (!ctx) return null;
  ctx.scale(scale, scale);

  // 背景：沿祖先找第一个非透明底色（暗色主题下是深底，浅色是浅底）
  let bg = '';
  let el: HTMLElement | null = canvasEl;
  while (el && bg === '') {
    const c = getComputedStyle(el).backgroundColor;
    if (c && c !== 'rgba(0, 0, 0, 0)' && c !== 'transparent') bg = c;
    el = el.parentElement;
  }
  ctx.fillStyle = bg || '#ffffff';
  ctx.fillRect(0, 0, root.width, root.height);

  cards.forEach((card) => {
    const r = card.getBoundingClientRect();
    const x = r.left - root.left;
    const y = r.top - root.top;
    const cs = getComputedStyle(card);

    // 卡片底色圆角块（只画底，不描边——选中态的强调色边框不该进快照）
    ctx.save();
    const radius = parseFloat(cs.borderRadius) || 8;
    ctx.beginPath();
    if (typeof ctx.roundRect === 'function') {
      ctx.roundRect(x, y, r.width, r.height, radius);
    } else {
      ctx.rect(x, y, r.width, r.height);
    }
    if (cs.backgroundColor && cs.backgroundColor !== 'rgba(0, 0, 0, 0)') {
      ctx.fillStyle = cs.backgroundColor;
      ctx.fill();
    }
    ctx.restore();

    // 标题文本（编辑态/预览态都用 .bi-designer__card-title）
    const titleEl = card.querySelector<HTMLElement>('.bi-designer__card-title');
    if (titleEl) {
      const tr = titleEl.getBoundingClientRect();
      const tcs = getComputedStyle(titleEl);
      ctx.save();
      ctx.fillStyle = tcs.color;
      ctx.font = `${tcs.fontWeight} ${tcs.fontSize} ${tcs.fontFamily}`;
      ctx.textBaseline = 'middle';
      ctx.fillText(
        titleEl.textContent?.trim() ?? '',
        tr.left - root.left,
        tr.top - root.top + tr.height / 2,
      );
      ctx.restore();
    }

    // 图表本体（ECharts 渲染的 canvas，同源无污染可直接 drawImage）
    const chart = card.querySelector('canvas');
    if (chart) {
      const cr = chart.getBoundingClientRect();
      ctx.drawImage(chart, cr.left - root.left, cr.top - root.top, cr.width, cr.height);
    }
  });

  return out.toDataURL('image/png');
}

/**
 * 上传缩略图 dataURL，返回**稳定存储路径**（/bucket/object）。
 * publicUrl 是 30 天签名 URL，落库前必须抽回稳定路径——后端 List/Get
 * 读侧会按路径现签。上传失败/响应异常返回 null，调用方降级不阻断保存。
 */
export async function uploadBiThumbnail(dataUrl: string): Promise<string | null> {
  const blob = await (await fetch(dataUrl)).blob();
  const file = new File([blob], 'thumbnail.png', { type: 'image/png' });
  const resp = (await uploadFile('', THUMBNAIL_DIRECTORY, file)) as
    | { publicUrl?: string }
    | undefined;

  const url = resp?.publicUrl;
  if (!url) return null;

  if (url.includes('/admin/v1/file/image')) {
    const q = url.indexOf('?');
    if (q >= 0) {
      const path = new URLSearchParams(url.slice(q + 1)).get('path');
      if (path) return path;
    }
    return null;
  }
  return url;
}
