#!/usr/bin/env node
// Locale-pack parity check: every language of a frontend must mirror the base
// language (zh-CN) file-for-file, key-for-key, placeholder-for-placeholder.
//
// Locale JSON is collected by `import.meta.glob`, so a language directory
// registers silently — nothing fails when a translation file misses a key, a
// placeholder is renamed, or a whole file was never created: the page just
// shows the raw key (react: "user:title"; vue: the key in prod, a missing-key
// warning in dev). With seven languages across three frontends that drift is
// the normal failure mode of "add a field" (docs/field_change_guide.md), so
// it is pinned here the same way error reasons and route authority are.
//
// It enforces, per frontend and language:
//   1. Same files — every JSON of the base language exists in the target and
//      nothing extra does (an extra file is a stale module pack).
//   2. Same keys — deep key sets identical (object keys, array indexes).
//   3. Same placeholders — the interpolated names of each string match the
//      base (i18next `{{x}}` / vue-i18n `{x}`, linked `@:x`, `%s`, HTML tags);
//      for vue-i18n also the raw `{`/`}` and `|` counts (a stray `|` silently
//      turns a message into plural forms).
//   4. No empty text where the base has text; non-string scalars unchanged.
//   5. No untranslated leftovers — a string that equals the base text (native
//      language names are the registered exception), and, in a language that
//      does not write in Chinese characters at all, any CJK character.
//   6. Same language set across the frontends — a language one frontend has
//      and another lacks is reported.
//
// Usage: node scripts/check-locales.mjs                    all frontends, all languages
//        node scripts/check-locales.mjs --frontend react --lang ja-JP
//        node scripts/check-locales.mjs --files _modules/user.json,_core/errors.json
//        node scripts/check-locales.mjs --stats           files / strings per language
//        node scripts/check-locales.mjs --warnings        also print non-fatal warnings
//        node scripts/check-locales.mjs --target id=/abs/langs/root[,syntax=vue-i18n][,base=zh-CN]
//                                                           any other language directory
//                                                           (e.g. a go-wind-ui package)

import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs';
import { join, relative, sep } from 'node:path';
import { pathToFileURL } from 'node:url';

const BASE = 'zh-CN';

// syntax: 'i18next' interpolates `{{x}}`; 'vue-i18n' interpolates `{x}`.
const TARGETS = [
  { id: 'react', root: 'frontend/admin/react/src/locales', syntax: 'i18next' },
  { id: 'vue-element', root: 'frontend/admin/vue-element/src/locales', syntax: 'vue-i18n' },
  { id: 'vue-vben', root: 'frontend/admin/vue-vben/src/locales/langs', syntax: 'vue-i18n' },
];

// Strings that legitimately stay identical in every language: language menus
// show native names. Anything else equal to its base text is a leftover.
const IDENTICAL_ALLOWLIST = new Set([
  '中文',
  '简体中文',
  '繁體中文',
  '日本語',
  '한국어',
]);

// Keys whose `{{…}}` is template syntax shown to the user (the AI agent canvas
// hints), not interpolation: the pseudo-name is part of the prose and gets
// translated, so there only the number of tokens has to match.
const LITERAL_TEMPLATE_KEYS = new Set([
  '_modules/ai-agent.json › canvas.templateHint',
  '_modules/ai-agent.json › canvas.scriptHint',
  '_modules/ai-agent.json › canvas.scriptSandboxHint',
]);

const CJK = /[\u3000-\u303f\u3400-\u4dbf\u4e00-\u9fff\uf900-\ufaff\uff00-\uffef]/;
const expectsCJK = (lang) => /^(zh|ja)(-|$)/.test(lang);
const MAX_REPORTED = 40;

// ---------------------------------------------------------------- fs

const toPosix = (p) => p.split(sep).join('/');

function walkJson(dir, out = [], prefix = '') {
  if (!existsSync(dir)) return out;
  for (const name of readdirSync(dir).sort()) {
    const p = join(dir, name);
    const rel = prefix ? `${prefix}/${name}` : name;
    if (statSync(p).isDirectory()) walkJson(p, out, rel);
    else if (name.endsWith('.json')) out.push(rel);
  }
  return out;
}

function listLanguages(root) {
  if (!existsSync(root)) return [];
  return readdirSync(root)
    .filter((name) => statSync(join(root, name)).isDirectory())
    .sort();
}

function flatten(node, prefix, out) {
  if (Array.isArray(node)) {
    node.forEach((item, i) => flatten(item, `${prefix}[${i}]`, out));
  } else if (node && typeof node === 'object') {
    for (const [key, value] of Object.entries(node)) {
      flatten(value, prefix ? `${prefix}.${key}` : key, out);
    }
  } else {
    out[prefix] = node;
  }
}

function loadFile(file) {
  try {
    const flat = {};
    flatten(JSON.parse(readFileSync(file, 'utf8')), '', flat);
    return { flat, error: null };
  } catch (error) {
    return { flat: {}, error: error.message };
  }
}

// ---------------------------------------------------------------- text

// Interpolation names of a message; the multiset must match the base text.
function tokens(value, syntax) {
  const out = [];
  if (syntax === 'i18next') {
    for (const m of value.matchAll(/\{\{\s*([\p{L}\p{N}_.$:-]+)\s*(?:,[^{}]*)?\}\}/gu)) out.push(`{{${m[1]}}}`);
    for (const m of value.matchAll(/\$t\(\s*['"]([^'"]+)['"]/g)) out.push(`$t(${m[1]})`);
  } else {
    for (const m of value.matchAll(/(?<!\{)\{\s*(\w+)(?:\s*,\s*\w+(?:\s*,\s*\{[^{}]*\})?)?\s*\}(?!\})/g)) {
      out.push(`{${m[1]}}`);
    }
    for (const m of value.matchAll(/@(\.\w+)?:([\w.]+)/g)) out.push(`@${m[1] ?? ''}:${m[2]}`);
  }
  for (const m of value.matchAll(/%[sd]/g)) out.push(m[0]);
  for (const m of value.matchAll(/<\/?([a-zA-Z][\w-]*)/g)) out.push(`<${m[1].toLowerCase()}>`);
  return out.sort();
}

const count = (value, re) => (value.match(re) ?? []).length;

// vue-i18n reads every `{` and `|` as syntax; counts have to survive translation.
function syntaxCounts(value, syntax) {
  if (syntax === 'i18next') return [count(value, /\{\{/g), count(value, /\}\}/g)];
  return [count(value, /\{/g), count(value, /\}/g), count(value, /\|/g)];
}

// ---------------------------------------------------------------- check

// Compare one language against the base. Returns counts plus problems, each
// `{level, file, key, msg}`; `fileFilter` restricts the comparison to the
// listed base-relative paths (still reported when a listed file is missing).
function checkLanguage(target, lang, { fileFilter = null } = {}) {
  const baseDir = join(target.root, target.base ?? BASE);
  const langDir = join(target.root, lang);
  const syntax = target.syntax;
  const problems = [];
  const push = (level, file, key, msg) => problems.push({ level, file, key, msg });

  const baseFiles = walkJson(baseDir);
  const langFiles = existsSync(langDir) ? walkJson(langDir) : [];
  const wanted = fileFilter ? baseFiles.filter((f) => fileFilter.has(f)) : baseFiles;
  const extra = fileFilter ? [] : langFiles.filter((f) => !baseFiles.includes(f));

  let strings = 0;
  for (const file of wanted) {
    const base = loadFile(join(baseDir, file));
    if (base.error) {
      push('error', file, '', `base ${target.base ?? BASE} is not valid JSON: ${base.error}`);
      continue;
    }
    if (!langFiles.includes(file)) {
      push('error', file, '', `file missing in ${lang}`);
      continue;
    }
    const cur = loadFile(join(langDir, file));
    if (cur.error) {
      push('error', file, '', `invalid JSON: ${cur.error}`);
      continue;
    }
    strings += Object.values(base.flat).filter((v) => typeof v === 'string').length;

    for (const key of Object.keys(base.flat)) {
      if (!(key in cur.flat)) {
        push('error', file, key, 'missing key');
        continue;
      }
      const a = base.flat[key];
      const b = cur.flat[key];
      if (typeof a === 'string') {
        if (typeof b !== 'string') {
          push('error', file, key, `must be a string, got ${b === null ? 'null' : typeof b}`);
          continue;
        }
        if (a.trim() && !b.trim()) {
          push('error', file, key, 'empty text');
          continue;
        }
        const ta = tokens(a, syntax);
        const tb = tokens(b, syntax);
        const literal = LITERAL_TEMPLATE_KEYS.has(`${file} › ${key}`);
        if (ta.length !== tb.length || (!literal && ta.some((t, i) => t !== tb[i]))) {
          push(
            'error',
            file,
            key,
            literal
              ? `template example count differs: base ${ta.length} vs ${lang} ${tb.length}`
              : `placeholders differ: base ${fmtList(ta)} vs ${lang} ${fmtList(tb)}`,
          );
        }
        const ca = syntaxCounts(a, syntax);
        const cb = syntaxCounts(b, syntax);
        if (ca.some((n, i) => n !== cb[i])) {
          push(
            'error',
            file,
            key,
            `${syntax === 'i18next' ? '{{ / }}' : '{ / } / |'} counts differ: base ${ca.join('/')} vs ${lang} ${cb.join('/')}`,
          );
        }
        checkText(target, lang, a, b, (msg) => push('error', file, key, msg), (msg) => push('warn', file, key, msg));
      } else if (a !== b) {
        push('error', file, key, `must stay ${JSON.stringify(a)}, got ${JSON.stringify(b)}`);
      }
    }
    for (const key of Object.keys(cur.flat)) {
      if (!(key in base.flat)) push('error', file, key, `extra key (not in ${target.base ?? BASE})`);
    }
  }
  for (const file of extra) push('error', file, '', `file has no ${target.base ?? BASE} counterpart`);

  return {
    files: wanted.length,
    strings,
    problems,
    errors: problems.filter((p) => p.level === 'error').length,
    warnings: problems.filter((p) => p.level === 'warn').length,
  };
}

// Leftover untranslated text. zh-CN is the base; zh-* and ja legitimately
// keep Chinese characters, everything else must not.
function checkText(target, lang, base, value, error, warn) {
  if (IDENTICAL_ALLOWLIST.has(value)) return;
  // en-US predates this check and Japanese keeps Chinese characters, so there a
  // leftover is reported rather than enforced. Other zh-* variants share most
  // short words with the base (保存 / 返回 / 查看), so identity alone proves
  // nothing for them; their conversion is verified by the pipeline, not here.
  const soft = lang === 'en-US' || /^ja(-|$)/.test(lang);
  const otherZh = /^zh(-|$)/.test(lang);
  if (value === base && CJK.test(value)) {
    if (soft) warn(`untranslated (identical to ${target.base ?? BASE}): "${value}"`);
    else if (!otherZh) error(`untranslated (identical to ${target.base ?? BASE}): "${value}"`);
    return;
  }
  if (!expectsCJK(lang) && CJK.test(value)) {
    (soft ? warn : error)(`contains Chinese characters: "${value}"`);
  }
  // "ns:key" / "ns.a:section.key": a value shaped like its own lookup path.
  if (/^[a-z][\w-]*(\.[\w-]+)*(:[\w.-]+)+$/.test(value.trim())) {
    error(`looks like a raw i18n key: "${value}"`);
  }
}

const fmtList = (list) => (list.length ? list.join(' ') : '∅');

// ---------------------------------------------------------------- cli

function parseArgs(argv) {
  const opts = { frontends: null, langs: null, files: null, targets: [], stats: false, warnings: false };
  const list = (current, value) => (current ? current.concat(value.split(',')) : value.split(','));
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    const next = () => {
      if (i + 1 >= argv.length) usageError(`missing value for ${arg}`);
      return argv[++i];
    };
    if (arg === '--frontend') opts.frontends = list(opts.frontends, next());
    else if (arg === '--lang') opts.langs = list(opts.langs, next());
    else if (arg === '--files') opts.files = list(opts.files, next());
    else if (arg === '--stats') opts.stats = true;
    else if (arg === '--warnings') opts.warnings = true;
    else if (arg === '--target') opts.targets.push(parseTarget(next()));
    else usageError(`unknown argument ${arg}`);
  }
  return opts;
}

// id=/abs/root[,syntax=vue-i18n][,base=zh-CN]
function parseTarget(spec) {
  const [head, ...rest] = spec.split(',');
  const eq = head.indexOf('=');
  if (eq <= 0 || !head.slice(eq + 1).startsWith('/')) {
    usageError(`--target expects id=/abs/langs/root[,syntax=…][,base=…], got ${spec}`);
  }
  const target = { id: head.slice(0, eq), root: head.slice(eq + 1), syntax: 'vue-i18n' };
  for (const part of rest) {
    const [k, v] = part.split('=');
    if (k === 'syntax' && (v === 'i18next' || v === 'vue-i18n')) target.syntax = v;
    else if (k === 'base' && v) target.base = v;
    else usageError(`unknown --target option ${part}`);
  }
  return target;
}

function usageError(msg) {
  console.error(`usage error: ${msg}\nusage: node scripts/check-locales.mjs [--frontend a,b] [--lang x,y] [--files p,q] [--target id=/root[,syntax=…][,base=…]] [--stats] [--warnings]`);
  process.exit(2);
}

function resolveTargets(opts) {
  if (opts.targets.length) return opts.targets;
  const selected = TARGETS.filter((t) => !opts.frontends || opts.frontends.includes(t.id));
  for (const id of opts.frontends ?? []) {
    if (!TARGETS.some((t) => t.id === id)) usageError(`unknown frontend ${id} (known: ${TARGETS.map((t) => t.id).join(', ')})`);
  }
  return selected;
}

function printReport(target, result, lang, opts) {
  const tag = `[${target.id}/${lang}]`;
  const shown = result.problems.filter((p) => p.level === 'error' || opts.warnings);
  const status = result.errors ? '✗' : '✓';
  console.log(`${status} ${tag} ${result.files} files, ${result.strings} strings, ${result.errors} problems${result.warnings ? `, ${result.warnings} warnings` : ''}`);
  for (const p of shown.slice(0, MAX_REPORTED)) {
    console.log(`    ${p.level === 'warn' ? '~' : '•'} ${p.file}${p.key ? ` › ${p.key}` : ''}: ${p.msg}`);
  }
  if (shown.length > MAX_REPORTED) console.log(`    … and ${shown.length - MAX_REPORTED} more`);
}

function printStats(targets) {
  for (const target of targets) {
    const langs = listLanguages(target.root);
    if (!langs.length) {
      console.log(`[${target.id}] no language directory under ${toPosix(target.root)}`);
      continue;
    }
    for (const lang of langs) {
      const dir = join(target.root, lang);
      const files = walkJson(dir);
      const perFile = files.map((f) => {
        const { flat } = loadFile(join(dir, f));
        return [f, Object.values(flat).filter((v) => typeof v === 'string').length];
      });
      const total = perFile.reduce((n, [, c]) => n + c, 0);
      console.log(`[${target.id}/${lang}] ${files.length} files, ${total} strings`);
      for (const [f, c] of perFile) console.log(`    ${String(c).padStart(5)}  ${f}`);
    }
  }
}

function main() {
  const opts = parseArgs(process.argv.slice(2));
  const targets = resolveTargets(opts);
  if (opts.stats) {
    printStats(targets);
    return;
  }

  let failed = false;
  let totalErrors = 0;
  let totalWarnings = 0;
  const fileFilter = opts.files ? new Set(opts.files) : null;
  const languageSets = [];

  for (const target of targets) {
    const base = target.base ?? BASE;
    const present = listLanguages(target.root);
    if (!present.includes(base)) {
      console.error(`✗ [${target.id}] base language ${base} missing under ${toPosix(target.root)}`);
      failed = true;
      continue;
    }
    const langs = present.filter((l) => l !== base && (!opts.langs || opts.langs.includes(l)));
    for (const wanted of opts.langs ?? []) {
      if (wanted !== base && !langs.includes(wanted)) {
        console.error(`✗ [${target.id}] language ${wanted} has no directory under ${toPosix(target.root)}`);
        failed = true;
      }
    }
    languageSets.push({ target, langs: present });
    for (const lang of langs) {
      const result = checkLanguage(target, lang, { fileFilter });
      printReport(target, result, lang, opts);
      totalErrors += result.errors;
      totalWarnings += result.warnings;
      if (result.errors) failed = true;
    }
  }

  // Same language set everywhere: only meaningful for the in-repo frontends
  // checked together, and a custom base/syntax target is compared on its own.
  if (!opts.langs && !opts.targets.length && languageSets.length > 1) {
    const everywhere = new Set(languageSets.flatMap((s) => s.langs));
    for (const { target, langs } of languageSets) {
      for (const lang of everywhere) {
        if (!langs.includes(lang)) {
          console.error(`✗ [${target.id}] language ${lang} exists in another frontend but not here`);
          failed = true;
        }
      }
    }
  }

  const summary = `${targets.length} target${targets.length === 1 ? '' : 's'}, ${totalErrors} problems, ${totalWarnings} warnings`;
  if (failed) {
    console.error(`locale parity FAILED (${summary}).`);
    console.error(
      'fix: mirror the base file/key/placeholders in the reported language; native language names that must stay\n' +
        '     identical go into IDENTICAL_ALLOWLIST. Re-check a single language with --frontend <id> --lang <lang>.',
    );
    process.exit(1);
  }
  console.log(`locale parity OK (${summary}).`);
}

export {
  BASE,
  CJK,
  IDENTICAL_ALLOWLIST,
  LITERAL_TEMPLATE_KEYS,
  TARGETS,
  checkLanguage,
  checkText,
  flatten,
  listLanguages,
  syntaxCounts,
  tokens,
  walkJson,
};

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) main();
