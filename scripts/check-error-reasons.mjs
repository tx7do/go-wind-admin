#!/usr/bin/env node
// Error-reason <-> i18n mirror check across the three frontends.
//
// The backend throws kratos errors whose `reason` is the name of a value in
// one of the proto `*ErrorReason` enums (backend/api/protos/**/*_error.proto,
// HTTP status in the `(errors.code)` option). `make ts` already generates
// those enums into all three frontends, but nothing generates their
// user-facing text: each frontend resolves `reason` through its own
// hand-maintained i18n table —
//
//   react        src/locales/<lng>/_core/errors.json    errors:reason.<REASON>
//   vue-element  src/locales/<lng>/common.json          common.request.reason.<REASON>
//   vue-vben     src/locales/langs/<lng>/ui.json       ui.request.reason.<REASON>
//
// (react: bootstrap.ts getErrorMsg; vue-vben: bootstrap.ts getErrorMsg;
// vue-element: createI18nGetErrorMsg in @go-wind/admin-element.)
//
// They drift in every direction: a reason added to the proto without text
// degrades to the generic "unknown error" toast; a key left behind after a
// reason is renamed or never shipped is dead; and the three tables quietly
// disagree on wording. protoc-gen-openapi drops the error enums (no message
// references them), so openapi.yaml cannot serve as the source — this check
// reads the proto directly.
//
// It enforces, per frontend table and locale:
//   1. Coverage — every proto reason has a key, and no key exists that the
//      backend can never emit.
//   2. No placeholders — a value equal to its own reason name is the marker
//      --write leaves when it had no text to copy; it must be translated.
//   3. Wording parity — the three frontends carry the same text for a given
//      reason and locale, except where a difference is registered in
//      WORDING_OVERRIDES.
//   4. Resolver pins — the in-repo resolvers still look the tables up where
//      this check reads them (a silently renamed namespace would turn every
//      error into "unknown error" while this check stayed green).
//
// Usage: node scripts/check-error-reasons.mjs          check only (CI)
//        node scripts/check-error-reasons.mjs --write  add missing keys (text copied
//                                                      from a sibling table that has it, else zh-CN from the
//                                                      proto comment) and drop dead keys, then report
//                                                      what still needs a human

import { existsSync, readFileSync, readdirSync, statSync, writeFileSync } from 'node:fs';

const PROTOS = 'backend/api/protos';
// 与三端 UI 语言包及后端 DefaultLanguages 保持一致：新增语言须三端同时落表
const LOCALES = ['zh-CN', 'en-US', 'zh-TW', 'ja-JP', 'ko-KR', 'es-ES', 'fr-FR'];

const TABLES = [
  {
    id: 'react',
    file: (lng) => `frontend/admin/react/src/locales/${lng}/_core/errors.json`,
    path: ['reason'],
  },
  {
    id: 'vue-element',
    file: (lng) => `frontend/admin/vue-element/src/locales/${lng}/common.json`,
    path: ['request', 'reason'],
  },
  {
    id: 'vue-vben',
    file: (lng) => `frontend/admin/vue-vben/src/locales/langs/${lng}/ui.json`,
    path: ['request', 'reason'],
  },
];

// Deliberate per-frontend wording differences, pinned as-is. Register a
// reason here only with the reason for the difference; everything else must
// read identically in all three frontends.
const WORDING_OVERRIDES = {};

// Resolvers that live in this repo: each must still address its table by the
// namespace and key shape this check reads. The vue-element resolver ships in
// @go-wind/admin-element and cannot be pinned from here.
const RESOLVER_PINS = [
  {
    frontend: 'react',
    file: 'frontend/admin/react/src/bootstrap.ts',
    patterns: [/ns: 'errors'/, /`reason\.\$\{reason\}`/],
  },
  {
    frontend: 'vue-vben',
    file: 'frontend/admin/vue-vben/src/bootstrap.ts',
    patterns: [/'ui\.request\.'/, /`reason\.\$\{reason\}`/],
  },
];

// ---------------------------------------------------------------- proto

function walk(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const p = `${dir}/${name}`;
    if (statSync(p).isDirectory()) walk(p, out);
    else if (name.endsWith('.proto')) out.push(p);
  }
  return out;
}

// A comment is user-facing text unless it is only the HTTP status section
// label ("// 404"); a label sharing the line with text ("// 404 user text")
// is stripped to the text.
function commentText(comment) {
  if (!comment) return null;
  const text = comment.replace(/^[:：]\s*/, '').replace(/^\d{3}\s+/, '').trim();
  return text === '' || /^\d+$/.test(text) ? null : text;
}

function collectReasons() {
  const reasons = new Map(); // name -> { httpCodes: Map<code, enums[]>, comments[] }
  for (const file of walk(PROTOS)) {
    const lines = readFileSync(file, 'utf8').split(/\r?\n/);
    let enumName = null;
    let leading = []; // comment lines directly above the current line
    for (const line of lines) {
      const trimmed = line.trim();
      const comment = /^\/\/\s?(.*)$/.exec(trimmed);
      if (comment) {
        leading.push(comment[1]);
        continue;
      }
      const enumOpen = /^enum\s+(\w+)\s*\{/.exec(trimmed);
      if (enumOpen) {
        enumName = enumOpen[1];
        leading = [];
        continue;
      }
      if (trimmed.startsWith('}')) {
        enumName = null;
        leading = [];
        continue;
      }
      const value =
        /^([A-Z][A-Z0-9_]*)\s*=\s*-?\d+\s*\[\s*\(errors\.code\)\s*=\s*(\d+)\s*\]\s*;?\s*(?:\/\/\s?(.*))?$/.exec(
          trimmed,
        );
      if (value && enumName) {
        const [, name, httpCode, trailing] = value;
        const entry = reasons.get(name) ?? { httpCodes: new Map(), comments: [] };
        const enums = entry.httpCodes.get(Number(httpCode)) ?? [];
        if (!enums.includes(enumName)) enums.push(enumName);
        entry.httpCodes.set(Number(httpCode), enums);
        const text = commentText(trailing) ?? leading.map(commentText).filter(Boolean).at(-1);
        if (text && !entry.comments.includes(text)) entry.comments.push(text);
        reasons.set(name, entry);
      }
      leading = [];
    }
  }
  return reasons;
}

// ---------------------------------------------------------------- tables

function loadTable(table, locale) {
  const file = table.file(locale);
  if (!existsSync(file)) return { exists: false, file, text: null, data: null, map: null };
  const text = readFileSync(file, 'utf8');
  const data = JSON.parse(text);
  let node = data;
  for (const key of table.path) node = node?.[key];
  return {
    exists: true,
    file,
    text,
    data,
    map: node && typeof node === 'object' && !Array.isArray(node) ? node : null,
  };
}

function loadAll() {
  const loaded = {};
  for (const table of TABLES) {
    loaded[table.id] = {};
    for (const locale of LOCALES) loaded[table.id][locale] = loadTable(table, locale);
  }
  return loaded;
}

function serialize(original, data) {
  const indent = original ? /\n([ \t]+)"/.exec(original)?.[1] ?? '  ' : '  ';
  const out = JSON.stringify(data, null, indent);
  return original?.endsWith('\n') ? `${out}\n` : out;
}

// ---------------------------------------------------------------- check

function check(reasons, loaded) {
  const problems = [];

  for (const [name, entry] of reasons) {
    if (entry.httpCodes.size > 1) {
      const detail = [...entry.httpCodes].map(([code, enums]) => `${enums.join('/')}=${code}`).join(', ');
      problems.push(`reason ${name} carries conflicting HTTP codes across enums: ${detail}`);
    }
  }

  for (const table of TABLES) {
    for (const locale of LOCALES) {
      const { exists, file, map } = loaded[table.id][locale];
      const tag = `[${table.id}/${locale}]`;
      if (!exists) {
        problems.push(`${tag} table missing at ${file}`);
        continue;
      }
      if (!map) {
        problems.push(`${tag} no ${table.path.join('.')} object in ${file}`);
        continue;
      }
      const missing = [...reasons.keys()].filter((name) => !(name in map));
      const dead = Object.keys(map).filter((key) => !reasons.has(key));
      const placeholders = Object.keys(map).filter((key) => map[key] === key);
      if (missing.length) problems.push(`${tag} missing ${missing.length}: ${missing.join(', ')}`);
      if (dead.length) problems.push(`${tag} dead ${dead.length} (backend never emits): ${dead.join(', ')}`);
      if (placeholders.length) problems.push(`${tag} untranslated placeholder ${placeholders.length}: ${placeholders.join(', ')}`);
    }
  }

  for (const locale of LOCALES) {
    const present = TABLES.filter((table) => loaded[table.id][locale].map);
    for (const name of reasons.keys()) {
      if (name in WORDING_OVERRIDES) continue;
      const texts = present
        .map((table) => loaded[table.id][locale].map[name])
        .filter((text) => text != null);
      if (new Set(texts).size > 1) {
        const detail = present
          .map((table) => `${table.id}=「${loaded[table.id][locale].map[name]}」`)
          .join('  ');
        problems.push(`[${locale}] ${name} wording differs: ${detail}`);
      }
    }
  }

  for (const pin of RESOLVER_PINS) {
    const missing = pin.patterns.filter((pattern) => !pattern.test(readFileSync(pin.file, 'utf8')));
    for (const pattern of missing) {
      problems.push(`[${pin.frontend}] resolver in ${pin.file} no longer matches /${pattern.source}/`);
    }
  }

  return problems;
}

// ---------------------------------------------------------------- write

// Text for a key that exists nowhere yet: copy from a sibling table that has
// it, else take the zh-CN text from the proto comment (dev notes after the
// first parenthesis are dropped), else leave the reason name itself as the
// placeholder that check() reports until a human translates it.
function pickText(name, locale, table, reasons, snapshot) {
  const siblings = TABLES.filter(
    (other) => other.id !== table.id && snapshot[other.id][locale].map?.[name] !== name,
  ).map((other) => snapshot[other.id][locale].map?.[name]);
  const texts = siblings.filter((text) => text != null);
  if (texts.length) {
    const counts = new Map();
    for (const text of texts) counts.set(text, (counts.get(text) ?? 0) + 1);
    return texts.sort((a, b) => counts.get(b) - counts.get(a))[0];
  }
  if (locale === 'zh-CN') {
    const fromProto = reasons.get(name).comments[0]?.split(/[（(]/)[0].trim();
    if (fromProto) return fromProto;
  }
  return name;
}

function write(reasons) {
  const snapshot = loadAll();
  for (const table of TABLES) {
    for (const locale of LOCALES) {
      const current = snapshot[table.id][locale];
      const text = current.exists ? current.text : null;
      const data = current.exists ? current.data : {};
      let node = data;
      for (const key of table.path) node = node[key] ??= {};
      const dead = Object.keys(node).filter((key) => !reasons.has(key));
      for (const key of dead) delete node[key];
      const added = [...reasons.keys()].filter((name) => !(name in node));
      for (const name of added) node[name] = pickText(name, locale, table, reasons, snapshot);
      const out = serialize(text, data);
      if (out !== text) writeFileSync(table.file(locale), out);
      const notes = [
        added.length ? `+${added.length} added` : null,
        dead.length ? `-${dead.length} dropped (${dead.join(', ')})` : null,
        !current.exists ? 'created' : null,
      ].filter(Boolean);
      if (notes.length) console.log(`  [${table.id}/${locale}] ${notes.join(', ')}`);
    }
  }
}

// ---------------------------------------------------------------- main

if (process.argv.slice(2).some((arg) => arg !== '--write')) {
  console.error('usage: node scripts/check-error-reasons.mjs [--write]');
  process.exit(2);
}

const reasons = collectReasons();
if (reasons.size === 0) {
  console.error(`error-reason parity: no (errors.code) enum values found under ${PROTOS}`);
  process.exit(2);
}

if (process.argv.includes('--write')) {
  console.log('error-reason parity --write:');
  write(reasons);
}

const problems = check(reasons, loadAll());
const summary = `${reasons.size} reasons, ${LOCALES.length} locales, ${TABLES.length} frontends`;
if (problems.length) {
  console.error(`error-reason parity FAILED (${summary}, ${problems.length} problems):`);
  for (const problem of problems) console.error(`  - ${problem}`);
  if (!process.argv.includes('--write')) {
    console.error(
      'fix: node scripts/check-error-reasons.mjs --write adds the missing keys and drops dead ones;\n' +
        '     then translate every placeholder it reports (a value equal to its reason name) in all three tables.',
    );
  }
  process.exit(1);
}
console.log(`error-reason parity OK: ${summary} — coverage, placeholders, wording and resolver pins all consistent.`);
