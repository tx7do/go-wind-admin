package service

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateAgentHTTPNode(t *testing.T) {
	node := func(data map[string]any) *agentGraphNode {
		return &agentGraphNode{ID: "http_1", Type: "http", Data: data}
	}

	t.Run("缺 url 拒绝", func(t *testing.T) {
		err := validateAgentHTTPNode(node(map[string]any{"method": "GET"}))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "missing url")
	})

	t.Run("方法白名单外拒绝", func(t *testing.T) {
		err := validateAgentHTTPNode(node(map[string]any{"url": "https://example.com", "method": "CONNECT"}))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "disallowed method")
	})

	t.Run("method 小写归一化放行", func(t *testing.T) {
		require.NoError(t, validateAgentHTTPNode(node(map[string]any{"url": "https://example.com", "method": "post"})))
	})

	t.Run("timeout 越界拒绝", func(t *testing.T) {
		err := validateAgentHTTPNode(node(map[string]any{"url": "https://example.com", "timeoutSeconds": "120"}))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "timeoutSeconds")
	})

	t.Run("timeout 非数值拒绝", func(t *testing.T) {
		require.Error(t, validateAgentHTTPNode(node(map[string]any{"url": "https://example.com", "timeoutSeconds": "abc"})))
	})

	t.Run("缺省 method/timeout 合法", func(t *testing.T) {
		require.NoError(t, validateAgentHTTPNode(node(map[string]any{"url": "https://example.com"})))
	})
}

func TestAgentHTTPNodeRegisteredInGraphValidation(t *testing.T) {
	// http 节点进入合法类型集：含 http 节点的图能过静态校验（无环前提由通用边检查负责）
	g := &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "start_1", Type: "start", Data: map[string]any{}},
			{ID: "http_1", Type: "http", Data: map[string]any{"url": "https://example.com/api"}},
			{ID: "end_1", Type: "end", Data: map[string]any{"output": "{{http_1.status}}"}},
		},
		Edges: []agentGraphEdge{
			{ID: "e1", Source: "start_1", Target: "http_1"},
			{ID: "e2", Source: "http_1", Target: "end_1"},
		},
	}
	require.NoError(t, validateAgentGraph(g), "含 http 节点的合法图应通过静态校验")
}

func TestValidateAgentOutboundURL(t *testing.T) {
	t.Run("回环拒绝", func(t *testing.T) {
		for _, raw := range []string{
			"http://127.0.0.1/x",
			"http://localhost/x",
			"http://[::1]/x",
		} {
			err := validateAgentOutboundURL(raw)
			require.Error(t, err, raw)
			assert.Contains(t, err.Error(), "blocked outbound host")
		}
	})

	t.Run("云元数据端点拒绝", func(t *testing.T) {
		err := validateAgentOutboundURL("http://169.254.169.254/latest/meta-data/")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "blocked outbound host")
	})

	t.Run("私网拒绝", func(t *testing.T) {
		for _, raw := range []string{"http://10.0.0.5/x", "http://192.168.1.1/x", "http://172.16.0.9/x"} {
			require.Error(t, validateAgentOutboundURL(raw), raw)
		}
	})

	t.Run("非 http(s) scheme 拒绝", func(t *testing.T) {
		err := validateAgentOutboundURL("ftp://example.com/file")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "scheme")
	})

	t.Run("内网后缀拒绝", func(t *testing.T) {
		err := validateAgentOutboundURL("http://api.internal/x")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "blocked outbound host")
	})

	t.Run("无 host / 解析失败拒绝", func(t *testing.T) {
		require.Error(t, validateAgentOutboundURL("not-a-url"))
		err := validateAgentOutboundURL("http://this-host-does-not-exist.invalid/x")
		require.Error(t, err)
		assert.True(t, strings.Contains(err.Error(), "resolve") || strings.Contains(err.Error(), "blocked"),
			"解析失败或被阻断均算 fail-closed，实际: %v", err)
	})
}

// ---- runAgentHTTPNode 守卫分支 ----
//
// 说明：SSRF 防线会阻断回环/私网主机，httptest 本地假服务无法作为合法出站目标；
// 因此请求-发出与响应-读取段无法在本测试面覆盖（需公网目标），这里补齐
// 全部渲染/校验/请求构造守卫分支（client.Do 及其后的失败分支依赖外部网络，
// 环境差异大，不进本测试面）。
func TestRunAgentHTTPNodeGuards(t *testing.T) {
	vars := map[string]map[string]string{
		"http_1": {"status": "200"},
	}
	node := func(data map[string]any) *agentGraphNode {
		return &agentGraphNode{ID: "http_1", Type: "http", Data: data}
	}

	t.Run("URL 模板非法占位符", func(t *testing.T) {
		_, _, _, err := runAgentHTTPNode(context.Background(), node(map[string]any{
			"url": "http://{{bad}}/x",
		}), vars)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid placeholder")
	})

	t.Run("URL 模板引用未知节点", func(t *testing.T) {
		_, _, _, err := runAgentHTTPNode(context.Background(), node(map[string]any{
			"url": "http://{{nope.x}}/x",
		}), vars)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown node")
	})

	t.Run("渲染后无 host", func(t *testing.T) {
		_, _, _, err := runAgentHTTPNode(context.Background(), node(map[string]any{
			"url": "http://",
		}), vars)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid outbound url")
	})

	t.Run("非 http(s) scheme 拒绝", func(t *testing.T) {
		_, _, _, err := runAgentHTTPNode(context.Background(), node(map[string]any{
			"url": "ftp://203.0.113.1/x",
		}), vars)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "scheme")
	})

	t.Run("回环主机拒绝", func(t *testing.T) {
		_, _, _, err := runAgentHTTPNode(context.Background(), node(map[string]any{
			"url": "http://127.0.0.1:9/x",
		}), vars)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "blocked outbound host")
	})

	t.Run("timeoutSeconds 非法", func(t *testing.T) {
		_, _, _, err := runAgentHTTPNode(context.Background(), node(map[string]any{
			"url": "http://203.0.113.1/x", "timeoutSeconds": "abc",
		}), vars)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "timeoutSeconds")
	})

	t.Run("POST body 模板非法", func(t *testing.T) {
		_, _, _, err := runAgentHTTPNode(context.Background(), node(map[string]any{
			"url": "http://203.0.113.1/x", "method": "POST", "body": "{{bad}}",
		}), vars)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid placeholder")
	})

	t.Run("headers map 值模板非法", func(t *testing.T) {
		_, _, _, err := runAgentHTTPNode(context.Background(), node(map[string]any{
			"url":     "http://203.0.113.1/x",
			"headers": map[string]any{"X-K": "{{nope.x}}"},
		}), vars)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown node")
	})

	t.Run("headers 数组形态渲染", func(t *testing.T) {
		_, _, _, err := runAgentHTTPNode(context.Background(), node(map[string]any{
			"url": "http://203.0.113.1/x",
			"headers": []any{
				map[string]any{"key": "X-OK", "value": "{{http_1.status}}"}, // 模板合法，键值不触网
				map[string]any{"key": "", "value": "skipped"},               // 空 key 跳过
				"not-a-map", // 非 map 项跳过
				map[string]any{"key": "X-Bad", "value": "{{nope.x}}"}, // 渲染失败
			},
		}), vars)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown node")
	})

}
