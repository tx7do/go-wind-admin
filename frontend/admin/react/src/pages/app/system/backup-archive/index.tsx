import { useState } from 'react';
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  Descriptions,
  Form,
  Input,
  Modal,
  Popconfirm,
  Row,
  Space,
  Statistic,
  Table,
  Tag,
  Tooltip,
  Typography,
} from 'antd';
import type { TableColumnsType } from 'antd';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  DatabaseOutlined,
  DeleteOutlined,
  DownloadOutlined,
  PlusOutlined,
  ReloadOutlined,
  SafetyCertificateOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import { formatDateTime } from '@go-wind/admin-react';

import type {
  taskservicev1_BackupArchiveItem,
  taskservicev1_VerifyBackupArchiveResponse,
} from '@/api/generated/admin/service/v1';
import {
  downloadBackupArchive,
  useBackupArchives,
  useDeleteBackupArchive,
  useTriggerBackupArchive,
  useVerifyBackupArchive,
} from '@/api/hooks/backup-archive';

const { Text } = Typography;

function formatBytes(bytes?: number | string): string {
  const num = typeof bytes === 'string' ? Number(bytes) : bytes;
  if (!num || !Number.isFinite(num) || num <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let idx = 0;
  let value = num;
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024;
    idx += 1;
  }
  return `${value >= 10 || idx === 0 ? value.toFixed(1) : value.toFixed(2)} ${units[idx]}`;
}

export default function BackupArchivePage() {
  const { message } = App.useApp();
  const [keyword, setKeyword] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [triggerOpen, setTriggerOpen] = useState(false);
  const [triggerForm] = Form.useForm<{ name?: string }>();
  const [downloadingKey, setDownloadingKey] = useState<string | null>(null);
  const [verifyResult, setVerifyResult] =
    useState<taskservicev1_VerifyBackupArchiveResponse | null>(null);

  const listQuery = useBackupArchives(keyword);
  const verifyMutation = useVerifyBackupArchive();
  const triggerMutation = useTriggerBackupArchive();
  const deleteMutation = useDeleteBackupArchive();

  const summary = listQuery.data?.summary;
  const items = listQuery.data?.items ?? [];

  const handleDownload = async (key: string) => {
    setDownloadingKey(key);
    try {
      await downloadBackupArchive(key);
      message.success('备份档案下载已开始');
    } catch (err) {
      console.error('download backup archive failed:', err);
      message.error('下载失败，请确认权限或稍后重试');
    } finally {
      setDownloadingKey(null);
    }
  };

  const handleVerify = async (key: string) => {
    try {
      const res = await verifyMutation.mutateAsync(key);
      setVerifyResult(res);
    } catch (err) {
      console.error('verify backup archive failed:', err);
      message.error('校验失败，请检查对象存储状态');
    }
  };

  const handleDelete = async (key: string) => {
    try {
      await deleteMutation.mutateAsync(key);
      message.success('备份档案已删除');
    } catch (err) {
      console.error('delete backup archive failed:', err);
      message.error('删除失败（最新一份备份受保护不可删除）');
    }
  };

  const handleTrigger = async () => {
    try {
      const values = await triggerForm.validateFields();
      const res = await triggerMutation.mutateAsync(values.name);
      message.success(`备份已完成：${res.objectKey}`);
      setTriggerOpen(false);
      triggerForm.resetFields();
    } catch (err) {
      if (err && typeof err === 'object' && 'errorFields' in err) {
        return;
      }
      console.error('trigger backup archive failed:', err);
      message.error('手动备份失败，请确认数据库与对象存储已就绪');
    }
  };

  const columns: TableColumnsType<taskservicev1_BackupArchiveItem> = [
    {
      title: '文件名',
      dataIndex: 'fileName',
      ellipsis: true,
      render: (value: string, record) => (
        <Space size={8}>
          <Tooltip title={record.key}>
            <span className="font-mono text-[13px]">{value}</span>
          </Tooltip>
          {record.isLatest ? (
            <Tag
              color="success"
              className="!m-0 !border-emerald-500/30 !bg-emerald-500/15 text-[11px] !text-emerald-400"
            >
              最新 · 受保护
            </Tag>
          ) : null}
        </Space>
      ),
    },
    {
      title: '大小',
      dataIndex: 'size',
      width: 110,
      align: 'right',
      render: (value?: number | string) => (
        <span className="font-mono text-xs tabular-nums opacity-85">{formatBytes(value)}</span>
      ),
    },
    {
      title: '上传时间',
      dataIndex: 'lastModified',
      width: 175,
      render: (value?: string) =>
        value ? (
          <span className="font-mono text-xs tabular-nums opacity-85">{formatDateTime(value)}</span>
        ) : (
          '-'
        ),
    },
    {
      title: '格式',
      dataIndex: 'contentType',
      width: 145,
      render: (value?: string) => (
        <Tag color="blue" className="!m-0 font-mono text-[11px]">
          {value || 'application/gzip'}
        </Tag>
      ),
    },
    {
      title: 'ETag',
      dataIndex: 'etag',
      width: 140,
      render: (value?: string) =>
        value ? (
          <Tooltip title={value}>
            <Text type="secondary" className="font-mono text-xs">
              {value.slice(0, 12)}
            </Text>
          </Tooltip>
        ) : (
          '-'
        ),
    },
    {
      title: '操作',
      key: 'actions',
      width: 230,
      fixed: 'right',
      render: (_, record) => {
        const key = record.key ?? '';
        const isProtected = Boolean(record.isLatest);
        return (
          <Space size={2}>
            <Button
              type="text"
              size="small"
              icon={<SafetyCertificateOutlined />}
              loading={verifyMutation.isPending && verifyMutation.variables === key}
              onClick={() => void handleVerify(key)}
            >
              校验
            </Button>
            <Button
              type="text"
              size="small"
              icon={<DownloadOutlined />}
              loading={downloadingKey === key}
              onClick={() => void handleDownload(key)}
            >
              下载
            </Button>
            {isProtected ? (
              <Tooltip title="等保防误清空策略：最新一份备份受保护，不可删除">
                <Button type="text" size="small" danger disabled icon={<DeleteOutlined />}>
                  删除
                </Button>
              </Tooltip>
            ) : (
              <Popconfirm
                title="确认删除该备份档案？"
                description={key}
                okText="确认删除"
                cancelText="取消"
                okButtonProps={{ danger: true }}
                onConfirm={() => void handleDelete(key)}
              >
                <Button
                  type="text"
                  size="small"
                  danger
                  icon={<DeleteOutlined />}
                  loading={deleteMutation.isPending && deleteMutation.variables === key}
                >
                  删除
                </Button>
              </Popconfirm>
            )}
          </Space>
        );
      },
    },
  ];

  return (
    <div className="flex flex-col gap-3 p-4">
      <Alert
        type="info"
        showIcon
        className="!py-2.5"
        message={
          <span className="text-xs font-medium">
            平台核心表逻辑备份（仅平台超级管理员 · 已按项目域{' '}
            <code className="rounded bg-blue-500/15 px-1.5 py-0.5 font-mono text-[11px]">
              {summary?.bucket || 'backups/admin/'}
            </code>{' '}
            隔离）
          </span>
        }
        description={
          <div className="mt-1 text-xs leading-relaxed opacity-80">
            覆盖核心表：{(summary?.coveredTables ?? []).join('、') || '-'}。
            下载与操作均经后端鉴权并记录审计日志；校验仅返回 SHA-256 与各表行数，不暴露原始业务数据。
            物理库全量备份请使用{' '}
            <code className="rounded bg-slate-500/15 px-1 py-0.5 font-mono text-[11px]">
              pg_backup.sh
            </code>
            ；页面不提供在线恢复入口（仅允许空库 CLI 恢复）。
          </div>
        }
      />

      {summary && !summary.storageConfigured ? (
        <Alert
          type="warning"
          showIcon
          message="对象存储未就绪"
          description="当前服务未配置 MinIO/OSS 客户端，无法列举或生成备份档案。"
        />
      ) : null}

      <Row gutter={[12, 12]}>
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" className="h-full" styles={{ body: { padding: '14px 16px' } }}>
            <Statistic
              title={<span className="text-xs opacity-70">档案总数</span>}
              value={summary?.totalCount ?? 0}
              prefix={<DatabaseOutlined className="text-base opacity-70" />}
              valueStyle={{ fontSize: 22, lineHeight: '28px' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" className="h-full" styles={{ body: { padding: '14px 16px' } }}>
            <Statistic
              title={<span className="text-xs opacity-70">总占用空间</span>}
              value={formatBytes(summary?.totalSize)}
              valueStyle={{ fontSize: 22, lineHeight: '28px' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" className="h-full" styles={{ body: { padding: '14px 16px' } }}>
            <Statistic
              title={<span className="text-xs opacity-70">最近备份时间</span>}
              value={
                summary?.latestBackupAt ? formatDateTime(summary.latestBackupAt) : '暂无备份'
              }
              valueStyle={{ fontSize: 18, lineHeight: '28px', fontVariantNumeric: 'tabular-nums' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" className="h-full" styles={{ body: { padding: '14px 16px' } }}>
            <Statistic
              title={<span className="text-xs opacity-70">自动清理保留策略</span>}
              value={
                summary?.retentionEnabled
                  ? `${summary.retentionDays} 天`
                  : '已关闭'
              }
              valueStyle={{ fontSize: 22, lineHeight: '28px' }}
            />
          </Card>
        </Col>
      </Row>

      <Card
        title="备份档案"
        extra={
          <Space wrap size={8}>
            <Input
              allowClear
              placeholder="搜索文件名或路径"
              prefix={<SearchOutlined className="opacity-50" />}
              style={{ width: 260 }}
              value={searchInput}
              onChange={(e) => {
                setSearchInput(e.target.value);
                if (!e.target.value) setKeyword('');
              }}
              onPressEnter={() => setKeyword(searchInput)}
            />
            <Button
              icon={<ReloadOutlined />}
              loading={listQuery.isFetching}
              onClick={() => void listQuery.refetch()}
            >
              刷新
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setTriggerOpen(true)}
            >
              立即备份
            </Button>
          </Space>
        }
      >
        <Table<taskservicev1_BackupArchiveItem>
          size="middle"
          rowKey="key"
          loading={listQuery.isLoading || listQuery.isFetching}
          columns={columns}
          dataSource={items}
          scroll={{ x: 900 }}
          locale={{
            emptyText: '当前项目域 backups/admin/ 下暂无备份档案，可点击右上角「立即备份」生成首份快照',
          }}
          pagination={{
            pageSize: 15,
            showSizeChanger: true,
            showTotal: (total) => `共 ${total} 份备份`,
          }}
        />
      </Card>

      <Modal
        title="手动立即备份"
        open={triggerOpen}
        onCancel={() => setTriggerOpen(false)}
        onOk={() => void handleTrigger()}
        confirmLoading={triggerMutation.isPending}
        okText="开始备份"
        cancelText="取消"
      >
        <Form form={triggerForm} layout="vertical">
          <Form.Item
            name="name"
            label="自定义名称前缀（可选）"
            extra="留空默认 manual-YYYYMMDD-HHMMSS；仅允许字母、数字、短横线、下划线，最长 48 字符。"
            rules={[
              {
                pattern: /^[A-Za-z0-9_-]{1,48}$/,
                message: '仅允许字母、数字、短横线、下划线（1-48 字符）',
              },
            ]}
          >
            <Input placeholder="例如：before-upgrade" maxLength={48} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="备份完整性校验结果"
        open={Boolean(verifyResult)}
        onCancel={() => setVerifyResult(null)}
        footer={
          <Button type="primary" onClick={() => setVerifyResult(null)}>
            关闭
          </Button>
        }
        width={680}
      >
        {verifyResult ? (
          <div className="flex flex-col gap-4">
            <Alert
              type={verifyResult.valid ? 'success' : 'error'}
              showIcon
              icon={verifyResult.valid ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
              message={verifyResult.valid ? '校验通过：压缩包结构与核心表齐全' : '校验未通过'}
              description={verifyResult.errorMessage || undefined}
            />

            <Descriptions bordered size="small" column={2}>
              <Descriptions.Item label="对象键" span={2}>
                <Text code className="text-xs">
                  {verifyResult.key}
                </Text>
              </Descriptions.Item>
              <Descriptions.Item label="备份名称">
                {verifyResult.backupName || '-'}
              </Descriptions.Item>
              <Descriptions.Item label="导出时间">
                {verifyResult.exportedAt ? formatDateTime(verifyResult.exportedAt) : '-'}
              </Descriptions.Item>
              <Descriptions.Item label="压缩大小">
                {formatBytes(verifyResult.compressedSize)}
              </Descriptions.Item>
              <Descriptions.Item label="解压后大小">
                {formatBytes(verifyResult.rawSize)}
              </Descriptions.Item>
              <Descriptions.Item label="SHA-256" span={2}>
                <Text copyable className="font-mono text-xs break-all">
                  {verifyResult.sha256 || '-'}
                </Text>
              </Descriptions.Item>
            </Descriptions>

            {verifyResult.tables && verifyResult.tables.length > 0 ? (
              <Table
                size="small"
                rowKey="name"
                pagination={false}
                dataSource={verifyResult.tables}
                columns={[
                  {
                    title: '核心表名',
                    dataIndex: 'name',
                    render: (v: string) => <span className="font-mono text-xs">{v}</span>,
                  },
                  {
                    title: '记录行数',
                    dataIndex: 'rowCount',
                    align: 'right',
                    render: (v: number) => (
                      <span className="font-mono text-xs tabular-nums">{v}</span>
                    ),
                  },
                ]}
              />
            ) : null}
          </div>
        ) : null}
      </Modal>
    </div>
  );
}
