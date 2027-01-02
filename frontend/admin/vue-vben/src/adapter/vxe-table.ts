import { h } from 'vue';

import { setupVbenVxeTable, useVbenVxeGrid } from '@vben/plugins/vxe-table';

import { Button, Image } from 'ant-design-vue';

import { useVbenForm } from './form';

setupVbenVxeTable({
  configVxeTable: (vxeUI) => {
    vxeUI.setConfig({
      grid: {
        align: 'center',
        border: false,
        columnConfig: {
          resizable: true,
        },
        minHeight: 180,
        formConfig: {
          // 全局禁用vxe-table的表单配置，使用formOptions
          enabled: false,
        },
        proxyConfig: {
          autoLoad: true,
          response: {
            result: 'items',
            total: 'total',
            list: 'items',
          },
          showActiveMsg: true,
          showResponseMsg: false,
        },
        round: true,
        showOverflow: true,
        size: 'small',
      },
    });

    // 表格工具栏内建全屏钮（zoom 工具）图标：vxe 字体字形与三端统一的 lucide
    // 四角括号对（顶栏 VbenFullScreen 的 Maximize/Minimize）不同族，setIcon 指向
    // style.css 里的 mask 自绘类；退出全屏=括角内收（Minimize）
    vxeUI.setIcon({
      TOOLBAR_TOOLS_FULLSCREEN: 'vben-icon-toolbar-fullscreen',
      TOOLBAR_TOOLS_MINIMIZE: 'vben-icon-toolbar-fullscreen-exit',
    });

    // 表格配置项可以用 cellRender: { name: 'CellImage' },
    // vxe 新版（@vxe-ui/core 4.4+）内置了 CellImage/CellLink 渲染器，直接 add
    // 会刷"参数 renderTableDefault 重复定义"警告；先 delete 再覆盖为 antd 实现
    vxeUI.renderer.delete('CellImage');
    vxeUI.renderer.add('CellImage', {
      renderTableDefault(_renderOpts, params) {
        const { column, row } = params;
        return h(Image, { src: row[column.field] });
      },
    });

    // 表格配置项可以用 cellRender: { name: 'CellLink' },
    vxeUI.renderer.delete('CellLink');
    vxeUI.renderer.add('CellLink', {
      renderTableDefault(renderOpts) {
        const { props } = renderOpts;
        return h(
          Button,
          { size: 'small', type: 'link' },
          { default: () => props?.text },
        );
      },
    });

    // 这里可以自行扩展 vxe-table 的全局配置，比如自定义格式化
    // vxeUI.formats.add
  },
  useVbenForm,
});

export { useVbenVxeGrid };
export { VxeColumn, VxeTable } from '@vben/plugins/vxe-table';

export type * from '@vben/plugins/vxe-table';
