#!/usr/bin/env node
// Unit tests for the comparison rules of check-locales.mjs.
//
// Run: node --test scripts/check-locales.test.mjs
//
// Each case is a drift that a hand-written language pack produced at least
// once: a placeholder renamed, a brace or `|` count that translation changed,
// a key dropped, a file never created, Chinese text left in a Spanish pack,
// a native language name that must stay, and a template-syntax example whose
// pseudo-name is prose.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import { BASE, CJK, checkLanguage, checkText, listLanguages, syntaxCounts, tokens } from './check-locales.mjs';

function fixture(files) {
  const root = mkdtempSync(join(tmpdir(), 'check-locales-'));
  const write = (lang, rel, data) => {
    const file = join(root, lang, rel);
    mkdirSync(join(root, lang, rel, '..'), { recursive: true });
    writeFileSync(file, typeof data === 'string' ? data : JSON.stringify(data));
  };
  for (const [lang, rel, data] of files) write(lang, rel, data);
  return { root, cleanup: () => rmSync(root, { recursive: true, force: true }) };
}

// `file › key: msg`, the shape the CLI prints.
const problems = (result, level = 'error') =>
  result.problems.filter((p) => p.level === level).map((p) => `${p.file}${p.key ? ` › ${p.key}` : ''}: ${p.msg}`);

test('tokens: i18next names, nesting and shared escapes', () => {
  assert.deepEqual(tokens('{{count}} items of {{name}}', 'i18next'), ['{{count}}', '{{name}}']);
  assert.deepEqual(tokens('{{ count , number }} and $t(\'common:ok\')', 'i18next'), ['$t(common:ok)', '{{count}}']);
  assert.deepEqual(tokens('{not a placeholder} 100% <b>ok</b>', 'i18next'), ['<b>', '<b>']);
  assert.deepEqual(tokens('%s / %d', 'i18next'), ['%d', '%s']);
});

test('tokens: vue-i18n named, list, linked; literal braces are not tokens', () => {
  assert.deepEqual(tokens('{count} 条，第 {0} 项', 'vue-i18n'), ['{0}', '{count}']);
  assert.deepEqual(tokens('{n, number} @:common.ok @.upper:title @:ns.key', 'vue-i18n'), [
    '@.upper:title',
    '@:common.ok',
    '@:ns.key',
    '{n}',
  ]);
  assert.deepEqual(tokens("literal {'{'} and {'@'}", 'vue-i18n'), []);
});

test('syntaxCounts: vue-i18n counts every brace and pipe, i18next only doubled ones', () => {
  assert.deepEqual(syntaxCounts('a {b} | c }', 'vue-i18n'), [1, 2, 1]);
  assert.deepEqual(syntaxCounts('a {b} {{c}} }}', 'i18next'), [1, 2]);
});

test('checkLanguage: placeholder, brace and pipe drift are errors', () => {
  const f = fixture([
    [BASE, 'a.json', { renamed: '{count} 条', pipe: '没有管道符', tags: '<b>粗</b>', brace: '{n} 项', ok: '保存' }],
    ['es-ES', 'a.json', { renamed: '{total} elementos', pipe: 'uno | dos', tags: '<i>ok</i>', brace: '{n} elementos', ok: 'Guardar' }],
  ]);
  try {
    const found = problems(checkLanguage({ root: f.root, syntax: 'vue-i18n' }, 'es-ES')).join('\n');
    assert.match(found, /a\.json › renamed: placeholders differ: base \{count\} vs es-ES \{total\}/);
    assert.match(found, /a\.json › pipe: \{ \/ \} \/ \| counts differ: base 0\/0\/0 vs es-ES 0\/0\/1/);
    assert.match(found, /a\.json › tags: placeholders differ/);
    assert.doesNotMatch(found, /brace|ok ›/);
  } finally {
    f.cleanup();
  }
});

test('checkLanguage: missing key, extra key, empty text, changed scalar, invalid JSON, missing and extra file', () => {
  const f = fixture([
    [BASE, 'a.json', { keep: '保留', drop: '缺失', blank: '非空', flag: true, list: ['一', '二'] }],
    [BASE, 'gone.json', { title: '标题' }],
    [BASE, 'broken.json', { title: '标题' }],
    ['fr-FR', 'a.json', { keep: 'Garder', drop: '', flag: false, list: ['un'], extra: 'trop' }],
    ['fr-FR', 'stale.json', { orphans: 'orphelins' }],
    ['fr-FR', 'broken.json', '{ not json'],
  ]);
  try {
    const result = checkLanguage({ root: f.root, syntax: 'vue-i18n' }, 'fr-FR');
    const found = problems(result).join('\n');
    assert.match(found, /a\.json › drop: empty text/);
    assert.match(found, /a\.json › flag: must stay true/);
    assert.match(found, /a\.json › blank: missing key/);
    assert.match(found, /a\.json › list\[1\]: missing key/);
    assert.match(found, /a\.json › extra: extra key/);
    assert.match(found, /gone\.json: file missing in fr-FR/);
    assert.match(found, /stale\.json: file has no zh-CN counterpart/);
    assert.match(found, /broken\.json: invalid JSON/);
    assert.equal(result.errors, 8);
  } finally {
    f.cleanup();
  }
});

test('checkText: leftovers are errors outside CJK languages, warnings for en-US, allowed when native', () => {
  const run = (lang, base, value) => {
    const out = { error: [], warn: [] };
    checkText({ root: '/x' }, lang, base, value, (m) => out.error.push(m), (m) => out.warn.push(m));
    return out;
  };
  assert.deepEqual(run('es-ES', '创建时间', '创建时间').error, ['untranslated (identical to zh-CN): "创建时间"']);
  assert.match(run('es-ES', '创建时间', 'Fecha de creación，ok').error[0], /contains Chinese characters/);
  assert.deepEqual(run('es-ES', '简体中文', '简体中文'), { error: [], warn: [] });
  assert.deepEqual(run('en-US', '简体中文', '简体中文'), { error: [], warn: [] });
  assert.match(run('en-US', '未翻译', '未翻译').warn[0], /identical to zh-CN/);
  assert.equal(run('en-US', 'x', 'x').error.length, 0);
  assert.match(run('ja-JP', '保存', '保存').warn[0], /identical to zh-CN/);
  // zh-* shares short words with the base: identity is not evidence either way.
  assert.deepEqual(run('zh-TW', '保存', '保存'), { error: [], warn: [] });
  assert.deepEqual(run('es-ES', 'page:user:title', 'page:user:title').error, ['looks like a raw i18n key: "page:user:title"']);
  assert.equal(CJK.test('한국어'), false);
  assert.equal(CJK.test('日本語'), true);
});

test('checkLanguage: template-syntax examples only need the same number of tokens', () => {
  const key = 'canvas.templateHint';
  const f = fixture([
    [BASE, '_modules/ai-agent.json', { canvas: { templateHint: '用 {{节点id.变量}} 引用' } }],
    ['ja-JP', '_modules/ai-agent.json', { canvas: { templateHint: '{{ノードid.変数}} で参照' } }],
    ['ko-KR', '_modules/ai-agent.json', { canvas: { templateHint: '참고 없음' } }],
  ]);
  try {
    assert.deepEqual(problems(checkLanguage({ root: f.root, syntax: 'i18next' }, 'ja-JP')), []);
    assert.match(problems(checkLanguage({ root: f.root, syntax: 'i18next' }, 'ko-KR')).join(''), /template example count differs: base 1 vs ko-KR 0/);
    assert.equal(key, 'canvas.templateHint');
  } finally {
    f.cleanup();
  }
});

test('listLanguages: only directories, sorted', () => {
  const f = fixture([
    [BASE, 'a.json', {}],
    ['ja-JP', 'a.json', {}],
    ['es-ES', 'a.json', {}],
  ]);
  try {
    assert.deepEqual(listLanguages(f.root), ['es-ES', 'ja-JP', 'zh-CN']);
    assert.equal(listLanguages(join(f.root, 'nope')).length, 0);
  } finally {
    f.cleanup();
  }
});
