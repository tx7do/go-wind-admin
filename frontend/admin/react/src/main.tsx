// TEMP-PROBE: 全局错误捕获（诊断 splash 挂死，读完即删）
try {
  const w = window as any;
  w.__errs = [];
  w.addEventListener('error', (e: ErrorEvent) => {
    const arr = w.__errs;
    arr.push({ type: 'error', msg: String(e.message).slice(0, 300), file: String(e.filename || '').slice(-100), line: e.lineno });
  });
  w.addEventListener('unhandledrejection', (e: PromiseRejectionEvent) => {
    const arr = w.__errs;
    arr.push({ type: 'rejection', msg: String(e.reason).slice(0, 300) });
  });
  const origErr = console.error.bind(console);
  console.error = (...a: unknown[]) => {
    w.__errs.push({ type: 'console.error', msg: a.map((x) => String(x)).join(' ').slice(0, 300) });
    origErr(...a);
  };
} catch { /* 探针失败不影响启动 */ }

import React from 'react';
import ReactDOM from 'react-dom/client';
import { App as AntdApp } from 'antd';

import { QueryClientProvider } from '@tanstack/react-query';

// Devtools 仅在开发环境导入，生产构建时自动 tree-shake；
// 另设 VITE_QUERY_DEVTOOLS=false 可在 dev 下关闭（其悬浮球会遮挡右下角弹层按钮，自动化走查/录屏时可关）。
const ReactQueryDevtools =
  import.meta.env.DEV && import.meta.env.VITE_QUERY_DEVTOOLS !== 'false'
    ? await import('@tanstack/react-query-devtools').then((m) => m.ReactQueryDevtools)
    : () => null;

import { ThemeProvider, queryClient } from '@go-wind/admin-react';
import { bootstrap } from '@/bootstrap.ts';

// 样式
import 'nprogress/nprogress.css';
import '@go-wind/admin-react/style.css';

import './styles/global.css';
import './styles/tailwind.css';
import './styles/skeleton-force-dark.css';
import './styles/pro-layout-overrides.css';
import './styles/pro-components-dark.css';
import './styles/semantic-text.css';

import './index.css';
import App from './app.tsx';

// 执行全局初始化
bootstrap()
  .then(() => {
    const root = ReactDOM.createRoot(document.getElementById('root')!);

    root.render(
      <React.StrictMode>
        <QueryClientProvider client={queryClient}>
          <ThemeProvider>
            <AntdApp>
              <App />
            </AntdApp>
          </ThemeProvider>

          <ReactQueryDevtools initialIsOpen={false} />
        </QueryClientProvider>
      </React.StrictMode>,
    );
  })
  .catch((e) => {
    // bootstrap 失败（如 i18n 资源加载失败）时 React 永远不会挂载，页面会停在
    // 启动加载页上。必须带出原始错误（不吞错），并在加载页给出可见提示避免无限空白。
    // 此时 i18n 不一定可用，提示用静态双语短句。
    console.error('[Bootstrap] 应用启动初始化失败:', e);
    const title = document.querySelector('.app-loading-title');
    if (title) {
      title.textContent = '应用加载失败，请刷新重试 / Failed to load, please refresh';
    }
    const spinner = document.querySelector('.app-loading-spinner');
    if (spinner) {
      (spinner as HTMLElement).style.display = 'none';
    }
  });
