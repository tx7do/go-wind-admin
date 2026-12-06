import { useCallback, useEffect, useMemo, useState } from 'react';
// ReactFlow 样式必须引入：handle/controls/minimap 全靠它——漏引时 handle 塌成 0 高，
// 连线的命中判定永远失败（e2e 实证：真实鼠标在 handle 中心 down/move/up 仍连不出边）
import '@xyflow/react/dist/style.css';
import {
  Background,
  Controls,
  Handle,
  MiniMap,
  Position,
  ReactFlow,
  type Connection,
  type Edge,
  type Node,
  type NodeProps,
  useEdgesState,
  useNodesState,
} from '@xyflow/react';
import { Drawer, Button, Space, Form, Input, InputNumber, Select, Switch, App, Tag, Timeline, Descriptions, Popconfirm, Typography, Spin } from 'antd';
import { SaveOutlined, PlayCircleOutlined, PlusOutlined } from '@ant-design/icons';
type AiAgentApp = { id?: string; name?: string; graph?: string };
import { usePreferencesStore } from '@go-wind/admin-react';

import { apiClient } from '@/api/client';

/**
 * Agent 画布编辑器（M1）：
 * - 图 DSL 与后端 docs/ai_agent_orchestration.md §2 逐字对齐：node{id,type,position,data} +
 *   edge{id,source,target,branch?}；节点 id 必须是合法标识符（条件表达式的变量名就是它）。
 * - 出度规则在连线时就地拦（condition 恰两条带 true/false 分支、其余至多一条），
 *   全图校验（唯一 start/可达/无环）交给保存时后端强校验——一处真理源，前端不复制第二份。
 * - 试运行面板就地展示 output + trace 时间线 + token 用量；运行台账浏览归 M2。
 */

type AgentNodeType = 'start' | 'knowledge' | 'llm' | 'http' | 'script' | 'parallel' | 'subflow' | 'condition' | 'end';

const NODE_TYPE_LABEL: Record<string, string> = {"start": "开始", "knowledge": "知识检索", "llm": "LLM", "http": "HTTP 请求", "script": "脚本", "parallel": "并行分支", "subflow": "子图", "condition": "条件分支", "end": "结束"};

const NODE_TYPE_ORDER: AgentNodeType[] = ['start', 'knowledge', 'llm', 'http', 'script', 'parallel', 'subflow', 'condition', 'end'];

// 节点色走 styles/semantic-text.css 的主题档：原先写死的 #52c41a/#1677ff/#8c8c8c
// 是"填充档"，当图标文字用在暗色节点底上只有 2~3:1，且 #1677ff 是已退役的旧主色。
const NODE_META: Record<AgentNodeType, { color: string; icon: string }> = {
  start: { color: '#52c41a', icon: '▶' },
  knowledge: { color: '#13c2c2', icon: '📚' },
  llm: { color: '#1677ff', icon: '✦' },
  http: { color: '#4a8dff', icon: '⇋' },
  script: { color: '#9254de', icon: '📜' },
  parallel: { color: '#722ed1', icon: '⑂' },
  subflow: { color: '#fa541c', icon: '⎇' },
  condition: { color: '#fa8c16', icon: '⑃' },
  end: { color: '#8c8c8c', icon: '■' },
};

/** 画布节点 data：nodeType + 图节点的 data 原文（配置抽屉直接编辑它）。 */
type CanvasNodeData = {
  nodeType: AgentNodeType;
  label: string;
  config: Record<string, any>;
};

function AgentFlowNode({ data, selected }: NodeProps) {
  const d = data as CanvasNodeData;
  const meta = NODE_META[d.nodeType] ?? NODE_META.llm;
  return (
    <div
      style={{
        minWidth: 150,
        padding: '8px 12px',
        borderRadius: 8,
        border: `2px solid ${selected ? meta.color : 'transparent'}`,
        background: 'var(--ant-color-bg-container, #fff)',
        boxShadow: '0 1px 4px rgba(0,0,0,.12)',
      }}
    >
      <Handle type="target" position={Position.Top} />
      <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
        <span style={{ color: meta.color }}>{meta.icon}</span>
        <span style={{ fontWeight: 600 }}>{d.label}</span>
      </div>
      <div style={{ fontSize: 12, color: 'var(--ant-color-text-secondary, #888)', marginTop: 4 }}>
        {configSummary(d.nodeType, d.config)}
      </div>
      <Handle type="source" position={Position.Bottom} />
    </div>
  );
}

function configSummary(nodeType: AgentNodeType, config: Record<string, any> | undefined): string {
  if (!config) return '';
  switch (nodeType) {
    case 'start':
      return (config.inputVars ?? []).map((v: any) => v.name).join(', ');
    case 'knowledge':
      return config.baseId ? `kb#${config.baseId} topK=${config.topK ?? 4}` : '';
    case 'llm':
      return config.model || (config.providerId ? `provider#${config.providerId}` : '');
    case 'http':
      return config.url ? `${config.method ?? 'GET'} ${String(config.url).slice(0, 36)}` : '';
    case 'script':
      return config.language ? String(config.language).toUpperCase() : '';
    case 'parallel':
      return 'fan-out';
    case 'subflow':
      return config.appId ? `app#${config.appId}` : '';
    case 'condition':
      return config.expression || '';
    case 'end':
      return config.output ? String(config.output).slice(0, 40) : '';
    default:
      return '';
  }
}

const nodeTypes = { agent: AgentFlowNode };

/** 回边检测：from 沿既有出边走，判断能否到达 to（BFS）。回边 = target 已能到达 source。 */
function targetReaches(
  edges: Edge[],
  from: string,
  to: string,
): boolean {
  const adjacency = new Map<string, string[]>();
  for (const e of edges) {
    adjacency.set(e.source, [...(adjacency.get(e.source) ?? []), e.target]);
  }
  const visited = new Set<string>([from]);
  const queue = [from];
  while (queue.length > 0) {
    const cur = queue.shift()!;
    if (cur === to) return true;
    for (const next of adjacency.get(cur) ?? []) {
      if (!visited.has(next)) {
        visited.add(next);
        queue.push(next);
      }
    }
  }
  return false;
}

/** 图 DSL ↔ ReactFlow 状态的互转（唯一两处，别处不得各写一份）。 */
function graphToFlow(graphJson: string): { nodes: Node[]; edges: Edge[] } {
  if (!graphJson) return { nodes: [], edges: [] };
  try {
    const g = JSON.parse(graphJson);
    return {
      nodes: (g.nodes ?? []).map((n: any) => ({
        id: n.id,
        type: 'agent',
        position: n.position ?? { x: 0, y: 0 },
        data: {
          nodeType: n.type,
          label: `${n.id}`,
          config: n.data ?? {},
        } satisfies CanvasNodeData,
      })),
      edges: (g.edges ?? []).map((e: any, i: number) => ({
        id: e.id ?? `edge_${i}`,
        source: e.source,
        target: e.target,
        label: e.branch,
        animated: e.branch === 'true',
      })),
    };
  } catch {
    return { nodes: [], edges: [] };
  }
}

function flowToGraph(nodes: Node[], edges: Edge[]): string {
  return JSON.stringify({
    nodes: nodes.map((n) => ({
      id: n.id,
      type: (n.data as CanvasNodeData).nodeType,
      position: { x: n.position.x, y: n.position.y },
      data: (n.data as CanvasNodeData).config,
    })),
    edges: edges.map((e, i) => ({
      id: e.id ?? `edge_${i}`,
      source: e.source,
      target: e.target,
      ...(e.label ? { branch: String(e.label) } : {}),
    })),
  });
}

export interface AgentCanvasProps {
  open: boolean;
  app: AiAgentApp | undefined;
  onClose: () => void;
}

export default function AgentCanvas({ open, app, onClose }: AgentCanvasProps) {
  const { t } = useTranslation('ai-agent');
  const { message, modal } = App.useApp();

  // 暗色主题：preferences.theme.mode（auto 跟系统）——驱动 ReactFlow 的 colorMode
  const themeMode = usePreferencesStore((s) => s.preferences.theme.mode);
  const isDark =
    themeMode === 'dark' ||
    (themeMode !== 'light' && window.matchMedia('(prefers-color-scheme: dark)').matches);

  const [nodes, setNodes, onNodesChange] = useNodesState<Node>([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>([]);
  const [selectedId, setSelectedId] = useState<string | undefined>();
  const [saving, setSaving] = useState(false);
  const [testOpen, setTestOpen] = useState(false);
  // 打开时经 Get 拉全量详情：列表行字段可能被裁剪/滞后（行数据不可作为图的事实源）
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!open || !app?.id) return;
    let cancelled = false;
    setLoading(true);
    apiClient.aiAgentService.Get({ id: app.id } as never)
      .then((fresh: any) => {
        if (cancelled) return;
        const { nodes: n, edges: e } = graphToFlow(fresh.graph ?? '');
        setNodes(n);
        setEdges(e);
        setSelectedId(undefined);
      })
      .catch((error: any) => {
        if (cancelled) return;
        // Get 失败回退列表行数据（若行里带了 graph），并明确告警
        const { nodes: n, edges: e } = graphToFlow(app.graph ?? '');
        setNodes(n);
        setEdges(e);
        message.error(error?.message || '应用详情加载失败');
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, app?.id]);

  const selectedNode = useMemo(
    () => nodes.find((n) => n.id === selectedId),
    [nodes, selectedId],
  );

  const nextNodeId = useCallback(
    (nodeType: AgentNodeType): string => {
      const prefix = `${nodeType}_`;
      let seq = 1;
      while (nodes.some((n) => n.id === `${prefix}${seq}`)) seq++;
      return `${prefix}${seq}`;
    },
    [nodes],
  );

  const addNode = useCallback(
    (nodeType: AgentNodeType) => {
      const id = nextNodeId(nodeType);
      const max = nodes.reduce((m, n) => Math.max(m, n.position.y), 0);
      const node: Node = {
        id,
        type: 'agent',
        position: { x: 120 + (nodes.length % 3) * 60, y: max + 90 },
        data: { nodeType, label: id, config: defaultConfig(nodeType) } satisfies CanvasNodeData,
      };
      setNodes((ns) => ns.concat(node));
      setSelectedId(id);
    },
    [nodes, nextNodeId, setNodes],
  );

  const onConnect = useCallback(
    (connection: Connection) => {
      const { source, target } = connection;
      if (!source || !target || source === target) return;

      const sourceNode = nodes.find((n) => n.id === source);
      if (!sourceNode) return;
      const nodeType = (sourceNode.data as CanvasNodeData).nodeType;
      const existing = edges.filter((e) => e.source === source);

      if (nodeType === 'end') {
        message.error(t('canvas.error.endNoOut'));
        return;
      }
		if (nodeType === 'condition') {
			if (existing.length >= 2) {
				message.error(t('canvas.error.conditionTwoOut'));
				return;
			}
			// branch 按已占用的槽位补缺失的那个（不再按顺序赋值——删 true 后重连会双 false）
			const usedBranches = new Set(existing.map((e) => e.label as string));
			const branch = usedBranches.has('true') ? 'false' : 'true';
			const addEdge = () =>
				setEdges((es) =>
					es.concat({
						id: `edge_${source}_${target}_${branch}_${Date.now()}`,
						source,
						target,
						label: branch,
						animated: branch === 'true',
					}),
				);
			// 回边软警示：target 已能到达 source 时这条边构成环（合法但受步数预算约束）
			if (targetReaches(edges, target, source)) {
				modal.confirm({
					title: t('canvas.error.cycleWarning'),
					content: t('canvas.error.cycleWarningDetail'),
					onOk: addEdge,
				});
				return;
			}
			addEdge();
			return;
		}
      // parallel 节点允许 N 条出边（fan-out），但同一 target 只能连一条（后端拒重复边）
      if (nodeType === 'parallel') {
        const dupTarget = existing.some((e) => e.target === target);
        if (dupTarget) {
          message.error(t('canvas.error.duplicateTarget'));
          return;
        }
        setEdges((es) =>
          es.concat({ id: `edge_${source}_${target}_${Date.now()}`, source, target }),
        );
        return;
      }
      if (existing.length >= 1) {
        message.error(t('canvas.error.singleOut'));
        return;
      }
      setEdges((es) =>
        es.concat({ id: `edge_${source}_${target}_${Date.now()}`, source, target }),
      );
    },
    [nodes, edges, setEdges, message, t],
  );

  const updateSelectedConfig = useCallback(
    (config: Record<string, any>) => {
      if (!selectedId) return;
      setNodes((ns) =>
        ns.map((n) =>
          n.id === selectedId
            ? { ...n, data: { ...(n.data as CanvasNodeData), config } }
            : n,
        ),
      );
    },
    [selectedId, setNodes],
  );


  const handleSave = async () => {
    if (!app?.id) return;
    setSaving(true);
    try {
      await apiClient.aiAgentService.Update({
        id: app.id,
        data: { id: app.id, graph: flowToGraph(nodes, edges) },
      } as never);
      message.success('画布已保存');
    } catch (error: any) {
      // 后端强校验的报错原文在这里最有用（唯一 start/可达性……），直接透出
      message.error(error?.message || '画布保存失败');
    } finally {
      setSaving(false);
    }
  };

  const startNode = nodes.find((n) => (n.data as CanvasNodeData).nodeType === 'start');
  const inputVars: any[] = startNode ? ((startNode.data as CanvasNodeData).config.inputVars ?? []) : [];

  return (
    <Drawer
      title={`${'画布编辑器'} · ${app?.name ?? ''}`}
      open={open}
      onClose={onClose}
      size="100%"
      // 全屏画布不需要遮罩：mask 会以同级 z-index 压住工具条（真实点击被拦，e2e 实证）
      mask={false}
      destroyOnHidden
      styles={{ body: { padding: 0, display: 'flex', flexDirection: 'column' } }}
    >
      <div style={{ padding: '8px 16px', borderBottom: '1px solid var(--ant-color-border-secondary, #f0f0f0)' }}>
        <Space wrap>
          {NODE_TYPE_ORDER.map((nodeType) => (
            <Button key={nodeType} size="small" icon={<PlusOutlined />} disabled={loading} onClick={() => addNode(nodeType)}>
              {NODE_TYPE_LABEL[nodeType] ?? nodeType}
            </Button>
          ))}
          <Button type="primary" size="small" icon={<SaveOutlined />} loading={saving} disabled={loading} onClick={handleSave}>
            {'保存画布'}
          </Button>
          <Button size="small" icon={<PlayCircleOutlined />} disabled={loading} onClick={() => setTestOpen(true)}>
            {'试运行'}
          </Button>
        </Space>
      </div>

      <div style={{ flex: 1, minHeight: 0, position: 'relative' }}>
        {loading && (
          <div style={{ position: 'absolute', inset: 0, display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 10 }}>
            <Spin description={'正在加载应用详情…'} />
          </div>
        )}
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          onConnect={onConnect}
          nodeTypes={nodeTypes}
          onNodeClick={(_, node) => setSelectedId(node.id)}
          onPaneClick={() => setSelectedId(undefined)}
          colorMode={isDark ? 'dark' : 'light'}
          fitView
        >
          <Background />
          <Controls />
          <MiniMap pannable />
        </ReactFlow>
      </div>

      {/* 节点配置抽屉 */}
      <NodeConfigDrawer
        key={selectedId ?? 'none'}
        node={selectedNode}
        open={!!selectedNode}
        excludeAppId={app?.id}
        onClose={() => setSelectedId(undefined)}
        onConfigChange={updateSelectedConfig}
        onDelete={() => {
          if (!selectedId) return;
          setNodes((ns) => ns.filter((n) => n.id !== selectedId));
          setEdges((es) => es.filter((e) => e.source !== selectedId && e.target !== selectedId));
          setSelectedId(undefined);
        }}
      />

      {/* 试运行面板 */}
      <TestRunDrawer
        open={testOpen}
        appId={app?.id}
        inputVars={inputVars}
        onClose={() => setTestOpen(false)}
      />
    </Drawer>
  );
}

function defaultConfig(nodeType: AgentNodeType): Record<string, any> {
  switch (nodeType) {
    case 'start':
      return { inputVars: [{ name: 'question', label: 'question', required: true }] };
    case 'knowledge':
      return { topK: 4 };
    case 'llm':
      return { temperature: 0.3 };
    case 'http':
      return { method: 'GET', timeoutSeconds: 15 };
    case 'script':
      return { language: 'lua', source: '' };
    case 'subflow':
      return { appId: undefined, inputMapping: [] };
    case 'condition':
      return { expression: '' };
    case 'end':
      return { output: '' };
    default:
      return {};
  }
}


/** http 节点 headers 键值对编辑（存 [{key,value}] 数组，引擎侧两种形态都收） */
function HeadersList() {
  const { t } = useTranslation('ai-agent');
  return (
    <Form.List name="headers">
      {(fields, { add, remove }) => (
        <>
          {fields.map((field) => (
            <Space key={field.key} style={{ display: 'flex', marginBottom: 4 }} align="baseline">
              <Form.Item name={[field.name, 'key']} style={{ marginBottom: 0 }}>
                <Input placeholder="Content-Type" style={{ width: 150 }} />
              </Form.Item>
              <Form.Item name={[field.name, 'value']} style={{ marginBottom: 0 }}>
                <Input placeholder="application/json" style={{ width: 180 }} />
              </Form.Item>
              <Button type="text" danger onClick={() => remove(field.name)}>{'删除'}</Button>
            </Space>
          ))}
          <Button type="dashed" size="small" icon={<PlusOutlined />} onClick={() => add({ key: '', value: '' })}>
            {'加请求头'}
          </Button>
        </>
      )}
    </Form.List>
  );
}

// ============ 节点配置抽屉 ============

function NodeConfigDrawer({
  node,
  open,
  onClose,
  onConfigChange,
  onDelete,
  excludeAppId,
}: {
  node: Node | undefined;
  open: boolean;
  onClose: () => void;
  onConfigChange: (config: Record<string, any>) => void;
  onDelete: () => void;
  excludeAppId?: string;
}) {
  const { t } = useTranslation('ai-agent');
  const [form] = Form.useForm();
  const [kbOptions, setKbOptions] = useState<Array<{ id: string; name: string }>>([]);
  const [providerOptions, setProviderOptions] = useState<Array<{ id: string; name: string }>>([]);
  useEffect(() => {
    if (!open) return;
    apiClient.aiKnowledgeService.ListKnowledgeBases({ page: 1, pageSize: 100, sorting: [] } as never)
      .then((resp: any) => setKbOptions((resp.items ?? []).map((k: any) => ({ id: k.id, name: k.name }))))
      .catch(() => setKbOptions([]));
    apiClient.aiProviderService.ListAiProviders({ page: 1, pageSize: 100, sorting: [] } as never)
      .then((resp: any) => setProviderOptions((resp.items ?? []).map((p: any) => ({ id: p.id, name: p.name }))))
      .catch(() => setProviderOptions([]));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);
  // 子图（subflow）目标应用下拉：排除当前应用自身（防自引用死循环）
  const [agentOptions, setAgentOptions] = useState<Array<{ id: string; name: string }>>([]);
  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    apiClient.aiAgentService.List({ page: 1, pageSize: 100, sorting: [] } as never)
      .then((resp: any) => {
        if (cancelled) return;
        setAgentOptions(
          (resp.items ?? [])
            .filter((a: any) => a.id !== excludeAppId)
            .map((a: any) => ({ id: a.id, name: a.name })),
        );
      })
      .catch((error: any) => {
        console.error('[AgentCanvas] list agent apps failed:', error);
      });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, excludeAppId]);

  const nodeType = node ? (node.data as CanvasNodeData).nodeType : 'llm';
  const config = node ? (node.data as CanvasNodeData).config : {};

  const handleValuesChange = () => {
    // 表单任意改动即时回写画布节点（保存时才落库）
    const values = form.getFieldsValue();
    onConfigChange(values);
  };

  return (
    <Drawer
      title={`${'节点配置'} · ${node?.id ?? ''}`}
      open={open}
      onClose={onClose}
      size={420}
      // 画布内侧板不带 mask：配置时仍可直接操作画布与工具条（带 mask 会全屏拦截，e2e 实证）
      mask={false}
      destroyOnHidden
      extra={
        nodeType !== 'start' ? (
          <Popconfirm title={'删除该节点及其连线？'} onConfirm={onDelete}>
            <Button danger size="small">{'删除节点'}</Button>
          </Popconfirm>
        ) : undefined
      }
    >
      <Form
        form={form}
        layout="vertical"
        initialValues={config}
        onValuesChange={handleValuesChange}
      >
        {nodeType === 'start' && (
          <Form.List name="inputVars" initialValue={config.inputVars ?? []}>
            {(fields, { add, remove }) => (
              <>
                {fields.map((field) => (
                  <Space key={field.key} align="baseline" style={{ display: 'flex' }}>
                    <Form.Item
                      name={[field.name, 'name']}
                      rules={[{ required: true, message: '请输入变量名' }, { pattern: /^[a-zA-Z_][a-zA-Z0-9_]*$/, message: '变量名只能是字母/数字/下划线且不以数字开头' }]}
                    >
                      <Input placeholder={'变量名'} style={{ width: 140 }} />
                    </Form.Item>
                    <Form.Item name={[field.name, 'label']}>
                      <Input placeholder={'显示名'} style={{ width: 120 }} />
                    </Form.Item>
                    <Form.Item name={[field.name, 'required']} valuePropName="checked">
                      <Switch size="small" />
                    </Form.Item>
                    <Button type="text" danger onClick={() => remove(field.name)}>{'删除'}</Button>
                  </Space>
                ))}
                <Button type="dashed" block icon={<PlusOutlined />} onClick={() => add({ name: '', label: '', required: false })}>
                  {'添加输入变量'}
                </Button>
              </>
            )}
          </Form.List>
        )}

        {nodeType === 'knowledge' && (
          <>
            <Form.Item name="baseId" label={'知识库'} rules={[{ required: true, message: '请选择知识库' }]}>
              <Select
                options={kbOptions.map((k) => ({ value: k.id, label: k.name }))}
                allowClear
              />
            </Form.Item>
            <Form.Item name="topK" label="topK">
              <InputNumber min={1} max={20} precision={0} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="query" label={'检索问句'} tooltip={'可用 {{节点id.变量}} 引用上游输出：knowledge→context/hits，llm→output，start→输入变量'}>
              <Input.TextArea rows={2} placeholder="{{start_1.question}}" />
            </Form.Item>
          </>
        )}

        {nodeType === 'llm' && (
          <>
            <Form.Item name="providerId" label={'模型提供商'} tooltip={'留空取默认启用的提供商'}>
              <Select
                options={providerOptions.map((p) => ({ value: p.id, label: p.name }))}
                allowClear
              />
            </Form.Item>
            <Form.Item name="model" label={'模型'} tooltip={'留空用提供商行的默认模型'}>
              <Input placeholder="deepseek-chat" />
            </Form.Item>
            <Form.Item name="systemPrompt" label={'系统提示词'} tooltip={'可用 {{节点id.变量}} 引用上游输出：knowledge→context/hits，llm→output，start→输入变量'}>
              <Input.TextArea rows={3} />
            </Form.Item>
            <Form.Item name="userPrompt" label={'用户提示词'} tooltip={'可用 {{节点id.变量}} 引用上游输出：knowledge→context/hits，llm→output，start→输入变量'} rules={[{ required: true, message: '请输入用户提示词' }]}>
              <Input.TextArea rows={4} placeholder={'资料：{{kb_1.context}}\n问题：{{start_1.question}}'} />
            </Form.Item>
            <Form.Item name="temperature" label="temperature">
              <InputNumber min={0} max={2} step={0.1} style={{ width: '100%' }} />
            </Form.Item>
          </>
        )}

        {nodeType === 'condition' && (
          <Form.Item
            name="expression"
            label={'条件表达式'}
            tooltip={'expr 语法，变量即节点 id（如 llm_1.output contains "退款"），必须产出布尔'}
            rules={[{ required: true, message: '请输入条件表达式' }]}
          >
            <Input.TextArea rows={3} placeholder={'llm_1.output contains "退款"'} style={{ fontFamily: 'monospace' }} />
          </Form.Item>
        )}

                {nodeType === 'http' && (
          <>
            <Form.Item name="url" label={'请求 URL'} rules={[{ required: true, message: '请填写请求 URL' }]}>
              <Input.TextArea
                rows={2}
                placeholder="https://api.example.com/orders/{{start_1.orderId}}"
                style={{ fontFamily: 'monospace' }}
              />
            </Form.Item>
            <Form.Item name="method" label={'方法'} initialValue="GET">
              <Select
                options={['GET', 'POST', 'PUT', 'DELETE', 'PATCH', 'HEAD'].map((m) => ({ value: m, label: m }))}
              />
            </Form.Item>
            <Form.Item label={'请求头'} style={{ marginBottom: 4 }}>
              <HeadersList />
            </Form.Item>
            <Form.Item shouldUpdate={(prev, cur) => prev.method !== cur.method} style={{ marginBottom: 0 }}>
              {({ getFieldValue }) => {
                const method = getFieldValue('method');
                return method !== 'GET' && method !== 'HEAD' ? (
                  <Form.Item name="body" label={'请求体'} tooltip={'可用 {{节点id.变量}} 引用上游输出：knowledge→context/hits，llm→output，start→输入变量'}>
                    <Input.TextArea rows={4} placeholder='{"orderId": "{{start_1.orderId}}"}' style={{ fontFamily: 'monospace' }} />
                  </Form.Item>
                ) : null;
              }}
            </Form.Item>
            <Form.Item name="timeoutSeconds" label={'超时（秒，1-60）'}>
              <InputNumber min={1} max={60} precision={0} style={{ width: '100%' }} />
            </Form.Item>
            <Typography.Paragraph type="warning" style={{ fontSize: 12, marginBottom: 0 }}>
              {'仅允许 http/https 出站；私网/回环/云元数据地址会被服务端拒绝'}
            </Typography.Paragraph>
          </>
        )}

        {nodeType === 'script' && (
          <>
            <Form.Item name="language" label={'脚本语言'} initialValue="lua" rules={[{ required: true, message: '请选择脚本语言' }]}>
              <Select
                options={['lua', 'javascript'].map((l) => ({ value: l, label: l }))}
              />
            </Form.Item>
            <Form.Item
              name="source"
              label={'脚本源码'}
              tooltip={'必须定义 execute()；上下文经 __get_ctx() 取（各节点 id 为命名的表），产出用 __set_ctx(k, v) 写回本节点命名空间（{{节点id.字段}} 可引用）'}
              rules={[{ required: true, message: '请填写脚本源码' }]}
            >
              <Input.TextArea
                rows={10}
                placeholder={'-- 上下文经 __get_ctx() 取（各节点 id 为命名的表），产出用 __set_ctx(k, v) 写回\nfunction execute()\n  local c = __get_ctx()\n  local q = c.start_1 and c.start_1.question or ""\n  __set_ctx("answer", "已收到: " .. q)\n  return true\nend'}
                style={{ fontFamily: 'monospace', fontSize: 12 }}
              />
            </Form.Item>
            <Typography.Paragraph type="warning" style={{ fontSize: 12, marginBottom: 0 }}>
              {'脚本在服务端沙箱内执行（超时 5 秒、受限模块）；源码不是模板，{{...}} 按脚本语法原样执行'}
            </Typography.Paragraph>
          </>
        )}

        {nodeType === 'subflow' && (
          <>
            <Form.Item name="appId" label={'目标应用'} rules={[{ required: true, message: '请选择目标应用' }]}>
              <Select
                options={agentOptions.map((a) => ({ value: a.id, label: a.name }))}
                placeholder={'选择要嵌入执行的 Agent 应用'}
                allowClear
              />
            </Form.Item>
            <Form.List name="inputMapping" initialValue={[]}>
              {(fields, { add, remove }) => (
                <>
                  {fields.map((field) => (
                    <Space key={field.key} align="baseline" style={{ display: 'flex' }}>
                      <Form.Item name={[field.name, 'name']} style={{ marginBottom: 0 }}>
                        <Input placeholder={'子图入参'} style={{ width: 120 }} />
                      </Form.Item>
                      <Form.Item name={[field.name, 'value']} style={{ marginBottom: 0 }}>
                        <Input placeholder="{{start_1.question}}" style={{ width: 160 }} />
                      </Form.Item>
                      <Button type="text" danger onClick={() => remove(field.name)}>{'删除'}</Button>
                    </Space>
                  ))}
                  <Button type="dashed" block icon={<PlusOutlined />} onClick={() => add({ name: '', value: '' })}>
                    {'添加输入映射'}
                  </Button>
                </>
              )}
            </Form.List>
            <Typography.Paragraph type="warning" style={{ fontSize: 12, marginTop: 8, marginBottom: 0 }}>
              {'子图以独立运行执行（深度上限 3 层防递归）；引用停用/跨租户应用会被服务端拒绝'}
            </Typography.Paragraph>
          </>
        )}

        {nodeType === 'end' && (
          <Form.Item name="output" label={'产出模板'} tooltip={'可用 {{节点id.变量}} 引用上游输出：knowledge→context/hits，llm→output，start→输入变量'}>
            <Input.TextArea rows={3} placeholder="{{llm_1.output}}" />
          </Form.Item>
        )}
      </Form>
      <div style={{ color: 'var(--ant-color-text-tertiary, #aaa)', fontSize: 12 }}>{'配置修改即时写入画布，点「保存画布」才落库'}</div>
    </Drawer>
  );
}

// ============ 试运行面板 ============

type RunResult = {
  status?: string;
  output?: string;
  error?: string;
  trace?: string;
  promptTokens?: number;
  completionTokens?: number;
  totalTokens?: number;
  durationMs?: number;
};

function TestRunDrawer({
  open,
  appId,
  inputVars,
  onClose,
}: {
  open: boolean;
  appId: string | undefined;
  inputVars: any[];
  onClose: () => void;
}) {
  const [form] = Form.useForm();
  const [result, setResult] = useState<RunResult | undefined>();
  const [running, setRunning] = useState(false);

  const handleRun = async () => {
    if (!appId) return;
    const values = await form.validateFields().catch(() => null);
    if (values === null) return;
    setRunning(true);
    try {
      const run: any = await apiClient.aiAgentService.Run({ id: appId, input: values } as never);
      setResult(run as RunResult);
    } catch (error: any) {
      // 图校验/配额类错误原文直接给到面板
      setResult({ status: 'FAILED', error: error?.message || String(error) });
    } finally {
      setRunning(false);
    }
  };

  let traceSteps: any[] = [];
  if (result?.trace) {
    try {
      traceSteps = JSON.parse(result.trace);
    } catch {
      traceSteps = [];
    }
  }

  return (
    <Drawer
      title={'试运行'}
      open={open}
      onClose={() => {
        setResult(undefined);
        onClose();
      }}
      size={480}
      mask={false}
      destroyOnHidden
    >
      <Form form={form} layout="vertical">
        {inputVars.map((v: any, i: number) => (
          <Form.Item
            key={`${v.name}_${i}`}
            name={v.name}
            label={v.label || v.name}
            rules={v.required ? [{ required: true, message: '该项必填' }] : []}
          >
            <Input.TextArea rows={2} autoSize />
          </Form.Item>
        ))}
        {inputVars.length === 0 && (
          <div style={{ color: 'var(--ant-color-text-tertiary, #aaa)', marginBottom: 12 }}>
            {'开始节点未声明输入变量'}
          </div>
        )}
        <Button type="primary" block loading={running} onClick={handleRun}>
          {'运行'}
        </Button>
      </Form>

      {result && (
        <div style={{ marginTop: 16 }}>
          <Space style={{ marginBottom: 8 }}>
            {result.status === 'SUCCEEDED' ? (
              <Tag color="success">{'成功'}</Tag>
            ) : (
              <Tag color="error">{'失败'}</Tag>
            )}
            {result.totalTokens != null && <Tag>{`tokens: ${result.totalTokens ?? 0}`}</Tag>}
            {result.durationMs != null && <Tag>{result.durationMs}ms</Tag>}
          </Space>

          {result.error && (
            <div style={{ color: 'var(--ant-color-error, #cf1322)', whiteSpace: 'pre-wrap', marginBottom: 8 }}>
              {result.error}
            </div>
          )}

          {result.output != null && (
            <Descriptions size="small" column={1} className="mb-3">
              <Descriptions.Item label={'产出'}>
                <pre style={{ whiteSpace: 'pre-wrap', margin: 0 }}>{result.output}</pre>
              </Descriptions.Item>
            </Descriptions>
          )}

          {traceSteps.length > 0 && (
            <>
              <div style={{ fontWeight: 600, margin: '8px 0' }}>{'执行轨迹'}</div>
              <Timeline
                items={traceSteps.map((step: any) => ({
                  color: step.status === 'ok' ? 'green' : 'red',
                  children: (
                    <div style={{ fontSize: 12 }}>
                      <div>
                        <code>{step.nodeId}</code> <Tag>{step.type}</Tag> {step.ms}ms
                      </div>
                      {step.summary && (
                        <div style={{ whiteSpace: 'pre-wrap', color: 'var(--ant-color-text-secondary, #888)' }}>
                          {String(step.summary).slice(0, 200)}
                        </div>
                      )}
                      {step.error && <div style={{ color: 'var(--ant-color-error, #cf1322)' }}>{step.error}</div>}
                    </div>
                  ),
                }))}
              />
            </>
          )}
        </div>
      )}
    </Drawer>
  );
}
