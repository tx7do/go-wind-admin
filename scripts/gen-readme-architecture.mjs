#!/usr/bin/env node
// Generator for the "core architecture in 30 seconds" diagram at the top of the three
// READMEs (README.md / README.en-US.md / README.ja-JP.md).
//
// The SVGs under docs/images/ are build output — do not hand-edit them. Change the copy
// or the layout here and re-run:
//
//   node scripts/gen-readme-architecture.mjs                    # rewrite the three SVGs
//   node scripts/gen-readme-architecture.mjs --check            # exit 1 if they are stale
//   node scripts/gen-readme-architecture.mjs --debug --out DIR  # diagnostic build only
//
// Slot widths are only estimated from the characters (no font metrics available to Node),
// so the --debug build (*.debug.svg) carries data-mw="…" on every <text> — the width its
// slot allots. A harness can compare that against getBBox().width under real fonts to
// catch overflow when the copy changes; the estimate alone throws on obvious overflow.

import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..');
const FILES = {
  'zh-CN': 'architecture.zh-CN.svg',
  'en-US': 'architecture.en-US.svg',
  'ja-JP': 'architecture.ja-JP.svg',
};

const argv = process.argv.slice(2);
const CHECK = argv.includes('--check');
const DEBUG = argv.includes('--debug');
const outFlag = argv[argv.indexOf('--out') + 1];
const OUT_DIR = argv.includes('--out') && outFlag && !outFlag.startsWith('--') ? outFlag : join(ROOT, 'docs', 'images');

// ---------------------------------------------------------------- copy (three languages)

// Runtime lane between the frontend and service bands; protocol names are universal.
const LANE = { rest: ['REST / JSON', ':7788'], sse: ['SSE /events', ':7789'] };

const I18N = {
  'zh-CN': {
    title: 'GoWind Admin 核心架构',
    desc: '一份 Protobuf 契约经 buf 同时生成 go-kratos 后端的 Go 服务桩与前端三选一的 TypeScript 客户端；请求依次经过 JWT 认证、租户闸门与鉴权引擎；数据层由 Ent Privacy 实现编译级多租户隔离。',
    layers: { fe: ['前端', '三选一'], ct: ['契约', '单一事实源'], sv: ['服务', '业务与安全'], da: ['数据', '隔离与存储'] },
    feCards: [['React 19', 'Ant Design V6'], ['Vue 3', 'Element Plus'], ['Vue 3', 'Vben · Ant Design Vue']],
    feNote: ['TypeScript + Vite · 契约生成的 TS 客户端 + @go-wind 机制包 · 选一套，另两套目录可删'],
    ctTitle: 'Protobuf',
    ctPath: 'backend/api/protos',
    ctChips: ['Go 服务桩', 'TS 客户端 ×3', 'OpenAPI / Swagger'],
    ctNote: ['buf 按领域生成：改一份 .proto，前后端产物同步再生'],
    genUp: '生成 TS 客户端与类型',
    genDown: '生成 Go 服务桩 + 参数校验',
    svTitle: 'go-kratos',
    svBadge: '单体即可 · 项目扩张后可无缝切换微服务',
    svLead: '请求管线',
    svChips: ['JWT 认证', '租户闸门', '鉴权引擎（Casbin / OPA 可切换）'],
    svNote: ['另内置 Asynq 异步任务 · 六类审计日志 · Lua / JS 脚本钩子'],
    toData: '请求上下文：用户 · 租户 · 数据范围',
    daTitle: 'Ent Privacy',
    daBadge: '编译级多租户隔离',
    daChips: ['读：自动注入 tenant_id 过滤', '写：Create 防伪造 · Update / Delete 注入租户谓词'],
    daNote: ['存储：PostgreSQL / MySQL · Redis · SeaweedFS（S3 对象存储）'],
  },
  'en-US': {
    title: 'GoWind Admin — core architecture',
    desc: 'One Protobuf contract is compiled by buf into the Go server stubs of the go-kratos backend and into TypeScript clients for each of the three frontends; requests pass JWT authentication, the tenant gate and the authorization engine; the data layer isolates tenants at compile time through Ent Privacy policies.',
    layers: { fe: ['Frontend', 'pick one'], ct: ['Contract', 'source of truth'], sv: ['Service', 'logic & security'], da: ['Data', 'tenant isolation'] },
    feCards: [['React 19', 'Ant Design V6'], ['Vue 3', 'Element Plus'], ['Vue 3', 'Vben · Ant Design Vue']],
    feNote: ['TypeScript + Vite · generated TS clients + @go-wind packages', 'Take one and delete the other two directories'],
    ctTitle: 'Protobuf',
    ctPath: 'backend/api/protos',
    ctChips: ['Go stubs', 'TS clients ×3', 'OpenAPI / Swagger'],
    ctNote: ['buf builds it all: edit one .proto, regenerate everything'],
    genUp: 'generates TS clients + types',
    genDown: 'generates Go stubs + validation',
    svTitle: 'go-kratos',
    svBadge: 'Monolith by default · switch to microservices seamlessly as you grow',
    svLead: 'Request path',
    svChips: ['JWT auth', 'Tenant gate', 'Authorization (Casbin / OPA, pluggable)'],
    svNote: ['Also built in: Asynq jobs · six audit-log types · Lua / JS script hooks'],
    toData: 'Request context: user · tenant · data scope',
    daTitle: 'Ent Privacy',
    daBadge: 'Compile-time tenant isolation',
    daChips: ['Read: tenant filter auto-injected', 'Write: tenant-safe Create, tenant-scoped Update / Delete'],
    daNote: ['Stores: PostgreSQL / MySQL · Redis · SeaweedFS (S3 object storage)'],
  },
  'ja-JP': {
    title: 'GoWind Admin コアアーキテクチャ',
    desc: '1 つの Protobuf 契約から buf が go-kratos バックエンドの Go サーバースタブと、3 つのフロントエンドそれぞれの TypeScript クライアントを生成します。リクエストは JWT 認証・テナントゲート・認可エンジンを通って業務ロジックに届き、データ層は Ent Privacy によるコンパイル時のマルチテナント分離を担います。',
    layers: { fe: ['フロントエンド', '3 択 1'], ct: ['契約', '唯一の情報源'], sv: ['サービス', 'ロジックと認可'], da: ['データ', '分離とストレージ'] },
    feCards: [['React 19', 'Ant Design V6'], ['Vue 3', 'Element Plus'], ['Vue 3', 'Vben · Ant Design Vue']],
    feNote: ['TypeScript + Vite · 契約から生成した TS クライアント + @go-wind パッケージ', '1 つ選べば残り 2 ディレクトリは削除可能'],
    ctTitle: 'Protobuf',
    ctPath: 'backend/api/protos',
    ctChips: ['Go スタブ', 'TS クライアント ×3', 'OpenAPI / Swagger'],
    ctNote: ['buf が一括生成。.proto を 1 つ編集すれば全成果物が再生成'],
    genUp: 'TS クライアントと型を生成',
    genDown: 'Go スタブとバリデーションを生成',
    svTitle: 'go-kratos',
    svBadge: 'モノリスで十分 · 拡張時はマイクロサービスへシームレスに移行',
    svLead: 'リクエスト経路',
    svChips: ['JWT 認証', 'テナントゲート', '認可エンジン: Casbin / OPA 切替可'],
    svNote: ['内蔵: Asynq 非同期タスク · 6 種の監査ログ · Lua / JS スクリプトフック'],
    toData: 'リクエストコンテキスト：ユーザー · テナント · データ範囲',
    daTitle: 'Ent Privacy',
    daBadge: 'コンパイル時のマルチテナント分離',
    daChips: ['読み取り: tenant_id フィルタを自動注入', '書き込み: Create のテナント偽装防止 · Update / Delete にテナント述語を注入'],
    daNote: ['ストレージ: PostgreSQL / MySQL · Redis · SeaweedFS（S3 互換オブジェクトストレージ）'],
  },
};

const FONTS = {
  'zh-CN': `-apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', 'Noto Sans CJK SC', sans-serif`,
  'ja-JP': `-apple-system, BlinkMacSystemFont, 'Segoe UI', 'Hiragino Kaku Gothic ProN', 'Hiragino Sans', 'Yu Gothic UI', 'Yu Gothic', 'Meiryo', 'Noto Sans CJK JP', sans-serif`,
  'en-US': `-apple-system, BlinkMacSystemFont, 'Segoe UI', 'Helvetica Neue', Arial, sans-serif`,
};
const MONO = `ui-monospace, 'SF Mono', SFMono-Regular, Menlo, Consolas, 'Liberation Mono', monospace`;

// ---------------------------------------------------------------- geometry (user units) and type

// 880 is about the width of a GitHub README column, so the diagram reads 1:1 on desktop.
const W = 880;
const PAD_X = 28;
const PAD_Y = 26;
const CW = W - PAD_X * 2; // full-width band
const PAD_R = 18; // right padding inside a band
const GAP = 42; // band gap: arrow + label
const BP = 16; // vertical padding inside a band
const RG = 10; // row gap inside a band
const CHIP_H = 30;
const CHIP_PAD = 11;
const CHIP_GAP = 8;
const CHIP_ROW_GAP = 8;
const TITLE_H = 28;
const CARD_H = 62;
const CARD_GAP = 14;
const NOTE_LH = 20;
const LANE_W = 196; // runtime lane on the right of the contract band
const CT_W = CW - 28 - LANE_W; // the contract band shares its row with the lane

// Font size per text class; weight 600 only where BOLD lists the class.
const FS = {
  't-label': 17, 't-role': 12.5, 't-title': 18, 't-card': 16.5, 't-card-sub': 13,
  't-chip': 13.5, 't-lead': 13, 't-note': 14, 't-mono': 12.5, 't-arrow': 13,
  't-lane': 13, 't-sep': 14,
};
const BOLD = new Set(['t-label', 't-title', 't-card']);

// ---------------------------------------------------------------- width estimation

// Rough per-character advance in em for a UI sans stack — enough to size slots and wrap
// rows, not a substitute for measuring the rendered result (see the header note).
const ADVANCE = {
  ' ': 0.28, i: 0.26, l: 0.24, j: 0.28, t: 0.36, f: 0.34, r: 0.4, m: 0.88, w: 0.78,
  A: 0.7, B: 0.66, C: 0.72, D: 0.74, E: 0.62, F: 0.59, G: 0.75, H: 0.76, I: 0.3, J: 0.52,
  K: 0.68, L: 0.56, M: 0.9, N: 0.76, O: 0.78, P: 0.64, Q: 0.78, R: 0.68, S: 0.64, T: 0.62,
  U: 0.74, V: 0.7, W: 1.0, X: 0.68, Y: 0.64, Z: 0.64,
  '.': 0.28, ',': 0.28, ':': 0.3, ';': 0.3, '(': 0.34, ')': 0.34, '/': 0.38, '+': 0.62,
  '-': 0.38, '_': 0.56, '@': 1.02, '#': 0.62, '%': 0.86, '×': 0.62, '·': 0.36, '=': 0.62,
  '→': 1.0, "'": 0.22, '!': 0.3, '?': 0.48, '[': 0.3, ']': 0.3, '|': 0.28, '~': 0.66,
  '*': 0.4, '&': 0.72,
};
function em(ch) {
  if (ADVANCE[ch] != null) return ADVANCE[ch];
  const c = ch.codePointAt(0);
  if (c >= 0x2e80 || (c >= 0x2000 && c < 0x2070)) return 1; // CJK, kana, fullwidth, dashes, ellipsis
  if (c < 0x80) return c >= 0x30 && c <= 0x39 ? 0.6 : c >= 0x61 ? 0.58 : 0.72;
  return 0.62;
}
// Estimated rendered width: 6% safety margin, plus 6% on Latin for weight 600.
function est(s, size, bold = false) {
  let w = 0;
  for (const ch of s) w += em(ch) * (bold && ch.codePointAt(0) < 0x2e80 ? 1.06 : 1);
  return w * size * 1.06;
}

// ---------------------------------------------------------------- renderer

function render(lang, debug = false) {
  const t = I18N[lang];
  const b = [];
  const n = (v) => String(Math.round(v * 100) / 100);
  const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  const rect = (x, y, w, h, cls, rx = 0) =>
    b.push(`<rect x="${n(x)}" y="${n(y)}" width="${n(w)}" height="${n(h)}" rx="${rx}" class="${cls}"/>`);
  const line = (x1, y1, x2, y2, cls) =>
    b.push(`<line x1="${n(x1)}" y1="${n(y1)}" x2="${n(x2)}" y2="${n(y2)}" class="${cls}"/>`);
  const path = (d, cls) => b.push(`<path d="${d}" class="${cls}"/>`);
  // mw = the width the text's slot allots; `extra` adds an accent class (e.g. " ct") so a
  // chip label can resolve the same --a custom property as its pill.
  const text = (x, y, s, cls, mw, anchor = 'start', extra = '') => {
    const w = est(s, FS[cls], BOLD.has(cls));
    if (w > mw) throw new Error(`[${lang}] text overflows its slot by estimate: "${s}" (${n(w)} > ${n(mw)})`);
    b.push(
      `<text x="${n(x)}" y="${n(y)}" text-anchor="${anchor}" class="${cls}${extra}"${debug ? ` data-mw="${n(mw)}"` : ''}>${esc(s)}</text>`,
    );
  };

  // Items laid left to right, wrapping to a new row once they no longer fit.
  const flow = (items, maxW) => {
    const rows = [[]];
    let used = 0;
    for (const it of items) {
      if (it.sep && rows.at(-1).length === 0) continue; // no leading arrow after a wrap
      const need = it.w + (rows.at(-1).length ? rows.at(-1).at(-1).gap : 0);
      if (rows.at(-1).length && used + need > maxW) {
        const row = rows.at(-1);
        if (row.at(-1).sep) used -= row.pop().w + row.at(-1).gap; // nor a trailing one
        rows.push([]);
        used = 0;
        if (it.sep) continue;
      }
      rows.at(-1).push(it);
      used += need;
    }
    return rows;
  };
  const chip = (s, gap = CHIP_GAP) => ({ s, w: Math.ceil(est(s, FS['t-chip']) + 2 * CHIP_PAD), gap });
  const SEP_W = Math.ceil(est('→', FS['t-sep'])); // arrow glyph between pipeline chips
  const pipeline = (list) =>
    list.flatMap((s, i) => (i ? [{ sep: true, s: '→', w: SEP_W, gap: 8 }, chip(s, 8)] : [chip(s, 8)]));
  const rowsH = (rows) => rows.length * CHIP_H + (rows.length - 1) * CHIP_ROW_GAP;
  const noteH = (lines) => lines.length * NOTE_LH;

  // ---- vertical layout (heights first: a band is drawn once its height is known)
  // The label column is only as wide as the language's longest layer name / role needs.
  const labelW = Math.ceil(
    Math.max(...Object.values(t.layers).flat().map((s, i) => est(s, i % 2 ? FS['t-role'] : FS['t-label'], i % 2 === 0))) + 42,
  );
  const innerW = CW - labelW - PAD_R; // content width of a full-width band
  const ctInnerW = CT_W - labelW - PAD_R;
  const cardW = Math.floor((innerW - 2 * CARD_GAP) / 3);
  const svLeadW = est(t.svLead, FS['t-lead']);
  const ctRows = flow(t.ctChips.map((s) => chip(s)), ctInnerW);
  const svRows = flow(pipeline(t.svChips), innerW - svLeadW - 12);
  const daRows = flow(t.daChips.map((s) => chip(s)), innerW);
  const H_FE = BP + CARD_H + RG + noteH(t.feNote) + BP;
  const H_CT = BP + TITLE_H + RG + rowsH(ctRows) + RG + noteH(t.ctNote) + BP;
  const H_SV = BP + TITLE_H + RG + rowsH(svRows) + RG + noteH(t.svNote) + BP;
  const H_DA = BP + TITLE_H + RG + rowsH(daRows) + RG + noteH(t.daNote) + BP;
  const Y_FE = PAD_Y;
  const Y_CT = Y_FE + H_FE + GAP;
  const Y_SV = Y_CT + H_CT + GAP;
  const Y_DA = Y_SV + H_SV + GAP;
  const H = Y_DA + H_DA + PAD_Y;

  // Band: a rounded surface card with a label column (accent bar + layer name + role)
  // on the left and content rows on the right. Returns the content origin.
  const band = (x, y, w, h, accent, [name, role], cls = 'band') => {
    rect(x, y, w, h, cls, 12);
    const by = y + (h - 42) / 2;
    rect(x + 16, by, 4, 42, `bar ${accent}`, 2);
    text(x + 30, by + 18, name, 't-label', labelW - 38);
    text(x + 30, by + 37, role, 't-role', labelW - 38);
    return x + labelW;
  };
  const titleRow = (x, top, title, tail) => {
    const tw = est(title, FS['t-title'], true);
    text(x, top + 20.5, title, 't-title', tw + 4);
    if (tail.path) text(x + tw + 8, top + 20.5, tail.path, 't-mono', tail.max - tw - 8);
    if (tail.badge) {
      const w = Math.ceil(est(tail.badge, FS['t-chip']) + 2 * CHIP_PAD);
      const bx = x + tw + 10;
      if (bx + w > x + tail.max) throw new Error(`[${lang}] badge runs past the band edge: "${tail.badge}"`);
      rect(bx, top + 2, w, TITLE_H - 4, `badge ${tail.accent}`, (TITLE_H - 4) / 2);
      text(bx + CHIP_PAD, top + 18.5, tail.badge, 't-chip', w - 2 * CHIP_PAD, 'start', ` ${tail.accent}`);
    }
  };
  const drawRows = (x, top, rows, accent) => {
    let y = top;
    for (const row of rows) {
      let xx = x;
      for (const it of row) {
        if (it.sep) {
          text(xx, y + CHIP_H / 2 + 5, it.s, 't-sep', it.w);
        } else {
          rect(xx, y, it.w, CHIP_H, `chip ${accent}`, CHIP_H / 2);
          text(xx + it.w / 2, y + CHIP_H / 2 + 5, it.s, 't-chip', it.w - 2 * CHIP_PAD, 'middle', ` ${accent}`);
        }
        xx += it.w + it.gap;
      }
      y += CHIP_H + CHIP_ROW_GAP;
    }
  };
  const notes = (x, top, lines, max) =>
    lines.forEach((l, i) => text(x, top + i * NOTE_LH + 14.5, l, 't-note', max));

  // Arrow along the vertical spine, label on its right. Dashed + open chevron marks a
  // build-time edge (code generation); solid + filled head a runtime one.
  const sideArrow = (x, y0, y1, up, kind, label, max) => {
    line(x, up ? y0 - 2 : y0 + 2, x, up ? y1 + 9 : y1 - 9, `l-${kind}`);
    path(
      up ? `M${x - 4.5},${y1 + 9} L${x},${y1 + 1} L${x + 4.5},${y1 + 9}` : `M${x - 4.5},${y1 - 9} L${x},${y1 - 1} L${x + 4.5},${y1 - 9}`,
      `h-${kind}`,
    );
    text(x + 12, (y0 + y1) / 2 + 4.7, label, 't-arrow', max);
  };
  // Runtime lane arrow with its label centred on the line (a halo hides the line behind it).
  const laneArrow = (x, y0, y1, down, lines, max) => {
    const base = down ? y1 - 9 : y1 + 9;
    line(x, down ? y0 + 2 : y0 - 2, x, base, 'l-run');
    path(`M${x - 5},${base} L${x + 5},${base} L${x},${down ? y1 - 1 : y1 + 1} Z`, 'h-run');
    const w = Math.max(...lines.map((l) => est(l, FS['t-lane']))) + 10;
    const mid = (y0 + y1) / 2;
    rect(x - w / 2, mid - 21, w, 42, 'halo', 5);
    lines.forEach((l, i) => text(x, mid + (i ? 14 : -4), l, 't-lane', max, 'middle'));
  };

  // ---- draw
  rect(0.5, 0.5, W - 1, H - 1, 'canvas', 14);

  const spineX = PAD_X + CT_W / 2;
  const laneX0 = PAD_X + CT_W + 28;
  sideArrow(spineX, Y_CT, Y_FE + H_FE, true, 'gen', t.genUp, laneX0 - 12 - (spineX + 12));
  sideArrow(spineX, Y_CT + H_CT, Y_SV, false, 'gen', t.genDown, laneX0 - 12 - (spineX + 12));
  sideArrow(spineX, Y_SV + H_SV, Y_DA, false, 'ctx', t.toData, W - PAD_X - 12 - (spineX + 12));
  laneArrow(laneX0 + LANE_W / 4, Y_FE + H_FE, Y_SV, true, LANE.rest, LANE_W / 2 - 12);
  laneArrow(laneX0 + (3 * LANE_W) / 4, Y_FE + H_FE, Y_SV, false, LANE.sse, LANE_W / 2 - 12);

  // frontend: three parallel cards (pick one), sharing the note below
  let x = band(PAD_X, Y_FE, CW, H_FE, 'fe', t.layers.fe);
  t.feCards.forEach(([name, sub], i) => {
    const cx = x + i * (cardW + CARD_GAP);
    rect(cx, Y_FE + BP, cardW, CARD_H, 'card', 10);
    text(cx + cardW / 2, Y_FE + BP + 28, name, 't-card', cardW - 20, 'middle');
    text(cx + cardW / 2, Y_FE + BP + 48, sub, 't-card-sub', cardW - 16, 'middle');
  });
  notes(x, Y_FE + BP + CARD_H + RG, t.feNote, innerW);

  // contract: single source of truth, fanned out into the chips below
  x = band(PAD_X, Y_CT, CT_W, H_CT, 'ct', t.layers.ct, 'band hl');
  titleRow(x, Y_CT + BP, t.ctTitle, { path: t.ctPath, max: ctInnerW });
  drawRows(x, Y_CT + BP + TITLE_H + RG, ctRows, 'ct');
  notes(x, Y_CT + BP + TITLE_H + RG + rowsH(ctRows) + RG, t.ctNote, ctInnerW);

  // service: request pipeline and what else ships inside
  x = band(PAD_X, Y_SV, CW, H_SV, 'sv', t.layers.sv);
  titleRow(x, Y_SV + BP, t.svTitle, { badge: t.svBadge, accent: 'sv', max: innerW });
  text(x, Y_SV + BP + TITLE_H + RG + CHIP_H / 2 + 5, t.svLead, 't-lead', svLeadW + 4);
  drawRows(x + svLeadW + 12, Y_SV + BP + TITLE_H + RG, svRows, 'sv');
  notes(x, Y_SV + BP + TITLE_H + RG + rowsH(svRows) + RG, t.svNote, innerW);

  // data: compile-time tenant isolation, then the stores behind it
  x = band(PAD_X, Y_DA, CW, H_DA, 'da', t.layers.da);
  titleRow(x, Y_DA + BP, t.daTitle, { badge: t.daBadge, accent: 'da', max: innerW });
  drawRows(x, Y_DA + BP + TITLE_H + RG, daRows, 'da');
  notes(x, Y_DA + BP + TITLE_H + RG + rowsH(daRows) + RG, t.daNote, innerW);

  return {
    height: H,
    svg: [
      `<?xml version="1.0" encoding="UTF-8"?>`,
      `<!-- Generated by scripts/gen-readme-architecture.mjs — edit that file, not this one. -->`,
      `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${n(H)}" class="arch" role="img">`,
      `  <title>${esc(t.title)}</title>`,
      `  <desc>${esc(t.desc)}</desc>`,
      `  <style>${css(lang)}</style>`,
      ...b.map((s) => `  ${s}`),
      `</svg>`,
      ``,
    ].join('\n'),
  };
}

// Light values follow docs/design-language.md (canvas / surface / border / text ramps and
// its "semantic colour used as text" tints); dark follows the dark neutral ramp.
//
// Theming rides on prefers-color-scheme inside the SVG. An SVG loaded through <img>
// evaluates that media query against the *embedding page's* used color-scheme, not the OS
// preference (measured in Chromium 159; the CSP `sandbox` header GitHub's raw host sends
// does not interfere). GitHub sets color-scheme on <html> in all three theme modes, so the
// diagram follows the viewer's GitHub theme. A host that declares none keeps the light
// palette — which is why the panel is opaque instead of transparent: the fallback is a
// legible light card, never dark ink on a dark page.
function css(lang) {
  const rules = {
    '.arch': `font-family:${FONTS[lang]}`,
    '.canvas, .band, .card, .chip, .badge, .bar': 'stroke-width:1',
    '.canvas': 'fill:var(--canvas);stroke:var(--border)',
    '.band': 'fill:var(--surface);stroke:var(--border)',
    '.band.hl': 'stroke:var(--ct-line)',
    '.card': 'fill:var(--well);stroke:var(--border-strong)',
    '.chip, .badge': 'fill:var(--a-bg)',
    '.bar': 'fill:var(--a)',
    '.fe': '--a:var(--fe);--a-bg:var(--fe-bg)',
    '.ct': '--a:var(--ct);--a-bg:var(--ct-bg)',
    '.sv': '--a:var(--sv);--a-bg:var(--sv-bg)',
    '.da': '--a:var(--da);--a-bg:var(--da-bg)',
    '.t-label, .t-title, .t-card': 'font-weight:600;fill:var(--fg)',
    '.t-label': `font-size:${FS['t-label']}px`,
    '.t-title': `font-size:${FS['t-title']}px`,
    '.t-card': `font-size:${FS['t-card']}px`,
    '.t-card-sub': `font-size:${FS['t-card-sub']}px;fill:var(--muted)`,
    '.t-role, .t-mono, .t-sep, .t-lead': 'fill:var(--muted)',
    '.t-role': `font-size:${FS['t-role']}px`,
    '.t-mono': `font-family:${MONO};font-size:${FS['t-mono']}px`,
    '.t-sep': `font-size:${FS['t-sep']}px`,
    '.t-chip, .t-lead, .t-arrow, .t-lane': 'font-weight:500',
    '.t-chip': `font-size:${FS['t-chip']}px;fill:var(--a)`,
    '.t-lead': `font-size:${FS['t-lead']}px`,
    '.t-arrow, .t-lane': `font-size:${FS['t-arrow']}px;fill:var(--fg2)`,
    '.t-note': `font-size:${FS['t-note']}px;fill:var(--fg2)`,
    '.l-gen, .l-ctx, .l-run': 'fill:none;stroke-linecap:round',
    '.l-gen': 'stroke:var(--ct);stroke-width:1.5;stroke-dasharray:5 4',
    '.l-ctx': 'stroke:var(--sv);stroke-width:1.5',
    '.l-run': 'stroke:var(--fg2);stroke-width:2',
    '.h-gen': 'fill:none;stroke:var(--ct);stroke-width:1.5;stroke-linecap:round;stroke-linejoin:round',
    '.h-ctx': 'fill:var(--sv)',
    '.h-run': 'fill:var(--fg2)',
    '.halo': 'fill:var(--canvas)',
  };
  const decl = (o) => Object.entries(o).map(([k, v]) => `${k}:${v}`).join(';');
  const light = decl({
    '--canvas': '#F7F9FC', '--surface': '#FFFFFF', '--well': '#F7F9FC',
    '--border': '#E5EAF2', '--border-strong': '#CFD8E6',
    '--fg': '#1F2937', '--fg2': '#374151', '--muted': '#676E7C',
    '--ct-line': 'rgba(0,98,214,.45)',
    '--fe': '#5B47C4', '--fe-bg': '#EFEBFC',
    '--ct': '#0062D6', '--ct-bg': '#E6F0FD',
    '--sv': '#334155', '--sv-bg': '#EEF2F7',
    '--da': '#0F766E', '--da-bg': '#E3F5F1',
  });
  const dark = decl({
    '--canvas': '#0B0F19', '--surface': '#111827', '--well': '#0B0F19',
    '--border': 'rgba(148,163,184,.28)', '--border-strong': 'rgba(148,163,184,.42)',
    '--fg': '#F8FAFC', '--fg2': '#E5EAF2', '--muted': '#8B949E',
    '--ct-line': 'rgba(82,155,255,.55)',
    '--fe': '#B7A3FF', '--fe-bg': 'rgba(183,163,255,.15)',
    '--ct': '#529BFF', '--ct-bg': 'rgba(82,155,255,.15)',
    '--sv': '#B4C0D4', '--sv-bg': 'rgba(148,163,184,.15)',
    '--da': '#2FD4BE', '--da-bg': 'rgba(47,212,190,.14)',
  });
  return [
    `.arch{${light};${rules['.arch']}}`,
    ...Object.entries(rules).slice(1).map(([sel, body]) => `${sel}{${body}}`),
    `@media (prefers-color-scheme: dark){.arch{${dark}}}`,
  ].join('');
}

// ---------------------------------------------------------------- entry

const existing = (file) => {
  try {
    return readFileSync(file, 'utf8');
  } catch {
    return null; // a missing file is just "not generated yet"
  }
};

for (const lang of Object.keys(FILES)) {
  const { svg, height } = render(lang, DEBUG);
  const name = DEBUG ? FILES[lang].replace(/\.svg$/, '.debug.svg') : FILES[lang];
  const file = join(OUT_DIR, name);
  if (CHECK && !DEBUG) {
    if (existing(file) !== svg) {
      console.error(`stale: ${FILES[lang]} — run node scripts/gen-readme-architecture.mjs`);
      process.exitCode = 1;
    }
    continue;
  }
  writeFileSync(file, svg);
  console.log(`wrote ${file} (880 × ${height})`);
}
