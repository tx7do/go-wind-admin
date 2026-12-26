#!/usr/bin/env node
// Route-authority mirror check: one contract, three frontends, the menu seed.
//
// "Who may see a page" is declared per route as `meta.authority` — a mixed
// list of role codes and permission codes matched against the signed-in
// user's codes. It used to be hand-written in four places with no single
// source: the static route modules of react / vue-element / vue-vben and
// DefaultMenus in backend/pkg/constants/default_data.go. They drifted —
// react had every entry commented out (under a key nothing reads), the two
// Vue frontends disagreed on three routes, the seed on others — and
// "菜单同步" pushes whichever frontend clicked it into the menu table, so
// the database followed the last clicker.
//
// The contract is RouteAuthority in backend/pkg/constants/route_authority.go
// (URL path -> codes; an empty list = any signed-in user). This check
// enforces:
//   1. every route object in the three frontends' route modules is
//      registered and carries exactly the contract's codes;
//   2. no commented-out `// permission:` leftovers — the router filters read
//      meta.authority only, so a comment is not a restriction;
//   3. every DefaultMenus entry whose URL is registered carries exactly the
//      contract's codes;
//   4. the contract itself is sound: every code is a declared system
//      permission code, every alias points at a registered path, every path
//      is served by at least one frontend, and the file keeps its gofmt
//      layout with entries sorted by path (the format parsed here).
//
// Notices are never fatal and describe the neighbours: seed menus whose URL
// is not a registered route, contract paths the seed does not carry (a fresh
// install will not seed that menu; paths listed in SEED_EXEMPT are reported as
// deliberate with their reason), and routes declared open below a
// restricted ancestor (route filtering drops the whole subtree, so the page
// is unreachable regardless).
//
// The route modules are parsed with a small object-literal scanner instead
// of the TypeScript compiler: this runs in CI with a bare `node` and no
// node_modules.
//
// Usage: node scripts/check-route-authority.mjs          check only (CI)
//        node scripts/check-route-authority.mjs --write  rewrite the frontends' authority
//                                                      literals and the seed to match
//        node scripts/check-route-authority.mjs --dump   print what was parsed
//        node scripts/check-route-authority.mjs --json   same, as JSON

import { existsSync, readFileSync, readdirSync, statSync, writeFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';

const CONTRACT = 'backend/pkg/constants/route_authority.go';
const SEED = 'backend/pkg/constants/default_data.go';
const PERMISSION_CODES = 'backend/pkg/constants/permission.go';

const FRONTENDS = [
  { id: 'react', dir: 'frontend/admin/react/src/router/modules', ext: '.tsx' },
  { id: 'vue-element', dir: 'frontend/admin/vue-element/src/router/routes/modules', ext: '.ts' },
  { id: 'vue-vben', dir: 'frontend/admin/vue-vben/src/router/routes/modules', ext: '.ts' },
];

// Contract paths that are knowingly absent from DefaultMenus: path → reason. They
// are still reported (as deliberate, not overlooked) so the gap stays visible; a
// path listed here that the seed does carry is reported as a stale entry.
const BI_NOT_SEEDED =
  'the identity Module enum has no BI value, so a seeded BI menu would carry module NULL and sit outside the plan whitelist (TestDefaultMenusModuleBackfillInvariant rejects it); adding the value touches proto, ent enums and the API module mapping and needs a product decision';
const SEED_EXEMPT = new Map(
  ['/bi', '/bi/dashboard', '/bi/designer', '/bi/manage'].map((path) => [path, BI_NOT_SEEDED]),
);

// ---------------------------------------------------------------- scanning

const WS = /\s/;
const IDENT_START = /[A-Za-z_$]/;
const IDENT_CHAR = /[\w$]/;
const unescape = (raw) => raw.replace(/\\(.)/g, '$1');

function readQuoted(src, i) {
  const quote = src[i];
  let out = '';
  let j = i + 1;
  while (j < src.length) {
    if (src[j] === '\\') {
      out += src.slice(j, j + 2);
      j += 2;
    } else if (src[j] === quote) {
      return [j + 1, unescape(out)];
    } else {
      out += src[j++];
    }
  }
  return [src.length, unescape(out)];
}

function readTemplate(src, i) {
  let out = '';
  let expr = false;
  let j = i + 1;
  while (j < src.length) {
    const c = src[j];
    if (c === '\\') {
      out += src.slice(j, j + 2);
      j += 2;
    } else if (c === '`') {
      return [j + 1, expr ? null : unescape(out)];
    } else if (c === '$' && src[j + 1] === '{') {
      expr = true;
      let depth = 1;
      j += 2;
      while (j < src.length && depth > 0) {
        if (src[j] === '{') depth++;
        else if (src[j] === '}') depth--;
        j++;
      }
    } else {
      out += c;
      j++;
    }
  }
  return [src.length, expr ? null : unescape(out)];
}

// Every object literal in the source with its top-level properties:
// { start, end, parent, props: Map<key, { keyStart, valueStart, valueEnd }> }.
// A key is an identifier or string followed by `:` right after `{` or `,`.
function scanObjects(src) {
  const objects = [];
  const stack = [];
  const commentStarts = []; // where each comment begins, ascending
  let last = '';
  let i = 0;
  const n = src.length;
  const topObj = () => {
    for (let k = stack.length - 1; k >= 0; k--) if (stack[k].kind === 'obj') return stack[k];
    return null;
  };
  const skipWs = (p) => {
    while (p < n && WS.test(src[p])) p++;
    return p;
  };
  // only when the innermost open bracket is that object itself: a comma or
  // brace inside a nested array / paren is not a property boundary
  const owningObj = () => {
    const top = stack[stack.length - 1];
    return top?.kind === 'obj' ? top : null;
  };
  const openProp = (key, keyStart, colonEnd) => {
    const ctx = owningObj();
    if (!ctx) return;
    // the value starts at its first non-blank character, so slices of it
    // compare directly against a rendered literal
    const prop = { keyStart, valueStart: skipWs(colonEnd), valueEnd: n };
    ctx.props.set(key, prop);
    ctx.open = prop;
  };
  const closeProp = (end) => {
    const ctx = owningObj();
    if (!ctx?.open) return;
    let e = end;
    // a comment after the value on the same line is not part of the value
    for (let k = commentStarts.length - 1; k >= 0; k--) {
      if (commentStarts[k] < ctx.open.valueStart) break;
      if (commentStarts[k] < e) {
        e = commentStarts[k];
        break;
      }
    }
    while (e > ctx.open.valueStart && WS.test(src[e - 1])) e--;
    ctx.open.valueEnd = e;
    ctx.open = null;
  };
  // `key:` in property position; advances the cursor when it matches
  const maybeKey = (key, keyStart, tokenEnd) => {
    const k = skipWs(tokenEnd);
    if (src[k] !== ':' || src[k + 1] === ':' || (last !== '{' && last !== ',')) return false;
    openProp(key, keyStart, k + 1);
    i = k + 1;
    last = ':';
    return true;
  };
  const regexCanFollow = (c) => c === '' || '(:,=:[!&|?{;'.includes(c);

  while (i < n) {
    const c = src[i];
    if (WS.test(c)) {
      i++;
    } else if (c === '/' && src[i + 1] === '/') {
      commentStarts.push(i);
      const e = src.indexOf('\n', i);
      i = e < 0 ? n : e;
    } else if (c === '/' && src[i + 1] === '*') {
      commentStarts.push(i);
      const e = src.indexOf('*/', i + 2);
      i = e < 0 ? n : e + 2;
    } else if (c === "'" || c === '"') {
      const [end, value] = readQuoted(src, i);
      if (!maybeKey(value, i, end)) {
        last = 'x';
        i = end;
      }
    } else if (c === '`') {
      const [end, value] = readTemplate(src, i);
      if (!maybeKey(value, i, end)) {
        last = 'x';
        i = end;
      }
    } else if (c === '/' && regexCanFollow(last)) {
      let j = i + 1;
      let inClass = false;
      while (j < n && src[j] !== '\n') {
        if (src[j] === '\\') j++;
        else if (src[j] === '[') inClass = true;
        else if (src[j] === ']') inClass = false;
        else if (src[j] === '/' && !inClass) break;
        j++;
      }
      last = 'x';
      i = j + 1;
    } else if (IDENT_START.test(c)) {
      let j = i + 1;
      while (j < n && IDENT_CHAR.test(src[j])) j++;
      if (!maybeKey(src.slice(i, j), i, j)) {
        last = 'x';
        i = j;
      }
    } else if (c === '{') {
      stack.push({ kind: 'obj', start: i, props: new Map(), open: null, parent: topObj() });
      last = '{';
      i++;
    } else if (c === '}') {
      // close the object's open property while it is still the innermost
      // bracket: `authority: [] }` ends at this very brace
      closeProp(i);
      const ctx = stack.pop();
      if (ctx?.kind === 'obj') {
        ctx.end = i + 1;
        objects.push(ctx);
      }
      last = '}';
      i++;
    } else if (c === ',') {
      closeProp(i);
      last = ',';
      i++;
    } else if (c === '(' || c === '[') {
      stack.push({ kind: c === '(' ? 'paren' : 'arr' });
      last = c;
      i++;
    } else if (c === ')' || c === ']') {
      stack.pop();
      last = c;
      i++;
    } else {
      last = c;
      i++;
    }
  }
  return objects;
}

const stringLiteral = (text) =>
  /^['"]/.test(text) ? readQuoted(text, 0)[1] : text.startsWith('`') ? readTemplate(text, 0)[1] : null;
const listLiteral = (text) => [...text.matchAll(/['"`]([^'"`]*)['"`]/g)].map((m) => m[1]);

// Route objects of one module file: object literals with a static string `path`.
function scanRouteSource(src, file = '<source>') {
  const objects = scanObjects(src);
  const byStart = new Map(objects.map((o) => [o.start, o]));
  const routes = [];
  for (const obj of objects) {
    const pathProp = obj.props.get('path');
    const path = pathProp ? stringLiteral(src.slice(pathProp.valueStart, pathProp.valueEnd).trim()) : null;
    if (path !== null) routes.push({ obj, path, parentRoute: null, fullPath: '' });
  }
  const byObj = new Map(routes.map((r) => [r.obj, r]));
  // Objects come out in closing order (children before parents), so the full
  // path is resolved recursively through the nearest ancestor route.
  const fullPathOf = (r, guard = 0) => {
    if (r.fullPath) return r.fullPath;
    const base = r.parentRoute && guard < 32 ? fullPathOf(r.parentRoute, guard + 1).replace(/\/$/, '') : '';
    r.fullPath = r.path.startsWith('/') ? r.path : `${base}/${r.path}`;
    return r.fullPath;
  };
  routes.sort((a, b) => a.obj.start - b.obj.start); // source order: parents first
  for (const r of routes) {
    let ancestor = r.obj.parent;
    while (ancestor && !byObj.has(ancestor)) ancestor = ancestor.parent;
    r.parentRoute = ancestor ? byObj.get(ancestor) : null;
    fullPathOf(r);

    const nameProp = r.obj.props.get('name');
    r.name = nameProp ? stringLiteral(src.slice(nameProp.valueStart, nameProp.valueEnd).trim()) : null;

    const metaProp = r.obj.props.get('meta');
    let meta = null;
    if (metaProp) {
      const open = src.indexOf('{', metaProp.valueStart);
      // `meta: {` — only whitespace between the colon and the brace
      if (open >= 0 && !src.slice(metaProp.valueStart, open).trim()) meta = byStart.get(open) ?? null;
    }
    const authProp = (meta ?? r.obj).props.get('authority') ?? null;
    r.meta = meta;
    r.authProp = authProp;
    r.codes = authProp ? listLiteral(src.slice(authProp.valueStart, authProp.valueEnd)) : null;
  }
  return { file, src, routes };
}

const scanRouteFile = (file) => scanRouteSource(readFileSync(file, 'utf8'), file);

function walk(dir, ext, out = []) {
  for (const name of readdirSync(dir).sort()) {
    const p = `${dir}/${name}`;
    if (statSync(p).isDirectory()) walk(p, ext, out);
    else if (name.endsWith(ext)) out.push(p);
  }
  return out;
}

// ---------------------------------------------------------------- contract

function blockOf(src, decl) {
  const start = src.indexOf(decl);
  if (start < 0) return null;
  const open = src.indexOf('{', start);
  const end = src.indexOf('\n}\n', open);
  return end < 0 ? null : src.slice(open + 1, end);
}

const goList = (codes) => `{${codes.map((c) => `"${c}"`).join(', ')}}`;

// gofmt lays a map literal out one entry per line with the values padded to
// the widest key. That layout is the canonical one: the parsed maps are
// re-rendered and compared with the file byte for byte, so a hand edit that
// breaks the line format — or the sorted order — fails loudly.
function renderMap(map, valueOf) {
  const entries = [...map].map(([key, value]) => ({ key, text: valueOf(value) }));
  const widest = Math.max(0, ...entries.map((e) => e.key.length));
  return entries.map((e) => `\t"${e.key}":${' '.repeat(widest - e.key.length + 1)}${e.text},`).join('\n');
}

function parseContract(src) {
  const problems = [];
  const routes = new Map();
  const aliases = new Map();
  const routeBody = blockOf(src, 'var RouteAuthority = map[string][]string{');
  const aliasBody = blockOf(src, 'var RoutePathAliases = map[string]string{');
  if (routeBody === null || aliasBody === null) {
    return { routes, aliases, problems: ['RouteAuthority / RoutePathAliases declarations not found'], canon: true };
  }
  // the text between the braces, minus the newline that follows the opening one
  const entriesOf = (text) => text.split('\n').filter((line, idx) => !(idx === 0 && line === ''));
  for (const line of entriesOf(routeBody)) {
    const m = /^\t"([^"]+)": +\{(.*)\},$/.exec(line);
    if (!m) problems.push(`RouteAuthority line is not one entry per line: ${line}`);
    else routes.set(m[1], m[2] === '' ? [] : listLiteral(m[2]));
  }
  for (const line of entriesOf(aliasBody)) {
    const m = /^\t"([^"]+)": +"([^"]+)",$/.exec(line);
    if (!m) problems.push(`RoutePathAliases line is not one entry per line: ${line}`);
    else aliases.set(m[1], m[2]);
  }
  const sorted = (map) => [...map.keys()].every((p, idx) => p === [...map.keys()].sort()[idx]);
  const canon =
    entriesOf(routeBody).join('\n') === renderMap(routes, goList) &&
    entriesOf(aliasBody).join('\n') === renderMap(aliases, (target) => `"${target}"`) &&
    sorted(routes) &&
    sorted(aliases);
  return { routes, aliases, problems, canon };
}

function systemPermissionCodes(src) {
  const prefix = /SystemPermissionCodePrefix\s*=\s*"([^"]+)"/.exec(src)?.[1] ?? '';
  return new Set(
    [...src.matchAll(/System\w*PermissionCode\s*=\s*SystemPermissionCodePrefix\s*\+\s*"([^"]+)"/g)].map(
      (m) => `${prefix}${m[1]}`,
    ),
  );
}

// ---------------------------------------------------------------- seed

function parseSeed(src) {
  const start = src.indexOf('var DefaultMenus = []*permissionV1.Menu{');
  const limit = src.indexOf('\nvar DefaultConfigs', start);
  if (start < 0 || limit < 0) return [];
  const entries = [];
  const re = /^\t\{\n([\s\S]*?)^\t\},?\n/gm;
  let m;
  while ((m = re.exec(src.slice(start, limit)))) {
    const inner = start + m.index + '\t{\n'.length;
    const text = m[1];
    // one `\t`-indented field line of the entry → trimmed value + line span
    const field = (name, tabs) => {
      const fm = new RegExp(`^\\t{${tabs}}${name}:(.*),$`, 'm').exec(text);
      if (!fm) return null;
      const lineStart = inner + fm.index;
      return { text: fm[1].trim(), lineStart, lineEnd: lineStart + fm[0].length };
    };
    entries.push({
      id: (field('Id', 2)?.text.match(/int64\((\d+)\)/) || [])[1],
      parentId: (field('ParentId', 2)?.text.match(/int64\((\d+)\)/) || [])[1],
      name: (field('Name', 2)?.text.match(/"([^"]*)"/) || [])[1],
      path: (field('Path', 2)?.text.match(/"([^"]*)"/) || [])[1],
      type: (field('Type', 2)?.text.match(/Menu_(\w+)/) || [])[1],
      authority: field('Authority', 3),
      // start of the `Meta: &permissionV1.MenuMeta{` line, when the entry has one
      metaLine: (() => {
        const line = text.split('\n').findIndex((l) => /^\t\tMeta: &permissionV1\.MenuMeta\{$/.test(l));
        return line < 0 ? null : inner + text.slice(0, text.split('\n').slice(0, line).reduce((s, l) => s + l.length + 1, 0)).length;
      })(),
      // start of the entry's closing `\t},` line
      close: start + m.index + m[0].length - 4,
    });
  }
  const byId = new Map(entries.filter((e) => e.id !== undefined).map((e) => [e.id, e]));
  const fullPath = (e, guard = 0) => {
    const parent = e.parentId === undefined || guard > 12 ? undefined : byId.get(e.parentId);
    if (!parent || e.path.startsWith('/')) return e.path;
    return `${fullPath(parent, guard + 1).replace(/\/$/, '')}/${e.path}`;
  };
  for (const e of entries) {
    e.codes = e.authority ? listLiteral(e.authority.text) : null;
    e.fullPath = e.path ? fullPath(e) : null;
  }
  return entries;
}

// ---------------------------------------------------------------- collect

function canonicalPath(fullPath, aliases) {
  let p = fullPath;
  for (let guard = 0; aliases.has(p) && guard < 8; guard++) p = aliases.get(p);
  return p;
}

const sameCodes = (a, b) => a.length === b.length && [...a].sort().join('\u0000') === [...b].sort().join('\u0000');

function collect(contract) {
  const state = { frontends: {}, seed: null };
  for (const fw of FRONTENDS) {
    state.frontends[fw.id] = walk(fw.dir, fw.ext).map((file) => {
      const parsed = scanRouteFile(file);
      for (const r of parsed.routes) r.key = canonicalPath(r.fullPath, contract.aliases);
      return parsed;
    });
  }
  if (existsSync(SEED)) {
    const src = readFileSync(SEED, 'utf8');
    const entries = parseSeed(src);
    for (const e of entries) e.key = e.fullPath ? canonicalPath(e.fullPath, contract.aliases) : null;
    state.seed = { src, entries };
  }
  return state;
}

// ---------------------------------------------------------------- check

function check(contract, state, systemCodes) {
  const problems = [];
  const notices = [];
  for (const p of contract.problems) problems.push(`contract: ${p}`);
  if (!contract.canon) {
    problems.push(
      'contract: RouteAuthority / RoutePathAliases must stay sorted by path, one entry per line, gofmt-aligned (gofmt -w fixes the alignment)',
    );
  }
  for (const [path, codes] of contract.routes) {
    for (const code of codes) {
      if (!systemCodes.has(code)) problems.push(`contract: ${path} uses undeclared permission code ${code}`);
    }
    if (new Set(codes).size !== codes.length) problems.push(`contract: ${path} repeats a code`);
  }
  for (const [alias, target] of contract.aliases) {
    if (!contract.routes.has(target)) problems.push(`contract: alias ${alias} points at unregistered path ${target}`);
    if (contract.routes.has(alias)) problems.push(`contract: alias ${alias} is itself a registered path`);
  }

  const served = new Set();
  const openBelowRestricted = [];
  const lineOf = (src, index) => src.slice(0, index).split('\n').length;
  for (const fw of FRONTENDS) {
    for (const { file, src, routes } of state.frontends[fw.id]) {
      for (const c of src.matchAll(/^[ \t]*\/\/ permission:.*$/gm)) {
        problems.push(
          `[${fw.id}] ${file}:${lineOf(src, c.index)} commented-out permission (the router filter reads meta.authority only)`,
        );
      }
      for (const r of routes) {
        served.add(r.key);
        const want = contract.routes.get(r.key);
        if (want === undefined) {
          problems.push(`[${fw.id}] ${file}:${lineOf(src, r.obj.start)} route ${r.fullPath} is not registered in RouteAuthority`);
          continue;
        }
        const have = r.codes ?? [];
        if (!sameCodes(have, want)) {
          problems.push(
            `[${fw.id}] ${file}:${lineOf(src, r.obj.start)} ${r.fullPath}: authority [${have.join(', ')}] != contract [${want.join(', ')}]`,
          );
        }
        if (want.length) continue;
        for (let a = r.parentRoute; a; a = a.parentRoute) {
          if ((contract.routes.get(a.key) ?? []).length) {
            openBelowRestricted.push(`${fw.id} ${r.fullPath} (below ${a.fullPath})`);
            break;
          }
        }
      }
    }
  }
  for (const path of contract.routes.keys()) {
    if (!served.has(path)) problems.push(`contract: ${path} is not served by any frontend route`);
  }
  if (openBelowRestricted.length) {
    notices.push(
      `open routes below a restricted ancestor (unreachable in practice): ${openBelowRestricted.join(', ')}`,
    );
  }

  if (state.seed) {
    const { src, entries } = state.seed;
    const seeded = new Set();
    const unknown = [];
    for (const e of entries) {
      if (!e.key || e.type === 'BUTTON') continue;
      seeded.add(e.key);
      const want = contract.routes.get(e.key);
      if (want === undefined) {
        unknown.push(`${e.fullPath} (${e.name})`);
        continue;
      }
      const have = e.codes ?? [];
      if (!sameCodes(have, want)) {
        problems.push(
          `[seed] ${SEED}:${lineOf(src, e.close)} ${e.fullPath}: Authority [${have.join(', ')}] != contract [${want.join(', ')}]`,
        );
      }
    }
    if (unknown.length) notices.push(`seed menus whose URL is not a registered route: ${unknown.join(', ')}`);
    const missing = [...contract.routes.keys()].filter((p) => !seeded.has(p));
    const deliberate = missing.filter((p) => SEED_EXEMPT.has(p));
    const overlooked = missing.filter((p) => !SEED_EXEMPT.has(p));
    if (overlooked.length) notices.push(`contract paths the seed does not carry (${overlooked.length}): ${overlooked.join(', ')}`);
    if (deliberate.length) {
      notices.push(
        `contract paths deliberately kept out of the seed (${deliberate.length}): ${deliberate.join(', ')} — ${SEED_EXEMPT.get(deliberate[0])}`,
      );
    }
    const stale = [...SEED_EXEMPT.keys()].filter((p) => seeded.has(p));
    if (stale.length) notices.push(`SEED_EXEMPT still lists paths the seed now carries (drop them): ${stale.join(', ')}`);
  }
  return { problems, notices };
}

// ---------------------------------------------------------------- write

const lineStartOf = (src, index) => src.lastIndexOf('\n', index - 1) + 1;

// Append `key: value` as the last property of an object literal, keeping the
// file's own indentation. → edits
function appendPropEdits(src, obj, key, value) {
  const close = obj.end - 1; // the closing brace
  if (!src.slice(obj.start, obj.end).includes('\n')) {
    if (!obj.props.size) return [{ start: obj.start + 1, end: close, text: ` ${key}: ${value} ` }];
    let last = close;
    while (WS.test(src[last - 1])) last--;
    return [{ start: last, end: last, text: `, ${key}: ${value}` }];
  }
  const at = lineStartOf(src, close);
  const edits = [];
  // a trailing comment may follow the last value on its line: the comma
  // belongs right after the value, never after the comment
  const last = [...obj.props.values()].sort((a, b) => b.valueEnd - a.valueEnd)[0];
  if (last && !/^\s*,/.test(src.slice(last.valueEnd, at))) edits.push({ start: last.valueEnd, end: last.valueEnd, text: ',' });
  // level with the first property; an object without properties gets one
  // level more than its closing brace
  const first = [...obj.props.values()].sort((a, b) => a.keyStart - b.keyStart)[0];
  const indent = first ? src.slice(lineStartOf(src, first.keyStart), first.keyStart) : `${src.slice(at, close)}  `;
  edits.push({ start: at, end: at, text: `${indent}${key}: ${value},\n` });
  return edits;
}

// Remove a property: the whole line when it sits alone, else just the token.
function deletePropEdits(src, prop) {
  const lineStart = lineStartOf(src, prop.keyStart);
  const lineEnd = src.indexOf('\n', prop.valueEnd);
  const rest = src.slice(prop.valueEnd, lineEnd < 0 ? src.length : lineEnd);
  if (src.slice(lineStart, prop.keyStart).trim() === '' && /^,?\s*(\/\/.*)?$/.test(rest)) {
    return [{ start: lineStart, end: lineEnd < 0 ? src.length : lineEnd + 1, text: '' }];
  }
  const withComma = /^\s*,/.exec(rest);
  if (withComma) return [{ start: prop.keyStart, end: prop.valueEnd + withComma[0].length, text: '' }];
  // last property of a single-line object: drop the comma in front of it too
  let comma = prop.keyStart;
  while (comma > 0 && WS.test(src[comma - 1])) comma--;
  return comma > 0 && src[comma - 1] === ','
    ? [{ start: comma - 1, end: prop.valueEnd, text: '' }]
    : [{ start: prop.keyStart, end: prop.valueEnd, text: '' }];
}

const applyEdits = (src, edits) => {
  let out = src;
  for (const e of [...edits].sort((a, b) => b.start - a.start || b.end - a.end)) {
    out = out.slice(0, e.start) + e.text + out.slice(e.end);
  }
  return out;
};

// Quote style of a file, read off its `path` literals.
function quoteOf(src, routes) {
  const votes = { "'": 0, '"': 0 };
  for (const r of routes) {
    const p = r.obj.props.get('path');
    const q = src[p.valueStart];
    if (q in votes) votes[q]++;
  }
  return votes["'"] > votes['"'] ? "'" : '"';
}

const literal = (codes, quote) => `[${codes.map((c) => `${quote}${c}${quote}`).join(', ')}]`;

function writeFrontendFile({ file, src, routes }, contract) {
  const quote = quoteOf(src, routes);
  const edits = [];
  for (const m of src.matchAll(/^[ \t]*\/\/ permission:.*$/gm)) {
    edits.push({ start: lineStartOf(src, m.index), end: m.index + m[0].length + 1, text: '' });
  }
  for (const r of routes) {
    const want = contract.routes.get(r.key);
    if (want === undefined) continue; // reported by check()
    if (want.length) {
      const text = literal(want, quote);
      if (r.authProp) {
        if (src.slice(r.authProp.valueStart, r.authProp.valueEnd) !== text) {
          edits.push({ start: r.authProp.valueStart, end: r.authProp.valueEnd, text });
        }
      } else if (r.meta) {
        edits.push(...appendPropEdits(src, r.meta, 'authority', text));
      } else {
        // no meta object: give the route one (every route module here has meta)
        const indent = src.slice(lineStartOf(src, r.obj.start), r.obj.start);
        edits.push(
          ...appendPropEdits(src, r.obj, 'meta', `{\n${indent}    authority: ${text},\n${indent}  }`),
        );
      }
    } else if (r.authProp) {
      edits.push(...deletePropEdits(src, r.authProp));
    }
  }
  return edits.length ? applyEdits(src, edits) : src;
}

// gofmt pads the values of consecutive `Key: value,` lines of a composite
// literal to the widest key of the run. Comment-only lines keep the run
// going; blank lines and multi-line values end it. The seed file is not
// gofmt-clean for unrelated reasons, so the run is re-aligned here instead of
// via gofmt.
function alignMetaBlock(block) {
  const lines = block.split('\n');
  let run = [];
  const flush = () => {
    const widest = Math.max(0, ...run.map(({ line }) => /^\t+([A-Za-z]\w*):/.exec(line)[1].length));
    for (const { i, line } of run) {
      const m = /^(\t+)([A-Za-z]\w*):( +)(\S.*)$/.exec(line);
      if (m) lines[i] = `${m[1]}${m[2]}:${' '.repeat(Math.max(1, widest - m[2].length + 1))}${m[4]}`;
    }
    run = [];
  };
  lines.forEach((line, i) => {
    if (i === 0 && line === '') return; // the text right after the opening brace
    if (/^\t+[A-Za-z]\w*:/.test(line)) run.push({ i, line });
    else if (!/^\s*\/\//.test(line)) flush(); // a blank line or a multi-line value
  });
  flush();
  return lines.join('\n');
}

function writeSeed(src, entries, contract) {
  const edits = [];
  const touched = new Set();
  for (const e of entries) {
    const want = contract.routes.get(e.key);
    if (want === undefined || e.type === 'BUTTON') continue;
    const goLit = `[]string{${want.map((c) => `"${c}"`).join(', ')}}`;
    if (e.authority) {
      if (!want.length) {
        edits.push({ start: e.authority.lineStart, end: e.authority.lineEnd + 1, text: '' });
        touched.add(e.id);
      } else if (e.authority.text !== goLit) {
        const at = src.indexOf(e.authority.text, e.authority.lineStart);
        edits.push({ start: at, end: at + e.authority.text.length, text: goLit });
        touched.add(e.id);
      }
    } else if (want.length) {
      if (e.metaLine !== null) {
        // after the last entry of the Meta block: in front of its `\n\t\t},`
        const at = src.indexOf('\n\t\t},', e.metaLine);
        edits.push({ start: at, end: at, text: `\n\t\t\tAuthority: ${goLit},` });
      } else {
        edits.push({
          start: e.close,
          end: e.close,
          text: `\t\tMeta: &permissionV1.MenuMeta{\n\t\t\tAuthority: ${goLit},\n\t\t},\n`,
        });
      }
      touched.add(e.id);
    }
  }
  const out = applyEdits(src, edits);
  if (!touched.size) return out;

  const parts = [];
  let cursor = 0;
  for (const e of parseSeed(out)) {
    if (!touched.has(e.id) || e.metaLine === null) continue;
    const open = out.indexOf('{', e.metaLine) + 1;
    const close = out.indexOf('\n\t\t},', e.metaLine);
    parts.push(out.slice(cursor, open), alignMetaBlock(out.slice(open, close)));
    cursor = close;
  }
  parts.push(out.slice(cursor));
  return parts.join('');
}

// ---------------------------------------------------------------- main

function main() {
  const args = process.argv.slice(2);
  if (args.some((a) => !['--write', '--dump', '--json'].includes(a))) {
    console.error('usage: node scripts/check-route-authority.mjs [--write] [--dump] [--json]');
    process.exit(2);
  }

  const contract = parseContract(readFileSync(CONTRACT, 'utf8'));
  const systemCodes = systemPermissionCodes(readFileSync(PERMISSION_CODES, 'utf8'));
  let state = collect(contract);

  if (args.includes('--dump') || args.includes('--json')) {
    const view = {
      contract: { routes: Object.fromEntries(contract.routes), aliases: Object.fromEntries(contract.aliases) },
      frontends: {},
      seed: state.seed?.entries.map((e) => ({ fullPath: e.fullPath, name: e.name, codes: e.codes, key: e.key })),
    };
    for (const fw of FRONTENDS) {
      view.frontends[fw.id] = state.frontends[fw.id].map(({ file, routes }) => ({
        file,
        routes: routes.map((r) => ({ fullPath: r.fullPath, name: r.name ?? null, codes: r.codes, key: r.key })),
      }));
    }
    console.log(JSON.stringify(view, null, args.includes('--json') ? 2 : 0));
    process.exit(0);
  }

  if (args.includes('--write')) {
    // never rewrite the mirrors from a contract that did not parse cleanly:
    // a half-read RouteAuthority would silently unregister routes
    if (contract.problems.length || !contract.canon) {
      console.error('route-authority --write refused: fix the contract itself first:');
      for (const p of contract.problems) console.error(`  - ${p}`);
      if (!contract.canon) {
        console.error(
          '  - RouteAuthority / RoutePathAliases must stay sorted by path, one entry per line, gofmt-aligned (gofmt -w fixes the alignment)',
        );
      }
      process.exit(2);
    }
    console.log('route-authority --write:');
    for (const fw of FRONTENDS) {
      for (const parsed of state.frontends[fw.id]) {
        const out = writeFrontendFile(parsed, contract);
        if (out !== parsed.src) {
          writeFileSync(parsed.file, out);
          console.log(`  [${fw.id}] ${parsed.file}`);
        }
      }
    }
    if (state.seed) {
      const out = writeSeed(state.seed.src, state.seed.entries, contract);
      if (out !== state.seed.src) {
        writeFileSync(SEED, out);
        console.log(`  [seed] ${SEED}`);
      }
    }
    state = collect(contract);
  }

  const { problems, notices } = check(contract, state, systemCodes);
  const summary = `${contract.routes.size} paths, ${contract.aliases.size} aliases, ${FRONTENDS.length} frontends, ${state.seed?.entries.length ?? 0} seed menus`;
  if (problems.length) {
    console.error(`route-authority parity FAILED (${summary}, ${problems.length} problems):`);
    for (const p of problems) console.error(`  - ${p}`);
    if (!args.includes('--write')) {
      console.error(
        'fix: register the route in RouteAuthority (backend/pkg/constants/route_authority.go), then\n' +
          '     node scripts/check-route-authority.mjs --write to rewrite the mirrors.',
      );
    }
    process.exit(1);
  }
  console.log(`route-authority parity OK: ${summary} — frontends, seed and contract all agree.`);
  for (const n of notices) console.log(`notice: ${n}`);
}

// Pure functions are exported for scripts/check-route-authority.test.mjs; the
// CLI only runs when executed directly.
export {
  alignMetaBlock,
  appendPropEdits,
  applyEdits,
  check,
  collect,
  deletePropEdits,
  parseContract,
  parseSeed,
  scanObjects,
  scanRouteSource,
  systemPermissionCodes,
  writeFrontendFile,
  writeSeed,
  FRONTENDS,
};

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) main();
