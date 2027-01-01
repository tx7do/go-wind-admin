/* eslint-disable @typescript-eslint/no-explicit-any */
// 一次性載入 _core + _modules 下所有 JSON（eager: true 靜態）
const allModules = import.meta.glob<Record<string, any>>(
    './_core/*.json',
    { eager: true, import: 'default' },
);

const extModules = import.meta.glob<Record<string, any>>(
    './_modules/*.json',
    { eager: true, import: 'default' },
);

// 路由標題按域拆分在 _core/routes/<域>.json（與 router/modules/ 一一對應），
// 這裡合併回單一 routes 命名空間——新增模組只需新增檔案，不改共享 routes.json
const routeFiles = import.meta.glob<Record<string, any>>(
    './_core/routes/*.json',
    { eager: true, import: 'default' },
);

// 路徑 → 命名空間：'./_core/common.json' → 'common'，'./_modules/dashboard.json' → 'dashboard'
const toNs = (path: string): string | null => {
    const match = path.match(/\.\/(?:_core|_modules)\/(.+)\.json$/);
    return match ? match[1] : null;
};

const buildMap = (glob: Record<string, any>) =>
    Object.entries(glob).reduce((map, [path, data]) => {
        const ns = toNs(path);
        if (ns) map[ns] = data?.default ?? data;
        return map;
    }, {} as Record<string, Record<string, any>>);

// 合併核心 + 擴充套件
const coreMap = buildMap(allModules);
coreMap['routes'] = Object.values(routeFiles).reduce<Record<string, any>>(
    (acc, data) => Object.assign(acc, data?.default ?? data),
    {},
);
const extMap = buildMap(extModules);

export const zhTW = {
    ...coreMap,
    ...extMap,
} as const;

// 型別匯出
export type ZhTWResources = typeof zhTW;

// 所有命名空間清單
export const allNamespaces = Object.keys(zhTW);
