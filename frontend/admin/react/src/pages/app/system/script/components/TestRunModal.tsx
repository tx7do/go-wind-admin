import { useEffect, useState } from 'react';
import { Modal, Button, Input, Alert, Space, Tag, Typography, App } from 'antd';
import { ApiOutlined, DeleteOutlined, PlayCircleOutlined, PlusOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  scriptservicev1_Script as Script,
  scriptservicev1_TestRunScriptResponse,
} from '@/api/generated/admin/service/v1';
import { useTestRunScript } from '@/api/hooks/script';
import JsonHighlight from '@/components/common/JsonHighlight';
import { languageColorMap, type TestRunInputRow } from '../constants';

interface TestRunModalProps {
  open: boolean;
  /** 待试运行的已保存脚本；为空时提示须先选择脚本 */
  script?: Script;
  onClose: () => void;
  /** 运行成功后回调（列表可能需要刷新版本号） */
  onSuccess?: () => void;
}

/**
 * 脚本试运行对话框：
 * 以 id 模式调用后端 TestRun（在服务端一次性隔离引擎中执行）。
 * 支持配置若干「键 → JSON 值」的上下文输入。
 */
const TestRunModal: React.FC<TestRunModalProps> = ({ open, script, onClose, onSuccess }) => {
  const { t } = useTranslation('script');
  const { message } = App.useApp();

  const [inputRows, setInputRows] = useState<TestRunInputRow[]>([]);
  const [result, setResult] = useState<scriptservicev1_TestRunScriptResponse | undefined>();
  const [hadInvalidJson, setHadInvalidJson] = useState(false);

  const testRunMutation = useTestRunScript({
    onSuccess: (resp) => {
      setResult(resp);
      if (resp.success) {
        onSuccess?.();
      }
    },
    onError: (error: Error) => {
      message.error(error.message || t('fetchFailed'));
    },
  });

  // 打开时重置
  useEffect(() => {
    if (open) {
      setInputRows([]);
      setResult(undefined);
      setHadInvalidJson(false);
    }
  }, [open]);

  const updateRow = (index: number, patch: Partial<TestRunInputRow>) => {
    setInputRows((rows) => rows.map((row, i) => (i === index ? { ...row, ...patch } : row)));
  };

  const handleRun = () => {
    if (!script?.id) return;

    // 组装 input：值解析为 JSON；解析失败按原样字符串传入（后端同样有该兜底）
    const input: Record<string, string> = {};
    let invalid = false;
    for (const row of inputRows) {
      const key = row.key.trim();
      if (!key) continue;
      input[key] = row.value;
      if (row.value.trim() !== '') {
        try {
          JSON.parse(row.value);
        } catch {
          // 非法 JSON 仅标记提示，仍按原样字符串传给后端
          invalid = true;
        }
      }
    }
    setHadInvalidJson(invalid);

    testRunMutation.mutate({ id: script.id, input });
  };

  const contextEntries = Object.entries(result?.context || {});

  return (
    <Modal
      title={t('testRunTitle', { name: script?.name || '-' })}
      open={open}
      onCancel={onClose}
      width={640}
      footer={
        <Space>
          <Button onClick={onClose}>{t('common:button.cancel')}</Button>
          <Button
            type="primary"
            icon={<PlayCircleOutlined />}
            loading={testRunMutation.isPending}
            disabled={!script?.id}
            onClick={handleRun}
          >
            {t('testRunRun')}
          </Button>
        </Space>
      }
    >
      <div className="mb-4 flex flex-wrap items-center gap-4 rounded-lg border border-slate-200 bg-slate-50/60 px-3.5 py-2.5 text-xs dark:border-[#263349] dark:bg-[#161f30]/60">
        <div className="flex items-center gap-2">
          <span className="text-slate-500 dark:text-slate-400">{t('language')}</span>
          <Tag color={script?.language ? languageColorMap[script.language] : 'default'} className="!m-0 font-mono">
            {script?.language || '-'}
          </Tag>
        </div>
        <div className="flex items-center gap-2">
          <span className="text-slate-500 dark:text-slate-400">{t('hookPoint')}</span>
          {script?.hookPoint ? (
            <Tag icon={<ApiOutlined />} color="geekblue" className="!m-0 font-mono text-xs">
              {script.hookPoint}
            </Tag>
          ) : (
            <Tag className="!m-0">{t('unmounted')}</Tag>
          )}
        </div>
      </div>

      <Typography.Paragraph type="secondary" className="!mb-2 text-xs">
        {t('testRunInput')}
      </Typography.Paragraph>

      {inputRows.map((row, index) => (
        <Space.Compact key={index} style={{ display: 'flex', marginBottom: 8 }}>
          <Input
            style={{ width: 180 }}
            className="font-mono text-xs"
            placeholder={t('testRunInputKey')}
            value={row.key}
            onChange={(e) => updateRow(index, { key: e.target.value })}
          />
          <Input
            className="font-mono text-xs"
            placeholder={t('testRunInputValue')}
            value={row.value}
            onChange={(e) => updateRow(index, { value: e.target.value })}
          />
          <Button
            danger
            icon={<DeleteOutlined />}
            onClick={() => setInputRows((rows) => rows.filter((_, i) => i !== index))}
          />
        </Space.Compact>
      ))}

      <Button
        type="dashed"
        block
        icon={<PlusOutlined />}
        style={{ marginBottom: 16 }}
        onClick={() => setInputRows((rows) => [...rows, { key: '', value: '' }])}
      >
        {t('testRunAddInput')}
      </Button>

      {hadInvalidJson && (
        <Alert type="warning" showIcon title={t('testRunInvalidJson')} style={{ marginBottom: 12 }} />
      )}

      {result && (
        <div>
          <Alert
            type={result.success ? 'success' : 'error'}
            showIcon
            title={result.success ? t('testRunSuccess') : t('testRunFailed')}
            description={
              !result.success && result.error ? (
                <pre className="m-0 whitespace-pre-wrap font-mono text-xs">{result.error}</pre>
              ) : undefined
            }
            style={{ marginBottom: 12 }}
          />
          <div className="mb-1.5 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
            <span>{t('testRunOutput')}</span>
            <span className="font-mono tabular-nums">
              {t('testRunDuration')}: {result.durationMs ?? 0}ms
            </span>
          </div>
          <div className="max-h-60 overflow-auto rounded-lg border border-slate-200 bg-slate-50/60 p-3 dark:border-[#263349] dark:bg-[#161f30]">
            {contextEntries.length === 0 ? (
              <span className="text-xs text-slate-400">{t('testRunNoOutput')}</span>
            ) : (
              <JsonHighlight
                value={JSON.stringify(
                  Object.fromEntries(contextEntries.map(([k, v]) => [k, safeParse(v)])),
                  null,
                  2,
                )}
              />
            )}
          </div>
        </div>
      )}
    </Modal>
  );
};

/** 后端上下文值是 JSON 字符串，展示时还原为对象字面量 */
function safeParse(value: string): unknown {
  try {
    return JSON.parse(value);
  } catch {
    // 非 JSON 字符串直接按原文回显
    return value;
  }
}

export default TestRunModal;
