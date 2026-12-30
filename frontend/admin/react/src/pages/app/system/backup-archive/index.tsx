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
import { useTranslation } from 'react-i18next';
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
  const { t } = useTranslation('backup-archive');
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
      message.success(t('messages.downloadStarted'));
    } catch (err) {
      console.error('download backup archive failed:', err);
      message.error(t('messages.downloadFailed'));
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
      message.error(t('messages.verifyFailed'));
    }
  };

  const handleDelete = async (key: string) => {
    try {
      await deleteMutation.mutateAsync(key);
      message.success(t('messages.deleteSuccess'));
    } catch (err) {
      console.error('delete backup archive failed:', err);
      message.error(t('messages.deleteFailed'));
    }
  };

  const handleTrigger = async () => {
    try {
      const values = await triggerForm.validateFields();
      const res = await triggerMutation.mutateAsync(values.name);
      message.success(t('messages.triggerSuccess', { objectKey: res.objectKey }));
      setTriggerOpen(false);
      triggerForm.resetFields();
    } catch (err) {
      if (err && typeof err === 'object' && 'errorFields' in err) {
        return;
      }
      console.error('trigger backup archive failed:', err);
      message.error(t('messages.triggerFailed'));
    }
  };

  const columns: TableColumnsType<taskservicev1_BackupArchiveItem> = [
    {
      title: t('table.fileName'),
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
              {t('table.latestProtected')}
            </Tag>
          ) : null}
        </Space>
      ),
    },
    {
      title: t('table.size'),
      dataIndex: 'size',
      width: 110,
      align: 'right',
      render: (value?: number | string) => (
        <span className="font-mono text-xs tabular-nums opacity-85">{formatBytes(value)}</span>
      ),
    },
    {
      title: t('table.lastModified'),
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
      title: t('table.format'),
      dataIndex: 'contentType',
      width: 145,
      render: (value?: string) => (
        <Tag color="blue" className="!m-0 font-mono text-[11px]">
          {value || 'application/gzip'}
        </Tag>
      ),
    },
    {
      title: t('table.etag'),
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
      title: t('table.actions'),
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
              {t('table.verify')}
            </Button>
            <Button
              type="text"
              size="small"
              icon={<DownloadOutlined />}
              loading={downloadingKey === key}
              onClick={() => void handleDownload(key)}
            >
              {t('table.download')}
            </Button>
            {isProtected ? (
              <Tooltip title={t('table.protectedTip')}>
                <Button type="text" size="small" danger disabled icon={<DeleteOutlined />}>
                  {t('table.delete')}
                </Button>
              </Tooltip>
            ) : (
              <Popconfirm
                title={t('table.deleteConfirmTitle')}
                description={key}
                okText={t('table.deleteConfirmOk')}
                cancelText={t('table.cancel')}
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
                  {t('table.delete')}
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
            {t('alert.titlePrefix')}{' '}
            <code className="rounded bg-blue-500/15 px-1.5 py-0.5 font-mono text-[11px]">
              {summary?.bucket || 'backups/admin/'}
            </code>{' '}
            {t('alert.titleSuffix')}
          </span>
        }
        description={
          <div className="mt-1 text-xs leading-relaxed opacity-80">
            {t('alert.coveredTables')}
            {(summary?.coveredTables ?? []).join('、') || '-'}. {t('alert.description')}{' '}
            <code className="rounded bg-slate-500/15 px-1 py-0.5 font-mono text-[11px]">
              pg_backup.sh
            </code>
            {t('alert.noRestore')}
          </div>
        }
      />

      {summary && !summary.storageConfigured ? (
        <Alert
          type="warning"
          showIcon
          message={t('storageNotReady.title')}
          description={t('storageNotReady.description')}
        />
      ) : null}

      <Row gutter={[12, 12]}>
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" className="h-full" styles={{ body: { padding: '14px 16px' } }}>
            <Statistic
              title={<span className="text-xs opacity-70">{t('stats.totalCount')}</span>}
              value={summary?.totalCount ?? 0}
              prefix={<DatabaseOutlined className="text-base opacity-70" />}
              valueStyle={{ fontSize: 22, lineHeight: '28px' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" className="h-full" styles={{ body: { padding: '14px 16px' } }}>
            <Statistic
              title={<span className="text-xs opacity-70">{t('stats.totalSize')}</span>}
              value={formatBytes(summary?.totalSize)}
              valueStyle={{ fontSize: 22, lineHeight: '28px' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" className="h-full" styles={{ body: { padding: '14px 16px' } }}>
            <Statistic
              title={<span className="text-xs opacity-70">{t('stats.latestBackupAt')}</span>}
              value={
                summary?.latestBackupAt
                  ? formatDateTime(summary.latestBackupAt)
                  : t('stats.noBackup')
              }
              valueStyle={{ fontSize: 18, lineHeight: '28px', fontVariantNumeric: 'tabular-nums' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card size="small" className="h-full" styles={{ body: { padding: '14px 16px' } }}>
            <Statistic
              title={<span className="text-xs opacity-70">{t('stats.retentionPolicy')}</span>}
              value={
                summary?.retentionEnabled
                  ? t('stats.retentionDays', { days: summary.retentionDays })
                  : t('stats.disabled')
              }
              valueStyle={{ fontSize: 22, lineHeight: '28px' }}
            />
          </Card>
        </Col>
      </Row>

      <Card
        title={t('title')}
        extra={
          <Space wrap size={8}>
            <Input
              allowClear
              placeholder={t('search.placeholder')}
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
              {t('search.refresh')}
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setTriggerOpen(true)}
            >
              {t('search.triggerNow')}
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
            emptyText: t('table.emptyText'),
          }}
          pagination={{
            pageSize: 15,
            showSizeChanger: true,
            showTotal: (total) => t('table.total', { total }),
          }}
        />
      </Card>

      <Modal
        title={t('triggerModal.title')}
        open={triggerOpen}
        onCancel={() => setTriggerOpen(false)}
        onOk={() => void handleTrigger()}
        confirmLoading={triggerMutation.isPending}
        okText={t('triggerModal.okText')}
        cancelText={t('triggerModal.cancelText')}
      >
        <Form form={triggerForm} layout="vertical">
          <Form.Item
            name="name"
            label={t('triggerModal.nameLabel')}
            extra={t('triggerModal.nameExtra')}
            rules={[
              {
                pattern: /^[A-Za-z0-9_-]{1,48}$/,
                message: t('triggerModal.namePatternError'),
              },
            ]}
          >
            <Input placeholder={t('triggerModal.namePlaceholder')} maxLength={48} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={t('verifyModal.title')}
        open={Boolean(verifyResult)}
        onCancel={() => setVerifyResult(null)}
        footer={
          <Button type="primary" onClick={() => setVerifyResult(null)}>
            {t('verifyModal.close')}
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
              message={
                verifyResult.valid
                  ? t('verifyModal.validMessage')
                  : t('verifyModal.invalidMessage')
              }
              description={verifyResult.errorMessage || undefined}
            />

            <Descriptions bordered size="small" column={2}>
              <Descriptions.Item label={t('verifyModal.objectKey')} span={2}>
                <Text code className="text-xs">
                  {verifyResult.key}
                </Text>
              </Descriptions.Item>
              <Descriptions.Item label={t('verifyModal.backupName')}>
                {verifyResult.backupName || '-'}
              </Descriptions.Item>
              <Descriptions.Item label={t('verifyModal.exportedAt')}>
                {verifyResult.exportedAt ? formatDateTime(verifyResult.exportedAt) : '-'}
              </Descriptions.Item>
              <Descriptions.Item label={t('verifyModal.compressedSize')}>
                {formatBytes(verifyResult.compressedSize)}
              </Descriptions.Item>
              <Descriptions.Item label={t('verifyModal.rawSize')}>
                {formatBytes(verifyResult.rawSize)}
              </Descriptions.Item>
              <Descriptions.Item label={t('verifyModal.sha256')} span={2}>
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
                    title: t('verifyModal.tableName'),
                    dataIndex: 'name',
                    render: (v: string) => <span className="font-mono text-xs">{v}</span>,
                  },
                  {
                    title: t('verifyModal.rowCount'),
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
