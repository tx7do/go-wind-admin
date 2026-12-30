import { useAccessStore } from '@vben/stores';
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query';
import { computed, type Ref } from 'vue';

import { apiClient } from '#/api/client';
import { newRequestId } from '#/utils/request-id';

const LIST_KEY = 'backupArchives';

/** 直接拉取备份档案列表与汇总统计（供 vxe-grid proxyConfig 调用）。 */
export async function fetchBackupArchives(keyword?: string) {
  return apiClient.backupArchiveService.ListBackupArchives(
    keyword?.trim() ? { keyword: keyword.trim() } : {},
  );
}

/** 列出平台逻辑备份档案与汇总统计（仅平台超管；已限定 backups/admin/ 项目域）。 */
export function useBackupArchives(keyword: Ref<string>) {
  return useQuery({
    queryKey: computed(() => [LIST_KEY, keyword.value.trim()]),
    queryFn: () => fetchBackupArchives(keyword.value),
    staleTime: 0,
  });
}

/** 校验指定备份档案完整性（gzip/JSON/核心表行数/SHA-256，不返回原始业务数据）。 */
export function useVerifyBackupArchive() {
  return useMutation({
    mutationFn: (key: string) =>
      apiClient.backupArchiveService.VerifyBackupArchive({ key }),
  });
}

/** 手动立即触发一次核心表逻辑备份。 */
export function useTriggerBackupArchive() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (name?: string) =>
      apiClient.backupArchiveService.TriggerBackupArchive(
        name?.trim() ? { name: name.trim() } : {},
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [LIST_KEY] });
    },
  });
}

/** 删除指定备份档案（后端强制保护最新一份备份不可删除）。 */
export function useDeleteBackupArchive() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (key: string) =>
      apiClient.backupArchiveService.DeleteBackupArchive({ key }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: [LIST_KEY] });
    },
  });
}

/**
 * 经由受鉴权后端流式下载指定备份档案（不直接暴露 OSS 签名地址，带 X-Request-ID 审计关联）。
 */
export async function downloadBackupArchive(key: string): Promise<void> {
  const accessStore = useAccessStore();
  const token = accessStore.accessToken;
  const apiBase = (import.meta.env.VITE_GLOB_API_URL ?? '').replace(/\/$/, '');
  const params = new URLSearchParams({ key });
  const res = await fetch(
    `${apiBase}/admin/v1/backup-archives:download?${params.toString()}`,
    {
      headers: {
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        'X-Request-ID': newRequestId(),
      },
    },
  );
  if (!res.ok) {
    throw new Error(`download failed (${res.status})`);
  }
  const blob = await res.blob();
  const disposition = res.headers.get('Content-Disposition') || '';
  const fallback = key.split('/').pop() || `backup-${Date.now()}.json.gz`;
  const filename = disposition.match(/filename="(.+)"/)?.[1] ?? fallback;
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = filename;
  a.click();
  URL.revokeObjectURL(a.href);
}
