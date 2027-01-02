import { useCallback, useEffect, useState } from 'react';
import { Button, Checkbox, TimePicker, Spin, Switch, Tag, App } from 'antd';
import { BellOutlined, ClockCircleOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/api/client';
import dayjs, { type Dayjs } from 'dayjs';

const minutesToDayjs = (minutes: number) => dayjs().startOf('day').add(minutes, 'minute');

const dayjsToMinutes = (value: Dayjs | undefined): number | undefined => {
  if (!value?.isValid?.()) return undefined;
  return value.hour() * 60 + value.minute();
};

const NotificationPreference = () => {
  const { t } = useTranslation('profile');
  const { message } = App.useApp();
  const [saving, setSaving] = useState(false);

  const prefQuery = useQuery({
    queryKey: ['myNotificationPreference'],
    queryFn: () => apiClient.notificationPreferenceService.GetMyNotificationPreference({}),
  });
  const categoriesQuery = useQuery({
    queryKey: ['myNotifiableCategories'],
    queryFn: () => apiClient.notificationPreferenceService.ListMyNotificationCategories({}),
  });

  const [quietEnabled, setQuietEnabled] = useState<boolean>(false);
  const [quietStart, setQuietStart] = useState<Dayjs | undefined>(minutesToDayjs(1320));
  const [quietEnd, setQuietEnd] = useState<Dayjs | undefined>(minutesToDayjs(480));
  const [mutedCategoryIds, setMutedCategoryIds] = useState<string[]>([]);

  useEffect(() => {
    const pref = prefQuery.data;
    if (!pref) return;
    setQuietEnabled(!!pref.quietEnabled);
    setQuietStart(minutesToDayjs(pref.quietStartMinute ?? 1320));
    setQuietEnd(minutesToDayjs(pref.quietEndMinute ?? 480));
    setMutedCategoryIds(pref.mutedCategoryIds ?? []);
  }, [prefQuery.data]);

  const handleSave = useCallback(async () => {
    const startMinute = dayjsToMinutes(quietStart);
    const endMinute = dayjsToMinutes(quietEnd);
    if (quietEnabled && (startMinute === undefined || endMinute === undefined)) {
      message.warning(t('notification.quietTimeRequired'));
      return;
    }
    if (quietEnabled && startMinute === endMinute) {
      message.warning(t('notification.quietZeroWidth'));
      return;
    }

    setSaving(true);
    try {
      await apiClient.notificationPreferenceService.UpdateMyNotificationPreference({
        quietEnabled,
        quietStartMinute: startMinute,
        quietEndMinute: endMinute,
        mutedCategoryIds,
      });
      message.success(t('notification.saveSuccess'));
      prefQuery.refetch();
    } catch (error: any) {
      console.error('Failed to save notification preferences:', error);
      message.error(error.message || t('notification.saveFailed'));
    } finally {
      setSaving(false);
    }
  }, [quietEnabled, quietStart, quietEnd, mutedCategoryIds, prefQuery, message, t]);

  if (prefQuery.isLoading) {
    return <Spin className="my-12 block" />;
  }

  const categoryOptions = (categoriesQuery.data?.items ?? []).map((c) => ({
    label: c.name ?? '',
    value: c.id ?? '',
  }));
  const allCategoryIds = categoryOptions.map((c) => c.value);

  return (
    <div className="max-w-[760px] space-y-4">
      {/* 卡片 1：静音时段 */}
      <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="flex items-start justify-between gap-4">
          <div className="flex items-start gap-3">
            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600 dark:bg-blue-500/15 dark:text-blue-400">
              <ClockCircleOutlined />
            </div>
            <div>
              <div className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                {t('notification.quietTitle')}
              </div>
              <div className="mt-1 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
                {t('notification.quietDesc')}
              </div>
            </div>
          </div>
          <Switch
            checked={quietEnabled}
            onChange={(checked) => setQuietEnabled(checked)}
            checkedChildren={t('notification.on')}
            unCheckedChildren={t('notification.off')}
          />
        </div>

        {quietEnabled && (
          <div className="mt-4 flex flex-wrap items-center gap-3 border-t border-slate-200 pt-4 dark:border-[#243247]">
            <span className="text-xs text-slate-500 dark:text-slate-400">
              {t('notification.quietTimeRange')}
            </span>
            <TimePicker
              value={quietStart}
              onChange={(value) => setQuietStart(value ?? undefined)}
              format="HH:mm"
              minuteStep={5}
              allowClear={false}
              placeholder={t('notification.startTime')}
              className="w-[120px] font-mono tabular-nums"
            />
            <span className="text-slate-400">→</span>
            <TimePicker
              value={quietEnd}
              onChange={(value) => setQuietEnd(value ?? undefined)}
              format="HH:mm"
              minuteStep={5}
              allowClear={false}
              placeholder={t('notification.endTime')}
              className="w-[120px] font-mono tabular-nums"
            />
            <span className="text-[11px] text-slate-400 dark:text-slate-500">
              {t('dndCrossMidnightTip')}
            </span>
          </div>
        )}
      </div>

      {/* 卡片 2：分类退订（网格勾选卡片 + 全选/清空） */}
      <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 pb-3 dark:border-[#243247]">
          <div className="flex items-center gap-2">
            <BellOutlined className="text-slate-500 dark:text-slate-400" />
            <span className="text-sm font-semibold text-slate-900 dark:text-slate-100">
              {t('notification.muteTitle')}
            </span>
            <Tag color="blue" variant="filled" className="!m-0 !rounded-full font-mono text-[11px]">
              {mutedCategoryIds.length}/{allCategoryIds.length}
            </Tag>
          </div>
          {categoryOptions.length > 0 && (
            <div className="flex items-center gap-1">
              <Button
                type="link"
                size="small"
                className="!h-auto !px-1.5 !py-0 !text-xs"
                onClick={() => setMutedCategoryIds(allCategoryIds)}
              >
                {t('selectAll')}
              </Button>
              <Button
                type="link"
                size="small"
                className="!h-auto !px-1.5 !py-0 !text-xs"
                onClick={() => setMutedCategoryIds([])}
              >
                {t('clearAll')}
              </Button>
            </div>
          )}
        </div>

        <p className="!mb-3 text-xs text-slate-500 dark:text-slate-400">
          {t('notification.muteDesc')}
        </p>

        {categoryOptions.length > 0 ? (
          <Checkbox.Group
            className="!grid w-full grid-cols-2 gap-2.5 sm:grid-cols-3 md:grid-cols-4"
            value={mutedCategoryIds}
            onChange={(values) => setMutedCategoryIds(values as string[])}
          >
            {categoryOptions.map((opt) => {
              const checked = mutedCategoryIds.includes(opt.value);
              return (
                <label
                  key={opt.value}
                  className={
                    'flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2.5 text-xs transition-colors ' +
                    (checked
                      ? 'border-blue-500/70 bg-blue-500/15 text-slate-900 dark:border-blue-400/70 dark:bg-blue-500/20 dark:text-white'
                      : 'border-slate-200 bg-white text-slate-700 hover:border-blue-400/60 dark:border-[color:var(--gowind-border-subtle)] dark:bg-[color:var(--gowind-surface-subtle)] dark:text-slate-300 dark:hover:border-blue-400/40 dark:hover:bg-[color:var(--gowind-surface-subtle-hover)]')
                  }
                >
                  <Checkbox value={opt.value} />
                  <span className="truncate font-medium">{opt.label}</span>
                </label>
              );
            })}
          </Checkbox.Group>
        ) : (
          <div className="py-4 text-center text-xs text-slate-400">
            {t('notification.noCategories')}
          </div>
        )}
      </div>

      {/* 底部操作栏 */}
      <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
        <span className="text-xs text-slate-500 dark:text-slate-400">
          {t('notification.transactionalNote')}
        </span>
        <Button type="primary" onClick={handleSave} loading={saving}>
          {t('notification.save')}
        </Button>
      </div>
    </div>
  );
};

export default NotificationPreference;
