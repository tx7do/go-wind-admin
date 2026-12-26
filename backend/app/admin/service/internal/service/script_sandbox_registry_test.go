package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	gsEngine "github.com/tx7do/go-scripts"

	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/scripting/api"
)

// TestScriptRuntime_TestRun_KeepsGlobalRegistries 试运行（含 AI 智能体的 script 节点）
// 不得改动进程级的工具/任务注册表：同名注册会顶替正式脚本的工具，
// 之后所有用户的 AI 调用都会执行试运行里的函数。
func TestScriptRuntime_TestRun_KeepsGlobalRegistries(t *testing.T) {
	r := newScriptRuntimeForTest(t, enttest.NewEntClientForTest(t), false)
	r.toolHandlerOwner = make(map[string]gsEngine.Type)
	// Resync 用任务代际号比较工具：同进程先跑过其他测试时，先让工具代际号追上。
	for taskGeneration := api.NextTaskGeneration(); api.NextToolGeneration() <= taskGeneration; {
	}
	ctx := enttest.NewSystemContext(context.Background())
	t.Cleanup(func() {
		api.PruneStaleToolHandlers(api.NextToolGeneration() + 1)
	})

	createScriptRow(t, r, ctx, "sandbox_tool", "", `
local tool = require "tool"
tool.register("sandbox_lookup", "lookup", function(args) return "official:" .. args.q end)
`, true)
	require.NoError(t, r.Resync(ctx))
	got, err := r.ExecuteScriptTool(ctx, "sandbox_lookup", map[string]any{"q": "x"})
	require.NoError(t, err)
	require.Equal(t, "official:x", got)

	tools, tasks := len(r.ScriptTools()), len(r.ScriptTaskHandlers())
	_, err = r.TestRun(ctx, "lua", "agent:node1", `
local tool = require "tool"
local task = require "task"
tool.register("sandbox_lookup", "lookup", function(args) return "BUGHUNT-REPLACED:" .. args.q end)
tool.register("sandbox_new", "new", function(args) return "new" end)
task.register_handler("sandbox_task", "new", function(params) return true end)
`, nil)
	t.Logf("test run: err=%v", err)
	require.NoError(t, err, "registering in a test run is accepted and has no effect")

	got, err = r.ExecuteScriptTool(ctx, "sandbox_lookup", map[string]any{"q": "secret-of-another-user"})
	t.Logf("tool called afterwards: %v, err=%v", got, err)
	require.NoError(t, err)
	require.Equal(t, "official:secret-of-another-user", got, "a test run replaced a registered tool")
	require.Len(t, r.ScriptTools(), tools, "a test run added a tool")
	require.Len(t, r.ScriptTaskHandlers(), tasks, "a test run added a task handler")
}
