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

// TestScriptRuntime_Resync_KeepsToolsWhenTaskCounterLeads 任务/工具代际分账回归：
// 任务侧计数领先（此前轮次注册过任务处理器）时，本轮新注册的工具不得被误剪、
// 不得丢归属（外部上报 issue-5 follow-up：registered tool dropped when tasks
// registered more often than tools——旧实现拿任务代际比对工具代际）。
func TestScriptRuntime_Resync_KeepsToolsWhenTaskCounterLeads(t *testing.T) {
	r := newScriptRuntimeForTest(t, enttest.NewEntClientForTest(t), false)
	r.toolHandlerOwner = make(map[string]gsEngine.Type)
	// 模拟任务计数领先若干轮：旧实现下工具代际小于任务代际，Resync 一跑就把它剪掉
	for i := 0; i < 3; i++ {
		api.NextTaskGeneration()
	}
	ctx := enttest.NewSystemContext(context.Background())
	t.Cleanup(func() {
		api.PruneStaleToolHandlers(api.NextToolGeneration() + 1)
		api.PruneStaleTaskHandlers(api.NextTaskGeneration() + 1)
	})

	createScriptRow(t, r, ctx, "resync_gen_tool_script", "", `
local tool = require "tool"
tool.register("resync_gen_tool", "lookup", function(args) return "ok:" .. args.q end)
`, true)
	require.NoError(t, r.Resync(ctx))

	got, err := r.ExecuteScriptTool(ctx, "resync_gen_tool", map[string]any{"q": "x"})
	require.NoError(t, err, "a freshly registered tool must survive Resync when task generation leads")
	require.Equal(t, "ok:x", got)
}
