#!/usr/bin/env node
// Unit tests for the scanner and the edit helpers of check-route-authority.mjs.
//
// Run: node --test scripts/check-route-authority.test.mjs
//
// Each case pins a bug that slipped through a hand review of --write output
// at least once: values compared with their leading blank, a comma inside a
// nested array taken for a property boundary, indentation taken from the
// closing brace instead of the sibling properties, a comma appended after a
// trailing comment, a comma edit landing inside a line another edit deletes
// whole, and alignment runs broken by comment lines.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  alignMetaBlock,
  applyEdits,
  appendPropEdits,
  check,
  deletePropEdits,
  parseContract,
  parseSeed,
  scanObjects,
  scanRouteSource,
  writeFrontendFile,
  writeSeed,
} from './check-route-authority.mjs';

const PA = 'sys:platform_admin';
const TM = 'sys:tenant_manager';
const contractOf = (entries) => ({ routes: new Map(entries), aliases: new Map() });
const L = (text) => `${text}\n`;

function scan(src) {
  const parsed = scanRouteSource(src, 'fixture.ts');
  for (const r of parsed.routes) r.key = r.fullPath;
  return parsed;
}

const summary = (parsed) =>
  parsed.routes.map((r) => `${r.fullPath}=${r.codes === null ? 'none' : JSON.stringify(r.codes)}`).join(' | ');

// ---------------------------------------------------------------- scanner

test('scanner: nested and absolute paths, authority inside meta, both quote styles', () => {
  const parsed = scan(L(`import { createLazyRoute } from '@go-wind/admin-react';

export const demoRoutes = [
  {
    name: "demo",
    path: "demo",
    meta: { title: "routes:demo", order: 1 },
    children: [
      {
        name: "demo-list",
        path: "list", // relative child
        element: createLazyRoute(() => import("@/pages/app/demo/list")),
        meta: {
          title: "routes:demo-list",
          authority: ["sys:platform_admin", "sys:tenant_manager"],
        },
      },
      { path: "/absolute", name: "Absolute", redirect: "/x", meta: { authority: ["sys:tenant_manager"] } },
      { name: "dynamic", path: makePath("x"), meta: {} },
    ],
  },
];`));
  assert.equal(
    summary(parsed),
    '/demo=none | /demo/list=["sys:platform_admin","sys:tenant_manager"] | /absolute=["sys:tenant_manager"]',
  );
  assert.equal(parsed.routes[1].parentRoute, parsed.routes[0]);
  assert.equal(parsed.routes[2].parentRoute, parsed.routes[0]);
  assert.equal(parsed.routes[0].name, 'demo');
});

test('scanner: comments, strings and ternaries are not properties or boundaries', () => {
  const parsed = scan(L(`const routes = [
  {
    // path: "/fake-in-comment"
    name: "demo",
    path: "/demo", // authority: ["nope"]
    meta: { title: "a } { b, c: d", note: cond ? { x: 1 } : { y: 2 }, authority: ["sys:tenant_manager"] },
  },
];`));
  assert.equal(summary(parsed), '/demo=["sys:tenant_manager"]');
});

// ---------------------------------------------------------------- frontends

test('write: commented permission lines go, authority lands level with its siblings', () => {
  const src = L(`const routes = [
  {
    name: "demo",
    path: "demo",
    meta: {
      title: "routes:demo",
      order: 1,
      // permission: "sys:platform_admin", // 开发阶段暂时注释
    },
    children: [
      {
        name: "demo-list",
        path: "list",
        meta: {
          title: "routes:demo-list",
          // permission: "sys:platform_admin", // 开发阶段暂时注释
          order: 1,
        },
      },
    ],
  },
];`);
  const want = L(`const routes = [
  {
    name: "demo",
    path: "demo",
    meta: {
      title: "routes:demo",
      order: 1,
      authority: ["sys:platform_admin", "sys:tenant_manager"],
    },
    children: [
      {
        name: "demo-list",
        path: "list",
        meta: {
          title: "routes:demo-list",
          order: 1,
          authority: ["sys:platform_admin"],
        },
      },
    ],
  },
];`);
  const contract = contractOf([
    ['/demo', [PA, TM]],
    ['/demo/list', [PA]],
  ]);
  const out = writeFrontendFile(scan(src), contract);
  assert.equal(out, want);
  // idempotent
  assert.equal(writeFrontendFile(scan(out), contract), want);
});

test('write: last property without a trailing comma but with a comment keeps the comma before the comment', () => {
  const src = L(`const routes = [
  {
    path: "demo",
    meta: {
      title: "routes:demo",
      affixTab: true // 固定标签
    },
  },
];`);
  assert.equal(
    writeFrontendFile(scan(src), contractOf([['/demo', [PA]]])),
    L(`const routes = [
  {
    path: "demo",
    meta: {
      title: "routes:demo",
      affixTab: true, // 固定标签
      authority: ["sys:platform_admin"],
    },
  },
];`),
  );
});

test('write: single-line meta, empty meta, missing meta', () => {
  const src = L(`const routes = [
  { path: "a", meta: { title: "a" } },
  { path: "b", meta: {} },
  { path: "c", name: "c" },
];`);
  assert.equal(
    writeFrontendFile(
      scan(src),
      contractOf([
        ['/a', [PA]],
        ['/b', [PA]],
        ['/c', [PA]],
      ]),
    ),
    L(`const routes = [
  { path: "a", meta: { title: "a", authority: ["sys:platform_admin"] } },
  { path: "b", meta: { authority: ["sys:platform_admin"] } },
  { path: "c", name: "c", meta: {
      authority: ["sys:platform_admin"],
    } },
];`),
  );
});

test('write: open route drops its authority; unregistered routes are left alone', () => {
  const src = L(`const routes = [
  {
    path: "a",
    meta: {
      title: "a",
      authority: ["sys:platform_admin"],
    },
  },
  { path: "b", meta: { title: "b", authority: ["sys:platform_admin"] } },
  { path: "zz", meta: { title: "zz", authority: ["sys:tenant_manager"] } },
];`);
  assert.equal(
    writeFrontendFile(scan(src), contractOf([['/a', []], ['/b', []]])),
    L(`const routes = [
  {
    path: "a",
    meta: {
      title: "a",
    },
  },
  { path: "b", meta: { title: "b" } },
  { path: "zz", meta: { title: "zz", authority: ["sys:tenant_manager"] } },
];`),
  );
});

test("write: codes are compared as a set but written in contract order and the file's quote style", () => {
  const src = L(`const routes = [
  { path: 'a', meta: { authority: ['sys:tenant_manager', 'sys:platform_admin'] } },
  { path: 'b', meta: { authority: ['sys:platform_admin', 'sys:tenant_manager'] } },
];`);
  assert.equal(
    writeFrontendFile(scan(src), contractOf([['/a', [PA, TM]], ['/b', [PA, TM]]])),
    L(`const routes = [
  { path: 'a', meta: { authority: ['sys:platform_admin', 'sys:tenant_manager'] } },
  { path: 'b', meta: { authority: ['sys:platform_admin', 'sys:tenant_manager'] } },
];`),
  );
});

// ---------------------------------------------------------------- edit helpers

test('appendPropEdits: indentation follows the sibling property; comma after the value, before a comment', () => {
  const withComment = L(`const o = {
  a: 1 // note
};`);
  const objOf = (src) => scanObjects(src).find((o) => o.props.has('a'));
  assert.equal(
    applyEdits(withComment, appendPropEdits(withComment, objOf(withComment), 'b', '2')),
    L(`const o = {
  a: 1, // note
  b: 2,
};`),
  );
  const commaless = L(`const o = {
  a: 1,
};`);
  assert.equal(
    applyEdits(commaless, appendPropEdits(commaless, objOf(commaless), 'b', '2')),
    L(`const o = {
  a: 1,
  b: 2,
};`),
  );
});

test('deletePropEdits: alone on its line with a trailing comment', () => {
  const src = L(`  {
    a: 1,
    authority: ['x'], // note
  },`);
  const prop = { keyStart: src.indexOf('authority'), valueStart: src.indexOf("['x']"), valueEnd: src.indexOf("['x']") + 5 };
  assert.equal(applyEdits(src, deletePropEdits(src, prop)), L(`  {
    a: 1,
  },`));
});

test('deletePropEdits: last property of a single-line object loses the comma in front', () => {
  const src = '{ a: 1, authority: [] }';
  const prop = scanObjects(src)[0].props.get('authority');
  assert.equal(applyEdits(src, deletePropEdits(src, prop)), '{ a: 1 }');
});

// ---------------------------------------------------------------- seed

const SEED_FIXTURE = L(`package constants

var DefaultMenus = []*permissionV1.Menu{
	{
		Id:       trans.Ptr(int64(1)),
		ParentId: nil,
		Name:     trans.Ptr("Demo"),
		Path:     trans.Ptr("/demo"),
		Meta: &permissionV1.MenuMeta{
			Title: trans.Ptr("menu.demo"),
			Icon:  trans.Ptr("lucide:folder"),
		},
	},
	{
		Id:       trans.Ptr(int64(2)),
		ParentId: trans.Ptr(int64(1)),
		Name:     trans.Ptr("DemoList"),
		Path:     trans.Ptr("list"),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.demo.list"),
			Order:     trans.Ptr(int32(1)),
			Authority: []string{"sys:tenant_manager"},
		},
	},
	{
		Id:       trans.Ptr(int64(3)),
		ParentId: trans.Ptr(int64(1)),
		Name:     trans.Ptr("DemoLegacy"),
		Path:     trans.Ptr("legacy"),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.demo.legacy"),
			Icon:      trans.Ptr("lucide:folder"),
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:       trans.Ptr(int64(4)),
		ParentId: trans.Ptr(int64(1)),
		Name:     trans.Ptr("NoMeta"),
		Path:     trans.Ptr("no-meta"),
	},
	{
		Id:        trans.Ptr(int64(5)),
		ParentId:  trans.Ptr(int64(1)),
		Name:      trans.Ptr("Commented"),
		Path:      trans.Ptr("commented"),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.demo.commented"),
			Icon:      trans.Ptr("lucide:folder"),
			// 两行注释不打断对齐段
			// 第二行
			Authority: []string{"sys:tenant_manager"},
		},
	},
	{
		Id:       trans.Ptr(int64(6)),
		ParentId: trans.Ptr(int64(1)),
		Name:     trans.Ptr("Absolute"),
		Path:     trans.Ptr("/demo-absolute"),
		Meta: &permissionV1.MenuMeta{
			Title: trans.Ptr("menu.demo.absolute"),
		},
	},
}

var DefaultConfigs = []*configV1.Config{}
`);

const SEED_EXPECTED = L(`package constants

var DefaultMenus = []*permissionV1.Menu{
	{
		Id:       trans.Ptr(int64(1)),
		ParentId: nil,
		Name:     trans.Ptr("Demo"),
		Path:     trans.Ptr("/demo"),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.demo"),
			Icon:      trans.Ptr("lucide:folder"),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:       trans.Ptr(int64(2)),
		ParentId: trans.Ptr(int64(1)),
		Name:     trans.Ptr("DemoList"),
		Path:     trans.Ptr("list"),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.demo.list"),
			Order:     trans.Ptr(int32(1)),
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
	{
		Id:       trans.Ptr(int64(3)),
		ParentId: trans.Ptr(int64(1)),
		Name:     trans.Ptr("DemoLegacy"),
		Path:     trans.Ptr("legacy"),
		Meta: &permissionV1.MenuMeta{
			Title: trans.Ptr("menu.demo.legacy"),
			Icon:  trans.Ptr("lucide:folder"),
		},
	},
	{
		Id:       trans.Ptr(int64(4)),
		ParentId: trans.Ptr(int64(1)),
		Name:     trans.Ptr("NoMeta"),
		Path:     trans.Ptr("no-meta"),
		Meta: &permissionV1.MenuMeta{
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:        trans.Ptr(int64(5)),
		ParentId:  trans.Ptr(int64(1)),
		Name:      trans.Ptr("Commented"),
		Path:      trans.Ptr("commented"),
		Meta: &permissionV1.MenuMeta{
			Title:     trans.Ptr("menu.demo.commented"),
			Icon:      trans.Ptr("lucide:folder"),
			// 两行注释不打断对齐段
			// 第二行
			Authority: []string{"sys:platform_admin"},
		},
	},
	{
		Id:       trans.Ptr(int64(6)),
		ParentId: trans.Ptr(int64(1)),
		Name:     trans.Ptr("Absolute"),
		Path:     trans.Ptr("/demo-absolute"),
		Meta: &permissionV1.MenuMeta{
			Title: trans.Ptr("menu.demo.absolute"),
		},
	},
}

var DefaultConfigs = []*configV1.Config{}
`);

test('parseSeed: full paths through the parent chain, relative and absolute children', () => {
  assert.deepEqual(
    parseSeed(SEED_FIXTURE).map((e) => `${e.fullPath}=${e.codes === null ? 'none' : JSON.stringify(e.codes)}`),
    [
      '/demo=none',
      '/demo/list=["sys:tenant_manager"]',
      '/demo/legacy=["sys:platform_admin"]',
      '/demo/no-meta=none',
      '/demo/commented=["sys:tenant_manager"]',
      '/demo-absolute=none',
    ],
  );
});

test('writeSeed: replace, insert with gofmt alignment, drop with re-narrowing, new Meta block, comment runs', () => {
  const contract = contractOf([
    ['/demo', [PA, TM]],
    ['/demo/list', [PA, TM]],
    ['/demo/legacy', []],
    ['/demo/no-meta', [PA]],
    ['/demo/commented', [PA]],
    ['/demo-absolute', []],
  ]);
  const keyed = (src) => parseSeed(src).map((e) => ((e.key = e.fullPath), e));
  const out = writeSeed(SEED_FIXTURE, keyed(SEED_FIXTURE), contract);
  assert.equal(out, SEED_EXPECTED);
  // idempotent
  assert.equal(writeSeed(out, keyed(out), contract), SEED_EXPECTED);
  // a contract that already matches leaves the file byte-identical
  const asIs = contractOf([
    ['/demo', []],
    ['/demo/list', [TM]],
    ['/demo/legacy', [PA]],
    ['/demo/no-meta', []],
    ['/demo/commented', [TM]],
    ['/demo-absolute', []],
  ]);
  assert.equal(writeSeed(SEED_FIXTURE, keyed(SEED_FIXTURE), asIs), SEED_FIXTURE);
});

test('alignMetaBlock: comment lines keep the run, blank lines break it', () => {
  assert.equal(
    alignMetaBlock(['', '\t\t\tTitle: trans.Ptr("a"),', '\t\t\tIcon: trans.Ptr("b"),', '\t\t\t// note', '\t\t\tAuthority: []string{"x"},'].join('\n')),
    ['', '\t\t\tTitle:     trans.Ptr("a"),', '\t\t\tIcon:      trans.Ptr("b"),', '\t\t\t// note', '\t\t\tAuthority: []string{"x"},'].join('\n'),
  );
  assert.equal(
    alignMetaBlock(['', '\t\t\tTitle: trans.Ptr("a"),', '', '\t\t\tAuthority: []string{"x"},'].join('\n')),
    ['', '\t\t\tTitle: trans.Ptr("a"),', '', '\t\t\tAuthority: []string{"x"},'].join('\n'),
  );
});

// ---------------------------------------------------------------- contract

test('parseContract: canonical layout parses; hand-edited lines and unsorted paths are reported', () => {
  const ok = parseContract(L(`package constants

var RouteAuthority = map[string][]string{
	"/a":   {},
	"/a/b": {"sys:platform_admin"},
	"/c":   {"sys:platform_admin", "sys:tenant_manager"},
}

var RoutePathAliases = map[string]string{
	"/x": "/a",
}
`));
  assert.deepEqual([...ok.routes], [['/a', []], ['/a/b', [PA]], ['/c', [PA, TM]]]);
  assert.deepEqual([...ok.aliases], [['/x', '/a']]);
  assert.equal(ok.canon, true);
  assert.deepEqual(ok.problems, []);

  // right alignment, wrong order
  const unsorted = parseContract(L(`var RouteAuthority = map[string][]string{
	"/c": {},
	"/a": {},
}

var RoutePathAliases = map[string]string{
}
`));
  assert.equal(unsorted.canon, false);

  // right order, alignment and commas lost by a hand edit
  const handEdited = parseContract(L(`var RouteAuthority = map[string][]string{
	"/a":  {}
}

var RoutePathAliases = map[string]string{
	"/x": "/a"
}
`));
  assert.equal(handEdited.problems.length, 2);
});

// ---------------------------------------------------------------- check

// A contract that is fully served by every frontend, so only the seed notices fire.
function stateWith(seedSrc, contractRoutes) {
  const frontends = Object.fromEntries(
    ['react', 'vue-element', 'vue-vben'].map((id) => [
      id,
      [
        {
          file: 'fixture',
          src: '',
          routes: [...contractRoutes].map(([key, codes]) => ({
            key,
            fullPath: key,
            codes,
            obj: { start: 0 },
            parentRoute: null,
          })),
        },
      ],
    ]),
  );
  const entries = parseSeed(seedSrc).map((e) => ({ ...e, key: e.fullPath }));
  return { frontends, seed: { src: seedSrc, entries } };
}

const seededMenus = (paths) =>
  L(`var DefaultMenus = []*permissionV1.Menu{
${paths
  .map(
    (p, i) => `	{
		Id:       trans.Ptr(int64(${i + 1})),
		Name:     trans.Ptr("M${i}"),
		Path:     trans.Ptr("${p}"),
		Meta: &permissionV1.MenuMeta{
			Authority: []string{"sys:platform_admin", "sys:tenant_manager"},
		},
	},
`,
  )
  .join('')}

var DefaultConfigs = []*configV1.Config{}
`);

test('check: seed gaps split into overlooked and deliberate (SEED_EXEMPT); a stale exemption is reported', () => {
  const routes = new Map([
    ['/bi', [PA, TM]],
    ['/bi/dashboard', [PA, TM]],
    ['/demo', [PA, TM]],
    ['/demo/extra', [PA, TM]],
  ]);
  const contract = { routes, aliases: new Map(), problems: [], canon: true };

  // nothing seeded: /bi is deliberate, the other three are overlooked
  let out = check(contract, stateWith(seededMenus(['/bi']), routes), new Set([PA, TM]));
  assert.deepEqual(out.problems, []);
  assert.match(out.notices.join('\n'), /contract paths the seed does not carry \(2\): \/demo, \/demo\/extra/);
  assert.match(out.notices.join('\n'), /deliberately kept out of the seed \(1\): \/bi\/dashboard .*Module enum has no BI value/);

  // /bi/dashboard in the seed: no longer "missing", but its exemption is stale
  out = check(contract, stateWith(seededMenus(['/bi', '/bi/dashboard']), routes), new Set([PA, TM]));
  assert.doesNotMatch(out.notices.join('\n'), /deliberately kept out/);
  assert.match(out.notices.join('\n'), /SEED_EXEMPT still lists paths the seed now carries \(drop them\): \/bi, \/bi\/dashboard/);
});
