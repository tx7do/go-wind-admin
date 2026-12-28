import type { RouteRecordRaw } from 'vue-router';

import type {
  permissionservicev1_Menu as Menu,
  permissionservicev1_Menu_Type as Menu_Type,
  permissionservicev1_DeleteMenuRequest,
  permissionservicev1_GetMenuRequest,
  permissionservicev1_ListMenuResponse,
  permissionservicev1_Menu,
  permissionservicev1_MenuMeta,
  permissionservicev1_SyncMenusRequest,
} from '#/api/generated/admin/service/v1';

import { computed } from 'vue';

import { i18n } from '@vben/locales';

import {
  useMutation,
  type UseMutationOptions,
  useQuery,
  type UseQueryOptions,
} from '@tanstack/vue-query';

import { apiClient } from '#/api/client';
import { BasicLayout, IFrameView } from '#/layouts';
import { queryClient } from '#/plugins/vue-query';
import { makeUpdateMask, type PaginationQuery } from '@go-wind/admin-core';

const t = i18n.global.t;

// ==============================
// 菜单管理
// ==============================

export function useListMenus(
  query: PaginationQuery,
  options?: UseQueryOptions<permissionservicev1_ListMenuResponse, Error>,
) {
  return useQuery({
    queryKey: ['listMenus', query],
    queryFn: () => apiClient.menuService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListMenus(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listMenus', params],
    queryFn: () => apiClient.menuService.List(params.toRawParams()),
    // 选项目录（抽屉/筛选下拉）是准静态数据：60s 内复用缓存，避免每次
    // 开抽屉全量重拉（issue #9d）。写操作面通过 invalidateQueries 失效。
    staleTime: 60_000,
    retry: 0,
  });
}

export function useGetMenu(
  req: permissionservicev1_GetMenuRequest,
  options?: UseQueryOptions<permissionservicev1_Menu, Error>,
) {
  return useQuery({
    queryKey: ['getMenu', req],
    queryFn: () => apiClient.menuService.Get(req),
    ...options,
  });
}

export function useCreateMenu(
  options?: UseMutationOptions<object, Error, Record<string, any>>,
) {
  return useMutation({
    mutationFn: (values) =>
      apiClient.menuService.Create({ data: { ...values } as Menu }),
    ...options,
  });
}

export function useUpdateMenu(
  options?: UseMutationOptions<
    object,
    Error,
    { id: string; values: Record<string, any> }
  >,
) {
  return useMutation({
    // meta 必须按 "meta.xxx" 点路径进掩码：后端 menu_repo 只从带 "meta." 前缀的
    // 掩码路径提取 meta 子字段，裸 "meta" 会让 meta 整体静默不更新（图标/标题/
    // 排序保存不生效）——对齐 react 端同款修法（2026-11-17）。
    mutationFn: ({ id, values }: { id: string; values: Record<string, any> }) => {
      const { meta, ...rest } = values ?? {};
      const maskKeys = [
        ...Object.keys(rest),
        ...Object.keys(meta ?? {}).map((k) => `meta.${k}`),
      ];
      return apiClient.menuService.Update({
        id,
        data: { ...values } as any,
        updateMask: makeUpdateMask(maskKeys),
      });
    },
    ...options,
  });
}

export function useDeleteMenu(
  options?: UseMutationOptions<
    object,
    Error,
    permissionservicev1_DeleteMenuRequest
  >,
) {
  return useMutation({
    mutationFn: (data) => apiClient.menuService.Delete(data),
    ...options,
  });
}

// ==============================
// 同步菜单（将前端静态路由推送到后端）
// ==============================

export function useSyncMenus(
  options?: UseMutationOptions<
    object,
    Error,
    permissionservicev1_SyncMenusRequest
  >,
) {
  return useMutation({
    mutationFn: (data) => apiClient.menuService.SyncMenus(data),
    ...options,
  });
}

/**
 * 将前端静态路由定义转换为后端菜单同步请求格式
 *
 * 遍历路由树，提取 path / name / component / redirect / meta 等字段，
 * 映射为 permissionservicev1_Menu 结构。
 *
 * component 路径规则:
 * - 布局组件 → "BasicLayout" / "IFrameView"
 * - 页面组件 → 相对于 views/ 的路径，如 "app/opm/org_unit/index.vue"
 */
function routeToMenu(
  route: RouteRecordRaw,
  depth: number = 0,
): null | permissionservicev1_Menu {
  if (!route.path || !route.name) return null;

  // 解析 component
  let component: string | undefined;
  if (route.component) {
    const comp = route.component as any;
    if (comp === BasicLayout) {
      component = 'BasicLayout';
    } else if (comp === IFrameView) {
      component = 'IFrameView';
    } else if (typeof comp === 'function') {
      // 从 import() 路径中提取相对于 views/ 的路径
      const source = comp.toString();
      const match = source.match(/['"]([^'"]+\.vue)['"]/);
      if (match) {
        const fullPath = match[1];
        const viewsIdx = fullPath.indexOf('/views/');
        component =
          viewsIdx === -1
            ? fullPath.replace(/^(\.\.|\.\/)+/, '')
            : fullPath.slice(viewsIdx + '/views/'.length);
      }
    }
  }

  const menu: permissionservicev1_Menu = {
    name: route.name as string,
    path: route.path,
    type: depth === 0 ? 'CATALOG' : 'MENU',
    component,
    children: undefined,
    redirect: route.redirect as string | undefined,
    meta: route.meta as permissionservicev1_MenuMeta | undefined,
  };

  if (route.children && route.children.length > 0) {
    menu.children = route.children
      .map((child) => routeToMenu(child as RouteRecordRaw, depth + 1))
      .filter((item): item is permissionservicev1_Menu => item !== null);
  }

  return menu;
}

/**
 * 将前端静态路由定义列表转换为后端菜单同步请求
 */
export function buildSyncMenusRequest(
  routes: RouteRecordRaw[],
): permissionservicev1_SyncMenusRequest {
  const items = routes
    .map((route) => routeToMenu(route))
    .filter((item): item is permissionservicev1_Menu => item !== null);
  // UI 固定走 MERGE（保 ID、不废角色授权）；REPLACE 仅保留在 API 层供全量重建使用
  return { items, mode: 'MERGE' };
}

// ==============================
// 菜单枚举与工具函数
// ==============================

export const menuTypeList = computed(() => [
  { value: 'CATALOG', label: t('enum.menu.type.CATALOG') },
  { value: 'MENU', label: t('enum.menu.type.MENU') },
  { value: 'BUTTON', label: t('enum.menu.type.BUTTON') },
  { value: 'EMBEDDED', label: t('enum.menu.type.EMBEDDED') },
  { value: 'LINK', label: t('enum.menu.type.LINK') },
]);

export function menuTypeToName(menuType: any): string {
  const values = menuTypeList.value;
  const matchedItem = values.find((item) => item.value === menuType);
  return matchedItem ? matchedItem.label : '';
}

// 类型分类色使用 antd 预设调色板名（由主题 token 驱动，亮/暗自动切换），
// 保留各类型区分度，避免硬编码 hex 在暗黑下产生刺眼浅色块。
export function menuTypeToColor(
  menuType: Menu_Type,
): 'red' | 'green' | 'blue' | 'purple' | 'default' {
  switch (menuType) {
    case 'BUTTON': {
      return 'red';
    }
    case 'CATALOG': {
      return 'green';
    }
    case 'EMBEDDED': {
      return 'blue';
    }
    case 'LINK': {
      return 'purple';
    }
    case 'MENU': {
      return 'blue';
    }
    default: {
      return 'default';
    }
  }
}

export const isCatalog = (type: string) => type === 'CATALOG';
export const isMenu = (type: string) => type === 'MENU';
export const isButton = (type: string) => type === 'BUTTON';
export const isEmbedded = (type: string) => type === 'EMBEDDED';
export const isLink = (type: string) => type === 'LINK';

export function travelMenuChild(
  nodes: Menu[] | undefined,
  parent: Menu,
): boolean {
  if (nodes === undefined) return false;
  if (parent.parentId === '0' || parent.parentId === undefined) {
    nodes.push(parent);
    return true;
  }
  for (const node of nodes) {
    if (node === undefined) continue;
    if (node.id === parent.parentId) {
      if (node.children !== undefined) node.children.push(parent);
      return true;
    }
    if (travelMenuChild(node.children, parent)) return true;
  }
  return false;
}

export function buildMenuTree(menus: Menu[]): Menu[] {
  // 深拷贝，避免修改 vue-query 缓存中的原始数据
  const cloned = structuredClone(menus);
  const tree: Menu[] = [];
  for (const menu of cloned) {
    if (!menu) continue;
    if (menu.parentId !== '0' && menu.parentId !== undefined) continue;
    tree.push(menu);
  }
  for (const menu of cloned) {
    if (!menu) continue;
    if (menu.parentId === '0' || menu.parentId === undefined) continue;
    if (travelMenuChild(tree, menu)) continue;
    tree.push(menu);
  }
  sortMenuTree(tree);
  return tree;
}

function sortMenuTree(nodes: Menu[]) {
  nodes.sort((a, b) => {
    const orderDiff = (a.meta?.order ?? 0) - (b.meta?.order ?? 0);
    if (orderDiff !== 0) return orderDiff;
    return Number(a.id ?? 0) - Number(b.id ?? 0);
  });
  for (const node of nodes) {
    if (node.children?.length) {
      sortMenuTree(node.children);
    }
  }
}
