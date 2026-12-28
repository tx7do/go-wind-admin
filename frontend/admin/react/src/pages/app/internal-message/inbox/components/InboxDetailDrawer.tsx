import { Drawer, Tag } from 'antd';
import dayjs from 'dayjs';
import DOMPurify from 'dompurify';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { useTranslation } from 'react-i18next';
import type { internal_messageservicev1_InternalMessageRecipient as InboxItem } from '@/api/generated/admin/service/v1';
import { useGetInternalMessage } from '@/api/hooks/internal-message';
import { UserAvatar } from '@/components/common/UserAvatar';
import { getRecipientStatusMap } from '../constants';

interface InboxDetailDrawerProps {
  open: boolean;
  record: InboxItem | null;
  onClose: () => void;
}

/** ISO 时间串 → 本地可读格式；空值返回占位符 */
const formatTime = (value?: string) =>
  value && dayjs(value).isValid() ? dayjs(value).format('YYYY-MM-DD HH:mm:ss') : '-';

/**
 * 站内信全文阅读抽屉：消息标题入头部 + 发送人元信息头 + 正文（DOMPurify 净化）。
 * 发送人名称不在列表行里，打开时按 messageId 补拉一次 GetMessage（ele 同款路径）；
 * 未读消息的"打开即已读"由父组件在打开时触发，这里只负责展示。
 */
export const InboxDetailDrawer = ({ open, record, onClose }: InboxDetailDrawerProps) => {
  const { t } = useTranslation('inbox');
  const statusMap = getRecipientStatusMap(t);

  const status = record?.status as keyof typeof statusMap | undefined;
  const statusConfig = status ? statusMap[status] : undefined;

  // 列表行只有标题/正文/状态/时间，发送人要按 messageId 补拉；失败不影响抽屉其余部分。
  // sender_id=0 的系统消息（定时任务产出）senderName 为空，显示"系统"而非占位符
  const { data: messageDetail, isPending: detailPending } = useGetInternalMessage(
    { id: record?.messageId },
    { enabled: open && !!record?.messageId }, // messageId 为 uint64（字符串），enabled 已兜住空值
  );
  const senderName = messageDetail?.senderName || (detailPending ? '-' : t('senderSystem'));

  // 正文格式自适应（仿 cms ContentViewer）：
  // - 富文本编辑器产出 → HTML 标签特征 → DOMPurify 净化渲染
  // - 纯文本 / Markdown（AI 日报等）→ react-markdown（gfm 表格/列表，
  //   v10 默认不渲染裸 HTML，路径本身安全；换行/段落由 markdown 语义保留）
  const content = record?.content ? String(record.content) : '';
  const isHtml = /<\/?[a-z][\s\S]*>/i.test(content);

  return (
    <Drawer title={record?.title || t('detailTitle')} open={open} onClose={onClose} size={640}>
      {record && (
        <div className="flex flex-col gap-4">
          {/* 发送人元信息头：冷海军蓝卡片 + 渐变首字母头像 + 发送人/接收时间，状态 Tag 右置 */}
          <div className="flex items-center justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
            <div className="flex min-w-0 items-center gap-3">
              <UserAvatar
                name={senderName}
                seed={messageDetail?.senderId}
                size={42}
                fontSize={16}
              />
              <div className="flex min-w-0 flex-col gap-1">
                <div className="truncate text-sm font-semibold text-slate-900 dark:text-slate-100">
                  {senderName}
                </div>
                <div className="flex flex-wrap items-center gap-x-3 gap-y-0.5 text-xs text-slate-500 dark:text-slate-400">
                  <span>
                    {t('createdAt')}{' '}
                    <span className="font-mono tabular-nums">{formatTime(record.createdAt)}</span>
                  </span>
                  {status === 'READ' && (
                    <span>
                      {t('readAt')}{' '}
                      <span className="font-mono tabular-nums">{formatTime(record.readAt)}</span>
                    </span>
                  )}
                </div>
              </div>
            </div>
            {statusConfig ? (
              <Tag color={statusConfig.color} className="!m-0 shrink-0">
                {statusConfig.text}
              </Tag>
            ) : (
              record.status || '-'
            )}
          </div>

          {/* 消息正文：富文本内容 DOMPurify 净化渲染；纯文本/Markdown 走 react-markdown
              （gfm 表格/列表；v10 默认忽略裸 HTML，路径安全）。样式约束在内容块内
              避免外部样式溢出 */}
          <div className="inbox-detail-content rounded-lg border border-slate-200 bg-white p-5 text-sm leading-6 break-words dark:border-[#243247] dark:bg-[#0d1424]">
            {content ? (
              isHtml ? (
                <div dangerouslySetInnerHTML={{ __html: DOMPurify.sanitize(content) }} />
              ) : (
                // 纯文本的孤立换行在 markdown 语义里是软换行（会折叠）——
                // 升格为段落换行，AI 多段报告不再挤成一坨
                <ReactMarkdown remarkPlugins={[remarkGfm]}>
                  {content.replace(/(?<!\n)\n(?!\n)/g, '\n\n')}
                </ReactMarkdown>
              )
            ) : (
              '-'
            )}
          </div>
        </div>
      )}
    </Drawer>
  );
};
