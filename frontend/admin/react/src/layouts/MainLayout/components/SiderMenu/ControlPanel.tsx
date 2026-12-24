import { Button, Tooltip } from 'antd';
import {
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  PushpinOutlined,
  PushpinFilled,
} from '@ant-design/icons';
import { useI18n } from '@go-wind/admin-react';

interface ControlPanelProps {
  collapsed: boolean;
  isDark: boolean;
  expandOnHover: boolean;
  onToggleExpandOnHover: () => void;
  onToggleCollapse: () => void;
}

export const ControlPanel = ({
  collapsed,
  isDark,
  expandOnHover,
  onToggleExpandOnHover,
  onToggleCollapse,
}: ControlPanelProps) => {
  void isDark;
  const { t } = useI18n('common');

  return (
    <div
      style={{
        borderTop: '1px solid var(--ant-color-border-secondary)',
        padding: collapsed ? '6px 0' : '6px 10px',
        display: 'flex',
        justifyContent: collapsed ? 'center' : 'space-between',
        alignItems: 'center',
        flexShrink: 0,
      }}
    >
      {/* 折叠/展开按钮（48px 折叠态下仅居中展示此钮，避免横向并排裁切） */}
      <Tooltip
        title={collapsed ? t('sidebar.expandMenu') : t('sidebar.collapseMenu')}
        placement={collapsed ? 'right' : 'top'}
      >
        <Button
          type="text"
          icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
          aria-label={collapsed ? t('sidebar.expandMenu') : t('sidebar.collapseMenu')}
          onClick={onToggleCollapse}
          style={{
            color: 'var(--ant-color-text-secondary)',
            width: 32,
            height: 32,
            borderRadius: 8,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
          }}
        />
      </Tooltip>

      {/* 固定/自动按钮：仅展开态展示，避免在 48px 折叠轨里溢出截断 */}
      {!collapsed && (
        <Tooltip
          title={expandOnHover ? t('sidebar.switchToManual') : t('sidebar.switchToAuto')}
        >
          <Button
            type="text"
            icon={!expandOnHover ? <PushpinFilled /> : <PushpinOutlined />}
            aria-label={expandOnHover ? t('sidebar.switchToManual') : t('sidebar.switchToAuto')}
            onClick={onToggleExpandOnHover}
            style={{
              color: !expandOnHover
                ? 'var(--gowind-primary-text)'
                : 'var(--ant-color-text-secondary)',
              width: 32,
              height: 32,
              borderRadius: 8,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
            }}
          />
        </Tooltip>
      )}
    </div>
  );
};

export default ControlPanel;
