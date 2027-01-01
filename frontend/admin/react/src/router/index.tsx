import { lazy, useState, useEffect, type ComponentType } from 'react';
import { RouterProvider } from 'react-router-dom';

import { createAccessibleRouter } from '@go-wind/admin-react';
import { useAuthStore, useUserStore } from '@go-wind/admin-react';
import { useAuth } from '@/hooks/useAuth';
import { getAccessStatic } from '@go-wind/admin-react';
import { fetchAllDictEntries } from '@/hooks/useDictCache';
import { usePreferencesStore } from '@go-wind/admin-react';
import { apiClient } from '@/api/client';
import { useI18n } from '@go-wind/admin-react';

import { Forbidden } from '@/pages/core/error';
import { AccessibleRoutesContext } from '@go-wind/admin-react';
import type { AppRouteObject, ComponentRecordType } from '@go-wind/admin-react';
import MainLayout from '@/layouts/MainLayout';
import { AuthGuard } from '@/router/guards';

import { errorRoutes } from './config/error-routes';
import { ThemeLoading } from '@go-wind/admin-react';
import { ROUTES } from '@/config/constants';
import { authRoutes } from './config/auth';
import { staticRoutes } from './config/static';
import { useDocumentTitle } from './useDocumentTitle';

// 布局组件映射（后端 component 字段 → React 组件）
// 后端模式：BasicLayout 需要包裹 AuthGuard（前端模式已在 staticRoutes 中包裹）
const AuthenticatedLayout = () => (
  <AuthGuard>
    <MainLayout />
  </AuthGuard>
);

const layoutMap: ComponentRecordType = {
  BasicLayout: AuthenticatedLayout,
};

// 页面组件映射：使用 Vite glob 懒加载所有业务页面（后端模式用）
// 后端返回的 component 路径如 "dashboard/index"，会被标准化后匹配。
// 组件在路由首次渲染时才按需加载（generate-routes-backend 已用 Suspense+Loading 包裹）。
// 禁止改回 eager: true——那会把全部页面模块及其依赖（实测 250 个请求 / 30MB+ JS）
// 静态打进启动图，dev 刷新与 prod 首屏被整体拖慢，且该成本与打开的标签数量无关。
const rawPageModules = import.meta.glob('../pages/app/**/*.tsx');

// 与 eager 时代一致的兜底：无 default 导出（或默认导出非函数组件）的文件不是页面
// （如 components 子组件），渲染期才被发现，给同款 404 占位——generator 对查不到
// key 的路径渲染的也是同款占位。
const PageNotFound = () => <div>404 - Component not found</div>;

const toLazyPage = (loader: () => Promise<unknown>) =>
  lazy(async () => {
    const mod = (await loader()) as { default?: unknown };
    const Component = mod?.default;
    return typeof Component === 'function'
      ? { default: Component as ComponentType<any> }
      : { default: PageNotFound };
  });

// 将 glob 返回的模块加载器转换为 ComponentType 映射
// globPath: "../pages/app/dashboard/index.tsx"
// 提取 app/ 之后的路径部分
//
// 关键：pageMap 的键必须与 generate-routes-backend.ts 中 normalizeViewPath 处理后端
// component 后的结果一致。后端 component 如 "dashboard/index" → "/dashboard/index"
// 所以 pageMap 键也应该是 "/dashboard" 格式（去掉 /pages/app 前缀）
const pageMap: ComponentRecordType = {};
for (const [globPath, loader] of Object.entries(rawPageModules)) {
  const LazyPage = toLazyPage(loader);

  const appMatch = globPath.match(/(?:pages|views)\/app\/(.+)/);
  if (!appMatch) continue;

  const relativePath = appMatch[1] // "dashboard/index.tsx"
    .replace(/\.tsx$/, '') // "dashboard/index"
    .replace(/\/index$/, ''); // "dashboard"

  // 生成与 normalizeViewPath 一致的键
  const normalizedKey = `/${relativePath}`; // "/dashboard"
  pageMap[normalizedKey] = LazyPage;
  pageMap[`${normalizedKey}/index`] = LazyPage; // "/dashboard/index"
  pageMap[`${normalizedKey}.tsx`] = LazyPage; // "/dashboard.tsx"
  pageMap[`${normalizedKey}/index.tsx`] = LazyPage; // "/dashboard/index.tsx"
}

// 业务模块路由在 ./business-routes.ts 中统一提取（allRoutes 组装与菜单同步共用）
import { businessRoutes } from './business-routes';
export { businessRoutes };

// 合并路由：将业务模块路由合并到主布局容器的 children 中
export const allRoutes: AppRouteObject[] = [
  ...staticRoutes.map((route) => {
    // 找到主布局容器路由（path 为 '/' 且包含 children）
    if (route.path === '/' && route.children) {
      return {
        ...route,
        children: [...route.children, ...businessRoutes],
      };
    }
    return route;
  }),
  ...authRoutes, // 认证路由（独立，不受 AuthGuard 保护）
  ...errorRoutes, // 错误路由放在最后
];

export const AppRouter = () => {
  const [routerBundle, setRouterBundle] = useState<{
    router: any;
    routes: AppRouteObject[];
  } | null>(null);
  const [loading, setLoading] = useState(true);

  const { accessToken } = useAuthStore();
  const accessMode = usePreferencesStore((s) => s.preferences.app.accessMode);
  const { t } = useI18n('common');

  const isAuthenticated = !!accessToken;

  // 全局标签标题（登录/错误页等不走 PageContainer 的路由兜底）：
  // hooks 无条件调用，内部自行判空 router/routes
  useDocumentTitle(routerBundle?.router ?? null, allRoutes);

  useEffect(() => {
    let stale = false;

    const initRouter = async () => {
      setLoading(true);

      try {
        // ========== 已认证时的初始化流程 ==========
        // 对齐 Vue 版 setupAccessGuard：权限码获取 + 字典预加载
        if (isAuthenticated) {
          try {
            const auth = useAuth();

            // 获取用户权限码（角色 + 权限码，首次会调 API）；失败=认证失效走登出
            await auth.getUserPermissionCodes();
          } catch (authErr) {
            // 认证失败（token 过期/无效）：forceLogout 已在拦截器中被调用
            // 清除 userStore 防止脏数据
            console.warn('Auth initialization failed, will redirect to login:', authErr);
            // forceLogout 已在拦截器中处理，此处清除 userStore
            useUserStore.getState().$reset();

            if (stale) return; // 已过期，不继续创建路由
          }

          // 字典预载失败不阻断进入应用：页面退化为未翻译字典码。瞬时接口抖动
          // 不应触发登出（此前与权限获取同 try，字典一抖就把用户踹回登录页）
          try {
            await fetchAllDictEntries();
          } catch (dictErr) {
            console.warn('[Router] 字典预加载失败，页面将以未翻译字典码降级渲染:', dictErr);
          }
        }

        // await 之后，通过 useAccess 获取最新合并权限（角色码 + 权限码）
        const freshPermissions = getAccessStatic().getAllPermissions();

        // 无论认证是否成功，都生成路由（未认证时 permissions 为空，AuthGuard 会拦截）
        const { router: appRouter, routes: generatedRoutes } = await createAccessibleRouter(accessMode, {
          routes: allRoutes,
          permissions: freshPermissions,
          forbiddenElement: <Forbidden />,
          fetchMenuListAsync: async () => {
            const data = await apiClient.adminPortalService.GetNavigation({});
            return data.items ?? [];
          },
          layoutMap,
          pageMap,
          defaultHomePath: ROUTES.DEFAULT_HOME,
          autoInjectRedirect: true,
          autoSort: true,
        });

        if (!stale) {
          setRouterBundle({ router: appRouter, routes: generatedRoutes });
        }
      } catch (err) {
        console.error('Router init failed:', err);
      } finally {
        if (!stale) {
          setLoading(false);
        }
      }
    };

    initRouter();

    // cleanup：当 effect 重新触发时（isAuthenticated 变化），取消上一次 initRouter
    return () => {
      stale = true;
    };
  }, [isAuthenticated, accessMode]);

  if (loading || !routerBundle)
    return <ThemeLoading fullScreen text={t('loading.initializing')} subText={t('loading.loadingRouter')} />;

  // 挂载路由树经 Context 下发：侧栏镜像实际挂载路由（后端模式=后端下发，
  // 前端模式=权限过滤后），避免后端模式侧栏回退静态全量表造成越权观感
  return (
    <AccessibleRoutesContext.Provider value={routerBundle.routes}>
      <RouterProvider router={routerBundle.router} />
    </AccessibleRoutesContext.Provider>
  );
};
